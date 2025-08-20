package sensor

import (
	"context"
	"os"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jonboulle/clockwork"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	sensorentity "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/gateways"
)

// MockSensorGateway is a mock implementation of the SensorGateway interface
type MockSensorGateway struct {
	mock.Mock
}

// Ensure MockSensorGateway implements gateways.SensorGateway
var _ gateways.SensorGateway = (*MockSensorGateway)(nil)

func (m *MockSensorGateway) CreateSensor(ctx context.Context, sensor *sensorentity.Sensor) (*sensorentity.Sensor, error) {
	args := m.Called(ctx, sensor)
	return args.Get(0).(*sensorentity.Sensor), args.Error(1)
}

func (m *MockSensorGateway) GetSensor(ctx context.Context, id string) (*sensorentity.Sensor, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.Sensor), args.Error(1)
}

func (m *MockSensorGateway) UpdateSensor(ctx context.Context, updates *sensorentity.SensorUpdates) (*sensorentity.Sensor, error) {
	args := m.Called(ctx, updates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.Sensor), args.Error(1)
}

func (m *MockSensorGateway) DeleteSensor(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSensorGateway) ListSensors(ctx context.Context, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.SensorListResult), args.Error(1)
}

func (m *MockSensorGateway) SearchSensors(ctx context.Context, query *sensorentity.SpatialQuery, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	args := m.Called(ctx, query, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.SensorListResult), args.Error(1)
}

func (m *MockSensorGateway) FindNearestSensors(ctx context.Context, latitude, longitude float64, maxResults int32, maxDistanceMeters *float64) (*sensorentity.SensorListResult, error) {
	args := m.Called(ctx, latitude, longitude, maxResults, maxDistanceMeters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.SensorListResult), args.Error(1)
}

func TestNewSensorController(t *testing.T) {
	tests := []struct {
		name   string
		params SensorControllerParams
	}{
		{
			name: "create controller with valid params",
			params: SensorControllerParams{
				Gateway: &MockSensorGateway{},
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := NewSensorController(tt.params)
			assert.NotNil(t, controller)
			assert.Equal(t, tt.params.Gateway, controller.gateway)
			assert.Equal(t, tt.params.Clock, controller.clock)
			assert.NotNil(t, controller.log)
		})
	}
}

func TestSensorController_CreateSensor(t *testing.T) {
	tests := []struct {
		name        string
		sensor      *sensorentity.Sensor
		expectError bool
		errorMsg    string
		setupMock   func(*MockSensorGateway)
	}{
		{
			name: "valid sensor creation",
			sensor: &sensorentity.Sensor{
				Name:     "Test Sensor",
				Type:     sensorentity.SensorTypeGPSTracker,
				Location: &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				OwnerID:  "owner123",
			},
			expectError: false,
			setupMock: func(m *MockSensorGateway) {
				m.On("CreateSensor", mock.Anything, mock.Anything).Return(&sensorentity.Sensor{
					ID:       "sensor123",
					Name:     "Test Sensor",
					Type:     sensorentity.SensorTypeGPSTracker,
					Location: &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
					OwnerID:  "owner123",
					Status:   sensorentity.SensorStatusActive,
				}, nil)
			},
		},
		{
			name: "empty name validation error",
			sensor: &sensorentity.Sensor{
				Name:     "",
				Type:     sensorentity.SensorTypeGPSTracker,
				Location: &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				OwnerID:  "owner123",
			},
			expectError: true,
			errorMsg:    "name is required",
		},
		{
			name: "long name validation error",
			sensor: &sensorentity.Sensor{
				Name:     string(make([]byte, 101)), // 101 characters
				Type:     sensorentity.SensorTypeGPSTracker,
				Location: &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				OwnerID:  "owner123",
			},
			expectError: true,
			errorMsg:    "name must be 100 characters or less",
		},
		{
			name: "unspecified type validation error",
			sensor: &sensorentity.Sensor{
				Name:     "Test Sensor",
				Type:     sensorentity.SensorTypeUnspecified,
				Location: &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				OwnerID:  "owner123",
			},
			expectError: true,
			errorMsg:    "type is required",
		},
		{
			name: "nil location validation error",
			sensor: &sensorentity.Sensor{
				Name:     "Test Sensor",
				Type:     sensorentity.SensorTypeGPSTracker,
				Location: nil,
				OwnerID:  "owner123",
			},
			expectError: true,
			errorMsg:    "location is required",
		},
		{
			name: "invalid latitude validation error",
			sensor: &sensorentity.Sensor{
				Name:     "Test Sensor",
				Type:     sensorentity.SensorTypeGPSTracker,
				Location: &sensorentity.Coordinates{Latitude: 91.0, Longitude: -74.0060},
				OwnerID:  "owner123",
			},
			expectError: true,
			errorMsg:    "latitude must be between -90.0 and 90.0",
		},
		{
			name: "empty owner_id validation error",
			sensor: &sensorentity.Sensor{
				Name:     "Test Sensor",
				Type:     sensorentity.SensorTypeGPSTracker,
				Location: &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				OwnerID:  "",
			},
			expectError: true,
			errorMsg:    "owner_id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockGateway := &MockSensorGateway{}
			if tt.setupMock != nil {
				tt.setupMock(mockGateway)
			}

			controller := NewSensorController(SensorControllerParams{
				Gateway: mockGateway,
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			result, err := controller.CreateSensor(context.Background(), tt.sensor)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				assert.Equal(t, sensorentity.SensorStatusActive, result.Status)
			}

			mockGateway.AssertExpectations(t)
		})
	}
}

func TestSensorController_GetSensor(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		expectError bool
		errorMsg    string
		setupMock   func(*MockSensorGateway)
	}{
		{
			name:        "valid sensor retrieval",
			id:          "sensor123",
			expectError: false,
			setupMock: func(m *MockSensorGateway) {
				m.On("GetSensor", mock.Anything, "sensor123").Return(&sensorentity.Sensor{
					ID:   "sensor123",
					Name: "Test Sensor",
				}, nil)
			},
		},
		{
			name:        "empty id validation error",
			id:          "",
			expectError: true,
			errorMsg:    "id is required",
		},
		{
			name:        "sensor not found",
			id:          "nonexistent",
			expectError: true,
			errorMsg:    "sensor not found",
			setupMock: func(m *MockSensorGateway) {
				m.On("GetSensor", mock.Anything, "nonexistent").Return(nil, errors.ErrSensorNotFound)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockGateway := &MockSensorGateway{}
			if tt.setupMock != nil {
				tt.setupMock(mockGateway)
			}

			controller := NewSensorController(SensorControllerParams{
				Gateway: mockGateway,
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			result, err := controller.GetSensor(context.Background(), tt.id)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockGateway.AssertExpectations(t)
		})
	}
}

func TestSensorController_UpdateSensor(t *testing.T) {
	tests := []struct {
		name        string
		updates     *sensorentity.SensorUpdates
		expectError bool
		errorMsg    string
		setupMock   func(*MockSensorGateway)
	}{
		{
			name: "valid sensor update",
			updates: &sensorentity.SensorUpdates{
				ID:   "sensor123",
				Name: stringPtr("Updated Name"),
			},
			expectError: false,
			setupMock: func(m *MockSensorGateway) {
				m.On("UpdateSensor", mock.Anything, mock.Anything).Return(&sensorentity.Sensor{
					ID:   "sensor123",
					Name: "Updated Name",
				}, nil)
			},
		},
		{
			name: "empty id validation error",
			updates: &sensorentity.SensorUpdates{
				ID:   "",
				Name: stringPtr("Updated Name"),
			},
			expectError: true,
			errorMsg:    "id is required",
		},
		{
			name: "invalid location validation error",
			updates: &sensorentity.SensorUpdates{
				ID: "sensor123",
				Location: &sensorentity.Coordinates{
					Latitude:  91.0, // Invalid latitude
					Longitude: -74.0060,
				},
			},
			expectError: true,
			errorMsg:    "latitude must be between -90.0 and 90.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockGateway := &MockSensorGateway{}
			if tt.setupMock != nil {
				tt.setupMock(mockGateway)
			}

			controller := NewSensorController(SensorControllerParams{
				Gateway: mockGateway,
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			result, err := controller.UpdateSensor(context.Background(), tt.updates)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockGateway.AssertExpectations(t)
		})
	}
}

func TestSensorController_DeleteSensor(t *testing.T) {
	tests := []struct {
		name        string
		id          string
		expectError bool
		errorMsg    string
		setupMock   func(*MockSensorGateway)
	}{
		{
			name:        "valid sensor deletion",
			id:          "sensor123",
			expectError: false,
			setupMock: func(m *MockSensorGateway) {
				m.On("DeleteSensor", mock.Anything, "sensor123").Return(nil)
			},
		},
		{
			name:        "empty id validation error",
			id:          "",
			expectError: true,
			errorMsg:    "id is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockGateway := &MockSensorGateway{}
			if tt.setupMock != nil {
				tt.setupMock(mockGateway)
			}

			controller := NewSensorController(SensorControllerParams{
				Gateway: mockGateway,
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			err := controller.DeleteSensor(context.Background(), tt.id)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}

			mockGateway.AssertExpectations(t)
		})
	}
}

func TestSensorController_ListSensors(t *testing.T) {
	tests := []struct {
		name            string
		filters         *sensorentity.SensorFilters
		expectedFilters *sensorentity.SensorFilters
		setupMock       func(*MockSensorGateway)
	}{
		{
			name:    "default page size",
			filters: &sensorentity.SensorFilters{},
			expectedFilters: &sensorentity.SensorFilters{
				PageSize: 50,
			},
			setupMock: func(m *MockSensorGateway) {
				m.On("ListSensors", mock.Anything, mock.MatchedBy(func(f *sensorentity.SensorFilters) bool {
					return f.PageSize == 50
				})).Return(&sensorentity.SensorListResult{
					Sensors: []*sensorentity.Sensor{},
				}, nil)
			},
		},
		{
			name: "page size limit enforcement",
			filters: &sensorentity.SensorFilters{
				PageSize: 2000, // Exceeds limit
			},
			expectedFilters: &sensorentity.SensorFilters{
				PageSize: 1000, // Should be capped at 1000
			},
			setupMock: func(m *MockSensorGateway) {
				m.On("ListSensors", mock.Anything, mock.MatchedBy(func(f *sensorentity.SensorFilters) bool {
					return f.PageSize == 1000
				})).Return(&sensorentity.SensorListResult{
					Sensors: []*sensorentity.Sensor{},
				}, nil)
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockGateway := &MockSensorGateway{}
			tt.setupMock(mockGateway)

			controller := NewSensorController(SensorControllerParams{
				Gateway: mockGateway,
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			result, err := controller.ListSensors(context.Background(), tt.filters)

			assert.NoError(t, err)
			assert.NotNil(t, result)
			assert.Equal(t, tt.expectedFilters.PageSize, tt.filters.PageSize)

			mockGateway.AssertExpectations(t)
		})
	}
}

func TestSensorController_SearchSensors(t *testing.T) {
	tests := []struct {
		name        string
		query       *sensorentity.SpatialQuery
		filters     *sensorentity.SensorFilters
		expectError bool
		errorMsg    string
		setupMock   func(*MockSensorGateway)
	}{
		{
			name: "valid bounding box search",
			query: &sensorentity.SpatialQuery{
				BoundingBox: &sensorentity.BoundingBox{
					Southwest: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0},
					Northeast: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0},
				},
			},
			filters:     &sensorentity.SensorFilters{PageSize: 10},
			expectError: false,
			setupMock: func(m *MockSensorGateway) {
				m.On("SearchSensors", mock.Anything, mock.Anything, mock.Anything).Return(&sensorentity.SensorListResult{
					Sensors: []*sensorentity.Sensor{},
				}, nil)
			},
		},
		{
			name:        "no spatial query type error",
			query:       &sensorentity.SpatialQuery{},
			filters:     &sensorentity.SensorFilters{},
			expectError: true,
			errorMsg:    "at least one spatial query type must be specified",
		},
		{
			name: "invalid bounding box error",
			query: &sensorentity.SpatialQuery{
				BoundingBox: &sensorentity.BoundingBox{
					Southwest: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0},
					Northeast: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0}, // Invalid: northeast < southwest
				},
			},
			filters:     &sensorentity.SensorFilters{},
			expectError: true,
			errorMsg:    "southwest latitude must be less than northeast latitude",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockGateway := &MockSensorGateway{}
			if tt.setupMock != nil {
				tt.setupMock(mockGateway)
			}

			controller := NewSensorController(SensorControllerParams{
				Gateway: mockGateway,
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			result, err := controller.SearchSensors(context.Background(), tt.query, tt.filters)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
			}

			mockGateway.AssertExpectations(t)
		})
	}
}

func TestSensorController_ValidateCoordinates(t *testing.T) {
	tests := []struct {
		name        string
		coords      *sensorentity.Coordinates
		expectError bool
		errorMsg    string
	}{
		{
			name:        "valid coordinates",
			coords:      &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
			expectError: false,
		},
		{
			name:        "latitude too high",
			coords:      &sensorentity.Coordinates{Latitude: 91.0, Longitude: -74.0060},
			expectError: true,
			errorMsg:    "latitude must be between -90.0 and 90.0",
		},
		{
			name:        "latitude too low",
			coords:      &sensorentity.Coordinates{Latitude: -91.0, Longitude: -74.0060},
			expectError: true,
			errorMsg:    "latitude must be between -90.0 and 90.0",
		},
		{
			name:        "longitude too high",
			coords:      &sensorentity.Coordinates{Latitude: 40.7128, Longitude: 181.0},
			expectError: true,
			errorMsg:    "longitude must be between -180.0 and 180.0",
		},
		{
			name:        "longitude too low",
			coords:      &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -181.0},
			expectError: true,
			errorMsg:    "longitude must be between -180.0 and 180.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := NewSensorController(SensorControllerParams{
				Gateway: &MockSensorGateway{},
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			err := controller.validateCoordinates(tt.coords)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestHasSpatialQueryType(t *testing.T) {
	tests := []struct {
		name     string
		query    *sensorentity.SpatialQuery
		expected bool
	}{
		{
			name: "has bounding box",
			query: &sensorentity.SpatialQuery{
				BoundingBox: &sensorentity.BoundingBox{},
			},
			expected: true,
		},
		{
			name: "has radius search",
			query: &sensorentity.SpatialQuery{
				RadiusSearch: &sensorentity.RadiusSearch{},
			},
			expected: true,
		},
		{
			name: "has polygon search",
			query: &sensorentity.SpatialQuery{
				PolygonSearch: &sensorentity.PolygonSearch{},
			},
			expected: true,
		},
		{
			name:     "no spatial query types",
			query:    &sensorentity.SpatialQuery{},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := hasSpatialQueryType(tt.query)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSensorController_ValidateRadiusQuery(t *testing.T) {
	tests := []struct {
		name         string
		radiusSearch *sensorentity.RadiusSearch
		expectError  bool
		errorMsg     string
	}{
		{
			name:         "nil radius search",
			radiusSearch: nil,
			expectError:  false,
		},
		{
			name: "valid radius search",
			radiusSearch: &sensorentity.RadiusSearch{
				Center:       &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				RadiusMeters: 1000,
			},
			expectError: false,
		},
		{
			name: "invalid center coordinates",
			radiusSearch: &sensorentity.RadiusSearch{
				Center:       &sensorentity.Coordinates{Latitude: 91.0, Longitude: -74.0060},
				RadiusMeters: 1000,
			},
			expectError: true,
			errorMsg:    "latitude must be between -90.0 and 90.0",
		},
		{
			name: "zero radius error",
			radiusSearch: &sensorentity.RadiusSearch{
				Center:       &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				RadiusMeters: 0,
			},
			expectError: true,
			errorMsg:    "radius must be greater than 0",
		},
		{
			name: "negative radius error",
			radiusSearch: &sensorentity.RadiusSearch{
				Center:       &sensorentity.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
				RadiusMeters: -100,
			},
			expectError: true,
			errorMsg:    "radius must be greater than 0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := NewSensorController(SensorControllerParams{
				Gateway: &MockSensorGateway{},
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			err := controller.validateRadiusQuery(tt.radiusSearch)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSensorController_ValidatePolygonQuery(t *testing.T) {
	tests := []struct {
		name          string
		polygonSearch *sensorentity.PolygonSearch
		expectError   bool
		errorMsg      string
	}{
		{
			name:          "nil polygon search",
			polygonSearch: nil,
			expectError:   false,
		},
		{
			name: "valid polygon search",
			polygonSearch: &sensorentity.PolygonSearch{
				Vertices: []*sensorentity.Coordinates{
					{Latitude: 40.0, Longitude: -75.0},
					{Latitude: 41.0, Longitude: -75.0},
					{Latitude: 41.0, Longitude: -74.0},
				},
			},
			expectError: false,
		},
		{
			name: "insufficient vertices error",
			polygonSearch: &sensorentity.PolygonSearch{
				Vertices: []*sensorentity.Coordinates{
					{Latitude: 40.0, Longitude: -75.0},
					{Latitude: 41.0, Longitude: -75.0},
				},
			},
			expectError: true,
			errorMsg:    "polygon must have at least 3 vertices",
		},
		{
			name: "invalid vertex coordinates",
			polygonSearch: &sensorentity.PolygonSearch{
				Vertices: []*sensorentity.Coordinates{
					{Latitude: 40.0, Longitude: -75.0},
					{Latitude: 91.0, Longitude: -75.0}, // Invalid latitude
					{Latitude: 41.0, Longitude: -74.0},
				},
			},
			expectError: true,
			errorMsg:    "latitude must be between -90.0 and 90.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := NewSensorController(SensorControllerParams{
				Gateway: &MockSensorGateway{},
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			err := controller.validatePolygonQuery(tt.polygonSearch)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSensorController_ValidateBoundingBox(t *testing.T) {
	tests := []struct {
		name        string
		bbox        *sensorentity.BoundingBox
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid bounding box",
			bbox: &sensorentity.BoundingBox{
				Southwest: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0},
				Northeast: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0},
			},
			expectError: false,
		},
		{
			name: "invalid latitude order",
			bbox: &sensorentity.BoundingBox{
				Southwest: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -75.0},
				Northeast: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -74.0},
			},
			expectError: true,
			errorMsg:    "southwest latitude must be less than northeast latitude",
		},
		{
			name: "invalid longitude order",
			bbox: &sensorentity.BoundingBox{
				Southwest: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -74.0},
				Northeast: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -75.0},
			},
			expectError: true,
			errorMsg:    "southwest longitude must be less than northeast longitude",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			controller := NewSensorController(SensorControllerParams{
				Gateway: &MockSensorGateway{},
				Clock:   clockwork.NewFakeClock(),
				Logger:  log.NewStdLogger(os.Stdout),
			})

			err := controller.validateBoundingBox(tt.bbox)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// Helper function for tests
func stringPtr(s string) *string {
	return &s
}
