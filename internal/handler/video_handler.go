package handler

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"github.com/WYQy1/streamforge/internal/response"
	"github.com/WYQy1/streamforge/internal/service"
)

type VideoService interface {
	Create(ctx context.Context, authorID uint64, video *model.Video) (*model.Video, error)
	GetByID(ctx context.Context, videoID uint64) (*model.Video, error)
	Update(ctx context.Context, authorID, videoID uint64, input service.UpdateVideoInput) (*model.Video, error)
	Resubmit(ctx context.Context, authorID, videoID uint64) error
	RestoreDeleted(ctx context.Context, authorID, videoID uint64) error
	ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	Delete(ctx context.Context, videoID, authorID uint64) error
	IncrementViews(ctx context.Context, videoID uint64, viewerKey string) (bool, error)
	ListRecommended(ctx context.Context, cursor *pagination.ScoreCursor, limit int) (pagination.RankedPage[model.Video], error)
	ListPublishedByAuthor(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListMine(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListDeleted(ctx context.Context, authorID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	SearchPublished(ctx context.Context, keyword string, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type VideoHandler struct {
	svc VideoService
}

type createVideoRequest struct {
	Title       string  `json:"title" binding:"required"`
	Description *string `json:"description"`
	VideoURL    string  `json:"video_url" binding:"required"`
	CoverURL    *string `json:"cover_url"`
	Duration    uint32  `json:"duration" binding:"required"`
}

type updateVideoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	VideoURL    *string `json:"video_url"`
	CoverURL    *string `json:"cover_url"`
}

func NewVideoHandler(svc VideoService) *VideoHandler {
	return &VideoHandler{svc: svc}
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
	respondPage(c, page, err, toVideoListResponse)
}

func (h *VideoHandler) ListFollowing(c *gin.Context) {
	userID, ok := requireUserID(c)
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListFollowing(c.Request.Context(), userID, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}

func (h *VideoHandler) Delete(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), videoID, userID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, "delete video success")
}

func (h *VideoHandler) IncrementViews(c *gin.Context) {
	videoID, ok := lookupPathID(c, "id", "video")
	if !ok {
		return
	}
	counted, err := h.svc.IncrementViews(c.Request.Context(), videoID, viewerKey(c))
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"view_counted": counted})
}

// Update 编辑自己的待审/已拒绝视频内容。
func (h *VideoHandler) Update(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	var req updateVideoRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, http.StatusBadRequest, response.CodeInvalidParam, "invalid request")
		return
	}
	updated, err := h.svc.Update(c.Request.Context(), userID, videoID, service.UpdateVideoInput{
		Title: req.Title, Description: req.Description, VideoURL: req.VideoURL, CoverURL: req.CoverURL,
	})
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, toVideoResponse(updated))
}

// Resubmit 被拒视频重新提交审核。
func (h *VideoHandler) Resubmit(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.svc.Resubmit(c.Request.Context(), userID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video resubmitted", "status": model.VideoStatusPending})
}

// RestoreDeleted 作者恢复自己软删且仍在保留期内的视频。
func (h *VideoHandler) RestoreDeleted(c *gin.Context) {
	userID, videoID, ok := requireUserAndVideoID(c)
	if !ok {
		return
	}
	if err := h.svc.RestoreDeleted(c.Request.Context(), userID, videoID); err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, gin.H{"message": "video restored to pending", "status": model.VideoStatusPending})
}

func (h *VideoHandler) ListRecommended(c *gin.Context) {
	limit, cursor, ok := parseRankedPagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListRecommended(c.Request.Context(), cursor, limit)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	nextCursor, err := encodeNextScoreCursor(page.NextCursor)
	if err != nil {
		response.ResponseError(c, err)
		return
	}
	response.Ok(c, http.StatusOK, dto.VideoListResponse{Items: toVideoItems(page.Items), NextCursor: nextCursor, HasMore: page.HasMore})
}

func (h *VideoHandler) ListPublishedByAuthor(c *gin.Context) {
	authorID, ok := lookupPathID(c, "id", "user")
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListPublishedByAuthor(c.Request.Context(), authorID, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}

// 谁在操作？使用 UserID。  哪次登录在操作？使用 SessionID
func (h *VideoHandler) ListMine(c *gin.Context) {
	authorID, ok := getCurrentUserID(c)
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListMine(c.Request.Context(), authorID, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}

// ListDeleted 作者回收站：查看自己的已软删视频（updated_at 为软删时间）。
func (h *VideoHandler) ListDeleted(c *gin.Context) {
	authorID, ok := requireUserID(c)
	if !ok {
		return
	}
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.ListDeleted(c.Request.Context(), authorID, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}

func (h *VideoHandler) Search(c *gin.Context) {
	keyword := c.Query("q")
	limit, cursor, ok := parsePagination(c)
	if !ok {
		return
	}
	page, err := h.svc.SearchPublished(c.Request.Context(), keyword, cursor, limit)
	respondPage(c, page, err, toVideoListResponse)
}

func toVideoResponse(v *model.Video) dto.VideoResponse {
	return dto.VideoResponse{
		ID: v.ID, AuthorID: v.AuthorID,
		AuthorNickname: v.AuthorNickname, AuthorAvatarURL: v.AuthorAvatarURL,
		Title: v.Title, Description: v.Description, VideoURL: v.VideoURL,
		CoverURL: v.CoverURL, Duration: v.Duration, Status: v.Status,
		RejectReason:  v.RejectReason,
		RemovedReason: v.RemovedReason,
		ReviewedAt:    v.ReviewedAt,
		LikesCount:    v.LikesCount, FavoritesCount: v.FavoritesCount,
		CommentsCount: v.CommentsCount, ViewsCount: v.ViewsCount,
		CreatedAt: v.CreatedAt, UpdatedAt: v.UpdatedAt,
	}
}

func toVideoListResponse(page pagination.Page[model.Video]) (dto.VideoListResponse, error) {
	nextCursor, err := encodeNextCursor(page.NextCursor)
	if err != nil {
		return dto.VideoListResponse{}, err
	}
	return dto.VideoListResponse{Items: toVideoItems(page.Items), NextCursor: nextCursor, HasMore: page.HasMore}, nil
}

func toVideoItems(items []model.Video) []dto.VideoResponse {
	resp := make([]dto.VideoResponse, 0, len(items))
	for i := range items {
		resp = append(resp, toVideoResponse(&items[i]))
	}
	return resp
}

// viewerKey 生成去重口径标识：登录用户按 user_id，未登录按 IP + User-Agent 哈希（不落明文 IP）。
func viewerKey(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(uint64); ok && id != 0 {
			return "u:" + strconv.FormatUint(id, 10)
		}
	}
	sum := sha256.Sum256([]byte(c.ClientIP() + "|" + c.GetHeader("User-Agent")))
	return "ip:" + hex.EncodeToString(sum[:])
}
