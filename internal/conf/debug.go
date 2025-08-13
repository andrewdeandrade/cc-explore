package conf

import (
	"fmt"
	"os"
	"sort"
	"strings"
)

// DumpEnvironmentVariables dumps all environment variables at startup for debugging
func DumpEnvironmentVariables() {
	fmt.Fprintf(os.Stderr, "\n=== ENVIRONMENT VARIABLES DEBUG DUMP ===\n")
	
	// Get all environment variables
	envVars := os.Environ()
	sort.Strings(envVars) // Sort for easier reading
	
	// List of environment variables we're particularly interested in
	importantVars := []string{
		"DATA_DATABASE_SOURCE",
		"DATA_REDIS_ADDR", 
		"DATABASE_SERVICE_URL",
		"REDIS_URL",
		"POSTGRES_PASSWORD",
		"POSTGRES_ADMIN_PASSWORD",
		"POSTGRES_SERVICE_PASSWORD",
		"GRAFANA_ADMIN_PASSWORD",
		"JAEGER_ENDPOINT",
		"PROMETHEUS_ENDPOINT",
		"KAFKA_BROKERS",
		"LOG_LEVEL",
		"LOG_FORMAT",
	}
	
	fmt.Fprintf(os.Stderr, "\nIMPORTANT VARIABLES:\n")
	for _, varName := range importantVars {
		value := os.Getenv(varName)
		if value == "" {
			fmt.Fprintf(os.Stderr, "  %s: [NOT SET]\n", varName)
		} else {
			// For credentials, show only length and first few characters
			if isCredential(varName) {
				if len(value) > 10 {
					fmt.Fprintf(os.Stderr, "  %s: [SET - LENGTH:%d] %s...***\n", varName, len(value), value[:4])
				} else {
					fmt.Fprintf(os.Stderr, "  %s: [SET - LENGTH:%d] ***\n", varName, len(value))
				}
			} else {
				fmt.Fprintf(os.Stderr, "  %s: %s\n", varName, value)
			}
		}
	}
	
	fmt.Fprintf(os.Stderr, "\nALL ENVIRONMENT VARIABLES:\n")
	for _, env := range envVars {
		parts := strings.SplitN(env, "=", 2)
		if len(parts) == 2 {
			key := parts[0]
			value := parts[1]
			
			switch {
			case value == "":
				fmt.Fprintf(os.Stderr, "  %s: [EMPTY]\n", key)
			case isCredential(key):
				// Show masked version for credentials
				if len(value) > 10 {
					fmt.Fprintf(os.Stderr, "  %s: [CREDENTIAL - LENGTH:%d] %s...***\n", key, len(value), value[:4])
				} else {
					fmt.Fprintf(os.Stderr, "  %s: [CREDENTIAL - LENGTH:%d] ***\n", key, len(value))
				}
			default:
				fmt.Fprintf(os.Stderr, "  %s: %s\n", key, value)
			}
		}
	}
	
	fmt.Fprintf(os.Stderr, "=== END ENVIRONMENT VARIABLES DEBUG DUMP ===\n\n")
}

// isCredential checks if an environment variable name contains credential-related keywords
func isCredential(key string) bool {
	keyLower := strings.ToLower(key)
	credentialKeys := []string{
		"password", "secret", "token", "key", "credential", "auth", "api_key",
		"private", "cert", "source", // database connection strings contain credentials
	}
	
	for _, credKey := range credentialKeys {
		if strings.Contains(keyLower, credKey) {
			return true
		}
	}
	return false
}

// GetPrefix returns the first n characters of a string for debugging
func GetPrefix(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}