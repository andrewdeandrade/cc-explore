package health

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/jonboulle/clockwork"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

const (
	// HealthStatusHealthy represents a healthy status
	HealthStatusHealthy = "healthy"
	// HealthStatusUnhealthy represents an unhealthy status
	HealthStatusUnhealthy = "unhealthy"
)

// Config represents the configuration for the health service
type Config struct {
	Checks []struct {
		Name            string `json:"name" yaml:"name"`
		Addr            string `json:"addr" yaml:"addr"`
		TimeoutSeconds  int32  `json:"timeout_seconds" yaml:"timeout_seconds"`
		IntervalSeconds int32  `json:"interval_seconds" yaml:"interval_seconds"`
		Retries         int32  `json:"retries" yaml:"retries"`
	} `json:"checks" yaml:"checks"`
}

type HealthService struct {
	pb.UnimplementedHealthServiceServer

	log       *log.Helper
	clock     clockwork.Clock
	startTime time.Time
	version   string
	config    *Config // Health configuration

	// Dependencies for health checks (optional - can be nil for basic health)
	db *sql.DB // Database connection for health checks
}

// HealthServiceParams holds the parameters for creating a new HealthService
type HealthServiceParams struct {
	Config *Config
	Clock  clockwork.Clock
	Logger log.Logger
}

func NewHealthService(params HealthServiceParams) *HealthService {
	helper := log.NewHelper(params.Logger)
	service := &HealthService{
		log:       helper,
		clock:     params.Clock,
		startTime: params.Clock.Now(),
		version:   "v1.0.0", // In production, this would come from build info
		config:    params.Config,
	}

	// Log successful initialization
	checkCount := 0
	if params.Config != nil {
		checkCount = len(params.Config.Checks)
	}
	helper.Infow("Health service initialized successfully",
		"version", service.version,
		"health_checks_configured", checkCount)

	return service
}

// SetDatabase sets the database connection for health checks
func (s *HealthService) SetDatabase(db *sql.DB) {
	s.db = db
}

// checkDatabase performs a simple database health check
func (s *HealthService) checkDatabase(ctx context.Context) (string, error) {
	if s.db == nil {
		return "not_configured", nil
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	err := s.db.PingContext(ctx)
	if err != nil {
		return HealthStatusUnhealthy, fmt.Errorf("database ping failed: %w", err)
	}

	return HealthStatusHealthy, nil
}

func (s *HealthService) Check(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	s.log.WithContext(ctx).Infow("Health check requested")

	uptime := s.clock.Since(s.startTime).Seconds()
	checks := make(map[string]string)
	overallStatus := pb.HealthStatus_HEALTH_STATUS_HEALTHY

	// Check database
	dbStatus, dbErr := s.checkDatabase(ctx)
	checks["database"] = dbStatus
	if dbErr != nil {
		s.log.WithContext(ctx).Warnw("Database health check failed", "error", dbErr)
		if dbStatus == HealthStatusUnhealthy {
			overallStatus = pb.HealthStatus_HEALTH_STATUS_UNHEALTHY
		}
	}

	// Basic memory check (simplified)
	checks["memory"] = HealthStatusHealthy

	return &pb.HealthResponse{
		Status:        overallStatus,
		Version:       s.version,
		UptimeSeconds: int64(uptime),
		Checks:        checks,
	}, nil
}

func (s *HealthService) Watch(req *pb.HealthRequest, stream pb.HealthService_WatchServer) error {
	s.log.Infow("Health watch stream started")

	ticker := s.clock.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stream.Context().Done():
			s.log.Infow("Health watch stream closed")
			return nil
		case <-ticker.Chan():
			if err := s.sendHealthUpdate(req, stream); err != nil {
				return err
			}
		}
	}
}

// sendHealthUpdate performs a health check and sends the result to the stream
func (s *HealthService) sendHealthUpdate(req *pb.HealthRequest, stream pb.HealthService_WatchServer) error {
	response, err := s.Check(stream.Context(), req)
	if err != nil {
		s.log.Errorw("Health check failed in watch", "error", err)
		return err
	}

	if err := stream.Send(response); err != nil {
		s.log.Errorw("Failed to send health status", "error", err)
		return err
	}

	return nil
}
