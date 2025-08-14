package pkg

import (
	"fmt"
	"os"
	"testing"

	"go.uber.org/zap"
)

// E2EConfig holds the configuration for E2E tests
type E2EConfig struct {
	HTTPUrl string
	GRPCUrl string
}

// LoadE2EConfig loads E2E configuration from environment variables
// This uses the docker-compose port extraction as the single source of truth
func LoadE2EConfig() (*E2EConfig, error) {
	// Get service URLs from environment variables (set by extract-compose-ports.sh)
	httpUrl := os.Getenv("SERVICE_HTTP_URL")
	grpcUrl := os.Getenv("SERVICE_GRPC_URL")

	// Fall back to environment-aware defaults if environment variables aren't set
	// This ensures compatibility with unit tests and local development
	if httpUrl == "" {
		httpUrl = getDefaultHTTPURL()
	}
	if grpcUrl == "" {
		grpcUrl = getDefaultGRPCURL()
	}

	return &E2EConfig{
		HTTPUrl: httpUrl,
		GRPCUrl: grpcUrl,
	}, nil
}

// GetServiceEndpoints returns service endpoints for E2E tests
// This replaces all hardcoded localhost:8000 and localhost:9000 usage
func GetServiceEndpoints() (httpUrl, grpcUrl string, err error) {
	config, err := LoadE2EConfig()
	if err != nil {
		return "", "", fmt.Errorf("failed to load E2E configuration: %w", err)
	}

	return config.HTTPUrl, config.GRPCUrl, nil
}

// E2ETestEndpoints provides service endpoints for testing without environment dependencies
type E2ETestEndpoints struct {
	HTTPUrl string
	GRPCUrl string
}

// NewDefaultE2ETestEndpoints creates default test endpoints for unit testing
// This follows the established pattern in internal/biz/sensor_test.go of providing
// bootstrap functions for dependency injection
func NewDefaultE2ETestEndpoints() *E2ETestEndpoints {
	return &E2ETestEndpoints{
		HTTPUrl: "http://localhost:8000",
		GRPCUrl: "localhost:9000",
	}
}

// getDefaultHTTPURL returns the default HTTP URL based on environment
func getDefaultHTTPURL() string {
	environment := os.Getenv("ENVIRONMENT")
	switch environment {
	case "production":
		// In production, services should be explicitly configured
		return ""
	case "development", "test", "":
		return "http://localhost:8000"
	default:
		return "http://localhost:8000"
	}
}

// getDefaultGRPCURL returns the default gRPC URL based on environment
func getDefaultGRPCURL() string {
	environment := os.Getenv("ENVIRONMENT")
	switch environment {
	case "production":
		// In production, services should be explicitly configured
		return ""
	case "development", "test", "":
		return "localhost:9000"
	default:
		return "localhost:9000"
	}
}

// NewCustomE2ETestEndpoints creates custom test endpoints for unit testing
func NewCustomE2ETestEndpoints(httpUrl, grpcUrl string) *E2ETestEndpoints {
	return &E2ETestEndpoints{
		HTTPUrl: httpUrl,
		GRPCUrl: grpcUrl,
	}
}

// GetEndpoints returns the configured endpoints
func (e *E2ETestEndpoints) GetEndpoints() (httpUrl, grpcUrl string) {
	return e.HTTPUrl, e.GRPCUrl
}

// NewFakeSensorClientForTest creates a FakeSensorClient using the test endpoints
// This follows the established pattern in internal/biz/sensor_test.go for dependency injection
func (e *E2ETestEndpoints) NewFakeSensorClientForTest(logger interface{}) (*FakeSensorClient, error) {
	// Handle different logger types (zap.Logger, log.Logger, or noopLogger)
	var zapLogger *zap.Logger

	switch l := logger.(type) {
	case *zap.Logger:
		zapLogger = l
	case interface {
		Log(level interface{}, keyvals ...interface{}) error
	}:
		// For noopLogger or other test loggers, create a minimal zap logger
		zapLogger = zap.NewNop()
	default:
		// Default to no-op logger for tests
		zapLogger = zap.NewNop()
	}

	return NewFakeSensorClient(zapLogger, e.HTTPUrl, e.GRPCUrl)
}

// NewTenancyAwareFakeSensorClientForTest creates a tenancy-aware FakeSensorClient for E2E tests
// This provides automatic tenancy isolation for each test
func (e *E2ETestEndpoints) NewTenancyAwareFakeSensorClientForTest(t *testing.T, logger interface{}) (*TenancyAwareFakeSensorClient, error) {
	// Handle different logger types (zap.Logger, log.Logger, or noopLogger)
	var zapLogger *zap.Logger

	switch l := logger.(type) {
	case *zap.Logger:
		zapLogger = l
	case interface {
		Log(level interface{}, keyvals ...interface{}) error
	}:
		// For noopLogger or other test loggers, create a minimal zap logger
		zapLogger = zap.NewNop()
	default:
		// Default to no-op logger for tests
		zapLogger = zap.NewNop()
	}

	return NewTenancyAwareFakeSensorClient(t, zapLogger, e.HTTPUrl, e.GRPCUrl)
}
