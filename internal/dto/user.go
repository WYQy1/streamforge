package dto

import "time"

type UserResponse struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	AvatarURL *string   `json:"avatar_url"`
	CreatedAt time.Time `json:"created_at"`
}

// UserMeResponse 嵌入了 UserResponse，序列化时用户字段是平铺的。
type UserMeResponse struct {
	UserResponse
	FollowingCount int64 `json:"following_count"`
	FollowersCount int64 `json:"followers_count"`
}
