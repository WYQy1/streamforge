package model

import "time"

const (
	CommentStatusDeleted uint8 = 0
	CommentStatusActive  uint8 = 1
)

type VideoComment struct {
	ID       uint64  `gorm:"column:id;primaryKey;autoIncrement;index:idx_video_status_created_id,priority:4;index:idx_parent_status_created_id,priority:4"`
	UserID   uint64  `gorm:"column:user_id;type:bigint unsigned;not null"`
	VideoID  uint64  `gorm:"column:video_id;type:bigint unsigned;not null;index:idx_video_status_created_id,priority:1"`
	ParentID *uint64 `gorm:"column:parent_id;type:bigint unsigned;index:idx_parent_status_created_id,priority:1"`
	// ReplyToUserID 指向本条回复具体回复的是谁（默认是顶层评论作者），
	// 因为层级只做两级，parent_id 始终指向顶层评论，无法表达"回复同楼里的另一位用户"。
	ReplyToUserID *uint64   `gorm:"column:reply_to_user_id;type:bigint unsigned"`
	Content       string    `gorm:"column:content;type:text;not null"`
	Status        uint8     `gorm:"column:status;type:tinyint unsigned;not null;default:1;index:idx_video_status_created_id,priority:2;index:idx_parent_status_created_id,priority:2"`
	CreatedAt     time.Time `gorm:"column:created_at;type:datetime(3);not null;index:idx_video_status_created_id,priority:3;index:idx_parent_status_created_id,priority:3"`
	UpdatedAt     time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (VideoComment) TableName() string {
	return "video_comments"
}
