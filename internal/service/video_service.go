package service

import (
	"context"
	"strings"
	"unicode/utf8"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type VideoRepository interface {
	Create(ctx context.Context, video *model.Video) error
	GetByID(ctx context.Context, id uint64) (*model.Video, error)
	ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
	UpdateStatusIfPending(ctx context.Context, videoID uint64, status uint8, rejectReason *string) error

	UpdateLikesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error
	UpdateFavoritesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error
	UpdateCommentsCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error
}

type VideoService struct {
	videoRepo VideoRepository
}

func NewVideoService(videoRepo VideoRepository) *VideoService {
	return &VideoService{videoRepo: videoRepo}
}

// Create 返回落库后的视频：只读的 author 字段需要回查一次才有值，
// 否则创建接口返回的 author_nickname 是空串，和列表/详情对不上。
func (s *VideoService) Create(ctx context.Context, authorID uint64, video *model.Video) (*model.Video, error) {
	if video == nil || authorID == 0 {
		return nil, apperror.ErrInvalidVideo
	}
	video.Title = strings.TrimSpace(video.Title)
	if video.Title == "" || utf8.RuneCountInString(video.Title) > 255 {
		return nil, apperror.ErrInvalidVideoTitle
	}
	video.VideoURL = strings.TrimSpace(video.VideoURL)
	if video.VideoURL == "" || len(video.VideoURL) > 512 {
		return nil, apperror.ErrInvalidVideoURL
	}
	if video.CoverURL != nil {
		cover := strings.TrimSpace(*video.CoverURL)
		switch {
		case cover == "":
			video.CoverURL = nil
		case len(cover) > 512:
			return nil, apperror.ErrInvalidCoverURL
		default:
			video.CoverURL = &cover
		}
	}

	if video.Duration == 0 {
		return nil, apperror.ErrInvalidVideoDuration
	}
	video.AuthorID = authorID
	video.Status = model.VideoStatusPending
	video.LikesCount = 0
	video.FavoritesCount = 0
	video.CommentsCount = 0
	video.ViewsCount = 0
	// 审核留痕字段只由审核流程写入，创建时必须为空。
	video.RejectReason = nil
	video.ReviewedAt = nil
	if err := s.videoRepo.Create(ctx, video); err != nil {
		return nil, err
	}
	return s.videoRepo.GetByID(ctx, video.ID)
}

func (s *VideoService) GetByID(ctx context.Context, videoID uint64) (*model.Video, error) {
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return nil, err
	}
	if video.Status != model.VideoStatusPublished {
		return nil, apperror.ErrVideoUnavailable
	}
	return video, nil
}

func (s *VideoService) ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return s.videoRepo.ListPublished(ctx, cursor, limit)
}

func (s *VideoService) ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return s.videoRepo.ListPending(ctx, cursor, limit)
}

func (s *VideoService) Approve(ctx context.Context, videoID uint64) error {
	if videoID == 0 {
		return apperror.ErrInvalidVideo
	}
	return s.videoRepo.UpdateStatusIfPending(ctx, videoID, model.VideoStatusPublished, nil)
}

// Reject 允许带拒绝原因，方便作者知道为什么没过审。
func (s *VideoService) Reject(ctx context.Context, videoID uint64, reason *string) error {
	if videoID == 0 {
		return apperror.ErrInvalidVideo
	}
	if reason != nil {
		trimmed := strings.TrimSpace(*reason)
		if utf8.RuneCountInString(trimmed) > 255 {
			return apperror.ErrInvalidRejectReason
		}
		if trimmed == "" {
			reason = nil
		} else {
			reason = &trimmed
		}
	}
	return s.videoRepo.UpdateStatusIfPending(ctx, videoID, model.VideoStatusRejected, reason)
}
