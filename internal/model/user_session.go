package model

import "time"

// UserSession 是一次登录（一台设备）的会话。
// 一行 = 一枚 refresh 凭证；同一次登录轮换出来的多行共享同一个 family_id。
type UserSession struct {
	ID                       uint64     `gorm:"column:id;primaryKey;autoIncrement"`
	UserID                   uint64     `gorm:"column:user_id;not null;index:idx_user"`
	FamilyID                 string     `gorm:"column:family_id;type:char(36);not null;index:idx_family"`
	TokenHash                string     `gorm:"column:token_hash;type:char(64);not null;uniqueIndex:uk_token_hash"`
	ExpiresAt                time.Time  `gorm:"column:expires_at;type:datetime(3);not null;index:idx_expires_at"`
	CreatedAt                time.Time  `gorm:"column:created_at;type:datetime(3);not null"`
	LastUsedAt               *time.Time `gorm:"column:last_used_at;type:datetime(3)"`
	RotatedAt                *time.Time `gorm:"column:rotated_at;type:datetime(3)"`
	RevokedAt                *time.Time `gorm:"column:revoked_at;type:datetime(3)"`
	RotatedToTokenCiphertext *string    `gorm:"column:rotated_to_token_ciphertext;type:text"`
}

func (UserSession) TableName() string {
	return "user_sessions"
}

func (s *UserSession) IsRevoked() bool { return s.RevokedAt != nil }

// IsRotated 表示这枚凭证已经被轮换掉：再次出示它只有两种可能，
// 要么是并发刷新的另一个请求（宽限期内），要么是凭证泄露（超出宽限期）。
func (s *UserSession) IsRotated() bool { return s.RotatedAt != nil }

func (s *UserSession) IsExpired(now time.Time) bool { return !now.Before(s.ExpiresAt) }
