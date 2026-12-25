package model

import "time"

// 用户状态，与 users.status 的取值保持一致。
const (
	UserStatusDisabled uint8 = 0
	UserStatusActive   uint8 = 1
)

// 用户角色。
const (
	UserRoleUser  uint8 = 0
	UserRoleAdmin uint8 = 1
)

type User struct {
	ID           uint64    `gorm:"column:id;primaryKey;autoIncrement"`
	Username     string    `gorm:"column:username;type:varchar(64);not null;uniqueIndex:uk_username"`
	PasswordHash string    `gorm:"column:password_hash;type:varchar(255);not null" json:"-"`
	Nickname     string    `gorm:"column:nickname;type:varchar(64);not null"`
	AvatarURL    *string   `gorm:"column:avatar_url;type:varchar(512)"`
	Bio          string    `gorm:"column:bio;type:varchar(200);not null;default:''"`
	Status       uint8     `gorm:"column:status;type:tinyint unsigned;not null;default:1"`
	Role         uint8     `gorm:"column:role;type:tinyint unsigned;not null;default:0"`
	CreatedAt    time.Time `gorm:"column:created_at;type:datetime(3);not null"`
	UpdatedAt    time.Time `gorm:"column:updated_at;type:datetime(3);not null"`
}

func (User) TableName() string {
	return "users"
}
