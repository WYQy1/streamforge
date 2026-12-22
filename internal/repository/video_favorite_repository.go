package repository

import (
	"context"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"

	"gorm.io/gorm"
)

type VideoFavoriteRepository struct {
	db *gorm.DB
}

func NewVideoFavoriteRepository(db *gorm.DB) *VideoFavoriteRepository {
	return &VideoFavoriteRepository{db: db}
}

func (r *VideoFavoriteRepository) Create(ctx context.Context, tx *gorm.DB, favorite *model.VideoFavorite) error {
	err := tx.WithContext(ctx).Create(favorite).Error
	if err != nil {
		if apperror.IsDuplicateKeyError(err) {
			return apperror.ErrDuplicateFavorite
		}
		return err
	}
	return nil
}

func (r *VideoFavoriteRepository) Delete(ctx context.Context, tx *gorm.DB, userID, videoID uint64) (int64, error) {
	result := tx.WithContext(ctx).Where("user_id=? AND video_id=?", userID, videoID).Delete(&model.VideoFavorite{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}
