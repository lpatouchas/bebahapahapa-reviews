package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRequestTimeout_TableDriven(t *testing.T) {
	tests := []struct {
		name     string
		timeout  time.Duration
	}{
		{name: "sets short deadline", timeout: 50 * time.Millisecond},
		{name: "sets longer deadline", timeout: 200 * time.Millisecond},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got context.Context
			h := RequestTimeout(tt.timeout)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got = r.Context()
				w.WriteHeader(200)
			}))
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/", nil)
			h.ServeHTTP(w, r)
			deadline, ok := got.Deadline()
			require.True(t, ok)
			require.True(t, deadline.Before(time.Now().Add(time.Minute)))
		})
	}
}
