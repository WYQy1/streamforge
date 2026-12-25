package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/config"
	"github.com/WYQy1/streamforge/internal/database"
	"github.com/WYQy1/streamforge/internal/handler"
	"github.com/WYQy1/streamforge/internal/job"
	"github.com/WYQy1/streamforge/internal/repository"
	"github.com/WYQy1/streamforge/internal/router"
	"github.com/WYQy1/streamforge/internal/service"
)

func main() {
	if err := run(); err != nil {
		log.Fatalf("api exited with error: %v", err)
	}
}

func run() error {
	// 1. 加载配置
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}
	// 2. 初始化数据库
	db, err := database.InitMySQL(cfg.MySQL)
	if err != nil {
		return fmt.Errorf("init mysql: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}
	defer func() { _ = sqlDB.Close() }()

	// 3. 初始化基础组件
	tokenManager := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessExpire)
	refreshCipher, err := auth.NewRefreshTokenCipher(cfg.RefreshEncryption.Key)
	if err != nil {
		return fmt.Errorf("init refresh token cipher: %w", err)
	}
	txManager := database.NewTransactionManager(db)
	// 4. 初始化 Repository
	userRepo := repository.NewUserRepository(db)
	videoRepo := repository.NewVideoRepository(db)
	sessionRepo := repository.NewSessionRepository(db)
	videoLikeRepo := repository.NewVideoLikeRepository(db)
	favoriteRepo := repository.NewVideoFavoriteRepository(db)
	videoCommentRepo := repository.NewVideoCommentRepository(db)
	userFollowRepo := repository.NewUserFollowRepository(db)
	tagRepo := repository.NewTagRepository(db)
	reviewRepo := repository.NewReviewRepository(db)
	// 5. 初始化 Service
	userSvc := service.NewUserService(userRepo, userFollowRepo, videoRepo)
	// 作者恢复窗口与物理清理保留期共用 CLEANUP_RETENTION，保证"可恢复的窗口内绝不会被物理删"。
	videoSvc := service.NewVideoService(videoRepo, userRepo, reviewRepo, txManager, cfg.Review.MaxResubmit, cfg.Cleanup.Retention)
	sessionSvc := service.NewSessionService(
		sessionRepo,
		tokenManager,
		refreshCipher,
		cfg.JWT.RefreshExpire,
		cfg.JWT.RefreshRotateGrace,
	)
	likeSvc := service.NewVideoLikeService(videoLikeRepo, videoRepo, txManager)
	favoriteSvc := service.NewVideoFavoriteService(favoriteRepo, videoRepo, txManager)
	videoCommentSvc := service.NewVideoCommentService(txManager, videoCommentRepo, videoRepo, userRepo)
	userFollowSvc := service.NewUserFollowService(userFollowRepo, userRepo)
	tagSvc := service.NewTagService(tagRepo, videoRepo, txManager)
	// 6. 初始化 Handler
	userHandler := handler.NewUserHandler(userSvc)
	videoHandler := handler.NewVideoHandler(videoSvc)
	adminVideoHandler := handler.NewAdminVideoHandler(videoSvc)
	authHandler := handler.NewAuthHandler(userSvc, sessionSvc)
	videoLikeHandler := handler.NewVideoLikeHandler(likeSvc)
	favoriteHandler := handler.NewVideoFavoriteHandler(favoriteSvc)
	videoCommentHandler := handler.NewVideoCommentHandler(videoCommentSvc)
	userFollowHandler := handler.NewUserFollowHandler(userFollowSvc)
	tagHandler := handler.NewTagHandler(tagSvc)
	uploadHandler := handler.NewUploadHandler()
	// 7. 初始化 Router
	engine := router.New(router.Deps{
		Env:                  cfg.App.Env,
		Ping:                 sqlDB.PingContext,
		UserHandler:          userHandler,
		AuthHandler:          authHandler,
		VideoHandler:         videoHandler,
		AdminVideoHandler:    adminVideoHandler,
		VideoLikeHandler:     videoLikeHandler,
		VideoFavoriteHandler: favoriteHandler,
		VideoCommentHandler:  videoCommentHandler,
		UserFollowHandler:    userFollowHandler,
		TokenManager:         tokenManager,
		SessionValidator:     sessionRepo,
		UserLoader:           userRepo,
		TagHandler:           tagHandler,
		UploadHandler:        uploadHandler,
	})
	// 监听信号放到启动任务之前，后台任务和 HTTP 服务共用同一个生命周期。
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// 启动先同步预热一次热度分：否则刚加完迁移重启时所有 hot_score 都是 0，推荐流会退化成按 id 排序。
	{
		warmCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
		if err := videoSvc.RecomputeHotScores(warmCtx); err != nil {
			log.Printf("initial hot score recompute failed (run database migrations first): %v", err)
		}
		cancel()
	}
	go job.RunTicker(ctx, "hot_score_recompute", cfg.Feed.ScoreInterval, time.Minute, videoSvc.RecomputeHotScores)
	// 物理清理默认关闭，只有 CLEANUP_ENABLED=true 才会启动；且只处理 status=deleted（作者软删），绝不动 removed。
	if cfg.Cleanup.Enabled {
		log.Printf("soft-delete cleanup job enabled (retention=%s, interval=%s)", cfg.Cleanup.Retention, cfg.Cleanup.Interval)
		go job.RunTicker(ctx, "soft_delete_cleanup", cfg.Cleanup.Interval, 5*time.Minute, func(c context.Context) error {
			n, err := videoSvc.CleanupDeletedVideos(c)
			if n > 0 {
				log.Printf("cleanup hard-deleted %d expired author-deleted videos", n)
			}
			return err
		})
	}

	// 8. 启动 HTTP Server
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Printf("api listening on %s (env=%s)", srv.Addr, cfg.App.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		log.Println("shutting down...")
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
