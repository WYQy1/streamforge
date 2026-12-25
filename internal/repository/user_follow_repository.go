package repository

import (
	"context"

	"github.com/WYQy1/streamforge/internal/dto"
	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"
	"gorm.io/gorm"
)

type UserFollowRepository struct {
	db *gorm.DB
}

func NewUserFollowRepository(db *gorm.DB) *UserFollowRepository {
	return &UserFollowRepository{db: db}
}

func (r *UserFollowRepository) Create(ctx context.Context, follow *model.UserFollow) error {
	return r.db.WithContext(ctx).Create(follow).Error
}

func (r *UserFollowRepository) Delete(ctx context.Context, followerID uint64, followeeID uint64) error {
	result := r.db.WithContext(ctx).Where("follower_id = ? AND followee_id = ?", followerID, followeeID).Delete(&model.UserFollow{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *UserFollowRepository) Exists(ctx context.Context, followerID uint64, followeeID uint64) (bool, error) {
	var count int64
	result := r.db.WithContext(ctx).Model(&model.UserFollow{}).Where("follower_id = ? AND followee_id = ?", followerID, followeeID).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	return count > 0, nil
}

// CountByFollowerID 统计当前关注的正常用户数量（排除已封禁的关注对象，与关注列表一致）。
func (r *UserFollowRepository) CountByFollowerID(ctx context.Context, followerID uint64) (int64, error) {
	var count int64
	result := r.db.WithContext(ctx).Table("user_follows AS uf").
		Joins("JOIN users AS u ON u.id = uf.followee_id").
		Where("uf.follower_id = ? AND u.status = ?", followerID, model.UserStatusActive).
		Count(&count)
	if result.Error != nil {
		return 0, result.Error
	}
	return count, nil
}

// CountByFolloweeID 统计正常粉丝数量（排除已封禁的粉丝，与粉丝列表一致）。
func (r *UserFollowRepository) CountByFolloweeID(ctx context.Context, followeeID uint64) (int64, error) {
	var count int64
	result := r.db.WithContext(ctx).Table("user_follows AS uf").
		Joins("JOIN users AS u ON u.id = uf.follower_id").
		Where("uf.followee_id = ? AND u.status = ?", followeeID, model.UserStatusActive).
		Count(&count)
	if result.Error != nil {
		return 0, result.Error
	}
	return count, nil
}

func (r *UserFollowRepository) GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error) {
	return r.listFollows(ctx, userID, cursor, limit, "followee_id", "uf.follower_id")
}

func (r *UserFollowRepository) GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[dto.FollowingItem], error) {
	return r.listFollows(ctx, userID, cursor, limit, "follower_id", "uf.followee_id")
}

// listFollows 里 joinColumn 决定被查出来的用户是关注对象还是粉丝，
// whereColumn 决定按当前用户的哪一侧过滤；两者都只由本文件的常量传入。
func (r *UserFollowRepository) listFollows(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int, joinColumn, whereColumn string) (pagination.Page[dto.FollowingItem], error) {
	limit = normalizeLimit(limit)
	query := r.db.WithContext(ctx).Table("user_follows AS uf").
		Select("u.id, u.username, u.nickname, u.avatar_url, uf.created_at AS followed_at, uf.id AS follow_id").
		Joins("JOIN users AS u ON u.id = uf."+joinColumn).
		Where(whereColumn+" = ?", userID).
		Where("u.status = ?", model.UserStatusActive)
	query = applyKeyset(query, "uf.created_at", "uf.id", cursor, keysetDesc)

	items := make([]dto.FollowingItem, 0, limit+1)
	if err := query.Limit(limit + 1).Scan(&items).Error; err != nil {
		return pagination.Page[dto.FollowingItem]{}, err
	}
	return buildPage(items, limit, func(item dto.FollowingItem) pagination.Cursor {
		return pagination.Cursor{CreatedAt: item.FollowedAt, ID: item.FollowID}
	}), nil
}
