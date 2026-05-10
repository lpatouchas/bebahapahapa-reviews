package postgres

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestStartPoolMetricsCollector_stopsWithContext(t *testing.T) {
	dsn := os.Getenv("INTEGRATION_DATABASE_URL")
	if dsn == "" {
		t.Skip("INTEGRATION_DATABASE_URL not set")
	}
	ctx, cancel := context.WithCancel(context.Background())
	reg := prometheus.NewRegistry()

	pool, err := NewPool(ctx, dsn)
	require.NoError(t, err)
	defer pool.Close()

	StartPoolMetricsCollector(ctx, pool, reg, 20*time.Millisecond)
	cancel()
	time.Sleep(60 * time.Millisecond)
}

func TestStartPoolMetricsCollector_poolStatPaths(t *testing.T) {
	dsn := os.Getenv("INTEGRATION_DATABASE_URL")
	if dsn == "" {
		t.Skip("INTEGRATION_DATABASE_URL not set")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	reg := prometheus.NewRegistry()

	cfg, err := pgxpool.ParseConfig(dsn)
	require.NoError(t, err)
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	require.NoError(t, err)
	defer pool.Close()

	StartPoolMetricsCollector(ctx, pool, reg, 10*time.Millisecond)
	time.Sleep(40 * time.Millisecond)
}
