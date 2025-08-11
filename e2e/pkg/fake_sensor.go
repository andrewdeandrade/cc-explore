package pkg

import (
	"context"
	"fmt"
	"reflect"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	testfuzz "github.com/andrewdeandrade/gridtelemetry/test/fuzzing"
	"go.uber.org/zap"
)

// FakeSensor simulates a sensor device for end-to-end testing
type FakeSensor struct {
	logger *zap.Logger
	state  *FakeSensorState
	client *FakeSensorClient
}

// NewFakeSensor creates a new fake sensor for testing
func NewFakeSensor(logger *zap.Logger, name string, location *pb.Location, tags []string, client *FakeSensorClient) *FakeSensor {
	return &FakeSensor{
		logger: logger.With(zap.String("sensor", name)),
		state:  NewFakeSensorState(name, location, tags),
		client: client,
	}
}

// NewRandomFakeSensor creates a sensor with fuzzed data
func NewRandomFakeSensor(logger *zap.Logger, client *FakeSensorClient) *FakeSensor {
	name := testfuzz.FuzzSensorName()
	location := testfuzz.FuzzProtobufLocation()
	tags := testfuzz.FuzzTags()

	logger.Info("Created random fake sensor",
		zap.String("name", name),
		zap.Float64("lat", location.Lat),
		zap.Float64("lng", location.Lng),
		zap.Strings("tags", tags))

	return NewFakeSensor(logger, name, location, tags, client)
}

// SelfRegister simulates sensor self-registration via HTTP
func (s *FakeSensor) SelfRegister(ctx context.Context) error {
	s.logger.Info("Sensor attempting self-registration")

	req := HTTPSensorRequest{
		Name: s.state.GetName(),
		Location: HTTPLocation{
			Lat: s.state.GetLocation().Lat,
			Lng: s.state.GetLocation().Lng,
		},
		Tags: s.state.GetTags(),
		Meta: map[string]interface{}{
			"test_sensor": true,
			"created_by": "fake_sensor_framework",
		},
	}

	resp, err := s.client.CreateSensorHTTP(ctx, req)
	if err != nil {
		s.logger.Error("Self-registration failed", zap.Error(err))
		return fmt.Errorf("self-registration failed: %w", err)
	}

	// Update internal state with UUID from server
	s.state.SetUUID(resp.UUID)

	s.logger.Info("Sensor successfully self-registered",
		zap.String("uuid", resp.UUID),
		zap.String("server_name", resp.Name))

	return nil
}

// SelfRegisterGRPC simulates sensor self-registration via gRPC
func (s *FakeSensor) SelfRegisterGRPC(ctx context.Context) error {
	s.logger.Info("Sensor attempting self-registration via gRPC")

	req := &pb.CreateSensorRequest{
		Name:     s.state.GetName(),
		Location: s.state.GetLocation(),
		Tags:     s.state.GetTags(),
	}

	resp, err := s.client.CreateSensorGRPC(ctx, req)
	if err != nil {
		s.logger.Error("Self-registration failed via gRPC", zap.Error(err))
		return fmt.Errorf("gRPC self-registration failed: %w", err)
	}

	// Update internal state with UUID from server
	s.state.SetUUID(resp.Sensor.Uuid)

	s.logger.Info("Sensor successfully self-registered via gRPC",
		zap.String("uuid", resp.Sensor.Uuid),
		zap.String("server_name", resp.Sensor.Name))

	return nil
}

// UpdateName simulates updating sensor name
func (s *FakeSensor) UpdateName(ctx context.Context, newName string) error {
	if !s.state.IsRegistered() {
		return fmt.Errorf("sensor must be registered before updating")
	}

	s.logger.Info("Updating sensor name",
		zap.String("old_name", s.state.GetName()),
		zap.String("new_name", newName))

	req := HTTPSensorRequest{
		Name: newName,
		Location: HTTPLocation{
			Lat: s.state.GetLocation().Lat,
			Lng: s.state.GetLocation().Lng,
		},
		Tags: s.state.GetTags(),
	}

	resp, err := s.client.UpdateSensorHTTP(ctx, s.state.GetUUID(), req)
	if err != nil {
		s.logger.Error("Failed to update sensor name", zap.Error(err))
		return fmt.Errorf("failed to update sensor name: %w", err)
	}

	// Update local state
	s.state.SetName(newName)

	s.logger.Info("Sensor name updated successfully",
		zap.String("uuid", resp.UUID),
		zap.String("new_name", resp.Name))

	return nil
}

// UpdateLocation simulates updating sensor location
func (s *FakeSensor) UpdateLocation(ctx context.Context, newLocation *pb.Location) error {
	if !s.state.IsRegistered() {
		return fmt.Errorf("sensor must be registered before updating")
	}

	s.logger.Info("Updating sensor location",
		zap.Float64("old_lat", s.state.GetLocation().Lat),
		zap.Float64("old_lng", s.state.GetLocation().Lng),
		zap.Float64("new_lat", newLocation.Lat),
		zap.Float64("new_lng", newLocation.Lng))

	req := HTTPSensorRequest{
		Name: s.state.GetName(),
		Location: HTTPLocation{
			Lat: newLocation.Lat,
			Lng: newLocation.Lng,
		},
		Tags: s.state.GetTags(),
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

	req := HTTPSensorRequest{
		Name: s.state.GetName(),
		Location: HTTPLocation{
			Lat: s.state.GetLocation().Lat,
			Lng: s.state.GetLocation().Lng,
		},
		Tags: newTags,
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
	localState := s.state
	errors := []string{}

	if localState.GetName() != serverResp.Name {
		errors = append(errors, fmt.Sprintf("name mismatch: local='%s' server='%s'", localState.GetName(), serverResp.Name))
	}

	localLoc := localState.GetLocation()
	if localLoc.Lat != serverResp.Location.Lat || localLoc.Lng != serverResp.Location.Lng {
		errors = append(errors, fmt.Sprintf("location mismatch: local=(%f,%f) server=(%f,%f)",
			localLoc.Lat, localLoc.Lng, serverResp.Location.Lat, serverResp.Location.Lng))
	}

	if !reflect.DeepEqual(localState.GetTags(), serverResp.Tags) {
		errors = append(errors, fmt.Sprintf("tags mismatch: local=%v server=%v", localState.GetTags(), serverResp.Tags))
	}

	if len(errors) > 0 {
		s.logger.Error("Data verification failed", zap.Strings("errors", errors))
		return fmt.Errorf("data verification failed: %v", errors)
	}

	s.logger.Info("Sensor data verification successful")
	return nil
}

// GetState returns a copy of the internal state for testing
func (s *FakeSensor) GetState() *FakeSensorState {
	return s.state
}

// SimulateRealisticBehavior performs a sequence of realistic sensor operations
func (s *FakeSensor) SimulateRealisticBehavior(ctx context.Context) error {
	s.logger.Info("Starting realistic sensor behavior simulation")

	// Step 1: Self-register
	if err := s.SelfRegister(ctx); err != nil {
		return fmt.Errorf("registration failed: %w", err)
	}

	// Step 2: Wait a bit (simulating real-world delay)
	time.Sleep(100 * time.Millisecond)

	// Step 3: Update name to a new animal name
	newName := testfuzz.FuzzSensorName()
	if err := s.UpdateName(ctx, newName); err != nil {
		return fmt.Errorf("name update failed: %w", err)
	}

	// Step 4: Move to a new location
	newLocation := testfuzz.FuzzProtobufLocation()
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