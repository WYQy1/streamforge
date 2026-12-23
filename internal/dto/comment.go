package dto

import "time"

// CommentItem 是对外返回的评论结构：字段用 snake_case，并带上作者昵称和头像，
// 避免把 model.VideoComment 直接序列化出去（那会输出 Go 字段名且缺少作者信息）。
type CommentItem struct {
	ID              uint64    `json:"id"`
	VideoID         uint64    `json:"video_id"`
	ParentID        *uint64   `json:"parent_id"`
	UserID          uint64    `json:"user_id"`
	AuthorNickname  string    `json:"author_nickname"`
	AuthorAvatarURL *string   `json:"author_avatar_url"`
	Content         string    `json:"content"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type CommentListResponse struct {
	Items      []CommentItem `json:"items"`
	NextCursor *string       `json:"next_cursor"`
	HasMore    bool          `json:"has_more"`
}
