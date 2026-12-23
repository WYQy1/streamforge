package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type VideoService interface {
	Create(ctx context.Context, authorID uint64, video *model.Video) (*model.Video, error)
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

func toVideoResponse(v *model.Video) dto.VideoResponse {
	return dto.VideoResponse{
		ID: v.ID, AuthorID: v.AuthorID,
		AuthorNickname: v.AuthorNickname, AuthorAvatarURL: v.AuthorAvatarURL,
		Title: v.Title, Description: v.Description, VideoURL: v.VideoURL,
		CoverURL: v.CoverURL, Duration: v.Duration, Status: v.Status,
		RejectReason: v.RejectReason,
		LikesCount:   v.LikesCount, FavoritesCount: v.FavoritesCount,
		CommentsCount: v.CommentsCount, ViewsCount: v.ViewsCount,
		CreatedAt: v.CreatedAt,
	}
}

func toVideoListResponse(page pagination.Page[model.Video]) (dto.VideoListResponse, error) {
	items := make([]dto.VideoResponse, 0, len(page.Items))
	for i := range page.Items {
		items = append(items, toVideoResponse(&page.Items[i]))
	}
	nextCursor, err := encodeNextCursor(page.NextCursor)
	if err != nil {
		return dto.VideoListResponse{}, err
	}
	return dto.VideoListResponse{Items: items, NextCursor: nextCursor, HasMore: page.HasMore}, nil
}

func (h *VideoHandler) Create(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	var req createVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	video := &model.Video{
		Title: req.Title, Description: req.Description,
		VideoURL: req.VideoURL, CoverURL: req.CoverURL,
		Duration: req.Duration,
	}
	created, err := h.svc.Create(c.Request.Context(), userID, video)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusCreated, toVideoResponse(created))
}

func (h *VideoHandler) GetByID(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	video, err := h.svc.GetByID(c.Request.Context(), videoID)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, toVideoResponse(video))
}

func (h *VideoHandler) ListPublished(c *gin.Context) {
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListPublished(c.Request.Context(), cursor, limit)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	resp, err := toVideoListResponse(page)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, resp)
}
