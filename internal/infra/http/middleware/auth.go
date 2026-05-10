package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/app/auth"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/dto"
)

func BearerAuth(svc auth.Service) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			token, ok := parseBearerToken(h)
			if !ok {
				writeUnauthorized(w)
				return
			}
			if len(token) < 10 {
				writeUnauthorized(w)
				return
			}
			id, err := svc.ParseSubject(r.Context(), token)
			if err != nil {
				writeUnauthorized(w)
				return
			}
			next.ServeHTTP(w, r.WithContext(WithUserID(r.Context(), id)))
		})
	}
}

func parseBearerToken(h string) (string, bool) {
	h = strings.TrimSpace(h)
	if h == "" {
		return "", false
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 {
		return "", false
	}
	if strings.ToLower(strings.TrimSpace(parts[0])) != "bearer" {
		return "", false
	}
	return strings.TrimSpace(parts[1]), true
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_ = json.NewEncoder(w).Encode(dto.ErrorResponse{
		Code:    "UNAUTHORIZED",
		Message: "Missing or invalid token",
	})
}
