package pkg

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
	mutex         sync.RWMutex
	name          string
	location      *pb.Location
	tags          []string
	uuid          string
	registered    bool
	lastUpdate    time.Time
	updateHistory []StateUpdate
}

// NewFakeSensorState creates a new sensor state for testing
func NewFakeSensorState(name string, location *pb.Location, tags []string) *FakeSensorState {
	return &FakeSensorState{
		name:          name,
		location:      &pb.Location{Lat: location.Lat, Lng: location.Lng},
		tags:          append([]string{}, tags...),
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
func (s *FakeSensorState) GetLocation() *pb.Location {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	return &pb.Location{Lat: s.location.Lat, Lng: s.location.Lng}
}

// SetLocation updates the sensor location and records the change
func (s *FakeSensorState) SetLocation(newLocation *pb.Location) {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	
	oldLocation := &pb.Location{Lat: s.location.Lat, Lng: s.location.Lng}
	s.location = &pb.Location{Lat: newLocation.Lat, Lng: newLocation.Lng}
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