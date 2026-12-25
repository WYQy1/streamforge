package repository

import (
	"context"

	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type ReviewRepository struct {
	db *gorm.DB
}

func NewReviewRepository(db *gorm.DB) *ReviewRepository {
	return &ReviewRepository{db: db}
}

// Create 只插入流水。传 tx 时由外层事务保证与状态变更同生共死。
func (r *ReviewRepository) Create(ctx context.Context, tx *gorm.DB, review *model.VideoReview) error {
	return tx.WithContext(ctx).Create(review).Error
}

func (r *ReviewRepository) CountByVideoAndAction(ctx context.Context, tx *gorm.DB, videoID uint64, action string) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.VideoReview{}).
		Where("video_id = ? AND action = ?", videoID, action).
		Count(&count).Error
	return count, err
}

func (r *ReviewRepository) ListByVideoID(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoReview], error) {
	limit = normalizeLimit(limit)
	query := r.db.WithContext(ctx).
		Model(&model.VideoReview{}).
		Where("video_id = ?", videoID)
	query = applyKeyset(query, "created_at", "id", cursor, keysetDesc)
	items := make([]model.VideoReview, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&items).Error; err != nil {
		return pagination.Page[model.VideoReview]{}, err
	}
	return buildPage(items, limit, func(v model.VideoReview) pagination.Cursor {
		return pagination.Cursor{CreatedAt: v.CreatedAt, ID: v.ID}
	}), nil
}
