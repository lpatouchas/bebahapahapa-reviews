package subject

import (
	"context"

	"github.com/google/uuid"
	dsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) FindOrCreate(ctx context.Context, in SubjectInput) (*dsubject.Subject, error) {
	args := m.Called(ctx, in)
	out, _ := args.Get(0).(*dsubject.Subject)
	return out, args.Error(1)
}

func (m *MockService) Get(ctx context.Context, id uuid.UUID) (*dsubject.Subject, error) {
	args := m.Called(ctx, id)
	out, _ := args.Get(0).(*dsubject.Subject)
	return out, args.Error(1)
}
