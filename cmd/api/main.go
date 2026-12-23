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
	"github.com/WYQy1/streamforge/internal/platform/clock"
	"github.com/WYQy1/streamforge/internal/repository"
	"github.com/WYQy1/streamforge/internal/router"
	"github.com/WYQy1/streamforge/internal/service"
)

func main() {
	// 编译期接口断言
	var _ router.UserHandler = (*handler.UserHandler)(nil)
	var _ router.AuthHandler = (*handler.AuthHandler)(nil)
	var _ router.VideoHandler = (*handler.VideoHandler)(nil)
	var _ router.AdminVideoHandler = (*handler.AdminVideoHandler)(nil)
	var _ router.VideoLikeHandler = (*handler.VideoLikeHandler)(nil)
	var _ router.VideoFavoriteHandler = (*handler.VideoFavoriteHandler)(nil)
	var _ router.VideoCommentHandler = (*handler.VideoCommentHandler)(nil)
	var _ router.UserFollowHandler = (*handler.UserFollowHandler)(nil)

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
	// 5. 初始化 Service
	userSvc := service.NewUserService(userRepo, userFollowRepo)
	videoSvc := service.NewVideoService(videoRepo)
	sessionSvc := service.NewSessionService(
		sessionRepo,
		tokenManager,
		refreshCipher,
		clock.System(),
		cfg.JWT.RefreshExpire,
		cfg.JWT.RefreshRotateGrace,
	)
	likeSvc := service.NewVideoLikeService(videoLikeRepo, videoRepo, txManager)
	favoriteSvc := service.NewVideoFavoriteService(favoriteRepo, videoRepo, txManager)
	videoCommentSvc := service.NewVideoCommentService(txManager, videoCommentRepo, videoRepo, userRepo)
	userFollowSvc := service.NewUserFollowService(userFollowRepo, userRepo)
	// 6. 初始化 Handler
	userHandler := handler.NewUserHandler(userSvc)
	videoHandler := handler.NewVideoHandler(videoSvc)
	adminVideoHandler := handler.NewAdminVideoHandler(videoSvc)
	authHandler := handler.NewAuthHandler(userSvc, sessionSvc)
	videoLikeHandler := handler.NewVideoLikeHandler(likeSvc)
	favoriteHandler := handler.NewVideoFavoriteHandler(favoriteSvc)
	videoCommentHandler := handler.NewVideoCommentHandler(videoCommentSvc)
	userFollowHandler := handler.NewUserFollowHandler(userFollowSvc)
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
	})
	// 8. 启动 HTTP Server
	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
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
