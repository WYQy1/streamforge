package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/repository"
	"github.com/WYQy1/streamforge/internal/response"
)

type UserFollowService interface {
	Follow(ctx context.Context, followerID uint64, followeeID uint64) error
	Unfollow(ctx context.Context, followerID uint64, followeeID uint64) error
	GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[repository.FollowingItem], error)
	GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[repository.FollowingItem], error)
}

type UserFollowHandler struct {
	userFollowsvc UserFollowService
}

func NewUserFollowHandler(userFollowsvc UserFollowService) *UserFollowHandler {
	return &UserFollowHandler{userFollowsvc: userFollowsvc}
}

func (h *UserFollowHandler) Follow(c *gin.Context) {
	followerID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "bad request")
		return
	}
	followeeID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || followeeID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid id")
		return
	}
	err = h.userFollowsvc.Follow(c.Request.Context(), followerID, followeeID)
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrCannotFollowYourself):
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "cannot follow yourself")
		case errors.Is(err, apperror.ErrAlreadyFollowing):
			response.Fail(c, http.StatusConflict, response.CodeInvalidFollow, "already following")
		case errors.Is(err, apperror.ErrUserNotFound):
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, "user not found")
		default:
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "bad internal")
		}
	}
	response.Ok(c, http.StatusCreated, "follow success")
}

func (h *UserFollowHandler) Unfollow(c *gin.Context) {
	followerID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "bad request")
		return
	}
	followeeID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || followeeID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid id")
		return
	}
	err = h.userFollowsvc.Unfollow(c.Request.Context(), followerID, followeeID)
	if err != nil {
		if errors.Is(err, apperror.ErrCannotFollowYourself) {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "bad request")
			return
		}
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "bad internal")
		return
	}
	response.Ok(c, http.StatusOK, "unfollow success")
}

func (h *UserFollowHandler) GetFollowing(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}
	limit := 20
	if rawLimit := c.Query("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 || parsed > 100 {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid limit")
			return
		}
		limit = parsed
	}
	var cursor *pagination.Cursor
	if rawCursor := c.Query("cursor"); rawCursor != "" {
		decoded, err := decodeCursor(rawCursor)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid cursor")
			return
		}
		cursor = decoded
	}
	page, err := h.userFollowsvc.GetFollowing(c.Request.Context(), userID, cursor, limit)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}
	response.Ok(c, http.StatusOK, page)
}

func (h *UserFollowHandler) GetFollowers(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "unauthorized")
		return
	}
	limit := 20
	if rawLimit := c.Query("limit"); rawLimit != "" {
		parsed, err := strconv.Atoi(rawLimit)
		if err != nil || parsed < 1 || parsed > 100 {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid limit")
			return
		}
		limit = parsed
	}
	var cursor *pagination.Cursor
	if rawCursor := c.Query("cursor"); rawCursor != "" {
		decoded, err := decodeCursor(rawCursor)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid cursor")
			return
		}
		cursor = decoded
	}
	page, err := h.userFollowsvc.GetFollowers(c.Request.Context(), userID, cursor, limit)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}
	response.Ok(c, http.StatusOK, page)
}
