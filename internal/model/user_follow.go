package model

import "time"

type UserFollow struct {
	ID         uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	FollowerID uint64    `gorm:"column:follower_id;type:bigint unsigned;not null;uniqueIndex:uk_follower_followee,priority:1;index:idx_follower_created,priority:1"`
	FolloweeID uint64    `gorm:"column:followee_id;type:bigint unsigned;not null;uniqueIndex:uk_follower_followee,priority:2;index:idx_followee_created,priority:1"`
	CreatedAt  time.Time `gorm:"column:created_at;type:datetime(3);not null;index:idx_followee_created,priority:2;index:idx_follower_created,priority:2"`
}

func (UserFollow) TableName() string {
	return "user_follows"
}
