package service

import (
	"github.com/go-kratos/kratos/v2/log"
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
	logger log.Logger,
) {
	helper := log.NewHelper(logger)
	
	// Register gRPC services
	pb.RegisterSensorServiceServer(grpcServer, sensorService)
	pb.RegisterHealthServiceServer(grpcServer, healthService)
	pb.RegisterMetricsServiceServer(grpcServer, metricsService)
	helper.Info("gRPC services registered successfully")
	
	// Register basic HTTP routes
	RegisterHTTPRoutes(httpServer, sensorService, healthService, metricsService)
	helper.Info("HTTP routes registered successfully")
}