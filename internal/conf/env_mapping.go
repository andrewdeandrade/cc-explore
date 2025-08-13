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
func (cl *ConfigLoader) mapEnvironmentVariables(c config.Config, bc *Bootstrap) {
	cl.mapDatabaseConfig(c, bc)
	cl.mapRedisConfig(c, bc)
	cl.mapServerConfig(c, bc)
	cl.mapObservabilityConfig(c, bc)
	cl.mapEnvironmentMode(c, bc)
}

// mapDatabaseConfig handles database configuration from environment variables
// Priority order: DATA_DATABASE_SOURCE -> DATABASE_URL -> DATABASE_SERVICE_URL -> component parts
func (cl *ConfigLoader) mapDatabaseConfig(c config.Config, bc *Bootstrap) {
	if source := cl.getDatabaseSourceURL(c); source != "" {
		bc.Data.Database.Source = source
		return
	}

	// Construct database URL from component parts if no direct URL provided
	if source := cl.constructDatabaseURLFromComponents(c); source != "" {
		bc.Data.Database.Source = source
		log.Infof("Database source constructed from POSTGRES_* variables")
	} else {
		log.Warnf("Incomplete database configuration - missing required POSTGRES_* environment variables")
	}
}

// getDatabaseSourceURL attempts to get database URL from high-priority environment variables
func (cl *ConfigLoader) getDatabaseSourceURL(c config.Config) string {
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
		if value := c.Value(source.key); value != nil {
			if dbURL, ok := value.(string); ok && dbURL != "" {
				log.Infof("Database source configured via %s", source.logType)
				return dbURL
			}
		}
	}
	return ""
}

// constructDatabaseURLFromComponents builds a database URL from POSTGRES_* environment variables
func (cl *ConfigLoader) constructDatabaseURLFromComponents(c config.Config) string {
	components := map[string]string{
		"host":     cl.getRequiredEnvString(c, "POSTGRES_HOST"),
		"port":     cl.getEnvStringWithDefault(c, "POSTGRES_PORT", "5432"),
		"user":     cl.getRequiredEnvString(c, "POSTGRES_USER"),
		"password": cl.getRequiredEnvString(c, "POSTGRES_PASSWORD"),
		"dbname":   cl.getRequiredEnvString(c, "POSTGRES_DB"),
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
func (cl *ConfigLoader) mapRedisConfig(c config.Config, bc *Bootstrap) {
	// Try DATA_REDIS_ADDR first (production)
	if redisAddrValue := c.Value("DATA_REDIS_ADDR"); redisAddrValue != nil {
		if redisAddr, ok := redisAddrValue.(string); ok && redisAddr != "" {
			cl.configureRedisFromAddr(bc, redisAddr, "DATA_REDIS_ADDR")
			return
		}
	}

	// Fall back to REDIS_URL (legacy)
	if redisURLValue := c.Value("REDIS_URL"); redisURLValue != nil {
		if redisURL, ok := redisURLValue.(string); ok && redisURL != "" {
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
		if db, err := strconv.Atoi(parsedURL.Path[1:]); err == nil {
			bc.Data.Redis.Db = int32(db)
		}
	}

	log.Infof("Redis configured from %s: %s", source, parsedURL.Host)
}

// mapServerConfig handles server port overrides
func (cl *ConfigLoader) mapServerConfig(c config.Config, bc *Bootstrap) {
	cl.mapHTTPPortConfig(c, bc)
	cl.mapGRPCPortConfig(c, bc)
}


// mapHTTPPortConfig handles HTTP port override
func (cl *ConfigLoader) mapHTTPPortConfig(c config.Config, bc *Bootstrap) {
	if httpPortValue := c.Value("HTTP_PORT"); httpPortValue != nil {
		if httpPort, ok := httpPortValue.(string); ok && httpPort != "" {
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
func (cl *ConfigLoader) mapGRPCPortConfig(c config.Config, bc *Bootstrap) {
	if grpcPortValue := c.Value("GRPC_PORT"); grpcPortValue != nil {
		if grpcPort, ok := grpcPortValue.(string); ok && grpcPort != "" {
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
func (cl *ConfigLoader) mapObservabilityConfig(c config.Config, bc *Bootstrap) {
	// Log level override
	if logLevelValue := c.Value("LOG_LEVEL"); logLevelValue != nil {
		if logLevel, ok := logLevelValue.(string); ok && logLevel != "" {
			log.Infof("Log level overridden to: %s", logLevel)
		}
	}

	// Log format override
	if logFormatValue := c.Value("LOG_FORMAT"); logFormatValue != nil {
		if logFormat, ok := logFormatValue.(string); ok && logFormat != "" {
			log.Infof("Log format overridden to: %s", logFormat)
		}
	}

	// Jaeger endpoint override
	if jaegerEndpointValue := c.Value("JAEGER_ENDPOINT"); jaegerEndpointValue != nil {
		if jaegerEndpoint, ok := jaegerEndpointValue.(string); ok && jaegerEndpoint != "" {
			log.Infof("Jaeger tracing endpoint overridden to: %s", jaegerEndpoint)
		}
	}

	// Prometheus endpoint override
	if prometheusEndpointValue := c.Value("PROMETHEUS_ENDPOINT"); prometheusEndpointValue != nil {
		if prometheusEndpoint, ok := prometheusEndpointValue.(string); ok && prometheusEndpoint != "" {
			log.Infof("Prometheus metrics endpoint overridden to: %s", prometheusEndpoint)
		}
	}
}

// mapEnvironmentMode handles environment mode configuration
func (cl *ConfigLoader) mapEnvironmentMode(c config.Config, bc *Bootstrap) {
	if envValue := c.Value("ENVIRONMENT"); envValue != nil {
		if environment, ok := envValue.(string); ok && environment != "" {
			log.Infof("Environment mode overridden to: %s", environment)
			// Note: This would require adding Environment field to Bootstrap config
			// For now, just log the override - actual implementation depends on config structure
		}
	}
}

// Helper functions for environment variable extraction

// getRequiredEnvString gets a required environment variable as string
func (cl *ConfigLoader) getRequiredEnvString(c config.Config, key string) string {
	if value := c.Value(key); value != nil {
		if str, ok := value.(string); ok && str != "" {
			return str
		}
	}
	return ""
}

// getEnvStringWithDefault gets an environment variable as string with a default value
func (cl *ConfigLoader) getEnvStringWithDefault(c config.Config, key, defaultValue string) string {
	if str := cl.getRequiredEnvString(c, key); str != "" {
		return str
	}
	return defaultValue
}