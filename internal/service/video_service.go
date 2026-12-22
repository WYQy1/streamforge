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

const defaultVideoPageSize = 20

type VideoRepository interface {
	Create(ctx context.Context, video *model.Video) error
	GetByID(ctx context.Context, id uint64) (*model.Video, error)
	GetByIDForUpdate(ctx context.Context, tx *gorm.DB, id uint64) (*model.Video, error)
	ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)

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

func (s *VideoService) Create(ctx context.Context, authorID uint64, video *model.Video) error {
	if video == nil || authorID == 0 {
		return apperror.ErrInvalidVideo
	}
	video.Title = strings.TrimSpace(video.Title)
	if video.Title == "" || utf8.RuneCountInString(video.Title) > 255 {
		return apperror.ErrInvalidVideoTitle
	}
	video.VideoURL = strings.TrimSpace(video.VideoURL)
	if video.VideoURL == "" {
		return apperror.ErrInvalidVideoURL
	}

	if video.Duration == 0 {
		return apperror.ErrInvalidVideoDuration
	}
	video.AuthorID = authorID
	video.Status = model.VideoStatusPending
	video.LikesCount = 0
	video.FavoritesCount = 0
	video.CommentsCount = 0
	video.ViewsCount = 0
	return s.videoRepo.Create(ctx, video)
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
	if limit <= 0 {
		limit = defaultVideoPageSize
	}
	return s.videoRepo.ListPublished(ctx, cursor, limit)
}
