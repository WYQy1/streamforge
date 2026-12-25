package model

import "time"

const (
	VideoStatusPending   uint8 = 0
	VideoStatusPublished uint8 = 1
	VideoStatusRejected  uint8 = 2
	// VideoStatusDeleted 是作者主动软删除（30 天内可恢复，超期可被清理任务物理删除）。
	VideoStatusDeleted uint8 = 3
	// VideoStatusRemoved 是平台违规下架。与作者删除严格区分：永不进入物理清理，只允许申诉恢复。
	VideoStatusRemoved uint8 = 4
)

type Video struct {
	ID          uint64  `gorm:"column:id;primaryKey;autoIncrement;index:idx_author_status_created_id,priority:4;index:idx_status_created_id,priority:3"`
	AuthorID    uint64  `gorm:"column:author_id;type:bigint unsigned;not null;index:idx_author_status_created_id,priority:1"`
	Title       string  `gorm:"column:title;type:varchar(255);not null"`
	Description *string `gorm:"column:description;type:text"`
	VideoURL    string  `gorm:"column:video_url;type:varchar(512);not null"`
	CoverURL    *string `gorm:"column:cover_url;type:varchar(512)"`
	Duration    uint32  `gorm:"column:duration;type:int unsigned;not null;default:0"`
	Status      uint8   `gorm:"column:status;type:tinyint unsigned;not null;default:0;index:idx_author_status_created_id,priority:2;index:idx_status_created_id,priority:1"`
	// 审核留痕：被拒时记录原因给作者看，reviewed_at 记录最近一次审核时间。
	RejectReason   *string    `gorm:"column:reject_reason;type:varchar(255)"`
	ReviewedAt     *time.Time `gorm:"column:reviewed_at;type:datetime(3)"`
	RemovedReason  *string    `gorm:"column:removed_reason;type:varchar(255)"`
	LikesCount     uint64     `gorm:"column:likes_count;type:bigint unsigned;not null;default:0"`
	FavoritesCount uint64     `gorm:"column:favorites_count;type:bigint unsigned;not null;default:0"`
	CommentsCount  uint64     `gorm:"column:comments_count;type:bigint unsigned;not null;default:0"`
	ViewsCount     uint64     `gorm:"column:views_count;type:bigint unsigned;not null;default:0"`
	HotScore       int64      `gorm:"column:hot_score;type:bigint;not null;default:0"`
	CreatedAt      time.Time  `gorm:"column:created_at;type:datetime(3);not null;index:idx_author_status_created_id,priority:3;index:idx_status_created_id,priority:2"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;type:datetime(3);not null"`

	// 以下两个字段不是 videos 表的列，而是列表/详情查询 JOIN users 带出来的只读字段。
	// gorm:"->" 表示只读：查询会填充，Create/Update 不会写入。
	AuthorNickname  string  `gorm:"column:author_nickname;->"`
	AuthorAvatarURL *string `gorm:"column:author_avatar_url;->"`
	AuthorStatus    uint8   `gorm:"column:author_status;->"`

	LikedAt     time.Time `gorm:"column:liked_at;->"`
	FavoritedAt time.Time `gorm:"column:favorited_at;->"`
}

func (Video) TableName() string {
	return "videos"
}
