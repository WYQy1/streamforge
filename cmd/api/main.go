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
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	db, err := database.InitMySQL(cfg.MySQL)
	if err != nil {
		return fmt.Errorf("init mysql: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get sql.DB: %w", err)
	}
	defer func() { _ = sqlDB.Close() }()
	tokenManager := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.AccessExpire)
	userRepo := repository.NewUserRepository(db)
	userSvc := service.NewUserService(userRepo, tokenManager)
	userHandler := handler.NewUserHandler(userSvc)

	engine := router.New(router.Deps{
		Env:          cfg.App.Env,
		Ping:         sqlDB.PingContext,
		UserHandler:  userHandler,
		TokenManager: tokenManager,
	})

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.App.Port),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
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
