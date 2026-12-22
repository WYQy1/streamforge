package handler

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/response"
)

type VideoLikeService interface {
	Like(ctx context.Context, userID, videoID uint64) error
	Unlike(ctx context.Context, userID, videoID uint64) error
}

type VideoLikeHandler struct {
	likeSvc VideoLikeService
}

func NewVideoLikeHandler(likeSvc VideoLikeService) *VideoLikeHandler {
	return &VideoLikeHandler{likeSvc: likeSvc}
}

func (h *VideoLikeHandler) Like(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	videoID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || videoID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid video id")
		return
	}
	err = h.likeSvc.Like(c.Request.Context(), userID, videoID)
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrVideoNotFound):
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, "video not found")
		case errors.Is(err, apperror.ErrVideoUnavailable):
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "video is unavailable")
		default:
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		}
		return
	}
	response.Ok(c, http.StatusOK, "like success")
}

func (h *VideoLikeHandler) Unlike(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	videoID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || videoID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid video id")
		return
	}
	err = h.likeSvc.Unlike(c.Request.Context(), userID, videoID)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		return
	}
	response.Ok(c, http.StatusOK, "unlike success")
}
