package middleware

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/response"
)

// contextKeyUser 存放已经查出来的用户对象，同一请求里多个中间件共用，不重复查库。
const contextKeyUser = "current_user"

// UserLoader 按 ID 取用户。需要判断账号状态或角色的中间件用它。
type UserLoader interface {
	GetByID(ctx context.Context, id uint64) (*model.User, error)
}

// UserStatusMiddleware 校验账号状态。
// 只校验 session 不够：账号被禁用后，手里尚未过期的 access token 仍然能通过，
// 最长 JWT_ACCESS_EXPIRE（默认 30m）内可以继续调接口，所以每个受保护请求都要看一次 users.status。
func UserStatusMiddleware(users UserLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := currentUser(c, users)
		if !ok {
			return
		}
		if user.Status != model.UserStatusActive {
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "account disabled")
			c.Abort()
			return
		}
		c.Set(contextKeyUser, user)
		c.Next()
	}
}

// currentUser 取当前登录用户：优先复用前序中间件放进 context 的对象，否则按 user_id 查库。
// 失败时自己写完响应并 Abort，返回 false。
func currentUser(c *gin.Context, users UserLoader) (*model.User, bool) {
	if value, exists := c.Get(contextKeyUser); exists {
		if user, ok := value.(*model.User); ok && user != nil {
			return user, true
		}
	}

	value, exists := c.Get("user_id")
	if !exists {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		c.Abort()
		return nil, false
	}
	userID, ok := value.(uint64)
	if !ok || userID == 0 {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		c.Abort()
		return nil, false
	}

	user, err := users.GetByID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, apperror.ErrUserNotFound) {
			// token 有效但账号已被删除：等同未登录，让客户端走重新登录。
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "account not found")
		} else {
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		}
		c.Abort()
		return nil, false
	}
	return user, true
}
