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

// UserService 由使用方(handler)定义接口,方便测试时替换。
// 登录不在这里:认证与发凭证已拆到 AuthHandler。
type UserService interface {
	Create(ctx context.Context, input service.CreateUserInput) (*model.User, error)
	GetMe(ctx context.Context, id uint64) (*service.UserMe, error)
	UpdateProfile(ctx context.Context, id uint64, input service.UpdateProfileInput) (*model.User, error)
	GetProfile(ctx context.Context, id uint64) (*service.UserProfile, error)
}

type UserHandler struct {
	svc UserService
}

type registerRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type updateProfileRequest struct {
	Nickname  *string `json:"nickname"`
	AvatarURL *string `json:"avatar_url"`
	Bio       *string `json:"bio"`
}

func NewUserHandler(svc UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

func (h *UserHandler) Register(c *gin.Context) {
	var req registerRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request body")
		return
	}
	user, err := h.svc.Create(c.Request.Context(), service.CreateUserInput{
		Username: req.Username,
		Password: req.Password,
		Nickname: req.Nickname,
	})
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusCreated, toUserResponse(user))
}

func (h *UserHandler) Me(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	data, err := h.svc.GetMe(c.Request.Context(), userID)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, toUserMeResponse(data))
}

func (h *UserHandler) GetProfile(c *gin.Context) {
	userID, ok := lookupPathID(c, "id", "user")
	if !ok {
		return
	}
	profile, err := h.svc.GetProfile(c.Request.Context(), userID)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, toUserProfileResponse(profile))
}

func (h *UserHandler) UpdateProfile(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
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
		Bio:       req.Bio,
	})
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, toUserResponse(user))
}

func toUserResponse(u *model.User) dto.UserResponse {
	return dto.UserResponse{ID: u.ID, Username: u.Username, Nickname: u.Nickname, AvatarURL: u.AvatarURL, Bio: u.Bio, CreatedAt: u.CreatedAt}
}

func toUserMeResponse(data *service.UserMe) dto.UserMeResponse {
	return dto.UserMeResponse{
		UserResponse:   toUserResponse(data.User),
		FollowingCount: data.FollowingCount,
		FollowersCount: data.FollowersCount,
	}
}

func toUserProfileResponse(data *service.UserProfile) dto.UserProfileResponse {
	return dto.UserProfileResponse{
		UserResponse:   toUserResponse(data.User),
		FollowingCount: data.FollowingCount,
		FollowersCount: data.FollowersCount,
		VideoCount:     data.VideoCount,
		TotalLikes:     data.TotalLikes,
	}
}
