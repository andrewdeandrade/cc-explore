package biz

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// noopLogger is a no-operation logger for tests
type noopLogger struct{}

func (n *noopLogger) Log(level log.Level, keyvals ...interface{}) error {
	return nil
}

// Test fuzzing helpers - moved inline to avoid import cycles

// AnimalNames provides a list of animal names for sensor naming
var AnimalNames = []string{
	"Elephant", "Tiger", "Penguin", "Dolphin", "Eagle",
	"Wolf", "Kangaroo", "Panda", "Giraffe", "Octopus",
	"Falcon", "Whale", "Fox", "Bear", "Cheetah",
}

// InvalidSensorNameType represents different types of invalid names
type InvalidSensorNameType int

const (
	InvalidSensorNameEmpty InvalidSensorNameType = iota
	InvalidSensorNameTooLong
	InvalidSensorNameWhitespace
)

// InvalidCoordinatesType represents different types of invalid coordinates
type InvalidCoordinatesType int

const (
	InvalidCoordinatesLatitudeTooHigh InvalidCoordinatesType = iota
	InvalidCoordinatesLatitudeTooLow
	InvalidCoordinatesLongitudeTooHigh
	InvalidCoordinatesLongitudeTooLow
	InvalidCoordinatesNil
)

// InvalidSensorTypeType represents different types of invalid sensor types
type InvalidSensorTypeType int

const (
	InvalidSensorTypeUnspecified InvalidSensorTypeType = iota
)

// generateValidSensorName generates a valid random sensor name
func generateValidSensorName() string {
	animal := AnimalNames[rand.Intn(len(AnimalNames))]
	suffix := rand.Intn(1000)
	return fmt.Sprintf("%s-%d", animal, suffix)
}

// generateInvalidSensorName generates an invalid sensor name based on type
func generateInvalidSensorName(invalidType InvalidSensorNameType) string {
	switch invalidType {
	case InvalidSensorNameEmpty:
		return ""
	case InvalidSensorNameTooLong:
		return strings.Repeat("x", 101) // Max is 100 characters
	case InvalidSensorNameWhitespace:
		return "   "
	default:
		return ""
	}
}

// generateValidDescription generates a valid sensor description
func generateValidDescription() string {
	descriptions := []string{
		"GPS tracking sensor for fleet management",
		"Weather monitoring station for agricultural use",
		"Vehicle tracker with real-time location updates",
	}
	return descriptions[rand.Intn(len(descriptions))]
}

// generateValidSensorType generates a valid random sensor type
func generateValidSensorType() SensorType {
	types := []SensorType{
		SensorTypeGPSTracker,
		SensorTypeWeatherStation,
		SensorTypeVehicleTracker,
		SensorTypeIOTDevice,
	}
	return types[rand.Intn(len(types))]
}

// generateInvalidSensorType generates an invalid sensor type based on type
func generateInvalidSensorType(invalidType InvalidSensorTypeType) SensorType {
	switch invalidType {
	case InvalidSensorTypeUnspecified:
		return SensorTypeUnspecified
	default:
		return SensorTypeUnspecified
	}
}

// generateValidCoordinates generates valid random GPS coordinates
func generateValidCoordinates() *Coordinates {
	return &Coordinates{
		Latitude:  -90.0 + rand.Float64()*180.0,   // -90 to 90
		Longitude: -180.0 + rand.Float64()*360.0,  // -180 to 180
		Altitude:  rand.Float64() * 1000.0,        // 0 to 1000m
	}
}

// generateInvalidCoordinates generates invalid coordinates based on type
func generateInvalidCoordinates(invalidType InvalidCoordinatesType) *Coordinates {
	switch invalidType {
	case InvalidCoordinatesLatitudeTooHigh:
		return &Coordinates{Latitude: 90.1, Longitude: 0.0, Altitude: 0.0}
	case InvalidCoordinatesLatitudeTooLow:
		return &Coordinates{Latitude: -90.1, Longitude: 0.0, Altitude: 0.0}
	case InvalidCoordinatesLongitudeTooHigh:
		return &Coordinates{Latitude: 0.0, Longitude: 180.1, Altitude: 0.0}
	case InvalidCoordinatesLongitudeTooLow:
		return &Coordinates{Latitude: 0.0, Longitude: -180.1, Altitude: 0.0}
	case InvalidCoordinatesNil:
		return nil
	default:
		return nil
	}
}

// generateValidOwnerID generates a valid owner ID
func generateValidOwnerID() string {
	prefixes := []string{"user", "org", "team", "project"}
	prefix := prefixes[rand.Intn(len(prefixes))]
	suffix := rand.Intn(10000)
	return fmt.Sprintf("%s-%d", prefix, suffix)
}

// generateValidMetadata generates valid metadata map
func generateValidMetadata() map[string]string {
	return map[string]string{
		"region":      "us-west",
		"environment": "test",
	}
}

// generateValidSensorID generates a valid UUIDv4 sensor ID
func generateValidSensorID() string {
	return uuid.New().String()
}

// generateValidSensor generates a complete valid sensor with all fields
func generateValidSensor() *Sensor {
	now := time.Now()
	return &Sensor{
		ID:              generateValidSensorID(),
		Name:            generateValidSensorName(),
		Description:     generateValidDescription(),
		Type:            generateValidSensorType(),
		Status:          SensorStatusActive,
		Location:        generateValidCoordinates(),
		CreatedAt:       now,
		UpdatedAt:       now,
		LastSeen:        now,
		Metadata:        generateValidMetadata(),
		BatteryLevel:    75.0,
		FirmwareVersion: "1.0.0",
		OwnerID:         generateValidOwnerID(),
	}
}

// generateValidBoundingBox generates a valid bounding box
func generateValidBoundingBox() *BoundingBox {
	return &BoundingBox{
		Southwest: &Coordinates{Latitude: 37.7749, Longitude: -122.4194},
		Northeast: &Coordinates{Latitude: 37.7849, Longitude: -122.4094},
	}
}

// generateValidRadiusSearch generates a valid radius search
func generateValidRadiusSearch() *RadiusSearch {
	return &RadiusSearch{
		Center:       generateValidCoordinates(),
		RadiusMeters: 1000.0,
	}
}

// generateValidPolygonSearch generates a valid polygon search
func generateValidPolygonSearch() *PolygonSearch {
	return &PolygonSearch{
		Vertices: []*Coordinates{
			{Latitude: 37.7749, Longitude: -122.4194},
			{Latitude: 37.7849, Longitude: -122.4194},
			{Latitude: 37.7849, Longitude: -122.4094},
			{Latitude: 37.7749, Longitude: -122.4094},
		},
	}
}

// Initialize random seed
func init() {
	rand.Seed(time.Now().UnixNano())
}

// MockSensorRepo is a mock implementation of SensorRepo for testing
type MockSensorRepo struct {
	mock.Mock
}

func (m *MockSensorRepo) CreateSensor(ctx context.Context, sensor *Sensor) (*Sensor, error) {
	args := m.Called(ctx, sensor)
	return args.Get(0).(*Sensor), args.Error(1)
}

func (m *MockSensorRepo) GetSensor(ctx context.Context, id string) (*Sensor, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Sensor), args.Error(1)
}

func (m *MockSensorRepo) UpdateSensor(ctx context.Context, updates *SensorUpdates) (*Sensor, error) {
	args := m.Called(ctx, updates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*Sensor), args.Error(1)
}

func (m *MockSensorRepo) DeleteSensor(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSensorRepo) ListSensors(ctx context.Context, filters *SensorFilters) (*SensorListResult, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SensorListResult), args.Error(1)
}

func (m *MockSensorRepo) SearchSensors(ctx context.Context, query *SpatialQuery, filters *SensorFilters) (*SensorListResult, error) {
	args := m.Called(ctx, query, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*SensorListResult), args.Error(1)
}

func TestSensorUsecase_CreateSensor(t *testing.T) {
	tests := []struct {
		name        string
		input       *Sensor
		setupMock   func(*MockSensorRepo)
		expectedErr error
	}{
		{
			name: "successful creation with valid data",
			input: &Sensor{
				Name:        generateValidSensorName(),
				Description: generateValidDescription(),
				Type:        generateValidSensorType(),
				Location:    generateValidCoordinates(),
				OwnerID:     generateValidOwnerID(),
				Metadata:    generateValidMetadata(),
			},
			setupMock: func(repo *MockSensorRepo) {
				repo.On("CreateSensor", mock.Anything, mock.AnythingOfType("*biz.Sensor")).
					Return(generateValidSensor(), nil)
			},
			expectedErr: nil,
		},
		{
			name: "validation error - empty name",
			input: &Sensor{
				Name:        generateInvalidSensorName(InvalidSensorNameEmpty),
				Description: generateValidDescription(),
				Type:        generateValidSensorType(),
				Location:    generateValidCoordinates(),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed as validation should fail before repo call
			},
			expectedErr: NewValidationError("name is required"),
		},
		{
			name: "validation error - name too long",
			input: &Sensor{
				Name:        generateInvalidSensorName(InvalidSensorNameTooLong),
				Description: generateValidDescription(),
				Type:        generateValidSensorType(),
				Location:    generateValidCoordinates(),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("name must be 100 characters or less"),
		},
		{
			name: "validation error - unspecified type",
			input: &Sensor{
				Name:        generateValidSensorName(),
				Description: generateValidDescription(),
				Type:        generateInvalidSensorType(InvalidSensorTypeUnspecified),
				Location:    generateValidCoordinates(),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("type is required"),
		},
		{
			name: "validation error - nil location",
			input: &Sensor{
				Name:        generateValidSensorName(),
				Description: generateValidDescription(),
				Type:        generateValidSensorType(),
				Location:    generateInvalidCoordinates(InvalidCoordinatesNil),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("location is required"),
		},
		{
			name: "validation error - latitude too high",
			input: &Sensor{
				Name:        generateValidSensorName(),
				Description: generateValidDescription(),
				Type:        generateValidSensorType(),
				Location:    generateInvalidCoordinates(InvalidCoordinatesLatitudeTooHigh),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("latitude must be between -90.0 and 90.0"),
		},
		{
			name: "validation error - empty owner_id",
			input: &Sensor{
				Name:        generateValidSensorName(),
				Description: generateValidDescription(),
				Type:        generateValidSensorType(),
				Location:    generateValidCoordinates(),
				OwnerID:     "",
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("owner_id is required"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockSensorRepo{}
			tt.setupMock(repo)
			
			uc := NewSensorUsecase(repo, &noopLogger{})
			
			result, err := uc.CreateSensor(context.Background(), tt.input)
			
			assert.Equal(t, tt.expectedErr, err)
			if tt.expectedErr == nil {
				assert.NotNil(t, result)
				assert.NotZero(t, result.CreatedAt)
				assert.NotZero(t, result.UpdatedAt)
				assert.NotZero(t, result.LastSeen)
				assert.Equal(t, SensorStatusActive, result.Status)
			} else {
				assert.Nil(t, result)
			}
			
			repo.AssertExpectations(t)
		})
	}
}

func TestSensorUsecase_GetSensor(t *testing.T) {
	tests := []struct {
		name        string
		sensorID    string
		setupMock   func(*MockSensorRepo)
		expectedErr error
	}{
		{
			name:     "successful retrieval",
			sensorID: generateValidSensorID(),
			setupMock: func(repo *MockSensorRepo) {
				repo.On("GetSensor", mock.Anything, mock.AnythingOfType("string")).
					Return(generateValidSensor(), nil)
			},
			expectedErr: nil,
		},
		{
			name:     "validation error - empty id",
			sensorID: "",
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("id is required"),
		},
		{
			name:     "sensor not found",
			sensorID: generateValidSensorID(),
			setupMock: func(repo *MockSensorRepo) {
				repo.On("GetSensor", mock.Anything, mock.AnythingOfType("string")).
					Return((*Sensor)(nil), ErrSensorNotFound)
			},
			expectedErr: ErrSensorNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockSensorRepo{}
			tt.setupMock(repo)
			
			uc := NewSensorUsecase(repo, &noopLogger{})
			
			result, err := uc.GetSensor(context.Background(), tt.sensorID)
			
			assert.Equal(t, tt.expectedErr, err)
			if tt.expectedErr == nil {
				assert.NotNil(t, result)
			} else {
				assert.Nil(t, result)
			}
			
			repo.AssertExpectations(t)
		})
	}
}

func TestSensorUsecase_UpdateSensor(t *testing.T) {
	tests := []struct {
		name        string
		updates     *SensorUpdates
		setupMock   func(*MockSensorRepo)
		expectedErr error
	}{
		{
			name: "successful update with valid location",
			updates: &SensorUpdates{
				ID:       generateValidSensorID(),
				Location: generateValidCoordinates(),
			},
			setupMock: func(repo *MockSensorRepo) {
				repo.On("UpdateSensor", mock.Anything, mock.AnythingOfType("*biz.SensorUpdates")).
					Return(generateValidSensor(), nil)
			},
			expectedErr: nil,
		},
		{
			name: "validation error - empty id",
			updates: &SensorUpdates{
				ID:       "",
				Location: generateValidCoordinates(),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("id is required"),
		},
		{
			name: "validation error - invalid location latitude",
			updates: &SensorUpdates{
				ID:       generateValidSensorID(),
				Location: generateInvalidCoordinates(InvalidCoordinatesLatitudeTooHigh),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("latitude must be between -90.0 and 90.0"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockSensorRepo{}
			tt.setupMock(repo)
			
			uc := NewSensorUsecase(repo, &noopLogger{})
			
			result, err := uc.UpdateSensor(context.Background(), tt.updates)
			
			assert.Equal(t, tt.expectedErr, err)
			if tt.expectedErr == nil {
				assert.NotNil(t, result)
			} else {
				assert.Nil(t, result)
			}
			
			repo.AssertExpectations(t)
		})
	}
}

func TestSensorUsecase_DeleteSensor(t *testing.T) {
	tests := []struct {
		name        string
		sensorID    string
		setupMock   func(*MockSensorRepo)
		expectedErr error
	}{
		{
			name:     "successful deletion",
			sensorID: generateValidSensorID(),
			setupMock: func(repo *MockSensorRepo) {
				repo.On("DeleteSensor", mock.Anything, mock.AnythingOfType("string")).
					Return(nil)
			},
			expectedErr: nil,
		},
		{
			name:     "validation error - empty id",
			sensorID: "",
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("id is required"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockSensorRepo{}
			tt.setupMock(repo)
			
			uc := NewSensorUsecase(repo, &noopLogger{})
			
			err := uc.DeleteSensor(context.Background(), tt.sensorID)
			
			assert.Equal(t, tt.expectedErr, err)
			
			repo.AssertExpectations(t)
		})
	}
}

func TestSensorUsecase_ListSensors(t *testing.T) {
	tests := []struct {
		name        string
		filters     *SensorFilters
		setupMock   func(*MockSensorRepo)
		expectedErr error
	}{
		{
			name: "successful listing with default page size",
			filters: &SensorFilters{
				OwnerID: generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				repo.On("ListSensors", mock.Anything, mock.MatchedBy(func(f *SensorFilters) bool {
					return f.PageSize == 50 // Should be set to default
				})).Return(&SensorListResult{
					Sensors:    []*Sensor{generateValidSensor()},
					TotalCount: 1,
					HasMore:    false,
				}, nil)
			},
			expectedErr: nil,
		},
		{
			name: "page size capped at maximum",
			filters: &SensorFilters{
				OwnerID:  generateValidOwnerID(),
				PageSize: 2000, // Should be capped to 1000
			},
			setupMock: func(repo *MockSensorRepo) {
				repo.On("ListSensors", mock.Anything, mock.MatchedBy(func(f *SensorFilters) bool {
					return f.PageSize == 1000 // Should be capped
				})).Return(&SensorListResult{
					Sensors:    []*Sensor{generateValidSensor()},
					TotalCount: 1,
					HasMore:    false,
				}, nil)
			},
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockSensorRepo{}
			tt.setupMock(repo)
			
			uc := NewSensorUsecase(repo, &noopLogger{})
			
			result, err := uc.ListSensors(context.Background(), tt.filters)
			
			assert.Equal(t, tt.expectedErr, err)
			if tt.expectedErr == nil {
				assert.NotNil(t, result)
			} else {
				assert.Nil(t, result)
			}
			
			repo.AssertExpectations(t)
		})
	}
}

func TestSensorUsecase_SearchSensors(t *testing.T) {
	tests := []struct {
		name        string
		query       *SpatialQuery
		filters     *SensorFilters
		setupMock   func(*MockSensorRepo)
		expectedErr error
	}{
		{
			name: "successful bounding box search",
			query: &SpatialQuery{
				BoundingBox: generateValidBoundingBox(),
			},
			filters: &SensorFilters{
				OwnerID: generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				repo.On("SearchSensors", mock.Anything, mock.AnythingOfType("*biz.SpatialQuery"), mock.AnythingOfType("*biz.SensorFilters")).
					Return(&SensorListResult{
						Sensors:    []*Sensor{generateValidSensor()},
						TotalCount: 1,
						HasMore:    false,
					}, nil)
			},
			expectedErr: nil,
		},
		{
			name: "validation error - no spatial query specified",
			query: &SpatialQuery{
				// All fields nil
			},
			filters: &SensorFilters{
				OwnerID: generateValidOwnerID(),
			},
			setupMock: func(repo *MockSensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("at least one spatial query type must be specified"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &MockSensorRepo{}
			tt.setupMock(repo)
			
			uc := NewSensorUsecase(repo, &noopLogger{})
			
			result, err := uc.SearchSensors(context.Background(), tt.query, tt.filters)
			
			assert.Equal(t, tt.expectedErr, err)
			if tt.expectedErr == nil {
				assert.NotNil(t, result)
			} else {
				assert.Nil(t, result)
			}
			
			repo.AssertExpectations(t)
		})
	}
}