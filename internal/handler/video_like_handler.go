package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type VideoLikeService interface {
	Like(ctx context.Context, userID, videoID uint64) error
	Unlike(ctx context.Context, userID, videoID uint64) error
	ListLikedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type VideoLikeHandler struct {
	likeSvc VideoLikeService
}

func NewVideoLikeHandler(likeSvc VideoLikeService) *VideoLikeHandler {
	return &VideoLikeHandler{likeSvc: likeSvc}
}

func (h *VideoLikeHandler) Like(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.likeSvc.Like(c.Request.Context(), userID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "like success")
}

func (h *VideoLikeHandler) Unlike(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.likeSvc.Unlike(c.Request.Context(), userID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "unlike success")
}

func (h *VideoLikeHandler) ListLikedVideos(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.likeSvc.ListLikedVideos(c.Request.Context(), userID, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}
