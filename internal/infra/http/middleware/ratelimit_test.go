package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRateLimit_TableDriven(t *testing.T) {
	tests := []struct {
		name          string
		rps           float64
		burst         int
		firstCode     int
		secondCode    int
		remoteAddress string
	}{
		{name: "allows then blocks", rps: 1000, burst: 1, firstCode: 200, secondCode: http.StatusTooManyRequests, remoteAddress: "1.2.3.4:1234"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := RateLimit(tt.rps, tt.burst)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(200)
			}))

			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.RemoteAddr = tt.remoteAddress

			w1 := httptest.NewRecorder()
			h.ServeHTTP(w1, req)
			require.Equal(t, tt.firstCode, w1.Code)

			w2 := httptest.NewRecorder()
			h.ServeHTTP(w2, req.Clone(req.Context()))
			require.Equal(t, tt.secondCode, w2.Code)
		})
	}
}
