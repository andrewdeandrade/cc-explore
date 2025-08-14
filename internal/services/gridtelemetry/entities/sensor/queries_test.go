package sensor

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestSensorFilters_Structure(t *testing.T) {
	now := time.Now()
	
	tests := []struct {
		name    string
		filters *SensorFilters
	}{
		{
			name: "complete filters",
			filters: &SensorFilters{
				OwnerID:      "owner-123",
				Statuses:     []SensorStatus{SensorStatusActive, SensorStatusInactive},
				Types:        []SensorType{SensorTypeGPSTracker, SensorTypeWeatherStation},
				BoundingBox: &BoundingBox{
					Southwest: &Coordinates{Latitude: 37.0, Longitude: -123.0, Altitude: 0},
					Northeast: &Coordinates{Latitude: 38.0, Longitude: -122.0, Altitude: 0},
				},
				NamePrefix:   "Test",
				UpdatedAfter: now,
				SortBy:       "created_at",
				SortOrder:    SortOrderDesc,
				PageSize:     50,
				PageToken:    "next-page-token",
			},
		},
		{
			name: "minimal filters",
			filters: &SensorFilters{
				OwnerID:   "owner-456",
				PageSize:  10,
				SortOrder: SortOrderAsc,
			},
		},
		{
			name: "empty filters",
			filters: &SensorFilters{},
		},
		{
			name: "filters with single status",
			filters: &SensorFilters{
				Statuses: []SensorStatus{SensorStatusActive},
			},
		},
		{
			name: "filters with multiple types",
			filters: &SensorFilters{
				Types: []SensorType{
					SensorTypeGPSTracker,
					SensorTypeWeatherStation,
					SensorTypeVehicleTracker,
					SensorTypeIOTDevice,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.filters)
			
			// Type-check all fields
			assert.IsType(t, "", tt.filters.OwnerID)
			assert.IsType(t, []SensorStatus{}, tt.filters.Statuses)
			assert.IsType(t, []SensorType{}, tt.filters.Types)
			assert.IsType(t, "", tt.filters.NamePrefix)
			assert.IsType(t, time.Time{}, tt.filters.UpdatedAfter)
			assert.IsType(t, "", tt.filters.SortBy)
			assert.IsType(t, SortOrderUnspecified, tt.filters.SortOrder)
			assert.IsType(t, int32(0), tt.filters.PageSize)
			assert.IsType(t, "", tt.filters.PageToken)
		})
	}
}

func TestSensorFilters_StatusesSlice(t *testing.T) {
	tests := []struct {
		name            string
		statuses        []SensorStatus
		expectedLength  int
		expectedContent []SensorStatus
	}{
		{
			name:            "empty statuses slice",
			statuses:        []SensorStatus{},
			expectedLength:  0,
			expectedContent: []SensorStatus{},
		},
		{
			name:            "single status",
			statuses:        []SensorStatus{SensorStatusActive},
			expectedLength:  1,
			expectedContent: []SensorStatus{SensorStatusActive},
		},
		{
			name: "multiple statuses",
			statuses: []SensorStatus{
				SensorStatusActive,
				SensorStatusInactive,
				SensorStatusMaintenance,
			},
			expectedLength: 3,
			expectedContent: []SensorStatus{
				SensorStatusActive,
				SensorStatusInactive,
				SensorStatusMaintenance,
			},
		},
		{
			name: "all statuses",
			statuses: []SensorStatus{
				SensorStatusUnspecified,
				SensorStatusActive,
				SensorStatusInactive,
				SensorStatusMaintenance,
				SensorStatusError,
			},
			expectedLength: 5,
			expectedContent: []SensorStatus{
				SensorStatusUnspecified,
				SensorStatusActive,
				SensorStatusInactive,
				SensorStatusMaintenance,
				SensorStatusError,
			},
		},
		{
			name: "duplicate statuses",
			statuses: []SensorStatus{
				SensorStatusActive,
				SensorStatusActive,
				SensorStatusInactive,
			},
			expectedLength: 3,
			expectedContent: []SensorStatus{
				SensorStatusActive,
				SensorStatusActive,
				SensorStatusInactive,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := &SensorFilters{
				Statuses: tt.statuses,
			}
			
			assert.Equal(t, tt.expectedLength, len(filters.Statuses))
			assert.Equal(t, tt.expectedContent, filters.Statuses)
		})
	}
}

func TestSensorFilters_TypesSlice(t *testing.T) {
	tests := []struct {
		name            string
		types           []SensorType
		expectedLength  int
		expectedContent []SensorType
	}{
		{
			name:            "empty types slice",
			types:           []SensorType{},
			expectedLength:  0,
			expectedContent: []SensorType{},
		},
		{
			name:            "single type",
			types:           []SensorType{SensorTypeGPSTracker},
			expectedLength:  1,
			expectedContent: []SensorType{SensorTypeGPSTracker},
		},
		{
			name: "multiple types",
			types: []SensorType{
				SensorTypeGPSTracker,
				SensorTypeWeatherStation,
				SensorTypeVehicleTracker,
			},
			expectedLength: 3,
			expectedContent: []SensorType{
				SensorTypeGPSTracker,
				SensorTypeWeatherStation,
				SensorTypeVehicleTracker,
			},
		},
		{
			name: "all types",
			types: []SensorType{
				SensorTypeUnspecified,
				SensorTypeGPSTracker,
				SensorTypeWeatherStation,
				SensorTypeVehicleTracker,
				SensorTypeIOTDevice,
			},
			expectedLength: 5,
			expectedContent: []SensorType{
				SensorTypeUnspecified,
				SensorTypeGPSTracker,
				SensorTypeWeatherStation,
				SensorTypeVehicleTracker,
				SensorTypeIOTDevice,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := &SensorFilters{
				Types: tt.types,
			}
			
			assert.Equal(t, tt.expectedLength, len(filters.Types))
			assert.Equal(t, tt.expectedContent, filters.Types)
		})
	}
}

func TestSensorFilters_BoundingBoxField(t *testing.T) {
	tests := []struct {
		name               string
		boundingBox        *BoundingBox
		expectValid        bool
		expectNotNil       bool
	}{
		{
			name: "valid bounding box",
			boundingBox: &BoundingBox{
				Southwest: &Coordinates{Latitude: 37.0, Longitude: -123.0, Altitude: 0},
				Northeast: &Coordinates{Latitude: 38.0, Longitude: -122.0, Altitude: 0},
			},
			expectValid:  true,
			expectNotNil: true,
		},
		{
			name:               "nil bounding box",
			boundingBox:        nil,
			expectValid:        true,
			expectNotNil:       false,
		},
		{
			name: "bounding box with nil coordinates",
			boundingBox: &BoundingBox{
				Southwest: nil,
				Northeast: nil,
			},
			expectValid:  false,
			expectNotNil: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := &SensorFilters{
				BoundingBox: tt.boundingBox,
			}
			
			if tt.expectNotNil {
				assert.NotNil(t, filters.BoundingBox)
				if tt.expectValid {
					assert.NotNil(t, filters.BoundingBox.Southwest)
					assert.NotNil(t, filters.BoundingBox.Northeast)
				}
			} else {
				assert.Nil(t, filters.BoundingBox)
			}
		})
	}
}

func TestSensorFilters_PaginationFields(t *testing.T) {
	tests := []struct {
		name              string
		pageSize          int32
		pageToken         string
		expectValidSize   bool
		expectValidToken  bool
	}{
		{
			name:              "valid pagination",
			pageSize:          50,
			pageToken:         "eyJpZCI6IjEyMyJ9",
			expectValidSize:   true,
			expectValidToken:  true,
		},
		{
			name:              "zero page size",
			pageSize:          0,
			pageToken:         "",
			expectValidSize:   true, // Zero is valid (means no limit or default)
			expectValidToken:  true, // Empty token is valid (first page)
		},
		{
			name:              "negative page size",
			pageSize:          -10,
			pageToken:         "token",
			expectValidSize:   false, // Negative page size should be invalid
			expectValidToken:  true,
		},
		{
			name:              "large page size",
			pageSize:          1000,
			pageToken:         "large-page-token",
			expectValidSize:   true,
			expectValidToken:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := &SensorFilters{
				PageSize:  tt.pageSize,
				PageToken: tt.pageToken,
			}
			
			assert.Equal(t, tt.pageSize, filters.PageSize)
			assert.Equal(t, tt.pageToken, filters.PageToken)
			
			if tt.expectValidSize {
				assert.GreaterOrEqual(t, filters.PageSize, int32(0))
			}
		})
	}
}

func TestSensorFilters_SortingFields(t *testing.T) {
	tests := []struct {
		name           string
		sortBy         string
		sortOrder      SortOrder
		expectValidBy  bool
		expectValidOrder bool
	}{
		{
			name:             "valid sorting by created_at desc",
			sortBy:           "created_at",
			sortOrder:        SortOrderDesc,
			expectValidBy:    true,
			expectValidOrder: true,
		},
		{
			name:             "valid sorting by name asc",
			sortBy:           "name",
			sortOrder:        SortOrderAsc,
			expectValidBy:    true,
			expectValidOrder: true,
		},
		{
			name:             "empty sort by with unspecified order",
			sortBy:           "",
			sortOrder:        SortOrderUnspecified,
			expectValidBy:    true,
			expectValidOrder: true,
		},
		{
			name:             "valid sort by with unspecified order",
			sortBy:           "updated_at",
			sortOrder:        SortOrderUnspecified,
			expectValidBy:    true,
			expectValidOrder: true,
		},
		{
			name:             "complex sort field",
			sortBy:           "location.latitude",
			sortOrder:        SortOrderAsc,
			expectValidBy:    true,
			expectValidOrder: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			filters := &SensorFilters{
				SortBy:    tt.sortBy,
				SortOrder: tt.sortOrder,
			}
			
			assert.Equal(t, tt.sortBy, filters.SortBy)
			assert.Equal(t, tt.sortOrder, filters.SortOrder)
			
			// Verify sort order is within valid range
			assert.GreaterOrEqual(t, int32(filters.SortOrder), int32(0))
			assert.LessOrEqual(t, int32(filters.SortOrder), int32(2))
		})
	}
}

func TestSensorListResult_Structure(t *testing.T) {
	sensor1 := &Sensor{
		ID:   "sensor-1",
		Name: "Sensor One",
		Type: SensorTypeGPSTracker,
	}
	sensor2 := &Sensor{
		ID:   "sensor-2", 
		Name: "Sensor Two",
		Type: SensorTypeWeatherStation,
	}

	tests := []struct {
		name   string
		result *SensorListResult
	}{
		{
			name: "complete result with sensors",
			result: &SensorListResult{
				Sensors:       []*Sensor{sensor1, sensor2},
				NextPageToken: "next-token-123",
				TotalCount:    100,
				HasMore:       true,
			},
		},
		{
			name: "empty result",
			result: &SensorListResult{
				Sensors:       []*Sensor{},
				NextPageToken: "",
				TotalCount:    0,
				HasMore:       false,
			},
		},
		{
			name: "single sensor result",
			result: &SensorListResult{
				Sensors:       []*Sensor{sensor1},
				NextPageToken: "",
				TotalCount:    1,
				HasMore:       false,
			},
		},
		{
			name: "result with nil sensors slice",
			result: &SensorListResult{
				Sensors:       nil,
				NextPageToken: "",
				TotalCount:    0,
				HasMore:       false,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.result)
			
			// Type-check all fields
			assert.IsType(t, []*Sensor{}, tt.result.Sensors)
			assert.IsType(t, "", tt.result.NextPageToken)
			assert.IsType(t, int64(0), tt.result.TotalCount)
			assert.IsType(t, false, tt.result.HasMore)
			
			// Validate constraints
			assert.GreaterOrEqual(t, tt.result.TotalCount, int64(0))
			
			// If sensors are present, validate they're not nil
			if tt.result.Sensors != nil {
				for i, sensor := range tt.result.Sensors {
					assert.NotNil(t, sensor, "sensor at index %d should not be nil", i)
				}
			}
		})
	}
}

func TestSensorListResult_ConsistencyChecks(t *testing.T) {
	tests := []struct {
		name              string
		result            *SensorListResult
		expectConsistent  bool
		description       string
	}{
		{
			name: "consistent result with hasMore true",
			result: &SensorListResult{
				Sensors:       []*Sensor{{ID: "1"}, {ID: "2"}},
				NextPageToken: "token",
				TotalCount:    10,
				HasMore:       true,
			},
			expectConsistent: true,
			description:      "has sensors, next token, and more data available",
		},
		{
			name: "consistent result with hasMore false",
			result: &SensorListResult{
				Sensors:       []*Sensor{{ID: "1"}},
				NextPageToken: "",
				TotalCount:    1,
				HasMore:       false,
			},
			expectConsistent: true,
			description:      "has sensors but no more data",
		},
		{
			name: "consistent empty result",
			result: &SensorListResult{
				Sensors:       []*Sensor{},
				NextPageToken: "",
				TotalCount:    0,
				HasMore:       false,
			},
			expectConsistent: true,
			description:      "no sensors and no more data",
		},
		{
			name: "potentially inconsistent result",
			result: &SensorListResult{
				Sensors:       []*Sensor{},
				NextPageToken: "token",
				TotalCount:    0,
				HasMore:       true,
			},
			expectConsistent: false,
			description:      "no sensors but claims more data available",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.result
			
			// Basic structure validation
			assert.NotNil(t, result)
			assert.GreaterOrEqual(t, result.TotalCount, int64(0))
			
			// Check consistency patterns
			if tt.expectConsistent {
				if len(result.Sensors) == 0 && result.TotalCount == 0 {
					// Empty result should not have next token or hasMore
					assert.Empty(t, result.NextPageToken, "empty result should not have next token")
					assert.False(t, result.HasMore, "empty result should not have more data")
				}
				
				if result.HasMore {
					// If there's more data, total count should be greater than current sensors
					assert.Greater(t, result.TotalCount, int64(len(result.Sensors)),
						"total count should exceed current sensors when hasMore is true")
				}
			}
		})
	}
}