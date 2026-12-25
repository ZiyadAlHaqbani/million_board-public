package services

import (
	"net/http"
	"strings"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type _PROM_CLIENT_ struct {
	Registry *prometheus.Registry

	// Business metrics
	LoginCounter    prometheus.Counter
	RegisterCounter prometheus.Counter

	// Logic/Grouping metrics
	EndpointRequests *prometheus.CounterVec
	BytesSent        *prometheus.CounterVec
}

var PROM _PROM_CLIENT_

func init() {
	reg := prometheus.NewRegistry()

	login := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "auth_logins_total",
		Help: "Total number of successful logins",
	})

	register := prometheus.NewCounter(prometheus.CounterOpts{
		Name: "auth_registers_total",
		Help: "Total number of new player registrations",
	})

	endpointRequests := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Number of HTTP requests grouped by module (first path segment)",
		},
		[]string{"module", "method", "status"},
	)

	bytesSent := prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_bytes_written_total",
			Help: "Total bytes written grouped by module",
		},
		[]string{"module"},
	)

	// Pull-based gauge for active users
	activeUsers := prometheus.NewGaugeFunc(
		prometheus.GaugeOpts{
			Name: "game_active_users_count",
			Help: "Current count of active users in the last 5 minutes",
		},
		func() float64 {
			return float64(Mongo.GetActivePlayerCount())
		},
	)

	// Register them
	reg.MustRegister(login, register, endpointRequests, bytesSent, activeUsers)

	PROM = _PROM_CLIENT_{
		Registry:         reg,
		LoginCounter:     login,
		RegisterCounter:  register,
		EndpointRequests: endpointRequests,
		BytesSent:        bytesSent,
	}
}

// GetMetricsHandler returns the internal /metrics endpoint handler
func (p *_PROM_CLIENT_) GetMetricsHandler() http.Handler {
	return promhttp.HandlerFor(p.Registry, promhttp.HandlerOpts{})
}

// RecordLogin increments the login counter
func (p *_PROM_CLIENT_) RecordLogin() {
	p.LoginCounter.Inc()
}

// RecordRegister increments the register counter
func (p *_PROM_CLIENT_) RecordRegister() {
	p.RegisterCounter.Inc()
}

// ResponseWriterInterceptor wraps http.ResponseWriter to capture status and bytes written
type ResponseWriterInterceptor struct {
	http.ResponseWriter
	StatusCode   int
	BytesWritten int64
}

func (w *ResponseWriterInterceptor) Write(b []byte) (int, error) {
	n, err := w.ResponseWriter.Write(b)
	w.BytesWritten += int64(n)
	return n, err
}

func (w *ResponseWriterInterceptor) WriteHeader(statusCode int) {
	w.StatusCode = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}

// Middleware groups calls by first segment and tracks bandwidth
func (p *_PROM_CLIENT_) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. Identify "Module" (first path segment)
		// anything unknown is grouped, every new label value stays in memory forever
		module, _, _ := strings.Cut(strings.TrimPrefix(r.URL.Path, "/"), "/")
		switch module {
		case "auth", "game", "ping":
		default:
			module = "other"
		}
		method := r.Method
		switch method {
		case http.MethodGet, http.MethodPost, http.MethodOptions:
		default:
			method = "other"
		}

		// 2. Wrap ResponseWriter to capture details
		interceptor := &ResponseWriterInterceptor{
			ResponseWriter: w,
			StatusCode:     http.StatusOK, // default
		}

		// 3. Serve the request
		next.ServeHTTP(interceptor, r)

		// 4. Update Metrics (CounterVec handles labels)
		statusStr := "2xx"
		if interceptor.StatusCode >= 400 && interceptor.StatusCode < 500 {
			statusStr = "4xx"
		} else if interceptor.StatusCode >= 500 {
			statusStr = "5xx"
		}

		p.EndpointRequests.WithLabelValues(module, method, statusStr).Inc()
		p.BytesSent.WithLabelValues(module).Add(float64(interceptor.BytesWritten))
	})
}
