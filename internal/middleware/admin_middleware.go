package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/response"
)

// AdminMiddleware 要求当前用户是 active 状态的管理员。
// 用户对象通常已由 UserStatusMiddleware 放进 context，这里直接复用，不重复查库；
// 若单独使用本中间件（没有前置的 UserStatusMiddleware），会自己查一次。
func AdminMiddleware(users UserLoader) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := currentUser(c, users)
		if !ok {
			return
		}
		if user.Status != model.UserStatusActive || user.Role != model.UserRoleAdmin {
			response.Fail(c, http.StatusForbidden, response.CodeForbidden, "permission denied")
			c.Abort()
			return
		}
		c.Next()
	}
}
