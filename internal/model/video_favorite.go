package model

import "time"

type VideoFavorite struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	UserID    uint64    `gorm:"column:user_id;type:bigint unsigned;not null;uniqueIndex:uk_user_video,priority:1"`
	VideoID   uint64    `gorm:"column:video_id;type:bigint unsigned;not null;uniqueIndex:uk_user_video,priority:2;index:idx_video_created,priority:1"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null;index:idx_video_created,priority:2"`
}

func (VideoFavorite) TableName() string {
	return "video_favorites"
}
