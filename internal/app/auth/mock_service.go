package auth

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/stretchr/testify/mock"
)

type MockService struct {
	mock.Mock
}

func (m *MockService) Signup(ctx context.Context, username, email, password, displayName string) (*user.User, error) {
	args := m.Called(ctx, username, email, password, displayName)
	u, _ := args.Get(0).(*user.User)
	return u, args.Error(1)
}

func (m *MockService) Login(ctx context.Context, email, password string) (string, time.Time, *user.User, error) {
	args := m.Called(ctx, email, password)
	exp, _ := args.Get(1).(time.Time)
	u, _ := args.Get(2).(*user.User)
	return args.String(0), exp, u, args.Error(3)
}

func (m *MockService) ParseSubject(ctx context.Context, token string) (uuid.UUID, error) {
	args := m.Called(ctx, token)
	id, _ := args.Get(0).(uuid.UUID)
	return id, args.Error(1)
}
