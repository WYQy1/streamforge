package model

import (
	"time"

	"gorm.io/datatypes"
)

type OutboxMessage struct {
	ID            uint64         `gorm:"column:id;primaryKey;autoIncrement;index:idx_status_created_id,priority:3"`
	AggregateType string         `gorm:"column:aggregate_type;type:varchar(64);not null"`
	AggregateID   uint64         `gorm:"column:aggregate_id;type:bigint unsigned;not null"`
	EventType     string         `gorm:"column:event_type;type:varchar(128);not null"`
	Payload       datatypes.JSON `gorm:"column:payload;type:json;not null"`
	Status        uint8          `gorm:"column:status;type:tinyint unsigned;not null;default:0;index:idx_status_created_id,priority:1"`
	CreatedAt     time.Time      `gorm:"column:created_at;type:datetime(3);not null;index:idx_status_created_id,priority:2"`
}

func (OutboxMessage) TableName() string {
	return "outbox_messages"
}
