package repository

import (
	"context"
	"errors"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type VideoCommentRepository struct {
	db *gorm.DB
}

func NewVideoCommentRepository(db *gorm.DB) *VideoCommentRepository {
	return &VideoCommentRepository{db: db}
}

func (r *VideoCommentRepository) Create(ctx context.Context, tx *gorm.DB, comment *model.VideoComment) error {
	return tx.WithContext(ctx).Create(comment).Error
}

func (r *VideoCommentRepository) GetByID(ctx context.Context, id uint64) (*model.VideoComment, error) {
	var video model.VideoComment
	err := r.db.WithContext(ctx).First(&video, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrCommentNotFound
	}
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *VideoCommentRepository) Delete(ctx context.Context, tx *gorm.DB, commentID, userID uint64) error {
	result := tx.WithContext(ctx).
		Model(&model.VideoComment{}).
		Where("id = ? AND user_id = ? AND status = ?", commentID, userID, model.CommentStatusActive).
		Updates(map[string]interface{}{"status": model.CommentStatusDeleted})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.ErrCommentNotFound
	}
	return nil
}
func (r *VideoCommentRepository) GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error) {
	if limit <= 0 {
		limit = 20
	}
	query := r.db.WithContext(ctx).Model(&model.VideoComment{}).Where("status = ? AND video_id=?  AND parent_id IS NULL", model.CommentStatusActive, videoID)
	if cursor != nil {
		query = query.Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}
	comments := make([]model.VideoComment, 0, limit+1)
	err := query.Order("created_at DESC, id DESC").Limit(limit + 1).Find(&comments).Error
	if err != nil {
		return pagination.Page[model.VideoComment]{}, err
	}
	page := pagination.Page[model.VideoComment]{
		HasMore: len(comments) > limit,
	}
	if page.HasMore {
		comments = comments[:limit]
	}
	page.Items = comments
	if len(comments) > 0 {
		lastComment := comments[len(comments)-1]
		page.NextCursor = &pagination.Cursor{CreatedAt: lastComment.CreatedAt, ID: lastComment.ID}
	}
	return page, nil
}

func (r *VideoCommentRepository) GetReplies(ctx context.Context, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[model.VideoComment], error) {
	if limit <= 0 {
		limit = 20
	}
	query := r.db.WithContext(ctx).Model(&model.VideoComment{}).
		Where("status = ? AND parent_id = ?", model.CommentStatusActive, parentID)
	if cursor != nil {
		query = query.Where("(created_at < ? OR (created_at = ? AND id < ?))", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}
	comments := make([]model.VideoComment, 0, limit+1)
	if err := query.Order("created_at DESC, id DESC").Limit(limit + 1).Find(&comments).Error; err != nil {
		return pagination.Page[model.VideoComment]{}, err
	}
	page := pagination.Page[model.VideoComment]{HasMore: len(comments) > limit}
	if page.HasMore {
		comments = comments[:limit]
	}
	page.Items = comments
	if len(comments) > 0 {
		lastComment := comments[len(comments)-1]
		page.NextCursor = &pagination.Cursor{CreatedAt: lastComment.CreatedAt, ID: lastComment.ID}
	}
	return page, nil
}
