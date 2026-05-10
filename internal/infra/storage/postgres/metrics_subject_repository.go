package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
)

type MetricsSubjectRepository struct {
	inner   subject.Repository
	metrics *DBQueryMetrics
}

func NewMetricsSubjectRepository(inner subject.Repository, m *DBQueryMetrics) *MetricsSubjectRepository {
	return &MetricsSubjectRepository{inner: inner, metrics: m}
}

func (m *MetricsSubjectRepository) Upsert(ctx context.Context, s *subject.Subject) (*subject.Subject, error) {
	start := time.Now()
	out, err := m.inner.Upsert(ctx, s)
	m.observeDuration("Upsert", "subject", start, err)
	return out, err
}

func (m *MetricsSubjectRepository) FindByID(ctx context.Context, id uuid.UUID) (*subject.Subject, error) {
	start := time.Now()
	out, err := m.inner.FindByID(ctx, id)
	m.observeDuration("FindByID", "subject", start, err)
	return out, err
}

func (m *MetricsSubjectRepository) FindByExternalRef(ctx context.Context, subjectType subject.SubjectType, ref subject.ExternalRef) (*subject.Subject, error) {
	start := time.Now()
	out, err := m.inner.FindByExternalRef(ctx, subjectType, ref)
	m.observeDuration("FindByExternalRef", "subject", start, err)
	return out, err
}

func (m *MetricsSubjectRepository) FindByIDs(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]*subject.Subject, error) {
	start := time.Now()
	out, err := m.inner.FindByIDs(ctx, ids)
	m.observeDuration("FindByIDs", "subject", start, err)
	return out, err
}

func (m *MetricsSubjectRepository) observeDuration(method, entity string, start time.Time, err error) {
	m.metrics.Duration.WithLabelValues(method, entity).Observe(time.Since(start).Seconds())
	if err != nil {
		m.metrics.Errors.WithLabelValues(method, entity).Inc()
	}
}
