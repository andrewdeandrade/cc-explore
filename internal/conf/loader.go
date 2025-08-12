package conf

import (
	"fmt"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
)

const (
	// EnvPrefix is the standard environment variable prefix for all GridTelemetry configuration
	EnvPrefix = "GRIDTELEMETRY_"
)

// LoadConfig loads configuration from file and environment variables
// This centralizes all configuration loading logic in one place
func LoadConfig(configPath string, logger log.Logger) (*Bootstrap, func(), error) {
	helper := log.NewHelper(logger)
	
	// Create kratos config with file and environment variable sources
	c := config.New(
		config.WithSource(
			file.NewSource(configPath),
			env.NewSource(EnvPrefix),
		),
	)
	
	cleanup := func() {
		if err := c.Close(); err != nil {
			helper.Errorf("Failed to close config: %v", err)
		}
	}
	
	if err := c.Load(); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("failed to load configuration from %s: %w", configPath, err)
	}
	helper.Infow("Configuration loaded successfully", "config_path", configPath)

	var bc Bootstrap
	if err := c.Scan(&bc); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("failed to scan configuration into Bootstrap struct: %w", err)
	}
	
	return &bc, cleanup, nil
}

// LoadE2EConfig loads E2E test configuration with proper fallback paths and environment variable support
func LoadE2EConfig(logger log.Logger) (*Bootstrap, func(), error) {
	helper := log.NewHelper(logger)
	
	configPaths := []string{
		"configs/e2e.yaml",          // Local development
		"_main/configs/e2e.yaml",    // Bazel runfiles
		"./configs/e2e.yaml",       // Alternative local path
	}
	
	// Try each config path
	for _, path := range configPaths {
		if bc, cleanup, err := LoadConfig(path, logger); err == nil {
			return bc, cleanup, nil
		}
	}
	
	// If no config file found, create a minimal config that can be overridden by environment variables
	helper.Infow("No E2E config file found, using environment variables only")
	
	// Create minimal config structure with environment variable support
	c := config.New(
		config.WithSource(
			env.NewSource(EnvPrefix),
		),
	)
	
	cleanup := func() {
		if err := c.Close(); err != nil {
			helper.Errorf("Failed to close config: %v", err)
		}
	}
	
	if err := c.Load(); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("failed to load environment configuration: %w", err)
	}

	var bc Bootstrap
	if err := c.Scan(&bc); err != nil {
		cleanup()
		return nil, nil, fmt.Errorf("failed to scan environment configuration: %w", err)
	}
	
	return &bc, cleanup, nil
}