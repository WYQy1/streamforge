package model

import "time"

const (
	VideoStatusPending   uint8 = 0
	VideoStatusPublished uint8 = 1
	VideoStatusRejected  uint8 = 2
	VideoStatusDeleted   uint8 = 3
)

type Video struct {
	ID             uint64    `gorm:"column:id;primaryKey;autoIncrement;index:idx_author_status_created_id,priority:4;index:idx_status_created_id,priority:3"`
	AuthorID       uint64    `gorm:"column:author_id;type:bigint unsigned;not null;index:idx_author_status_created_id,priority:1"`
	Title          string    `gorm:"column:title;type:varchar(255);not null"`
	Description    *string   `gorm:"column:description;type:text"`
	VideoURL       string    `gorm:"column:video_url;type:varchar(512);not null"`
	CoverURL       *string   `gorm:"column:cover_url;type:varchar(512)"`
	Duration       uint32    `gorm:"column:duration;type:int unsigned;not null;default:0"`
	Status         uint8     `gorm:"column:status;type:tinyint unsigned;not null;default:0;index:idx_author_status_created_id,priority:2;index:idx_status_created_id,priority:1"`
	LikesCount     uint64    `gorm:"column:likes_count;type:bigint unsigned;not null;default:0"`
	FavoritesCount uint64    `gorm:"column:favorites_count;type:bigint unsigned;not null;default:0"`
	CommentsCount  uint64    `gorm:"column:comments_count;type:bigint unsigned;not null;default:0"`
	ViewsCount     uint64    `gorm:"column:views_count;type:bigint unsigned;not null;default:0"`
	CreatedAt      time.Time `gorm:"column:created_at;type:datetime(3);not null;index:idx_author_status_created_id,priority:3;index:idx_status_created_id,priority:2"`
	UpdatedAt      time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (Video) TableName() string {
	return "videos"
}
