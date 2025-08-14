package main

import (
	"flag"
	"fmt"
	"os"
	"sync/atomic"
	"unsafe"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/env"
	"github.com/go-kratos/kratos/v2/config/file"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	"github.com/jonboulle/clockwork"
	"go.uber.org/zap"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/logger"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/metrics"
	"github.com/andrewdeandrade/gridtelemetry/internal/common/middleware"
	sensorcontroller "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/controllers/sensor"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/gateways"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers/grpc/health"
	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/handlers/grpc/sensor"
)

// go build -ldflags "-X main.Version=x.y.z"
var (
	// Name is the name of the compiled software.
	Name string = "gridtelemetry-service"
	// Version is the version of the compiled software.
	Version string = "v1.0.0"
	// flagconf is the config flag.
	flagconf string

	id, _ = os.Hostname()

	// Global logger pointer for atomic operations
	loggerPtr unsafe.Pointer
	// Global logger for compatibility
	Logger *zap.Logger
)

// Configuration structure for GridTelemetry service
var conf struct {
	Environment string `json:"environment" yaml:"environment"`
	Server      struct {
		HTTP struct {
			Addr    string `json:"addr" yaml:"addr"`
			Timeout int32  `json:"timeout" yaml:"timeout"`
		} `json:"http" yaml:"http"`
		GRPC struct {
			Addr    string `json:"addr" yaml:"addr"`
			Timeout int32  `json:"timeout" yaml:"timeout"`
		} `json:"grpc" yaml:"grpc"`
	} `json:"server" yaml:"server"`
	Data      gateways.Config `json:"data" yaml:"data"`
	Telemetry struct {
		Logging logger.Config `json:"logging" yaml:"logging"`
		Metrics struct {
			Enabled    bool   `json:"enabled" yaml:"enabled"`
			Namespace  string `json:"namespace" yaml:"namespace"`
			Subsystem  string `json:"subsystem" yaml:"subsystem"`
			Endpoint   string `json:"endpoint" yaml:"endpoint"`
			CommonTags struct {
				ServiceName    string `json:"service_name" yaml:"service_name"`
				ServiceVersion string `json:"service_version" yaml:"service_version"`
				Environment    string `json:"environment" yaml:"environment"`
			} `json:"common_tags" yaml:"common_tags"`
		} `json:"metrics" yaml:"metrics"`
	} `json:"telemetry" yaml:"telemetry"`
	Health health.Config `json:"health" yaml:"health"`
}

func init() {
	flag.StringVar(&flagconf, "conf", "configs", "config path, eg: -conf configs or -conf config.yaml")
}

// setGlobalLogger atomically sets the global logger and configures kratos
func setGlobalLogger(newLogger, bootstrapLogger *zap.Logger) error {
	if newLogger == nil {
		return fmt.Errorf("new logger cannot be nil")
	}

	syncOldLoggerSafely(bootstrapLogger)
	setNewLoggerGlobally(newLogger)

	return nil
}

// syncOldLoggerSafely synchronizes the old logger if it exists, ignoring common test errors
func syncOldLoggerSafely(bootstrapLogger *zap.Logger) {
	oldPtr := atomic.LoadPointer(&loggerPtr)
	if oldPtr == nil {
		return
	}

	oldLogger := (*zap.Logger)(oldPtr)
	if err := oldLogger.Sync(); err != nil && bootstrapLogger != nil {
		if !isCommonSyncError(err) {
			bootstrapLogger.Error("Failed to sync old logger", zap.Error(err))
		}
	}
}

// isCommonSyncError checks if the error is a common test environment sync error
func isCommonSyncError(err error) bool {
	errStr := err.Error()
	return errStr == "sync /dev/stdout: bad file descriptor" ||
		errStr == "sync /dev/stderr: bad file descriptor"
}

// setNewLoggerGlobally atomically sets the new logger and configures kratos
func setNewLoggerGlobally(newLogger *zap.Logger) {
	atomic.StorePointer(&loggerPtr, unsafe.Pointer(newLogger))
	Logger = newLogger

	kratosLogger := logger.NewKratosZapLogger(newLogger)
	log.SetLogger(kratosLogger)
}

func newApp(logger log.Logger, gs *grpc.Server, hs *http.Server) *kratos.App {
	return kratos.New(
		kratos.ID(id),
		kratos.Name(Name),
		kratos.Version(Version),
		kratos.Metadata(map[string]string{}),
		kratos.Logger(logger),
		kratos.Server(
			gs,
			hs,
		),
	)
}

func main() {
	flag.Parse()


	bootstrapLogger, err := initializeBootstrapLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create bootstrap logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = bootstrapLogger.Sync() }()

	bootstrapLogger.Info("Starting GridTelemetry service",
		zap.String("service.name", Name),
		zap.String("service.version", Version),
		zap.String("service.id", id))

	if err := loadConfiguration(bootstrapLogger); err != nil {
		bootstrapLogger.Fatal("Configuration loading failed", zap.Error(err))
	}

	prodLogger, kratosLogger, err := setupLoggers(bootstrapLogger)
	if err != nil {
		bootstrapLogger.Fatal("Logger setup failed", zap.Error(err))
	}

	clock, metricsCollector, metricsMiddleware, err := initializeInfrastructure(prodLogger, kratosLogger)
	if err != nil {
		prodLogger.Fatal("Infrastructure initialization failed", zap.Error(err))
	}

	sensorGateway, cleanup, err := initializeDataLayer(clock, kratosLogger, metricsCollector, prodLogger)
	if err != nil {
		prodLogger.Fatal("Data layer initialization failed", zap.Error(err))
	}
	defer cleanup()

	sensorService, healthService := initializeServices(sensorGateway, clock, kratosLogger, prodLogger)

	grpcServer, httpServer := initializeServers(metricsMiddleware, prodLogger, kratosLogger)

	handlers.RegisterServices(grpcServer, httpServer, sensorService, healthService, metricsCollector, kratosLogger)

	app := newApp(kratosLogger, grpcServer, httpServer)
	prodLogger.Info("Application created successfully",
		zap.String("service_name", Name),
		zap.String("version", Version),
		zap.String("id", id))

	prodLogger.Info("Starting GridTelemetry service...")
	if err := app.Run(); err != nil {
		prodLogger.Fatal("Service failed to run", zap.Error(err))
	}
}

// initializeBootstrapLogger creates the bootstrap logger for early application startup
func initializeBootstrapLogger() (*zap.Logger, error) {
	return logger.NewBootstrapLogger()
}

// loadConfiguration loads and validates the application configuration
func loadConfiguration(bootstrapLogger *zap.Logger) error {
	configLoader := config.New(
		config.WithSource(
			file.NewSource("internal/services/gridtelemetry/config/config.yaml"),
			env.NewSource(),
		),
	)
	defer configLoader.Close()

	if err := configLoader.Load(); err != nil {
		return fmt.Errorf("failed to load configuration: %w", err)
	}

	if err := configLoader.Scan(&conf); err != nil {
		return fmt.Errorf("failed to scan configuration: %w", err)
	}

	bootstrapLogger.Info("Configuration loaded successfully", zap.String("config_path", flagconf))
	return nil
}

// setupLoggers initializes production logger and kratos logger
func setupLoggers(bootstrapLogger *zap.Logger) (*zap.Logger, log.Logger, error) {
	prodLogger, err := logger.NewLogger(logger.LoggerParams{
		Config:  &conf.Telemetry.Logging,
		Metrics: nil,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create production logger: %w", err)
	}

	if err := setGlobalLogger(prodLogger, bootstrapLogger); err != nil {
		return nil, nil, fmt.Errorf("failed to set global logger: %w", err)
	}

	kratosLogger := logger.NewKratosZapLogger(prodLogger)
	prodLogger.Info("Production logger initialized successfully")
	prodLogger.Info("Server configuration loaded successfully",
		zap.String("http_addr", conf.Server.HTTP.Addr),
		zap.String("grpc_addr", conf.Server.GRPC.Addr))

	return prodLogger, kratosLogger, nil
}

// initializeInfrastructure sets up clock, metrics, and middleware
func initializeInfrastructure(prodLogger *zap.Logger, kratosLogger log.Logger) (clockwork.Clock, metrics.Metrics, *middleware.MetricsMiddleware, error) {
	clock := clockwork.NewRealClock()
	prodLogger.Info("Clock initialized successfully")

	metricsConfig := createMetricsConfig()
	metricsCollector, err := metrics.NewPrometheus(metrics.PrometheusParams{
		Config: metricsConfig,
		Logger: kratosLogger,
	})
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to initialize metrics: %w", err)
	}
	prodLogger.Info("Metrics initialized successfully")

	metricsMiddleware := middleware.NewMetricsMiddleware(metricsCollector, kratosLogger)

	return clock, metricsCollector, metricsMiddleware, nil
}

// createMetricsConfig creates metrics configuration from loaded config
func createMetricsConfig() *metrics.Config {
	return &metrics.Config{
		Enabled:   conf.Telemetry.Metrics.Enabled,
		Namespace: conf.Telemetry.Metrics.Namespace,
		Subsystem: conf.Telemetry.Metrics.Subsystem,
		Endpoint:  conf.Telemetry.Metrics.Endpoint,
		CommonTags: struct {
			ServiceName    string `json:"service_name" yaml:"service_name"`
			ServiceVersion string `json:"service_version" yaml:"service_version"`
			Environment    string `json:"environment" yaml:"environment"`
		}{
			ServiceName:    conf.Telemetry.Metrics.CommonTags.ServiceName,
			ServiceVersion: conf.Telemetry.Metrics.CommonTags.ServiceVersion,
			Environment:    conf.Telemetry.Metrics.CommonTags.Environment,
		},
		LatencyBuckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0},
	}
}

// initializeDataLayer initializes the sensor gateway
func initializeDataLayer(clock clockwork.Clock, kratosLogger log.Logger, metricsCollector metrics.Metrics, prodLogger *zap.Logger) (sensorcontroller.SensorGateway, func(), error) {
	sensorGateway, cleanup, err := gateways.NewSensorGateway(gateways.SensorGatewayParams{
		Config:  &conf.Data,
		Clock:   clock,
		Logger:  kratosLogger,
		Metrics: metricsCollector,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("failed to initialize sensor gateway: %w", err)
	}

	prodLogger.Info("Sensor gateway initialized successfully")
	return sensorGateway, cleanup, nil
}

// initializeServices initializes business and service layers
func initializeServices(sensorGateway sensorcontroller.SensorGateway, clock clockwork.Clock, kratosLogger log.Logger, prodLogger *zap.Logger) (*sensor.SensorService, *health.HealthService) {
	sensorController := sensorcontroller.NewSensorController(sensorcontroller.SensorControllerParams{
		Gateway: sensorGateway,
		Clock:   clock,
		Logger:  kratosLogger,
	})
	prodLogger.Info("Business layer initialized successfully")

	sensorService := sensor.NewSensorService(sensor.SensorServiceParams{
		Controller: sensorController,
		Clock:      clock,
		Logger:     kratosLogger,
	})
	healthService := health.NewHealthService(health.HealthServiceParams{
		Config: &conf.Health,
		Clock:  clock,
		Logger: kratosLogger,
	})
	prodLogger.Info("Service layer initialized successfully")

	return sensorService, healthService
}

// initializeServers sets up gRPC and HTTP servers
func initializeServers(metricsMiddleware *middleware.MetricsMiddleware, prodLogger *zap.Logger, kratosLogger log.Logger) (*grpc.Server, *http.Server) {
	// Create tenancy middleware for request isolation
	tenancyMiddleware := middleware.TenancyMiddleware(kratosLogger)

	grpcServer := grpc.NewServer(
		grpc.Address(conf.Server.GRPC.Addr),
		grpc.Middleware(
			recovery.Recovery(),
			tenancyMiddleware, // Add tenancy middleware early in the chain
			tracing.Server(),
			metricsMiddleware.Server(),
		),
	)
	prodLogger.Info("gRPC server initialized with tenancy middleware", zap.String("address", conf.Server.GRPC.Addr))

	httpServer := http.NewServer(
		http.Address(conf.Server.HTTP.Addr),
		http.Middleware(
			recovery.Recovery(),
			tenancyMiddleware, // Add tenancy middleware early in the chain
			tracing.Server(),
			metricsMiddleware.Server(),
		),
	)
	prodLogger.Info("HTTP server initialized with tenancy middleware", zap.String("address", conf.Server.HTTP.Addr))

	return grpcServer, httpServer
}
