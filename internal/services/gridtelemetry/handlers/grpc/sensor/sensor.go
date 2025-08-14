package sensor

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jonboulle/clockwork"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/controllers/sensor"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/mappers"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/shared"
)

type SensorService struct {
	pb.UnimplementedSensorServiceServer

	controller *sensor.SensorController
	clock      clockwork.Clock
	log        *log.Helper
}

// SensorServiceParams holds the parameters for creating a new SensorService
type SensorServiceParams struct {
	Controller *sensor.SensorController
	Clock      clockwork.Clock
	Logger     log.Logger
}

func NewSensorService(p SensorServiceParams) *SensorService {
	helper := log.NewHelper(p.Logger)
	service := &SensorService{
		controller: p.Controller,
		clock:      p.Clock,
		log:        helper,
	}

	helper.Info("Sensor service initialized successfully")
	return service
}

func (s *SensorService) CreateSensor(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
	s.log.WithContext(ctx).Infow("CreateSensor called", "name", req.Name, "type", req.Type)

	// Convert protobuf request to entity
	sensorEntity := mappers.ProtoToEntity(req)

	// Call controller
	createdSensor, err := s.controller.CreateSensor(ctx, sensorEntity)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to create sensor", "error", err)
		return &pb.CreateSensorResponse{
			Result: &pb.CreateSensorResponse_Error{
				Error: shared.ConvertErrorToResponse(err, s.clock),
			},
		}, nil
	}

	// Convert entity back to protobuf
	return &pb.CreateSensorResponse{
		Result: &pb.CreateSensorResponse_Sensor{
			Sensor: mappers.EntityToProto(createdSensor),
		},
	}, nil
}

func (s *SensorService) GetSensor(ctx context.Context, req *pb.GetSensorRequest) (*pb.GetSensorResponse, error) {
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

func (s *SensorService) UpdateSensor(ctx context.Context, req *pb.UpdateSensorRequest) (*pb.UpdateSensorResponse, error) {
	s.log.WithContext(ctx).Infow("UpdateSensor called", "id", req.Id)

	// Convert protobuf request to entity updates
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

func (s *SensorService) DeleteSensor(ctx context.Context, req *pb.DeleteSensorRequest) (*pb.DeleteSensorResponse, error) {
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

func (s *SensorService) ListSensors(ctx context.Context, req *pb.ListSensorsRequest) (*pb.ListSensorsResponse, error) {
	s.log.WithContext(ctx).Infow("ListSensors called", "owner_id", req.OwnerId)

	// Convert protobuf filters to entity filters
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

func (s *SensorService) SearchSensors(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error) {
	s.log.WithContext(ctx).Infow("SearchSensors called")

	// Convert protobuf request to entities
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

func (s *SensorService) UpdateSensorLocation(ctx context.Context, req *pb.UpdateSensorLocationRequest) (*pb.UpdateSensorLocationResponse, error) {
	s.log.WithContext(ctx).Infow("UpdateSensorLocation called", "id", req.Id)

	// Convert protobuf request to entity updates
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

func (s *SensorService) BatchUpdateSensors(ctx context.Context, req *pb.BatchUpdateSensorsRequest) (*pb.BatchUpdateSensorsResponse, error) {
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

// safeInt64ToInt32 is now handled in the mapper package
