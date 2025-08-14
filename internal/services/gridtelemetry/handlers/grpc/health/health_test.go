package health

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jonboulle/clockwork"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/metadata"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

func TestNewHealthService(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name   string
		params HealthServiceParams
	}{
		{
			name: "create health service with minimal config",
			params: HealthServiceParams{
				Config: &Config{},
				Clock:  mockClock,
				Logger: logger,
			},
		},
		{
			name: "create health service with nil config",
			params: HealthServiceParams{
				Config: nil,
				Clock:  mockClock,
				Logger: logger,
			},
		},
		{
			name: "create health service with health checks configured",
			params: HealthServiceParams{
				Config: &Config{
					Checks: []struct {
						Name            string `json:"name" yaml:"name"`
						Addr            string `json:"addr" yaml:"addr"`
						TimeoutSeconds  int32  `json:"timeout_seconds" yaml:"timeout_seconds"`
						IntervalSeconds int32  `json:"interval_seconds" yaml:"interval_seconds"`
						Retries         int32  `json:"retries" yaml:"retries"`
					}{
						{
							Name:            "database",
							Addr:            "localhost:5432",
							TimeoutSeconds:  5,
							IntervalSeconds: 30,
							Retries:         3,
						},
						{
							Name:            "redis",
							Addr:            "localhost:6379",
							TimeoutSeconds:  2,
							IntervalSeconds: 15,
							Retries:         2,
						},
					},
				},
				Clock:  mockClock,
				Logger: logger,
			},
		},
		{
			name: "create health service with different fake clock",
			params: HealthServiceParams{
				Config: &Config{},
				Clock:  clockwork.NewFakeClockAt(time.Date(2024, 6, 15, 10, 0, 0, 0, time.UTC)),
				Logger: logger,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewHealthService(tt.params)

			assert.NotNil(t, service)
			assert.Equal(t, tt.params.Clock, service.clock)
			assert.Equal(t, tt.params.Config, service.config)
			assert.Equal(t, "v1.0.0", service.version)
			assert.NotNil(t, service.log)

			// For deterministic tests, verify start time matches clock time
			assert.Equal(t, tt.params.Clock.Now(), service.startTime)
		})
	}
}

func TestHealthService_SetDatabase(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name string
		db   *sql.DB
	}{
		{
			name: "set valid database connection",
			db:   &sql.DB{}, // Mock database connection
		},
		{
			name: "set nil database connection",
			db:   nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewHealthService(HealthServiceParams{
				Config: &Config{},
				Clock:  mockClock,
				Logger: logger,
			})

			service.SetDatabase(tt.db)
			assert.Equal(t, tt.db, service.db)
		})
	}
}

func TestHealthService_checkDatabase(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		setupDB        func() *sql.DB
		expectedStatus string
		expectError    bool
	}{
		{
			name: "database not configured",
			setupDB: func() *sql.DB {
				return nil
			},
			expectedStatus: "not_configured",
			expectError:    false,
		},
		// Note: Additional database connection tests require actual DB setup
		// This test focuses on the no-database-configured scenario
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewHealthService(HealthServiceParams{
				Config: &Config{},
				Clock:  mockClock,
				Logger: logger,
			})

			db := tt.setupDB()
			service.SetDatabase(db)

			status, err := service.checkDatabase(context.Background())

			assert.Equal(t, tt.expectedStatus, status)
			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestHealthService_Check(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name                string
		setupService        func() *HealthService
		request             *pb.HealthRequest
		expectedStatus      pb.HealthStatus
		expectedUptimeRange []int64 // [min, max]
		expectedChecks      map[string]string
	}{
		{
			name: "healthy service without database",
			setupService: func() *HealthService {
				service := NewHealthService(HealthServiceParams{
					Config: &Config{},
					Clock:  mockClock,
					Logger: logger,
				})
				return service
			},
			request:             &pb.HealthRequest{},
			expectedStatus:      pb.HealthStatus_HEALTH_STATUS_HEALTHY,
			expectedUptimeRange: []int64{0, 1},
			expectedChecks: map[string]string{
				"database": "not_configured",
				"memory":   HealthStatusHealthy,
			},
		},
		{
			name: "service with uptime after time advancement",
			setupService: func() *HealthService {
				service := NewHealthService(HealthServiceParams{
					Config: &Config{},
					Clock:  mockClock,
					Logger: logger,
				})
				// Advance time by 30 seconds
				mockClock.Advance(30 * time.Second)
				return service
			},
			request:             &pb.HealthRequest{},
			expectedStatus:      pb.HealthStatus_HEALTH_STATUS_HEALTHY,
			expectedUptimeRange: []int64{30, 31},
			expectedChecks: map[string]string{
				"database": "not_configured",
				"memory":   HealthStatusHealthy,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := tt.setupService()

			response, err := service.Check(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)
			assert.Equal(t, tt.expectedStatus, response.Status)
			assert.Equal(t, "v1.0.0", response.Version)

			// Check uptime is within expected range
			assert.GreaterOrEqual(t, response.UptimeSeconds, tt.expectedUptimeRange[0])
			assert.LessOrEqual(t, response.UptimeSeconds, tt.expectedUptimeRange[1])

			// Check individual health checks
			for checkName, expectedStatus := range tt.expectedChecks {
				actualStatus, exists := response.Checks[checkName]
				assert.True(t, exists, "Check %s should exist", checkName)
				assert.Equal(t, expectedStatus, actualStatus, "Check %s status mismatch", checkName)
			}
		})
	}
}

func TestHealthService_sendHealthUpdate(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name        string
		setupStream func() (pb.HealthService_WatchServer, context.Context, context.CancelFunc)
		expectError bool
	}{
		{
			name: "successful health update send",
			setupStream: func() (pb.HealthService_WatchServer, context.Context, context.CancelFunc) {
				// For this test, we'll use a mock stream that doesn't actually send
				// In a real implementation, you'd use a proper gRPC test stream
				ctx, cancel := context.WithCancel(context.Background())
				return &mockWatchServer{ctx: ctx}, ctx, cancel
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewHealthService(HealthServiceParams{
				Config: &Config{},
				Clock:  mockClock,
				Logger: logger,
			})

			stream, ctx, cancel := tt.setupStream()
			defer cancel()

			err := service.sendHealthUpdate(&pb.HealthRequest{}, stream)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			// Verify the context is accessible
			assert.Equal(t, ctx, stream.Context())
		})
	}
}

// mockWatchServer is a simple mock implementation for testing
type mockWatchServer struct {
	ctx context.Context
}

func (m *mockWatchServer) Send(*pb.HealthResponse) error {
	return nil // Simulate successful send
}

func (m *mockWatchServer) Context() context.Context {
	return m.ctx
}

func (m *mockWatchServer) SendHeader(metadata.MD) error {
	return nil
}

func (m *mockWatchServer) SetHeader(metadata.MD) error {
	return nil
}

func (m *mockWatchServer) SetTrailer(metadata.MD) {}

func (m *mockWatchServer) SendMsg(interface{}) error {
	return nil
}

func (m *mockWatchServer) RecvMsg(interface{}) error {
	return nil
}
