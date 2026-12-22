package handler

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/response"
	"github.com/WYQy1/streamforge/internal/service"
)

// Authenticator 由 UserService 实现：只回答"你是谁"。
// SessionIssuer 由 SessionService 实现：负责签发与撤销凭证。
type Authenticator interface {
	Authenticate(ctx context.Context, username, password string) (*model.User, error)
}

type SessionIssuer interface {
	Issue(ctx context.Context, userID uint64) (service.TokenPair, error)
	Refresh(ctx context.Context, refreshToken string) (service.TokenPair, error)
	Logout(ctx context.Context, sessionID string) error
	LogoutAll(ctx context.Context, userID uint64) error
}

type AuthHandler struct {
	users    Authenticator
	sessions SessionIssuer
}

func NewAuthHandler(users Authenticator, sessions SessionIssuer) *AuthHandler {
	return &AuthHandler{users: users, sessions: sessions}
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type loginResponse struct {
	User         userResponse `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	ExpiresIn    int          `json:"expires_in"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

type refreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "bad login")
		return
	}

	user, err := h.users.Authenticate(c.Request.Context(), req.Username, req.Password)
	if errors.Is(err, apperror.ErrInvalidCredentials) {
		response.Fail(c, http.StatusUnauthorized, response.CodeInvalidParam, "bad login")
		return
	}
	if err != nil {
		log.Printf("login failed: %v", err)
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}

	pair, err := h.sessions.Issue(c.Request.Context(), user.ID)
	if err != nil {
		log.Printf("issue session failed: %v", err)
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}

	response.Ok(c, http.StatusOK, loginResponse{
		User:         toUserResponse(user),
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
	})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	var req refreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "refresh_token is required")
		return
	}

	pair, err := h.sessions.Refresh(c.Request.Context(), req.RefreshToken)
	switch {
	case errors.Is(err, apperror.ErrInvalidRefreshToken):
		// 不存在/过期/已撤销/重用 对外统一同一个响应，避免成为探测接口。
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid refresh token")
		return
	case errors.Is(err, apperror.ErrRefreshRace):
		// 并发刷新：客户端应带着已更新的 token 重试一次。
		response.Fail(c, http.StatusConflict, response.CodeRefreshRace, "refresh token rotated, retry")
		return
	case err != nil:
		log.Printf("refresh failed: %v", err)
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}

	response.Ok(c, http.StatusOK, refreshResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}

	if c.Query("all") == "true" {
		if err := h.sessions.LogoutAll(c.Request.Context(), userID); err != nil {
			log.Printf("logout all failed: %v", err)
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
			return
		}
		response.Ok(c, http.StatusOK, gin.H{"message": "logged out from all devices"})
		return
	}

	sessionID, ok := getCurrentSessionID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	if err := h.sessions.Logout(c.Request.Context(), sessionID); err != nil {
		log.Printf("logout failed: %v", err)
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "logged out"})
}
