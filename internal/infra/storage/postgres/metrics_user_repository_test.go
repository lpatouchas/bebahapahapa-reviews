package postgres

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain"
	"github.com/lpatouchas/bebahapahapa-reviews/internal/domain/user"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestMetricsUserRepository_delegates(t *testing.T) {
	inner := user.MockRepository{}
	reg := prometheus.NewRegistry()
	metrics := NewDBQueryMetrics(reg)
	m := NewMetricsUserRepository(&inner, metrics)

	ctx := context.Background()
	id := uuid.New()

	inner.On("FindByID", ctx, id).Return((*user.User)(nil), domain.ErrNotFound)
	_, err := m.FindByID(ctx, id)
	require.ErrorIs(t, err, domain.ErrNotFound)

	inner.On("ExistsByUsername", ctx, "u").Return(true, nil)
	ok, err := m.ExistsByUsername(ctx, "u")
	require.NoError(t, err)
	require.True(t, ok)
}
