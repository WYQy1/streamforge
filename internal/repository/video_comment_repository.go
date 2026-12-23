package repository

import (
	"context"
	"errors"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/dto"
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
	var comment model.VideoComment
	err := r.db.WithContext(ctx).First(&comment, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrCommentNotFound
	}
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// Delete 只做软删除，权限（评论作者 / 视频作者 / 管理员）由 service 判定后放行。
func (r *VideoCommentRepository) Delete(ctx context.Context, tx *gorm.DB, commentID uint64) error {
	result := tx.WithContext(ctx).
		Model(&model.VideoComment{}).
		Where("id = ? AND status = ?", commentID, model.CommentStatusActive).
		Updates(map[string]interface{}{"status": model.CommentStatusDeleted})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return apperror.ErrCommentNotFound
	}
	return nil
}

// DeleteRepliesByParentID 软删除某条顶层评论下的全部活跃回复，返回被删除的条数。
func (r *VideoCommentRepository) DeleteRepliesByParentID(ctx context.Context, tx *gorm.DB, parentID uint64) (int64, error) {
	result := tx.WithContext(ctx).
		Model(&model.VideoComment{}).
		Where("parent_id = ? AND status = ?", parentID, model.CommentStatusActive).
		Updates(map[string]interface{}{"status": model.CommentStatusDeleted})
	return result.RowsAffected, result.Error
}

const commentItemSelect = "c.id, c.video_id, c.parent_id, c.user_id, c.content, c.created_at, c.updated_at, " +
	"u.nickname AS author_nickname, u.avatar_url AS author_avatar_url"

// GetItemByID 按评论 ID 取对外结构（含作者昵称头像），用于创建成功后直接返回给客户端。
func (r *VideoCommentRepository) GetItemByID(ctx context.Context, id uint64) (dto.CommentItem, error) {
	var item dto.CommentItem
	err := r.db.WithContext(ctx).
		Table("video_comments AS c").
		Select(commentItemSelect).
		Joins("JOIN users AS u ON u.id = c.user_id").
		Where("c.id = ?", id).
		Take(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return dto.CommentItem{}, apperror.ErrCommentNotFound
	}
	if err != nil {
		return dto.CommentItem{}, err
	}
	return item, nil
}

func (r *VideoCommentRepository) GetComments(ctx context.Context, videoID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error) {
	// 顶层评论是最新在前。
	return r.listCommentItems(ctx, cursor, limit, keysetDesc, func(q *gorm.DB) *gorm.DB {
		return q.Where("c.status = ? AND c.video_id = ? AND c.parent_id IS NULL", model.CommentStatusActive, videoID)
	})
}

func (r *VideoCommentRepository) GetReplies(ctx context.Context, parentID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.CommentItem], error) {
	// 回复按对话顺序正序读，旧的在前。
	return r.listCommentItems(ctx, cursor, limit, keysetAsc, func(q *gorm.DB) *gorm.DB {
		return q.Where("c.status = ? AND c.parent_id = ?", model.CommentStatusActive, parentID)
	})
}

// listCommentItems 只负责公共的取列、关联作者和分页，筛选条件由调用方通过 scope 传入。
func (r *VideoCommentRepository) listCommentItems(ctx context.Context, cursor *pagination.Cursor, limit int, order keysetOrder, scope func(*gorm.DB) *gorm.DB) (pagination.Page[dto.CommentItem], error) {
	limit = normalizeLimit(limit)
	query := r.db.WithContext(ctx).Table("video_comments AS c").
		Select(commentItemSelect).
		Joins("JOIN users AS u ON u.id = c.user_id")
	query = applyKeyset(scope(query), "c.created_at", "c.id", cursor, order)

	items := make([]dto.CommentItem, 0, limit+1)
	if err := query.Limit(limit + 1).Scan(&items).Error; err != nil {
		return pagination.Page[dto.CommentItem]{}, err
	}
	return buildPage(items, limit, func(item dto.CommentItem) pagination.Cursor {
		return pagination.Cursor{CreatedAt: item.CreatedAt, ID: item.ID}
	}), nil
}
