package httpserver

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/storage/postgres"
	"github.com/stretchr/testify/require"
)

func TestHealthz(t *testing.T) {
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	healthz().ServeHTTP(w, r)
	require.Equal(t, 200, w.Code)
}

func TestReadyz_integration(t *testing.T) {
	dsn := os.Getenv("INTEGRATION_DATABASE_URL")
	if dsn == "" {
		t.Skip("INTEGRATION_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := postgres.NewPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/readyz", nil)
	readyz(pool).ServeHTTP(w, r)
	require.Equal(t, 200, w.Code)
}
