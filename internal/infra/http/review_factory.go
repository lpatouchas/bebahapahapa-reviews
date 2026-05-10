package httpserver

import (
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	domainreview "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

type reviewFactory struct{}

func (reviewFactory) FromCreateRequest(userID uuid.UUID, req dto.CreateReviewRequest, now time.Time) (*domainreview.Review, error) {
	if req.Subject == nil {
		return nil, &domain.ValidationError{Message: "subject is required"}
	}
	rt, err := domainreview.NewRating(req.Rating)
	if err != nil {
		return nil, err
	}
	builder := domainreview.NewBuilder().
		UserID(userID).
		Rating(rt).
		Comment(req.Comment)
	if len(req.Metadata) > 0 {
		builder = builder.Metadata(req.Metadata)
	}
	return builder.Build(now)
}

func (reviewFactory) FromUpdateRequest(reviewID, userID uuid.UUID, req dto.UpdateReviewRequest, now time.Time) (*domainreview.Review, error) {
	if req.Subject == nil {
		return nil, &domain.ValidationError{Message: "subject is required"}
	}
	rt, err := domainreview.NewRating(req.Rating)
	if err != nil {
		return nil, err
	}
	builder := domainreview.NewBuilder().
		WithID(reviewID).
		UserID(userID).
		Rating(rt).
		Comment(req.Comment)
	if len(req.Metadata) > 0 {
		builder = builder.Metadata(req.Metadata)
	}
	return builder.Build(now)
}
