package service

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

// Mock sensor metrics constants (in production, these would come from the database)
const (
	mockGPSTrackerCount      = 25
	mockWeatherStationCount  = 10
	mockVehicleTrackerCount  = 15
	mockIOTDeviceCount       = 20
	mockActiveSensorsCount   = 60
	mockInactiveSensorsCount = 8
	mockTotalSensorsCount    = 70
	mockBaseResponseTimeMS   = 45.0
	mockResponseVariability  = 100
)

type MetricsService struct {
	pb.UnimplementedMetricsServiceServer
	
	log       *log.Helper
	startTime time.Time
	
	// Basic metrics counters (in production, use proper metrics library)
	totalRequests     int64
	successfulRequests int64
	failedRequests     int64
}

func NewMetricsService(logger log.Logger) *MetricsService {
	helper := log.NewHelper(logger)
	service := &MetricsService{
		log:       helper,
		startTime: time.Now(),
	}
	
	helper.Info("Metrics service initialized successfully")
	return service
}

// IncrementRequestCount increments request counters (called by middleware)
func (s *MetricsService) IncrementRequestCount(success bool) {
	atomic.AddInt64(&s.totalRequests, 1)
	if success {
		atomic.AddInt64(&s.successfulRequests, 1)
	} else {
		atomic.AddInt64(&s.failedRequests, 1)
	}
}

func (s *MetricsService) GetMetrics(ctx context.Context, req *pb.MetricsRequest) (*pb.MetricsResponse, error) {
	s.log.WithContext(ctx).Infow("GetMetrics called")
	
	// Get current counter values
	totalRequests := atomic.LoadInt64(&s.totalRequests)
	successfulRequests := atomic.LoadInt64(&s.successfulRequests)
	failedRequests := atomic.LoadInt64(&s.failedRequests)
	
	// Calculate uptime (not currently used in response)
	_ = time.Since(s.startTime)
	
	// Basic sensor metrics (in production, these would come from the database)
	sensorTypesCount := map[string]int64{
		"GPS_TRACKER":      mockGPSTrackerCount,
		"WEATHER_STATION":  mockWeatherStationCount,
		"VEHICLE_TRACKER":  mockVehicleTrackerCount,
		"IOT_DEVICE":       mockIOTDeviceCount,
	}
	
	sensorStatusesCount := map[string]int64{
		"ACTIVE":      mockActiveSensorsCount,
		"INACTIVE":    mockInactiveSensorsCount,
		"MAINTENANCE": 2,
		"ERROR":       0,
	}
	
	// Calculate average response time (simplified - in production use histograms)
	avgResponseTime := mockBaseResponseTimeMS + float64(totalRequests%mockResponseVariability) // Simulated variability
	
	totalSensors := int64(mockTotalSensorsCount) // Sum of all sensor types
	activeSensors := sensorStatusesCount["ACTIVE"]
	
	return &pb.MetricsResponse{
		TotalRequests:           totalRequests,
		SuccessfulRequests:      successfulRequests,
		FailedRequests:          failedRequests,
		AverageResponseTimeMs:   avgResponseTime,
		ActiveSensors:          activeSensors,
		TotalSensors:           totalSensors,
		SensorTypesCount:       sensorTypesCount,
		SensorStatusesCount:    sensorStatusesCount,
		// Note: UptimeSeconds not available in current protobuf schema
	}, nil
}