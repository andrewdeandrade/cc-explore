package metrics

import (
	"context"
	"net/http"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
)

// TenancyMetrics wraps the base Metrics interface to automatically add tenancy classification
type TenancyMetrics struct {
	base    Metrics
	enabled bool
}

// NewTenancyMetrics creates a tenancy-aware metrics wrapper
func NewTenancyMetrics(base Metrics, enabled bool) Metrics {
	return &TenancyMetrics{
		base:    base,
		enabled: enabled,
	}
}

// addTenancyLabels extracts tenancy information from context and adds it to labels
func (tm *TenancyMetrics) addTenancyLabels(ctx context.Context, method, endpoint string) (string, string, string) {
	if !tm.enabled || ctx == nil {
		return method, endpoint, ""
	}

	tenancyID, err := tenancy.GetTenancy(ctx)
	if err != nil {
		// No tenancy information available
		return method, endpoint, ""
	}

	tenancyType := tenancy.GetTenancyType(tenancyID)
	return method, endpoint, tenancyType
}

const tenancyTypeNone = "none"

// getTenancyType extracts tenancy type from context
func (tm *TenancyMetrics) getTenancyType(ctx context.Context) string {
	if !tm.enabled || ctx == nil {
		return tenancyTypeNone
	}

	tenancyID, err := tenancy.GetTenancy(ctx)
	if err != nil {
		return tenancyTypeNone
	}

	return tenancy.GetTenancyType(tenancyID)
}

// Context-aware methods that include tenancy classification

// IncrementRequestsWithContext increments request counter with tenancy classification
func (tm *TenancyMetrics) IncrementRequestsWithContext(ctx context.Context, method, endpoint, code string) {
	method, endpoint, tenancyType := tm.addTenancyLabels(ctx, method, endpoint)

	// Add tenancy_type as a label dimension if available
	if tenancyType != "" {
		// For context-aware metrics, we modify the endpoint to include tenancy type
		endpoint = endpoint + "@" + tenancyType
	}

	tm.base.IncrementRequests(method, endpoint, code)
}

// IncrementErrorsWithContext increments error counter with tenancy classification
func (tm *TenancyMetrics) IncrementErrorsWithContext(ctx context.Context, method, endpoint, errorType string) {
	method, endpoint, tenancyType := tm.addTenancyLabels(ctx, method, endpoint)

	// Add tenancy_type as a label dimension if available
	if tenancyType != "" {
		endpoint = endpoint + "@" + tenancyType
	}

	tm.base.IncrementErrors(method, endpoint, errorType)
}

// ObserveRequestDurationWithContext observes request duration with tenancy classification
func (tm *TenancyMetrics) ObserveRequestDurationWithContext(ctx context.Context, method, endpoint string, duration float64) {
	method, endpoint, tenancyType := tm.addTenancyLabels(ctx, method, endpoint)

	// Add tenancy_type as a label dimension if available
	if tenancyType != "" {
		endpoint = endpoint + "@" + tenancyType
	}

	tm.base.ObserveRequestDuration(method, endpoint, duration)
}

// IncrementSensorOperationsWithContext increments sensor operations with tenancy classification
func (tm *TenancyMetrics) IncrementSensorOperationsWithContext(ctx context.Context, operation, status string) {
	tenancyType := tm.getTenancyType(ctx)

	// Append tenancy type to operation name for classification
	if tenancyType != "" && tenancyType != tenancyTypeNone {
		operation = operation + "@" + tenancyType
	}

	tm.base.IncrementSensorOperations(operation, status)
}

// IncrementDBQueriesWithContext increments database queries with tenancy classification
func (tm *TenancyMetrics) IncrementDBQueriesWithContext(ctx context.Context, operation, table, status string) {
	tenancyType := tm.getTenancyType(ctx)

	// Append tenancy type to operation name for classification
	if tenancyType != "" && tenancyType != tenancyTypeNone {
		operation = operation + "@" + tenancyType
	}

	tm.base.IncrementDBQueries(operation, table, status)
}

// ObserveDBQueryDurationWithContext observes database query duration with tenancy classification
func (tm *TenancyMetrics) ObserveDBQueryDurationWithContext(ctx context.Context, operation, table string, duration float64) {
	tenancyType := tm.getTenancyType(ctx)

	// Append tenancy type to operation name for classification
	if tenancyType != "" && tenancyType != tenancyTypeNone {
		operation = operation + "@" + tenancyType
	}

	tm.base.ObserveDBQueryDuration(operation, table, duration)
}

// Delegate methods that don't need context (pass through to base)

func (tm *TenancyMetrics) IncrementRequests(method, endpoint, code string) {
	tm.base.IncrementRequests(method, endpoint, code)
}

func (tm *TenancyMetrics) IncrementErrors(method, endpoint, errorType string) {
	tm.base.IncrementErrors(method, endpoint, errorType)
}

func (tm *TenancyMetrics) ObserveRequestDuration(method, endpoint string, duration float64) {
	tm.base.ObserveRequestDuration(method, endpoint, duration)
}

func (tm *TenancyMetrics) IncrementDBQueries(operation, table, status string) {
	tm.base.IncrementDBQueries(operation, table, status)
}

func (tm *TenancyMetrics) ObserveDBQueryDuration(operation, table string, duration float64) {
	tm.base.ObserveDBQueryDuration(operation, table, duration)
}

func (tm *TenancyMetrics) IncrementSensorOperations(operation, status string) {
	tm.base.IncrementSensorOperations(operation, status)
}

func (tm *TenancyMetrics) SetActiveSensors(count float64) {
	tm.base.SetActiveSensors(count)
}

func (tm *TenancyMetrics) SetServiceHealth(healthy bool) {
	tm.base.SetServiceHealth(healthy)
}

func (tm *TenancyMetrics) SetGoroutines(count float64) {
	tm.base.SetGoroutines(count)
}

func (tm *TenancyMetrics) SetMemoryUsage(bytes float64) {
	tm.base.SetMemoryUsage(bytes)
}

func (tm *TenancyMetrics) IncrementKafkaMessages(topic string, partition int, success bool) {
	tm.base.IncrementKafkaMessages(topic, partition, success)
}

func (tm *TenancyMetrics) IncrementKafkaBytes(topic string, bytes int64) {
	tm.base.IncrementKafkaBytes(topic, bytes)
}

func (tm *TenancyMetrics) ObserveKafkaLatency(topic string, duration float64) {
	tm.base.ObserveKafkaLatency(topic, duration)
}

func (tm *TenancyMetrics) IncrementKafkaErrors(topic, errorType string) {
	tm.base.IncrementKafkaErrors(topic, errorType)
}

func (tm *TenancyMetrics) HTTPHandler() http.Handler {
	return tm.base.HTTPHandler()
}

func (tm *TenancyMetrics) Close() error {
	return tm.base.Close()
}

// TenancyAwareMetrics extends the base Metrics interface with context-aware methods
type TenancyAwareMetrics interface {
	Metrics

	// Context-aware RED method metrics
	IncrementRequestsWithContext(ctx context.Context, method, endpoint, code string)
	IncrementErrorsWithContext(ctx context.Context, method, endpoint, errorType string)
	ObserveRequestDurationWithContext(ctx context.Context, method, endpoint string, duration float64)

	// Context-aware business metrics
	IncrementSensorOperationsWithContext(ctx context.Context, operation, status string)

	// Context-aware database metrics
	IncrementDBQueriesWithContext(ctx context.Context, operation, table, status string)
	ObserveDBQueryDurationWithContext(ctx context.Context, operation, table string, duration float64)
}

// Ensure TenancyMetrics implements TenancyAwareMetrics
var _ TenancyAwareMetrics = (*TenancyMetrics)(nil)
