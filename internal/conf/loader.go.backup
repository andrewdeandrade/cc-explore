package conf

import (
	"fmt"
	"os"
	"strings"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
)

// truncateString truncates a string to a maximum length with ellipsis
func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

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

	// Create kratos config with environment variables taking precedence over file
	// Note: Sources are loaded in order, with later sources overriding earlier ones
	kratosConfig := config.New(
		config.WithSource(
			file.NewSource(configPath), // Load file first (base configuration)
			env.NewSource(""),          // Load environment variables without prefix
		),
	)

	cl.config = kratosConfig
	cl.cleanup = func() {
		if err := kratosConfig.Close(); err != nil {
			cl.helper.Errorf("Failed to close config: %v", err)
		}
	}

	if err := kratosConfig.Load(); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("failed to load configuration from %s: %w", configPath, err)
	}
	cl.helper.Infow("Configuration loaded successfully", "config_path", configPath)

	var bc Bootstrap
	if err := kratosConfig.Scan(&bc); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("failed to scan configuration into Bootstrap struct: %w", err)
	}

	// Handle environment variable mapping for nested configuration
	// Environment variables are loaded directly without any prefix
	cl.mapEnvironmentVariables(kratosConfig, &bc)

	// Validate critical configuration is present
	if err := cl.validateConfiguration(&bc); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return &bc, nil
}

// LoadE2EConfig loads E2E test configuration with proper fallback paths
func (cl *ConfigLoader) LoadE2EConfig() (*Bootstrap, error) {
	configPaths := []string{
		"configs/e2e.yaml",       // Local development
		"_main/configs/e2e.yaml", // Bazel runfiles
		"./configs/e2e.yaml",     // Alternative local path
	}

	// Try each config path
	for _, path := range configPaths {
		if bc, err := cl.LoadConfig(path); err == nil {
			return bc, nil
		}
	}

	// If no config file found, create minimal config with environment variable support only
	cl.helper.Infow("No E2E config file found, using environment variables only")

	kratosConfig := config.New(
		config.WithSource(
			env.NewSource(""),
		),
	)

	cl.config = kratosConfig
	cl.cleanup = func() {
		if err := kratosConfig.Close(); err != nil {
			cl.helper.Errorf("Failed to close config: %v", err)
		}
	}

	if err := kratosConfig.Load(); err != nil {
		cl.cleanup()
		return nil, fmt.Errorf("failed to load environment configuration: %w", err)
	}

	var bc Bootstrap
	if err := kratosConfig.Scan(&bc); err != nil {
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
	if httpUrl := kratosConfig.Value("E2E_SERVICE_HTTP_URL"); httpUrl != nil {
		if httpUrlStr, err := httpUrl.String(); err == nil && httpUrlStr != "" {
			cl.helper.Infow("Found E2E HTTP URL from environment", "url", httpUrlStr)
			bc.E2E.Service.HttpUrl = httpUrlStr
		}
	}
	if grpcUrl := kratosConfig.Value("E2E_SERVICE_GRPC_URL"); grpcUrl != nil {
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

// DumpConfigurationDebug dumps the entire loaded configuration for debugging purposes
// This method should only be called during development or when debug logging is enabled
func (cl *ConfigLoader) DumpConfigurationDebug() error {
	if cl.config == nil {
		return fmt.Errorf("no configuration loaded")
	}

	cl.helper.Info("=== Configuration Debug Dump (START) ===")

	// Get the root configuration value
	rootValue := cl.config.Value("")
	if rootValue == nil {
		cl.helper.Warn("Root configuration value is nil")
		return nil
	}

	// Get all configuration as a map
	configMap, err := rootValue.Map()
	if err != nil {
		cl.helper.Warnw("Failed to get config map", "error", err)
		// Try to get the raw value directly
		rawValue := rootValue.Load()
		cl.helper.Infow("Raw configuration value", "value", rawValue, "type", fmt.Sprintf("%T", rawValue))
		return nil
	}

	// Recursively iterate through all configuration keys
	if err := cl.dumpConfigMap(configMap, ""); err != nil {
		return fmt.Errorf("failed to dump config: %w", err)
	}

	cl.helper.Info("=== Configuration Debug Dump (END) ===")
	return nil
}

// dumpConfigMap recursively dumps configuration map
func (cl *ConfigLoader) dumpConfigMap(configMap map[string]config.Value, prefix string) error {
	for key, value := range configMap {
		fullKey := prefix + key

		// Try to get as nested map first
		if nestedMap, err := value.Map(); err == nil {
			cl.helper.Infow("Configuration section", "key", fullKey, "type", "map")
			if err := cl.dumpConfigMap(nestedMap, fullKey+"."); err != nil {
				return err
			}
		} else {
			// Get the raw value using Load()
			rawValue := value.Load()

			// Sanitize credentials
			sanitizedValue := cl.sanitizeCredentials(fullKey, rawValue)

			cl.helper.Infow("Configuration value",
				"key", fullKey,
				"value", sanitizedValue,
				"type", fmt.Sprintf("%T", rawValue))
		}
	}
	return nil
}

// mapEnvironmentVariables handles mapping flat environment variables to nested config structure
func (cl *ConfigLoader) mapEnvironmentVariables(c config.Config, bc *Bootstrap) {
	// Debug: check what environment variables kratos loaded
	cl.helper.Infow("Debugging environment variable mapping",
		"available_keys", "checking ENVIRONMENT, DATA_DATABASE_SOURCE and DATA_REDIS_ADDR")

	// Map ENVIRONMENT variable to root configuration
	if envValue := c.Value("ENVIRONMENT"); envValue != nil {
		if envStr, err := envValue.String(); err == nil && envStr != "" {
			bc.Environment = envStr
			cl.helper.Infow("🌍 Environment mode detected",
				"environment", envStr,
				"is_production", envStr == "production",
				"is_development", envStr == "development" || envStr == "")
		}
	}

	// Map database source from flat env var to nested structure
	if dbSourceValue := c.Value("DATA_DATABASE_SOURCE"); dbSourceValue != nil {
		cl.helper.Infow("Found DATA_DATABASE_SOURCE value", "has_value", true)
		if dbSourceStr, err := dbSourceValue.String(); err == nil && dbSourceStr != "" {
			// Ensure nested structure exists
			if bc.Data == nil {
				bc.Data = &Data{}
			}
			if bc.Data.Database == nil {
				bc.Data.Database = &Data_Database{}
			}

			// Override the database source with environment variable value
			bc.Data.Database.Source = dbSourceStr
			cl.helper.Infow("Mapped environment variable to nested config",
				"env_key", "DATA_DATABASE_SOURCE",
				"config_path", "data.database.source",
				"value_length", len(dbSourceStr))
		} else {
			cl.helper.Warnw("DATA_DATABASE_SOURCE is empty or failed to convert to string",
				"error", err, "empty_check", dbSourceStr == "")
		}
	} else {
		cl.helper.Warnw("DATA_DATABASE_SOURCE value not found", "value_is_nil", true)
	}

	// Map Redis address from flat env var to nested structure
	if redisAddrValue := c.Value("DATA_REDIS_ADDR"); redisAddrValue != nil {
		if redisAddrStr, err := redisAddrValue.String(); err == nil && redisAddrStr != "" {
			// Ensure nested structure exists
			if bc.Data == nil {
				bc.Data = &Data{}
			}
			if bc.Data.Redis == nil {
				bc.Data.Redis = &Data_Redis{}
			}

			// Override the Redis address with environment variable value
			bc.Data.Redis.Addr = redisAddrStr
			cl.helper.Infow("Mapped environment variable to nested config",
				"env_key", "DATA_REDIS_ADDR",
				"config_path", "data.redis.addr",
				"value", redisAddrStr)
		}
	}
}

// sanitizeCredentials redacts sensitive configuration values
func (cl *ConfigLoader) sanitizeCredentials(key string, value any) any {
	if value == nil {
		return nil
	}

	keyLower := strings.ToLower(key)

	// List of credential-like keys to redact
	credentialKeys := []string{
		"password", "passwd", "secret", "token", "key",
		"credential", "auth", "api_key", "private", "cert",
		"source", // Database connection strings often contain credentials
	}

	for _, credKey := range credentialKeys {
		if strings.Contains(keyLower, credKey) {
			// For strings, show just the type and length for debugging
			if str, ok := value.(string); ok {
				if str == "" {
					return "[EMPTY]"
				}
				return fmt.Sprintf("[REDACTED-STRING-LENGTH:%d]", len(str))
			}
			return "[REDACTED]"
		}
	}

	return value
}

// validateConfiguration ensures that critical configuration values are present
func (cl *ConfigLoader) validateConfiguration(bc *Bootstrap) error {
	// Validate database configuration
	if bc.Data == nil {
		return fmt.Errorf("data configuration is missing")
	}

	if bc.Data.Database == nil {
		return fmt.Errorf("database configuration is missing")
	}

	if bc.Data.Database.Source == "" {
		cl.helper.Errorf("Database source is empty after configuration loading")
		cl.helper.Errorf("Available environment variables should include DATA_DATABASE_SOURCE")
		return fmt.Errorf("database source is required but empty - check environment variable configuration")
	}

	// Validate that database source looks like a valid postgres connection
	if !strings.HasPrefix(bc.Data.Database.Source, "postgres://") {
		return fmt.Errorf("database source must be a postgres:// URL, got: %s", truncateString(bc.Data.Database.Source, 30))
	}

	cl.helper.Infow("Configuration validation passed",
		"database_source_length", len(bc.Data.Database.Source),
		"database_driver", bc.Data.Database.Driver)

	return nil
}
