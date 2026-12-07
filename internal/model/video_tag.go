package model

import "time"

type VideoTag struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	VideoID   uint64    `gorm:"column:video_id;type:bigint unsigned;not null;uniqueIndex:uk_video_tag,priority:1;index:idx_tag_video,priority:2"`
	TagID     uint64    `gorm:"column:tag_id;type:bigint unsigned;not null;uniqueIndex:uk_video_tag,priority:2;index:idx_tag_video,priority:1"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null"`
}

func (VideoTag) TableName() string {
	return "video_tags"
}
