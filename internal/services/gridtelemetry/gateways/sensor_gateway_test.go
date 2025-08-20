package gateways

import (
	"os"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"

	sensorentity "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
)

func TestTruncateString(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		maxLen   int
		expected string
	}{
		{
			name:     "string shorter than max length",
			input:    "hello",
			maxLen:   10,
			expected: "hello",
		},
		{
			name:     "string equal to max length",
			input:    "hello",
			maxLen:   5,
			expected: "hello",
		},
		{
			name:     "string longer than max length",
			input:    "hello world",
			maxLen:   5,
			expected: "hello...",
		},
		{
			name:     "empty string",
			input:    "",
			maxLen:   5,
			expected: "",
		},
		{
			name:     "zero max length",
			input:    "hello",
			maxLen:   0,
			expected: "...",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := truncateString(tt.input, tt.maxLen)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestValidateDatabaseConfig(t *testing.T) {
	tests := []struct {
		name        string
		config      *Config
		expectError bool
	}{
		{
			name: "valid config with source",
			config: &Config{
				Database: struct {
					Driver            string `json:"driver" yaml:"driver"`
					Source            string `json:"source" yaml:"source"`
					MaxIdleConns      int32  `json:"max_idle_conns" yaml:"max_idle_conns"`
					MaxOpenConns      int32  `json:"max_open_conns" yaml:"max_open_conns"`
					MaxLifetime       int32  `json:"max_lifetime" yaml:"max_lifetime"`
					UseSecretsManager bool   `json:"use_secrets_manager" yaml:"use_secrets_manager"`
					Host              string `json:"host" yaml:"host"`
					Port              string `json:"port" yaml:"port"`
					Database          string `json:"database" yaml:"database"`
					UserSecret        string `json:"user_secret" yaml:"user_secret"`
					PasswordSecret    string `json:"password_secret" yaml:"password_secret"`
				}{
					Source: "postgres://user:pass@localhost/db", // pragma: allowlist secret
				},
			},
			expectError: false,
		},
		{
			name: "config with empty source",
			config: &Config{
				Database: struct {
					Driver            string `json:"driver" yaml:"driver"`
					Source            string `json:"source" yaml:"source"`
					MaxIdleConns      int32  `json:"max_idle_conns" yaml:"max_idle_conns"`
					MaxOpenConns      int32  `json:"max_open_conns" yaml:"max_open_conns"`
					MaxLifetime       int32  `json:"max_lifetime" yaml:"max_lifetime"`
					UseSecretsManager bool   `json:"use_secrets_manager" yaml:"use_secrets_manager"`
					Host              string `json:"host" yaml:"host"`
					Port              string `json:"port" yaml:"port"`
					Database          string `json:"database" yaml:"database"`
					UserSecret        string `json:"user_secret" yaml:"user_secret"`
					PasswordSecret    string `json:"password_secret" yaml:"password_secret"`
				}{
					Source: "",
				},
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			logger := log.NewStdLogger(os.Stdout)
			helper := log.NewHelper(logger)

			err := validateDatabaseConfig(tt.config, helper)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSanitizeDatabaseSource(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		expected string
	}{
		{
			name:     "empty source",
			source:   "",
			expected: "[EMPTY]",
		},
		{
			name:     "short source",
			source:   "postgres://localhost",
			expected: "[LENGTH:20,STARTS_WITH:postgres://localhost]",
		},
		{
			name:     "long source",
			source:   "postgres://user:password@very-long-hostname.example.com:5432/database_name", // pragma: allowlist secret
			expected: "[LENGTH:74,STARTS_WITH:postgres://user:pass...]",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sanitizeDatabaseSource(tt.source)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSensorTypeToString(t *testing.T) {
	tests := []struct {
		name       string
		sensorType sensorentity.SensorType
		expected   string
	}{
		{
			name:       "GPS tracker type",
			sensorType: sensorentity.SensorTypeGPSTracker,
			expected:   "gps_tracker",
		},
		{
			name:       "weather station type",
			sensorType: sensorentity.SensorTypeWeatherStation,
			expected:   "weather_station",
		},
		{
			name:       "vehicle tracker type",
			sensorType: sensorentity.SensorTypeVehicleTracker,
			expected:   "vehicle_tracker",
		},
		{
			name:       "IoT device type",
			sensorType: sensorentity.SensorTypeIOTDevice,
			expected:   "iot_device",
		},
		{
			name:       "unspecified type",
			sensorType: sensorentity.SensorTypeUnspecified,
			expected:   "unspecified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sensorTypeToString(tt.sensorType)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStringToSensorType(t *testing.T) {
	tests := []struct {
		name     string
		typeStr  string
		expected sensorentity.SensorType
	}{
		{
			name:     "gps_tracker string",
			typeStr:  "gps_tracker",
			expected: sensorentity.SensorTypeGPSTracker,
		},
		{
			name:     "weather_station string",
			typeStr:  "weather_station",
			expected: sensorentity.SensorTypeWeatherStation,
		},
		{
			name:     "vehicle_tracker string",
			typeStr:  "vehicle_tracker",
			expected: sensorentity.SensorTypeVehicleTracker,
		},
		{
			name:     "iot_device string",
			typeStr:  "iot_device",
			expected: sensorentity.SensorTypeIOTDevice,
		},
		{
			name:     "unspecified string",
			typeStr:  "unspecified",
			expected: sensorentity.SensorTypeUnspecified,
		},
		{
			name:     "unknown string",
			typeStr:  "unknown_type",
			expected: sensorentity.SensorTypeUnspecified,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stringToSensorType(tt.typeStr)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSensorStatusToString(t *testing.T) {
	tests := []struct {
		name     string
		status   sensorentity.SensorStatus
		expected string
	}{
		{
			name:     "active status",
			status:   sensorentity.SensorStatusActive,
			expected: "active",
		},
		{
			name:     "inactive status",
			status:   sensorentity.SensorStatusInactive,
			expected: "inactive",
		},
		{
			name:     "maintenance status",
			status:   sensorentity.SensorStatusMaintenance,
			expected: "maintenance",
		},
		{
			name:     "error status",
			status:   sensorentity.SensorStatusError,
			expected: "error",
		},
		{
			name:     "unspecified status",
			status:   sensorentity.SensorStatusUnspecified,
			expected: "unspecified",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := sensorStatusToString(tt.status)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestStringToSensorStatus(t *testing.T) {
	tests := []struct {
		name      string
		statusStr string
		expected  sensorentity.SensorStatus
	}{
		{
			name:      "active string",
			statusStr: "active",
			expected:  sensorentity.SensorStatusActive,
		},
		{
			name:      "inactive string",
			statusStr: "inactive",
			expected:  sensorentity.SensorStatusInactive,
		},
		{
			name:      "maintenance string",
			statusStr: "maintenance",
			expected:  sensorentity.SensorStatusMaintenance,
		},
		{
			name:      "error string",
			statusStr: "error",
			expected:  sensorentity.SensorStatusError,
		},
		{
			name:      "unspecified string",
			statusStr: "unspecified",
			expected:  sensorentity.SensorStatusUnspecified,
		},
		{
			name:      "unknown string",
			statusStr: "unknown_status",
			expected:  sensorentity.SensorStatusUnspecified,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stringToSensorStatus(tt.statusStr)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSensorGateway_MarshalMetadata(t *testing.T) {
	tests := []struct {
		name     string
		metadata map[string]string
		expected string
	}{
		{
			name:     "empty metadata",
			metadata: map[string]string{},
			expected: "{}",
		},
		{
			name:     "nil metadata",
			metadata: nil,
			expected: "{}",
		},
		{
			name: "non-empty metadata",
			metadata: map[string]string{
				"key": "value",
			},
			expected: `{"key":"value"}`, // Properly marshals metadata to JSON
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gateway := &SensorGatewayImpl{}
			result := gateway.marshalMetadata(tt.metadata)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSensorGateway_UnmarshalMetadata(t *testing.T) {
	tests := []struct {
		name         string
		metadataJSON string
		expected     map[string]string
	}{
		{
			name:         "empty JSON",
			metadataJSON: "{}",
			expected:     map[string]string{},
		},
		{
			name:         "valid JSON",
			metadataJSON: `{"key":"value"}`,
			expected:     map[string]string{"key": "value"}, // Properly unmarshals JSON to metadata
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gateway := &SensorGatewayImpl{}
			result := gateway.unmarshalMetadata(tt.metadataJSON)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestNewUpdateQueryBuilder(t *testing.T) {
	tests := []struct {
		name string
	}{
		{
			name: "create new query builder",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := newUpdateQueryBuilder()
			assert.NotNil(t, builder)
			assert.Equal(t, []string{}, builder.setParts)
			assert.Equal(t, []any{}, builder.args)
			assert.Equal(t, 1, builder.argIndex)
		})
	}
}

func TestUpdateQueryBuilder_AddField(t *testing.T) {
	tests := []struct {
		name      string
		fieldName string
		value     any
	}{
		{
			name:      "add string field",
			fieldName: "name",
			value:     "test_name",
		},
		{
			name:      "add integer field",
			fieldName: "battery_level",
			value:     85,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := newUpdateQueryBuilder()
			builder.addField(tt.fieldName, tt.value)

			assert.Len(t, builder.setParts, 1)
			assert.Contains(t, builder.setParts[0], tt.fieldName)
			assert.Len(t, builder.args, 1)
			assert.Equal(t, tt.value, builder.args[0])
			assert.Equal(t, 2, builder.argIndex)
		})
	}
}

func TestUpdateQueryBuilder_AddLocationFields(t *testing.T) {
	tests := []struct {
		name     string
		location *sensorentity.Coordinates
	}{
		{
			name: "add location fields",
			location: &sensorentity.Coordinates{
				Latitude:  40.7128,
				Longitude: -74.0060,
				Altitude:  10.0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := newUpdateQueryBuilder()
			builder.addLocationFields(tt.location)

			assert.Len(t, builder.setParts, 1)
			assert.Contains(t, builder.setParts[0], "latitude")
			assert.Contains(t, builder.setParts[0], "longitude")
			assert.Contains(t, builder.setParts[0], "altitude")
			assert.Len(t, builder.args, 3)
			assert.Equal(t, tt.location.Latitude, builder.args[0])
			assert.Equal(t, tt.location.Longitude, builder.args[1])
			assert.Equal(t, tt.location.Altitude, builder.args[2])
			assert.Equal(t, 4, builder.argIndex)
		})
	}
}

func TestBuildUpdateFields(t *testing.T) {
	tests := []struct {
		name           string
		updates        *sensorentity.SensorUpdates
		expectedFields int
	}{
		{
			name: "update name only",
			updates: &sensorentity.SensorUpdates{
				ID:   "test-id",
				Name: stringPtr("new_name"),
			},
			expectedFields: 1,
		},
		{
			name: "update multiple fields",
			updates: &sensorentity.SensorUpdates{
				ID:          "test-id",
				Name:        stringPtr("new_name"),
				Description: stringPtr("new_description"),
				Status:      statusPtr(sensorentity.SensorStatusActive),
			},
			expectedFields: 3,
		},
		{
			name: "update with location",
			updates: &sensorentity.SensorUpdates{
				ID: "test-id",
				Location: &sensorentity.Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
			},
			expectedFields: 1, // Location counts as one field group but adds 3 args
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := newUpdateQueryBuilder()
			gateway := &SensorGatewayImpl{}

			buildUpdateFields(tt.updates, builder, gateway)

			assert.Len(t, builder.setParts, tt.expectedFields)
		})
	}
}

func TestAddTimestampField(t *testing.T) {
	tests := []struct {
		name      string
		timestamp time.Time
	}{
		{
			name:      "add current timestamp",
			timestamp: time.Now(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := newUpdateQueryBuilder()
			addTimestampField(builder, tt.timestamp)

			assert.Len(t, builder.setParts, 1)
			assert.Contains(t, builder.setParts[0], "updated_at")
			assert.Len(t, builder.args, 1)
			assert.Equal(t, tt.timestamp, builder.args[0])
		})
	}
}

func TestBuildFinalUpdateQuery(t *testing.T) {
	tests := []struct {
		name            string
		builderFields   map[string]any
		id              string
		expectedVersion int64
		expectedQuery   string
		expectedArgLen  int
	}{
		{
			name: "single field update",
			builderFields: map[string]any{
				"name": "test_name",
			},
			id:              "test-id",
			expectedVersion: 1,
			expectedQuery:   "UPDATE sensors SET name = $1 WHERE id = $2 AND deleted_at IS NULL AND version = $3",
			expectedArgLen:  3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			builder := newUpdateQueryBuilder()
			for field, value := range tt.builderFields {
				builder.addField(field, value)
			}

			query, args := buildFinalUpdateQuery(builder, tt.id, tt.expectedVersion)

			assert.Equal(t, tt.expectedQuery, query)
			assert.Len(t, args, tt.expectedArgLen)
			assert.Equal(t, tt.expectedVersion, args[len(args)-1]) // Version should be the last argument
		})
	}
}

// Helper functions for tests
func stringPtr(s string) *string {
	return &s
}

func statusPtr(s sensorentity.SensorStatus) *sensorentity.SensorStatus {
	return &s
}

// Mock metrics for testing
type MockMetrics struct{}

func (m *MockMetrics) IncrementRequests(method, endpoint, code string)                  {}
func (m *MockMetrics) IncrementErrors(method, endpoint, errorType string)               {}
func (m *MockMetrics) ObserveRequestDuration(method, endpoint string, duration float64) {}
func (m *MockMetrics) IncrementDBQueries(operation, table, status string)               {}
func (m *MockMetrics) ObserveDBQueryDuration(operation, table string, duration float64) {}
func (m *MockMetrics) IncrementSensorOperations(operation, status string)               {}
func (m *MockMetrics) SetActiveSensors(count float64)                                   {}
func (m *MockMetrics) SetServiceHealth(healthy bool)                                    {}
func (m *MockMetrics) SetGoroutines(count float64)                                      {}
func (m *MockMetrics) SetMemoryUsage(bytes float64)                                     {}
func (m *MockMetrics) IncrementKafkaMessages(topic string, partition int, success bool) {}
func (m *MockMetrics) IncrementKafkaBytes(topic string, bytes int64)                    {}
func (m *MockMetrics) ObserveKafkaLatency(topic string, duration float64)               {}
func (m *MockMetrics) IncrementKafkaErrors(topic, errorType string)                     {}
func (m *MockMetrics) HTTPHandler() interface{}                                         { return nil }
func (m *MockMetrics) Close() error                                                     { return nil }
