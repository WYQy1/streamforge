package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type UserFollowService interface {
	Follow(ctx context.Context, followerID uint64, followeeID uint64) error
	Unfollow(ctx context.Context, followerID uint64, followeeID uint64) error
	GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error)
	GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error)
}

type UserFollowHandler struct {
	userFollowsvc UserFollowService
}

func NewUserFollowHandler(userFollowsvc UserFollowService) *UserFollowHandler {
	return &UserFollowHandler{userFollowsvc: userFollowsvc}
}

func (h *UserFollowHandler) Follow(c *gin.Context) {
	followerID, ok := requireUserID(c)
	if !ok {
		return
	}
	followeeID, ok := lookupPathID(c, "id", "user")
	if !ok {
		return
	}
	if err := h.userFollowsvc.Follow(c.Request.Context(), followerID, followeeID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusCreated, "follow success")
}

func (h *UserFollowHandler) Unfollow(c *gin.Context) {
	followerID, ok := requireUserID(c)
	if !ok {
		return
	}
	followeeID, ok := lookupPathID(c, "id", "user")
	if !ok {
		return
	}
	if err := h.userFollowsvc.Unfollow(c.Request.Context(), followerID, followeeID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "unfollow success")
}

func (h *UserFollowHandler) GetFollowing(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.userFollowsvc.GetFollowing(c.Request.Context(), userID, cursor, limit)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	writeFollowPage(c, page)
}

func (h *UserFollowHandler) GetFollowers(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.userFollowsvc.GetFollowers(c.Request.Context(), userID, cursor, limit)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	writeFollowPage(c, page)
}

func writeFollowPage(c *gin.Context, page pagination.Page[dto.FollowingItem]) {
	nextCursor, err := encodeNextCursor(page.NextCursor)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	items := page.Items
	if items == nil {
		items = []dto.FollowingItem{}
	}
	response.Ok(c, http.StatusOK, dto.FollowListResponse{Items: items, NextCursor: nextCursor, HasMore: page.HasMore})
}
