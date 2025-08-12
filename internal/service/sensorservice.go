package service

import (
	"context"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

type SensorServiceService struct {
	pb.UnimplementedSensorServiceServer
}

func NewSensorServiceService() *SensorServiceService {
	return &SensorServiceService{}
}

func (s *SensorServiceService) CreateSensor(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
	return &pb.CreateSensorResponse{}, nil
}
func (s *SensorServiceService) GetSensor(ctx context.Context, req *pb.GetSensorRequest) (*pb.GetSensorResponse, error) {
	return &pb.GetSensorResponse{}, nil
}
func (s *SensorServiceService) UpdateSensor(ctx context.Context, req *pb.UpdateSensorRequest) (*pb.UpdateSensorResponse, error) {
	return &pb.UpdateSensorResponse{}, nil
}
func (s *SensorServiceService) DeleteSensor(ctx context.Context, req *pb.DeleteSensorRequest) (*pb.DeleteSensorResponse, error) {
	return &pb.DeleteSensorResponse{}, nil
}
func (s *SensorServiceService) ListSensors(ctx context.Context, req *pb.ListSensorsRequest) (*pb.ListSensorsResponse, error) {
	return &pb.ListSensorsResponse{}, nil
}
func (s *SensorServiceService) SearchSensors(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error) {
	return &pb.SearchSensorsResponse{}, nil
}
func (s *SensorServiceService) UpdateSensorLocation(ctx context.Context, req *pb.UpdateSensorLocationRequest) (*pb.UpdateSensorLocationResponse, error) {
	return &pb.UpdateSensorLocationResponse{}, nil
}
func (s *SensorServiceService) BatchUpdateSensors(ctx context.Context, req *pb.BatchUpdateSensorsRequest) (*pb.BatchUpdateSensorsResponse, error) {
	return &pb.BatchUpdateSensorsResponse{}, nil
}
