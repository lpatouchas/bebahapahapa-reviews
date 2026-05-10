package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/app/auth"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

func TestAuthMiddleware_TableDriven(t *testing.T) {
	tests := []struct {
		name           string
		authHeader     string
		setup          func(*auth.MockService) uuid.UUID
		expectedStatus int
		assertNext     bool
	}{
		{name: "missing header", expectedStatus: 401},
		{name: "invalid scheme", authHeader: "Basic x", expectedStatus: 401},
		{name: "short token", authHeader: "Bearer tok", expectedStatus: 401},
		{
			name:       "valid token",
			authHeader: "Bearer valid-token-123",
			setup: func(s *auth.MockService) uuid.UUID {
				id := uuid.New()
				s.On("ParseSubject", mock.Anything, "valid-token-123").Return(id, nil)
				return id
			},
			expectedStatus: 200,
			assertNext:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &auth.MockService{}
			expectedID := uuid.Nil
			if tt.setup != nil {
				expectedID = tt.setup(svc)
			}
			calledNext := false
			h := BearerAuth(svc)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calledNext = true
				if tt.assertNext {
					got, ok := UserID(r.Context())
					require.True(t, ok)
					require.Equal(t, expectedID, got)
				}
				w.WriteHeader(200)
			}))

			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.authHeader != "" {
				r.Header.Set("Authorization", tt.authHeader)
			}
			w := httptest.NewRecorder()
			h.ServeHTTP(w, r)
			require.Equal(t, tt.expectedStatus, w.Code)
			require.Equal(t, tt.assertNext, calledNext)
			svc.AssertExpectations(t)
		})
	}
}

func TestParseBearerToken_TableDriven(t *testing.T) {
	tests := []struct {
		name    string
		header  string
		ok      bool
		token   string
	}{
		{name: "empty", header: "", ok: false},
		{name: "wrong scheme", header: "Basic x", ok: false},
		{name: "bearer uppercase", header: "Bearer abcdefghij", ok: true, token: "abcdefghij"},
		{name: "bearer lowercase", header: "bearer abcdefghij", ok: true, token: "abcdefghij"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tok, ok := parseBearerToken(tt.header)
			require.Equal(t, tt.ok, ok)
			require.Equal(t, tt.token, tok)
		})
	}
}

func TestWithUserID_TableDriven(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name   string
		ctx    context.Context
		exists bool
		id     uuid.UUID
	}{
		{name: "with user id", ctx: WithUserID(context.Background(), id), exists: true, id: id},
		{name: "without user id", ctx: context.Background(), exists: false, id: uuid.Nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := UserID(tt.ctx)
			require.Equal(t, tt.exists, ok)
			require.Equal(t, tt.id, got)
		})
	}
}
