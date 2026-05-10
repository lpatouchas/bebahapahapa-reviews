package review

import (
	"context"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/stretchr/testify/mock"
)

type MockViewService struct {
	mock.Mock
}

func (m *MockViewService) Get(ctx context.Context, reviewID uuid.UUID) (*ReviewView, error) {
	args := m.Called(ctx, reviewID)
	out, _ := args.Get(0).(*ReviewView)
	return out, args.Error(1)
}

func (m *MockViewService) List(ctx context.Context, params review.ListParams) (domain.PagedResult[ReviewView], error) {
	args := m.Called(ctx, params)
	res, _ := args.Get(0).(domain.PagedResult[ReviewView])
	return res, args.Error(1)
}

func (m *MockViewService) ListByUser(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[ReviewView], error) {
	args := m.Called(ctx, userID, params)
	res, _ := args.Get(0).(domain.PagedResult[ReviewView])
	return res, args.Error(1)
}

func (m *MockViewService) ListBySubject(ctx context.Context, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params domain.PageParams) (domain.PagedResult[ReviewView], error) {
	args := m.Called(ctx, subjectID, excludeReviewID, params)
	res, _ := args.Get(0).(domain.PagedResult[ReviewView])
	return res, args.Error(1)
}
