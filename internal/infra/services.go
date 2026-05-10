package infra

import (
	"context"
	"errors"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/app"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/config"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/metrics"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/infra/storage/postgres"
)

type Services struct {
	Pool        *pgxpool.Pool
	App         app.Services
	Prom        *prometheus.Registry
	SubjectRepo subject.Repository
}

func NewServices(ctx context.Context, cfg config.Config) (*Services, error) {
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, err
	}
	reg := metrics.NewRegistry()
	dbm := postgres.NewDBQueryMetrics(reg)

	userRepo := postgres.NewMetricsUserRepository(postgres.NewUserRepository(pool), dbm)
	reviewRepo := postgres.NewMetricsReviewRepository(postgres.NewReviewRepository(pool), dbm)
	subjectRepo := postgres.NewMetricsSubjectRepository(postgres.NewSubjectRepository(pool), dbm)

	appSvcs := app.NewServices(userRepo, reviewRepo, subjectRepo, cfg.JWTSecret, cfg.JWTExpiration)

	return &Services{Pool: pool, App: appSvcs, Prom: reg, SubjectRepo: subjectRepo}, nil
}

func RunMigrations(migrationsURL, databaseURL string) error {
	m, err := migrate.New(migrationsURL, databaseURL)
	if err != nil {
		return err
	}
	defer func() { _, _ = m.Close() }()
	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}
	return nil
}

func StartBackgroundJobs(ctx context.Context, pool *pgxpool.Pool, reg *prometheus.Registry) {
	postgres.StartPoolMetricsCollector(ctx, pool, reg, 15*time.Second)
}
