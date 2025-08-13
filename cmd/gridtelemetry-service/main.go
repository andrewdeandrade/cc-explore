package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/go-kratos/kratos/v2/middleware/recovery"
	"github.com/go-kratos/kratos/v2/middleware/tracing"
	"github.com/go-kratos/kratos/v2/transport/grpc"
	"github.com/go-kratos/kratos/v2/transport/http"

	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
	"github.com/andrewdeandrade/gridtelemetry/internal/service"
	"github.com/andrewdeandrade/gridtelemetry/internal/biz"
	"github.com/andrewdeandrade/gridtelemetry/internal/data"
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
)

func init() {
	flag.StringVar(&flagconf, "conf", "configs", "config path, eg: -conf configs or -conf config.yaml")
}

// getPrefix returns the first n characters of a string for debugging
func getPrefix(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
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
	
	// Step 1: Create config loader with minimal bootstrap logger
	configLoader := conf.NewConfigLoader()
	defer func() {
		if err := configLoader.Close(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to close config loader: %v\n", err)
		}
	}()
	
	// Step 2: Load configuration using config loader
	bc, err := configLoader.LoadConfig(flagconf)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		panic(err)
	}

	// Step 2.5: Debug dump configuration (before structured logging to Kafka)
	// This helps diagnose configuration loading issues during development
	if debugErr := configLoader.DumpConfigurationDebug(); debugErr != nil {
		fmt.Fprintf(os.Stderr, "Failed to dump configuration debug: %v\n", debugErr)
		// Don't panic on debug failure - continue with service startup
	}

	// Step 3: Create properly configured logger based on loaded configuration
	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
		"service.id", id,
		"service.name", Name,
		"service.version", Version,
	)
	
	// Step 4: Update config loader with the properly configured logger
	configLoader.SetLogger(logger)
	
	// Log successful configuration parsing with non-sensitive details
	if bc.Data != nil && bc.Data.Database != nil {
		// Sanitize the database source for logging
		sanitizedSource := "[EMPTY]"
		if bc.Data.Database.Source != "" {
			// Show just the length and schema for debugging
			sanitizedSource = fmt.Sprintf("[LENGTH:%d,STARTS_WITH:%s]", 
				len(bc.Data.Database.Source), 
				getPrefix(bc.Data.Database.Source, 20))
		}
		
		log.Infow("Database configuration loaded successfully", 
			"driver", bc.Data.Database.Driver,
			"source", sanitizedSource,
			"max_idle_conns", bc.Data.Database.MaxIdleConns,
			"max_open_conns", bc.Data.Database.MaxOpenConns)
	}
	if bc.Server != nil {
		log.Infow("Server configuration loaded successfully",
			"http_addr", bc.Server.Http.Addr,
			"grpc_addr", bc.Server.Grpc.Addr)
	}

	// Initialize data layer
	dataRepo, cleanup, err := data.NewData(bc.Data, logger)
	if err != nil {
		log.Errorf("Failed to initialize data layer: %v", err)
		panic(err)
	}
	defer cleanup()
	log.Info("Data layer initialized successfully")

	// Initialize business layer
	bizUsecase := biz.NewSensorUsecase(dataRepo, logger)
	log.Info("Business layer initialized successfully")

	// Initialize service layer
	sensorService := service.NewSensorService(bizUsecase, logger)
	healthService := service.NewHealthService(bc.Health, logger)
	metricsService := service.NewMetricsService(logger)
	log.Info("Service layer initialized successfully")

	// Initialize servers
	grpcServer := grpc.NewServer(
		grpc.Address(bc.Server.Grpc.Addr),
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),
		),
	)
	log.Infow("gRPC server initialized", "address", bc.Server.Grpc.Addr)

	httpServer := http.NewServer(
		http.Address(bc.Server.Http.Addr),
		http.Middleware(
			recovery.Recovery(),
			tracing.Server(),
		),
	)
	log.Infow("HTTP server initialized", "address", bc.Server.Http.Addr)

	// Register services
	service.RegisterServices(grpcServer, httpServer, sensorService, healthService, metricsService, logger)

	app := newApp(logger, grpcServer, httpServer)
	log.Infow("Application created successfully", "service_name", Name, "version", Version, "id", id)

	// Start and wait for stop signal
	log.Info("Starting GridTelemetry service...")
	if err := app.Run(); err != nil {
		log.Errorf("Service failed to run: %v", err)
		panic(err)
	}
}