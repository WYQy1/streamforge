package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/auth"
	"github.com/WYQy1/streamforge/internal/response"
)

func AuthMiddleware(tm *auth.TokenManager) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid or missing access token")
			c.Abort()
			return
		}
		parts := strings.Fields(header)
		if len(parts) != 2 || parts[0] != "Bearer" || parts[1] == "" {
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid or missing access token")
			c.Abort()
			return
		}
		claims, err := tm.ParseAccessToken(parts[1])
		if err != nil {
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid or missing access token")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		// sid 即会话 family_id：普通接口不查库，敏感接口/登出用它定位会话。
		c.Set("session_id", claims.SessionID)
		c.Next()
	}

}
