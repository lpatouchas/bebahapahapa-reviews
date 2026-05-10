package middleware

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
)

func chiRoutePattern(r *http.Request) string {
	rc := chi.RouteContext(r.Context())
	if rc == nil {
		return r.URL.Path
	}
	if p := rc.RoutePattern(); p != "" {
		return p
	}
	return r.URL.Path
}

type metrics struct {
	inFlight prometheus.Gauge
	reqDur   *prometheus.HistogramVec
	reqCnt   *prometheus.CounterVec
	reqSize  *prometheus.HistogramVec
	respSize *prometheus.HistogramVec
}

func newHTTPMetrics(reg prometheus.Registerer) *metrics {
	m := &metrics{
		inFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_requests_in_flight",
			Help: "Current in-flight HTTP requests",
		}),
		reqDur: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "path"}),
		reqCnt: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "HTTP requests",
		}, []string{"method", "path", "status_code"}),
		reqSize: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_request_size_bytes",
			Help:    "HTTP request size",
			Buckets: prometheus.ExponentialBuckets(100, 10, 6),
		}, []string{"method", "path"}),
		respSize: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_response_size_bytes",
			Help:    "HTTP response size",
			Buckets: prometheus.ExponentialBuckets(100, 10, 6),
		}, []string{"method", "path"}),
	}
	reg.MustRegister(m.inFlight, m.reqDur, m.reqCnt, m.reqSize, m.respSize)
	return m
}

func HTTPMetrics(reg prometheus.Registerer) func(http.Handler) http.Handler {
	m := newHTTPMetrics(reg)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			path := chiRoutePattern(r)
			m.inFlight.Inc()
			defer m.inFlight.Dec()

			if r.ContentLength > 0 {
				m.reqSize.WithLabelValues(r.Method, path).Observe(float64(r.ContentLength))
			}

			start := time.Now()
			ww := &metricsResponseWriter{ResponseWriter: w}
			next.ServeHTTP(ww, r)
			status := strconv.Itoa(ww.status)
			m.reqDur.WithLabelValues(r.Method, path).Observe(time.Since(start).Seconds())
			m.reqCnt.WithLabelValues(r.Method, path, status).Inc()
			if ww.written > 0 {
				m.respSize.WithLabelValues(r.Method, path).Observe(float64(ww.written))
			}
		})
	}
}

type metricsResponseWriter struct {
	http.ResponseWriter
	status  int
	written int64
}

func (m *metricsResponseWriter) WriteHeader(code int) {
	m.status = code
	m.ResponseWriter.WriteHeader(code)
}

func (m *metricsResponseWriter) Write(b []byte) (int, error) {
	if m.status == 0 {
		m.status = 200
	}
	n, err := m.ResponseWriter.Write(b)
	m.written += int64(n)
	return n, err
}
