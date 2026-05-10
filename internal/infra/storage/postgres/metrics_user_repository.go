package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
)

type MetricsUserRepository struct {
	inner   user.Repository
	metrics *DBQueryMetrics
}

func NewMetricsUserRepository(inner user.Repository, m *DBQueryMetrics) *MetricsUserRepository {
	return &MetricsUserRepository{inner: inner, metrics: m}
}

func (m *MetricsUserRepository) Create(ctx context.Context, u *user.User) error {
	return m.observe("Create", "user", func() error { return m.inner.Create(ctx, u) })
}

func (m *MetricsUserRepository) FindByID(ctx context.Context, id uuid.UUID) (*user.User, error) {
	start := time.Now()
	u, err := m.inner.FindByID(ctx, id)
	m.observeDuration("FindByID", "user", start, err)
	return u, err
}

func (m *MetricsUserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	start := time.Now()
	u, err := m.inner.FindByEmail(ctx, email)
	m.observeDuration("FindByEmail", "user", start, err)
	return u, err
}

func (m *MetricsUserRepository) FindAll(ctx context.Context, params domain.PageParams) (domain.PagedResult[user.User], error) {
	start := time.Now()
	res, err := m.inner.FindAll(ctx, params)
	m.observeDuration("FindAll", "user", start, err)
	return res, err
}

func (m *MetricsUserRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	start := time.Now()
	ok, err := m.inner.ExistsByUsername(ctx, username)
	m.observeDuration("ExistsByUsername", "user", start, err)
	return ok, err
}

func (m *MetricsUserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	start := time.Now()
	ok, err := m.inner.ExistsByEmail(ctx, email)
	m.observeDuration("ExistsByEmail", "user", start, err)
	return ok, err
}

func (m *MetricsUserRepository) observe(method, entity string, fn func() error) error {
	start := time.Now()
	err := fn()
	m.observeDuration(method, entity, start, err)
	return err
}

func (m *MetricsUserRepository) observeDuration(method, entity string, start time.Time, err error) {
	m.metrics.Duration.WithLabelValues(method, entity).Observe(time.Since(start).Seconds())
	if err != nil {
		m.metrics.Errors.WithLabelValues(method, entity).Inc()
	}
}
