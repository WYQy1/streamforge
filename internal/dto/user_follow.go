package dto

import "time"

type FollowingItem struct {
	ID         uint64    `json:"id"`
	Username   string    `json:"username"`
	Nickname   string    `json:"nickname"`
	AvatarURL  *string   `json:"avatar_url"`
	FollowedAt time.Time `json:"followed_at"`
	FollowID   uint64    `json:"-"`
}

type FollowListResponse struct {
	Items      []FollowingItem `json:"items"`
	NextCursor *string         `json:"next_cursor"`
	HasMore    bool            `json:"has_more"`
}
