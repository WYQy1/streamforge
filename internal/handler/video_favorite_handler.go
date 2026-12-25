package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type VideoFavoriteService interface {
	Favorite(ctx context.Context, userID, videoID uint64) error
	Unfavorite(ctx context.Context, userID, videoID uint64) error
	ListFavoritedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type VideoFavoriteHandler struct {
	favoriteSvc VideoFavoriteService
}

func NewVideoFavoriteHandler(favoriteSvc VideoFavoriteService) *VideoFavoriteHandler {
	return &VideoFavoriteHandler{favoriteSvc: favoriteSvc}
}

func (h *VideoFavoriteHandler) Favorite(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.favoriteSvc.Favorite(c.Request.Context(), userID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "favorite success")
}

func (h *VideoFavoriteHandler) Unfavorite(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.favoriteSvc.Unfavorite(c.Request.Context(), userID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "unfavorite success")
}

func (h *VideoFavoriteHandler) ListFavoritedVideos(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.favoriteSvc.ListFavoritedVideos(c.Request.Context(), userID, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}
