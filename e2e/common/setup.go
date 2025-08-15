package common

import (
	"context"
	"testing"
	"time"

	"github.com/andrewdeandrade/gridtelemetry/e2e/common/config"
	"github.com/andrewdeandrade/gridtelemetry/e2e/common/fake_sensor_client"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

// TestSetup contains common test setup resources
type TestSetup struct {
	Logger *zap.Logger
	Ctx    context.Context
	Cancel context.CancelFunc
	Client *fake_sensor_client.FakeSensorClient
	T      *testing.T
}

// NewTestSetup creates a common test setup with logger, context, and client
func NewTestSetup(t *testing.T, timeout time.Duration) *TestSetup {
	logger, _ := zap.NewProduction()

	// Create tenancy-aware context for this test
	ctx := fake_sensor_client.NewTenancyAwareContext(t)
	ctx, cancel := context.WithTimeout(ctx, timeout)

	// Setup test environment
	endpoints := config.NewDefaultE2ETestEndpoints()
	client, err := fake_sensor_client.NewFakeSensorClientForTest(endpoints, t, logger)
	require.NoError(t, err, "Failed to create sensor client")

	return &TestSetup{
		Logger: logger,
		Ctx:    ctx,
		Cancel: cancel,
		Client: client,
		T:      t,
	}
}

// Cleanup performs common test cleanup
func (s *TestSetup) Cleanup() {
	defer s.Cancel()

	// Sync logger
	if err := s.Logger.Sync(); err != nil {
		_ = err // Ignore sync errors in tests
	}

	// Close client
	if err := s.Client.Close(); err != nil {
		s.T.Errorf("Failed to close client: %v", err)
	}
}

// LogTestStart logs the beginning of a test suite
func (s *TestSetup) LogTestStart(testName, description string) {
	s.Logger.Info("=== STARTING " + testName + " ===")
	s.Logger.Info(description)
}
