package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	applogger "github.com/lpatouchas/bebahapahapa-reviews/internal/pkg/logger"
	"github.com/stretchr/testify/require"
)

func TestRequestID_TableDriven(t *testing.T) {
	tests := []struct {
		name            string
		incomingHeader  string
		expectedHeader  string
	}{
		{name: "generates request id", incomingHeader: "", expectedHeader: "non-empty"},
		{name: "echoes request id", incomingHeader: "abc", expectedHeader: "abc"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				require.NotEmpty(t, applogger.RequestIDFromContext(r.Context()))
				w.WriteHeader(200)
			}))
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			if tt.incomingHeader != "" {
				r.Header.Set("X-Request-ID", tt.incomingHeader)
			}
			h.ServeHTTP(w, r)
			if tt.expectedHeader == "non-empty" {
				require.NotEmpty(t, w.Header().Get("X-Request-ID"))
			} else {
				require.Equal(t, tt.expectedHeader, w.Header().Get("X-Request-ID"))
			}
		})
	}
}

func TestRequestLogger_TableDriven(t *testing.T) {
	tests := []struct {
		name         string
		handler      http.HandlerFunc
		expectedCode int
	}{
		{name: "status 201", handler: func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(201) }, expectedCode: 201},
		{name: "status 200 default", handler: func(w http.ResponseWriter, r *http.Request) {}, expectedCode: 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := RequestLogger(tt.handler)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/x", nil)
			h.ServeHTTP(w, r)
			require.Equal(t, tt.expectedCode, w.Code)
		})
	}
}

func TestWrapResponseWriterWriteHeader_TableDriven(t *testing.T) {
	tests := []struct {
		name   string
		status int
	}{
		{name: "404", status: 404},
		{name: "500", status: 500},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			ww := &wrapResponseWriter{ResponseWriter: w, status: 200}
			ww.WriteHeader(tt.status)
			require.Equal(t, tt.status, ww.status)
		})
	}
}
