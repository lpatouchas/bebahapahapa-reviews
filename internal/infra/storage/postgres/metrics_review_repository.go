package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
)

type MetricsReviewRepository struct {
	inner   review.Repository
	metrics *DBQueryMetrics
}

func NewMetricsReviewRepository(inner review.Repository, m *DBQueryMetrics) *MetricsReviewRepository {
	return &MetricsReviewRepository{inner: inner, metrics: m}
}

func (m *MetricsReviewRepository) Create(ctx context.Context, r *review.Review) error {
	return m.observe("Create", "review", func() error { return m.inner.Create(ctx, r) })
}

func (m *MetricsReviewRepository) FindByID(ctx context.Context, id uuid.UUID) (*review.Review, error) {
	start := time.Now()
	rev, err := m.inner.FindByID(ctx, id)
	m.observeDuration("FindByID", "review", start, err)
	return rev, err
}

func (m *MetricsReviewRepository) FindAll(ctx context.Context, params review.ListParams) (domain.PagedResult[review.Review], error) {
	start := time.Now()
	res, err := m.inner.FindAll(ctx, params)
	m.observeDuration("FindAll", "review", start, err)
	return res, err
}

func (m *MetricsReviewRepository) FindByUserID(ctx context.Context, userID uuid.UUID, params domain.PageParams) (domain.PagedResult[review.Review], error) {
	start := time.Now()
	res, err := m.inner.FindByUserID(ctx, userID, params)
	m.observeDuration("FindByUserID", "review", start, err)
	return res, err
}

func (m *MetricsReviewRepository) FindBySubjectID(ctx context.Context, subjectID uuid.UUID, excludeReviewID *uuid.UUID, params domain.PageParams) (domain.PagedResult[review.Review], error) {
	start := time.Now()
	res, err := m.inner.FindBySubjectID(ctx, subjectID, excludeReviewID, params)
	m.observeDuration("FindBySubjectID", "review", start, err)
	return res, err
}

func (m *MetricsReviewRepository) CountBySubjectIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]int64, error) {
	start := time.Now()
	out, err := m.inner.CountBySubjectIDs(ctx, ids)
	m.observeDuration("CountBySubjectIDs", "review", start, err)
	return out, err
}

func (m *MetricsReviewRepository) Update(ctx context.Context, r *review.Review) error {
	return m.observe("Update", "review", func() error { return m.inner.Update(ctx, r) })
}

func (m *MetricsReviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return m.observe("Delete", "review", func() error { return m.inner.Delete(ctx, id) })
}

func (m *MetricsReviewRepository) observe(method, entity string, fn func() error) error {
	start := time.Now()
	err := fn()
	m.observeDuration(method, entity, start, err)
	return err
}

func (m *MetricsReviewRepository) observeDuration(method, entity string, start time.Time, err error) {
	m.metrics.Duration.WithLabelValues(method, entity).Observe(time.Since(start).Seconds())
	if err != nil {
		m.metrics.Errors.WithLabelValues(method, entity).Inc()
	}
}
