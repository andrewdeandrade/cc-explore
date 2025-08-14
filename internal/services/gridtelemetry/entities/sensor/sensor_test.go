package sensor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSensorType_Values(t *testing.T) {
	tests := []struct {
		name     string
		value    SensorType
		expected int32
	}{
		{"unspecified sensor type", SensorTypeUnspecified, 0},
		{"GPS tracker type", SensorTypeGPSTracker, 1},
		{"weather station type", SensorTypeWeatherStation, 2},
		{"vehicle tracker type", SensorTypeVehicleTracker, 3},
		{"IOT device type", SensorTypeIOTDevice, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, int32(tt.value))
		})
	}
}

func TestSensorStatus_Values(t *testing.T) {
	tests := []struct {
		name     string
		value    SensorStatus
		expected int32
	}{
		{"unspecified sensor status", SensorStatusUnspecified, 0},
		{"active sensor status", SensorStatusActive, 1},
		{"inactive sensor status", SensorStatusInactive, 2},
		{"maintenance sensor status", SensorStatusMaintenance, 3},
		{"error sensor status", SensorStatusError, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, int32(tt.value))
		})
	}
}

func TestSortOrder_Values(t *testing.T) {
	tests := []struct {
		name     string
		value    SortOrder
		expected int32
	}{
		{"unspecified sort order", SortOrderUnspecified, 0},
		{"ascending sort order", SortOrderAsc, 1},
		{"descending sort order", SortOrderDesc, 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, int32(tt.value))
		})
	}
}

func TestCoordinates_Structure(t *testing.T) {
	tests := []struct {
		name        string
		coordinates *Coordinates
		expectValid bool
	}{
		{
			name: "valid coordinates",
			coordinates: &Coordinates{
				Latitude:  37.7749,
				Longitude: -122.4194,
				Altitude:  100.5,
			},
			expectValid: true,
		},
		{
			name: "zero coordinates",
			coordinates: &Coordinates{
				Latitude:  0.0,
				Longitude: 0.0,
				Altitude:  0.0,
			},
			expectValid: true,
		},
		{
			name: "negative coordinates",
			coordinates: &Coordinates{
				Latitude:  -90.0,
				Longitude: -180.0,
				Altitude:  -100.0,
			},
			expectValid: true,
		},
		{
			name: "boundary coordinates",
			coordinates: &Coordinates{
				Latitude:  90.0,
				Longitude: 180.0,
				Altitude:  8848.86, // Mount Everest
			},
			expectValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.coordinates)
			if tt.expectValid {
				assert.IsType(t, float64(0), tt.coordinates.Latitude)
				assert.IsType(t, float64(0), tt.coordinates.Longitude)
				assert.IsType(t, float64(0), tt.coordinates.Altitude)
			}
		})
	}
}

func TestBoundingBox_Structure(t *testing.T) {
	tests := []struct {
		name        string
		boundingBox *BoundingBox
		expectValid bool
	}{
		{
			name: "valid bounding box",
			boundingBox: &BoundingBox{
				Southwest: &Coordinates{Latitude: 37.0, Longitude: -123.0, Altitude: 0},
				Northeast: &Coordinates{Latitude: 38.0, Longitude: -122.0, Altitude: 100},
			},
			expectValid: true,
		},
		{
			name: "zero area bounding box",
			boundingBox: &BoundingBox{
				Southwest: &Coordinates{Latitude: 37.0, Longitude: -122.0, Altitude: 0},
				Northeast: &Coordinates{Latitude: 37.0, Longitude: -122.0, Altitude: 0},
			},
			expectValid: true,
		},
		{
			name: "global bounding box",
			boundingBox: &BoundingBox{
				Southwest: &Coordinates{Latitude: -90.0, Longitude: -180.0, Altitude: 0},
				Northeast: &Coordinates{Latitude: 90.0, Longitude: 180.0, Altitude: 0},
			},
			expectValid: true,
		},
		{
			name: "nil coordinates",
			boundingBox: &BoundingBox{
				Southwest: nil,
				Northeast: nil,
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.boundingBox)
			if tt.expectValid {
				assert.NotNil(t, tt.boundingBox.Southwest)
				assert.NotNil(t, tt.boundingBox.Northeast)
			}
		})
	}
}

func TestRadiusSearch_Structure(t *testing.T) {
	tests := []struct {
		name         string
		radiusSearch *RadiusSearch
		expectValid  bool
	}{
		{
			name: "valid radius search",
			radiusSearch: &RadiusSearch{
				Center:       &Coordinates{Latitude: 37.7749, Longitude: -122.4194, Altitude: 0},
				RadiusMeters: 1000.0,
			},
			expectValid: true,
		},
		{
			name: "zero radius search",
			radiusSearch: &RadiusSearch{
				Center:       &Coordinates{Latitude: 37.7749, Longitude: -122.4194, Altitude: 0},
				RadiusMeters: 0.0,
			},
			expectValid: true,
		},
		{
			name: "large radius search",
			radiusSearch: &RadiusSearch{
				Center:       &Coordinates{Latitude: 0.0, Longitude: 0.0, Altitude: 0},
				RadiusMeters: 10000000.0, // 10,000 km
			},
			expectValid: true,
		},
		{
			name: "nil center",
			radiusSearch: &RadiusSearch{
				Center:       nil,
				RadiusMeters: 1000.0,
			},
			expectValid: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.radiusSearch)
			if tt.expectValid {
				assert.NotNil(t, tt.radiusSearch.Center)
				assert.GreaterOrEqual(t, tt.radiusSearch.RadiusMeters, 0.0)
			}
		})
	}
}

func TestPolygonSearch_Structure(t *testing.T) {
	tests := []struct {
		name           string
		polygonSearch  *PolygonSearch
		expectValid    bool
		expectedPoints int
	}{
		{
			name: "triangle polygon",
			polygonSearch: &PolygonSearch{
				Vertices: []*Coordinates{
					{Latitude: 0.0, Longitude: 0.0, Altitude: 0},
					{Latitude: 1.0, Longitude: 0.0, Altitude: 0},
					{Latitude: 0.5, Longitude: 1.0, Altitude: 0},
				},
			},
			expectValid:    true,
			expectedPoints: 3,
		},
		{
			name: "square polygon",
			polygonSearch: &PolygonSearch{
				Vertices: []*Coordinates{
					{Latitude: 0.0, Longitude: 0.0, Altitude: 0},
					{Latitude: 1.0, Longitude: 0.0, Altitude: 0},
					{Latitude: 1.0, Longitude: 1.0, Altitude: 0},
					{Latitude: 0.0, Longitude: 1.0, Altitude: 0},
				},
			},
			expectValid:    true,
			expectedPoints: 4,
		},
		{
			name: "empty polygon",
			polygonSearch: &PolygonSearch{
				Vertices: []*Coordinates{},
			},
			expectValid:    true,
			expectedPoints: 0,
		},
		{
			name: "single point polygon",
			polygonSearch: &PolygonSearch{
				Vertices: []*Coordinates{
					{Latitude: 37.7749, Longitude: -122.4194, Altitude: 0},
				},
			},
			expectValid:    true,
			expectedPoints: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.polygonSearch)
			assert.Equal(t, tt.expectedPoints, len(tt.polygonSearch.Vertices))
			
			if tt.expectValid && len(tt.polygonSearch.Vertices) > 0 {
				for i, vertex := range tt.polygonSearch.Vertices {
					assert.NotNil(t, vertex, "vertex %d should not be nil", i)
				}
			}
		})
	}
}

func TestSpatialQuery_Structure(t *testing.T) {
	tests := []struct {
		name               string
		spatialQuery       *SpatialQuery
		hasBoundingBox     bool
		hasRadiusSearch    bool
		hasPolygonSearch   bool
	}{
		{
			name: "bounding box query",
			spatialQuery: &SpatialQuery{
				BoundingBox: &BoundingBox{
					Southwest: &Coordinates{Latitude: 37.0, Longitude: -123.0, Altitude: 0},
					Northeast: &Coordinates{Latitude: 38.0, Longitude: -122.0, Altitude: 0},
				},
			},
			hasBoundingBox: true,
		},
		{
			name: "radius search query",
			spatialQuery: &SpatialQuery{
				RadiusSearch: &RadiusSearch{
					Center:       &Coordinates{Latitude: 37.7749, Longitude: -122.4194, Altitude: 0},
					RadiusMeters: 1000.0,
				},
			},
			hasRadiusSearch: true,
		},
		{
			name: "polygon search query",
			spatialQuery: &SpatialQuery{
				PolygonSearch: &PolygonSearch{
					Vertices: []*Coordinates{
						{Latitude: 0.0, Longitude: 0.0, Altitude: 0},
						{Latitude: 1.0, Longitude: 0.0, Altitude: 0},
						{Latitude: 0.5, Longitude: 1.0, Altitude: 0},
					},
				},
			},
			hasPolygonSearch: true,
		},
		{
			name: "empty spatial query",
			spatialQuery: &SpatialQuery{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.spatialQuery)
			
			if tt.hasBoundingBox {
				assert.NotNil(t, tt.spatialQuery.BoundingBox)
			} else {
				assert.Nil(t, tt.spatialQuery.BoundingBox)
			}
			
			if tt.hasRadiusSearch {
				assert.NotNil(t, tt.spatialQuery.RadiusSearch)
			} else {
				assert.Nil(t, tt.spatialQuery.RadiusSearch)
			}
			
			if tt.hasPolygonSearch {
				assert.NotNil(t, tt.spatialQuery.PolygonSearch)
			} else {
				assert.Nil(t, tt.spatialQuery.PolygonSearch)
			}
		})
	}
}

func TestSensor_Structure(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name   string
		sensor *Sensor
	}{
		{
			name: "complete sensor",
			sensor: &Sensor{
				ID:          "sensor-123",
				Name:        "Test Sensor",
				Description: "A test sensor for unit testing",
				Type:        SensorTypeGPSTracker,
				Status:      SensorStatusActive,
				Location: &Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
					Altitude:  100.5,
				},
				CreatedAt:       now,
				UpdatedAt:       now,
				LastSeen:        now,
				Metadata:        map[string]string{"key": "value", "environment": "test"},
				BatteryLevel:    85.5,
				FirmwareVersion: "v1.2.3",
				OwnerID:         "owner-456",
				Tenancy:         "test-tenant",
			},
		},
		{
			name: "minimal sensor",
			sensor: &Sensor{
				ID:       "minimal-sensor",
				Name:     "Minimal",
				Type:     SensorTypeUnspecified,
				Status:   SensorStatusUnspecified,
				Metadata: make(map[string]string),
			},
		},
		{
			name: "sensor with nil location",
			sensor: &Sensor{
				ID:       "no-location-sensor",
				Name:     "No Location Sensor",
				Location: nil,
				Metadata: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.sensor)
			assert.NotEmpty(t, tt.sensor.ID)
			assert.NotEmpty(t, tt.sensor.Name)
			
			// Type-check all fields
			assert.IsType(t, "", tt.sensor.ID)
			assert.IsType(t, "", tt.sensor.Name)
			assert.IsType(t, "", tt.sensor.Description)
			assert.IsType(t, SensorTypeUnspecified, tt.sensor.Type)
			assert.IsType(t, SensorStatusUnspecified, tt.sensor.Status)
			assert.IsType(t, time.Time{}, tt.sensor.CreatedAt)
			assert.IsType(t, time.Time{}, tt.sensor.UpdatedAt)
			assert.IsType(t, time.Time{}, tt.sensor.LastSeen)
			assert.IsType(t, 0.0, tt.sensor.BatteryLevel)
			assert.IsType(t, "", tt.sensor.FirmwareVersion)
			assert.IsType(t, "", tt.sensor.OwnerID)
			assert.IsType(t, "", tt.sensor.Tenancy)
		})
	}
}

func TestSensorUpdates_Structure(t *testing.T) {
	name := "Updated Name"
	description := "Updated Description"
	status := SensorStatusActive
	batteryLevel := 75.5
	firmwareVersion := "v2.0.0"
	
	tests := []struct {
		name    string
		updates *SensorUpdates
	}{
		{
			name: "complete sensor updates",
			updates: &SensorUpdates{
				ID:          "sensor-123",
				Name:        &name,
				Description: &description,
				Status:      &status,
				Location: &Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
				Metadata:        map[string]string{"updated": "true"},
				BatteryLevel:    &batteryLevel,
				FirmwareVersion: &firmwareVersion,
			},
		},
		{
			name: "partial sensor updates",
			updates: &SensorUpdates{
				ID:   "sensor-456",
				Name: &name,
			},
		},
		{
			name: "empty sensor updates",
			updates: &SensorUpdates{
				ID: "sensor-789",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.updates)
			assert.NotEmpty(t, tt.updates.ID)
			
			// Verify pointer fields can be nil or point to correct types
			if tt.updates.Name != nil {
				assert.IsType(t, "", *tt.updates.Name)
			}
			if tt.updates.Description != nil {
				assert.IsType(t, "", *tt.updates.Description)
			}
			if tt.updates.Status != nil {
				assert.IsType(t, SensorStatusUnspecified, *tt.updates.Status)
			}
			if tt.updates.BatteryLevel != nil {
				assert.IsType(t, 0.0, *tt.updates.BatteryLevel)
			}
			if tt.updates.FirmwareVersion != nil {
				assert.IsType(t, "", *tt.updates.FirmwareVersion)
			}
		})
	}
}