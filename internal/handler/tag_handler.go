package handler

import (
	"context"
	"net/http"

	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
	"github.com/gin-gonic/gin"
)

type TagService interface {
	CreateTag(ctx context.Context, name string) (*model.Tag, error)
	DeleteTag(ctx context.Context, tagID uint64) error
	ListTags(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Tag], error)
	SetVideoTags(ctx context.Context, authorID, videoID uint64, tagIDs []uint64) ([]model.Tag, error)
	ListVideoTags(ctx context.Context, videoID uint64) ([]model.Tag, error)
	ListVideosByTag(ctx context.Context, tagID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type TagHandler struct {
	svc TagService
}

type createTagRequest struct {
	Name string `json:"name" binding:"required"`
}

type setVideoTagsRequest struct {
	TagIDs *[]uint64 `json:"tag_ids" binding:"required"`
}

func NewTagHandler(svc TagService) *TagHandler {
	return &TagHandler{svc: svc}
}

func (h *TagHandler) CreateTag(c *gin.Context) {
	var req createTagRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	tag, err := h.svc.CreateTag(c.Request.Context(), req.Name)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusCreated, toTagResponse(tag))
}

func (h *TagHandler) DeleteTag(c *gin.Context) {
	tagID, ok := lookupPathID(c, "id", "tag")
	if !ok {
		return
	}
	if err := h.svc.DeleteTag(c.Request.Context(), tagID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "tag deleted"})
}

func (h *TagHandler) ListTags(c *gin.Context) {
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListTags(c.Request.Context(), cursor, limit)
	respondPage(c, page, err, toTagListResponse)
}

func (h *TagHandler) SetVideoTags(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	var req setVideoTagsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	tags, err := h.svc.SetVideoTags(c.Request.Context(), userID, videoID, *req.TagIDs)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, dto.VideoTagListResponse{Items: toTagResponses(tags)})
}

func (h *TagHandler) ListVideoTags(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	tags, err := h.svc.ListVideoTags(c.Request.Context(), videoID)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, dto.VideoTagListResponse{Items: toTagResponses(tags)})
}

func (h *TagHandler) ListVideosByTag(c *gin.Context) {
	tagID, ok := lookupPathID(c, "id", "tag")
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListVideosByTag(c.Request.Context(), tagID, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}

func toTagResponse(t *model.Tag) dto.TagResponse {
	return dto.TagResponse{ID: t.ID, Name: t.Name, CreatedAt: t.CreatedAt}
}

func toTagResponses(tags []model.Tag) []dto.TagResponse {
	items := make([]dto.TagResponse, 0, len(tags))
	for i := range tags {
		items = append(items, toTagResponse(&tags[i]))
	}
	return items
}

func toTagListResponse(page pagination.Page[model.Tag]) (dto.TagListResponse, error) {
	nextCursor, err := encodeNextCursor(page.NextCursor)
	if err != nil {
		return dto.TagListResponse{}, err
	}
	return dto.TagListResponse{
		Items:      toTagResponses(page.Items),
		NextCursor: nextCursor,
		HasMore:    page.HasMore,
	}, nil
}
