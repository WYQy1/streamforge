package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/response"
)

type SessionValidator interface {
	IsFamilyActive(ctx context.Context, familyID string, now time.Time) (bool, error)
}

func SessionMiddleware(validator SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		value, exists := c.Get("session_id")
		if !exists {
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid session")
			c.Abort()
			return
		}
		familyID, ok := value.(string)
		if !ok || familyID == "" {
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid session")
			c.Abort()
			return
		}
		active, err := validator.IsFamilyActive(c.Request.Context(), familyID, time.Now())
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
			c.Abort()
			return
		}
		if !active {
			response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "session expired or revoked")
			c.Abort()
			return
		}
		c.Next()
	}
}
