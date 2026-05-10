package review

import (
	"context"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Create(ctx context.Context, r *Review) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *MockRepository) FindByID(ctx context.Context, id uuid.UUID) (*Review, error) {
	args := m.Called(ctx, id)
	rev, _ := args.Get(0).(*Review)
	return rev, args.Error(1)
}

func (m *MockRepository) FindAll(ctx context.Context, params ListParams) (domain.PagedResult[Review], error) {
	args := m.Called(ctx, params)
	res, _ := args.Get(0).(domain.PagedResult[Review])
	return res, args.Error(1)
}

func (m *MockRepository) FindByUserID(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[Review], error) {
	args := m.Called(ctx, userID, params)
	res, _ := args.Get(0).(domain.PagedResult[Review])
	return res, args.Error(1)
}

func (m *MockRepository) FindBySubjectID(ctx context.Context, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params domain.PageParams) (domain.PagedResult[Review], error) {
	args := m.Called(ctx, subjectID, excludeReviewID, params)
	res, _ := args.Get(0).(domain.PagedResult[Review])
	return res, args.Error(1)
}

func (m *MockRepository) CountBySubjectIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error) {
	args := m.Called(ctx, ids)
	out, _ := args.Get(0).(map[uuid.UUID]int64)
	return out, args.Error(1)
}

func (m *MockRepository) Update(ctx context.Context, r *Review) error {
	args := m.Called(ctx, r)
	return args.Error(0)
}

func (m *MockRepository) Delete(ctx context.Context, id uuid.UUID) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}
