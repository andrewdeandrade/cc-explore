package service

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

type HealthService struct {
	pb.UnimplementedHealthServiceServer
	
	log       *log.Helper
	startTime time.Time
}

func NewHealthService(logger log.Logger) *HealthService {
	return &HealthService{
		log:       log.NewHelper(logger),
		startTime: time.Now(),
	}
}

func (s *HealthService) Check(ctx context.Context, req *pb.HealthRequest) (*pb.HealthResponse, error) {
	s.log.WithContext(ctx).Infow("msg", "Health check requested")
	
	uptime := time.Since(s.startTime).Seconds()
	
	// TODO: Add actual health checks for database, redis, etc.
	checks := map[string]string{
		"database": "healthy",
		"redis":    "healthy", 
		"memory":   "healthy",
	}
	
	return &pb.HealthResponse{
		Status:        pb.HealthStatus_HEALTH_STATUS_HEALTHY,
		Version:       "v1.0.0",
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
			uptime := time.Since(s.startTime).Seconds()
			
			checks := map[string]string{
				"database": "healthy",
				"redis":    "healthy",
				"memory":   "healthy",
			}
			
			response := &pb.HealthResponse{
				Status:        pb.HealthStatus_HEALTH_STATUS_HEALTHY,
				Version:       "v1.0.0",
				UptimeSeconds: int64(uptime),
				Checks:        checks,
			}
			
			if err := stream.Send(response); err != nil {
				s.log.Errorw("msg", "Failed to send health status", "error", err)
				return err
			}
		}
	}
}