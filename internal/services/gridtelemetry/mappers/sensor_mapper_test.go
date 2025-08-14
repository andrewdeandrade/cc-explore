package mappers

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	sensorentity "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
)

func TestProtoToEntity(t *testing.T) {
	tests := []struct {
		name     string
		req      *pb.CreateSensorRequest
		expected *sensorentity.Sensor
	}{
		{
			name: "complete sensor request",
			req: &pb.CreateSensorRequest{
				Name:        "Test Sensor",
				Description: "A test sensor",
				Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				Location: &pb.Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
				Metadata: map[string]string{
					"key1": "value1",
					"key2": "value2",
				},
				OwnerId: "owner123",
			},
			expected: &sensorentity.Sensor{
				Name:        "Test Sensor",
				Description: "A test sensor",
				Type:        sensorentity.SensorType(pb.SensorType_SENSOR_TYPE_GPS_TRACKER),
				Location: &sensorentity.Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
				Metadata: map[string]string{
					"key1": "value1",
					"key2": "value2",
				},
				OwnerID: "owner123",
			},
		},
		{
			name: "minimal sensor request",
			req: &pb.CreateSensorRequest{
				Name: "Minimal Sensor",
				Type: pb.SensorType_SENSOR_TYPE_WEATHER_STATION,
				Location: &pb.Coordinates{
					Latitude:  0.0,
					Longitude: 0.0,
					Altitude:  0.0,
				},
				OwnerId: "owner456",
			},
			expected: &sensorentity.Sensor{
				Name: "Minimal Sensor",
				Type: sensorentity.SensorType(pb.SensorType_SENSOR_TYPE_WEATHER_STATION),
				Location: &sensorentity.Coordinates{
					Latitude:  0.0,
					Longitude: 0.0,
					Altitude:  0.0,
				},
				OwnerID: "owner456",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProtoToEntity(tt.req)
			assert.Equal(t, tt.expected.Name, result.Name)
			assert.Equal(t, tt.expected.Description, result.Description)
			assert.Equal(t, tt.expected.Type, result.Type)
			assert.Equal(t, tt.expected.Location.Latitude, result.Location.Latitude)
			assert.Equal(t, tt.expected.Location.Longitude, result.Location.Longitude)
			assert.Equal(t, tt.expected.Location.Altitude, result.Location.Altitude)
			assert.Equal(t, tt.expected.Metadata, result.Metadata)
			assert.Equal(t, tt.expected.OwnerID, result.OwnerID)
		})
	}
}

func TestEntityToProto(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name         string
		sensorEntity *sensorentity.Sensor
		expected     *pb.Sensor
	}{
		{
			name: "complete sensor entity",
			sensorEntity: &sensorentity.Sensor{
				ID:          "sensor123",
				Name:        "Test Sensor",
				Description: "A test sensor",
				Type:        sensorentity.SensorTypeGPSTracker,
				Status:      sensorentity.SensorStatusActive,
				Location: &sensorentity.Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
				CreatedAt:       now,
				UpdatedAt:       now,
				LastSeen:        now,
				Metadata:        map[string]string{"key": "value"},
				BatteryLevel:    85.5,
				FirmwareVersion: "1.2.3",
				OwnerID:         "owner123",
			},
			expected: &pb.Sensor{
				Id:          "sensor123",
				Name:        "Test Sensor",
				Description: "A test sensor",
				Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				Status:      pb.SensorStatus_SENSOR_STATUS_ACTIVE,
				Location: &pb.Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
				CreatedAt:       timestamppb.New(now),
				UpdatedAt:       timestamppb.New(now),
				LastSeen:        timestamppb.New(now),
				Metadata:        map[string]string{"key": "value"},
				BatteryLevel:    85.5,
				FirmwareVersion: "1.2.3",
				OwnerId:         "owner123",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EntityToProto(tt.sensorEntity)
			assert.Equal(t, tt.expected.Id, result.Id)
			assert.Equal(t, tt.expected.Name, result.Name)
			assert.Equal(t, tt.expected.Description, result.Description)
			assert.Equal(t, tt.expected.Type, result.Type)
			assert.Equal(t, tt.expected.Status, result.Status)
			assert.Equal(t, tt.expected.Location.Latitude, result.Location.Latitude)
			assert.Equal(t, tt.expected.Location.Longitude, result.Location.Longitude)
			assert.Equal(t, tt.expected.Location.Altitude, result.Location.Altitude)
			assert.Equal(t, tt.expected.Metadata, result.Metadata)
			assert.Equal(t, tt.expected.BatteryLevel, result.BatteryLevel)
			assert.Equal(t, tt.expected.FirmwareVersion, result.FirmwareVersion)
			assert.Equal(t, tt.expected.OwnerId, result.OwnerId)
		})
	}
}

func TestProtoUpdateToEntity(t *testing.T) {
	tests := []struct {
		name     string
		req      *pb.UpdateSensorRequest
		expected *sensorentity.SensorUpdates
	}{
		{
			name: "complete update request",
			req: &pb.UpdateSensorRequest{
				Id:              "sensor123",
				Name:            "Updated Name",
				Description:     "Updated Description",
				Status:          pb.SensorStatus_SENSOR_STATUS_MAINTENANCE,
				BatteryLevel:    75.0,
				FirmwareVersion: "2.0.0",
				Location: &pb.Coordinates{
					Latitude:  41.0,
					Longitude: -75.0,
					Altitude:  20.0,
				},
				Metadata: map[string]string{"updated": "true"},
			},
			expected: &sensorentity.SensorUpdates{
				ID:              "sensor123",
				Name:            stringPtr("Updated Name"),
				Description:     stringPtr("Updated Description"),
				Status:          sensorStatusPtr(sensorentity.SensorStatusMaintenance),
				BatteryLevel:    float64Ptr(75.0),
				FirmwareVersion: stringPtr("2.0.0"),
				Location: &sensorentity.Coordinates{
					Latitude:  41.0,
					Longitude: -75.0,
					Altitude:  20.0,
				},
				Metadata: map[string]string{"updated": "true"},
			},
		},
		{
			name: "partial update request - name only",
			req: &pb.UpdateSensorRequest{
				Id:   "sensor456",
				Name: "New Name",
			},
			expected: &sensorentity.SensorUpdates{
				ID:     "sensor456",
				Name:   stringPtr("New Name"),
				Status: sensorStatusPtr(sensorentity.SensorStatus(pb.SensorStatus_SENSOR_STATUS_UNSPECIFIED)),
			},
		},
		{
			name: "empty string fields should return nil pointers",
			req: &pb.UpdateSensorRequest{
				Id:              "sensor789",
				Name:            "",
				Description:     "",
				FirmwareVersion: "",
				BatteryLevel:    0,
			},
			expected: &sensorentity.SensorUpdates{
				ID:              "sensor789",
				Name:            nil,
				Description:     nil,
				FirmwareVersion: nil,
				BatteryLevel:    nil,
				Status:          sensorStatusPtr(sensorentity.SensorStatus(pb.SensorStatus_SENSOR_STATUS_UNSPECIFIED)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProtoUpdateToEntity(tt.req)
			assert.Equal(t, tt.expected.ID, result.ID)
			assert.Equal(t, tt.expected.Name, result.Name)
			assert.Equal(t, tt.expected.Description, result.Description)
			assert.Equal(t, tt.expected.Status, result.Status)
			assert.Equal(t, tt.expected.BatteryLevel, result.BatteryLevel)
			assert.Equal(t, tt.expected.FirmwareVersion, result.FirmwareVersion)
			assert.Equal(t, tt.expected.Metadata, result.Metadata)
			if tt.expected.Location != nil {
				assert.Equal(t, tt.expected.Location.Latitude, result.Location.Latitude)
				assert.Equal(t, tt.expected.Location.Longitude, result.Location.Longitude)
				assert.Equal(t, tt.expected.Location.Altitude, result.Location.Altitude)
			} else {
				assert.Nil(t, result.Location)
			}
		})
	}
}

func TestProtoLocationUpdateToEntity(t *testing.T) {
	tests := []struct {
		name     string
		req      *pb.UpdateSensorLocationRequest
		expected *sensorentity.SensorUpdates
	}{
		{
			name: "location update with battery level",
			req: &pb.UpdateSensorLocationRequest{
				Id: "sensor123",
				Location: &pb.Coordinates{
					Latitude:  42.0,
					Longitude: -76.0,
					Altitude:  30.0,
				},
				BatteryLevel: 90.0,
			},
			expected: &sensorentity.SensorUpdates{
				ID: "sensor123",
				Location: &sensorentity.Coordinates{
					Latitude:  42.0,
					Longitude: -76.0,
					Altitude:  30.0,
				},
				BatteryLevel: float64Ptr(90.0),
			},
		},
		{
			name: "location update without battery level",
			req: &pb.UpdateSensorLocationRequest{
				Id: "sensor456",
				Location: &pb.Coordinates{
					Latitude:  43.0,
					Longitude: -77.0,
					Altitude:  40.0,
				},
				BatteryLevel: 0, // Should not be included
			},
			expected: &sensorentity.SensorUpdates{
				ID: "sensor456",
				Location: &sensorentity.Coordinates{
					Latitude:  43.0,
					Longitude: -77.0,
					Altitude:  40.0,
				},
				BatteryLevel: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProtoLocationUpdateToEntity(tt.req)
			assert.Equal(t, tt.expected.ID, result.ID)
			assert.Equal(t, tt.expected.Location.Latitude, result.Location.Latitude)
			assert.Equal(t, tt.expected.Location.Longitude, result.Location.Longitude)
			assert.Equal(t, tt.expected.Location.Altitude, result.Location.Altitude)
			assert.Equal(t, tt.expected.BatteryLevel, result.BatteryLevel)
		})
	}
}

func TestProtoFiltersToEntity(t *testing.T) {
	updateTime := time.Now()
	tests := []struct {
		name     string
		req      *pb.ListSensorsRequest
		expected *sensorentity.SensorFilters
	}{
		{
			name: "complete filters request",
			req: &pb.ListSensorsRequest{
				OwnerId:      "owner123",
				NamePrefix:   "Test",
				UpdatedAfter: timestamppb.New(updateTime),
				SortBy:       "name",
				SortOrder:    pb.SortOrder_SORT_ORDER_ASC,
				Statuses:     []pb.SensorStatus{pb.SensorStatus_SENSOR_STATUS_ACTIVE, pb.SensorStatus_SENSOR_STATUS_INACTIVE},
				Types:        []pb.SensorType{pb.SensorType_SENSOR_TYPE_GPS_TRACKER},
				BoundingBox: &pb.BoundingBox{
					Southwest: &pb.Coordinates{Latitude: 40.0, Longitude: -75.0},
					Northeast: &pb.Coordinates{Latitude: 41.0, Longitude: -74.0},
				},
				Pagination: &pb.PaginationRequest{
					PageSize:  20,
					PageToken: "token123",
				},
			},
			expected: &sensorentity.SensorFilters{
				OwnerID:      "owner123",
				NamePrefix:   "Test",
				UpdatedAfter: updateTime,
				SortBy:       "name",
				SortOrder:    sensorentity.SortOrderAsc,
				Statuses:     []sensorentity.SensorStatus{sensorentity.SensorStatusActive, sensorentity.SensorStatusInactive},
				Types:        []sensorentity.SensorType{sensorentity.SensorTypeGPSTracker},
				BoundingBox: &sensorentity.BoundingBox{
					Southwest: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0},
					Northeast: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0},
				},
				PageSize:  20,
				PageToken: "token123",
			},
		},
		{
			name: "minimal filters request",
			req:  &pb.ListSensorsRequest{},
			expected: &sensorentity.SensorFilters{
				UpdatedAfter: time.Unix(0, 0).UTC(), // Default time from AsTime()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProtoFiltersToEntity(tt.req)
			assert.Equal(t, tt.expected.OwnerID, result.OwnerID)
			assert.Equal(t, tt.expected.NamePrefix, result.NamePrefix)
			assert.Equal(t, tt.expected.SortBy, result.SortBy)
			assert.Equal(t, tt.expected.SortOrder, result.SortOrder)
			assert.Equal(t, tt.expected.Statuses, result.Statuses)
			assert.Equal(t, tt.expected.Types, result.Types)
			assert.Equal(t, tt.expected.PageSize, result.PageSize)
			assert.Equal(t, tt.expected.PageToken, result.PageToken)

			if tt.expected.BoundingBox != nil {
				assert.NotNil(t, result.BoundingBox)
				assert.Equal(t, tt.expected.BoundingBox.Southwest.Latitude, result.BoundingBox.Southwest.Latitude)
				assert.Equal(t, tt.expected.BoundingBox.Southwest.Longitude, result.BoundingBox.Southwest.Longitude)
				assert.Equal(t, tt.expected.BoundingBox.Northeast.Latitude, result.BoundingBox.Northeast.Latitude)
				assert.Equal(t, tt.expected.BoundingBox.Northeast.Longitude, result.BoundingBox.Northeast.Longitude)
			} else {
				assert.Nil(t, result.BoundingBox)
			}
		})
	}
}

func TestProtoSpatialQueryToEntity(t *testing.T) {
	tests := []struct {
		name     string
		req      *pb.SearchSensorsRequest
		expected *sensorentity.SpatialQuery
	}{
		{
			name: "bounding box query",
			req: &pb.SearchSensorsRequest{
				Query: &pb.SearchSensorsRequest_BoundingBox{
					BoundingBox: &pb.BoundingBox{
						Southwest: &pb.Coordinates{Latitude: 40.0, Longitude: -75.0},
						Northeast: &pb.Coordinates{Latitude: 41.0, Longitude: -74.0},
					},
				},
			},
			expected: &sensorentity.SpatialQuery{
				BoundingBox: &sensorentity.BoundingBox{
					Southwest: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0},
					Northeast: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0},
				},
			},
		},
		{
			name: "radius search query",
			req: &pb.SearchSensorsRequest{
				Query: &pb.SearchSensorsRequest_RadiusSearch{
					RadiusSearch: &pb.RadiusSearch{
						Center: &pb.Coordinates{
							Latitude:  40.7128,
							Longitude: -74.0060,
						},
						RadiusMeters: 1000,
					},
				},
			},
			expected: &sensorentity.SpatialQuery{
				RadiusSearch: &sensorentity.RadiusSearch{
					Center: &sensorentity.Coordinates{
						Latitude:  40.7128,
						Longitude: -74.0060,
					},
					RadiusMeters: 1000,
				},
			},
		},
		{
			name: "polygon search query",
			req: &pb.SearchSensorsRequest{
				Query: &pb.SearchSensorsRequest_PolygonSearch{
					PolygonSearch: &pb.PolygonSearch{
						Vertices: []*pb.Coordinates{
							{Latitude: 40.0, Longitude: -75.0},
							{Latitude: 41.0, Longitude: -75.0},
							{Latitude: 41.0, Longitude: -74.0},
						},
					},
				},
			},
			expected: &sensorentity.SpatialQuery{
				PolygonSearch: &sensorentity.PolygonSearch{
					Vertices: []*sensorentity.Coordinates{
						{Latitude: 40.0, Longitude: -75.0},
						{Latitude: 41.0, Longitude: -75.0},
						{Latitude: 41.0, Longitude: -74.0},
					},
				},
			},
		},
		{
			name:     "empty query",
			req:      &pb.SearchSensorsRequest{},
			expected: &sensorentity.SpatialQuery{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ProtoSpatialQueryToEntity(tt.req)

			if tt.expected.BoundingBox != nil {
				assert.NotNil(t, result.BoundingBox)
				assert.Equal(t, tt.expected.BoundingBox.Southwest.Latitude, result.BoundingBox.Southwest.Latitude)
				assert.Equal(t, tt.expected.BoundingBox.Southwest.Longitude, result.BoundingBox.Southwest.Longitude)
				assert.Equal(t, tt.expected.BoundingBox.Northeast.Latitude, result.BoundingBox.Northeast.Latitude)
				assert.Equal(t, tt.expected.BoundingBox.Northeast.Longitude, result.BoundingBox.Northeast.Longitude)
			} else {
				assert.Nil(t, result.BoundingBox)
			}

			if tt.expected.RadiusSearch != nil {
				assert.NotNil(t, result.RadiusSearch)
				assert.Equal(t, tt.expected.RadiusSearch.Center.Latitude, result.RadiusSearch.Center.Latitude)
				assert.Equal(t, tt.expected.RadiusSearch.Center.Longitude, result.RadiusSearch.Center.Longitude)
				assert.Equal(t, tt.expected.RadiusSearch.RadiusMeters, result.RadiusSearch.RadiusMeters)
			} else {
				assert.Nil(t, result.RadiusSearch)
			}

			if tt.expected.PolygonSearch != nil {
				assert.NotNil(t, result.PolygonSearch)
				assert.Len(t, result.PolygonSearch.Vertices, len(tt.expected.PolygonSearch.Vertices))
				for i, expectedVertex := range tt.expected.PolygonSearch.Vertices {
					assert.Equal(t, expectedVertex.Latitude, result.PolygonSearch.Vertices[i].Latitude)
					assert.Equal(t, expectedVertex.Longitude, result.PolygonSearch.Vertices[i].Longitude)
				}
			} else {
				assert.Nil(t, result.PolygonSearch)
			}
		})
	}
}

func TestEntityListToProto(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name     string
		result   *sensorentity.SensorListResult
		expected *pb.SensorList
	}{
		{
			name: "sensor list with pagination",
			result: &sensorentity.SensorListResult{
				Sensors: []*sensorentity.Sensor{
					{
						ID:       "sensor1",
						Name:     "Sensor 1",
						Type:     sensorentity.SensorTypeGPSTracker,
						Status:   sensorentity.SensorStatusActive,
						Location: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0, Altitude: 0},
						CreatedAt: now,
						UpdatedAt: now,
						LastSeen:  now,
						OwnerID:   "owner1",
					},
					{
						ID:       "sensor2",
						Name:     "Sensor 2",
						Type:     sensorentity.SensorTypeWeatherStation,
						Status:   sensorentity.SensorStatusInactive,
						Location: &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0, Altitude: 10},
						CreatedAt: now,
						UpdatedAt: now,
						LastSeen:  now,
						OwnerID:   "owner2",
					},
				},
				NextPageToken: "next123",
				TotalCount:    100,
				HasMore:       true,
			},
			expected: &pb.SensorList{
				Sensors: []*pb.Sensor{
					{
						Id:          "sensor1",
						Name:        "Sensor 1",
						Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
						Status:      pb.SensorStatus_SENSOR_STATUS_ACTIVE,
						Location:    &pb.Coordinates{Latitude: 40.0, Longitude: -75.0, Altitude: 0},
						CreatedAt:   timestamppb.New(now),
						UpdatedAt:   timestamppb.New(now),
						LastSeen:    timestamppb.New(now),
						OwnerId:     "owner1",
					},
					{
						Id:          "sensor2",
						Name:        "Sensor 2",
						Type:        pb.SensorType_SENSOR_TYPE_WEATHER_STATION,
						Status:      pb.SensorStatus_SENSOR_STATUS_INACTIVE,
						Location:    &pb.Coordinates{Latitude: 41.0, Longitude: -74.0, Altitude: 10},
						CreatedAt:   timestamppb.New(now),
						UpdatedAt:   timestamppb.New(now),
						LastSeen:    timestamppb.New(now),
						OwnerId:     "owner2",
					},
				},
				Pagination: &pb.PaginationResponse{
					NextPageToken: "next123",
					TotalCount:    100,
					HasMore:       true,
				},
			},
		},
		{
			name: "empty sensor list",
			result: &sensorentity.SensorListResult{
				Sensors:    []*sensorentity.Sensor{},
				TotalCount: 0,
				HasMore:    false,
			},
			expected: &pb.SensorList{
				Sensors: []*pb.Sensor{},
				Pagination: &pb.PaginationResponse{
					TotalCount: 0,
					HasMore:    false,
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := EntityListToProto(tt.result)
			assert.Len(t, result.Sensors, len(tt.expected.Sensors))
			assert.Equal(t, tt.expected.Pagination.NextPageToken, result.Pagination.NextPageToken)
			assert.Equal(t, tt.expected.Pagination.TotalCount, result.Pagination.TotalCount)
			assert.Equal(t, tt.expected.Pagination.HasMore, result.Pagination.HasMore)

			for i, expectedSensor := range tt.expected.Sensors {
				assert.Equal(t, expectedSensor.Id, result.Sensors[i].Id)
				assert.Equal(t, expectedSensor.Name, result.Sensors[i].Name)
				assert.Equal(t, expectedSensor.Type, result.Sensors[i].Type)
				assert.Equal(t, expectedSensor.Status, result.Sensors[i].Status)
				assert.Equal(t, expectedSensor.OwnerId, result.Sensors[i].OwnerId)
			}
		})
	}
}

func TestStringPointer(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected *string
	}{
		{
			name:     "non-empty string",
			input:    "test",
			expected: stringPtr("test"),
		},
		{
			name:     "empty string",
			input:    "",
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := stringPointer(tt.input)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
				assert.Equal(t, *tt.expected, *result)
			}
		})
	}
}

func TestFloat64Pointer(t *testing.T) {
	tests := []struct {
		name     string
		input    float64
		expected *float64
	}{
		{
			name:     "non-zero float",
			input:    42.5,
			expected: float64Ptr(42.5),
		},
		{
			name:     "zero float",
			input:    0.0,
			expected: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := float64Pointer(tt.input)
			if tt.expected == nil {
				assert.Nil(t, result)
			} else {
				assert.NotNil(t, result)
				assert.Equal(t, *tt.expected, *result)
			}
		})
	}
}

func TestSafeInt64ToInt32(t *testing.T) {
	tests := []struct {
		name     string
		input    int64
		expected int32
	}{
		{
			name:     "normal positive value",
			input:    123456,
			expected: 123456,
		},
		{
			name:     "normal negative value",
			input:    -123456,
			expected: -123456,
		},
		{
			name:     "max int32 value",
			input:    2147483647,
			expected: 2147483647,
		},
		{
			name:     "min int32 value",
			input:    -2147483648,
			expected: -2147483648,
		},
		{
			name:     "overflow positive - should cap at max int32",
			input:    9223372036854775807, // max int64
			expected: 2147483647,          // max int32
		},
		{
			name:     "overflow negative - should cap at min int32",
			input:    -9223372036854775808, // min int64
			expected: -2147483648,          // min int32
		},
		{
			name:     "just over max int32",
			input:    2147483648,
			expected: 2147483647,
		},
		{
			name:     "just under min int32",
			input:    -2147483649,
			expected: -2147483648,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := safeInt64ToInt32(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Helper functions for tests
func stringPtr(s string) *string {
	return &s
}

func float64Ptr(f float64) *float64 {
	return &f
}

func sensorStatusPtr(status sensorentity.SensorStatus) *sensorentity.SensorStatus {
	return &status
}