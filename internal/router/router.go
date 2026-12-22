package router

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/handler"
	"github.com/WYQy1/streamforge/internal/middleware"
)

// UserHandler 是路由层真正用到的方法集。接口定义在消费方（router），
// 而不是让 router 直接依赖 *handler.UserHandler 这个具体类型。
// 收益：给路由层写测试时不必构造真实 handler 及其全部依赖；
// 以后把 handler 换成另一个实现（比如加版本化 API）时 router 不用改。
type UserHandler interface {
	Register(c *gin.Context)
	Me(c *gin.Context)
	UpdateProfile(c *gin.Context)
}

// AuthHandler 负责凭证的签发与撤销，和 UserHandler 的职责不重叠。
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
	TokenManager         *auth.TokenManager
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
	// refresh 本身靠 refresh token 鉴权，不能再要求 access token（此时多半已过期）。
	authGroup.POST("/refresh", d.AuthHandler.Refresh)
	videos := v1.Group("/videos")
	videos.GET("", d.VideoHandler.ListPublished)
	videos.GET("/:id", d.VideoHandler.GetByID)
	videos.GET("/:id/comments", d.VideoCommentHandler.GetComments)
	videos.GET("/comments/:id/replies", d.VideoCommentHandler.GetReplies)

	// 受保护路由
	protected := v1.Group("")
	protected.Use(middleware.AuthMiddleware(d.TokenManager))
	authGroupProtected := protected.Group("/auth")
	authGroupProtected.POST("/logout", d.AuthHandler.Logout)
	protectedVideos := protected.Group("/videos")
	protectedVideos.POST("", d.VideoHandler.Create)
	protectedVideos.POST("/:id/likes", d.VideoLikeHandler.Like)
	protectedVideos.DELETE("/:id/likes", d.VideoLikeHandler.Unlike)
	protectedVideos.POST("/:id/favorites", d.VideoFavoriteHandler.Favorite)
	protectedVideos.DELETE("/:id/favorites", d.VideoFavoriteHandler.Unfavorite)
	protectedVideos.POST("/comments", d.VideoCommentHandler.Create)
	protectedVideos.DELETE("/comments/:id", d.VideoCommentHandler.Delete)

	users := protected.Group("/users")
	users.GET("/me", d.UserHandler.Me)
	users.PUT("/me", d.UserHandler.UpdateProfile)
	users.POST("/:id/follow", d.UserFollowHandler.Follow)
	users.DELETE("/:id/follow", d.UserFollowHandler.Unfollow)
	users.GET("/following", d.UserFollowHandler.GetFollowing)
	users.GET("/followers", d.UserFollowHandler.GetFollowers)

	return r
}
