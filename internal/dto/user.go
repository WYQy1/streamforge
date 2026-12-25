package dto

import "time"

type UserResponse struct {
	ID        uint64    `json:"id"`
	Username  string    `json:"username"`
	Nickname  string    `json:"nickname"`
	AvatarURL *string   `json:"avatar_url"`
	Bio       string    `json:"bio"`
	CreatedAt time.Time `json:"created_at"`
}

// UserMeResponse 嵌入了 UserResponse，序列化时用户字段是平铺的。
type UserMeResponse struct {
	UserResponse
	FollowingCount int64 `json:"following_count"`
	FollowersCount int64 `json:"followers_count"`
}

// UserProfileResponse 是用户公开主页数据：基础资料 + 社交与作品计数。
// 不返回 password_hash、status、role 等内部字段。
type UserProfileResponse struct {
	UserResponse
	FollowingCount int64 `json:"following_count"`
	FollowersCount int64 `json:"followers_count"`
	VideoCount     int64 `json:"video_count"`
	TotalLikes     int64 `json:"total_likes"`
}
