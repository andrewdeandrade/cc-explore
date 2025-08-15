package fake_sensor_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/e2e/common/config"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
	"github.com/andrewdeandrade/gridtelemetry/internal/testutil/tenancyclient"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// HTTP constants
const (
	HeaderContentType          = "Content-Type"
	ContentTypeApplicationJSON = "application/json"
)

// HTTPSensorRequest represents the HTTP REST API sensor request format
type HTTPSensorRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Type        string                 `json:"type"`
	Location    HTTPLocation           `json:"location"`
	OwnerID     string                 `json:"owner_id"`
	Metadata    map[string]string      `json:"metadata,omitempty"`
	Tags        []string               `json:"tags,omitempty"`
	Meta        map[string]interface{} `json:"meta,omitempty"`
	Version     int64                  `json:"version,omitempty"` // For optimistic locking
}

// HTTPLocation represents location in HTTP REST format
type HTTPLocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Altitude  float64 `json:"altitude,omitempty"`
}

// HTTPResponseLocation represents location in HTTP response format
type HTTPResponseLocation struct {
	Lat      float64 `json:"lat"`
	Lng      float64 `json:"lng"`
	Altitude float64 `json:"altitude,omitempty"`
}

// HTTPSensorResponse represents the HTTP REST API sensor response format
type HTTPSensorResponse struct {
	UUID     string                 `json:"uuid"`
	Name     string                 `json:"name"`
	Location HTTPResponseLocation   `json:"location"`
	Tags     []string               `json:"tags"`
	Meta     map[string]interface{} `json:"meta,omitempty"`
	Version  int64                  `json:"version,omitempty"` // For optimistic locking
}

// FakeSensorClient handles communication with GridTelemetry service with automatic tenancy context
type FakeSensorClient struct {
	logger      *zap.Logger
	httpClient  *http.Client
	grpcClient  pb.SensorServiceClient
	grpcConn    *grpc.ClientConn
	httpBaseURL string
}

// NewTenancyAwareContext creates a new context with isolated tenancy for a test
func NewTenancyAwareContext(t *testing.T) context.Context {
	// Create a test client to generate tenancy context
	tenancyClient := tenancyclient.NewTestClient(t, tenancyclient.TestClientConfig{
		BaseURL:  "http://localhost:8000", // Dummy URL for context generation
		TestName: tenancy.ConvertTestNameToSlug(t.Name()),
	})

	// Create context with tenancy and test name
	ctx := tenancyClient.CreateContext(context.Background())

	t.Logf("Created tenancy-aware test context: tenancy=%s, test=%s",
		tenancyClient.GetTenancy(), tenancyClient.GetTestName())

	return ctx
}

// injectTenancyIntoHTTPRequest adds tenancy context to HTTP headers using W3C Baggage
func (c *FakeSensorClient) injectTenancyIntoHTTPRequest(ctx context.Context, req *http.Request) {
	propagator := tenancy.NewTenancyPropagator()
	propagator.InjectHTTP(ctx, req.Header)
}

// injectTenancyIntoGRPCContext adds tenancy context to gRPC metadata using W3C Baggage
func (c *FakeSensorClient) injectTenancyIntoGRPCContext(ctx context.Context) context.Context {
	propagator := tenancy.NewTenancyPropagator()
	return propagator.InjectGRPC(ctx)
}

// NewFakeSensorClient creates a new client for both HTTP and gRPC communication
func NewFakeSensorClient(logger *zap.Logger, httpBaseURL, grpcAddress string) (*FakeSensorClient, error) {
	// Create HTTP client
	httpClient := &http.Client{
		Timeout: 30 * time.Second,
	}
	logger.Info("HTTP client initialized successfully",
		zap.String("base_url", httpBaseURL),
		zap.Duration("timeout", 30*time.Second))

	// Create gRPC connection
	conn, err := grpc.NewClient(grpcAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		logger.Error("Failed to establish gRPC connection",
			zap.String("address", grpcAddress),
			zap.Error(err))
		return nil, fmt.Errorf("failed to connect to gRPC server: %w", err)
	}
	logger.Info("gRPC connection established successfully",
		zap.String("address", grpcAddress))

	grpcClient := pb.NewSensorServiceClient(conn)

	client := &FakeSensorClient{
		logger:      logger,
		httpClient:  httpClient,
		grpcClient:  grpcClient,
		grpcConn:    conn,
		httpBaseURL: httpBaseURL,
	}

	logger.Info("FakeSensorClient initialized successfully",
		zap.String("http_base_url", httpBaseURL),
		zap.String("grpc_address", grpcAddress))

	return client, nil
}

// Close closes the gRPC connection
func (c *FakeSensorClient) Close() error {
	c.logger.Info("Closing FakeSensorClient connections")
	if err := c.grpcConn.Close(); err != nil {
		c.logger.Error("Failed to close gRPC connection", zap.Error(err))
		return err
	}
	c.logger.Info("FakeSensorClient connections closed successfully")
	return nil
}

// CreateSensorHTTP creates a sensor via HTTP REST API
func (c *FakeSensorClient) CreateSensorHTTP(ctx context.Context, req HTTPSensorRequest) (*HTTPSensorResponse, error) {
	c.logger.Info("Creating sensor via HTTP REST API",
		zap.String("name", req.Name),
		zap.Float64("latitude", req.Location.Latitude),
		zap.Float64("longitude", req.Location.Longitude))

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.httpBaseURL+"/sensors", bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set(HeaderContentType, ContentTypeApplicationJSON)
	// Automatically inject tenancy context into HTTP headers
	c.injectTenancyIntoHTTPRequest(ctx, httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.logger.Warn("Failed to close HTTP response body", zap.Error(err))
		}
	}()

	if resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var sensorResp HTTPSensorResponse
	if err := json.NewDecoder(resp.Body).Decode(&sensorResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.Info("Sensor created successfully via HTTP",
		zap.String("uuid", sensorResp.UUID),
		zap.String("name", sensorResp.Name))

	return &sensorResp, nil
}

// GetSensorHTTP retrieves a sensor via HTTP REST API
func (c *FakeSensorClient) GetSensorHTTP(ctx context.Context, uuid string) (*HTTPSensorResponse, error) {
	c.logger.Info("Retrieving sensor via HTTP REST API", zap.String("uuid", uuid))

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, c.httpBaseURL+"/sensors/"+uuid, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	// Automatically inject tenancy context into HTTP headers
	c.injectTenancyIntoHTTPRequest(ctx, httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.logger.Warn("Failed to close HTTP response body", zap.Error(err))
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var sensorResp HTTPSensorResponse
	if err := json.NewDecoder(resp.Body).Decode(&sensorResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.Info("Sensor retrieved successfully via HTTP",
		zap.String("uuid", sensorResp.UUID),
		zap.String("name", sensorResp.Name))

	return &sensorResp, nil
}

// UpdateSensorHTTP updates a sensor via HTTP REST API
func (c *FakeSensorClient) UpdateSensorHTTP(ctx context.Context, uuid string, req HTTPSensorRequest) (*HTTPSensorResponse, error) {
	c.logger.Info("Updating sensor via HTTP REST API",
		zap.String("uuid", uuid),
		zap.String("name", req.Name))

	reqBody, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPut, c.httpBaseURL+"/sensors/"+uuid, bytes.NewBuffer(reqBody))
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}

	httpReq.Header.Set(HeaderContentType, ContentTypeApplicationJSON)
	// Automatically inject tenancy context into HTTP headers
	c.injectTenancyIntoHTTPRequest(ctx, httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.logger.Warn("Failed to close HTTP response body", zap.Error(err))
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var sensorResp HTTPSensorResponse
	if err := json.NewDecoder(resp.Body).Decode(&sensorResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.Info("Sensor updated successfully via HTTP",
		zap.String("uuid", sensorResp.UUID),
		zap.String("name", sensorResp.Name))

	return &sensorResp, nil
}

// CreateSensorGRPC creates a sensor via gRPC
func (c *FakeSensorClient) CreateSensorGRPC(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
	c.logger.Info("Creating sensor via gRPC",
		zap.String("name", req.Name),
		zap.Float64("latitude", req.Location.Latitude),
		zap.Float64("longitude", req.Location.Longitude))

	// Automatically inject tenancy context into gRPC metadata
	ctx = c.injectTenancyIntoGRPCContext(ctx)
	resp, err := c.grpcClient.CreateSensor(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gRPC CreateSensor failed: %w", err)
	}

	// Handle response with oneof result
	switch result := resp.Result.(type) {
	case *pb.CreateSensorResponse_Sensor:
		c.logger.Info("Sensor created successfully via gRPC",
			zap.String("id", result.Sensor.Id),
			zap.String("name", result.Sensor.Name))
	case *pb.CreateSensorResponse_Error:
		c.logger.Warn("Sensor creation returned error via gRPC",
			zap.String("error", result.Error.Errors[0].Message))
		return nil, fmt.Errorf("business logic error: %s", result.Error.Errors[0].Message)
	}

	return resp, nil
}

// GetSensorGRPC retrieves a sensor via gRPC
func (c *FakeSensorClient) GetSensorGRPC(ctx context.Context, req *pb.GetSensorRequest) (*pb.GetSensorResponse, error) {
	c.logger.Info("Retrieving sensor via gRPC", zap.String("id", req.Id))

	// Automatically inject tenancy context into gRPC metadata
	ctx = c.injectTenancyIntoGRPCContext(ctx)
	resp, err := c.grpcClient.GetSensor(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gRPC GetSensor failed: %w", err)
	}

	// Handle response with oneof result
	switch result := resp.Result.(type) {
	case *pb.GetSensorResponse_Sensor:
		c.logger.Info("Sensor retrieved successfully via gRPC",
			zap.String("id", result.Sensor.Id),
			zap.String("name", result.Sensor.Name))
	case *pb.GetSensorResponse_Error:
		c.logger.Warn("Sensor retrieval returned error via gRPC",
			zap.String("error", result.Error.Errors[0].Message))
		return nil, fmt.Errorf("business logic error: %s", result.Error.Errors[0].Message)
	}

	return resp, nil
}

// UpdateSensorGRPC updates a sensor via gRPC
func (c *FakeSensorClient) UpdateSensorGRPC(ctx context.Context, req *pb.UpdateSensorRequest) (*pb.UpdateSensorResponse, error) {
	c.logger.Info("Updating sensor via gRPC",
		zap.String("id", req.Id),
		zap.String("name", req.Name))

	// Automatically inject tenancy context into gRPC metadata
	ctx = c.injectTenancyIntoGRPCContext(ctx)
	resp, err := c.grpcClient.UpdateSensor(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gRPC UpdateSensor failed: %w", err)
	}

	// Handle response with oneof result
	switch result := resp.Result.(type) {
	case *pb.UpdateSensorResponse_Sensor:
		c.logger.Info("Sensor updated successfully via gRPC",
			zap.String("id", result.Sensor.Id),
			zap.String("name", result.Sensor.Name))
	case *pb.UpdateSensorResponse_Error:
		c.logger.Warn("Sensor update returned error via gRPC",
			zap.String("error", result.Error.Errors[0].Message))
		return nil, fmt.Errorf("business logic error: %s", result.Error.Errors[0].Message)
	}

	return resp, nil
}

// SearchSensorsGRPC performs spatial search via gRPC
func (c *FakeSensorClient) SearchSensorsGRPC(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error) {
	c.logger.Info("Searching sensors via gRPC")

	// Automatically inject tenancy context into gRPC metadata
	ctx = c.injectTenancyIntoGRPCContext(ctx)
	resp, err := c.grpcClient.SearchSensors(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("gRPC SearchSensors failed: %w", err)
	}

	// Handle response with oneof result
	switch result := resp.Result.(type) {
	case *pb.SearchSensorsResponse_Sensors:
		c.logger.Info("Sensor search completed via gRPC",
			zap.Int("result_count", len(result.Sensors.Sensors)))
	case *pb.SearchSensorsResponse_Error:
		c.logger.Warn("Sensor search returned error via gRPC",
			zap.String("error", result.Error.Errors[0].Message))
		return nil, fmt.Errorf("business logic error: %s", result.Error.Errors[0].Message)
	}

	return resp, nil
}

// GetNearestSensorHTTP finds the nearest sensor via HTTP REST API
func (c *FakeSensorClient) GetNearestSensorHTTP(ctx context.Context, lat, lng float64) (*HTTPSensorResponse, error) {
	c.logger.Info("Finding nearest sensor via HTTP REST API",
		zap.Float64("query_lat", lat),
		zap.Float64("query_lng", lng))

	url := fmt.Sprintf("%s/sensors/nearest?lat=%f&lng=%f", c.httpBaseURL, lat, lng)
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create HTTP request: %w", err)
	}
	// Automatically inject tenancy context into HTTP headers
	c.injectTenancyIntoHTTPRequest(ctx, httpReq)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("HTTP request failed: %w", err)
	}
	defer func() {
		if err := resp.Body.Close(); err != nil {
			c.logger.Warn("Failed to close HTTP response body", zap.Error(err))
		}
	}()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code %d: %s", resp.StatusCode, string(body))
	}

	var sensorResp HTTPSensorResponse
	if err := json.NewDecoder(resp.Body).Decode(&sensorResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.Info("Nearest sensor found via HTTP",
		zap.String("uuid", sensorResp.UUID),
		zap.String("name", sensorResp.Name))

	return &sensorResp, nil
}

// NewFakeSensorClientForTest creates a FakeSensorClient for E2E tests using the provided endpoints
// The client automatically handles tenancy context from the provided context
func NewFakeSensorClientForTest(endpoints *config.E2ETestEndpoints, t *testing.T, logger interface{}) (*FakeSensorClient, error) {
	// Handle different logger types (zap.Logger, log.Logger, or noopLogger)
	var zapLogger *zap.Logger

	switch l := logger.(type) {
	case *zap.Logger:
		zapLogger = l
	case interface {
		Log(level interface{}, keyvals ...interface{}) error
	}:
		// For noopLogger or other test loggers, create a minimal zap logger
		zapLogger = zap.NewNop()
	default:
		// Default to no-op logger for tests
		zapLogger = zap.NewNop()
	}

	httpUrl, grpcUrl := endpoints.GetEndpoints()
	return NewFakeSensorClient(zapLogger, httpUrl, grpcUrl)
}
