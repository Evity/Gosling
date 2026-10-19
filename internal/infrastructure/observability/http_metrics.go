package observability

import (
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

type metricKey struct {
	method, route string
	status        int
}
type metric struct {
	count    uint64
	duration float64
}
type HTTPMetrics struct {
	mu     sync.Mutex
	values map[metricKey]metric
}

func NewHTTPMetrics() *HTTPMetrics { return &HTTPMetrics{values: make(map[metricKey]metric)} }

func (m *HTTPMetrics) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		started := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		method := c.Request.Method
		switch method {
		case http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions:
		default:
			method = "OTHER"
		}
		key := metricKey{method: method, route: route, status: c.Writer.Status()}
		m.mu.Lock()
		value := m.values[key]
		value.count++
		value.duration += time.Since(started).Seconds()
		m.values[key] = value
		m.mu.Unlock()
	}
}

func (m *HTTPMetrics) Serve(c *gin.Context) {
	m.mu.Lock()
	values := make(map[metricKey]metric, len(m.values))
	for key, value := range m.values {
		values[key] = value
	}
	m.mu.Unlock()
	c.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	c.Status(http.StatusOK)
	if _, err := fmt.Fprintln(c.Writer, "# TYPE gosling_http_requests_total counter\n# TYPE gosling_http_duration_seconds summary"); err != nil {
		slog.ErrorContext(c.Request.Context(), "export metrics", "error", err)
		return
	}
	for key, value := range values {
		labels := fmt.Sprintf("method=%q,route=%q,status=%q", key.method, key.route, fmt.Sprint(key.status))
		if _, err := fmt.Fprintf(c.Writer, "gosling_http_requests_total{%s} %d\ngosling_http_duration_seconds_sum{%s} %.9f\ngosling_http_duration_seconds_count{%s} %d\n", labels, value.count, labels, value.duration, labels, value.count); err != nil {
			slog.ErrorContext(c.Request.Context(), "export metrics", "error", err)
			return
		}
	}
}
