package handler

import (
	"context"
	"errors"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/response"
	"github.com/WYQy1/streamforge/internal/service"
)

// UserService 由使用方(handler)定义接口,方便测试时替换。
// 登录不在这里:认证与发凭证已拆到 AuthHandler。
type UserService interface {
	Create(ctx context.Context, input service.CreateUserInput) (*model.User, error)
	GetByID(ctx context.Context, id uint64) (*model.User, error)
	GetMe(ctx context.Context, id uint64) (*service.UserMe, error)
	UpdateProfile(ctx context.Context, id uint64, input service.UpdateProfileInput) (*model.User, error)
}

type UserHandler struct {
	svc UserService
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type userResponse struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	AvatarURL *string   `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
}

type userMeResponse struct {
	userResponse
	FollowingCount int64 `json:"following_count"`
	FollowersCount int64 `json:"followers_count"`
}

func toUserResponse(u *model.User) userResponse {
	return userResponse{ID: u.ID, Username: u.Username, Nickname: u.Nickname, AvatarURL: u.AvatarURL, CreatedAt: u.CreatedAt}
}

func toUserMeResponse(data *service.UserMe) userMeResponse {
	return userMeResponse{
		userResponse:   toUserResponse(data.User),
		FollowingCount: data.FollowingCount,
		FollowersCount: data.FollowersCount,
	}
}

type updateProfileRequest struct {
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatar_url"`
}

func (h *UserHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request body")
		return
	}
	user, err := h.svc.Create(c.Request.Context(), service.CreateUserInput{Username: req.Username, Password: req.Password, Nickname: req.Nickname})
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrInvalidUsername),
			errors.Is(err, apperror.ErrInvalidPassword),
			errors.Is(err, apperror.ErrInvalidNickname):
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, err.Error())
		case errors.Is(err, apperror.ErrUsernameAlreadyExists):
			response.Fail(c, http.StatusConflict, response.CodeUsernameTaken, err.Error())
		default:
			// 未知错误只写日志,不把内部细节返回给客户端
			log.Printf("register failed: %v", err)
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		}
		return
	}
	response.Ok(c, http.StatusCreated, toUserResponse(user))
}

func (h *UserHandler) Me(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	data, err := h.svc.GetMe(c.Request.Context(), userID)
	if errors.Is(err, apperror.ErrUserNotFound) {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "user not found")
		return
	}
	if err != nil {
		log.Printf("get current user failed: %v", err)
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}
	response.Ok(c, http.StatusOK, toUserMeResponse(data))
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	var req updateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	user, err := h.svc.UpdateProfile(c.Request.Context(), userID, service.UpdateProfileInput{
		Nickname:  req.Nickname,
		AvatarURL: req.AvatarURL,
	})
	switch {
	case errors.Is(err, apperror.ErrInvalidNickname):
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid nickname")
		return
	case errors.Is(err, apperror.ErrInvalidAvatarURL):
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid avatar url")
		return
	case errors.Is(err, apperror.ErrNothingToUpdate):
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "nothing to update")
		return
	case errors.Is(err, apperror.ErrUserNotFound):
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "user not found")
		return
	case err != nil:
		log.Printf("update profile failed: %v", err)
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}
	response.Ok(c, http.StatusOK, toUserResponse(user))
}

func getCurrentUserID(c *gin.Context) (uint64, bool) {
	userID, exists := c.Get("user_id")
	if !exists {
		return 0, false
	}
	id, ok := userID.(uint64)
	if !ok {
		return 0, false
	}
	return id, true
}

func getCurrentSessionID(c *gin.Context) (string, bool) {
	sessionID, exists := c.Get("session_id")
	if !exists {
		return "", false
	}
	sid, ok := sessionID.(string)
	if !ok || sid == "" {
		return "", false
	}
	return sid, true
}
