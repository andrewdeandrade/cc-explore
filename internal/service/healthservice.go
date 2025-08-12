package service

import (
	"context"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

type HealthServiceService struct {
	pb.UnimplementedHealthServiceServer
}

func NewHealthServiceService() *HealthServiceService {
	return &HealthServiceService{}
}

func (s *HealthServiceService) Check(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	return &pb.HealthResponse{}, nil
}
func (s *HealthServiceService) Watch(req *pb.HealthRequest, conn pb.HealthService_WatchServer) error {
	for {
		err := conn.Send(&pb.HealthResponse{})
		if err != nil {
			return err
		}
	}
}
