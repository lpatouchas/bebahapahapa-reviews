package auth

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"
)

func TestSignup_TableDriven(t *testing.T) {
	type tc struct {
		name      string
		setup     func(*user.MockRepository)
		password  string
		assertErr func(*testing.T, error)
		assertOK  func(*testing.T, *user.User)
	}

	tests := []tc{
		{
			name: "success",
			setup: func(repo *user.MockRepository) {
				repo.On("ExistsByUsername", mock.Anything, "john").Return(false, nil)
				repo.On("ExistsByEmail", mock.Anything, "john@example.com").Return(false, nil)
				repo.On("Create", mock.Anything, mock.AnythingOfType("*user.User")).Return(nil)
			},
			password: "secret",
			assertErr: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
			assertOK: func(t *testing.T, u *user.User) {
				require.Equal(t, "john", u.Username)
				require.NoError(t, bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte("secret")))
			},
		},
		{
			name: "duplicate username",
			setup: func(repo *user.MockRepository) {
				repo.On("ExistsByUsername", mock.Anything, "john").Return(true, nil)
			},
			password: "secret",
			assertErr: func(t *testing.T, err error) {
				require.ErrorIs(t, err, domain.ErrAlreadyExists)
			},
		},
		{
			name: "duplicate email",
			setup: func(repo *user.MockRepository) {
				repo.On("ExistsByUsername", mock.Anything, "john").Return(false, nil)
				repo.On("ExistsByEmail", mock.Anything, "john@example.com").Return(true, nil)
			},
			password: "secret",
			assertErr: func(t *testing.T, err error) {
				require.ErrorIs(t, err, domain.ErrAlreadyExists)
			},
		},
		{
			name: "empty password",
			setup: func(repo *user.MockRepository) {},
			password: "",
			assertErr: func(t *testing.T, err error) {
				var ve *domain.ValidationError
				require.ErrorAs(t, err, &ve)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &user.MockRepository{}
			tt.setup(repo)
			clock := time.Unix(100, 0).UTC()
			svc := NewService(repo, "01234567890123456789012345678901", time.Hour, WithClock(func() time.Time { return clock }))
			u, err := svc.Signup(context.Background(), "john", "john@example.com", tt.password, "John")
			tt.assertErr(t, err)
			if tt.assertOK != nil {
				tt.assertOK(t, u)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestLogin_TableDriven(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("secret"), bcrypt.MinCost)
	require.NoError(t, err)

	type tc struct {
		name      string
		email     string
		password  string
		setup     func(*user.MockRepository)
		assertErr func(*testing.T, error)
		assertOK  func(*testing.T, string, time.Time, *user.User, Service)
	}

	tests := []tc{
		{
			name:     "success",
			email:    "j@e.co",
			password: "secret",
			setup: func(repo *user.MockRepository) {
				u := &user.User{ID: uuid.New(), Username: "j", Email: "j@e.co", PasswordHash: string(hash), DisplayName: "J", CreatedAt: time.Now(), UpdatedAt: time.Now()}
				repo.On("FindByEmail", mock.Anything, "j@e.co").Return(u, nil)
			},
			assertErr: func(t *testing.T, err error) { require.NoError(t, err) },
			assertOK: func(t *testing.T, tok string, exp time.Time, u *user.User, svc Service) {
				require.NotEmpty(t, tok)
				require.True(t, exp.After(time.Now().UTC().Add(-time.Second)))
				require.NotNil(t, u)
				id, err := svc.ParseSubject(context.Background(), tok)
				require.NoError(t, err)
				require.Equal(t, u.ID, id)
			},
		},
		{
			name:     "bad password",
			email:    "j@e.co",
			password: "nope",
			setup: func(repo *user.MockRepository) {
				repo.On("FindByEmail", mock.Anything, "j@e.co").Return(&user.User{Email: "j@e.co", PasswordHash: string(hash)}, nil)
			},
			assertErr: func(t *testing.T, err error) { require.ErrorIs(t, err, domain.ErrUnauthorized) },
		},
		{
			name:     "unknown user",
			email:    "x@y.z",
			password: "pw",
			setup: func(repo *user.MockRepository) {
				repo.On("FindByEmail", mock.Anything, "x@y.z").Return((*user.User)(nil), domain.ErrNotFound)
			},
			assertErr: func(t *testing.T, err error) { require.ErrorIs(t, err, domain.ErrUnauthorized) },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &user.MockRepository{}
			tt.setup(repo)
			svc := NewService(repo, "01234567890123456789012345678901", time.Hour)
			tok, exp, u, err := svc.Login(context.Background(), tt.email, tt.password)
			tt.assertErr(t, err)
			if tt.assertOK != nil {
				tt.assertOK(t, tok, exp, u, svc)
			}
			repo.AssertExpectations(t)
		})
	}
}

func TestParseSubject_TableDriven(t *testing.T) {
	svc := NewService(&user.MockRepository{}, "01234567890123456789012345678901", time.Hour)
	tests := []struct {
		name      string
		token     string
		assertErr func(*testing.T, error)
	}{
		{name: "invalid token", token: "not-a-jwt", assertErr: func(t *testing.T, err error) { require.ErrorIs(t, err, domain.ErrUnauthorized) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.ParseSubject(context.Background(), tt.token)
			tt.assertErr(t, err)
		})
	}
}
