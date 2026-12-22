package repository

import (
	"context"
	"time"

	"github.com/WYQy1/streamforge/internal/model"
	"github.com/WYQy1/streamforge/internal/pagination"

	"gorm.io/gorm"
)

type FollowingItem struct {
	ID         uint64    `json:"id"`
	Username   string    `json:"username"`
	Nickname   string    `json:"nickname"`
	AvatarURL  *string   `json:"avatar_url"`
	FollowedAt time.Time `json:"followed_at"`
	FollowID   uint64    `json:"-"`
}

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
	result := r.db.WithContext(ctx).Where("follower_id=? AND followee_id=?", followerID, followeeID).Delete(&model.UserFollow{})
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func (r *UserFollowRepository) Exists(ctx context.Context, followerID uint64, followeeID uint64) (bool, error) {
	var count int64
	result := r.db.WithContext(ctx).Model(&model.UserFollow{}).Where("follower_id = ? AND followee_id=?", followerID, followeeID).Count(&count)
	if result.Error != nil {
		return false, result.Error
	}
	if count == 0 {
		return false, nil
	}
	return true, nil
}

func (r *UserFollowRepository) CountByFollowerID(ctx context.Context, followerID uint64) (int64, error) {
	var count int64
	result := r.db.WithContext(ctx).Model(&model.UserFollow{}).Where("follower_id=?", followerID).Count(&count)
	if result.Error != nil {
		return 0, result.Error
	}
	return count, nil
}

func (r *UserFollowRepository) CountByFolloweeID(ctx context.Context, followeeID uint64) (int64, error) {
	var count int64
	result := r.db.WithContext(ctx).Model(&model.UserFollow{}).Where("followee_id=?", followeeID).Count(&count)
	if result.Error != nil {
		return 0, result.Error
	}
	return count, nil
}

func (r *UserFollowRepository) GetFollowing(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[FollowingItem], error) {
	items := make([]FollowingItem, 0)
	query := r.db.WithContext(ctx).Table("user_follows AS uf").
		Select("u.id, u.username, u.nickname, u.avatar_url, uf.created_at AS followed_at, uf.id AS follow_id").
		Joins("JOIN users AS u ON u.id = uf.followee_id").
		Where("uf.follower_id = ?", userID)
	if cursor != nil {
		query = query.Where("uf.created_at < ? OR (uf.created_at = ? AND uf.id < ?)", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}
	err := query.Order("uf.created_at DESC, uf.id DESC").Limit(limit + 1).Scan(&items).Error
	if err != nil {
		return pagination.Page[FollowingItem]{}, err
	}
	page := pagination.Page[FollowingItem]{Items: items}
	if len(items) > limit {
		page.HasMore = true
		items = items[:limit]
		page.Items = items
		last := items[len(items)-1]
		page.NextCursor = &pagination.Cursor{CreatedAt: last.FollowedAt, ID: last.FollowID}
	}
	return page, nil
}

func (r *UserFollowRepository) GetFollowers(ctx context.Context, userID uint64, cursor *pagination.Cursor, limit int) (pagination.Page[FollowingItem], error) {
	items := make([]FollowingItem, 0)
	query := r.db.WithContext(ctx).Table("user_follows AS uf").Select("u.id, u.username, u.nickname, u.avatar_url, uf.created_at AS followed_at, uf.id AS follow_id").
		Joins("JOIN users AS u ON u.id = uf.follower_id").Where("uf.followee_id = ?", userID)
	if cursor != nil {
		query = query.Where("uf.created_at < ? OR (uf.created_at = ? AND uf.id < ?)", cursor.CreatedAt, cursor.CreatedAt, cursor.ID)
	}
	err := query.Order("uf.created_at DESC, uf.id DESC").Limit(limit + 1).Scan(&items).Error
	if err != nil {
		return pagination.Page[FollowingItem]{}, err
	}
	page := pagination.Page[FollowingItem]{Items: items}
	if len(items) > limit {
		page.HasMore = true
		items = items[:limit]
		page.Items = items
		last := items[len(items)-1]
		page.NextCursor = &pagination.Cursor{CreatedAt: last.FollowedAt, ID: last.FollowID}
	}
	return page, nil
}
