package conf

import (
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/log"
)

// mapEnvironmentVariables maps environment variables to the configuration
// Coordinates all environment variable mappings using focused helper functions
func (cl *ConfigLoader) mapEnvironmentVariables(cfg config.Config, bc *Bootstrap) {
	cl.mapDatabaseConfig(cfg, bc)
	cl.mapRedisConfig(cfg, bc)
	cl.mapServerConfig(cfg, bc)
	cl.mapObservabilityConfig(cfg, bc)
	cl.mapEnvironmentMode(cfg, bc)
}

// mapDatabaseConfig handles database configuration from environment variables
// Priority order: DATA_DATABASE_SOURCE -> DATABASE_URL -> DATABASE_SERVICE_URL -> component parts
func (cl *ConfigLoader) mapDatabaseConfig(cfg config.Config, bc *Bootstrap) {
	// Ensure nested structure exists
	if bc.Data == nil {
		bc.Data = &Data{}
	}
	if bc.Data.Database == nil {
		bc.Data.Database = &Data_Database{}
	}

	if source := cl.getDatabaseSourceURL(cfg); source != "" {
		bc.Data.Database.Source = source
		return
	}

	// Construct database URL from component parts if no direct URL provided
	if source := cl.constructDatabaseURLFromComponents(cfg); source != "" {
		bc.Data.Database.Source = source
		log.Infof("Database source constructed from POSTGRES_* variables")
	} else {
		log.Warnf("Incomplete database configuration - missing required POSTGRES_* environment variables")
	}
}

// getDatabaseSourceURL attempts to get database URL from high-priority environment variables
func (cl *ConfigLoader) getDatabaseSourceURL(cfg config.Config) string {
	// Priority order: DATA_DATABASE_SOURCE -> DATABASE_URL -> DATABASE_SERVICE_URL
	sources := []struct {
		key     string
		logType string
	}{
		{"DATA_DATABASE_SOURCE", "DATA_DATABASE_SOURCE"},
		{"DATABASE_URL", "DATABASE_URL (legacy)"},
		{"DATABASE_SERVICE_URL", "DATABASE_SERVICE_URL"},
	}

	for _, source := range sources {
		if value := cfg.Value(source.key); value != nil {
			if dbURL, err := value.String(); err == nil && dbURL != "" {
				log.Infof("Database source configured via %s", source.logType)
				return dbURL
			}
		}
	}
	return ""
}

// constructDatabaseURLFromComponents builds a database URL from POSTGRES_* environment variables
func (cl *ConfigLoader) constructDatabaseURLFromComponents(cfg config.Config) string {
	components := map[string]string{
		"host":     cl.getRequiredEnvString(cfg, "POSTGRES_HOST"),
		"port":     cl.getEnvStringWithDefault(cfg, "POSTGRES_PORT", DefaultPostgresPort),
		"user":     cl.getRequiredEnvString(cfg, "POSTGRES_USER"),
		"password": cl.getRequiredEnvString(cfg, "POSTGRES_PASSWORD"),
		"dbname":   cl.getRequiredEnvString(cfg, "POSTGRES_DB"),
	}

	// Check if all required components are present
	for key, value := range components {
		if key != "port" && value == "" { // port has default value
			return ""
		}
	}

	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=require",
		components["user"], components["password"], components["host"],
		components["port"], components["dbname"])
}

// mapRedisConfig handles Redis configuration from environment variables
// Priority order: DATA_REDIS_ADDR -> REDIS_URL -> component construction
func (cl *ConfigLoader) mapRedisConfig(cfg config.Config, bc *Bootstrap) {
	// Ensure nested structure exists
	if bc.Data == nil {
		bc.Data = &Data{}
	}
	if bc.Data.Redis == nil {
		bc.Data.Redis = &Data_Redis{}
	}

	// Try DATA_REDIS_ADDR first (production)
	if redisAddrValue := cfg.Value("DATA_REDIS_ADDR"); redisAddrValue != nil {
		if redisAddr, err := redisAddrValue.String(); err == nil && redisAddr != "" {
			cl.configureRedisFromAddr(bc, redisAddr, "DATA_REDIS_ADDR")
			return
		}
	}

	// Fall back to REDIS_URL (legacy)
	if redisURLValue := cfg.Value("REDIS_URL"); redisURLValue != nil {
		if redisURL, err := redisURLValue.String(); err == nil && redisURL != "" {
			cl.configureRedisFromURL(bc, redisURL, "REDIS_URL (legacy)")
		}
	}
}

// configureRedisFromAddr configures Redis from an address string (host:port or redis://...)
func (cl *ConfigLoader) configureRedisFromAddr(bc *Bootstrap, addr, source string) {
	if strings.HasPrefix(addr, "redis://") {
		cl.configureRedisFromURL(bc, addr, source)
		return
	}

	// Simple host:port format
	bc.Data.Redis.Network = "tcp"
	bc.Data.Redis.Addr = addr
	log.Infof("Redis configured from %s: %s", source, addr)
}

// configureRedisFromURL configures Redis from a full redis:// URL
func (cl *ConfigLoader) configureRedisFromURL(bc *Bootstrap, redisURL, source string) {
	parsedURL, err := url.Parse(redisURL)
	if err != nil {
		log.Warnf("Failed to parse Redis URL from %s: %s", source, redisURL)
		return
	}

	bc.Data.Redis.Network = "tcp"
	bc.Data.Redis.Addr = parsedURL.Host

	// Extract database number from path (e.g., /0)
	if parsedURL.Path != "" && len(parsedURL.Path) > 1 {
		if db, err := strconv.ParseInt(parsedURL.Path[1:], 10, 32); err == nil {
			// Validate Redis database number is within valid range (typically 0-15 for Redis)
			if db >= 0 && db <= 15 {
				bc.Data.Redis.Db = int32(db) // Safe: db is already validated to be within int32 range
			} else {
				log.Warnf("Invalid Redis database number %d from URL %s, using default 0", db, source)
				bc.Data.Redis.Db = 0
			}
		}
	}

	log.Infof("Redis configured from %s: %s", source, parsedURL.Host)
}

// mapServerConfig handles server port overrides
func (cl *ConfigLoader) mapServerConfig(cfg config.Config, bc *Bootstrap) {
	cl.mapHTTPPortConfig(cfg, bc)
	cl.mapGRPCPortConfig(cfg, bc)
}

// mapHTTPPortConfig handles HTTP port override
func (cl *ConfigLoader) mapHTTPPortConfig(cfg config.Config, bc *Bootstrap) {
	if httpPortValue := cfg.Value("HTTP_PORT"); httpPortValue != nil {
		if httpPort, err := httpPortValue.String(); err == nil && httpPort != "" {
			if bc.Server != nil && bc.Server.Http != nil && bc.Server.Http.Addr != "" {
				if host, _, err := net.SplitHostPort(bc.Server.Http.Addr); err == nil {
					bc.Server.Http.Addr = fmt.Sprintf("%s:%s", host, httpPort)
					log.Infof("HTTP server port overridden to: %s", httpPort)
				} else {
					bc.Server.Http.Addr = fmt.Sprintf("0.0.0.0:%s", httpPort)
					log.Warnf("HTTP address parsing failed, using default host: 0.0.0.0:%s", httpPort)
				}
			}
		}
	}
}

// mapGRPCPortConfig handles gRPC port override
func (cl *ConfigLoader) mapGRPCPortConfig(cfg config.Config, bc *Bootstrap) {
	if grpcPortValue := cfg.Value("GRPC_PORT"); grpcPortValue != nil {
		if grpcPort, err := grpcPortValue.String(); err == nil && grpcPort != "" {
			if bc.Server != nil && bc.Server.Grpc != nil && bc.Server.Grpc.Addr != "" {
				if host, _, err := net.SplitHostPort(bc.Server.Grpc.Addr); err == nil {
					bc.Server.Grpc.Addr = fmt.Sprintf("%s:%s", host, grpcPort)
					log.Infof("gRPC server port overridden to: %s", grpcPort)
				} else {
					bc.Server.Grpc.Addr = fmt.Sprintf("0.0.0.0:%s", grpcPort)
					log.Warnf("gRPC address parsing failed, using default host: 0.0.0.0:%s", grpcPort)
				}
			}
		}
	}
}

// mapObservabilityConfig handles telemetry and observability configuration
func (cl *ConfigLoader) mapObservabilityConfig(cfg config.Config, bc *Bootstrap) {
	// Log level override
	if logLevelValue := cfg.Value("LOG_LEVEL"); logLevelValue != nil {
		if logLevel, err := logLevelValue.String(); err == nil && logLevel != "" {
			log.Infof("Log level overridden to: %s", logLevel)
		}
	}

	// Log format override
	if logFormatValue := cfg.Value("LOG_FORMAT"); logFormatValue != nil {
		if logFormat, err := logFormatValue.String(); err == nil && logFormat != "" {
			log.Infof("Log format overridden to: %s", logFormat)
		}
	}

	// Jaeger endpoint override
	if jaegerEndpointValue := cfg.Value("JAEGER_ENDPOINT"); jaegerEndpointValue != nil {
		if jaegerEndpoint, err := jaegerEndpointValue.String(); err == nil && jaegerEndpoint != "" {
			log.Infof("Jaeger tracing endpoint overridden to: %s", jaegerEndpoint)
		}
	}

	// Prometheus endpoint override
	if prometheusEndpointValue := cfg.Value("PROMETHEUS_ENDPOINT"); prometheusEndpointValue != nil {
		if prometheusEndpoint, err := prometheusEndpointValue.String(); err == nil && prometheusEndpoint != "" {
			log.Infof("Prometheus metrics endpoint overridden to: %s", prometheusEndpoint)
		}
	}
}

// mapEnvironmentMode handles environment mode configuration
func (cl *ConfigLoader) mapEnvironmentMode(cfg config.Config, _ *Bootstrap) {
	if envValue := cfg.Value("ENVIRONMENT"); envValue != nil {
		if environment, err := envValue.String(); err == nil && environment != "" {
			log.Infof("Environment mode overridden to: %s", environment)
			// Note: This would require adding Environment field to Bootstrap config
			// For now, just log the override - actual implementation depends on config structure
		}
	}
}

// Helper functions for environment variable extraction

// getRequiredEnvString gets a required environment variable as string
func (cl *ConfigLoader) getRequiredEnvString(cfg config.Config, key string) string {
	if value := cfg.Value(key); value != nil {
		if str, err := value.String(); err == nil && str != "" {
			return str
		}
	}
	return ""
}

// getEnvStringWithDefault gets an environment variable as string with a default value
func (cl *ConfigLoader) getEnvStringWithDefault(cfg config.Config, key, defaultValue string) string {
	if str := cl.getRequiredEnvString(cfg, key); str != "" {
		return str
	}
	return defaultValue
}
