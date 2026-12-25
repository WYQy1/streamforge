package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/response"
	"github.com/WYQy1/streamforge/internal/service"
)

// Authenticator 由 UserService 实现：只回答"你是谁"。
// SessionIssuer 由 SessionService 实现：负责签发与撤销凭证。
type Authenticator interface {
	Authenticate(ctx context.Context, username, password string) (*model.User, error)
	ChangePassword(ctx context.Context, userID uint64, oldPassword, newPassword string) error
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

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

func NewAuthHandler(users Authenticator, sessions SessionIssuer) *AuthHandler {
	return &AuthHandler{users: users, sessions: sessions}
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "bad login")
		return
	}

	user, err := h.users.Authenticate(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		response.ResponseError(c, err)
		return
	}

	pair, err := h.sessions.Issue(c.Request.Context(), user.ID)
	if err != nil {
		response.ResponseError(c, err)
		return
	}

	response.Ok(c, http.StatusOK, dto.LoginResponse{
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
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, dto.RefreshResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
	})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	if c.Query("all") == "true" {
		if err := h.sessions.LogoutAll(c.Request.Context(), userID); err != nil {
			response.ResponseError(c, err)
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
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "logged out"})
}

type changePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// ChangePassword 改密成功后撤销全部会话（含当前设备），强制客户端用新密码重新登录。
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	var req changePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	if err := h.users.ChangePassword(c.Request.Context(), userID, req.OldPassword, req.NewPassword); err != nil {
		response.ResponseError(c, err)
		return
	}
	if err := h.sessions.LogoutAll(c.Request.Context(), userID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "password updated, please login again"})
}
