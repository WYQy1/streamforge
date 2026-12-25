package dto

import "time"

type VideoResponse struct {
	ID              uint64     `json:"id"`
	AuthorID        uint64     `json:"author_id"`
	AuthorNickname  string     `json:"author_nickname"`
	AuthorAvatarURL *string    `json:"author_avatar_url"`
	Title           string     `json:"title"`
	Description     *string    `json:"description"`
	VideoURL        string     `json:"video_url"`
	CoverURL        *string    `json:"cover_url"`
	Duration        uint32     `json:"duration"`
	Status          uint8      `json:"status"`
	RejectReason    *string    `json:"reject_reason"`
	RemovedReason   *string    `json:"removed_reason"`
	ReviewedAt      *time.Time `json:"reviewed_at"`
	LikesCount      uint64     `json:"likes_count"`
	FavoritesCount  uint64     `json:"favorites_count"`
	CommentsCount   uint64     `json:"comments_count"`
	ViewsCount      uint64     `json:"views_count"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
}

type VideoListResponse struct {
	Items      []VideoResponse `json:"items"`
	NextCursor *string         `json:"next_cursor"`
	HasMore    bool            `json:"has_more"`
}
