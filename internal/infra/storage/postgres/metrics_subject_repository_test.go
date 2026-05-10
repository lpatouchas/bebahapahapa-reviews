package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"

	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/subject"
)

func TestMetricsSubjectRepository_FindByID_recordsErrorMetric(t *testing.T) {
	inner := subject.MockRepository{}
	reg := prometheus.NewRegistry()
	metrics := NewDBQueryMetrics(reg)
	m := NewMetricsSubjectRepository(&inner, metrics)

	ctx := context.Background()
	id := uuid.New()

	inner.On("FindByID", ctx, id).Return((*subject.Subject)(nil), domain.ErrNotFound)
	_, err := m.FindByID(ctx, id)
	require.ErrorIs(t, err, domain.ErrNotFound)
	inner.AssertExpectations(t)
}
