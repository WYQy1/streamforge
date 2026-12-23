package handler

import (
	"context"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
)

type AdminVideoService interface {
	ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	Approve(ctx context.Context, videoID uint64) error
	Reject(ctx context.Context, videoID uint64, reason *string) error
}

type AdminVideoHandler struct {
	svc AdminVideoService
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

func (h *AdminVideoHandler) Approve(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	if err := h.svc.Approve(c.Request.Context(), videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video approved"})
}

// rejectVideoRequest 的 reason 是可选的：老客户端不带 body 也能拒绝，
// 只是作者看不到原因。
type rejectVideoRequest struct {
	Reason *string `json:"reason"`
}

func (h *AdminVideoHandler) Reject(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	var req rejectVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	if err := h.svc.Reject(c.Request.Context(), videoID, req.Reason); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video rejected"})
}
