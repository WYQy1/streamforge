package repository

import (
	"context"
	"errors"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

func (r *VideoRepository) Create(ctx context.Context, video *model.Video) error {
	return r.db.WithContext(ctx).Create(video).Error
}

// GetByID 把驱动层的"没查到"翻成业务错误，service 才不用 import gorm。
func (r *VideoRepository) GetByID(ctx context.Context, id uint64) (*model.Video, error) {
	var video model.Video
	err := r.db.WithContext(ctx).First(&video, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrVideoNotFound
	}
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) GetByIDForUpdate(ctx context.Context, tx *gorm.DB, id uint64) (*model.Video, error) {
	var video model.Video
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).First(&video, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrVideoNotFound
	}
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	if limit <= 0 {
		limit = 20
	}
	query := r.db.WithContext(ctx).Model(&model.Video{}).Where("status = ?", model.VideoStatusPublished)
	if cursor != nil {
		query = query.Where("created_at < ? OR (created_at = ? AND id < ?)", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}
	// make 而不是 var：没有数据时 Items 要是空切片而不是 nil，
	// 序列化出去是 [] 而不是 null，前端不用为两种情况写两套判断。
	videos := make([]model.Video, 0, limit+1)
	err := query.Order("created_at DESC, id DESC").Limit(limit + 1).Find(&videos).Error
	if err != nil {
		return pagination.Page[model.Video]{}, err
	}
	page := pagination.Page[model.Video]{
		HasMore: len(videos) > limit,
	}
	if page.HasMore {
		videos = videos[:limit]
	}
	page.Items = videos
	if len(videos) > 0 {
		lastVideo := videos[len(videos)-1]
		page.NextCursor = &pagination.Cursor{CreatedAt: lastVideo.CreatedAt, ID: lastVideo.ID}
	}
	return page, nil
}

func (r *VideoRepository) UpdateLikesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	result := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID).UpdateColumn("likes_count", gorm.Expr("likes_count + ?", delta))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.ErrVideoNotFound
	}
	return nil
}

func (r *VideoRepository) UpdateFavoritesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	result := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID).UpdateColumn("favorites_count", gorm.Expr("favorites_count + ?", delta))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.ErrVideoNotFound
	}
	return nil
}

func (r *VideoRepository) UpdateCommentsCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	result := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID).UpdateColumn("comments_count", gorm.Expr("comments_count + ?", delta))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.ErrVideoNotFound
	}
	return nil
}
