package auth

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"golang.org/x/crypto/bcrypt"
)

type Service interface {
	Signup(ctx context.Context, username, email, password, displayName string) (*user.User, error)
	Login(ctx context.Context, email, password string) (token string, expiresAt time.Time, u *user.User, err error)
	ParseSubject(ctx context.Context, token string) (uuid.UUID, error)
}

type service struct {
	users  user.Repository
	secret []byte
	ttl    time.Duration
	now    func() time.Time
}

type Option func(*service)

func WithClock(now func() time.Time) Option {
	return func(s *service) {
		s.now = now
	}
}

func NewService(users user.Repository, jwtSecret string, ttl time.Duration, opts ...Option) Service {
	s := &service{
		users:  users,
		secret: []byte(jwtSecret),
		ttl:    ttl,
		now:    time.Now,
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

func (s *service) Signup(ctx context.Context, username, email, password, displayName string) (*user.User, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(strings.ToLower(email))
	if password == "" {
		return nil, &domain.ValidationError{Message: "password is required"}
	}
	ok, err := s.users.ExistsByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if ok {
		return nil, domain.ErrAlreadyExists
	}
	ok, err = s.users.ExistsByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	if ok {
		return nil, domain.ErrAlreadyExists
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	u, err := user.NewUser(username, email, string(hash), displayName, s.now().UTC())
	if err != nil {
		return nil, err
	}
	if err := s.users.Create(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

func (s *service) Login(ctx context.Context, email, password string) (string, time.Time, *user.User, error) {
	u, err := s.users.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrNotFound) {
			return "", time.Time{}, nil, domain.ErrUnauthorized
		}
		return "", time.Time{}, nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return "", time.Time{}, nil, domain.ErrUnauthorized
	}
	exp := s.now().UTC().Add(s.ttl)
	tok, err := s.signJWT(u.ID, u.Email, exp)
	if err != nil {
		return "", time.Time{}, nil, err
	}
	return tok, exp, u, nil
}

func (s *service) ParseSubject(ctx context.Context, token string) (uuid.UUID, error) {
	_ = ctx
	parsed, err := jwt.Parse(token, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return s.secret, nil
	})
	if err != nil || !parsed.Valid {
		return uuid.Nil, domain.ErrUnauthorized
	}
	claims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return uuid.Nil, domain.ErrUnauthorized
	}
	sub, _ := claims["sub"].(string)
	id, err := uuid.Parse(sub)
	if err != nil {
		return uuid.Nil, domain.ErrUnauthorized
	}
	return id, nil
}

func (s *service) signJWT(userID uuid.UUID, email string, exp time.Time) (string, error) {
	now := s.now().UTC()
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":   userID.String(),
		"email": email,
		"iat":   now.Unix(),
		"exp":   exp.Unix(),
	})
	return t.SignedString(s.secret)
}
