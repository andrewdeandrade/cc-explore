// Package metrics provides comprehensive observability instrumentation for GridTelemetry services.
// It implements the RED method (Rate, Errors, Duration) with support for both service-level
// and infrastructure-level metrics collection.
package metrics

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	unknownValue = "unknown"
	errorStatus  = "error"
)

// Metrics defines the interface for collecting application and infrastructure metrics
type Metrics interface {
	// RED Method - Request metrics with endpoint tagging after route matching
	IncrementRequests(method, endpoint, code string)
	IncrementErrors(method, endpoint, errorType string)
	ObserveRequestDuration(method, endpoint string, duration float64)

	// Database metrics (outgoing calls)
	IncrementDBQueries(operation, table, status string)
	ObserveDBQueryDuration(operation, table string, duration float64)

	// Business metrics
	IncrementSensorOperations(operation, status string)
	SetActiveSensors(count float64)

	// System health metrics
	SetServiceHealth(healthy bool)
	SetGoroutines(count float64)
	SetMemoryUsage(bytes float64)

	// Kafka producer metrics
	IncrementKafkaMessages(topic string, partition int, success bool)
	IncrementKafkaBytes(topic string, bytes int64)
	ObserveKafkaLatency(topic string, duration float64)
	IncrementKafkaErrors(topic string, errorType string)

	// HTTP handler for Prometheus scraping
	HTTPHandler() http.Handler

	// Shutdown gracefully
	Close() error
}

// PrometheusMetrics implements the Metrics interface using Prometheus client library
type PrometheusMetrics struct {
	config   *Config
	logger   *log.Helper
	registry *prometheus.Registry

	// RED method metrics
	requestsTotal   *prometheus.CounterVec
	errorsTotal     *prometheus.CounterVec
	requestDuration *prometheus.HistogramVec

	// Database metrics
	dbQueriesTotal  *prometheus.CounterVec
	dbQueryDuration *prometheus.HistogramVec

	// Business metrics
	sensorOperations *prometheus.CounterVec
	activeSensors    prometheus.Gauge

	// System metrics
	serviceHealth prometheus.Gauge
	goroutines    prometheus.Gauge
	memoryUsage   prometheus.Gauge

	// Kafka producer metrics
	kafkaMessagesTotal *prometheus.CounterVec
	kafkaBytesTotal    *prometheus.CounterVec
	kafkaLatency       *prometheus.HistogramVec
	kafkaErrorsTotal   *prometheus.CounterVec
}

// PrometheusParams holds the parameters for creating a new PrometheusMetrics instance
type PrometheusParams struct {
	Config *Config
	Logger log.Logger
}

// NewPrometheus creates a new Prometheus-based metrics implementation
func NewPrometheus(params PrometheusParams) (Metrics, error) {
	if params.Config == nil {
		params.Config = DefaultConfig()
	}

	helper := log.NewHelper(params.Logger)
	registry := prometheus.NewRegistry()

	pm := &PrometheusMetrics{
		config:   params.Config,
		logger:   helper,
		registry: registry,
	}

	// Initialize metrics with common labels
	if err := pm.initializeMetrics(); err != nil {
		return nil, fmt.Errorf("failed to initialize metrics: %w", err)
	}

	// Register metrics with registry
	pm.registerMetrics()

	helper.Infow("Prometheus metrics initialized successfully",
		"namespace", params.Config.Namespace,
		"subsystem", params.Config.Subsystem,
		"endpoint", params.Config.Endpoint,
		"service_name", params.Config.CommonTags.ServiceName)

	return pm, nil
}

// initializeMetrics creates all Prometheus metric objects
func (pm *PrometheusMetrics) initializeMetrics() error {
	// Common labels applied to all metrics
	commonLabels := prometheus.Labels{
		"service":     pm.config.CommonTags.ServiceName,
		"version":     pm.config.CommonTags.ServiceVersion,
		"environment": pm.config.CommonTags.Environment,
	}

	// RED method metrics - requests
	pm.requestsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "requests_total",
			Help:        "Total number of requests processed by endpoint and method",
			ConstLabels: commonLabels,
		},
		[]string{"method", "endpoint", "code"},
	)

	// RED method metrics - errors
	pm.errorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "errors_total",
			Help:        "Total number of errors by endpoint and error type",
			ConstLabels: commonLabels,
		},
		[]string{"method", "endpoint", "error_type"},
	)

	// RED method metrics - duration
	pm.requestDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "request_duration_seconds",
			Help:        "Request duration in seconds by endpoint",
			Buckets:     pm.config.LatencyBuckets,
			ConstLabels: commonLabels,
		},
		[]string{"method", "endpoint"},
	)

	// Database metrics
	pm.dbQueriesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "db_queries_total",
			Help:        "Total database queries by operation and status",
			ConstLabels: commonLabels,
		},
		[]string{"operation", "table", "status"},
	)

	pm.dbQueryDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "db_query_duration_seconds",
			Help:        "Database query duration in seconds",
			Buckets:     pm.config.LatencyBuckets,
			ConstLabels: commonLabels,
		},
		[]string{"operation", "table"},
	)

	// Business metrics
	pm.sensorOperations = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "sensor_operations_total",
			Help:        "Total sensor operations by type and status",
			ConstLabels: commonLabels,
		},
		[]string{"operation", "status"},
	)

	pm.activeSensors = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "active_sensors",
			Help:        "Current number of active sensors",
			ConstLabels: commonLabels,
		},
	)

	// System health metrics
	pm.serviceHealth = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "service_healthy",
			Help:        "Service health status (1=healthy, 0=unhealthy)",
			ConstLabels: commonLabels,
		},
	)

	pm.goroutines = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "goroutines",
			Help:        "Current number of goroutines",
			ConstLabels: commonLabels,
		},
	)

	pm.memoryUsage = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "memory_usage_bytes",
			Help:        "Current memory usage in bytes",
			ConstLabels: commonLabels,
		},
	)

	// Kafka producer metrics
	pm.kafkaMessagesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "kafka_producer_messages_total",
			Help:        "Total number of messages sent to Kafka by topic and success status",
			ConstLabels: commonLabels,
		},
		[]string{"topic", "status"},
	)

	pm.kafkaBytesTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "kafka_producer_bytes_total",
			Help:        "Total bytes sent to Kafka by topic",
			ConstLabels: commonLabels,
		},
		[]string{"topic"},
	)

	pm.kafkaLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "kafka_producer_latency_seconds",
			Help:        "Kafka producer latency in seconds by topic",
			Buckets:     pm.config.LatencyBuckets,
			ConstLabels: commonLabels,
		},
		[]string{"topic"},
	)

	pm.kafkaErrorsTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Namespace:   pm.config.Namespace,
			Subsystem:   pm.config.Subsystem,
			Name:        "kafka_producer_errors_total",
			Help:        "Total Kafka producer errors by topic and error type",
			ConstLabels: commonLabels,
		},
		[]string{"topic", "error_type"},
	)

	return nil
}

// registerMetrics registers all metrics with the Prometheus registry
func (pm *PrometheusMetrics) registerMetrics() {
	pm.registry.MustRegister(
		pm.requestsTotal,
		pm.errorsTotal,
		pm.requestDuration,
		pm.dbQueriesTotal,
		pm.dbQueryDuration,
		pm.sensorOperations,
		pm.activeSensors,
		pm.serviceHealth,
		pm.goroutines,
		pm.memoryUsage,
		pm.kafkaMessagesTotal,
		pm.kafkaBytesTotal,
		pm.kafkaLatency,
		pm.kafkaErrorsTotal,
	)
}

// RED Method implementation

func (pm *PrometheusMetrics) IncrementRequests(method, endpoint, code string) {
	pm.requestsTotal.WithLabelValues(method, endpoint, code).Inc()
}

func (pm *PrometheusMetrics) IncrementErrors(method, endpoint, errorType string) {
	pm.errorsTotal.WithLabelValues(method, endpoint, errorType).Inc()
}

func (pm *PrometheusMetrics) ObserveRequestDuration(method, endpoint string, duration float64) {
	pm.requestDuration.WithLabelValues(method, endpoint).Observe(duration)
}

// Database metrics implementation

func (pm *PrometheusMetrics) IncrementDBQueries(operation, table, status string) {
	pm.dbQueriesTotal.WithLabelValues(operation, table, status).Inc()
}

func (pm *PrometheusMetrics) ObserveDBQueryDuration(operation, table string, duration float64) {
	pm.dbQueryDuration.WithLabelValues(operation, table).Observe(duration)
}

// Business metrics implementation

func (pm *PrometheusMetrics) IncrementSensorOperations(operation, status string) {
	pm.sensorOperations.WithLabelValues(operation, status).Inc()
}

func (pm *PrometheusMetrics) SetActiveSensors(count float64) {
	pm.activeSensors.Set(count)
}

// System metrics implementation

func (pm *PrometheusMetrics) SetServiceHealth(healthy bool) {
	if healthy {
		pm.serviceHealth.Set(1)
	} else {
		pm.serviceHealth.Set(0)
	}
}

func (pm *PrometheusMetrics) SetGoroutines(count float64) {
	pm.goroutines.Set(count)
}

func (pm *PrometheusMetrics) SetMemoryUsage(bytes float64) {
	pm.memoryUsage.Set(bytes)
}

// Kafka producer metrics implementation

func (pm *PrometheusMetrics) IncrementKafkaMessages(topic string, partition int, success bool) {
	status := "success"
	if !success {
		status = "failure"
	}
	pm.kafkaMessagesTotal.WithLabelValues(topic, status).Inc()
}

func (pm *PrometheusMetrics) IncrementKafkaBytes(topic string, bytes int64) {
	pm.kafkaBytesTotal.WithLabelValues(topic).Add(float64(bytes))
}

func (pm *PrometheusMetrics) ObserveKafkaLatency(topic string, duration float64) {
	pm.kafkaLatency.WithLabelValues(topic).Observe(duration)
}

func (pm *PrometheusMetrics) IncrementKafkaErrors(topic, errorType string) {
	pm.kafkaErrorsTotal.WithLabelValues(topic, errorType).Inc()
}

// HTTPHandler returns the Prometheus HTTP handler for scraping
func (pm *PrometheusMetrics) HTTPHandler() http.Handler {
	return promhttp.HandlerFor(pm.registry, promhttp.HandlerOpts{
		EnableOpenMetrics: true,
	})
}

// Close performs cleanup of metrics resources
func (pm *PrometheusMetrics) Close() error {
	pm.logger.Info("Metrics collection stopped")
	return nil
}

// Utility functions for extracting route information

// ExtractHTTPRoute extracts the route template from the HTTP request context
func ExtractHTTPRoute(ctx context.Context) string {
	// This will be implemented based on Kratos HTTP router
	// For now, return a placeholder
	return unknownValue
}

// ExtractGRPCMethod extracts service and method from gRPC full method
func ExtractGRPCMethod(fullMethod string) (service, method string) {
	// fullMethod format: /package.service/method
	parts := strings.Split(strings.TrimPrefix(fullMethod, "/"), "/")
	if len(parts) != 2 {
		return unknownValue, "unknown"
	}
	return parts[0], parts[1]
}

// GetHTTPErrorType categorizes HTTP error codes
func GetHTTPErrorType(statusCode int) string {
	switch {
	case statusCode >= 400 && statusCode < 500:
		return "client_error"
	case statusCode >= 500:
		return "server_error"
	default:
		return unknownValue
	}
}
