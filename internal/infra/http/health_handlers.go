package httpserver

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// healthz reports liveness.
//
// @Summary Liveness probe
// @Description Returns ok when the API process is alive.
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Router /healthz [get]
func healthz() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		writeHealthStatus(w, http.StatusOK, "ok")
	}
}

// readyz reports readiness based on database connectivity.
//
// @Summary Readiness probe
// @Description Returns ready when dependencies are available.
// @Tags health
// @Produce json
// @Success 200 {object} HealthResponse
// @Failure 503 {object} HealthResponse
// @Router /readyz [get]
func readyz(pool *pgxpool.Pool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if pool == nil {
			writeHealthStatus(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			writeHealthStatus(w, http.StatusServiceUnavailable, "unavailable")
			return
		}
		writeHealthStatus(w, http.StatusOK, "ready")
	}
}

func writeHealthStatus(w http.ResponseWriter, statusCode int, status string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
}
