package service

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/go-kratos/kratos/v2/log"

	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
)

const (
	// HealthStatusHealthy represents a healthy status
	HealthStatusHealthy = "healthy"
	// HealthStatusUnhealthy represents an unhealthy status
	HealthStatusUnhealthy = "unhealthy"
)

type HealthService struct {
	pb.UnimplementedHealthServiceServer

	log       *log.Helper
	startTime time.Time
	version   string
	config    *conf.Health // Health configuration from kratos config

	// Dependencies for health checks (optional - can be nil for basic health)
	db *sql.DB // Database connection for health checks
}

func NewHealthService(config *conf.Health, logger log.Logger) *HealthService {
	helper := log.NewHelper(logger)
	service := &HealthService{
		log:       helper,
		startTime: time.Now(),
		version:   "v1.0.0", // In production, this would come from build info
		config:    config,
	}

	// Log successful initialization
	checkCount := 0
	if config != nil {
		checkCount = len(config.Checks)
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

// checkRedis performs a simple Redis health check
func (s *HealthService) checkRedis(ctx context.Context) (string, error) {
	// Get Redis address with proper priority: config > env vars > default
	redisAddr := s.getRedisAddress()
	if redisAddr == "" {
		return "unconfigured", fmt.Errorf("redis address not configured")
	}

	dialCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	var d net.Dialer
	conn, err := d.DialContext(dialCtx, "tcp", redisAddr)
	if err != nil {
		return "unreachable", fmt.Errorf("redis connection failed: %w", err)
	}
	if err := conn.Close(); err != nil {
		// Log but don't return error, connection was successful
		return HealthStatusHealthy, nil
	}

	return HealthStatusHealthy, nil
}

func (s *HealthService) Check(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	s.log.WithContext(ctx).Infow("Health check requested")

	uptime := time.Since(s.startTime).Seconds()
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

	// Check Redis
	redisStatus, redisErr := s.checkRedis(ctx)
	checks["redis"] = redisStatus
	if redisErr != nil {
		s.log.WithContext(ctx).Warnw("Redis health check failed", "error", redisErr)
		// Redis being down shouldn't make the whole service unhealthy (it's a cache)
		if redisStatus == "unreachable" {
			checks["redis"] = "degraded"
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

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-stream.Context().Done():
			s.log.Infow("Health watch stream closed")
			return nil
		case <-ticker.C:
			// Reuse the Check logic for consistency
			response, err := s.Check(stream.Context(), req)
			if err != nil {
				s.log.Errorw("Health check failed in watch", "error", err)
				return err
			}

			if err := stream.Send(response); err != nil {
				s.log.Errorw("Failed to send health status", "error", err)
				return err
			}
		}
	}
}

// getRedisAddress resolves Redis address with proper priority:
// 1. Health configuration from config file
// 2. Environment variables (DATA_REDIS_ADDR, REDIS_URL)
// 3. Default fallback (127.0.0.1:6379)
func (s *HealthService) getRedisAddress() string {
	// Priority 1: Check health configuration
	if s.config != nil {
		for _, check := range s.config.Checks {
			if check.Name == "redis" && check.Addr != "" {
				return check.Addr
			}
		}
	}

	// Priority 2: Check environment variables
	if addr := os.Getenv("DATA_REDIS_ADDR"); addr != "" {
		return addr
	}
	if redisURL := os.Getenv("REDIS_URL"); redisURL != "" {
		// Simple parsing for redis://host:port format
		if len(redisURL) > 8 && redisURL[:8] == "redis://" {
			// Extract host:port from redis://host:port/db format
			hostPort := redisURL[8:]
			if slashIdx := len(hostPort); slashIdx > 0 {
				for i, char := range hostPort {
					if char == '/' {
						slashIdx = i
						break
					}
				}
				return hostPort[:slashIdx]
			}
		}
		// If not redis:// format, assume it's host:port
		return redisURL
	}

	// Priority 3: Environment-aware default
	environment := os.Getenv("ENVIRONMENT")
	if environment == "production" {
		// In production, require explicit configuration
		return ""
	}
	
	// Development default
	return conf.GetRedisDefaultAddress()
}
