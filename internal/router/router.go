package router

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/handler"
	"github.com/WYQy1/streamforge/internal/middleware"
)

type Deps struct {
	Env          string
	Ping         func(ctx context.Context) error
	UserHandler  *handler.UserHandler
	TokenManager *auth.TokenManager
}

func New(d Deps) *gin.Engine {
	if d.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	r.GET("/healthz", handler.Health(d.Ping))

	v1 := r.Group("/api/v1")

	// 公开路由
	authGroup := v1.Group("/auth")
	authGroup.POST("/register", d.UserHandler.Register)
	authGroup.POST("/login", d.UserHandler.Login)

	// 受保护路由
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(d.TokenManager))

	return r
}
