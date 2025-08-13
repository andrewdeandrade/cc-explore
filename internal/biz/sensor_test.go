package biz

import (
	"context"
	"fmt"
	"math/rand"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"github.com/andrewdeandrade/gridtelemetry/internal/testutil/helpers"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/types"
)

// Use centralized test helpers for cleaner, DRY test code

// Test fuzzing helpers - moved inline to avoid import cycles

// AnimalNames provides a list of animal names for sensor naming
var AnimalNames = []string{
	"Elephant", "Tiger", "Penguin", "Dolphin", "Eagle",
	"Wolf", "Kangaroo", "Panda", "Giraffe", "Octopus",
	"Falcon", "Whale", "Fox", "Bear", "Cheetah",
}

// Invalidtypes.SensorNameType represents different types of invalid names
type Invalidtypes.SensorNameType int

const (
	Invalidtypes.SensorNameEmpty Invalidtypes.SensorNameType = iota
	Invalidtypes.SensorNameTooLong
	Invalidtypes.SensorNameWhitespace
)

// Invalidtypes.CoordinatesType represents different types of invalid coordinates
type Invalidtypes.CoordinatesType int

const (
	Invalidtypes.CoordinatesLatitudeTooHigh Invalidtypes.CoordinatesType = iota
	Invalidtypes.CoordinatesLatitudeTooLow
	Invalidtypes.CoordinatesLongitudeTooHigh
	Invalidtypes.CoordinatesLongitudeTooLow
	Invalidtypes.CoordinatesNil
)

// Invalidtypes.types.SensorTypeType represents different types of invalid sensor types
type Invalidtypes.types.SensorTypeType int

const (
	Invalidtypes.types.SensorTypeUnspecified Invalidtypes.types.SensorTypeType = iota
)

// generateValidtypes.SensorName generates a valid random sensor name
func generateValidtypes.SensorName() string {
	animal := AnimalNames[testRand.Intn(len(AnimalNames))]
	suffix := testRand.Intn(1000)
	return fmt.Sprintf("%s-%d", animal, suffix)
}

// generateInvalidtypes.SensorName generates an invalid sensor name based on type
func generateInvalidtypes.SensorName(invalidType Invalidtypes.SensorNameType) string {
	switch invalidType {
	case Invalidtypes.SensorNameEmpty:
		return ""
	case Invalidtypes.SensorNameTooLong:
		return strings.Repeat("x", 101) // Max is 100 characters
	case Invalidtypes.SensorNameWhitespace:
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
	return descriptions[testRand.Intn(len(descriptions))]
}

// generateValidtypes.types.SensorType generates a valid random sensor type
func generateValidtypes.types.SensorType() types.types.SensorType {
	types := []types.types.SensorType{
		types.types.SensorTypeGPSTracker,
		types.types.SensorTypeWeatherStation,
		types.types.SensorTypeVehicleTracker,
		types.types.SensorTypeIOTDevice,
	}
	return types[testRand.Intn(len(types))]
}

// generateInvalidtypes.types.SensorType generates an invalid sensor type based on type
func generateInvalidtypes.types.SensorType(invalidType Invalidtypes.types.SensorTypeType) types.types.SensorType {
	switch invalidType {
	case Invalidtypes.types.SensorTypeUnspecified:
		return types.types.SensorTypeUnspecified
	default:
		// For any unknown/future invalid types, return unspecified
		return types.types.SensorTypeUnspecified
	}
}

// generateValidtypes.Coordinates generates valid random GPS coordinates
func generateValidtypes.Coordinates() *types.Coordinates {
	return &types.Coordinates{
		Latitude:  -90.0 + testRand.Float64()*180.0,  // -90 to 90
		Longitude: -180.0 + testRand.Float64()*360.0, // -180 to 180
		Altitude:  testRand.Float64() * 1000.0,       // 0 to 1000m
	}
}

// generateInvalidtypes.Coordinates generates invalid coordinates based on type
func generateInvalidtypes.Coordinates(invalidType Invalidtypes.CoordinatesType) *types.Coordinates {
	switch invalidType {
	case Invalidtypes.CoordinatesLatitudeTooHigh:
		return &types.Coordinates{Latitude: 90.1, Longitude: 0.0, Altitude: 0.0}
	case Invalidtypes.CoordinatesLatitudeTooLow:
		return &types.Coordinates{Latitude: -90.1, Longitude: 0.0, Altitude: 0.0}
	case Invalidtypes.CoordinatesLongitudeTooHigh:
		return &types.Coordinates{Latitude: 0.0, Longitude: 180.1, Altitude: 0.0}
	case Invalidtypes.CoordinatesLongitudeTooLow:
		return &types.Coordinates{Latitude: 0.0, Longitude: -180.1, Altitude: 0.0}
	case Invalidtypes.CoordinatesNil:
		return nil
	default:
		return nil
	}
}

// generateValidOwnerID generates a valid owner ID
func generateValidOwnerID() string {
	prefixes := []string{"user", "org", "team", "project"}
	prefix := prefixes[testRand.Intn(len(prefixes))]
	suffix := testRand.Intn(10000)
	return fmt.Sprintf("%s-%d", prefix, suffix)
}

// generateValidMetadata generates valid metadata map
func generateValidMetadata() map[string]string {
	return map[string]string{
		"region":      "us-west",
		"environment": "test",
	}
}

// generateValidtypes.SensorID generates a valid UUIDv4 sensor ID
func generateValidtypes.SensorID() string {
	return uuid.New().String()
}

// generateValidtypes.Sensor generates a complete valid sensor with all fields
func generateValidtypes.Sensor() *types.Sensor {
	now := time.Now()
	return &types.Sensor{
		ID:              generateValidtypes.SensorID(),
		Name:            generateValidtypes.SensorName(),
		Description:     generateValidDescription(),
		Type:            generateValidtypes.types.SensorType(),
		Status:          types.types.SensorStatusActive,
		Location:        generateValidtypes.Coordinates(),
		CreatedAt:       now,
		UpdatedAt:       now,
		LastSeen:        now,
		Metadata:        generateValidMetadata(),
		BatteryLevel:    75.0,
		FirmwareVersion: "1.0.0",
		OwnerID:         generateValidOwnerID(),
	}
}

// generateValidtypes.BoundingBox generates a valid bounding box
func generateValidtypes.BoundingBox() *types.BoundingBox {
	return &types.BoundingBox{
		Southwest: &types.Coordinates{Latitude: 37.7749, Longitude: -122.4194},
		Northeast: &types.Coordinates{Latitude: 37.7849, Longitude: -122.4094},
	}
}

// Random generator for tests
var testRand = rand.New(rand.NewSource(time.Now().UnixNano()))

// Mocktypes.SensorRepo is a mock implementation of types.SensorRepo for testing
type Mocktypes.SensorRepo struct {
	mock.Mock
}

func (m *Mocktypes.SensorRepo) Createtypes.Sensor(ctx context.Context, sensor *types.Sensor) (*types.Sensor, error) {
	args := m.Called(ctx, sensor)
	return args.Get(0).(*types.Sensor), args.Error(1)
}

func (m *Mocktypes.SensorRepo) Gettypes.Sensor(ctx context.Context, id string) (*types.Sensor, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Sensor), args.Error(1)
}

func (m *Mocktypes.SensorRepo) Updatetypes.Sensor(ctx context.Context, updates *types.types.SensorUpdates) (*types.Sensor, error) {
	args := m.Called(ctx, updates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.Sensor), args.Error(1)
}

func (m *Mocktypes.SensorRepo) Deletetypes.Sensor(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *Mocktypes.SensorRepo) Listtypes.Sensors(ctx context.Context, filters *types.types.SensorFilters) (*types.types.SensorListResult, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.types.SensorListResult), args.Error(1)
}

func (m *Mocktypes.SensorRepo) Searchtypes.Sensors(ctx context.Context, query *types.SpatialQuery, filters *types.types.SensorFilters) (*types.types.SensorListResult, error) {
	args := m.Called(ctx, query, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*types.types.SensorListResult), args.Error(1)
}

func Testtypes.SensorUsecase_Createtypes.Sensor(t *testing.T) {
	tests := []struct {
		name        string
		input       *types.Sensor
		setupMock   func(*Mocktypes.SensorRepo)
		expectedErr error
	}{
		{
			name: "successful creation with valid data",
			input: &types.Sensor{
				Name:        generateValidtypes.SensorName(),
				Description: generateValidDescription(),
				Type:        generateValidtypes.types.SensorType(),
				Location:    generateValidtypes.Coordinates(),
				OwnerID:     generateValidOwnerID(),
				Metadata:    generateValidMetadata(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Createtypes.Sensor", mock.Anything, mock.AnythingOfType("*types.types.Sensor")).
					Return(generateValidtypes.Sensor(), nil)
			},
			expectedErr: nil,
		},
		{
			name: "validation error - empty name",
			input: &types.Sensor{
				Name:        generateInvalidtypes.SensorName(Invalidtypes.SensorNameEmpty),
				Description: generateValidDescription(),
				Type:        generateValidtypes.types.SensorType(),
				Location:    generateValidtypes.Coordinates(),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed as validation should fail before repo call
			},
			expectedErr: NewValidationError("name is required"),
		},
		{
			name: "validation error - name too long",
			input: &types.Sensor{
				Name:        generateInvalidtypes.SensorName(Invalidtypes.SensorNameTooLong),
				Description: generateValidDescription(),
				Type:        generateValidtypes.types.SensorType(),
				Location:    generateValidtypes.Coordinates(),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("name must be 100 characters or less"),
		},
		{
			name: "validation error - unspecified type",
			input: &types.Sensor{
				Name:        generateValidtypes.SensorName(),
				Description: generateValidDescription(),
				Type:        generateInvalidtypes.types.SensorType(Invalidtypes.types.SensorTypeUnspecified),
				Location:    generateValidtypes.Coordinates(),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("type is required"),
		},
		{
			name: "validation error - nil location",
			input: &types.Sensor{
				Name:        generateValidtypes.SensorName(),
				Description: generateValidDescription(),
				Type:        generateValidtypes.types.SensorType(),
				Location:    generateInvalidtypes.Coordinates(Invalidtypes.CoordinatesNil),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("location is required"),
		},
		{
			name: "validation error - latitude too high",
			input: &types.Sensor{
				Name:        generateValidtypes.SensorName(),
				Description: generateValidDescription(),
				Type:        generateValidtypes.types.SensorType(),
				Location:    generateInvalidtypes.Coordinates(Invalidtypes.CoordinatesLatitudeTooHigh),
				OwnerID:     generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("latitude must be between -90.0 and 90.0"),
		},
		{
			name: "validation error - empty owner_id",
			input: &types.Sensor{
				Name:        generateValidtypes.SensorName(),
				Description: generateValidDescription(),
				Type:        generateValidtypes.types.SensorType(),
				Location:    generateValidtypes.Coordinates(),
				OwnerID:     "",
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("owner_id is required"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Mocktypes.SensorRepo{}
			tt.setupMock(repo)

			uc := Newtypes.SensorUsecase(repo, helpers.NewFakeKratosLogger())

			result, err := uc.Createtypes.Sensor(context.Background(), tt.input)

			assert.Equal(t, tt.expectedErr, err)
			if tt.expectedErr == nil {
				assert.NotNil(t, result)
				assert.NotZero(t, result.CreatedAt)
				assert.NotZero(t, result.UpdatedAt)
				assert.NotZero(t, result.LastSeen)
				assert.Equal(t, types.types.SensorStatusActive, result.Status)
			} else {
				assert.Nil(t, result)
			}

			repo.AssertExpectations(t)
		})
	}
}

func Testtypes.SensorUsecase_Gettypes.Sensor(t *testing.T) {
	tests := []struct {
		name        string
		sensorID    string
		setupMock   func(*Mocktypes.SensorRepo)
		expectedErr error
	}{
		{
			name:     "successful retrieval",
			sensorID: generateValidtypes.SensorID(),
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Gettypes.Sensor", mock.Anything, mock.AnythingOfType("string")).
					Return(generateValidtypes.Sensor(), nil)
			},
			expectedErr: nil,
		},
		{
			name:     "validation error - empty id",
			sensorID: "",
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("id is required"),
		},
		{
			name:     "sensor not found",
			sensorID: generateValidtypes.SensorID(),
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Gettypes.Sensor", mock.Anything, mock.AnythingOfType("string")).
					Return((*types.Sensor)(nil), Errtypes.SensorNotFound)
			},
			expectedErr: Errtypes.SensorNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Mocktypes.SensorRepo{}
			tt.setupMock(repo)

			uc := Newtypes.SensorUsecase(repo, helpers.NewFakeKratosLogger())

			result, err := uc.Gettypes.Sensor(context.Background(), tt.sensorID)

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

func Testtypes.SensorUsecase_Updatetypes.Sensor(t *testing.T) {
	tests := []struct {
		name        string
		updates     *types.types.SensorUpdates
		setupMock   func(*Mocktypes.SensorRepo)
		expectedErr error
	}{
		{
			name: "successful update with valid location",
			updates: &types.types.SensorUpdates{
				ID:       generateValidtypes.SensorID(),
				Location: generateValidtypes.Coordinates(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Updatetypes.Sensor", mock.Anything, mock.AnythingOfType("*types.types.types.SensorUpdates")).
					Return(generateValidtypes.Sensor(), nil)
			},
			expectedErr: nil,
		},
		{
			name: "validation error - empty id",
			updates: &types.types.SensorUpdates{
				ID:       "",
				Location: generateValidtypes.Coordinates(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("id is required"),
		},
		{
			name: "validation error - invalid location latitude",
			updates: &types.types.SensorUpdates{
				ID:       generateValidtypes.SensorID(),
				Location: generateInvalidtypes.Coordinates(Invalidtypes.CoordinatesLatitudeTooHigh),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("latitude must be between -90.0 and 90.0"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Mocktypes.SensorRepo{}
			tt.setupMock(repo)

			uc := Newtypes.SensorUsecase(repo, helpers.NewFakeKratosLogger())

			result, err := uc.Updatetypes.Sensor(context.Background(), tt.updates)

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

func Testtypes.SensorUsecase_Deletetypes.Sensor(t *testing.T) {
	tests := []struct {
		name        string
		sensorID    string
		setupMock   func(*Mocktypes.SensorRepo)
		expectedErr error
	}{
		{
			name:     "successful deletion",
			sensorID: generateValidtypes.SensorID(),
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Deletetypes.Sensor", mock.Anything, mock.AnythingOfType("string")).
					Return(nil)
			},
			expectedErr: nil,
		},
		{
			name:     "validation error - empty id",
			sensorID: "",
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("id is required"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Mocktypes.SensorRepo{}
			tt.setupMock(repo)

			uc := Newtypes.SensorUsecase(repo, helpers.NewFakeKratosLogger())

			err := uc.Deletetypes.Sensor(context.Background(), tt.sensorID)

			assert.Equal(t, tt.expectedErr, err)

			repo.AssertExpectations(t)
		})
	}
}

func Testtypes.SensorUsecase_Listtypes.Sensors(t *testing.T) {
	tests := []struct {
		name        string
		filters     *types.types.SensorFilters
		setupMock   func(*Mocktypes.SensorRepo)
		expectedErr error
	}{
		{
			name: "successful listing with default page size",
			filters: &types.types.SensorFilters{
				OwnerID: generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Listtypes.Sensors", mock.Anything, mock.MatchedBy(func(f *types.types.SensorFilters) bool {
					return f.PageSize == 50 // Should be set to default
				})).Return(&types.types.SensorListResult{
					types.Sensors:    []*types.Sensor{generateValidtypes.Sensor()},
					TotalCount: 1,
					HasMore:    false,
				}, nil)
			},
			expectedErr: nil,
		},
		{
			name: "page size capped at maximum",
			filters: &types.types.SensorFilters{
				OwnerID:  generateValidOwnerID(),
				PageSize: 2000, // Should be capped to 1000
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Listtypes.Sensors", mock.Anything, mock.MatchedBy(func(f *types.types.SensorFilters) bool {
					return f.PageSize == 1000 // Should be capped
				})).Return(&types.types.SensorListResult{
					types.Sensors:    []*types.Sensor{generateValidtypes.Sensor()},
					TotalCount: 1,
					HasMore:    false,
				}, nil)
			},
			expectedErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Mocktypes.SensorRepo{}
			tt.setupMock(repo)

			uc := Newtypes.SensorUsecase(repo, helpers.NewFakeKratosLogger())

			result, err := uc.Listtypes.Sensors(context.Background(), tt.filters)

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

func Testtypes.SensorUsecase_Searchtypes.Sensors(t *testing.T) {
	tests := []struct {
		name        string
		query       *types.SpatialQuery
		filters     *types.types.SensorFilters
		setupMock   func(*Mocktypes.SensorRepo)
		expectedErr error
	}{
		{
			name: "successful bounding box search",
			query: &types.SpatialQuery{
				types.BoundingBox: generateValidtypes.BoundingBox(),
			},
			filters: &types.types.SensorFilters{
				OwnerID: generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				repo.On("Searchtypes.Sensors", mock.Anything, mock.AnythingOfType("*types.types.SpatialQuery"), mock.AnythingOfType("*types.types.types.SensorFilters")).
					Return(&types.types.SensorListResult{
						types.Sensors:    []*types.Sensor{generateValidtypes.Sensor()},
						TotalCount: 1,
						HasMore:    false,
					}, nil)
			},
			expectedErr: nil,
		},
		{
			name:  "validation error - no spatial query specified",
			query: &types.SpatialQuery{
				// All fields nil
			},
			filters: &types.types.SensorFilters{
				OwnerID: generateValidOwnerID(),
			},
			setupMock: func(repo *Mocktypes.SensorRepo) {
				// No mock setup needed
			},
			expectedErr: NewValidationError("at least one spatial query type must be specified"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &Mocktypes.SensorRepo{}
			tt.setupMock(repo)

			uc := Newtypes.SensorUsecase(repo, helpers.NewFakeKratosLogger())

			result, err := uc.Searchtypes.Sensors(context.Background(), tt.query, tt.filters)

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
