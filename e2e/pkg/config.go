package pkg

import (
	"fmt"
	"os"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
	"go.uber.org/zap"
)

// E2EConfig holds the configuration for E2E tests
type E2EConfig struct {
	HTTPUrl string
	GRPCUrl string
}

// LoadE2EConfig loads E2E configuration from kratos config
func LoadE2EConfig() (*E2EConfig, error) {
	// Determine config file path - allows override via environment
	configPath := "configs/e2e.yaml" // Default E2E config
	if path := os.Getenv("E2E_CONFIG_PATH"); path != "" {
		configPath = path
	}

	// Create kratos config source
	c := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	defer func() {
		if err := c.Close(); err != nil {
			logger, _ := zap.NewProduction()
			logger.Warn("Failed to close E2E config", zap.Error(err))
			_ = logger.Sync()
		}
	}()

	// Load configuration
	if err := c.Load(); err != nil {
		return nil, fmt.Errorf("failed to load E2E config from %s: %w", configPath, err)
	}

	// Scan into Bootstrap structure
	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		return nil, fmt.Errorf("failed to scan E2E config: %w", err)
	}

	// Validate E2E configuration is present
	if bc.E2E == nil || bc.E2E.Service == nil {
		return nil, fmt.Errorf("E2E service configuration missing in %s", configPath)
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