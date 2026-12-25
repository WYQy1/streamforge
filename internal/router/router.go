package router

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/handler"
	"github.com/WYQy1/streamforge/internal/middleware"
)

const (
	maxRequestBodyBytes = 1 << 20 // JSON 请求体最大 1MB（图片上传路由单独限 10MB 文件）
	uploadPathPrefix    = "/api/v1/uploads/"
)

type Deps struct {
	Env                  string
	Ping                 func(ctx context.Context) error
	UserHandler          *handler.UserHandler
	AuthHandler          *handler.AuthHandler
	VideoHandler         *handler.VideoHandler
	AdminVideoHandler    *handler.AdminVideoHandler
	TokenManager         *auth.TokenManager
	SessionValidator     middleware.SessionValidator
	UserLoader           middleware.UserLoader
	VideoLikeHandler     *handler.VideoLikeHandler
	VideoFavoriteHandler *handler.VideoFavoriteHandler
	VideoCommentHandler  *handler.VideoCommentHandler
	UserFollowHandler    *handler.UserFollowHandler
	TagHandler           *handler.TagHandler
	UploadHandler        *handler.UploadHandler
}

func New(d Deps) *gin.Engine {
	if d.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// 不信任外部传入的 X-Forwarded-For，防止伪造来源 IP 绕过匿名浏览量按 IP 去重。
	// 后续如果挂在 Nginx 后面，再显式配置可信代理网段。
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Logger(), gin.Recovery())
	// 限制 JSON 请求体大小，防止超大请求耗尽内存；图片上传接口在自身 Handler 内按图片上限限流。
	r.Use(func(c *gin.Context) {
		if strings.HasPrefix(c.Request.URL.Path, uploadPathPrefix) {
			c.Next()
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxRequestBodyBytes)
		c.Next()
	})

	// 本地图片上传目录静态访问；文件写入由上传接口完成。
	r.Static("/uploads", "uploads")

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
	// 浏览量公开可调，但通过可选登录中间件尽量带上 user_id 做按人去重。
	videos.POST("/:id/views", middleware.OptionalAuthMiddleware(d.TokenManager), d.VideoHandler.IncrementViews)
	//公开:视频搜索
	videos.GET("/search", d.VideoHandler.Search)
	// 公开：用户主页
	v1.GET("/users/:id", d.UserHandler.GetProfile)
	v1.GET("/users/:id/videos", d.VideoHandler.ListPublishedByAuthor)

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
	protectedVideos.PUT("/:id", d.VideoHandler.Update)
	protectedVideos.DELETE("/:id", d.VideoHandler.Delete)
	protectedVideos.POST("/:id/resubmit", d.VideoHandler.Resubmit)
	protectedVideos.POST("/:id/restore", d.VideoHandler.RestoreDeleted)

	comments := protected.Group("/comments")
	comments.DELETE("/:id", d.VideoCommentHandler.Delete)

	users := protected.Group("/users")
	users.GET("/me", d.UserHandler.Me)
	users.PUT("/me", d.UserHandler.UpdateProfile)
	users.PUT("/me/password", d.AuthHandler.ChangePassword)
	users.POST("/:id/follow", d.UserFollowHandler.Follow)
	users.DELETE("/:id/follow", d.UserFollowHandler.Unfollow)
	users.GET("/following", d.UserFollowHandler.GetFollowing)
	users.GET("/followers", d.UserFollowHandler.GetFollowers)
	users.GET("/me/videos", d.VideoHandler.ListMine)
	users.GET("/me/deleted-videos", d.VideoHandler.ListDeleted)
	users.GET("/me/likes", d.VideoLikeHandler.ListLikedVideos)
	users.GET("/me/favorites", d.VideoFavoriteHandler.ListFavoritedVideos)

	protected.POST("/uploads/images", d.UploadHandler.UploadImage)

	protectedFeed := protected.Group("/feed")
	protectedFeed.GET("/following", d.VideoHandler.ListFollowing)

	// 公开：推荐流
	feed := v1.Group("/feed")
	feed.GET("/recommend", d.VideoHandler.ListRecommended)

	// 公开：标签列表 + 按标签查视频
	tags := v1.Group("/tags")
	tags.GET("", d.TagHandler.ListTags)
	tags.GET("/:id/videos", d.TagHandler.ListVideosByTag)

	// 公开：视频标签
	videos.GET("/:id/tags", d.TagHandler.ListVideoTags)
	// 受保护：作者设置视频标签
	protectedVideos.PUT("/:id/tags", d.TagHandler.SetVideoTags)

	// 管理员路由：继承登录、Session 与账号状态校验，再进行管理员角色校验。
	admin := protected.Group("/admin")
	admin.Use(middleware.AdminMiddleware(d.UserLoader))

	admin.GET("/videos/pending", d.AdminVideoHandler.ListPending)
	admin.POST("/videos/:id/approve", d.AdminVideoHandler.Approve)
	admin.POST("/videos/:id/reject", d.AdminVideoHandler.Reject)
	admin.POST("/videos/:id/remove", d.AdminVideoHandler.Remove)
	admin.POST("/videos/:id/restore", d.AdminVideoHandler.Restore)
	admin.GET("/videos/:id/reviews", d.AdminVideoHandler.ListReviews)
	// 管理员：标签管理
	admin.POST("/tags", d.TagHandler.CreateTag)
	admin.DELETE("/tags/:id", d.TagHandler.DeleteTag)

	return r
}
