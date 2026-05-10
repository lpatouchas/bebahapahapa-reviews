package user

import (
	"context"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	duser "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) GetUser(ctx context.Context, id uuid.UUID) (*duser.User, error) {
	args := m.Called(ctx, id)
	u, _ := args.Get(0).(*duser.User)
	return u, args.Error(1)
}

func (m *MockService) ListUsers(ctx context.Context, params domain.PageParams) (domain.PagedResult[duser.User], error) {
	args := m.Called(ctx, params)
	res, _ := args.Get(0).(domain.PagedResult[duser.User])
	return res, args.Error(1)
}
