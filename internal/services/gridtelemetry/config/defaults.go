package config

import "os"

// Default port constants for various services
const (
	// DefaultPostgresPort is the standard PostgreSQL port
	DefaultPostgresPort = "5432"

	// DefaultHTTPPort is the default HTTP server port
	DefaultHTTPPort = "8000"

	// DefaultGRPCPort is the default gRPC server port
	DefaultGRPCPort = "9000"
)

// GetEnvironmentAwareDefault returns environment-specific default values
func GetEnvironmentAwareDefault(key, devDefault, prodDefault string) string {
	environment := os.Getenv("ENVIRONMENT")

	switch environment {
	case "production":
		if prodDefault == "" {
			// In production, require explicit configuration for critical services
			return ""
		}
		return prodDefault
	case "development", "test", "":
		return devDefault
	default:
		return devDefault
	}
}

// GetPostgresDefaultPort returns the appropriate PostgreSQL port
func GetPostgresDefaultPort() string {
	return DefaultPostgresPort // Standard port across all environments
}
