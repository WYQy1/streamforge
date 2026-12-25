package handler

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type AdminVideoService interface {
	ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	Approve(ctx context.Context, reviewerID, videoID uint64) error
	Reject(ctx context.Context, reviewerID, videoID uint64, reasonCode, reason *string) error
	Remove(ctx context.Context, adminID, videoID uint64, reason string) error
	RestoreRemoved(ctx context.Context, adminID, videoID uint64, reason *string) error
	ListReviews(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoReview], error)
}

type AdminVideoHandler struct {
	svc AdminVideoService
}

// rejectVideoRequest 的 reason / reason_code 均可选；reason_code 传入时必须属于枚举集合。
type rejectVideoRequest struct {
	ReasonCode *string `json:"reason_code"`
	Reason     *string `json:"reason"`
}

type videoReasonRequest struct {
	Reason *string `json:"reason"`
}

func NewAdminVideoHandler(svc AdminVideoService) *AdminVideoHandler {
	return &AdminVideoHandler{svc: svc}
}

func (h *AdminVideoHandler) ListPending(c *gin.Context) {
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListPending(c.Request.Context(), cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}

func (h *AdminVideoHandler) Approve(c *gin.Context) {
	reviewerID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.svc.Approve(c.Request.Context(), reviewerID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video approved"})
}

func (h *AdminVideoHandler) Reject(c *gin.Context) {
	reviewerID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	var req rejectVideoRequest
	if !bindOptionalJSON(c, &req) {
		return
	}
	if err := h.svc.Reject(c.Request.Context(), reviewerID, videoID, req.ReasonCode, req.Reason); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video rejected"})
}

// Remove 平台下架已发布视频（removed），原因必填。
func (h *AdminVideoHandler) Remove(c *gin.Context) {
	adminID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	var req videoReasonRequest
	if !bindOptionalJSON(c, &req) {
		return
	}
	reason := ""
	if req.Reason != nil {
		reason = *req.Reason
	}
	if err := h.svc.Remove(c.Request.Context(), adminID, videoID, reason); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video removed", "status": model.VideoStatusRemoved})
}

// Restore 恢复被平台下架的视频（申诉通过后，removed -> published）。
func (h *AdminVideoHandler) Restore(c *gin.Context) {
	adminID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	var req videoReasonRequest
	if !bindOptionalJSON(c, &req) {
		return
	}
	if err := h.svc.RestoreRemoved(c.Request.Context(), adminID, videoID, req.Reason); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video restored to published", "status": model.VideoStatusPublished})
}

// ListReviews 分页查看某视频的审核流水（limit/cursor）。
func (h *AdminVideoHandler) ListReviews(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListReviews(c.Request.Context(), videoID, cursor, limit)
	respondPage(c, page, err, toVideoReviewListResponse)
}

func toVideoReviewListResponse(page pagination.Page[model.VideoReview]) (dto.VideoReviewListResponse, error) {
	nextCursor, err := encodeNextCursor(page.NextCursor)
	if err != nil {
		return dto.VideoReviewListResponse{}, err
	}
	items := make([]dto.VideoReviewResponse, 0, len(page.Items))
	for _, r := range page.Items {
		items = append(items, dto.VideoReviewResponse{
			ID: r.ID, VideoID: r.VideoID, ReviewerID: r.ReviewerID, ReviewerType: r.ReviewerType,
			Action: r.Action, ReasonCode: r.ReasonCode, Reason: r.Reason, CreatedAt: r.CreatedAt,
		})
	}
	return dto.VideoReviewListResponse{Items: items, NextCursor: nextCursor, HasMore: page.HasMore}, nil
}

// bindOptionalJSON 解析可选请求体：允许空 body（EOF），其他 JSON 格式错误写出 400 并返回 false。
func bindOptionalJSON(c *gin.Context, dst any) bool {
	if err := c.ShouldBindJSON(dst); err != nil && !errors.Is(err, io.EOF) {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return false
	}
	return true
}
