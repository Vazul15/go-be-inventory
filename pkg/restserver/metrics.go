package restserver

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
)

type serverMetrics struct {
	requestsTotal    *prometheus.CounterVec
	requestDuration  *prometheus.HistogramVec
	requestsInFlight prometheus.Gauge
}

func newServerMetrics(registerer prometheus.Registerer) (*serverMetrics, error) {
	metrics := &serverMetrics{
		requestsTotal: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "http_server_requests_total",
			Help: "Total number of inbound HTTP requests.",
		}, []string{"method", "route", "code"}),
		requestDuration: prometheus.NewHistogramVec(prometheus.HistogramOpts{
			Name:    "http_server_request_duration_seconds",
			Help:    "Duration of inbound HTTP requests in seconds.",
			Buckets: prometheus.DefBuckets,
		}, []string{"method", "route", "code"}),
		requestsInFlight: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "http_server_requests_in_flight",
			Help: "Number of inbound HTTP requests currently being served.",
		}),
	}
	collectors := []prometheus.Collector{metrics.requestsTotal, metrics.requestDuration, metrics.requestsInFlight}
	for index, collector := range collectors {
		if err := registerer.Register(collector); err != nil {
			for _, registered := range collectors[:index] {
				registerer.Unregister(registered)
			}
			return nil, fmt.Errorf("restserver: register HTTP metrics: %w", err)
		}
	}
	return metrics, nil
}

func (m *serverMetrics) middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		m.requestsInFlight.Inc()
		defer func() {
			m.requestsInFlight.Dec()
			route := c.FullPath()
			if route == "" {
				route = "unmatched"
			}
			method := boundedHTTPMethod(c.Request.Method)
			code := boundedHTTPCode(c.Writer.Status())
			m.requestsTotal.WithLabelValues(method, route, code).Inc()
			m.requestDuration.WithLabelValues(method, route, code).Observe(time.Since(started).Seconds())
		}()
		c.Next()
	}
}

func boundedHTTPMethod(method string) string {
	switch method {
	case http.MethodConnect, http.MethodDelete, http.MethodGet, http.MethodHead,
		http.MethodOptions, http.MethodPatch, http.MethodPost, http.MethodPut, http.MethodTrace:
		return method
	default:
		return "OTHER"
	}
}

func boundedHTTPCode(code int) string {
	if code < 100 || code > 599 {
		return "other"
	}
	return strconv.Itoa(code)
}
