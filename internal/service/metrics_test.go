package service

import (
	"context"
	"sync/atomic"
	"testing"

	"github.com/go-kratos/kratos/v2/log"
	pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
)

func TestNewMetricsService(t *testing.T) {
	logger := log.DefaultLogger
	service := NewMetricsService(logger)

	if service == nil {
		t.Fatal("Expected non-nil service")
	}

	if service.log == nil {
		t.Error("Expected non-nil logger helper")
	}

	if service.startTime.IsZero() {
		t.Error("Expected non-zero start time")
	}

	// Check initial counter values
	if atomic.LoadInt64(&service.totalRequests) != 0 {
		t.Error("Expected initial totalRequests to be 0")
	}
	if atomic.LoadInt64(&service.successfulRequests) != 0 {
		t.Error("Expected initial successfulRequests to be 0")
	}
	if atomic.LoadInt64(&service.failedRequests) != 0 {
		t.Error("Expected initial failedRequests to be 0")
	}
}

func TestMetricsService_IncrementRequestCount(t *testing.T) {
	service := NewMetricsService(log.DefaultLogger)

	// Test successful and failed requests
	service.IncrementRequestCount(true)
	service.IncrementRequestCount(true)
	service.IncrementRequestCount(false)

	totalRequests := atomic.LoadInt64(&service.totalRequests)
	successfulRequests := atomic.LoadInt64(&service.successfulRequests)
	failedRequests := atomic.LoadInt64(&service.failedRequests)

	if totalRequests != 3 {
		t.Errorf("Expected totalRequests to be 3, got %d", totalRequests)
	}
	if successfulRequests != 2 {
		t.Errorf("Expected successfulRequests to be 2, got %d", successfulRequests)
	}
	if failedRequests != 1 {
		t.Errorf("Expected failedRequests to be 1, got %d", failedRequests)
	}
}

func TestMetricsService_GetMetrics(t *testing.T) {
	service := NewMetricsService(log.DefaultLogger)
	
	// Set up some test data
	service.IncrementRequestCount(true)
	service.IncrementRequestCount(true)
	service.IncrementRequestCount(false)

	ctx := context.Background()
	req := &pb.MetricsRequest{}

	resp, err := service.GetMetrics(ctx, req)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if resp == nil {
		t.Fatal("Expected non-nil response")
	}

	// Check request counters
	if resp.TotalRequests != 3 {
		t.Errorf("Expected TotalRequests to be 3, got %d", resp.TotalRequests)
	}
	if resp.SuccessfulRequests != 2 {
		t.Errorf("Expected SuccessfulRequests to be 2, got %d", resp.SuccessfulRequests)
	}
	if resp.FailedRequests != 1 {
		t.Errorf("Expected FailedRequests to be 1, got %d", resp.FailedRequests)
	}
}