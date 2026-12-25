package repository

import (
	"context"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type VideoFavoriteRepository struct {
	db *gorm.DB
}

func NewVideoFavoriteRepository(db *gorm.DB) *VideoFavoriteRepository {
	return &VideoFavoriteRepository{db: db}
}

func (r *VideoFavoriteRepository) Create(ctx context.Context, tx *gorm.DB, favorite *model.VideoFavorite) error {
	return createRelation(ctx, tx, favorite, apperror.ErrDuplicateFavorite)
}

func (r *VideoFavoriteRepository) Delete(ctx context.Context, tx *gorm.DB, userID, videoID uint64) (int64, error) {
	result := tx.WithContext(ctx).Where("user_id=? AND video_id=?", userID, videoID).Delete(&model.VideoFavorite{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (r *VideoFavoriteRepository) ListFavoritedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	limit = normalizeLimit(limit)
	query := applyKeyset(
		r.db.WithContext(ctx).
			Table("videos AS v").
			Select(videoWithAuthorSelect+", f.created_at AS favorited_at").
			Joins("JOIN video_favorites AS f ON f.video_id = v.id").
			Joins("JOIN users AS u ON u.id = v.author_id").
			Where("f.user_id = ? AND v.status = ? AND u.status = ?", userID, model.VideoStatusPublished, model.UserStatusActive),
		"f.created_at", "v.id", cursor, keysetDesc,
	)
	videos := make([]model.Video, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&videos).Error; err != nil {
		return pagination.Page[model.Video]{}, err
	}
	return buildPage(videos, limit, func(v model.Video) pagination.Cursor {
		return pagination.Cursor{CreatedAt: v.FavoritedAt, ID: v.ID}
	}), nil
}
