package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type VideoCommentService interface {
	Create(ctx context.Context, userID uint64, comment *model.VideoComment) error
	Delete(ctx context.Context, commentID, userID uint64) error
	GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error)
	GetReplies(ctx context.Context, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error)
}

type VideoCommentHandler struct {
	commentSvc VideoCommentService
}

func NewVideoCommentHandler(commentSvc VideoCommentService) *VideoCommentHandler {
	return &VideoCommentHandler{commentSvc: commentSvc}
}

type CreateCommentRequest struct {
	VideoID  uint64  `json:"video_id" binding:"required"`
	ParentID *uint64 `json:"parent_id"`
	Content  string  `json:"content" binding:"required"`
}

func (vc *VideoCommentHandler) Create(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	var req CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "bad request")
		return
	}
	comment := &model.VideoComment{VideoID: req.VideoID, ParentID: req.ParentID, Content: req.Content}
	if err := vc.commentSvc.Create(c.Request.Context(), userID, comment); err != nil {
		switch {
		case errors.Is(err, apperror.ErrInvalidComment), errors.Is(err, apperror.ErrCommentToLong), errors.Is(err, apperror.ErrInvalidVideo):
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid comment")
		case errors.Is(err, apperror.ErrCommentNotFound), errors.Is(err, apperror.ErrVideoNotFound):
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, "comment or video not found")
		default:
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		}
		return
	}
	response.Ok(c, http.StatusCreated, "comment success")
}

func (vc *VideoCommentHandler) GetComments(c *gin.Context) {
	videoID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || videoID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid video id")
		return
	}

	var limit = 20
	if raw := c.Query("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid limit")
			return
		}
	}

	cursor, err := parseCommentCursor(c.Query("cursor"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid cursor")
		return
	}

	page, err := vc.commentSvc.GetComments(c.Request.Context(), videoID, cursor, limit)
	if err != nil {
		if errors.Is(err, apperror.ErrVideoNotFound) {
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, "video not found")
			return
		}
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		return
	}

	nextCursor := ""
	if page.NextCursor != nil {
		data, err := json.Marshal(page.NextCursor)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
			return
		}
		nextCursor = base64.RawURLEncoding.EncodeToString(data)
	}
	response.Ok(c, http.StatusOK, gin.H{"items": page.Items, "next_cursor": nextCursor, "has_more": page.HasMore})
}

func (vc *VideoCommentHandler) GetReplies(c *gin.Context) {
	parentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || parentID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid comment id")
		return
	}
	limit := 20
	if raw := c.Query("limit"); raw != "" {
		limit, err = strconv.Atoi(raw)
		if err != nil || limit < 1 || limit > 100 {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid limit")
			return
		}
	}
	cursor, err := parseCommentCursor(c.Query("cursor"))
	if err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid cursor")
		return
	}
	page, err := vc.commentSvc.GetReplies(c.Request.Context(), parentID, cursor, limit)
	if err != nil {
		if errors.Is(err, apperror.ErrCommentNotFound) {
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, "comment not found")
			return
		}
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		return
	}
	nextCursor := ""
	if page.NextCursor != nil {
		data, err := json.Marshal(page.NextCursor)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
			return
		}
		nextCursor = base64.RawURLEncoding.EncodeToString(data)
	}
	response.Ok(c, http.StatusOK, gin.H{"items": page.Items, "next_cursor": nextCursor, "has_more": page.HasMore})
}

func (vc *VideoCommentHandler) Delete(c *gin.Context) {
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	commentID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || commentID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid comment id")
		return
	}
	err = vc.commentSvc.Delete(c.Request.Context(), commentID, userID)
	if err != nil {
		if errors.Is(err, apperror.ErrCommentNotFound) {
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, "comment not found")
			return
		}
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal server error")
		return
	}
	response.Ok(c, http.StatusOK, "delete comment success")
}

func parseCommentCursor(raw string) (*pagination.Cursor, error) {
	if raw == "" {
		return nil, nil
	}
	data, err := base64.StdEncoding.DecodeString(raw)
	if err != nil {
		return nil, err
	}
	var cursor pagination.Cursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, err
	}
	return &cursor, nil
}
