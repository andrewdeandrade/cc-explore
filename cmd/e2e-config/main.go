package main

import (
	"fmt"
	"os"

	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
)

func main() {
	// Determine config file path - allows override via environment
	configPath := "configs/e2e.yaml" // Default E2E config
	if path := os.Getenv("E2E_CONFIG_PATH"); path != "" {
		configPath = path
	}

	// Create kratos config source
	kratosConfig := config.New(
		config.WithSource(
			file.NewSource(configPath),
		),
	)
	defer func() {
		if err := kratosConfig.Close(); err != nil {
			fmt.Fprintf(os.Stderr, `{"level":"warn","msg":"Failed to close config","error":"%v"}%s`, err, "\n")
		}
	}()

	// Load configuration
	if err := kratosConfig.Load(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load E2E config from %s: %v\n", configPath, err)
		return
	}

	// Scan into Bootstrap structure
	var bc conf.Bootstrap
	if err := kratosConfig.Scan(&bc); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to scan E2E config: %v\n", err)
		return
	}

	// Validate E2E configuration is present
	if bc.E2E == nil || bc.E2E.Service == nil {
		fmt.Fprintf(os.Stderr, "E2E service configuration missing in %s\n", configPath)
		return
	}

	// Extract and export E2E service endpoints as shell variables
	fmt.Printf("SERVICE_HTTP_URL=\"%s\"\n", bc.E2E.Service.HttpUrl)
	fmt.Printf("SERVICE_GRPC_URL=\"%s\"\n", bc.E2E.Service.GrpcUrl)

	// Also export external services if available
	if bc.E2E.External != nil {
		if len(bc.E2E.External.KafkaBrokers) > 0 {
			fmt.Printf("KAFKA_BROKERS=\"%s\"\n", bc.E2E.External.KafkaBrokers[0])
		}
	}

	// Export health check configuration
	if bc.Health != nil && len(bc.Health.Checks) > 0 {
		for _, check := range bc.Health.Checks {
			if check.Name == "gridtelemetry-service" {
				fmt.Printf("HEALTH_URL=\"http://%s/health\"\n", check.Addr)
			}
		}
	}
}
