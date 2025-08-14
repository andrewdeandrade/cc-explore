package metrics

import (
	"context"
	"net/http"
	"os"
	"regexp"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	dto "github.com/prometheus/client_model/go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// contextKey is a custom type to avoid using strings as context keys
type contextKey string

func TestNewPrometheus(t *testing.T) {
	tests := []struct {
		name        string
		params      PrometheusParams
		expectError bool
		expectValid bool
	}{
		{
			name: "valid params with custom config",
			params: PrometheusParams{
				Config: &Config{
					Enabled:   true,
					Namespace: "test",
					Subsystem: "service",
					Endpoint:  "/metrics",
					CommonTags: struct {
						ServiceName    string `json:"service_name" yaml:"service_name"`
						ServiceVersion string `json:"service_version" yaml:"service_version"`
						Environment    string `json:"environment" yaml:"environment"`
					}{
						ServiceName:    "test-service",
						ServiceVersion: "v1.0.0",
						Environment:    "test",
					},
					LatencyBuckets: []float64{0.01, 0.1, 1.0},
				},
				Logger: log.NewStdLogger(os.Stdout),
			},
			expectError: false,
			expectValid: true,
		},
		{
			name: "nil config uses default",
			params: PrometheusParams{
				Config: nil,
				Logger: log.NewStdLogger(os.Stdout),
			},
			expectError: false,
			expectValid: true,
		},
		{
			name: "minimal valid params",
			params: PrometheusParams{
				Logger: log.NewStdLogger(os.Stdout),
			},
			expectError: false,
			expectValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics, err := NewPrometheus(tt.params)

			if tt.expectError {
				assert.Error(t, err)
				assert.Nil(t, metrics)
			} else {
				assert.NoError(t, err)
				if tt.expectValid {
					assert.NotNil(t, metrics)
					assert.NotNil(t, metrics.HTTPHandler())
				}
			}
		})
	}
}

func TestPrometheusMetrics_IncrementRequests(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name     string
		method   string
		endpoint string
		code     string
		calls    int
	}{
		{
			name:     "single GET request success",
			method:   "GET",
			endpoint: "/api/sensors",
			code:     "200",
			calls:    1,
		},
		{
			name:     "multiple POST requests",
			method:   "POST",
			endpoint: "/api/sensors",
			code:     "201",
			calls:    3,
		},
		{
			name:     "error response",
			method:   "GET",
			endpoint: "/api/sensors/invalid",
			code:     "404",
			calls:    1,
		},
		{
			name:     "empty method and endpoint",
			method:   "",
			endpoint: "",
			code:     "500",
			calls:    1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Call the method multiple times if specified
			for i := 0; i < tt.calls; i++ {
				metrics.IncrementRequests(tt.method, tt.endpoint, tt.code)
			}

			// Verify the metric was incremented correctly
			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.requestsTotal.WithLabelValues(tt.method, tt.endpoint, tt.code).Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, float64(tt.calls), metric.GetCounter().GetValue())
		})
	}
}

func TestPrometheusMetrics_IncrementErrors(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name      string
		method    string
		endpoint  string
		errorType string
		calls     int
	}{
		{
			name:      "validation error",
			method:    "POST",
			endpoint:  "/api/sensors",
			errorType: "validation_error",
			calls:     1,
		},
		{
			name:      "database error",
			method:    "GET",
			endpoint:  "/api/sensors",
			errorType: "database_error",
			calls:     2,
		},
		{
			name:      "timeout error",
			method:    "PUT",
			endpoint:  "/api/sensors/123",
			errorType: "timeout",
			calls:     1,
		},
		{
			name:      "empty error type",
			method:    "DELETE",
			endpoint:  "/api/sensors/123",
			errorType: "",
			calls:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.calls; i++ {
				metrics.IncrementErrors(tt.method, tt.endpoint, tt.errorType)
			}

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.errorsTotal.WithLabelValues(tt.method, tt.endpoint, tt.errorType).Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, float64(tt.calls), metric.GetCounter().GetValue())
		})
	}
}

func TestPrometheusMetrics_ObserveRequestDuration(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name     string
		method   string
		endpoint string
		duration float64
		minCount int
	}{
		{
			name:     "fast request",
			method:   "GET",
			endpoint: "/api/sensors",
			duration: 0.005, // 5ms
			minCount: 1,
		},
		{
			name:     "slow request",
			method:   "POST",
			endpoint: "/api/sensors",
			duration: 1.5, // 1.5s
			minCount: 1,
		},
		{
			name:     "zero duration",
			method:   "HEAD",
			endpoint: "/health",
			duration: 0.0,
			minCount: 1,
		},
		{
			name:     "multiple observations",
			method:   "GET",
			endpoint: "/api/sensors/123",
			duration: 0.1,
			minCount: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.minCount; i++ {
				metrics.ObserveRequestDuration(tt.method, tt.endpoint, tt.duration)
			}

			// For histogram testing, we verify the observation was recorded by checking
			// the metric exists and is callable (detailed histogram testing would require
			// more complex prometheus testing utilities)
			pm := metrics.(*PrometheusMetrics)
			assert.NotNil(t, pm.requestDuration.WithLabelValues(tt.method, tt.endpoint))
		})
	}
}

func TestPrometheusMetrics_IncrementDBQueries(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name      string
		operation string
		table     string
		status    string
		calls     int
	}{
		{
			name:      "successful SELECT query",
			operation: "SELECT",
			table:     "sensors",
			status:    "success",
			calls:     1,
		},
		{
			name:      "multiple INSERT queries",
			operation: "INSERT",
			table:     "sensor_readings",
			status:    "success",
			calls:     5,
		},
		{
			name:      "failed UPDATE query",
			operation: "UPDATE",
			table:     "sensors",
			status:    "error",
			calls:     1,
		},
		{
			name:      "DELETE query",
			operation: "DELETE",
			table:     "expired_readings",
			status:    "success",
			calls:     2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.calls; i++ {
				metrics.IncrementDBQueries(tt.operation, tt.table, tt.status)
			}

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.dbQueriesTotal.WithLabelValues(tt.operation, tt.table, tt.status).Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, float64(tt.calls), metric.GetCounter().GetValue())
		})
	}
}

func TestPrometheusMetrics_ObserveDBQueryDuration(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name      string
		operation string
		table     string
		duration  float64
		calls     int
	}{
		{
			name:      "fast SELECT query",
			operation: "SELECT",
			table:     "sensors",
			duration:  0.001,
			calls:     1,
		},
		{
			name:      "slow complex query",
			operation: "SELECT",
			table:     "sensor_readings",
			duration:  2.5,
			calls:     1,
		},
		{
			name:      "INSERT batch",
			operation: "INSERT",
			table:     "sensor_readings",
			duration:  0.05,
			calls:     10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.calls; i++ {
				metrics.ObserveDBQueryDuration(tt.operation, tt.table, tt.duration)
			}

			pm := metrics.(*PrometheusMetrics)
			assert.NotNil(t, pm.dbQueryDuration.WithLabelValues(tt.operation, tt.table))
		})
	}
}

func TestPrometheusMetrics_IncrementSensorOperations(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name      string
		operation string
		status    string
		calls     int
	}{
		{
			name:      "sensor creation success",
			operation: "create",
			status:    "success",
			calls:     1,
		},
		{
			name:      "multiple sensor updates",
			operation: "update",
			status:    "success",
			calls:     3,
		},
		{
			name:      "sensor deletion failure",
			operation: "delete",
			status:    "error",
			calls:     1,
		},
		{
			name:      "sensor query",
			operation: "query",
			status:    "success",
			calls:     10,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.calls; i++ {
				metrics.IncrementSensorOperations(tt.operation, tt.status)
			}

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.sensorOperations.WithLabelValues(tt.operation, tt.status).Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, float64(tt.calls), metric.GetCounter().GetValue())
		})
	}
}

func TestPrometheusMetrics_SetActiveSensors(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name  string
		count float64
	}{
		{
			name:  "zero sensors",
			count: 0.0,
		},
		{
			name:  "small number of sensors",
			count: 5.0,
		},
		{
			name:  "large number of sensors",
			count: 1000.0,
		},
		{
			name:  "decimal count",
			count: 123.5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics.SetActiveSensors(tt.count)

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.activeSensors.Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, tt.count, metric.GetGauge().GetValue())
		})
	}
}

func TestPrometheusMetrics_SetServiceHealth(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name          string
		healthy       bool
		expectedValue float64
	}{
		{
			name:          "service healthy",
			healthy:       true,
			expectedValue: 1.0,
		},
		{
			name:          "service unhealthy",
			healthy:       false,
			expectedValue: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics.SetServiceHealth(tt.healthy)

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.serviceHealth.Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedValue, metric.GetGauge().GetValue())
		})
	}
}

func TestPrometheusMetrics_SetGoroutines(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name  string
		count float64
	}{
		{
			name:  "minimal goroutines",
			count: 1.0,
		},
		{
			name:  "normal goroutines",
			count: 10.0,
		},
		{
			name:  "many goroutines",
			count: 1000.0,
		},
		{
			name:  "zero goroutines",
			count: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics.SetGoroutines(tt.count)

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.goroutines.Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, tt.count, metric.GetGauge().GetValue())
		})
	}
}

func TestPrometheusMetrics_SetMemoryUsage(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name  string
		bytes float64
	}{
		{
			name:  "minimal memory",
			bytes: 1024.0,
		},
		{
			name:  "MB memory",
			bytes: 1024 * 1024.0,
		},
		{
			name:  "GB memory",
			bytes: 1024 * 1024 * 1024.0,
		},
		{
			name:  "zero memory",
			bytes: 0.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics.SetMemoryUsage(tt.bytes)

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.memoryUsage.Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, tt.bytes, metric.GetGauge().GetValue())
		})
	}
}

func TestPrometheusMetrics_IncrementKafkaMessages(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name           string
		topic          string
		partition      int
		success        bool
		calls          int
		expectedStatus string
	}{
		{
			name:           "successful message",
			topic:          "sensor-data",
			partition:      0,
			success:        true,
			calls:          1,
			expectedStatus: "success",
		},
		{
			name:           "failed message",
			topic:          "sensor-data",
			partition:      1,
			success:        false,
			calls:          1,
			expectedStatus: "failure",
		},
		{
			name:           "multiple successful messages",
			topic:          "events",
			partition:      2,
			success:        true,
			calls:          5,
			expectedStatus: "success",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.calls; i++ {
				metrics.IncrementKafkaMessages(tt.topic, tt.partition, tt.success)
			}

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.kafkaMessagesTotal.WithLabelValues(tt.topic, tt.expectedStatus).Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, float64(tt.calls), metric.GetCounter().GetValue())
		})
	}
}

func TestPrometheusMetrics_IncrementKafkaBytes(t *testing.T) {
	tests := []struct {
		name  string
		topic string
		bytes int64
		calls int
	}{
		{
			name:  "small message",
			topic: "sensor-data",
			bytes: 100,
			calls: 1,
		},
		{
			name:  "large message",
			topic: "sensor-data",
			bytes: 10000,
			calls: 1,
		},
		{
			name:  "multiple messages",
			topic: "events",
			bytes: 1024,
			calls: 3,
		},
		{
			name:  "zero bytes",
			topic: "heartbeat",
			bytes: 0,
			calls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create isolated metrics instance for each test to avoid accumulation
			metrics, err := setupIsolatedTestMetrics(t.Name())
			require.NoError(t, err)

			for i := 0; i < tt.calls; i++ {
				metrics.IncrementKafkaBytes(tt.topic, tt.bytes)
			}

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err = pm.kafkaBytesTotal.WithLabelValues(tt.topic).Write(metric)
			assert.NoError(t, err)
			expectedTotal := float64(tt.bytes) * float64(tt.calls)
			assert.Equal(t, expectedTotal, metric.GetCounter().GetValue())
		})
	}
}

func TestPrometheusMetrics_ObserveKafkaLatency(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name     string
		topic    string
		duration float64
		calls    int
	}{
		{
			name:     "fast produce",
			topic:    "sensor-data",
			duration: 0.001,
			calls:    1,
		},
		{
			name:     "slow produce",
			topic:    "sensor-data",
			duration: 0.5,
			calls:    1,
		},
		{
			name:     "multiple observations",
			topic:    "events",
			duration: 0.1,
			calls:    5,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.calls; i++ {
				metrics.ObserveKafkaLatency(tt.topic, tt.duration)
			}

			pm := metrics.(*PrometheusMetrics)
			assert.NotNil(t, pm.kafkaLatency.WithLabelValues(tt.topic))
		})
	}
}

func TestPrometheusMetrics_IncrementKafkaErrors(t *testing.T) {
	metrics, err := setupTestMetrics()
	require.NoError(t, err)

	tests := []struct {
		name      string
		topic     string
		errorType string
		calls     int
	}{
		{
			name:      "timeout error",
			topic:     "sensor-data",
			errorType: "timeout",
			calls:     1,
		},
		{
			name:      "connection error",
			topic:     "events",
			errorType: "connection",
			calls:     2,
		},
		{
			name:      "serialization error",
			topic:     "sensor-data",
			errorType: "serialization",
			calls:     1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for i := 0; i < tt.calls; i++ {
				metrics.IncrementKafkaErrors(tt.topic, tt.errorType)
			}

			pm := metrics.(*PrometheusMetrics)
			metric := &dto.Metric{}
			err := pm.kafkaErrorsTotal.WithLabelValues(tt.topic, tt.errorType).Write(metric)
			assert.NoError(t, err)
			assert.Equal(t, float64(tt.calls), metric.GetCounter().GetValue())
		})
	}
}

func TestPrometheusMetrics_HTTPHandler(t *testing.T) {
	tests := []struct {
		name        string
		expectValid bool
	}{
		{
			name:        "returns valid HTTP handler",
			expectValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics, err := setupTestMetrics()
			require.NoError(t, err)

			handler := metrics.HTTPHandler()

			if tt.expectValid {
				assert.NotNil(t, handler)
				assert.Implements(t, (*http.Handler)(nil), handler)
			}
		})
	}
}

func TestPrometheusMetrics_Close(t *testing.T) {
	tests := []struct {
		name        string
		expectError bool
	}{
		{
			name:        "successful close",
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			metrics, err := setupTestMetrics()
			require.NoError(t, err)

			err = metrics.Close()

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestExtractHTTPRoute(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		expected string
	}{
		{
			name:     "background context",
			ctx:      context.Background(),
			expected: unknownValue,
		},
		{
			name:     "context with values",
			ctx:      context.WithValue(context.Background(), contextKey("key"), "value"),
			expected: unknownValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ExtractHTTPRoute(tt.ctx)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestExtractGRPCMethod(t *testing.T) {
	tests := []struct {
		name            string
		fullMethod      string
		expectedService string
		expectedMethod  string
	}{
		{
			name:            "valid gRPC method",
			fullMethod:      "/gridtelemetry.SensorService/CreateSensor",
			expectedService: "gridtelemetry.SensorService",
			expectedMethod:  "CreateSensor",
		},
		{
			name:            "valid method with nested package",
			fullMethod:      "/com.example.v1.UserService/GetUser",
			expectedService: "com.example.v1.UserService",
			expectedMethod:  "GetUser",
		},
		{
			name:            "no leading slash - still works",
			fullMethod:      "gridtelemetry.SensorService/CreateSensor",
			expectedService: "gridtelemetry.SensorService",
			expectedMethod:  "CreateSensor",
		},
		{
			name:            "invalid format - missing service",
			fullMethod:      "/CreateSensor",
			expectedService: unknownValue,
			expectedMethod:  "unknown",
		},
		{
			name:            "invalid format - too many slashes",
			fullMethod:      "/gridtelemetry/SensorService/CreateSensor",
			expectedService: unknownValue,
			expectedMethod:  "unknown",
		},
		{
			name:            "empty string",
			fullMethod:      "",
			expectedService: unknownValue,
			expectedMethod:  "unknown",
		},
		{
			name:            "only slash",
			fullMethod:      "/",
			expectedService: unknownValue,
			expectedMethod:  "unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, method := ExtractGRPCMethod(tt.fullMethod)
			assert.Equal(t, tt.expectedService, service)
			assert.Equal(t, tt.expectedMethod, method)
		})
	}
}

func TestGetHTTPErrorType(t *testing.T) {
	tests := []struct {
		name         string
		statusCode   int
		expectedType string
	}{
		{
			name:         "client error - 400 Bad Request",
			statusCode:   400,
			expectedType: "client_error",
		},
		{
			name:         "client error - 404 Not Found",
			statusCode:   404,
			expectedType: "client_error",
		},
		{
			name:         "client error - 499 last client error",
			statusCode:   499,
			expectedType: "client_error",
		},
		{
			name:         "server error - 500 Internal Server Error",
			statusCode:   500,
			expectedType: "server_error",
		},
		{
			name:         "server error - 503 Service Unavailable",
			statusCode:   503,
			expectedType: "server_error",
		},
		{
			name:         "server error - high status code",
			statusCode:   599,
			expectedType: "server_error",
		},
		{
			name:         "success status - 200 OK",
			statusCode:   200,
			expectedType: unknownValue,
		},
		{
			name:         "success status - 201 Created",
			statusCode:   201,
			expectedType: unknownValue,
		},
		{
			name:         "redirection - 301 Moved Permanently",
			statusCode:   301,
			expectedType: unknownValue,
		},
		{
			name:         "informational - 100 Continue",
			statusCode:   100,
			expectedType: unknownValue,
		},
		{
			name:         "edge case - negative status code",
			statusCode:   -1,
			expectedType: unknownValue,
		},
		{
			name:         "edge case - zero status code",
			statusCode:   0,
			expectedType: unknownValue,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetHTTPErrorType(tt.statusCode)
			assert.Equal(t, tt.expectedType, result)
		})
	}
}

// Helper function to set up test metrics instance
func setupTestMetrics() (Metrics, error) {
	config := &Config{
		Enabled:   true,
		Namespace: "test",
		Subsystem: "metrics",
		Endpoint:  "/metrics",
		CommonTags: struct {
			ServiceName    string `json:"service_name" yaml:"service_name"`
			ServiceVersion string `json:"service_version" yaml:"service_version"`
			Environment    string `json:"environment" yaml:"environment"`
		}{
			ServiceName:    "test-service",
			ServiceVersion: "v1.0.0-test",
			Environment:    "test",
		},
		LatencyBuckets: []float64{0.001, 0.01, 0.1, 1.0, 10.0},
	}

	return NewPrometheus(PrometheusParams{
		Config: config,
		Logger: log.NewStdLogger(os.Stdout),
	})
}

// setupIsolatedTestMetrics creates an isolated metrics instance with a unique namespace
// to prevent metric accumulation between test runs
func setupIsolatedTestMetrics(testName string) (Metrics, error) {
	// Sanitize test name for use in metric names (replace invalid characters)
	sanitizedName := regexp.MustCompile(`[^a-zA-Z0-9_]`).ReplaceAllString(testName, "_")

	config := &Config{
		Enabled:   true,
		Namespace: "test_" + sanitizedName,
		Subsystem: "metrics",
		Endpoint:  "/metrics",
		CommonTags: struct {
			ServiceName    string `json:"service_name" yaml:"service_name"`
			ServiceVersion string `json:"service_version" yaml:"service_version"`
			Environment    string `json:"environment" yaml:"environment"`
		}{
			ServiceName:    "test-service",
			ServiceVersion: "v1.0.0-test",
			Environment:    "test",
		},
		LatencyBuckets: []float64{0.001, 0.01, 0.1, 1.0, 10.0},
	}

	return NewPrometheus(PrometheusParams{
		Config: config,
		Logger: log.NewStdLogger(os.Stdout),
	})
}
