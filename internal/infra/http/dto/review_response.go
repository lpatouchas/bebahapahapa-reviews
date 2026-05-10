package dto

import "time"

type ReviewResponse struct {
	ID                  string           `json:"id"`
	UserID              string           `json:"user_id"`
	SubjectID           string           `json:"subject_id"`
	Rating              float64          `json:"rating"`
	Comment             string           `json:"comment"`
	Metadata            []byte           `json:"metadata,omitempty"`
	Subject             *SubjectResponse `json:"subject"`
	SubjectReviewsTotal int64            `json:"subject_reviews_total"`
	CreatedAt           time.Time        `json:"created_at"`
	UpdatedAt           time.Time        `json:"updated_at"`
}
