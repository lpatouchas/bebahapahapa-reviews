package postgres

import "github.com/prometheus/client_golang/prometheus"

type DBQueryMetrics struct {
	Duration *prometheus.HistogramVec
	Errors   *prometheus.CounterVec
}

func NewDBQueryMetrics(reg prometheus.Registerer) *DBQueryMetrics {
	dur := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "db_query_duration_seconds",
		Help:    "Duration of repository calls",
		Buckets: prometheus.DefBuckets,
	}, []string{"method", "entity"})
	errs := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "db_query_errors_total",
		Help: "Repository errors",
	}, []string{"method", "entity"})
	reg.MustRegister(dur, errs)
	return &DBQueryMetrics{Duration: dur, Errors: errs}
}
