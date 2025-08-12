package service

import (
	"context"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

type MetricsServiceService struct {
	pb.UnimplementedMetricsServiceServer
}

func NewMetricsServiceService() *MetricsServiceService {
	return &MetricsServiceService{}
}

func (s *MetricsServiceService) GetMetrics(ctx context.Context, req *pb.MetricsRequest) (*pb.MetricsResponse, error) {
	return &pb.MetricsResponse{}, nil
}
