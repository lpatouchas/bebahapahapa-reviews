package dto

type CreateReviewRequest struct {
	Rating   float64         `json:"rating" validate:"gte=0,lte=5"`
	Comment  string          `json:"comment" validate:"required,max=10000"`
	Metadata []byte          `json:"metadata,omitempty"`
	Subject  *SubjectRequest `json:"subject" validate:"required"`
}

type UpdateReviewRequest struct {
	Rating   float64         `json:"rating" validate:"gte=0,lte=5"`
	Comment  string          `json:"comment" validate:"required,max=10000"`
	Metadata []byte          `json:"metadata,omitempty"`
	Subject  *SubjectRequest `json:"subject" validate:"required"`
}
