package service

import (
	"context"

	"github.com/go-kratos/kratos/v2/log"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

type MetricsService struct {
	pb.UnimplementedMetricsServiceServer
	
	log *log.Helper
}

func NewMetricsService(logger log.Logger) *MetricsService {
	return &MetricsService{
		log: log.NewHelper(logger),
	}
}

func (s *MetricsService) GetMetrics(ctx context.Context, req *pb.MetricsRequest) (*pb.MetricsResponse, error) {
	s.log.WithContext(ctx).Infow("msg", "GetMetrics called")
	
	// TODO: Collect actual metrics from instrumenting middleware
	sensorTypesCount := map[string]int64{
		"GPS_TRACKER":      100,
		"WEATHER_STATION":  25,
		"VEHICLE_TRACKER":  50,
		"IOT_DEVICE":       75,
	}
	
	sensorStatusesCount := map[string]int64{
		"ACTIVE":      200,
		"INACTIVE":    30,
		"MAINTENANCE": 15,
		"ERROR":       5,
	}
	
	return &pb.MetricsResponse{
		TotalRequests:           1000,
		SuccessfulRequests:      950,
		FailedRequests:          50,
		AverageResponseTimeMs:   125.5,
		ActiveSensors:          200,
		TotalSensors:           250,
		SensorTypesCount:       sensorTypesCount,
		SensorStatusesCount:    sensorStatusesCount,
	}, nil
}