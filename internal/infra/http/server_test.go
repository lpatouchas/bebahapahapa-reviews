package httpserver

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/app"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/app/auth"
	appreview "github.com/lpatouchas/bebahapahapa-reviews/internal/app/review"
	appsubject "github.com/lpatouchas/bebahapahapa-reviews/internal/app/subject"
	appuser "github.com/lpatouchas/bebahapahapa-reviews/internal/app/user"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/config"
)

func TestNewRouter_healthAndMetrics(t *testing.T) {
	cfg := config.Config{
		AppEnv:             "development",
		HTTPAddr:           ":0",
		LogLevel:           "info",
		LogFormat:          "text",
		DatabaseURL:        "postgres://x:y@127.0.0.1:1/nope?sslmode=disable",
		JWTSecret:          "01234567890123456789012345678901",
		JWTExpiration:      time.Hour,
		CORSAllowedOrigins: []string{"http://localhost:3000"},
		RequestTimeout:     5 * time.Second,
		RateLimitRPS:       1000,
		RateLimitBurst:     2000,
		MigrationsPath:     "file://migrations",
	}

	svcs := app.Services{
		Auth:        &auth.MockService{},
		User:        &appuser.MockService{},
		Review:      &appreview.MockService{},
		ReviewViews: &appreview.MockViewService{},
		Subject:     &appsubject.MockService{},
	}
	reg := prometheus.NewRegistry()

	h := NewRouter(cfg, svcs, nil, reg)

	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	h.ServeHTTP(w, r)
	require.Equal(t, 200, w.Code)

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodGet, "/readyz", nil)
	h.ServeHTTP(w, r)
	require.Equal(t, 503, w.Code)

	w = httptest.NewRecorder()
	r = httptest.NewRequest(http.MethodGet, "/metrics", nil)
	h.ServeHTTP(w, r)
	require.Equal(t, 200, w.Code)
}

func TestSecurityHeaders_productionHSTS(t *testing.T) {
	cfg := config.Config{AppEnv: "production"}
	mw := securityHeaders(cfg)
	h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	w := httptest.NewRecorder()
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	h.ServeHTTP(w, r)
	require.NotEmpty(t, w.Header().Get("Strict-Transport-Security"))
}
