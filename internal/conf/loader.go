package conf

import (
	"fmt"
	"os"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
)

const (
	// EnvPrefix is the standard environment variable prefix for all GridTelemetry configuration
	EnvPrefix = "GRIDTELEMETRY_"
)

// ConfigLoader handles configuration loading with proper dependency injection
type ConfigLoader struct {
	helper  *log.Helper
	config  config.Config
	cleanup func()
}

// NewConfigLoader creates a new config loader with minimal bootstrap logger
func NewConfigLoader() *ConfigLoader {
	// Create minimal bootstrap logger for config loading phase
	minimalLogger := log.With(log.NewStdLogger(os.Stderr), 
		"component", "config-loader",
		"phase", "bootstrap")
	
	return &ConfigLoader{
		helper: log.NewHelper(minimalLogger),
	}
}

// SetLogger replaces the bootstrap logger with the properly configured logger
func (cl *ConfigLoader) SetLogger(logger log.Logger) {
	if logger != nil {
		cl.helper = log.NewHelper(logger)
	}
}

// LoadConfig loads configuration from file and environment variables
func (cl *ConfigLoader) LoadConfig(configPath string) (*Bootstrap, error) {
	cl.helper.Infow("Loading configuration", "config_path", configPath)
	
	// Create kratos config with file and environment variable sources
	c := config.New(
		config.WithSource(
			file.NewSource(configPath),
			env.NewSource(EnvPrefix),
		),
	)
	
	cl.config = c
	cl.cleanup = func() {
		if err := c.Close(); err != nil {
			cl.helper.Errorf("Failed to close config: %v", err)
		}
	}
	
	if err := c.Load(); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("failed to load configuration from %s: %w", configPath, err)
	}
	cl.helper.Infow("Configuration loaded successfully", "config_path", configPath)

	var bc Bootstrap
	if err := c.Scan(&bc); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("failed to scan configuration into Bootstrap struct: %w", err)
	}
	
	return &bc, nil
}

// LoadE2EConfig loads E2E test configuration with proper fallback paths
func (cl *ConfigLoader) LoadE2EConfig() (*Bootstrap, error) {
	configPaths := []string{
		"configs/e2e.yaml",          // Local development
		"_main/configs/e2e.yaml",    // Bazel runfiles
		"./configs/e2e.yaml",       // Alternative local path
	}
	
	// Try each config path
	for _, path := range configPaths {
		if bc, err := cl.LoadConfig(path); err == nil {
			return bc, nil
		}
	}
	
	// If no config file found, create minimal config with environment variable support only
	cl.helper.Infow("No E2E config file found, using environment variables only")
	
	c := config.New(
		config.WithSource(
			env.NewSource(EnvPrefix),
		),
	)
	
	cl.config = c
	cl.cleanup = func() {
		if err := c.Close(); err != nil {
			cl.helper.Errorf("Failed to close config: %v", err)
		}
	}
	
	if err := c.Load(); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("failed to load environment configuration: %w", err)
	}

	var bc Bootstrap
	if err := c.Scan(&bc); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("failed to scan environment configuration: %w", err)
	}
	
	// Initialize nested structures if they don't exist but we have environment variables
	if bc.E2E == nil {
		bc.E2E = &E2E{}
	}
	if bc.E2E.Service == nil {
		bc.E2E.Service = &E2E_ServiceEndpoints{}
	}
	
	// Try to populate from environment variables directly since struct mapping doesn't work for env-only configs
	// Access values directly by the environment variable keys (without prefix)
	if httpUrl := c.Value("E2E_SERVICE_HTTP_URL"); httpUrl != nil {
		if httpUrlStr, err := httpUrl.String(); err == nil && httpUrlStr != "" {
			cl.helper.Infow("Found E2E HTTP URL from environment", "url", httpUrlStr)
			bc.E2E.Service.HttpUrl = httpUrlStr
		}
	}
	if grpcUrl := c.Value("E2E_SERVICE_GRPC_URL"); grpcUrl != nil {
		if grpcUrlStr, err := grpcUrl.String(); err == nil && grpcUrlStr != "" {
			cl.helper.Infow("Found E2E gRPC URL from environment", "url", grpcUrlStr)
			bc.E2E.Service.GrpcUrl = grpcUrlStr
		}
	}
	
	return &bc, nil
}

// Close cleans up config resources
func (cl *ConfigLoader) Close() error {
	if cl.cleanup != nil {
		cl.cleanup()
		cl.cleanup = nil
	}
	return nil
}