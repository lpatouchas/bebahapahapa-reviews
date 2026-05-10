package postgres

import (
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/require"
)

func TestNewDBQueryMetrics(t *testing.T) {
	reg := prometheus.NewRegistry()
	m := NewDBQueryMetrics(reg)
	require.NotNil(t, m)
	require.NotNil(t, m.Duration)
	require.NotNil(t, m.Errors)
}
