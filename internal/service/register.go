package service

import (
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

// RegisterServices registers all gRPC and HTTP services
func RegisterServices(
	grpcServer *grpc.Server,
	httpServer *http.Server,
	sensorService *SensorService,
	healthService *HealthService,
	metricsService *MetricsService,
) {
	// Register gRPC services
	pb.RegisterSensorServiceServer(grpcServer, sensorService)
	pb.RegisterHealthServiceServer(grpcServer, healthService)
	pb.RegisterMetricsServiceServer(grpcServer, metricsService)
	
	// TODO: Register HTTP handlers when Envoy proxy is not used
	// For now, we rely on Envoy for gRPC-to-HTTP translation
}