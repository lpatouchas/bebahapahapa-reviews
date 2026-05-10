package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestHTTPMetrics_TableDriven(t *testing.T) {
	tests := []struct {
		name         string
		method       string
		path         string
		contentLen   int64
		expectedCode int
	}{
		{name: "records get", method: http.MethodGet, path: "/z", contentLen: 10, expectedCode: 202},
		{name: "records post", method: http.MethodPost, path: "/z", contentLen: 0, expectedCode: 202},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reg := prometheus.NewRegistry()
			mw := HTTPMetrics(reg)
			called := false
			h := mw(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				called = true
				w.WriteHeader(202)
				_, _ = w.Write([]byte("ok"))
			}))

			r := httptest.NewRequest(tt.method, tt.path, nil)
			r.ContentLength = tt.contentLen
			w := httptest.NewRecorder()
			router := chi.NewRouter()
			router.Method(tt.method, "/z", h)
			router.ServeHTTP(w, r)

			require.True(t, called)
			require.Equal(t, tt.expectedCode, w.Code)
		})
	}
}

func TestChiRoutePattern_TableDriven(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		withChiCtx bool
		expected   string
	}{
		{name: "no chi context", path: "/a", withChiCtx: false, expected: "/a"},
		{name: "with chi context", path: "/z", withChiCtx: true, expected: "/z"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodGet, tt.path, nil)
			if !tt.withChiCtx {
				require.Equal(t, tt.expected, chiRoutePattern(r))
				return
			}
			router := chi.NewRouter()
			router.Get("/z", func(w http.ResponseWriter, req *http.Request) {
				require.Equal(t, tt.expected, chiRoutePattern(req))
				w.WriteHeader(200)
			})
			w := httptest.NewRecorder()
			router.ServeHTTP(w, r)
			require.Equal(t, 200, w.Code)
		})
	}
}
