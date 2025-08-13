package fakeconfig

import (
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/config"
)

// NewFakeConfig creates a minimal valid configuration for testing
// This provides default values that work for unit tests without external dependencies
func NewFakeConfig() *config.Bootstrap {
	return &config.Bootstrap{
		Server: &config.Server{
			Http: &config.Server_HTTP{
				Addr:    "localhost:8000",
				Timeout: 30, // timeout is int32 representing seconds
			},
			Grpc: &config.Server_GRPC{
				Addr:    "localhost:9000",
				Timeout: 30, // timeout is int32 representing seconds
			},
		},
		Data: &config.Data{
			Database: &config.Data_Database{
				Driver:       "postgres",
				Source:       "postgres://test:test@localhost:5432/test?sslmode=disable",
				MaxIdleConns: 10,
				MaxOpenConns: 100,
			},
		},
		Health: &config.Health{
			Checks: []*config.Health_ServiceCheck{
				{
					Name:            "test-service",
					Addr:            "localhost:8000",
					TimeoutSeconds:  5,
					IntervalSeconds: 30,
					Retries:         3,
				},
			},
		},
		E2E: &config.E2E{
			Service: &config.E2E_ServiceEndpoints{
				HttpUrl: "http://localhost:8000",
				GrpcUrl: "localhost:9000",
			},
		},
	}
}

// NewFakeConfigWithCustomDatabase creates a fake config with custom database settings
func NewFakeConfigWithCustomDatabase(driver, source string) *config.Bootstrap {
	config := NewFakeConfig()
	config.Data.Database.Driver = driver
	config.Data.Database.Source = source
	return config
}