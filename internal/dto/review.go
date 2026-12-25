package dto

import "time"

type VideoReviewResponse struct {
	ID           uint64    `json:"id"`
	VideoID      uint64    `json:"video_id"`
	ReviewerID   uint64    `json:"reviewer_id"`
	ReviewerType string    `json:"reviewer_type"`
	Action       string    `json:"action"`
	ReasonCode   *string   `json:"reason_code"`
	Reason       *string   `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}

type VideoReviewListResponse struct {
	Items      []VideoReviewResponse `json:"items"`
	NextCursor *string               `json:"next_cursor"`
	HasMore    bool                  `json:"has_more"`
}
