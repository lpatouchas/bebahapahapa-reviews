package subject

import (
	"context"

	"github.com/google/uuid"
	"github.com/stretchr/testify/mock"
)

type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) Upsert(ctx context.Context, s *Subject) (*Subject, error) {
	args := m.Called(ctx, s)
	out, _ := args.Get(0).(*Subject)
	return out, args.Error(1)
}

func (m *MockRepository) FindByID(ctx context.Context, id uuid.UUID) (*Subject, error) {
	args := m.Called(ctx, id)
	sub, _ := args.Get(0).(*Subject)
	return sub, args.Error(1)
}

func (m *MockRepository) FindByExternalRef(ctx context.Context, subjectType SubjectType, ref ExternalRef) (*Subject, error) {
	args := m.Called(ctx, subjectType, ref)
	sub, _ := args.Get(0).(*Subject)
	return sub, args.Error(1)
}

func (m *MockRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*Subject, error) {
	args := m.Called(ctx, ids)
	out, _ := args.Get(0).(map[uuid.UUID]*Subject)
	return out, args.Error(1)
}
