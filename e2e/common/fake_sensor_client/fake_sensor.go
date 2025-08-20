package fake_sensor_client

import (
	"context"
	"fmt"
	"reflect"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	testfuzz "github.com/andrewdeandrade/gridtelemetry/internal/testutil/fuzzing"
	"go.uber.org/zap"
)

// SensorClient defines the interface that both FakeSensorClient and TenancyAwareFakeSensorClient implement
type SensorClient interface {
	CreateSensorHTTP(ctx context.Context, req HTTPSensorRequest) (*HTTPSensorResponse, error)
	GetSensorHTTP(ctx context.Context, uuid string) (*HTTPSensorResponse, error)
	UpdateSensorHTTP(ctx context.Context, uuid string, req HTTPSensorRequest) (*HTTPSensorResponse, error)
	CreateSensorGRPC(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error)
	GetSensorGRPC(ctx context.Context, req *pb.GetSensorRequest) (*pb.GetSensorResponse, error)
	UpdateSensorGRPC(ctx context.Context, req *pb.UpdateSensorRequest) (*pb.UpdateSensorResponse, error)
	SearchSensorsGRPC(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error)
	GetNearestSensorHTTP(ctx context.Context, lat, lng float64) (*HTTPSensorResponse, error)
	Close() error
}

// FakeSensor simulates a sensor device for end-to-end testing
type FakeSensor struct {
	logger *zap.Logger
	state  *FakeSensorState
	client SensorClient
}

// NewFakeSensor creates a new fake sensor for testing
func NewFakeSensor(logger *zap.Logger, name string, location *pb.Coordinates, tags []string, client SensorClient) *FakeSensor {
	return &FakeSensor{
		logger: logger.With(zap.String("sensor", name)),
		state:  NewFakeSensorState(name, location, tags),
		client: client,
	}
}

// NewRandomFakeSensor creates a sensor with fuzzed data
func NewRandomFakeSensor(logger *zap.Logger, client SensorClient) *FakeSensor {
	name := testfuzz.FuzzSensorName()
	location := testfuzz.FuzzProtobufCoordinates()
	tags := testfuzz.FuzzTags()

	logger.Info("Created random fake sensor",
		zap.String("name", name),
		zap.Float64("latitude", location.Latitude),
		zap.Float64("longitude", location.Longitude),
		zap.Strings("tags", tags))

	return NewFakeSensor(logger, name, location, tags, client)
}

// SelfRegister simulates sensor self-registration via HTTP
func (s *FakeSensor) SelfRegister(ctx context.Context) error {
	s.logger.Info("Sensor attempting self-registration")

	req := HTTPSensorRequest{
		Name:        s.state.GetName(),
		Description: "Test sensor created by e2e test framework",
		Type:        "GPS_TRACKER", // Default sensor type for e2e tests
		Location: HTTPLocation{
			Latitude:  s.state.GetLocation().Latitude,
			Longitude: s.state.GetLocation().Longitude,
			Altitude:  0.0,
		},
		OwnerID: "test-owner-e2e", // Test owner ID
		Metadata: map[string]string{
			"test_sensor": "true",
			"created_by":  "fake_sensor_framework",
			"environment": "e2e",
		},
		Tags: s.state.GetTags(),
		Meta: map[string]interface{}{
			"test_sensor": true,
			"created_by":  "fake_sensor_framework",
		},
	}

	resp, err := s.client.CreateSensorHTTP(ctx, req)
	if err != nil {
		s.logger.Error("Self-registration failed", zap.Error(err))
		return fmt.Errorf("self-registration failed: %w", err)
	}

	// Update internal state with UUID from server
	s.state.SetUUID(resp.UUID)
	s.state.SetRegistrationMethod("http")
	s.state.SetVersion(resp.Version) // Set initial version from server response

	s.logger.Info("Sensor successfully self-registered",
		zap.String("uuid", resp.UUID),
		zap.String("server_name", resp.Name),
		zap.Int64("version", resp.Version))

	return nil
}

// SelfRegisterGRPC simulates sensor self-registration via gRPC
func (s *FakeSensor) SelfRegisterGRPC(ctx context.Context) error {
	s.logger.Info("Sensor attempting self-registration via gRPC")

	req := &pb.CreateSensorRequest{
		Name:        s.state.GetName(),
		Description: "Test sensor from E2E testing",
		Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
		Location:    s.state.GetLocation(),
		OwnerId:     "e2e-test-owner",
		Metadata:    map[string]string{"test": "e2e", "generated": "fake_sensor"},
	}

	resp, err := s.client.CreateSensorGRPC(ctx, req)
	if err != nil {
		s.logger.Error("Self-registration failed via gRPC", zap.Error(err))
		return fmt.Errorf("gRPC self-registration failed: %w", err)
	}

	// Handle response with oneof result
	switch result := resp.Result.(type) {
	case *pb.CreateSensorResponse_Sensor:
		// Update internal state with ID from server
		s.state.SetUUID(result.Sensor.Id)
		s.state.SetRegistrationMethod("grpc")
		s.logger.Info("Sensor successfully self-registered via gRPC",
			zap.String("id", result.Sensor.Id),
			zap.String("server_name", result.Sensor.Name))
	case *pb.CreateSensorResponse_Error:
		if len(result.Error.Errors) > 0 {
			return fmt.Errorf("server returned error: %s", result.Error.Errors[0].Message)
		}
		return fmt.Errorf("server returned unknown error")
	default:
		return fmt.Errorf("unexpected response type")
	}

	return nil
}

// UpdateName simulates updating sensor name with proper version synchronization
//
//nolint:gocognit // Acceptable complexity for E2E test client logic
func (s *FakeSensor) UpdateName(ctx context.Context, newName string) error {
	if !s.state.IsRegistered() {
		return fmt.Errorf("sensor must be registered before updating")
	}

	s.logger.Info("Updating sensor name",
		zap.String("old_name", s.state.GetName()),
		zap.String("new_name", newName))

	// Use local version first, fallback to server if needed
	currentVersion := s.state.GetVersion()
	var serverVersion int64

	// If we don't have a version or suspect it might be stale, get from server
	if currentVersion <= 0 {
		currentSensor, err := s.client.GetSensorHTTP(ctx, s.state.GetUUID())
		if err != nil {
			s.logger.Error("Failed to get current sensor for version", zap.Error(err))
			return fmt.Errorf("failed to get current sensor version: %w", err)
		}
		serverVersion = currentSensor.Version
		s.state.SetVersion(serverVersion) // Update local version
	} else {
		serverVersion = currentVersion
	}

	req := HTTPSensorRequest{
		Name: newName,
		Location: HTTPLocation{
			Latitude:  s.state.GetLocation().Latitude,
			Longitude: s.state.GetLocation().Longitude,
		},
		Tags:    s.state.GetTags(),
		Version: serverVersion, // Use the version we determined
	}

	resp, err := s.client.UpdateSensorHTTP(ctx, s.state.GetUUID(), req)
	if err != nil {
		s.logger.Error("Failed to update sensor name", zap.Error(err))

		// If we got a concurrent modification error, refresh our version and don't retry
		// Let the caller handle retry logic if needed
		if ctx.Err() == nil { // Only refresh if context hasn't been canceled
			if freshSensor, refreshErr := s.client.GetSensorHTTP(ctx, s.state.GetUUID()); refreshErr == nil {
				s.state.SetVersion(freshSensor.Version)
				s.logger.Info("Refreshed sensor version after conflict", zap.Int64("new_version", freshSensor.Version))
			}
		}

		return fmt.Errorf("failed to update sensor name: %w", err)
	}

	// Update local state with new data
	s.state.SetName(newName)
	s.state.SetVersion(resp.Version) // Update version from successful response

	s.logger.Info("Sensor name updated successfully",
		zap.String("uuid", resp.UUID),
		zap.String("new_name", resp.Name),
		zap.Int64("new_version", resp.Version))

	return nil
}

// UpdateLocation simulates updating sensor location
func (s *FakeSensor) UpdateLocation(ctx context.Context, newLocation *pb.Coordinates) error {
	if !s.state.IsRegistered() {
		return fmt.Errorf("sensor must be registered before updating")
	}

	s.logger.Info("Updating sensor location",
		zap.Float64("old_latitude", s.state.GetLocation().Latitude),
		zap.Float64("old_longitude", s.state.GetLocation().Longitude),
		zap.Float64("new_latitude", newLocation.Latitude),
		zap.Float64("new_longitude", newLocation.Longitude))

	// Get current sensor data to retrieve version for optimistic locking
	currentSensor, err := s.client.GetSensorHTTP(ctx, s.state.GetUUID())
	if err != nil {
		s.logger.Error("Failed to get current sensor for version", zap.Error(err))
		return fmt.Errorf("failed to get current sensor version: %w", err)
	}

	req := HTTPSensorRequest{
		Name: s.state.GetName(),
		Location: HTTPLocation{
			Latitude:  newLocation.Latitude,
			Longitude: newLocation.Longitude,
		},
		Tags:    s.state.GetTags(),
		Version: currentSensor.Version, // Required for optimistic locking
	}

	resp, err := s.client.UpdateSensorHTTP(ctx, s.state.GetUUID(), req)
	if err != nil {
		s.logger.Error("Failed to update sensor location", zap.Error(err))
		return fmt.Errorf("failed to update sensor location: %w", err)
	}

	// Update local state
	s.state.SetLocation(newLocation)

	s.logger.Info("Sensor location updated successfully",
		zap.String("uuid", resp.UUID),
		zap.Float64("new_lat", resp.Location.Lat),
		zap.Float64("new_lng", resp.Location.Lng))

	return nil
}

// UpdateTags simulates updating sensor tags
func (s *FakeSensor) UpdateTags(ctx context.Context, newTags []string) error {
	if !s.state.IsRegistered() {
		return fmt.Errorf("sensor must be registered before updating")
	}

	s.logger.Info("Updating sensor tags",
		zap.Strings("old_tags", s.state.GetTags()),
		zap.Strings("new_tags", newTags))

	// Get current sensor data to retrieve version for optimistic locking
	currentSensor, err := s.client.GetSensorHTTP(ctx, s.state.GetUUID())
	if err != nil {
		s.logger.Error("Failed to get current sensor for version", zap.Error(err))
		return fmt.Errorf("failed to get current sensor version: %w", err)
	}

	req := HTTPSensorRequest{
		Name: s.state.GetName(),
		Location: HTTPLocation{
			Latitude:  s.state.GetLocation().Latitude,
			Longitude: s.state.GetLocation().Longitude,
		},
		Tags:    newTags,
		Version: currentSensor.Version, // Required for optimistic locking
	}

	resp, err := s.client.UpdateSensorHTTP(ctx, s.state.GetUUID(), req)
	if err != nil {
		s.logger.Error("Failed to update sensor tags", zap.Error(err))
		return fmt.Errorf("failed to update sensor tags: %w", err)
	}

	// Update local state
	s.state.SetTags(newTags)

	s.logger.Info("Sensor tags updated successfully",
		zap.String("uuid", resp.UUID),
		zap.Strings("new_tags", resp.Tags))

	return nil
}

// VerifyData validates that the server-side data matches local state
func (s *FakeSensor) VerifyData(ctx context.Context) error {
	if !s.state.IsRegistered() {
		return fmt.Errorf("sensor must be registered before verification")
	}

	s.logger.Info("Verifying sensor data consistency")

	// Get current server state
	serverResp, err := s.client.GetSensorHTTP(ctx, s.state.GetUUID())
	if err != nil {
		return fmt.Errorf("failed to retrieve server data: %w", err)
	}

	// Compare local state with server state
	errors := s.validateSensorData(serverResp)

	if len(errors) > 0 {
		s.logger.Error("Data verification failed", zap.Strings("errors", errors))
		return fmt.Errorf("data verification failed: %v", errors)
	}

	s.logger.Info("Sensor data verification successful")
	return nil
}

// validateSensorData compares local sensor state with server response
func (s *FakeSensor) validateSensorData(serverResp *HTTPSensorResponse) []string {
	localState := s.state
	var errors []string

	// Validate name
	if localState.GetName() != serverResp.Name {
		errors = append(errors, fmt.Sprintf("name mismatch: local='%s' server='%s'", localState.GetName(), serverResp.Name))
	}

	// Validate location
	errors = append(errors, s.validateLocation(localState, serverResp)...)

	// Validate tags (protocol-aware)
	errors = append(errors, s.validateTags(localState, serverResp)...)

	return errors
}

// validateLocation checks if sensor location matches between local and server state
func (s *FakeSensor) validateLocation(localState *FakeSensorState, serverResp *HTTPSensorResponse) []string {
	localLoc := localState.GetLocation()
	if localLoc.Latitude != serverResp.Location.Lat || localLoc.Longitude != serverResp.Location.Lng {
		return []string{fmt.Sprintf("location mismatch: local=(%f,%f) server=(%f,%f)",
			localLoc.Latitude, localLoc.Longitude, serverResp.Location.Lat, serverResp.Location.Lng)}
	}
	return nil
}

// validateTags checks if sensor tags match between local and server state (protocol-aware)
func (s *FakeSensor) validateTags(localState *FakeSensorState, serverResp *HTTPSensorResponse) []string {
	// Only verify tags if sensor was registered via HTTP (gRPC ignores tags by design)
	if localState.GetRegistrationMethod() == "http" {
		if !reflect.DeepEqual(localState.GetTags(), serverResp.Tags) {
			return []string{fmt.Sprintf("tags mismatch: local=%v server=%v", localState.GetTags(), serverResp.Tags)}
		}
	} else if localState.GetRegistrationMethod() == "grpc" {
		// For gRPC registrations, we expect server to have no tags (they are ignored)
		if len(serverResp.Tags) != 0 {
			return []string{fmt.Sprintf("gRPC registration should ignore tags but server returned: %v", serverResp.Tags)}
		}
	}
	return nil
}

// GetState returns a copy of the internal state for testing
func (s *FakeSensor) GetState() *FakeSensorState {
	return s.state
}

// SimulateRealisticBehavior performs a sequence of realistic sensor operations
func (s *FakeSensor) SimulateRealisticBehavior(ctx context.Context) error {
	s.logger.Info("Starting realistic sensor behavior simulation")

	// Step 1: Self-register only if not already registered
	if !s.state.IsRegistered() {
		if err := s.SelfRegister(ctx); err != nil {
			return fmt.Errorf("registration failed: %w", err)
		}
	} else {
		s.logger.Info("Sensor already registered, skipping self-registration",
			zap.String("uuid", s.state.GetUUID()))
	}

	// Step 2: Wait a bit (simulating real-world delay)
	time.Sleep(100 * time.Millisecond)

	// Step 3: Update name to a new animal name
	newName := testfuzz.FuzzSensorName()
	if err := s.UpdateName(ctx, newName); err != nil {
		return fmt.Errorf("name update failed: %w", err)
	}

	// Step 4: Move to a new location
	newLocation := testfuzz.FuzzProtobufCoordinates()
	if err := s.UpdateLocation(ctx, newLocation); err != nil {
		return fmt.Errorf("location update failed: %w", err)
	}

	// Step 5: Update tags
	newTags := testfuzz.FuzzTags()
	if err := s.UpdateTags(ctx, newTags); err != nil {
		return fmt.Errorf("tags update failed: %w", err)
	}

	// Step 6: Verify all data is consistent
	if err := s.VerifyData(ctx); err != nil {
		return fmt.Errorf("data verification failed: %w", err)
	}

	s.logger.Info("Realistic sensor behavior simulation completed successfully")
	return nil
}

// Delete removes the sensor from the server (cleanup for tests)
func (s *FakeSensor) Delete(ctx context.Context) error {
	if !s.state.IsRegistered() {
		return fmt.Errorf("sensor must be registered before deletion")
	}

	s.logger.Info("Deleting sensor", zap.String("uuid", s.state.GetUUID()))

	// Note: This would require implementing DELETE endpoint in the service
	// For now, we'll just log the attempt
	s.logger.Info("Sensor deletion requested (DELETE endpoint not yet implemented)")

	return nil
}
