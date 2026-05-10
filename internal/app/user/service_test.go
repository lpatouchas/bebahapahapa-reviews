package user

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	duser "github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/stretchr/testify/require"
)

func TestUserService_TableDriven(t *testing.T) {
	tests := []struct {
		name string
		run  func(*testing.T, Service, *duser.MockRepository)
	}{
		{
			name: "get user",
			run: func(t *testing.T, svc Service, repo *duser.MockRepository) {
				ctx := context.Background()
				id := uuid.New()
				u, err := duser.NewUser("a", "a@b.co", "h", "d", time.Now())
				require.NoError(t, err)
				repo.On("FindByID", ctx, id).Return(u, nil)
				got, err := svc.GetUser(ctx, id)
				require.NoError(t, err)
				require.Equal(t, u.ID, got.ID)
			},
		},
		{
			name: "list users",
			run: func(t *testing.T, svc Service, repo *duser.MockRepository) {
				ctx := context.Background()
				params := domain.PageParams{Page: 1, PerPage: 10}
				res := domain.NewPagedResult([]duser.User{}, 0, params)
				repo.On("FindAll", ctx, params).Return(res, nil)
				got, err := svc.ListUsers(ctx, params)
				require.NoError(t, err)
				require.Equal(t, int64(0), got.Total)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &duser.MockRepository{}
			svc := NewService(repo)
			tt.run(t, svc, repo)
			repo.AssertExpectations(t)
		})
	}
}
