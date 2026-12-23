package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/response"
)

type VideoFavoriteService interface {
	Favorite(ctx context.Context, userID, videoID uint64) error
	Unfavorite(ctx context.Context, userID, videoID uint64) error
}

type VideoFavoriteHandler struct {
	favoriteSvc VideoFavoriteService
}

func NewVideoFavoriteHandler(favoriteSvc VideoFavoriteService) *VideoFavoriteHandler {
	return &VideoFavoriteHandler{favoriteSvc: favoriteSvc}
}

func (h *VideoFavoriteHandler) Favorite(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	videoID, ok := lookupPathID(c, "id", "video")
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
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	if err := h.favoriteSvc.Unfavorite(c.Request.Context(), userID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "unfavorite success")
}
