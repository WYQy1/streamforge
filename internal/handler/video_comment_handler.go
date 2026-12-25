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

type VideoCommentService interface {
	Create(ctx context.Context, userID uint64, comment *model.VideoComment) (dto.CommentItem, error)
	Delete(ctx context.Context, commentID, userID uint64) error
	GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error)
	GetReplies(ctx context.Context, videoID, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error)
}

type VideoCommentHandler struct {
	commentSvc VideoCommentService
}

type createCommentRequest struct {
	ParentID      *uint64 `json:"parent_id"`
	ReplyToUserID *uint64 `json:"reply_to_user_id"`
	Content       string  `json:"content" binding:"required"`
}

func NewVideoCommentHandler(commentSvc VideoCommentService) *VideoCommentHandler {
	return &VideoCommentHandler{commentSvc: commentSvc}
}

func (vc *VideoCommentHandler) Create(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	var req createCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "bad request")
		return
	}
	comment := &model.VideoComment{VideoID: videoID, ParentID: req.ParentID, ReplyToUserID: req.ReplyToUserID, Content: req.Content}
	item, err := vc.commentSvc.Create(c.Request.Context(), userID, comment)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusCreated, item)
}

func (vc *VideoCommentHandler) GetComments(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := vc.commentSvc.GetComments(c.Request.Context(), videoID, cursor, limit)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	writeCommentPage(c, page)
}

// GetReplies 路由为 /videos/:id/comments/:comment_id/replies，
// :id 是视频 ID，:comment_id 才是父评论 ID。
func (vc *VideoCommentHandler) GetReplies(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	parentID, ok := lookupPathID(c, "comment_id", "comment")
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := vc.commentSvc.GetReplies(c.Request.Context(), videoID, parentID, cursor, limit)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	writeCommentPage(c, page)
}

func (vc *VideoCommentHandler) Delete(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	commentID, ok := lookupPathID(c, "id", "comment")
	if !ok {
		return
	}
	if err := vc.commentSvc.Delete(c.Request.Context(), commentID, userID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "delete comment success")
}

func writeCommentPage(c *gin.Context, page pagination.Page[dto.CommentItem]) {
	nextCursor, err := encodeNextCursor(page.NextCursor)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	items := page.Items
	if items == nil {
		items = []dto.CommentItem{}
	}
	response.Ok(c, http.StatusOK, dto.CommentListResponse{Items: items, NextCursor: nextCursor, HasMore: page.HasMore})
}
