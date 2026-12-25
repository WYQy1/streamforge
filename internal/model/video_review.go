package model

import "time"

// 审核流水动作与审核人类型。
const (
	ReviewActionApprove  = "approve"
	ReviewActionReject   = "reject"
	ReviewActionResubmit = "resubmit"
	ReviewActionTakedown = "takedown"
	ReviewActionRestore  = "restore"
	// ReviewActionAuthorRestore 是作者从回收站恢复软删视频（deleted -> pending），区别于管理员的 removed -> published。
	ReviewActionAuthorRestore = "author_restore"

	ReviewerTypeHuman  = "human"
	ReviewerTypeSystem = "system"
)

// VideoReview 是 append-only 的审核流水，只插入、不修改、不删除。
// 它同时支撑：误审追溯、作者申诉依据、重提次数上限（统计 action='resubmit' 行数）。
type VideoReview struct {
	ID           uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	VideoID      uint64    `gorm:"column:video_id;type:bigint unsigned;not null"`
	ReviewerID   uint64    `gorm:"column:reviewer_id;type:bigint unsigned;not null"`
	ReviewerType string    `gorm:"column:reviewer_type;type:varchar(16);not null;default:human"`
	Action       string    `gorm:"column:action;type:varchar(32);not null"`
	ReasonCode   *string   `gorm:"column:reason_code;type:varchar(32)"`
	Reason       *string   `gorm:"column:reason;type:varchar(255)"`
	CreatedAt    time.Time `gorm:"column:created_at;type:datetime(3);not null"`
}

func (VideoReview) TableName() string {
	return "video_reviews"
}
