package handlers

import (
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/metrics"
	grpchealth "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers/grpc/health"
	grpcsensor "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers/grpc/sensor"
	httphandlers "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers/http"
)

// RegisterServices registers all gRPC and HTTP services
func RegisterServices(
	grpcServer *grpc.Server,
	httpServer *http.Server,
	sensorService *grpcsensor.SensorService,
	healthService *grpchealth.HealthService,
	metricsCollector metrics.Metrics,
	logger log.Logger,
) {
	helper := log.NewHelper(logger)

	// Register gRPC services with the underlying gRPC server
	pb.RegisterSensorServiceServer(grpcServer.Server, sensorService)
	pb.RegisterHealthServiceServer(grpcServer.Server, healthService)
	helper.Info("gRPC services registered successfully")

	// Register basic HTTP routes
	httphandlers.RegisterHTTPRoutes(httpServer, sensorService, healthService)

	// Register metrics endpoint
	httpServer.Handle("/metrics", metricsCollector.HTTPHandler())
	helper.Info("HTTP routes and metrics endpoint registered successfully")
}
