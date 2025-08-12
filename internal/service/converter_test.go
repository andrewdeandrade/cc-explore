package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/biz"
)

func TestConvertSensorToProto(t *testing.T) {
	// Create a test time for consistent testing
	testTime := time.Date(2024, 1, 1, 10, 0, 0, 0, time.UTC)
	
	tests := []struct {
		name     string
		sensor   *biz.Sensor
		expected *pb.Sensor
	}{
		{
			name: "complete sensor with all fields",
			sensor: &biz.Sensor{
				ID:              "test-id-123",
				Name:            "Test Sensor",
				Description:     "A test sensor for unit testing",
				Type:            biz.SensorTypeGPSTracker,
				Status:          biz.SensorStatusActive,
				Location: &biz.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
					Altitude:  100.5,
				},
				CreatedAt:       testTime,
				UpdatedAt:       testTime.Add(time.Hour),
				LastSeen:        testTime.Add(2*time.Hour),
				Metadata:        map[string]string{"region": "us-west", "env": "test"},
				BatteryLevel:    85.5,
				FirmwareVersion: "1.2.3",
				OwnerID:         "owner-123",
			},
			expected: &pb.Sensor{
				Id:              "test-id-123",
				Name:            "Test Sensor",
				Description:     "A test sensor for unit testing",
				Type:            pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				Status:          pb.SensorStatus_SENSOR_STATUS_ACTIVE,
				Location: &pb.Coordinates{
					Latitude:  37.7749,
					Longitude: -122.4194,
					Altitude:  100.5,
				},
				CreatedAt:       timestamppb.New(testTime),
				UpdatedAt:       timestamppb.New(testTime.Add(time.Hour)),
				LastSeen:        timestamppb.New(testTime.Add(2*time.Hour)),
				Metadata:        map[string]string{"region": "us-west", "env": "test"},
				BatteryLevel:    85.5,
				FirmwareVersion: "1.2.3",
				OwnerId:         "owner-123",
			},
		},
		{
			name: "sensor without location",
			sensor: &biz.Sensor{
				ID:   "test-no-location",
				Name: "No Location Sensor",
				Type: biz.SensorTypeWeatherStation,
				// Location is nil
				CreatedAt: testTime,
				UpdatedAt: testTime,
				LastSeen:  testTime,
			},
			expected: &pb.Sensor{
				Id:        "test-no-location",
				Name:      "No Location Sensor",
				Type:      pb.SensorType_SENSOR_TYPE_WEATHER_STATION,
				Location:  nil, // Should be nil when not provided
				CreatedAt: timestamppb.New(testTime),
				UpdatedAt: timestamppb.New(testTime),
				LastSeen:  timestamppb.New(testTime),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertSensorToProto(tt.sensor)
			
			assert.Equal(t, tt.expected.Id, result.Id)
			assert.Equal(t, tt.expected.Name, result.Name)
			assert.Equal(t, tt.expected.Description, result.Description)
			assert.Equal(t, tt.expected.Type, result.Type)
			assert.Equal(t, tt.expected.Status, result.Status)
			assert.Equal(t, tt.expected.BatteryLevel, result.BatteryLevel)
			assert.Equal(t, tt.expected.FirmwareVersion, result.FirmwareVersion)
			assert.Equal(t, tt.expected.OwnerId, result.OwnerId)
			assert.Equal(t, tt.expected.Metadata, result.Metadata)
			
			// Test location separately due to pointer comparison
			if tt.expected.Location == nil {
				assert.Nil(t, result.Location)
			} else {
				assert.NotNil(t, result.Location)
				assert.Equal(t, tt.expected.Location.Latitude, result.Location.Latitude)
				assert.Equal(t, tt.expected.Location.Longitude, result.Location.Longitude)
				assert.Equal(t, tt.expected.Location.Altitude, result.Location.Altitude)
			}
			
			// Test timestamps
			assert.True(t, tt.expected.CreatedAt.AsTime().Equal(result.CreatedAt.AsTime()))
			assert.True(t, tt.expected.UpdatedAt.AsTime().Equal(result.UpdatedAt.AsTime()))
			assert.True(t, tt.expected.LastSeen.AsTime().Equal(result.LastSeen.AsTime()))
		})
	}
}

func TestConvertErrorToResponse(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected *pb.ErrorResponse
	}{
		{
			name: "nil error returns nil",
			err:  nil,
			expected: nil,
		},
		{
			name: "business validation error",
			err:  biz.NewValidationError("name is required"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_VALIDATION,
						Code:    "VALIDATION_ERROR",
						Message: "[VALIDATION] VALIDATION_ERROR: name is required",
					},
				},
			},
		},
		{
			name: "business logic error",
			err:  biz.ErrSensorNotFound,
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_BUSINESS,
						Code:    "SENSOR_NOT_FOUND",
						Message: "[BUSINESS] SENSOR_NOT_FOUND: sensor not found",
					},
				},
			},
		},
		{
			name: "generic error",
			err:  errors.New("something went wrong"),
			expected: &pb.ErrorResponse{
				Errors: []*pb.ErrorDetail{
					{
						Type:    pb.ErrorType_ERROR_TYPE_GENERIC,
						Code:    "INTERNAL_ERROR",
						Message: "something went wrong",
					},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertErrorToResponse(tt.err)
			
			if tt.expected == nil {
				assert.Nil(t, result)
				return
			}
			
			assert.NotNil(t, result)
			assert.Len(t, result.Errors, 1)
			assert.Equal(t, tt.expected.Errors[0].Type, result.Errors[0].Type)
			assert.Equal(t, tt.expected.Errors[0].Code, result.Errors[0].Code)
			assert.Equal(t, tt.expected.Errors[0].Message, result.Errors[0].Message)
			assert.NotZero(t, result.Timestamp)
		})
	}
}

func TestConvertErrorToResponseWithContext(t *testing.T) {
	tests := []struct {
		name      string
		ctx       context.Context
		err       error
		expectID  bool
	}{
		{
			name:     "context with request ID",
			ctx:      context.WithValue(context.Background(), requestIDContextKey, "test-request-123"),
			err:      errors.New("test error"),
			expectID: true,
		},
		{
			name:     "context without request ID",
			ctx:      context.Background(),
			err:      errors.New("test error"),
			expectID: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertErrorToResponseWithContext(tt.ctx, tt.err)
			
			assert.NotNil(t, result)
			if tt.expectID {
				assert.Equal(t, "test-request-123", result.RequestId)
			} else {
				assert.NotEmpty(t, result.RequestId) // Should have generated ID
			}
		})
	}
}

func TestClassifyError(t *testing.T) {
	tests := []struct {
		name         string
		err          error
		expectedType pb.ErrorType
		expectedCode string
	}{
		{
			name:         "nil error",
			err:          nil,
			expectedType: pb.ErrorType_ERROR_TYPE_GENERIC,
			expectedCode: "UNKNOWN",
		},
		{
			name:         "validation business error",
			err:          biz.NewValidationError("invalid input"),
			expectedType: pb.ErrorType_ERROR_TYPE_VALIDATION,
			expectedCode: "VALIDATION_ERROR",
		},
		{
			name:         "business logic error",
			err:          biz.ErrSensorNotFound,
			expectedType: pb.ErrorType_ERROR_TYPE_BUSINESS,
			expectedCode: "SENSOR_NOT_FOUND",
		},
		{
			name:         "generic business error",
			err:          biz.NewGenericError("SYSTEM_ERROR", "system failure"),
			expectedType: pb.ErrorType_ERROR_TYPE_GENERIC,
			expectedCode: "SYSTEM_ERROR",
		},
		{
			name:         "pattern-based not found error",
			err:          errors.New("record not found"),
			expectedType: pb.ErrorType_ERROR_TYPE_BUSINESS,
			expectedCode: "NOT_FOUND",
		},
		{
			name:         "pattern-based conflict error",
			err:          errors.New("duplicate entry"),
			expectedType: pb.ErrorType_ERROR_TYPE_BUSINESS,
			expectedCode: "RESOURCE_CONFLICT",
		},
		{
			name:         "pattern-based validation error",
			err:          errors.New("invalid format provided"),
			expectedType: pb.ErrorType_ERROR_TYPE_VALIDATION,
			expectedCode: "VALIDATION_FAILED",
		},
		{
			name:         "pattern-based permission error",
			err:          errors.New("unauthorized access"),
			expectedType: pb.ErrorType_ERROR_TYPE_BUSINESS,
			expectedCode: "ACCESS_DENIED",
		},
		{
			name:         "generic unknown error",
			err:          errors.New("unexpected error occurred"),
			expectedType: pb.ErrorType_ERROR_TYPE_GENERIC,
			expectedCode: "INTERNAL_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errorType, errorCode := classifyError(tt.err)
			assert.Equal(t, tt.expectedType, errorType)
			assert.Equal(t, tt.expectedCode, errorCode)
		})
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		name        string
		str         string
		substrings  []string
		expected    bool
	}{
		{
			name:       "single match",
			str:        "This is a test message",
			substrings: []string{"test"},
			expected:   true,
		},
		{
			name:       "case insensitive match",
			str:        "This is a TEST message",
			substrings: []string{"test"},
			expected:   true,
		},
		{
			name:       "multiple substrings first match",
			str:        "Error: not found",
			substrings: []string{"found", "missing"},
			expected:   true,
		},
		{
			name:       "multiple substrings second match",
			str:        "Resource is missing",
			substrings: []string{"found", "missing"},
			expected:   true,
		},
		{
			name:       "no match",
			str:        "Everything is fine",
			substrings: []string{"error", "failure"},
			expected:   false,
		},
		{
			name:       "empty string",
			str:        "",
			substrings: []string{"test"},
			expected:   false,
		},
		{
			name:       "empty substrings",
			str:        "test string",
			substrings: []string{},
			expected:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := contains(tt.str, tt.substrings...)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConvertStatusesToBiz(t *testing.T) {
	tests := []struct {
		name     string
		statuses []pb.SensorStatus
		expected []biz.SensorStatus
	}{
		{
			name:     "nil input",
			statuses: nil,
			expected: nil,
		},
		{
			name:     "empty input",
			statuses: []pb.SensorStatus{},
			expected: nil,
		},
		{
			name:     "single status",
			statuses: []pb.SensorStatus{pb.SensorStatus_SENSOR_STATUS_ACTIVE},
			expected: []biz.SensorStatus{biz.SensorStatusActive},
		},
		{
			name: "multiple statuses",
			statuses: []pb.SensorStatus{
				pb.SensorStatus_SENSOR_STATUS_ACTIVE,
				pb.SensorStatus_SENSOR_STATUS_INACTIVE,
				pb.SensorStatus_SENSOR_STATUS_MAINTENANCE,
			},
			expected: []biz.SensorStatus{
				biz.SensorStatusActive,
				biz.SensorStatusInactive,
				biz.SensorStatusMaintenance,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertStatusesToBiz(tt.statuses)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConvertTypesToBiz(t *testing.T) {
	tests := []struct {
		name     string
		types    []pb.SensorType
		expected []biz.SensorType
	}{
		{
			name:     "nil input",
			types:    nil,
			expected: nil,
		},
		{
			name:     "empty input",
			types:    []pb.SensorType{},
			expected: nil,
		},
		{
			name:     "single type",
			types:    []pb.SensorType{pb.SensorType_SENSOR_TYPE_GPS_TRACKER},
			expected: []biz.SensorType{biz.SensorTypeGPSTracker},
		},
		{
			name: "multiple types",
			types: []pb.SensorType{
				pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				pb.SensorType_SENSOR_TYPE_WEATHER_STATION,
				pb.SensorType_SENSOR_TYPE_VEHICLE_TRACKER,
			},
			expected: []biz.SensorType{
				biz.SensorTypeGPSTracker,
				biz.SensorTypeWeatherStation,
				biz.SensorTypeVehicleTracker,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertTypesToBiz(tt.types)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestHelperFunctions(t *testing.T) {
	t.Run("stringPointer", func(t *testing.T) {
		// Test with non-empty string
		str := "test"
		ptr := stringPointer(str)
		assert.NotNil(t, ptr)
		assert.Equal(t, str, *ptr)

		// Test with empty string
		emptyPtr := stringPointer("")
		assert.Nil(t, emptyPtr)
	})

	t.Run("float64Pointer", func(t *testing.T) {
		// Test with non-zero float
		f := 3.14
		ptr := float64Pointer(f)
		assert.NotNil(t, ptr)
		assert.Equal(t, f, *ptr)

		// Test with zero float
		zeroPtr := float64Pointer(0.0)
		assert.Nil(t, zeroPtr)
	})
}

func TestGenerateBasicRequestID(t *testing.T) {
	id1 := generateBasicRequestID()
	
	// Add small delay to ensure different timestamps
	time.Sleep(1 * time.Millisecond)
	
	id2 := generateBasicRequestID()
	
	assert.NotEmpty(t, id1)
	assert.NotEmpty(t, id2)
	assert.Len(t, id1, 14) // Format: 20060102150405 (14 digits)
	
	// IDs may be the same if generated within same second, but should be valid timestamps
	// Test that both IDs are valid timestamp formats
	_, err1 := time.Parse("20060102150405", id1)
	assert.NoError(t, err1)
	_, err2 := time.Parse("20060102150405", id2)
	assert.NoError(t, err2)
}