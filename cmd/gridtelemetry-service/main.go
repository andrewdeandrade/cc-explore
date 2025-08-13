package main

import (
	"flag"
	"fmt"
	"os"
	"sync/atomic"
	"unsafe"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"
	"go.uber.org/zap"

	"github.com/andrewdeandrade/gridtelemetry/internal/biz"
	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
	"github.com/andrewdeandrade/gridtelemetry/internal/data"
	"github.com/andrewdeandrade/gridtelemetry/internal/logger"
	"github.com/andrewdeandrade/gridtelemetry/internal/service"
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

func init() {
	flag.StringVar(&flagconf, "conf", "configs", "config path, eg: -conf configs or -conf config.yaml")
}

// setGlobalLogger atomically sets the global logger and configures kratos
func setGlobalLogger(newLogger *zap.Logger, bootstrapLogger *zap.Logger) error {
	if newLogger == nil {
		return fmt.Errorf("new logger cannot be nil")
	}

	// Sync old logger if it exists
	if oldPtr := atomic.LoadPointer(&loggerPtr); oldPtr != nil {
		if err := (*zap.Logger)(oldPtr).Sync(); err != nil && bootstrapLogger != nil {
			// Only log sync errors that aren't common environment issues
			if err.Error() != "sync /dev/stdout: bad file descriptor" &&
				err.Error() != "sync /dev/stderr: bad file descriptor" {
				bootstrapLogger.Error("Failed to sync old logger", zap.Error(err))
			}
		}
	}

	// Atomically store the new logger
	atomic.StorePointer(&loggerPtr, unsafe.Pointer(newLogger))
	Logger = newLogger // For compatibility

	// Configure kratos to use the new logger
	kratosLogger := logger.NewKratosZapLogger(newLogger)
	log.SetLogger(kratosLogger)

	return nil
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

	// Step 1: Create bootstrap logger for early application startup
	bootstrapLogger, err := logger.NewBootstrapLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create bootstrap logger: %v\n", err)
		os.Exit(1)
	}
	defer func() { _ = bootstrapLogger.Sync() }()

	bootstrapLogger.Info("Starting GridTelemetry service",
		zap.String("service.name", Name),
		zap.String("service.version", Version),
		zap.String("service.id", id))

	// Step 2: Create config loader with bootstrap logger
	configLoader := conf.NewConfigLoader()
	defer func() {
		if err := configLoader.Close(); err != nil {
			bootstrapLogger.Error("Failed to close config loader", zap.Error(err))
		}
	}()

	// Step 3: Load configuration using config loader
	bc, err := configLoader.LoadConfig(flagconf)
	if err != nil {
		bootstrapLogger.Fatal("Failed to load configuration", 
			zap.Error(err),
			zap.String("config_path", flagconf))
	}

	bootstrapLogger.Info("Configuration loaded successfully", zap.String("config_path", flagconf))

	// Step 4: Create production logger with configuration
	cfg := logger.LoggerConfig{ConfigLoader: configLoader}
	prodLogger, err := logger.NewLogger(cfg)
	if err != nil {
		bootstrapLogger.Fatal("Failed to create production logger", zap.Error(err))
	}

	// Step 5: Set global logger and configure kratos
	if err := setGlobalLogger(prodLogger, bootstrapLogger); err != nil {
		bootstrapLogger.Fatal("Failed to set global logger", zap.Error(err))
	}

	// From this point forward, use the production logger
	prodLogger.Info("Production logger initialized successfully")

	// Update config loader to use the production logger (kratos integration already handled globally)
	kratosLogger := logger.NewKratosZapLogger(prodLogger)
	configLoader.SetLogger(kratosLogger)

	// Log successful configuration parsing with non-sensitive details
	if bc.Data != nil && bc.Data.Database != nil {
		// Sanitize the database source for logging
		sanitizedSource := "[EMPTY]"
		if bc.Data.Database.Source != "" {
			// Show just the length and schema for debugging
			prefix := bc.Data.Database.Source
			if len(prefix) > 20 {
				prefix = prefix[:20] + "..."
			}
			sanitizedSource = fmt.Sprintf("[LENGTH:%d,STARTS_WITH:%s]",
				len(bc.Data.Database.Source),
				prefix)
		}

		prodLogger.Info("Database configuration loaded successfully",
			zap.String("driver", bc.Data.Database.Driver),
			zap.String("source", sanitizedSource),
			zap.Int32("max_idle_conns", bc.Data.Database.MaxIdleConns),
			zap.Int32("max_open_conns", bc.Data.Database.MaxOpenConns))
	}
	if bc.Server != nil {
		prodLogger.Info("Server configuration loaded successfully",
			zap.String("http_addr", bc.Server.Http.Addr),
			zap.String("grpc_addr", bc.Server.Grpc.Addr))
	}

	// Initialize data layer
	dataRepo, cleanup, err := data.NewData(bc.Data, kratosLogger)
	if err != nil {
		prodLogger.Fatal("Failed to initialize data layer", zap.Error(err))
	}
	defer cleanup()
	prodLogger.Info("Data layer initialized successfully")

	// Initialize business layer
	bizUsecase := biz.NewSensorUsecase(dataRepo, kratosLogger)
	prodLogger.Info("Business layer initialized successfully")

	// Initialize service layer
	sensorService := service.NewSensorService(bizUsecase, kratosLogger)
	healthService := service.NewHealthService(bc.Health, kratosLogger)
	prodLogger.Info("Service layer initialized successfully")

	// Initialize servers
	grpcServer := grpc.NewServer(
		grpc.Address(bc.Server.Grpc.Addr),
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),
		),
	)
	prodLogger.Info("gRPC server initialized", zap.String("address", bc.Server.Grpc.Addr))

	httpServer := http.NewServer(
		http.Address(bc.Server.Http.Addr),
		http.Middleware(
			recovery.Recovery(),
			tracing.Server(),
		),
	)
	prodLogger.Info("HTTP server initialized", zap.String("address", bc.Server.Http.Addr))

	// Register services
	service.RegisterServices(grpcServer, httpServer, sensorService, healthService, kratosLogger)

	app := newApp(kratosLogger, grpcServer, httpServer)
	prodLogger.Info("Application created successfully",
		zap.String("service_name", Name),
		zap.String("version", Version),
		zap.String("id", id))

	// Start and wait for stop signal
	prodLogger.Info("Starting GridTelemetry service...")
	if err := app.Run(); err != nil {
		prodLogger.Fatal("Service failed to run", zap.Error(err))
	}
}
