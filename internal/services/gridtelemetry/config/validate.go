package config

import (
	"fmt"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
	"go.uber.org/zap"
)

// ValidateConfigFile loads and validates a configuration file using kratos config
func ValidateConfigFile(configPath string) (*Bootstrap, error) {
	kratosConfig := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	defer func() {
		if err := kratosConfig.Close(); err != nil {
			logger, _ := zap.NewProduction()
			logger.Warn("Failed to close config in validation", zap.Error(err), zap.String("config_path", configPath))
			_ = logger.Sync()
		}
	}()

	if err := kratosConfig.Load(); err != nil {
		return nil, fmt.Errorf("failed to load config from %s: %w", configPath, err)
	}

	var bc Bootstrap
	if err := kratosConfig.Scan(&bc); err != nil {
		return nil, fmt.Errorf("failed to scan config into Bootstrap: %w", err)
	}

	return &bc, nil
}

// ValidateAllConfigurations validates all three configuration files
func ValidateAllConfigurations() error {
	configs := []string{
		"configs/config.yaml",
		"configs/docker.yaml",
		"configs/e2e.yaml",
	}

	for _, configPath := range configs {
		bc, err := ValidateConfigFile(configPath)
		if err != nil {
			return fmt.Errorf("validation failed for %s: %w", configPath, err)
		}

		// Basic validation checks
		if bc.Server == nil {
			return fmt.Errorf("server configuration missing in %s", configPath)
		}
		if bc.Data == nil {
			return fmt.Errorf("data configuration missing in %s", configPath)
		}
		if bc.E2E == nil {
			return fmt.Errorf("e2e configuration missing in %s", configPath)
		}

		fmt.Printf("✓ Configuration %s validated successfully\n", configPath)
		fmt.Printf("  - Server HTTP: %s\n", bc.Server.Http.Addr)
		fmt.Printf("  - Database: %s\n", bc.Data.Database.Driver)
		fmt.Printf("  - E2E Service: %s\n", bc.E2E.Service.HttpUrl)
	}

	return nil
}
