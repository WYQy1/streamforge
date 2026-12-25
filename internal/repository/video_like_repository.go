package repository

import (
	"context"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"

	"gorm.io/gorm"
)

type VideoLikeRepository struct {
	db *gorm.DB
}

func NewVideoLikeRepository(db *gorm.DB) *VideoLikeRepository {
	return &VideoLikeRepository{db: db}
}

func (r *VideoLikeRepository) Create(ctx context.Context, tx *gorm.DB, like *model.VideoLike) error {
	return createRelation(ctx, tx, like, apperror.ErrDuplicateLike)
}

func (r *VideoLikeRepository) Delete(ctx context.Context, tx *gorm.DB, userID uint64, videoID uint64) (int64, error) {
	result := tx.WithContext(ctx).Where("user_id=? AND video_id=?", userID, videoID).Delete(&model.VideoLike{})
	if result.Error != nil {
		return 0, result.Error
	}
	return result.RowsAffected, nil
}

func (r *VideoLikeRepository) ListLikedVideos(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	limit = normalizeLimit(limit)
	query := applyKeyset(
		r.db.WithContext(ctx).
			Table("videos AS v").
			Select(videoWithAuthorSelect+", l.created_at AS liked_at").
			Joins("JOIN video_likes AS l ON l.video_id = v.id").
			Joins("JOIN users AS u ON u.id = v.author_id").
			Where("l.user_id = ? AND v.status = ? AND u.status = ?", userID, model.VideoStatusPublished, model.UserStatusActive),
		"l.created_at", "v.id", cursor, keysetDesc,
	)
	videos := make([]model.Video, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&videos).Error; err != nil {
		return pagination.Page[model.Video]{}, err
	}
	return buildPage(videos, limit, func(v model.Video) pagination.Cursor {
		return pagination.Cursor{CreatedAt: v.LikedAt, ID: v.ID}
	}), nil
}

func createRelation(ctx context.Context, tx *gorm.DB, row any, dupErr error) error {
	if err := tx.WithContext(ctx).Create(row).Error; err != nil {
		if apperror.IsDuplicateKeyError(err) {
			return dupErr
		}
		return err
	}
	return nil
}
