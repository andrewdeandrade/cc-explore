package pkg

import (
	"fmt"

	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
	"go.uber.org/zap"
)

// E2EConfig holds the configuration for E2E tests
type E2EConfig struct {
	HTTPUrl string
	GRPCUrl string
}

// LoadE2EConfig loads E2E configuration using centralized config loader
func LoadE2EConfig() (*E2EConfig, error) {
	// Create config loader with minimal bootstrap logger
	configLoader := conf.NewConfigLoader()
	defer func() {
		if err := configLoader.Close(); err != nil {
			// In E2E config loading, we silently handle close errors
			// since this is typically called during test setup where
			// we don't want to disrupt the test flow
			_ = err
		}
	}()
	
	// Load E2E configuration
	bc, err := configLoader.LoadE2EConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load E2E configuration: %w", err)
	}

	// Validate E2E configuration is present
	if bc.E2E == nil || bc.E2E.Service == nil {
		return nil, fmt.Errorf("E2E service configuration missing from loaded config")
	}

	// Extract E2E service endpoints
	e2eConfig := &E2EConfig{
		HTTPUrl: bc.E2E.Service.HttpUrl,
		GRPCUrl: bc.E2E.Service.GrpcUrl,
	}

	// Validate required fields
	if e2eConfig.HTTPUrl == "" {
		return nil, fmt.Errorf("E2E HTTP URL not configured")
	}
	if e2eConfig.GRPCUrl == "" {
		return nil, fmt.Errorf("E2E gRPC URL not configured")
	}

	return e2eConfig, nil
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
	case interface{ Log(level interface{}, keyvals ...interface{}) error }:
		// For noopLogger or other test loggers, create a minimal zap logger
		zapLogger = zap.NewNop()
	default:
		// Default to no-op logger for tests
		zapLogger = zap.NewNop()
	}
	
	return NewFakeSensorClient(zapLogger, e.HTTPUrl, e.GRPCUrl)
}