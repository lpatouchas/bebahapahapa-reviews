package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/app"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/config"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/http/middleware"
	httpSwagger "github.com/swaggo/http-swagger/v2"
)

func NewRouter(cfg config.Config, svcs app.Services, pool *pgxpool.Pool, prom *prometheus.Registry) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RequestLogger)
	r.Use(middleware.HTTPMetrics(prom))
	r.Use(middleware.RequestTimeout(cfg.RequestTimeout))
	r.Use(middleware.RateLimit(cfg.RateLimitRPS, cfg.RateLimitBurst))
	r.Use(securityHeaders(cfg))
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           86400,
	}))

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	r.Get("/metrics", promhttp.HandlerFor(prom, promhttp.HandlerOpts{}).ServeHTTP)
	r.Get("/healthz", healthz())
	r.Get("/readyz", readyz(pool))

	registerAuthRoutes(r, svcs.Auth)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(middleware.BearerAuth(svcs.Auth))
		r.Get("/users/{id}/reviews", listReviewsByUser(svcs.ReviewViews))
		registerReviewRoutes(r, svcs.Review, svcs.ReviewViews)
		registerUserRoutes(r, svcs.User)
	})

	return r
}

func securityHeaders(cfg config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Frame-Options", "DENY")
			if cfg.AppEnv == "production" {
				w.Header().Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}
			next.ServeHTTP(w, r)
		})
	}
}
