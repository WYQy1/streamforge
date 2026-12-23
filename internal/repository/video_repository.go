package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/WYQy1/streamforge/internal/apperror"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type VideoRepository struct {
	db *gorm.DB
}

func NewVideoRepository(db *gorm.DB) *VideoRepository {
	return &VideoRepository{db: db}
}

// videoWithAuthorSelect 是列表与详情统一的取列：视频自身字段 + 作者昵称头像，
// 避免前端拿到一条视频后再逐条请求作者信息。
const videoWithAuthorSelect = "v.*, u.nickname AS author_nickname, u.avatar_url AS author_avatar_url"

// GetByID 把驱动层的"没查到"翻成业务错误，service 才不用 import gorm。
// 同时带出作者信息；查询走 LEFT JOIN 之外的 INNER JOIN 是有意的：
// author_id 始终指向存在的用户，缺失即数据异常，不该静默返回空作者。
func (r *VideoRepository) GetByID(ctx context.Context, id uint64) (*model.Video, error) {
	var video model.Video
	err := r.db.WithContext(ctx).
		Table("videos AS v").
		Select(videoWithAuthorSelect).
		Joins("JOIN users AS u ON u.id = v.author_id").
		Where("v.id = ?", id).
		Take(&video).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperror.ErrVideoNotFound
	}
	if err != nil {
		return nil, err
	}
	return &video, nil
}

func (r *VideoRepository) Create(ctx context.Context, video *model.Video) error {
	return r.db.WithContext(ctx).Create(video).Error
}

// defaultListLimit 是各列表查询在未显式指定 limit 时的默认条数。
const defaultListLimit = 20

// normalizeLimit 把非法或未指定的 limit 兜底成默认值。
func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultListLimit
	}
	return limit
}

// keysetOrder 决定游标比较方向和排序方向，两者必须一致，否则会跳数据。
type keysetOrder int

const (
	keysetDesc keysetOrder = iota // 新的在前：主feed、审核列表、关注列表
	keysetAsc                     // 旧的在前：评论回复按对话顺序读
)

// applyKeyset 给查询追加 keyset 分页条件，并按 (timeCol, idCol) 排序。
// 列名由各 repository 以常量形式传入（如 "created_at"、"uf.created_at"），不接受外部输入。
func applyKeyset(query *gorm.DB, timeCol, idCol string, cursor *pagination.Cursor, order keysetOrder) *gorm.DB {
	ascending := order == keysetAsc
	if cursor != nil {
		if ascending {
			query = query.Where(
				"("+timeCol+" > ? OR ("+timeCol+" = ? AND "+idCol+" > ?))",
				cursor.CreatedAt, cursor.CreatedAt, cursor.ID,
			)
		} else {
			query = query.Where(
				"("+timeCol+" < ? OR ("+timeCol+" = ? AND "+idCol+" < ?))",
				cursor.CreatedAt, cursor.CreatedAt, cursor.ID,
			)
		}
	}
	if ascending {
		return query.Order(timeCol + " ASC, " + idCol + " ASC")
	}
	return query.Order(timeCol + " DESC, " + idCol + " DESC")
}

// buildPage 把多取一条的结果裁成 limit 条，并用最后一条生成下一页游标。
func buildPage[T any](items []T, limit int, key func(T) pagination.Cursor) pagination.Page[T] {
	page := pagination.Page[T]{HasMore: len(items) > limit}
	if page.HasMore {
		items = items[:limit]
		last := key(items[len(items)-1])
		page.NextCursor = &last
	}
	page.Items = items
	return page
}

func (r *VideoRepository) ListPublished(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return r.listByStatus(ctx, model.VideoStatusPublished, cursor, limit)
}

// ListPending 分页查询待审核视频。
func (r *VideoRepository) ListPending(ctx context.Context, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	return r.listByStatus(ctx, model.VideoStatusPending, cursor, limit)
}

func (r *VideoRepository) listByStatus(ctx context.Context, status uint8, cursor *pagination.Cursor, limit int) (pagination.Page[model.Video], error) {
	limit = normalizeLimit(limit)
	// 关联 users 后 id/status/created_at 在三张表里重名，必须统一带 v. 前缀。
	query := applyKeyset(
		r.db.WithContext(ctx).
			Table("videos AS v").
			Select(videoWithAuthorSelect).
			Joins("JOIN users AS u ON u.id = v.author_id").
			Where("v.status = ?", status),
		"v.created_at", "v.id", cursor, keysetDesc,
	)
	videos := make([]model.Video, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&videos).Error; err != nil {
		return pagination.Page[model.Video]{}, err
	}
	return buildPage(videos, limit, func(v model.Video) pagination.Cursor {
		return pagination.Cursor{CreatedAt: v.CreatedAt, ID: v.ID}
	}), nil
}

// UpdateStatusIfPending 只允许更新仍处于待审核状态的视频，并记录审核时间。
// 只有拒绝时保留 reject_reason，通过时清空，避免旧原因残留在已发布视频上。
func (r *VideoRepository) UpdateStatusIfPending(ctx context.Context, videoID uint64, status uint8, rejectReason *string) error {
	updates := map[string]any{
		"status":        status,
		"reviewed_at":   time.Now(),
		"reject_reason": nil,
	}
	if status == model.VideoStatusRejected && rejectReason != nil {
		updates["reject_reason"] = *rejectReason
	}
	result := r.db.WithContext(ctx).
		Model(&model.Video{}).
		Where("id = ? AND status = ?", videoID, model.VideoStatusPending).
		Updates(updates)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		_, err := r.GetByID(ctx, videoID)
		if err != nil {
			return err
		}
		return apperror.ErrVideoNotPending
	}
	return nil
}

// videoCounterColumns 是 updateCounter 允许更新的计数字段白名单，列名会拼进 SQL，必须先校验。
var videoCounterColumns = map[string]struct{}{"likes_count": {}, "favorites_count": {}, "comments_count": {}, "views_count": {}}

// updateCounter 原子增减视频的计数字段；减到负数前先做下界保护，避免无符号列下溢。
func (r *VideoRepository) updateCounter(ctx context.Context, tx *gorm.DB, videoID uint64, column string, delta int64) error {
	if _, ok := videoCounterColumns[column]; !ok {
		return fmt.Errorf("unsupported video counter column: %s", column)
	}
	query := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID)
	if delta < 0 {
		// -(delta+1)+1 的写法避免 delta 为 math.MinInt64 时取反溢出。
		query = query.Where(column+" >= ?", uint64(-(delta+1))+1)
	}
	result := query.UpdateColumn(column, gorm.Expr(column+" + ?", delta))
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		var count int64
		if err := tx.WithContext(ctx).Model(&model.Video{}).Where("id = ?", videoID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return apperror.ErrVideoNotFound
		}
		return fmt.Errorf("video %s underflow", column)
	}
	return nil
}

func (r *VideoRepository) UpdateLikesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	return r.updateCounter(ctx, tx, videoID, "likes_count", delta)
}

func (r *VideoRepository) UpdateFavoritesCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	return r.updateCounter(ctx, tx, videoID, "favorites_count", delta)
}

func (r *VideoRepository) UpdateCommentsCount(ctx context.Context, tx *gorm.DB, videoID uint64, delta int64) error {
	return r.updateCounter(ctx, tx, videoID, "comments_count", delta)
}
