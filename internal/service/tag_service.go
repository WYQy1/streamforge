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

const maxVideoTags = 10

type TagRepository interface {
	Create(ctx context.Context, tag *model.Tag) error
	GetByID(ctx context.Context, id uint64) (*model.Tag, error)
	List(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Tag], error)
	ListByIDs(ctx context.Context, ids []uint64) ([]model.Tag, error)
	ListByVideoID(ctx context.Context, videoID uint64) ([]model.Tag, error)
	Delete(ctx context.Context, tx *gorm.DB, tagID uint64) error
	SetVideoTags(ctx context.Context, tx *gorm.DB, videoID uint64, tagIDs []uint64) error
	ListPublishedByTag(ctx context.Context, tagID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error)
}

type TagService struct {
	tagRepo   TagRepository
	videoRepo VideoReader
	txManager TransactionManager
}

func NewTagService(tagRepo TagRepository, videoRepo VideoReader, txManager TransactionManager) *TagService {
	return &TagService{tagRepo: tagRepo, videoRepo: videoRepo, txManager: txManager}
}

func (s *TagService) CreateTag(ctx context.Context, name string) (*model.Tag, error) {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 64 {
		return nil, apperror.ErrInvalidTagName
	}
	tag := &model.Tag{Name: name}
	if err := s.tagRepo.Create(ctx, tag); err != nil {
		return nil, err
	}
	return tag, nil
}

func (s *TagService) DeleteTag(ctx context.Context, tagID uint64) error {
	if tagID == 0 {
		return apperror.ErrTagNotFound
	}
	return s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		return s.tagRepo.Delete(ctx, tx, tagID)
	})
}

func (s *TagService) ListTags(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Tag], error) {
	return s.tagRepo.List(ctx, cursor, limit)
}

func (s *TagService) SetVideoTags(ctx context.Context, authorID, videoID uint64, tagIDs []uint64) ([]model.Tag, error) {
	tagIDs, err := normalizeTagIDs(tagIDs)
	if err != nil {
		return nil, err
	}
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return nil, err
	}
	if video.AuthorID != authorID {
		return nil, apperror.ErrForbidden
	}
	if video.Status != model.VideoStatusPending && video.Status != model.VideoStatusRejected {
		return nil, apperror.ErrVideoNotEditable
	}
	if len(tagIDs) > 0 {
		tags, err := s.tagRepo.ListByIDs(ctx, tagIDs)
		if err != nil {
			return nil, err
		}
		if len(tags) != len(tagIDs) {
			return nil, apperror.ErrTagNotFound
		}
	}
	if err := s.txManager.Transaction(ctx, func(tx *gorm.DB) error {
		return s.tagRepo.SetVideoTags(ctx, tx, videoID, tagIDs)
	}); err != nil {
		return nil, err
	}
	return s.tagRepo.ListByVideoID(ctx, videoID)
}

func (s *TagService) ListVideoTags(ctx context.Context, videoID uint64) ([]model.Tag, error) {
	video, err := s.videoRepo.GetByID(ctx, videoID)
	if err != nil {
		return nil, err
	}
	if !canReadPublishedVideo(video) {
		return nil, apperror.ErrVideoUnavailable
	}
	return s.tagRepo.ListByVideoID(ctx, videoID)
}

func (s *TagService) ListVideosByTag(ctx context.Context, tagID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	if _, err := s.tagRepo.GetByID(ctx, tagID); err != nil {
		return pagination.Page[model.Video]{}, err
	}
	return s.tagRepo.ListPublishedByTag(ctx, tagID, cursor, limit)
}

func normalizeTagIDs(ids []uint64) ([]uint64, error) {
	seen := make(map[uint64]struct{}, len(ids))
	unique := make([]uint64, 0, len(ids))
	for _, id := range ids {
		if id == 0 {
			return nil, apperror.ErrInvalidVideoTags
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) > maxVideoTags {
		return nil, apperror.ErrInvalidVideoTags
	}
	return unique, nil
}
