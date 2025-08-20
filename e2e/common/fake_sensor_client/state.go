package fake_sensor_client

import (
	"sync"
	"time"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

// StateUpdate records changes to sensor state for testing validation
type StateUpdate struct {
	Timestamp time.Time
	Field     string
	OldValue  interface{}
	NewValue  interface{}
}

// FakeSensorState maintains internal state for test assertions
type FakeSensorState struct {
	mutex              sync.RWMutex
	name               string
	location           *pb.Coordinates
	tags               []string
	uuid               string
	version            int64 // Track version for optimistic locking
	registered         bool
	registrationMethod string // "http", "grpc", or ""
	lastUpdate         time.Time
	updateHistory      []StateUpdate
}

// NewFakeSensorState creates a new sensor state for testing
func NewFakeSensorState(name string, location *pb.Coordinates, tags []string) *FakeSensorState {
	return &FakeSensorState{
		name:          name,
		location:      &pb.Coordinates{Latitude: location.Latitude, Longitude: location.Longitude, Altitude: location.Altitude},
		tags:          append([]string{}, tags...),
		version:       0, // Start with version 0, will be set by server after registration
		registered:    false,
		lastUpdate:    time.Now(),
		updateHistory: []StateUpdate{},
	}
}

// GetName returns the sensor name thread-safely
func (s *FakeSensorState) GetName() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.name
}

// SetName updates the sensor name and records the change
func (s *FakeSensorState) SetName(newName string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	oldName := s.name
	s.name = newName
	s.lastUpdate = time.Now()

	s.updateHistory = append(s.updateHistory, StateUpdate{
		Timestamp: s.lastUpdate,
		Field:     "name",
		OldValue:  oldName,
		NewValue:  newName,
	})
}

// GetLocation returns a copy of the sensor location thread-safely
func (s *FakeSensorState) GetLocation() *pb.Coordinates {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return &pb.Coordinates{Latitude: s.location.Latitude, Longitude: s.location.Longitude, Altitude: s.location.Altitude}
}

// SetLocation updates the sensor location and records the change
func (s *FakeSensorState) SetLocation(newLocation *pb.Coordinates) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	oldLocation := &pb.Coordinates{Latitude: s.location.Latitude, Longitude: s.location.Longitude, Altitude: s.location.Altitude}
	s.location = &pb.Coordinates{Latitude: newLocation.Latitude, Longitude: newLocation.Longitude, Altitude: newLocation.Altitude}
	s.lastUpdate = time.Now()

	s.updateHistory = append(s.updateHistory, StateUpdate{
		Timestamp: s.lastUpdate,
		Field:     "location",
		OldValue:  oldLocation,
		NewValue:  newLocation,
	})
}

// GetTags returns a copy of the sensor tags thread-safely
func (s *FakeSensorState) GetTags() []string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return append([]string{}, s.tags...)
}

// SetTags updates the sensor tags and records the change
func (s *FakeSensorState) SetTags(newTags []string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	oldTags := append([]string{}, s.tags...)
	s.tags = append([]string{}, newTags...)
	s.lastUpdate = time.Now()

	s.updateHistory = append(s.updateHistory, StateUpdate{
		Timestamp: s.lastUpdate,
		Field:     "tags",
		OldValue:  oldTags,
		NewValue:  newTags,
	})
}

// GetUUID returns the sensor UUID thread-safely
func (s *FakeSensorState) GetUUID() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.uuid
}

// SetUUID sets the sensor UUID after successful registration
func (s *FakeSensorState) SetUUID(uuid string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.uuid = uuid
	s.registered = true
}

// SetRegistrationMethod sets the method used for registration (http/grpc)
func (s *FakeSensorState) SetRegistrationMethod(method string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.registrationMethod = method
}

// GetRegistrationMethod returns the method used for registration
func (s *FakeSensorState) GetRegistrationMethod() string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.registrationMethod
}

// IsRegistered returns whether the sensor has been registered
func (s *FakeSensorState) IsRegistered() bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.registered
}

// GetLastUpdate returns when the sensor was last updated
func (s *FakeSensorState) GetLastUpdate() time.Time {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.lastUpdate
}

// GetUpdateHistory returns all state changes for testing validation
func (s *FakeSensorState) GetUpdateHistory() []StateUpdate {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return append([]StateUpdate{}, s.updateHistory...)
}

// GetVersion returns the current version for optimistic locking
func (s *FakeSensorState) GetVersion() int64 {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return s.version
}

// SetVersion updates the version after successful server operations
func (s *FakeSensorState) SetVersion(version int64) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	s.version = version
}
