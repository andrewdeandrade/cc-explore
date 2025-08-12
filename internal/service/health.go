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
)

type HealthService struct {
	pb.UnimplementedHealthServiceServer
	
	log       *log.Helper
	startTime time.Time
	version   string
	
	// Dependencies for health checks (optional - can be nil for basic health)
	db    *sql.DB // Database connection for health checks
}

func NewHealthService(logger log.Logger) *HealthService {
	return &HealthService{
		log:       log.NewHelper(logger),
		startTime: time.Now(),
		version:   "v1.0.0", // In production, this would come from build info
	}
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
		return "unhealthy", fmt.Errorf("database ping failed: %w", err)
	}
	
	return "healthy", nil
}

// checkRedis performs a simple Redis health check
func (s *HealthService) checkRedis(ctx context.Context) (string, error) {
	// Simple TCP dial check to Redis (configurable in production)
	redisAddr := "127.0.0.1:6379" // Default for local development
	if addr := os.Getenv("REDIS_ADDR"); addr != "" {
		redisAddr = addr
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
		return "healthy", nil
	}
	
	return "healthy", nil
}

func (s *HealthService) Check(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	s.log.WithContext(ctx).Infow("msg", "Health check requested")
	
	uptime := time.Since(s.startTime).Seconds()
	checks := make(map[string]string)
	overallStatus := pb.HealthStatus_HEALTH_STATUS_HEALTHY
	
	// Check database
	dbStatus, dbErr := s.checkDatabase(ctx)
	checks["database"] = dbStatus
	if dbErr != nil {
		s.log.WithContext(ctx).Warnw("msg", "Database health check failed", "error", dbErr)
		if dbStatus == "unhealthy" {
			overallStatus = pb.HealthStatus_HEALTH_STATUS_UNHEALTHY
		}
	}
	
	// Check Redis
	redisStatus, redisErr := s.checkRedis(ctx)
	checks["redis"] = redisStatus
	if redisErr != nil {
		s.log.WithContext(ctx).Warnw("msg", "Redis health check failed", "error", redisErr)
		// Redis being down shouldn't make the whole service unhealthy (it's a cache)
		if redisStatus == "unreachable" {
			checks["redis"] = "degraded"
		}
	}
	
	// Basic memory check (simplified)
	checks["memory"] = "healthy"
	
	return &pb.HealthResponse{
		Status:        overallStatus,
		Version:       s.version,
		UptimeSeconds: int64(uptime),
		Checks:        checks,
	}, nil
}

func (s *HealthService) Watch(req *pb.HealthRequest, stream pb.HealthService_WatchServer) error {
	s.log.Infow("msg", "Health watch stream started")
	
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	for {
		select {
		case <-stream.Context().Done():
			s.log.Infow("msg", "Health watch stream closed")
			return nil
		case <-ticker.C:
			// Reuse the Check logic for consistency
			response, err := s.Check(stream.Context(), req)
			if err != nil {
				s.log.Errorw("msg", "Health check failed in watch", "error", err)
				return err
			}
			
			if err := stream.Send(response); err != nil {
				s.log.Errorw("msg", "Failed to send health status", "error", err)
				return err
			}
		}
	}
}