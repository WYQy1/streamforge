package router

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/handler"
	"github.com/WYQy1/streamforge/internal/middleware"
)

// UserHandler 是路由层真正用到的方法集。
type UserHandler interface {
	Register(c *gin.Context)
	Me(c *gin.Context)
	UpdateProfile(c *gin.Context)
}

type AuthHandler interface {
	Login(c *gin.Context)
	Refresh(c *gin.Context)
	Logout(c *gin.Context)
}

type VideoHandler interface {
	Create(c *gin.Context)
	GetByID(c *gin.Context)
	ListPublished(c *gin.Context)
}

type AdminVideoHandler interface {
	ListPending(c *gin.Context)
	Approve(c *gin.Context)
	Reject(c *gin.Context)
}

type VideoLikeHandler interface {
	Like(c *gin.Context)
	Unlike(c *gin.Context)
}

type VideoFavoriteHandler interface {
	Favorite(c *gin.Context)
	Unfavorite(c *gin.Context)
}

type VideoCommentHandler interface {
	Create(c *gin.Context)
	GetComments(c *gin.Context)
	GetReplies(c *gin.Context)
	Delete(c *gin.Context)
}

type UserFollowHandler interface {
	Follow(c *gin.Context)
	Unfollow(c *gin.Context)
	GetFollowing(c *gin.Context)
	GetFollowers(c *gin.Context)
}

type Deps struct {
	Env                  string
	Ping                 func(ctx context.Context) error
	UserHandler          UserHandler
	AuthHandler          AuthHandler
	VideoHandler         VideoHandler
	AdminVideoHandler    AdminVideoHandler
	TokenManager         *auth.TokenManager
	SessionValidator     middleware.SessionValidator
	UserLoader           middleware.UserLoader
	VideoLikeHandler     VideoLikeHandler
	VideoFavoriteHandler VideoFavoriteHandler
	VideoCommentHandler  VideoCommentHandler
	UserFollowHandler    UserFollowHandler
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
	authGroup.POST("/login", d.AuthHandler.Login)
	// Refresh 使用 Refresh Token 自身鉴权，不要求 Access Token。
	authGroup.POST("/refresh", d.AuthHandler.Refresh)

	videos := v1.Group("/videos")
	videos.GET("", d.VideoHandler.ListPublished)
	videos.GET("/:id", d.VideoHandler.GetByID)
	videos.GET("/:id/comments", d.VideoCommentHandler.GetComments)
	videos.GET("/:id/comments/:comment_id/replies", d.VideoCommentHandler.GetReplies)

	// 受保护路由：先验 token，再验会话，最后验账号状态。
	// 账号被禁用后不等 access token 过期就立刻失效，靠的就是最后一层。
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(d.TokenManager))
	protected.Use(middleware.SessionMiddleware(d.SessionValidator))
	protected.Use(middleware.UserStatusMiddleware(d.UserLoader))

	authGroupProtected := protected.Group("/auth")
	authGroupProtected.POST("/logout", d.AuthHandler.Logout)

	protectedVideos := protected.Group("/videos")
	protectedVideos.POST("", d.VideoHandler.Create)
	protectedVideos.POST("/:id/likes", d.VideoLikeHandler.Like)
	protectedVideos.DELETE("/:id/likes", d.VideoLikeHandler.Unlike)
	protectedVideos.POST("/:id/favorites", d.VideoFavoriteHandler.Favorite)
	protectedVideos.DELETE("/:id/favorites", d.VideoFavoriteHandler.Unfavorite)
	protectedVideos.POST("/:id/comments", d.VideoCommentHandler.Create)

	comments := protected.Group("/comments")
	comments.DELETE("/:id", d.VideoCommentHandler.Delete)

	users := protected.Group("/users")
	users.GET("/me", d.UserHandler.Me)
	users.PUT("/me", d.UserHandler.UpdateProfile)
	users.POST("/:id/follow", d.UserFollowHandler.Follow)
	users.DELETE("/:id/follow", d.UserFollowHandler.Unfollow)
	users.GET("/following", d.UserFollowHandler.GetFollowing)
	users.GET("/followers", d.UserFollowHandler.GetFollowers)

	// 管理员路由：继承登录、Session 与账号状态校验，再进行管理员角色校验。
	admin := protected.Group("/admin")
	admin.Use(middleware.AdminMiddleware(d.UserLoader))
	admin.GET("/videos/pending", d.AdminVideoHandler.ListPending)
	admin.POST("/videos/:id/approve", d.AdminVideoHandler.Approve)
	admin.POST("/videos/:id/reject", d.AdminVideoHandler.Reject)

	return r
}
