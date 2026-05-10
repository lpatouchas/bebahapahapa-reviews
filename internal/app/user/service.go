package user

import (
	"context"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	duser "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
)

type Service interface {
	GetUser(ctx context.Context, id uuid.UUID) (*duser.User, error)
	ListUsers(ctx context.Context, params domain.PageParams) (domain.PagedResult[duser.User], error)
}

type service struct {
	users duser.Repository
}

func NewService(users duser.Repository) Service {
	return &service{users: users}
}

func (s *service) GetUser(ctx context.Context, id uuid.UUID) (*duser.User, error) {
	return s.users.FindByID(ctx, id)
}

func (s *service) ListUsers(ctx context.Context, params domain.PageParams) (domain.PagedResult[duser.User], error) {
	return s.users.FindAll(ctx, params)
}
