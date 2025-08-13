package service

import (
	"context"
	"math"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/biz"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/types"
)

type SensorService struct {
	pb.UnimplementedSensorServiceServer

	uc  *biz.SensorUsecase
	log *log.Helper
}

func NewSensorService(uc *biz.SensorUsecase, logger log.Logger) *SensorService {
	helper := log.NewHelper(logger)
	service := &SensorService{
		uc:  uc,
		log: helper,
	}

	helper.Info("Sensor service initialized successfully")
	return service
}

func (s *SensorService) CreateSensor(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
	s.log.WithContext(ctx).Infow("CreateSensor called", "name", req.Name, "type", req.Type)

	sensor, err := s.uc.CreateSensor(ctx, &types.Sensor{
		Name:        req.Name,
		Description: req.Description,
		Type:        types.SensorType(req.Type),
		Location: &types.Coordinates{
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Altitude:  req.Location.Altitude,
		},
		Metadata: req.Metadata,
		OwnerID:  req.OwnerId,
	})

	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to create sensor", "error", err)
		return &pb.CreateSensorResponse{
			Result: &pb.CreateSensorResponse_Error{
				Error: convertErrorToResponse(err),
			},
		}, nil
	}

	return &pb.CreateSensorResponse{
		Result: &pb.CreateSensorResponse_Sensor{
			Sensor: convertSensorToProto(sensor),
		},
	}, nil
}

func (s *SensorService) GetSensor(ctx context.Context, req *pb.GetSensorRequest) (*pb.GetSensorResponse, error) {
	s.log.WithContext(ctx).Infow("GetSensor called", "id", req.Id)

	sensor, err := s.uc.GetSensor(ctx, req.Id)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to get sensor", "error", err, "id", req.Id)
		return &pb.GetSensorResponse{
			Result: &pb.GetSensorResponse_Error{
				Error: convertErrorToResponse(err),
			},
		}, nil
	}

	return &pb.GetSensorResponse{
		Result: &pb.GetSensorResponse_Sensor{
			Sensor: convertSensorToProto(sensor),
		},
	}, nil
}

func (s *SensorService) UpdateSensor(ctx context.Context, req *pb.UpdateSensorRequest) (*pb.UpdateSensorResponse, error) {
	s.log.WithContext(ctx).Infow("UpdateSensor called", "id", req.Id)

	updates := &types.SensorUpdates{
		ID:              req.Id,
		Name:            stringPointer(req.Name),
		Description:     stringPointer(req.Description),
		Status:          (*types.SensorStatus)(&req.Status),
		BatteryLevel:    float64Pointer(req.BatteryLevel),
		FirmwareVersion: stringPointer(req.FirmwareVersion),
		Metadata:        req.Metadata,
	}

	if req.Location != nil {
		updates.Location = &types.Coordinates{
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Altitude:  req.Location.Altitude,
		}
	}

	sensor, err := s.uc.UpdateSensor(ctx, updates)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to update sensor", "error", err, "id", req.Id)
		return &pb.UpdateSensorResponse{
			Result: &pb.UpdateSensorResponse_Error{
				Error: convertErrorToResponse(err),
			},
		}, nil
	}

	return &pb.UpdateSensorResponse{
		Result: &pb.UpdateSensorResponse_Sensor{
			Sensor: convertSensorToProto(sensor),
		},
	}, nil
}

func (s *SensorService) DeleteSensor(ctx context.Context, req *pb.DeleteSensorRequest) (*pb.DeleteSensorResponse, error) {
	s.log.WithContext(ctx).Infow("DeleteSensor called", "id", req.Id)

	err := s.uc.DeleteSensor(ctx, req.Id)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to delete sensor", "error", err, "id", req.Id)
		return &pb.DeleteSensorResponse{
			Result: &pb.DeleteSensorResponse_Error{
				Error: convertErrorToResponse(err),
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

	filters := &types.SensorFilters{
		OwnerID:      req.OwnerId,
		Statuses:     convertStatusesToBiz(req.Statuses),
		Types:        convertTypesToBiz(req.Types),
		NamePrefix:   req.NamePrefix,
		UpdatedAfter: req.UpdatedAfter.AsTime(),
		SortBy:       req.SortBy,
		SortOrder:    types.SortOrder(req.SortOrder),
	}

	if req.BoundingBox != nil {
		filters.BoundingBox = &types.BoundingBox{
			Southwest: &types.Coordinates{
				Latitude:  req.BoundingBox.Southwest.Latitude,
				Longitude: req.BoundingBox.Southwest.Longitude,
			},
			Northeast: &types.Coordinates{
				Latitude:  req.BoundingBox.Northeast.Latitude,
				Longitude: req.BoundingBox.Northeast.Longitude,
			},
		}
	}

	if req.Pagination != nil {
		filters.PageSize = req.Pagination.PageSize
		filters.PageToken = req.Pagination.PageToken
	}

	result, err := s.uc.ListSensors(ctx, filters)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to list sensors", "error", err)
		return &pb.ListSensorsResponse{
			Result: &pb.ListSensorsResponse_Error{
				Error: convertErrorToResponse(err),
			},
		}, nil
	}

	sensors := make([]*pb.Sensor, len(result.Sensors))
	for i, sensor := range result.Sensors {
		sensors[i] = convertSensorToProto(sensor)
	}

	return &pb.ListSensorsResponse{
		Result: &pb.ListSensorsResponse_Sensors{
			Sensors: &pb.SensorList{
				Sensors: sensors,
				Pagination: &pb.PaginationResponse{
					NextPageToken: result.NextPageToken,
					TotalCount:    safeInt64ToInt32(result.TotalCount),
					HasMore:       result.HasMore,
				},
			},
		},
	}, nil
}

func (s *SensorService) SearchSensors(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error) {
	s.log.WithContext(ctx).Infow("SearchSensors called")

	query := &types.SpatialQuery{}

	switch queryType := req.Query.(type) {
	case *pb.SearchSensorsRequest_BoundingBox:
		query.BoundingBox = &types.BoundingBox{
			Southwest: &types.Coordinates{
				Latitude:  queryType.BoundingBox.Southwest.Latitude,
				Longitude: queryType.BoundingBox.Southwest.Longitude,
			},
			Northeast: &types.Coordinates{
				Latitude:  queryType.BoundingBox.Northeast.Latitude,
				Longitude: queryType.BoundingBox.Northeast.Longitude,
			},
		}
	case *pb.SearchSensorsRequest_RadiusSearch:
		query.RadiusSearch = &types.RadiusSearch{
			Center: &types.Coordinates{
				Latitude:  queryType.RadiusSearch.Center.Latitude,
				Longitude: queryType.RadiusSearch.Center.Longitude,
			},
			RadiusMeters: queryType.RadiusSearch.RadiusMeters,
		}
	case *pb.SearchSensorsRequest_PolygonSearch:
		vertices := make([]*types.Coordinates, len(queryType.PolygonSearch.Vertices))
		for i, v := range queryType.PolygonSearch.Vertices {
			vertices[i] = &types.Coordinates{
				Latitude:  v.Latitude,
				Longitude: v.Longitude,
			}
		}
		query.PolygonSearch = &types.PolygonSearch{
			Vertices: vertices,
		}
	}

	filters := &types.SensorFilters{
		OwnerID:  req.OwnerId,
		Statuses: convertStatusesToBiz(req.Statuses),
		Types:    convertTypesToBiz(req.Types),
	}

	if req.Pagination != nil {
		filters.PageSize = req.Pagination.PageSize
		filters.PageToken = req.Pagination.PageToken
	}

	result, err := s.uc.SearchSensors(ctx, query, filters)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to search sensors", "error", err)
		return &pb.SearchSensorsResponse{
			Result: &pb.SearchSensorsResponse_Error{
				Error: convertErrorToResponse(err),
			},
		}, nil
	}

	sensors := make([]*pb.Sensor, len(result.Sensors))
	for i, sensor := range result.Sensors {
		sensors[i] = convertSensorToProto(sensor)
	}

	return &pb.SearchSensorsResponse{
		Result: &pb.SearchSensorsResponse_Sensors{
			Sensors: &pb.SensorList{
				Sensors: sensors,
				Pagination: &pb.PaginationResponse{
					NextPageToken: result.NextPageToken,
					TotalCount:    safeInt64ToInt32(result.TotalCount),
					HasMore:       result.HasMore,
				},
			},
		},
	}, nil
}

func (s *SensorService) UpdateSensorLocation(ctx context.Context, req *pb.UpdateSensorLocationRequest) (*pb.UpdateSensorLocationResponse, error) {
	s.log.WithContext(ctx).Infow("UpdateSensorLocation called", "id", req.Id)

	updates := &types.SensorUpdates{
		ID: req.Id,
		Location: &types.Coordinates{
			Latitude:  req.Location.Latitude,
			Longitude: req.Location.Longitude,
			Altitude:  req.Location.Altitude,
		},
	}

	if req.BatteryLevel > 0 {
		updates.BatteryLevel = float64Pointer(req.BatteryLevel)
	}

	sensor, err := s.uc.UpdateSensor(ctx, updates)
	if err != nil {
		s.log.WithContext(ctx).Errorw("failed to update sensor location", "error", err, "id", req.Id)
		return &pb.UpdateSensorLocationResponse{
			Result: &pb.UpdateSensorLocationResponse_Error{
				Error: convertErrorToResponse(err),
			},
		}, nil
	}

	return &pb.UpdateSensorLocationResponse{
		Result: &pb.UpdateSensorLocationResponse_Sensor{
			Sensor: convertSensorToProto(sensor),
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

// safeInt64ToInt32 safely converts int64 to int32, capping at MaxInt32 to prevent overflow
func safeInt64ToInt32(value int64) int32 {
	if value > math.MaxInt32 {
		return math.MaxInt32
	}
	if value < math.MinInt32 {
		return math.MinInt32
	}
	return int32(value)
}
