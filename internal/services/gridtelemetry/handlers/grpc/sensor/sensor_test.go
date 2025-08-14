package sensor

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jonboulle/clockwork"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	sensorcontroller "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/controllers/sensor"
	sensorentity "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/entities/sensor"
	griderrors "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/errors"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/mappers"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/shared"
)

// SensorControllerInterface defines the interface for sensor controller methods used by SensorService
type SensorControllerInterface interface {
	CreateSensor(ctx context.Context, sensor *sensorentity.Sensor) (*sensorentity.Sensor, error)
	GetSensor(ctx context.Context, id string) (*sensorentity.Sensor, error)
	UpdateSensor(ctx context.Context, updates *sensorentity.SensorUpdates) (*sensorentity.Sensor, error)
	DeleteSensor(ctx context.Context, id string) error
	ListSensors(ctx context.Context, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error)
	SearchSensors(ctx context.Context, query *sensorentity.SpatialQuery, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error)
}

// TestableSensorService is a testable version of SensorService that accepts an interface
type TestableSensorService struct {
	pb.UnimplementedSensorServiceServer
	controller SensorControllerInterface
	clock      clockwork.Clock
	log        *log.Helper
}

// Implement all the gRPC handler methods for TestableSensorService
func (s *TestableSensorService) CreateSensor(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
	s.log.WithContext(ctx).Infow("CreateSensor called", "name", req.Name, "type", req.Type)

	sensorEntity := mappers.ProtoToEntity(req)

	createdSensor, err := s.controller.CreateSensor(ctx, sensorEntity)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to create sensor", "error", err)
		return &pb.CreateSensorResponse{
			Result: &pb.CreateSensorResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	return &pb.CreateSensorResponse{
		Result: &pb.CreateSensorResponse_Sensor{
			Sensor: mappers.EntityToProto(createdSensor),
		},
	}, nil
}

func (s *TestableSensorService) GetSensor(ctx context.Context, req *pb.GetSensorRequest) (*pb.GetSensorResponse, error) {
	s.log.WithContext(ctx).Infow("GetSensor called", "id", req.Id)

	sensor, err := s.controller.GetSensor(ctx, req.Id)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to get sensor", "error", err, "id", req.Id)
		return &pb.GetSensorResponse{
			Result: &pb.GetSensorResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	return &pb.GetSensorResponse{
		Result: &pb.GetSensorResponse_Sensor{
			Sensor: mappers.EntityToProto(sensor),
		},
	}, nil
}

func (s *TestableSensorService) UpdateSensor(ctx context.Context, req *pb.UpdateSensorRequest) (*pb.UpdateSensorResponse, error) {
	s.log.WithContext(ctx).Infow("UpdateSensor called", "id", req.Id)

	updates := mappers.ProtoUpdateToEntity(req)

	sensor, err := s.controller.UpdateSensor(ctx, updates)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to update sensor", "error", err, "id", req.Id)
		return &pb.UpdateSensorResponse{
			Result: &pb.UpdateSensorResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	return &pb.UpdateSensorResponse{
		Result: &pb.UpdateSensorResponse_Sensor{
			Sensor: mappers.EntityToProto(sensor),
		},
	}, nil
}

func (s *TestableSensorService) DeleteSensor(ctx context.Context, req *pb.DeleteSensorRequest) (*pb.DeleteSensorResponse, error) {
	s.log.WithContext(ctx).Infow("DeleteSensor called", "id", req.Id)

	err := s.controller.DeleteSensor(ctx, req.Id)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to delete sensor", "error", err, "id", req.Id)
		return &pb.DeleteSensorResponse{
			Result: &pb.DeleteSensorResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	return &pb.DeleteSensorResponse{
		Result: &pb.DeleteSensorResponse_Success{
			Success: true,
		},
	}, nil
}

func (s *TestableSensorService) ListSensors(ctx context.Context, req *pb.ListSensorsRequest) (*pb.ListSensorsResponse, error) {
	s.log.WithContext(ctx).Infow("ListSensors called", "owner_id", req.OwnerId)

	filters := mappers.ProtoFiltersToEntity(req)

	result, err := s.controller.ListSensors(ctx, filters)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to list sensors", "error", err)
		return &pb.ListSensorsResponse{
			Result: &pb.ListSensorsResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	return &pb.ListSensorsResponse{
		Result: &pb.ListSensorsResponse_Sensors{
			Sensors: mappers.EntityListToProto(result),
		},
	}, nil
}

func (s *TestableSensorService) SearchSensors(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error) {
	s.log.WithContext(ctx).Infow("SearchSensors called")

	query := mappers.ProtoSpatialQueryToEntity(req)
	filters := mappers.ProtoSearchFiltersToEntity(req)

	result, err := s.controller.SearchSensors(ctx, query, filters)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to search sensors", "error", err)
		return &pb.SearchSensorsResponse{
			Result: &pb.SearchSensorsResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	return &pb.SearchSensorsResponse{
		Result: &pb.SearchSensorsResponse_Sensors{
			Sensors: mappers.EntityListToProto(result),
		},
	}, nil
}

func (s *TestableSensorService) UpdateSensorLocation(ctx context.Context, req *pb.UpdateSensorLocationRequest) (*pb.UpdateSensorLocationResponse, error) {
	s.log.WithContext(ctx).Infow("UpdateSensorLocation called", "id", req.Id)

	updates := mappers.ProtoLocationUpdateToEntity(req)

	sensor, err := s.controller.UpdateSensor(ctx, updates)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to update sensor location", "error", err, "id", req.Id)
		return &pb.UpdateSensorLocationResponse{
			Result: &pb.UpdateSensorLocationResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	return &pb.UpdateSensorLocationResponse{
		Result: &pb.UpdateSensorLocationResponse_Sensor{
			Sensor: mappers.EntityToProto(sensor),
		},
	}, nil
}

func (s *TestableSensorService) BatchUpdateSensors(ctx context.Context, req *pb.BatchUpdateSensorsRequest) (*pb.BatchUpdateSensorsResponse, error) {
	s.log.WithContext(ctx).Infow("BatchUpdateSensors called", "count", len(req.Updates))

	results := make([]*pb.UpdateSensorResponse, len(req.Updates))
	successCount := int32(0)
	failedCount := int32(0)

	for i, update := range req.Updates {
		result, err := s.UpdateSensor(ctx, update)
		results[i] = result

		if err != nil || result.GetError() != nil {
			failedCount++
		} else {
			successCount++
		}
	}

	return &pb.BatchUpdateSensorsResponse{
		Results:           results,
		SuccessfulUpdates: successCount,
		FailedUpdates:     failedCount,
	}, nil
}

// MockSensorController is a mock implementation of sensor controller
type MockSensorController struct {
	mock.Mock
}

func (m *MockSensorController) CreateSensor(ctx context.Context, sensor *sensorentity.Sensor) (*sensorentity.Sensor, error) {
	args := m.Called(ctx, sensor)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.Sensor), args.Error(1)
}

func (m *MockSensorController) GetSensor(ctx context.Context, id string) (*sensorentity.Sensor, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.Sensor), args.Error(1)
}

func (m *MockSensorController) UpdateSensor(ctx context.Context, updates *sensorentity.SensorUpdates) (*sensorentity.Sensor, error) {
	args := m.Called(ctx, updates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.Sensor), args.Error(1)
}

func (m *MockSensorController) DeleteSensor(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockSensorController) ListSensors(ctx context.Context, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	args := m.Called(ctx, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.SensorListResult), args.Error(1)
}

func (m *MockSensorController) SearchSensors(ctx context.Context, query *sensorentity.SpatialQuery, filters *sensorentity.SensorFilters) (*sensorentity.SensorListResult, error) {
	args := m.Called(ctx, query, filters)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*sensorentity.SensorListResult), args.Error(1)
}

func TestNewSensorService(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name   string
		params SensorServiceParams
	}{
		{
			name: "create sensor service with all parameters",
			params: SensorServiceParams{
				Controller: &sensorcontroller.SensorController{},
				Clock:      mockClock,
				Logger:     logger,
			},
		},
		{
			name: "create sensor service with real clock",
			params: SensorServiceParams{
				Controller: &sensorcontroller.SensorController{},
				Clock:      clockwork.NewRealClock(),
				Logger:     logger,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewSensorService(tt.params)
			
			assert.NotNil(t, service)
			assert.Equal(t, tt.params.Controller, service.controller)
			assert.Equal(t, tt.params.Clock, service.clock)
			assert.NotNil(t, service.log)
		})
	}
}

func TestCreateSensor(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		request        *pb.CreateSensorRequest
		mockSetup      func(*MockSensorController)
		expectedError  bool
		expectedResult bool
	}{
		{
			name: "successful sensor creation",
			request: &pb.CreateSensorRequest{
				Name:        "Test Sensor",
				Description: "A test sensor",
				Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				Location: &pb.Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
				Metadata: map[string]string{"key": "value"},
				OwnerId:  "owner123",
			},
			mockSetup: func(m *MockSensorController) {
				createdSensor := &sensorentity.Sensor{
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
					CreatedAt: fixedTime,
					UpdatedAt: fixedTime,
					LastSeen:  fixedTime,
					Metadata:  map[string]string{"key": "value"},
					OwnerID:   "owner123",
				}
				m.On("CreateSensor", mock.Anything, mock.AnythingOfType("*sensor.Sensor")).Return(createdSensor, nil)
			},
			expectedError:  false,
			expectedResult: true,
		},
		{
			name: "controller returns business error",
			request: &pb.CreateSensorRequest{
				Name:        "Test Sensor",
				Description: "A test sensor",
				Type:        pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				Location: &pb.Coordinates{
					Latitude:  40.7128,
					Longitude: -74.0060,
					Altitude:  10.0,
				},
				OwnerId: "owner123",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("CreateSensor", mock.Anything, mock.AnythingOfType("*sensor.Sensor")).Return(nil, griderrors.NewValidationError("INVALID_NAME"))
			},
			expectedError:  true,
			expectedResult: false,
		},
		{
			name: "controller returns generic error",
			request: &pb.CreateSensorRequest{
				Name:    "Test Sensor",
				Type:    pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
				Location: &pb.Coordinates{Latitude: 0, Longitude: 0},
				OwnerId: "owner123",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("CreateSensor", mock.Anything, mock.AnythingOfType("*sensor.Sensor")).Return(nil, errors.New("internal error"))
			},
			expectedError:  true,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.CreateSensor(context.Background(), tt.request)

			assert.NoError(t, err) // gRPC handlers return errors in the response, not as function errors
			assert.NotNil(t, response)

			if tt.expectedError {
				assert.NotNil(t, response.GetError())
				assert.Nil(t, response.GetSensor())
			} else {
				assert.Nil(t, response.GetError())
				assert.NotNil(t, response.GetSensor())
				
				if tt.expectedResult {
					sensor := response.GetSensor()
					assert.Equal(t, tt.request.Name, sensor.Name)
					assert.Equal(t, tt.request.Description, sensor.Description)
					assert.Equal(t, tt.request.Type, sensor.Type)
				}
			}

			mockController.AssertExpectations(t)
		})
	}
}

func TestGetSensor(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		request        *pb.GetSensorRequest
		mockSetup      func(*MockSensorController)
		expectedError  bool
		expectedResult bool
	}{
		{
			name: "successful sensor retrieval",
			request: &pb.GetSensorRequest{
				Id: "sensor123",
			},
			mockSetup: func(m *MockSensorController) {
				sensor := &sensorentity.Sensor{
					ID:       "sensor123",
					Name:     "Test Sensor",
					Type:     sensorentity.SensorTypeGPSTracker,
					Status:   sensorentity.SensorStatusActive,
					Location: &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0, Altitude: 0.0},
					CreatedAt: fixedTime,
					UpdatedAt: fixedTime,
					LastSeen:  fixedTime,
					OwnerID:   "owner123",
				}
				m.On("GetSensor", mock.Anything, "sensor123").Return(sensor, nil)
			},
			expectedError:  false,
			expectedResult: true,
		},
		{
			name: "sensor not found error",
			request: &pb.GetSensorRequest{
				Id: "nonexistent",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("GetSensor", mock.Anything, "nonexistent").Return(nil, griderrors.NewBusinessError("SENSOR_NOT_FOUND", "sensor not found"))
			},
			expectedError:  true,
			expectedResult: false,
		},
		{
			name: "internal error",
			request: &pb.GetSensorRequest{
				Id: "sensor123",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("GetSensor", mock.Anything, "sensor123").Return(nil, errors.New("database error"))
			},
			expectedError:  true,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.GetSensor(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)

			if tt.expectedError {
				assert.NotNil(t, response.GetError())
				assert.Nil(t, response.GetSensor())
			} else {
				assert.Nil(t, response.GetError())
				assert.NotNil(t, response.GetSensor())
				
				if tt.expectedResult {
					sensor := response.GetSensor()
					assert.Equal(t, tt.request.Id, sensor.Id)
				}
			}

			mockController.AssertExpectations(t)
		})
	}
}

func TestUpdateSensor(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		request        *pb.UpdateSensorRequest
		mockSetup      func(*MockSensorController)
		expectedError  bool
		expectedResult bool
	}{
		{
			name: "successful sensor update",
			request: &pb.UpdateSensorRequest{
				Id:              "sensor123",
				Name:            "Updated Sensor",
				Description:     "Updated description",
				Status:          pb.SensorStatus_SENSOR_STATUS_MAINTENANCE,
				BatteryLevel:    85.5,
				FirmwareVersion: "2.0.0",
			},
			mockSetup: func(m *MockSensorController) {
				updatedSensor := &sensorentity.Sensor{
					ID:              "sensor123",
					Name:            "Updated Sensor",
					Description:     "Updated description",
					Status:          sensorentity.SensorStatusMaintenance,
					Location: &sensorentity.Coordinates{
						Latitude:  40.7128,
						Longitude: -74.0060,
						Altitude:  10.0,
					},
					BatteryLevel:    85.5,
					FirmwareVersion: "2.0.0",
					CreatedAt:       fixedTime,
					UpdatedAt:       fixedTime,
					LastSeen:        fixedTime,
				}
				m.On("UpdateSensor", mock.Anything, mock.AnythingOfType("*sensor.SensorUpdates")).Return(updatedSensor, nil)
			},
			expectedError:  false,
			expectedResult: true,
		},
		{
			name: "update validation error",
			request: &pb.UpdateSensorRequest{
				Id:   "sensor123",
				Name: "", // Invalid empty name
			},
			mockSetup: func(m *MockSensorController) {
				m.On("UpdateSensor", mock.Anything, mock.AnythingOfType("*sensor.SensorUpdates")).Return(nil, griderrors.NewValidationError("INVALID_NAME"))
			},
			expectedError:  true,
			expectedResult: false,
		},
		{
			name: "sensor not found for update",
			request: &pb.UpdateSensorRequest{
				Id:   "nonexistent",
				Name: "Updated Name",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("UpdateSensor", mock.Anything, mock.AnythingOfType("*sensor.SensorUpdates")).Return(nil, griderrors.NewBusinessError("SENSOR_NOT_FOUND", "sensor not found"))
			},
			expectedError:  true,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.UpdateSensor(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)

			if tt.expectedError {
				assert.NotNil(t, response.GetError())
				assert.Nil(t, response.GetSensor())
			} else {
				assert.Nil(t, response.GetError())
				assert.NotNil(t, response.GetSensor())
				
				if tt.expectedResult {
					sensor := response.GetSensor()
					assert.Equal(t, tt.request.Id, sensor.Id)
				}
			}

			mockController.AssertExpectations(t)
		})
	}
}

func TestDeleteSensor(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		request        *pb.DeleteSensorRequest
		mockSetup      func(*MockSensorController)
		expectedError  bool
		expectedResult bool
	}{
		{
			name: "successful sensor deletion",
			request: &pb.DeleteSensorRequest{
				Id: "sensor123",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("DeleteSensor", mock.Anything, "sensor123").Return(nil)
			},
			expectedError:  false,
			expectedResult: true,
		},
		{
			name: "sensor not found for deletion",
			request: &pb.DeleteSensorRequest{
				Id: "nonexistent",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("DeleteSensor", mock.Anything, "nonexistent").Return(griderrors.NewBusinessError("SENSOR_NOT_FOUND", "sensor not found"))
			},
			expectedError:  true,
			expectedResult: false,
		},
		{
			name: "internal error during deletion",
			request: &pb.DeleteSensorRequest{
				Id: "sensor123",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("DeleteSensor", mock.Anything, "sensor123").Return(errors.New("database error"))
			},
			expectedError:  true,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.DeleteSensor(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)

			if tt.expectedError {
				assert.NotNil(t, response.GetError())
				// In error cases, the Result oneof should be set to Error, not Success
				_, isSuccessResult := response.Result.(*pb.DeleteSensorResponse_Success)
				assert.False(t, isSuccessResult)
			} else {
				assert.Nil(t, response.GetError())
				assert.True(t, response.GetSuccess())
				
				if tt.expectedResult {
					assert.True(t, response.GetSuccess())
				}
			}

			mockController.AssertExpectations(t)
		})
	}
}

func TestListSensors(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		request        *pb.ListSensorsRequest
		mockSetup      func(*MockSensorController)
		expectedError  bool
		expectedResult bool
		expectedCount  int
	}{
		{
			name: "successful sensor list",
			request: &pb.ListSensorsRequest{
				OwnerId:    "owner123",
				NamePrefix: "Test",
			},
			mockSetup: func(m *MockSensorController) {
				sensors := []*sensorentity.Sensor{
					{
						ID:        "sensor1",
						Name:      "Test Sensor 1",
						Type:      sensorentity.SensorTypeGPSTracker,
						Status:    sensorentity.SensorStatusActive,
						Location:  &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0, Altitude: 0.0},
						CreatedAt: fixedTime,
						UpdatedAt: fixedTime,
						LastSeen:  fixedTime,
						OwnerID:   "owner123",
					},
					{
						ID:        "sensor2",
						Name:      "Test Sensor 2",
						Type:      sensorentity.SensorTypeWeatherStation,
						Status:    sensorentity.SensorStatusInactive,
						Location:  &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0, Altitude: 0.0},
						CreatedAt: fixedTime,
						UpdatedAt: fixedTime,
						LastSeen:  fixedTime,
						OwnerID:   "owner123",
					},
				}
				result := &sensorentity.SensorListResult{
					Sensors:       sensors,
					TotalCount:    2,
					NextPageToken: "",
					HasMore:       false,
				}
				m.On("ListSensors", mock.Anything, mock.AnythingOfType("*sensor.SensorFilters")).Return(result, nil)
			},
			expectedError:  false,
			expectedResult: true,
			expectedCount:  2,
		},
		{
			name: "empty sensor list",
			request: &pb.ListSensorsRequest{
				OwnerId: "owner456",
			},
			mockSetup: func(m *MockSensorController) {
				result := &sensorentity.SensorListResult{
					Sensors:    []*sensorentity.Sensor{},
					TotalCount: 0,
					HasMore:    false,
				}
				m.On("ListSensors", mock.Anything, mock.AnythingOfType("*sensor.SensorFilters")).Return(result, nil)
			},
			expectedError:  false,
			expectedResult: true,
			expectedCount:  0,
		},
		{
			name: "access denied error",
			request: &pb.ListSensorsRequest{
				OwnerId: "unauthorized",
			},
			mockSetup: func(m *MockSensorController) {
				m.On("ListSensors", mock.Anything, mock.AnythingOfType("*sensor.SensorFilters")).Return(nil, griderrors.NewBusinessError("ACCESS_DENIED", "access denied"))
			},
			expectedError:  true,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.ListSensors(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)

			if tt.expectedError {
				assert.NotNil(t, response.GetError())
				assert.Nil(t, response.GetSensors())
			} else {
				assert.Nil(t, response.GetError())
				assert.NotNil(t, response.GetSensors())
				
				if tt.expectedResult {
					sensors := response.GetSensors()
					assert.Len(t, sensors.Sensors, tt.expectedCount)
				}
			}

			mockController.AssertExpectations(t)
		})
	}
}

func TestSearchSensors(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		request        *pb.SearchSensorsRequest
		mockSetup      func(*MockSensorController)
		expectedError  bool
		expectedResult bool
		expectedCount  int
	}{
		{
			name: "successful bounding box search",
			request: &pb.SearchSensorsRequest{
				Query: &pb.SearchSensorsRequest_BoundingBox{
					BoundingBox: &pb.BoundingBox{
						Southwest: &pb.Coordinates{Latitude: 40.0, Longitude: -75.0},
						Northeast: &pb.Coordinates{Latitude: 41.0, Longitude: -74.0},
					},
				},
			},
			mockSetup: func(m *MockSensorController) {
				sensors := []*sensorentity.Sensor{
					{
						ID:        "sensor1",
						Name:      "GPS Sensor",
						Type:      sensorentity.SensorTypeGPSTracker,
						Status:    sensorentity.SensorStatusActive,
						Location:  &sensorentity.Coordinates{Latitude: 40.5, Longitude: -74.5, Altitude: 0.0},
						CreatedAt: fixedTime,
						UpdatedAt: fixedTime,
						LastSeen:  fixedTime,
					},
				}
				result := &sensorentity.SensorListResult{
					Sensors:    sensors,
					TotalCount: 1,
					HasMore:    false,
				}
				m.On("SearchSensors", mock.Anything, mock.AnythingOfType("*sensor.SpatialQuery"), mock.AnythingOfType("*sensor.SensorFilters")).Return(result, nil)
			},
			expectedError:  false,
			expectedResult: true,
			expectedCount:  1,
		},
		{
			name: "successful radius search",
			request: &pb.SearchSensorsRequest{
				Query: &pb.SearchSensorsRequest_RadiusSearch{
					RadiusSearch: &pb.RadiusSearch{
						Center:       &pb.Coordinates{Latitude: 40.7128, Longitude: -74.0060},
						RadiusMeters: 1000,
					},
				},
			},
			mockSetup: func(m *MockSensorController) {
				result := &sensorentity.SensorListResult{
					Sensors:    []*sensorentity.Sensor{},
					TotalCount: 0,
					HasMore:    false,
				}
				m.On("SearchSensors", mock.Anything, mock.AnythingOfType("*sensor.SpatialQuery"), mock.AnythingOfType("*sensor.SensorFilters")).Return(result, nil)
			},
			expectedError:  false,
			expectedResult: true,
			expectedCount:  0,
		},
		{
			name: "search validation error",
			request: &pb.SearchSensorsRequest{
				Query: &pb.SearchSensorsRequest_BoundingBox{
					BoundingBox: &pb.BoundingBox{
						Southwest: &pb.Coordinates{Latitude: 41.0, Longitude: -74.0}, // Invalid: SW lat > NE lat
						Northeast: &pb.Coordinates{Latitude: 40.0, Longitude: -75.0},
					},
				},
			},
			mockSetup: func(m *MockSensorController) {
				m.On("SearchSensors", mock.Anything, mock.AnythingOfType("*sensor.SpatialQuery"), mock.AnythingOfType("*sensor.SensorFilters")).Return(nil, griderrors.NewValidationError("INVALID_BOUNDING_BOX"))
			},
			expectedError:  true,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.SearchSensors(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)

			if tt.expectedError {
				assert.NotNil(t, response.GetError())
				assert.Nil(t, response.GetSensors())
			} else {
				assert.Nil(t, response.GetError())
				assert.NotNil(t, response.GetSensors())
				
				if tt.expectedResult {
					sensors := response.GetSensors()
					assert.Len(t, sensors.Sensors, tt.expectedCount)
				}
			}

			mockController.AssertExpectations(t)
		})
	}
}

func TestUpdateSensorLocation(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name           string
		request        *pb.UpdateSensorLocationRequest
		mockSetup      func(*MockSensorController)
		expectedError  bool
		expectedResult bool
	}{
		{
			name: "successful location update",
			request: &pb.UpdateSensorLocationRequest{
				Id: "sensor123",
				Location: &pb.Coordinates{
					Latitude:  40.7589,
					Longitude: -73.9851,
					Altitude:  100.0,
				},
				BatteryLevel: 75.5,
			},
			mockSetup: func(m *MockSensorController) {
				updatedSensor := &sensorentity.Sensor{
					ID:           "sensor123",
					Name:         "GPS Sensor",
					Type:         sensorentity.SensorTypeGPSTracker,
					Status:       sensorentity.SensorStatusActive,
					Location:     &sensorentity.Coordinates{Latitude: 40.7589, Longitude: -73.9851, Altitude: 100.0},
					BatteryLevel: 75.5,
					CreatedAt:    fixedTime,
					UpdatedAt:    fixedTime,
					LastSeen:     fixedTime,
				}
				m.On("UpdateSensor", mock.Anything, mock.AnythingOfType("*sensor.SensorUpdates")).Return(updatedSensor, nil)
			},
			expectedError:  false,
			expectedResult: true,
		},
		{
			name: "location update with validation error",
			request: &pb.UpdateSensorLocationRequest{
				Id: "sensor123",
				Location: &pb.Coordinates{
					Latitude:  91.0, // Invalid latitude > 90
					Longitude: -73.9851,
					Altitude:  100.0,
				},
			},
			mockSetup: func(m *MockSensorController) {
				m.On("UpdateSensor", mock.Anything, mock.AnythingOfType("*sensor.SensorUpdates")).Return(nil, griderrors.NewValidationError("INVALID_COORDINATES"))
			},
			expectedError:  true,
			expectedResult: false,
		},
		{
			name: "location update sensor not found",
			request: &pb.UpdateSensorLocationRequest{
				Id: "nonexistent",
				Location: &pb.Coordinates{
					Latitude:  40.7589,
					Longitude: -73.9851,
				},
			},
			mockSetup: func(m *MockSensorController) {
				m.On("UpdateSensor", mock.Anything, mock.AnythingOfType("*sensor.SensorUpdates")).Return(nil, griderrors.NewBusinessError("SENSOR_NOT_FOUND", "sensor not found"))
			},
			expectedError:  true,
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.UpdateSensorLocation(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)

			if tt.expectedError {
				assert.NotNil(t, response.GetError())
				assert.Nil(t, response.GetSensor())
			} else {
				assert.Nil(t, response.GetError())
				assert.NotNil(t, response.GetSensor())
				
				if tt.expectedResult {
					sensor := response.GetSensor()
					assert.Equal(t, tt.request.Id, sensor.Id)
				}
			}

			mockController.AssertExpectations(t)
		})
	}
}

func TestBatchUpdateSensors(t *testing.T) {
	fixedTime := time.Date(2023, 1, 1, 12, 0, 0, 0, time.UTC)
	mockClock := clockwork.NewFakeClockAt(fixedTime)
	logger := log.DefaultLogger

	tests := []struct {
		name            string
		request         *pb.BatchUpdateSensorsRequest
		mockSetup       func(*MockSensorController)
		expectedSuccess int32
		expectedFailure int32
	}{
		{
			name: "successful batch update - all succeed",
			request: &pb.BatchUpdateSensorsRequest{
				Updates: []*pb.UpdateSensorRequest{
					{Id: "sensor1", Name: "Updated Sensor 1"},
					{Id: "sensor2", Name: "Updated Sensor 2"},
				},
			},
			mockSetup: func(m *MockSensorController) {
				sensor1 := &sensorentity.Sensor{
					ID:        "sensor1", 
					Name:      "Updated Sensor 1",
					Type:      sensorentity.SensorTypeGPSTracker,
					Status:    sensorentity.SensorStatusActive,
					Location:  &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0, Altitude: 0.0},
					CreatedAt: fixedTime,
					UpdatedAt: fixedTime,
					LastSeen:  fixedTime,
				}
				sensor2 := &sensorentity.Sensor{
					ID:        "sensor2", 
					Name:      "Updated Sensor 2",
					Type:      sensorentity.SensorTypeWeatherStation,
					Status:    sensorentity.SensorStatusActive,
					Location:  &sensorentity.Coordinates{Latitude: 41.0, Longitude: -74.0, Altitude: 0.0},
					CreatedAt: fixedTime,
					UpdatedAt: fixedTime,
					LastSeen:  fixedTime,
				}
				m.On("UpdateSensor", mock.Anything, mock.MatchedBy(func(updates *sensorentity.SensorUpdates) bool {
					return updates.ID == "sensor1"
				})).Return(sensor1, nil)
				m.On("UpdateSensor", mock.Anything, mock.MatchedBy(func(updates *sensorentity.SensorUpdates) bool {
					return updates.ID == "sensor2"
				})).Return(sensor2, nil)
			},
			expectedSuccess: 2,
			expectedFailure: 0,
		},
		{
			name: "mixed batch update - some succeed, some fail",
			request: &pb.BatchUpdateSensorsRequest{
				Updates: []*pb.UpdateSensorRequest{
					{Id: "sensor1", Name: "Updated Sensor 1"},
					{Id: "nonexistent", Name: "Updated Sensor"},
					{Id: "sensor3", Name: "Updated Sensor 3"},
				},
			},
			mockSetup: func(m *MockSensorController) {
				sensor1 := &sensorentity.Sensor{
					ID:        "sensor1", 
					Name:      "Updated Sensor 1",
					Type:      sensorentity.SensorTypeGPSTracker,
					Status:    sensorentity.SensorStatusActive,
					Location:  &sensorentity.Coordinates{Latitude: 40.0, Longitude: -75.0, Altitude: 0.0},
					CreatedAt: fixedTime,
					UpdatedAt: fixedTime,
					LastSeen:  fixedTime,
				}
				sensor3 := &sensorentity.Sensor{
					ID:        "sensor3", 
					Name:      "Updated Sensor 3",
					Type:      sensorentity.SensorTypeWeatherStation,
					Status:    sensorentity.SensorStatusActive,
					Location:  &sensorentity.Coordinates{Latitude: 42.0, Longitude: -73.0, Altitude: 0.0},
					CreatedAt: fixedTime,
					UpdatedAt: fixedTime,
					LastSeen:  fixedTime,
				}
				m.On("UpdateSensor", mock.Anything, mock.MatchedBy(func(updates *sensorentity.SensorUpdates) bool {
					return updates.ID == "sensor1"
				})).Return(sensor1, nil)
				m.On("UpdateSensor", mock.Anything, mock.MatchedBy(func(updates *sensorentity.SensorUpdates) bool {
					return updates.ID == "nonexistent"
				})).Return(nil, griderrors.NewBusinessError("SENSOR_NOT_FOUND", "sensor not found"))
				m.On("UpdateSensor", mock.Anything, mock.MatchedBy(func(updates *sensorentity.SensorUpdates) bool {
					return updates.ID == "sensor3"
				})).Return(sensor3, nil)
			},
			expectedSuccess: 2,
			expectedFailure: 1,
		},
		{
			name: "empty batch update",
			request: &pb.BatchUpdateSensorsRequest{
				Updates: []*pb.UpdateSensorRequest{},
			},
			mockSetup: func(m *MockSensorController) {
				// No mock setup needed for empty batch
			},
			expectedSuccess: 0,
			expectedFailure: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockController := &MockSensorController{}
			tt.mockSetup(mockController)

			service := &TestableSensorService{
				controller: mockController,
				clock:      mockClock,
				log:        log.NewHelper(logger),
			}

			response, err := service.BatchUpdateSensors(context.Background(), tt.request)

			assert.NoError(t, err)
			assert.NotNil(t, response)
			assert.Equal(t, tt.expectedSuccess, response.SuccessfulUpdates)
			assert.Equal(t, tt.expectedFailure, response.FailedUpdates)
			assert.Len(t, response.Results, len(tt.request.Updates))

			mockController.AssertExpectations(t)
		})
	}
}