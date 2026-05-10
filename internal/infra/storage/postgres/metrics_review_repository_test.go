package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/review"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestMetricsReviewRepository_delegates(t *testing.T) {
	inner := review.MockRepository{}
	reg := prometheus.NewRegistry()
	metrics := NewDBQueryMetrics(reg)
	m := NewMetricsReviewRepository(&inner, metrics)

	ctx := context.Background()
	id := uuid.New()

	inner.On("FindByID", ctx, id).Return((*review.Review)(nil), domain.ErrNotFound)
	_, err := m.FindByID(ctx, id)
	require.ErrorIs(t, err, domain.ErrNotFound)
}
