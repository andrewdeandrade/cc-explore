package logger

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
)

func TestNewContextLogger(t *testing.T) {
	tests := []struct {
		name   string
		logger *zap.Logger
	}{
		{
			name:   "create context logger with zap logger",
			logger: zap.NewNop(),
		},
		{
			name:   "create context logger with development logger",
			logger: zap.NewExample(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			contextLogger := NewContextLogger(tt.logger)
			
			assert.NotNil(t, contextLogger)
			assert.Equal(t, tt.logger, contextLogger.logger)
		})
	}
}

func TestExtractFieldsFromContext(t *testing.T) {
	tests := []struct {
		name           string
		ctx            context.Context
		expectedFields []string // field names that should be present
	}{
		{
			name:           "empty context",
			ctx:            context.Background(),
			expectedFields: []string{},
		},
		{
			name:           "context with production tenancy",
			ctx:            tenancy.WithTenancy(context.Background(), "tenant-prod-001"),
			expectedFields: []string{"tenancy", "tenancy_type", "is_production", "is_test"},
		},
		{
			name:           "context with test tenancy",
			ctx:            tenancy.WithTenancy(context.Background(), "tenant-test-unittest"),
			expectedFields: []string{"tenancy", "tenancy_type", "is_production", "is_test"},
		},
		{
			name:           "context with test tenancy and test name",
			ctx:            tenancy.WithTestName(tenancy.WithTenancy(context.Background(), "tenant-test-integration"), "TestSensorCreation"),
			expectedFields: []string{"tenancy", "tenancy_type", "is_production", "is_test", "test_name"},
		},
		{
			name:           "context with only test name (no tenancy)",
			ctx:            tenancy.WithTestName(context.Background(), "TestSensorValidation"),
			expectedFields: []string{"test_name"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fields := ExtractFieldsFromContext(tt.ctx)
			
			// Check that we have the expected number of fields
			assert.Len(t, fields, len(tt.expectedFields))
			
			// Check that each expected field is present
			fieldNames := make([]string, len(fields))
			for i, field := range fields {
				fieldNames[i] = field.Key
			}
			
			for _, expectedField := range tt.expectedFields {
				assert.Contains(t, fieldNames, expectedField)
			}
			
			// Validate specific field values for tenancy contexts
			if tenancyID, err := tenancy.GetTenancy(tt.ctx); err == nil {
				for _, field := range fields {
					switch field.Key {
					case "tenancy":
						assert.Equal(t, tenancyID, field.String)
					case "tenancy_type":
						assert.Equal(t, tenancy.GetTenancyType(tenancyID), field.String)
					case "is_production":
						assert.Equal(t, tenancy.IsProductionTenancy(tenancyID), field.Integer == 1)
					case "is_test":
						assert.Equal(t, tenancy.IsTestTenancy(tenancyID), field.Integer == 1)
					}
				}
			}
			
			// Validate test name field if present
			if testName, ok := tenancy.GetTestName(tt.ctx); ok {
				found := false
				for _, field := range fields {
					if field.Key == "test_name" {
						assert.Equal(t, testName, field.String)
						found = true
						break
					}
				}
				assert.True(t, found, "test_name field should be present")
			}
		})
	}
}

func TestNewContextualCore(t *testing.T) {
	tests := []struct {
		name string
		ctx  context.Context
	}{
		{
			name: "create contextual core with empty context",
			ctx:  context.Background(),
		},
		{
			name: "create contextual core with tenancy context",
			ctx:  tenancy.WithTenancy(context.Background(), "tenant-prod-001"),
		},
		{
			name: "create contextual core with test context",
			ctx:  tenancy.WithTestName(tenancy.WithTenancy(context.Background(), "tenant-test-unit"), "TestExample"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create an observer core for testing
			observedZapCore, _ := observer.New(zap.InfoLevel)
			
			contextualCore := NewContextualCore(observedZapCore, tt.ctx)
			
			assert.NotNil(t, contextualCore)
			// The contextual core should implement zapcore.Core interface
			assert.Implements(t, (*zapcore.Core)(nil), contextualCore)
		})
	}
}

func TestNewContextLoggerMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		baseLogger *zap.Logger
	}{
		{
			name:       "create middleware with nop logger",
			baseLogger: zap.NewNop(),
		},
		{
			name:       "create middleware with example logger",
			baseLogger: zap.NewExample(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			middleware := NewContextLoggerMiddleware(tt.baseLogger)
			
			assert.NotNil(t, middleware)
			assert.Equal(t, tt.baseLogger, middleware.baseLogger)
		})
	}
}

func TestInfoWithContext(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		msg      string
		fields   []zap.Field
		expectLog bool
	}{
		{
			name:      "log info with empty context",
			ctx:       context.Background(),
			msg:       "test message",
			fields:    []zap.Field{zap.String("key", "value")},
			expectLog: true,
		},
		{
			name:      "log info with tenancy context",
			ctx:       tenancy.WithTenancy(context.Background(), "tenant-prod-001"),
			msg:       "tenancy log message",
			fields:    []zap.Field{zap.Int("count", 42)},
			expectLog: true,
		},
		{
			name:      "log info with test context",
			ctx:       tenancy.WithTestName(tenancy.WithTenancy(context.Background(), "tenant-test-unit"), "TestExample"),
			msg:       "test log message",
			fields:    []zap.Field{},
			expectLog: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create an observer to capture log output
			observedZapCore, logs := observer.New(zap.InfoLevel)
			logger := zap.New(observedZapCore)
			
			// Set the global logger temporarily for testing
			originalLogger := GetGlobalLogger()
			bootstrapLogger := zap.NewNop() // Use a nop logger for bootstrap during tests
			SetGlobalLogger(logger, bootstrapLogger)
			defer func() { 
				if originalLogger != nil {
					SetGlobalLogger(originalLogger, bootstrapLogger)
				}
			}()
			
			InfoWithContext(tt.ctx, tt.msg, tt.fields...)
			
			if tt.expectLog {
				assert.Equal(t, 1, logs.Len())
				logEntry := logs.All()[0]
				assert.Equal(t, tt.msg, logEntry.Message)
				assert.Equal(t, zap.InfoLevel, logEntry.Level)
				
				// Check that context fields are included
				contextFields := ExtractFieldsFromContext(tt.ctx)
				for _, contextField := range contextFields {
					found := false
					for _, logField := range logEntry.Context {
						if logField.Key == contextField.Key {
							found = true
							break
						}
					}
					assert.True(t, found, "context field %s should be included in log", contextField.Key)
				}
			} else {
				assert.Equal(t, 0, logs.Len())
			}
		})
	}
}

func TestErrorWithContext(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		msg      string
		fields   []zap.Field
		expectLog bool
	}{
		{
			name:      "log error with empty context",
			ctx:       context.Background(),
			msg:       "error message",
			fields:    []zap.Field{zap.String("error", "something went wrong")},
			expectLog: true,
		},
		{
			name:      "log error with tenancy context",
			ctx:       tenancy.WithTenancy(context.Background(), "tenant-prod-001"),
			msg:       "tenancy error message",
			fields:    []zap.Field{zap.String("operation", "sensor_create")},
			expectLog: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			observedZapCore, logs := observer.New(zap.ErrorLevel)
			logger := zap.New(observedZapCore)
			
			originalLogger := GetGlobalLogger()
			bootstrapLogger := zap.NewNop() // Use a nop logger for bootstrap during tests
			SetGlobalLogger(logger, bootstrapLogger)
			defer func() { 
				if originalLogger != nil {
					SetGlobalLogger(originalLogger, bootstrapLogger)
				}
			}()
			
			ErrorWithContext(tt.ctx, tt.msg, tt.fields...)
			
			if tt.expectLog {
				assert.Equal(t, 1, logs.Len())
				logEntry := logs.All()[0]
				assert.Equal(t, tt.msg, logEntry.Message)
				assert.Equal(t, zap.ErrorLevel, logEntry.Level)
			} else {
				assert.Equal(t, 0, logs.Len())
			}
		})
	}
}

func TestWarnWithContext(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		msg      string
		fields   []zap.Field
		expectLog bool
	}{
		{
			name:      "log warning with context",
			ctx:       tenancy.WithTenancy(context.Background(), "tenant-test-unit"),
			msg:       "warning message",
			fields:    []zap.Field{zap.String("component", "sensor_gateway")},
			expectLog: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			observedZapCore, logs := observer.New(zap.WarnLevel)
			logger := zap.New(observedZapCore)
			
			originalLogger := GetGlobalLogger()
			bootstrapLogger := zap.NewNop() // Use a nop logger for bootstrap during tests
			SetGlobalLogger(logger, bootstrapLogger)
			defer func() { 
				if originalLogger != nil {
					SetGlobalLogger(originalLogger, bootstrapLogger)
				}
			}()
			
			WarnWithContext(tt.ctx, tt.msg, tt.fields...)
			
			if tt.expectLog {
				assert.Equal(t, 1, logs.Len())
				logEntry := logs.All()[0]
				assert.Equal(t, tt.msg, logEntry.Message)
				assert.Equal(t, zap.WarnLevel, logEntry.Level)
			} else {
				assert.Equal(t, 0, logs.Len())
			}
		})
	}
}

func TestDebugWithContext(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		msg      string
		fields   []zap.Field
		expectLog bool
	}{
		{
			name:      "log debug with context",
			ctx:       tenancy.WithTestName(context.Background(), "TestDebugLogging"),
			msg:       "debug message",
			fields:    []zap.Field{zap.String("operation", "validation")},
			expectLog: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			observedZapCore, logs := observer.New(zap.DebugLevel)
			logger := zap.New(observedZapCore)
			
			originalLogger := GetGlobalLogger()
			bootstrapLogger := zap.NewNop() // Use a nop logger for bootstrap during tests
			SetGlobalLogger(logger, bootstrapLogger)
			defer func() { 
				if originalLogger != nil {
					SetGlobalLogger(originalLogger, bootstrapLogger)
				}
			}()
			
			DebugWithContext(tt.ctx, tt.msg, tt.fields...)
			
			if tt.expectLog {
				assert.Equal(t, 1, logs.Len())
				logEntry := logs.All()[0]
				assert.Equal(t, tt.msg, logEntry.Message)
				assert.Equal(t, zap.DebugLevel, logEntry.Level)
			} else {
				assert.Equal(t, 0, logs.Len())
			}
		})
	}
}