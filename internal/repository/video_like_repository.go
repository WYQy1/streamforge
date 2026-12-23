package repository

import (
	"context"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"

	"gorm.io/gorm"
)

type VideoLikeRepository struct {
	db *gorm.DB
}

func NewVideoLikeRepository(db *gorm.DB) *VideoLikeRepository {
	return &VideoLikeRepository{db: db}
}

func (r *VideoLikeRepository) Create(ctx context.Context, tx *gorm.DB, like *model.VideoLike) error {
	err := tx.WithContext(ctx).Create(like).Error
	if err != nil {
		if apperror.IsDuplicateKeyError(err) {
			return apperror.ErrDuplicateLike
		}
		return err
	}
	return nil
}

func (r *VideoLikeRepository) Delete(ctx context.Context, tx *gorm.DB, userID uint64, videoID uint64) (int64, error) {
	result := tx.WithContext(ctx).Where("user_id=? AND video_id=?", userID, videoID).Delete(&model.VideoLike{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
