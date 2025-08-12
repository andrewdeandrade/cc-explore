package pkg

import (
	"fmt"

	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
	"github.com/go-kratos/kratos/v2/log"
)

// E2EConfig holds the configuration for E2E tests
type E2EConfig struct {
	HTTPUrl string
	GRPCUrl string
}

// LoadE2EConfig loads E2E configuration using centralized config loader
func LoadE2EConfig() (*E2EConfig, error) {
	// Create a basic logger for config loading
	logger := log.With(log.NewStdLogger(nil),
		"component", "e2e-config",
	)

	// Use centralized config loader with E2E-specific path fallbacks
	bc, cleanup, err := conf.LoadE2EConfig(logger)
	if err != nil {
		return nil, fmt.Errorf("failed to load E2E configuration: %w", err)
	}
	defer cleanup()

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