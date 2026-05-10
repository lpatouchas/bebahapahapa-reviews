package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
)

func StartPoolMetricsCollector(ctx context.Context, pool *pgxpool.Pool, reg prometheus.Registerer, interval time.Duration) {
	conn := prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Name: "db_pool_connections_total",
		Help: "PostgreSQL pool connections by state",
	}, []string{"state"})
	acquires := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "db_pool_acquire_count_total",
		Help: "Cumulative successful acquires from the pool",
	})
	acquireDur := prometheus.NewHistogram(prometheus.HistogramOpts{
		Name:    "db_pool_acquire_duration_seconds",
		Help:    "Time spent waiting for a connection",
		Buckets: prometheus.DefBuckets,
	})
	reg.MustRegister(conn, acquires, acquireDur)

	var lastAcquires int64
	var lastAcquireDur time.Duration

	ticker := time.NewTicker(interval)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				st := pool.Stat()
				conn.WithLabelValues("idle").Set(float64(st.IdleConns()))
				conn.WithLabelValues("in_use").Set(float64(st.AcquiredConns()))
				conn.WithLabelValues("total").Set(float64(st.TotalConns()))

				acq := st.AcquireCount()
				if acq > lastAcquires {
					acquires.Add(float64(acq - lastAcquires))
					lastAcquires = acq
				}
				dur := st.AcquireDuration()
				if dur > lastAcquireDur {
					acquireDur.Observe((dur - lastAcquireDur).Seconds())
					lastAcquireDur = dur
				}
			}
		}
	}()
}
