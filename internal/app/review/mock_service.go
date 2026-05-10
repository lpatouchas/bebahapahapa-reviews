package review

import (
	"context"

	"github.com/google/uuid"
	appsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/app/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) CreateReview(ctx context.Context, r *review.Review, subjectInput *appsubject.SubjectInput) (*review.Review, error) {
	args := m.Called(ctx, r, subjectInput)
	out, _ := args.Get(0).(*review.Review)
	return out, args.Error(1)
}

func (m *MockService) GetReview(ctx context.Context, id uuid.UUID) (*review.Review, error) {
	args := m.Called(ctx, id)
	out, _ := args.Get(0).(*review.Review)
	return out, args.Error(1)
}

func (m *MockService) GetAllReviews(ctx context.Context, params review.ListParams) (domain.PagedResult[review.Review], error) {
	args := m.Called(ctx, params)
	res, _ := args.Get(0).(domain.PagedResult[review.Review])
	return res, args.Error(1)
}

func (m *MockService) GetReviewsByUser(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[review.Review], error) {
	args := m.Called(ctx, userID, params)
	res, _ := args.Get(0).(domain.PagedResult[review.Review])
	return res, args.Error(1)
}

func (m *MockService) UpdateReview(ctx context.Context, userID uuid.UUID, r *review.Review, subjectInput *appsubject.SubjectInput) (*review.Review, error) {
	args := m.Called(ctx, userID, r, subjectInput)
	out, _ := args.Get(0).(*review.Review)
	return out, args.Error(1)
}

func (m *MockService) DeleteReview(ctx context.Context, userID uuid.UUID, reviewID uuid.UUID) error {
	args := m.Called(ctx, userID, reviewID)
	return args.Error(0)
}
