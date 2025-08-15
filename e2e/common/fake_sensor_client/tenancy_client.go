package fake_sensor_client

import (
	"context"
	"testing"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
	"github.com/andrewdeandrade/gridtelemetry/internal/testutil/tenancyclient"
	"go.uber.org/zap"
	"google.golang.org/grpc/metadata"
)

// TenancyAwareFakeSensorClient wraps the existing FakeSensorClient with tenancy support
type TenancyAwareFakeSensorClient struct {
	client        *FakeSensorClient
	tenancyClient *tenancyclient.TestClient
	logger        *zap.Logger
	t             *testing.T
}

// NewTenancyAwareFakeSensorClient creates a new tenancy-aware sensor client
func NewTenancyAwareFakeSensorClient(t *testing.T, logger *zap.Logger, httpBaseURL, grpcAddress string) (*TenancyAwareFakeSensorClient, error) {
	// Create the base client
	baseClient, err := NewFakeSensorClient(logger, httpBaseURL, grpcAddress)
	if err != nil {
		return nil, err
	}

	// Create tenancy test client
	tenancyClient := tenancyclient.NewTestClient(t, tenancyclient.TestClientConfig{
		BaseURL:  httpBaseURL,
		TestName: tenancy.ConvertTestNameToSlug(t.Name()),
	})

	wrapper := &TenancyAwareFakeSensorClient{
		client:        baseClient,
		tenancyClient: tenancyClient,
		logger:        logger,
		t:             t,
	}

	logger.Info("Tenancy-aware client initialized",
		zap.String("tenancy", tenancyClient.GetTenancy()),
		zap.String("test_name", tenancyClient.GetTestName()),
		zap.String("http_base_url", httpBaseURL),
		zap.String("grpc_address", grpcAddress))

	return wrapper, nil
}

// Close closes all underlying connections
func (tc *TenancyAwareFakeSensorClient) Close() error {
	return tc.client.Close()
}

// GetTenancy returns the tenancy ID for this client
func (tc *TenancyAwareFakeSensorClient) GetTenancy() string {
	return tc.tenancyClient.GetTenancy()
}

// GetTestName returns the test name for this client
func (tc *TenancyAwareFakeSensorClient) GetTestName() string {
	return tc.tenancyClient.GetTestName()
}

// createTenancyContext creates a context with tenancy and test name
func (tc *TenancyAwareFakeSensorClient) createTenancyContext(parent context.Context) context.Context {
	return tc.tenancyClient.CreateContext(parent)
}

// createGRPCContextWithTenancy creates gRPC context with tenancy metadata
func (tc *TenancyAwareFakeSensorClient) createGRPCContextWithTenancy(parent context.Context) context.Context {
	// Add tenancy and test name to context
	ctx := tc.createTenancyContext(parent)

	// Inject tenancy context into gRPC metadata using W3C Baggage
	propagator := tenancy.NewTenancyPropagator()
	ctx = propagator.InjectGRPC(ctx)

	return ctx
}

// HTTP methods with tenancy context

// CreateSensorHTTP creates a sensor via HTTP with tenancy context
func (tc *TenancyAwareFakeSensorClient) CreateSensorHTTP(ctx context.Context, req HTTPSensorRequest) (*HTTPSensorResponse, error) {
	tc.logger.Info("Creating sensor via HTTP with tenancy",
		zap.String("tenancy", tc.GetTenancy()),
		zap.String("test_name", tc.GetTestName()))

	// Use the tenancy client to make HTTP request with proper W3C Baggage headers
	// For now, delegate to the base client with tenancy context
	tenancyCtx := tc.createTenancyContext(ctx)
	return tc.client.CreateSensorHTTP(tenancyCtx, req)
}

// GetSensorHTTP retrieves a sensor via HTTP with tenancy context
func (tc *TenancyAwareFakeSensorClient) GetSensorHTTP(ctx context.Context, uuid string) (*HTTPSensorResponse, error) {
	tenancyCtx := tc.createTenancyContext(ctx)
	return tc.client.GetSensorHTTP(tenancyCtx, uuid)
}

// UpdateSensorHTTP updates a sensor via HTTP with tenancy context
func (tc *TenancyAwareFakeSensorClient) UpdateSensorHTTP(ctx context.Context, uuid string, req HTTPSensorRequest) (*HTTPSensorResponse, error) {
	tenancyCtx := tc.createTenancyContext(ctx)
	return tc.client.UpdateSensorHTTP(tenancyCtx, uuid, req)
}

// GetNearestSensorHTTP finds the nearest sensor via HTTP with tenancy context
func (tc *TenancyAwareFakeSensorClient) GetNearestSensorHTTP(ctx context.Context, lat, lng float64) (*HTTPSensorResponse, error) {
	tc.logger.Info("Finding nearest sensor via HTTP with tenancy",
		zap.Float64("lat", lat),
		zap.Float64("lng", lng),
		zap.String("tenancy", tc.GetTenancy()))

	tenancyCtx := tc.createTenancyContext(ctx)
	return tc.client.GetNearestSensorHTTP(tenancyCtx, lat, lng)
}

// gRPC methods with tenancy context and metadata

// CreateSensorGRPC creates a sensor via gRPC with tenancy metadata
func (tc *TenancyAwareFakeSensorClient) CreateSensorGRPC(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
	tc.logger.Info("Creating sensor via gRPC with tenancy",
		zap.String("tenancy", tc.GetTenancy()),
		zap.String("test_name", tc.GetTestName()))

	tenancyCtx := tc.createGRPCContextWithTenancy(ctx)
	return tc.client.CreateSensorGRPC(tenancyCtx, req)
}

// GetSensorGRPC retrieves a sensor via gRPC with tenancy metadata
func (tc *TenancyAwareFakeSensorClient) GetSensorGRPC(ctx context.Context, req *pb.GetSensorRequest) (*pb.GetSensorResponse, error) {
	tenancyCtx := tc.createGRPCContextWithTenancy(ctx)
	return tc.client.GetSensorGRPC(tenancyCtx, req)
}

// UpdateSensorGRPC updates a sensor via gRPC with tenancy metadata
func (tc *TenancyAwareFakeSensorClient) UpdateSensorGRPC(ctx context.Context, req *pb.UpdateSensorRequest) (*pb.UpdateSensorResponse, error) {
	tenancyCtx := tc.createGRPCContextWithTenancy(ctx)
	return tc.client.UpdateSensorGRPC(tenancyCtx, req)
}

// SearchSensorsGRPC performs spatial search via gRPC with tenancy metadata
func (tc *TenancyAwareFakeSensorClient) SearchSensorsGRPC(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error) {
	tc.logger.Info("Searching sensors via gRPC with tenancy",
		zap.String("tenancy", tc.GetTenancy()),
		zap.String("test_name", tc.GetTestName()))

	tenancyCtx := tc.createGRPCContextWithTenancy(ctx)
	return tc.client.SearchSensorsGRPC(tenancyCtx, req)
}

// Helper function to log tenancy context for debugging
func (tc *TenancyAwareFakeSensorClient) LogTenancyContext(ctx context.Context, operation string) {
	if tenancyID, err := tenancy.GetTenancy(ctx); err == nil {
		tc.logger.Info("Tenancy context",
			zap.String("operation", operation),
			zap.String("tenancy", tenancyID))

		if md, ok := metadata.FromOutgoingContext(ctx); ok {
			tc.logger.Info("gRPC metadata present", zap.Any("metadata", md))
		}
	} else {
		tc.logger.Warn("No tenancy context found", zap.String("operation", operation))
	}
}
