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
type UserService interface {
	Create(ctx context.Context, input service.CreateUserInput) (*model.User, error)
	Login(ctx context.Context, username, password string) (service.LoginResult, error)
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

func toUserResponse(u *model.User) userResponse {
	return userResponse{ID: u.ID, Username: u.Username, Nickname: u.Nickname, AvatarURL: u.AvatarURL, CreatedAt: u.CreatedAt}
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

type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *UserHandler) Login(c *gin.Context) {
	var req LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "bad login")
		return
	}
	res, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if errors.Is(err, apperror.ErrInvalidCredentials) {
		response.Fail(c, http.StatusUnauthorized, response.CodeInvalidParam, "bad login")
		return
	}

	if err != nil {
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}
	response.Ok(c, http.StatusOK, res)
}
