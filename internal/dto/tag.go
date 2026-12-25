package dto

import "time"

type TagResponse struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

type TagListResponse struct {
	Items      []TagResponse `json:"items"`
	NextCursor *string       `json:"next_cursor"`
	HasMore    bool          `json:"has_more"`
}

type VideoTagListResponse struct {
	Items []TagResponse `json:"items"`
}
