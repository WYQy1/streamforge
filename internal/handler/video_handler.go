package handler

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type VideoService interface {
	Create(ctx context.Context, authorID uint64, video *model.Video) error
	GetByID(ctx context.Context, videoID uint64) (*model.Video, error)
	ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type VideoHandler struct {
	svc VideoService
}

func NewVideoHandler(svc VideoService) *VideoHandler {
	return &VideoHandler{svc: svc}
}

type createVideoRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
	VideoURL    string  `json:"video_url" binding:"required"`
	CoverURL    *string `json:"cover_url"`
	Duration    uint32  `json:"duration" binding:"required"`
}

type videoListResponse struct {
	Items      []videoResponse `json:"items"`
	NextCursor *string         `json:"next_cursor"`
	HasMore    bool            `json:"has_more"`
}

type videoResponse struct {
	ID             uint64    `json:"id"`
	AuthorID       uint64    `json:"author_id"`
	Title          string    `json:"title"`
	Description    *string   `json:"description"`
	VideoURL       string    `json:"video_url"`
	CoverURL       *string   `json:"cover_url"`
	Duration       uint32    `json:"duration"`
	LikesCount     uint64    `json:"likes_count"`
	FavoritesCount uint64    `json:"favorites_count"`
	CommentsCount  uint64    `json:"comments_count"`
	ViewsCount     uint64    `json:"views_count"`
	CreatedAt      time.Time `json:"created_at"`
}

func toVideoResponse(v *model.Video) videoResponse {
	return videoResponse{
		ID: v.ID, AuthorID: v.AuthorID, Title: v.Title,
		Description: v.Description, VideoURL: v.VideoURL,
		CoverURL: v.CoverURL, Duration: v.Duration,
		LikesCount: v.LikesCount, FavoritesCount: v.FavoritesCount,
		CommentsCount: v.CommentsCount, ViewsCount: v.ViewsCount,
		CreatedAt: v.CreatedAt,
	}
}

func (h *VideoHandler) Create(c *gin.Context) {
	var req createVideoRequest
	userID, ok := getCurrentUserID(c)
	if !ok {
		response.Fail(c, http.StatusUnauthorized, response.CodeUnauthorized, "invalid token")
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	video := &model.Video{
		Title: req.Title, Description: req.Description,
		VideoURL: req.VideoURL, CoverURL: req.CoverURL,
		Duration: req.Duration,
	}
	err := h.svc.Create(c.Request.Context(), userID, video)
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrInvalidVideo),
			errors.Is(err, apperror.ErrInvalidVideoTitle),
			errors.Is(err, apperror.ErrInvalidVideoURL),
			errors.Is(err, apperror.ErrInvalidVideoDuration):
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid video")
		default:
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		}
		return
	}
	response.Ok(c, http.StatusCreated, toVideoResponse(video))
}

func (h *VideoHandler) GetByID(c *gin.Context) {
	videoID, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || videoID == 0 {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid video id")
		return
	}
	video, err := h.svc.GetByID(c.Request.Context(), videoID)
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrVideoNotFound),
			errors.Is(err, apperror.ErrVideoUnavailable):
			response.Fail(c, http.StatusNotFound, response.CodeNotFound, "video not found")
		default:
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		}
		return
	}
	if video == nil {
		response.Fail(c, http.StatusNotFound, response.CodeNotFound, "video not found")
		return
	}
	response.Ok(c, http.StatusOK, toVideoResponse(video))
}

func (h *VideoHandler) ListPublished(c *gin.Context) {
	limit := 20
	if value := c.Query("limit"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil || n <= 0 || n > 100 {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid limit")
			return
		}
		limit = n
	}
	var cursor *pagination.Cursor
	if value := c.Query("cursor"); value != "" {
		var err error
		cursor, err = decodeCursor(value)
		if err != nil {
			response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid cursor")
			return
		}
	}
	page, err := h.svc.ListPublished(c.Request.Context(), cursor, limit)
	if err != nil {
		response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
		return
	}
	items := make([]videoResponse, 0, len(page.Items))
	for i := range page.Items {
		items = append(items, toVideoResponse(&page.Items[i]))
	}
	var nextCursor *string
	if page.NextCursor != nil {
		value, err := encodeCursor(page.NextCursor)
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, response.CodeInternal, "internal error")
			return
		}
		nextCursor = &value
	}
	response.Ok(c, http.StatusOK, videoListResponse{
		Items: items, NextCursor: nextCursor, HasMore: page.HasMore,
	})
}

func encodeCursor(cursor *pagination.Cursor) (string, error) {
	data, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(data), nil
}

func decodeCursor(value string) (*pagination.Cursor, error) {
	if len(value) == 0 || len(value) > 1024 {
		return nil, errors.New("invalid cursor")
	}
	data, err := base64.RawURLEncoding.DecodeString(value)
	if err != nil {
		return nil, err
	}
	var cursor pagination.Cursor
	if err := json.Unmarshal(data, &cursor); err != nil {
		return nil, err
	}
	if cursor.ID == 0 || cursor.CreatedAt.IsZero() {
		return nil, errors.New("invalid cursor")
	}
	return &cursor, nil
}
