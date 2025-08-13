package helpers

import (
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"go.uber.org/zap"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/config"
)

// FakeLogger creates a no-op zap logger for testing
// This provides consistent logger behavior across all tests without output noise
func NewFakeLogger() *zap.Logger {
	return zap.NewNop()
}

// FakeKratosLogger creates a no-op Kratos logger for testing
// This is used when components require log.Logger interface
type FakeKratosLogger struct{}

func (f *FakeKratosLogger) Log(level log.Level, keyvals ...interface{}) error {
	// No-op implementation for tests
	return nil
}

// NewFakeKratosLogger creates a no-op Kratos logger
func NewFakeKratosLogger() log.Logger {
	return &FakeKratosLogger{}
}

// FakeMetrics provides a no-op metrics implementation for testing
type FakeMetrics struct{}

func (f *FakeMetrics) RecordCounter(name string, value float64, labels ...string)   {}
func (f *FakeMetrics) RecordHistogram(name string, value float64, labels ...string) {}
func (f *FakeMetrics) RecordGauge(name string, value float64, labels ...string)     {}

// NewFakeMetrics creates a no-op metrics implementation
func NewFakeMetrics() *FakeMetrics {
	return &FakeMetrics{}
}

// NewFakeConfig creates a minimal valid configuration for testing
// This provides default values that work for unit tests without external dependencies
func NewFakeConfig() *config.Bootstrap {
	return &config.Bootstrap{
		Server: &config.Server{
			Http: &config.Server_HTTP{
				Addr:    "localhost:8000",
				Timeout: 30, // timeout is int32 representing seconds
			},
			Grpc: &config.Server_GRPC{
				Addr:    "localhost:9000",
				Timeout: 30, // timeout is int32 representing seconds
			},
		},
		Data: &config.Data{
			Database: &config.Data_Database{
				Driver:       "postgres",
				Source:       "postgres://test:test@localhost:5432/test?sslmode=disable",
				MaxIdleConns: 10,
				MaxOpenConns: 100,
			},
		},
		Health: &config.Health{
			Checks: []*config.Health_ServiceCheck{
				{
					Name:            "test-service",
					Addr:            "localhost:8000",
					TimeoutSeconds:  5,
					IntervalSeconds: 30,
					Retries:         3,
				},
			},
		},
		E2E: &config.E2E{
			Service: &config.E2E_ServiceEndpoints{
				HttpUrl: "http://localhost:8000",
				GrpcUrl: "localhost:9000",
			},
		},
	}
}

// NewFakeConfigWithCustomDatabase creates a fake config with custom database settings
func NewFakeConfigWithCustomDatabase(driver, source string) *config.Bootstrap {
	config := NewFakeConfig()
	config.Data.Database.Driver = driver
	config.Data.Database.Source = source
	return config
}

// FakeTimeProvider provides predictable time values for testing
type FakeTimeProvider struct {
	currentTime time.Time
}

// NewFakeTimeProvider creates a time provider with a fixed time
func NewFakeTimeProvider() *FakeTimeProvider {
	// Use a fixed time for predictable tests
	fixedTime, _ := time.Parse(time.RFC3339, "2024-01-01T10:00:00Z")
	return &FakeTimeProvider{currentTime: fixedTime}
}

// Now returns the current fake time
func (f *FakeTimeProvider) Now() time.Time {
	return f.currentTime
}

// SetTime sets the fake time to a specific value
func (f *FakeTimeProvider) SetTime(t time.Time) {
	f.currentTime = t
}

// AdvanceBy advances the fake time by a duration
func (f *FakeTimeProvider) AdvanceBy(d time.Duration) {
	f.currentTime = f.currentTime.Add(d)
}

// FakeConfigLoader provides a mock configuration loader for testing
type FakeConfigLoader struct {
	t      *testing.T
	config *config.Bootstrap
}

// NewFakeConfigLoader creates a fake config loader with default configuration
func NewFakeConfigLoader(t *testing.T) *FakeConfigLoader {
	config := NewFakeConfig()

	// TODO: Add telemetry logging configuration for logger tests
	// This is temporarily commented out due to Bazel build issues
	// config.Telemetry = &config.Telemetry{
	//     Logging: &config.Telemetry_Logging{
	//         Level:  "info",
	//         Format: "json",
	//         Outputs: []*config.Telemetry_LogOutput{
	//             {
	//                 Type: "stdout",
	//             },
	//         },
	//     },
	// }

	return &FakeConfigLoader{
		t:      t,
		config: config,
	}
}

// NewFakeConfigLoaderWithConfig creates a fake config loader with custom configuration
func NewFakeConfigLoaderWithConfig(t *testing.T, config *config.Bootstrap) *FakeConfigLoader {
	return &FakeConfigLoader{
		t:      t,
		config: config,
	}
}

// LoadConfig implements the ConfigLoader interface for testing
func (f *FakeConfigLoader) LoadConfig(configPath string) (*config.Bootstrap, error) {
	f.t.Logf("FakeConfigLoader.LoadConfig called with path: %s", configPath)
	return f.config, nil
}

// LoadE2EConfig implements the ConfigLoader interface for testing
func (f *FakeConfigLoader) LoadE2EConfig() (*config.Bootstrap, error) {
	f.t.Log("FakeConfigLoader.LoadE2EConfig called")
	return f.config, nil
}

// Close implements the ConfigLoader interface for testing
func (f *FakeConfigLoader) Close() error {
	f.t.Log("FakeConfigLoader.Close called")
	return nil
}

// SetConfig allows updating the configuration for testing different scenarios
func (f *FakeConfigLoader) SetConfig(config *config.Bootstrap) {
	f.config = config
}
