package model

import "time"

type Tag struct {
	ID        uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Name      string    `gorm:"column:name;type:varchar(64);not null;uniqueIndex:uk_name"`
	CreatedAt time.Time `gorm:"column:created_at;type:datetime(3);not null"`
}

func (Tag) TableName() string {
	return "tags"
}
