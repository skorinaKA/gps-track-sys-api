package main

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

// Metrics структура для хранения кастомных метрик
type Metrics struct {
	// HTTP метрики
	HTTPRequestsTotal   *prometheus.CounterVec
	HTTPRequestDuration *prometheus.HistogramVec

	// Бизнес-метрики
	ActiveUsers   prometheus.Gauge
	ActiveDevices prometheus.Gauge
	TotalUsers    prometheus.Gauge
	TotalDevices  prometheus.Gauge

	// Метрики базы данных
	DatabaseQueriesTotal *prometheus.CounterVec
	DatabaseDuration     *prometheus.HistogramVec
}

// NewMetrics создает только кастомные метрики
func NewMetrics() *Metrics {
	// Используем отдельный регистратор для избежания конфликтов
	registry := prometheus.NewRegistry()

	// Регистрируем стандартные метрики Go
	registry.MustRegister(collectors.NewGoCollector())
	registry.MustRegister(collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))

	metrics := &Metrics{
		// HTTP метрики
		HTTPRequestsTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "gps_http_requests_total",
				Help: "Total number of HTTP requests",
			},
			[]string{"method", "path", "status"},
		),

		HTTPRequestDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "gps_http_request_duration_seconds",
				Help:    "HTTP request duration in seconds",
				Buckets: prometheus.DefBuckets,
			},
			[]string{"method", "path"},
		),

		// Бизнес-метрики
		ActiveUsers: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "gps_active_users",
				Help: "Number of active users",
			},
		),

		ActiveDevices: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "gps_active_devices",
				Help: "Number of active devices",
			},
		),

		TotalUsers: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "gps_total_users",
				Help: "Total number of users",
			},
		),

		TotalDevices: prometheus.NewGauge(
			prometheus.GaugeOpts{
				Name: "gps_total_devices",
				Help: "Total number of devices",
			},
		),

		// Метрики базы данных
		DatabaseQueriesTotal: prometheus.NewCounterVec(
			prometheus.CounterOpts{
				Name: "gps_database_queries_total",
				Help: "Total number of database queries",
			},
			[]string{"type", "table"},
		),

		DatabaseDuration: prometheus.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "gps_database_query_duration_seconds",
				Help:    "Database query duration in seconds",
				Buckets: []float64{0.001, 0.005, 0.01, 0.05, 0.1, 0.5, 1, 5},
			},
			[]string{"type", "table"},
		),
	}

	// Регистрируем кастомные метрики в нашем регистраторе
	registry.MustRegister(
		metrics.HTTPRequestsTotal,
		metrics.HTTPRequestDuration,
		metrics.ActiveUsers,
		metrics.ActiveDevices,
		metrics.TotalUsers,
		metrics.TotalDevices,
		metrics.DatabaseQueriesTotal,
		metrics.DatabaseDuration,
	)

	// Используем глобальный регистратор для кастомных метрик
	prometheus.MustRegister(
		metrics.HTTPRequestsTotal,
		metrics.HTTPRequestDuration,
		metrics.ActiveUsers,
		metrics.ActiveDevices,
		metrics.TotalUsers,
		metrics.TotalDevices,
		metrics.DatabaseQueriesTotal,
		metrics.DatabaseDuration,
	)

	return metrics
}

// PrometheusMiddleware middleware для отслеживания HTTP запросов
func (m *Metrics) PrometheusMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Пропускаем метрики
		if r.URL.Path == "/metrics" || r.URL.Path == "/health" {
			next.ServeHTTP(w, r)
			return
		}

		start := time.Now()

		// Используем chi middleware для ResponseWriter
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)

		// Обрабатываем запрос
		next.ServeHTTP(ww, r)

		duration := time.Since(start).Seconds()

		// Записываем метрики
		m.HTTPRequestDuration.WithLabelValues(r.Method, r.URL.Path).Observe(duration)
		m.HTTPRequestsTotal.WithLabelValues(r.Method, r.URL.Path, http.StatusText(ww.Status())).Inc()
	})
}

// UpdateUserMetrics обновляет метрики пользователей
func (m *Metrics) UpdateUserMetrics(active, total int) {
	m.ActiveUsers.Set(float64(active))
	m.TotalUsers.Set(float64(total))
}

// UpdateDeviceMetrics обновляет метрики устройств
func (m *Metrics) UpdateDeviceMetrics(active, total int) {
	m.ActiveDevices.Set(float64(active))
	m.TotalDevices.Set(float64(total))
}

// TrackDatabaseQuery отслеживает запрос к БД
func (m *Metrics) TrackDatabaseQuery(queryType, table string, duration time.Duration) {
	m.DatabaseQueriesTotal.WithLabelValues(queryType, table).Inc()
	m.DatabaseDuration.WithLabelValues(queryType, table).Observe(duration.Seconds())
}
