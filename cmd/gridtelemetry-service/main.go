package main

import (
	"flag"
	"os"

	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/go-kratos/kratos/v2/config/file"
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
	logger := log.With(log.NewStdLogger(os.Stdout),
		"ts", log.DefaultTimestamp,
		"caller", log.DefaultCaller,
		"service.id", id,
		"service.name", Name,
		"service.version", Version,
	)

	c := config.New(
		config.WithSource(
			file.NewSource(flagconf),
		),
	)
	defer func() {
		if err := c.Close(); err != nil {
			log.Errorf("Failed to close config: %v", err)
		}
	}()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc conf.Bootstrap
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	// Initialize data layer
	dataRepo, cleanup, err := data.NewData(bc.Data, logger)
	if err != nil {
		panic(err)
	}
	defer cleanup()

	// Initialize business layer
	bizUsecase := biz.NewSensorUsecase(dataRepo, logger)

	// Initialize service layer
	sensorService := service.NewSensorService(bizUsecase, logger)
	healthService := service.NewHealthService(logger)
	metricsService := service.NewMetricsService(logger)

	// Initialize servers
	grpcServer := grpc.NewServer(
		grpc.Address(bc.Server.Grpc.Addr),
		grpc.Middleware(
			recovery.Recovery(),
			tracing.Server(),
		),
	)

	httpServer := http.NewServer(
		http.Address(bc.Server.Http.Addr),
		http.Middleware(
			recovery.Recovery(),
			tracing.Server(),
		),
	)

	// Register services
	service.RegisterServices(grpcServer, httpServer, sensorService, healthService, metricsService)

	app := newApp(logger, grpcServer, httpServer)

	// Start and wait for stop signal
	if err := app.Run(); err != nil {
		panic(err)
	}
}