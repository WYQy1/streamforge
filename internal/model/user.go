package model

import "time"

type User struct {
	ID           uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Username     string    `gorm:"column:username;type:varchar(64);not null;uniqueIndex:uk_username"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255);not null"`
	Nickname     string    `gorm:"column:nickname;type:varchar(64);not null"`
	AvatarURL    *string   `gorm:"column:avatar_url;type:varchar(512)"`
	Status       uint8     `gorm:"column:status;type:tinyint unsigned;not null;default:1"`
	CreatedAt    time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt    time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (User) TableName() string {
	return "users"
}
