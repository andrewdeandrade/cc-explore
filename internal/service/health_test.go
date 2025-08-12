package service

import (
	"testing"
	"time"

	"github.com/go-kratos/kratos/v2/log"
	"github.com/andrewdeandrade/gridtelemetry/internal/conf"
)

func TestNewHealthService(t *testing.T) {
	logger := log.DefaultLogger
	config := &conf.Health{} // Empty config for testing
	service := NewHealthService(config, logger)

	if service == nil {
		t.Fatal("Expected non-nil service")
	}

	if service.log == nil {
		t.Error("Expected non-nil logger helper")
	}

	// Check that start time is set
	if service.startTime.IsZero() {
		t.Error("Expected non-zero start time")
	}

	// Check that version is set
	if service.version == "" {
		t.Error("Expected non-empty version")
	}
}

func TestHealthService_SetDatabase(t *testing.T) {
	config := &conf.Health{} // Empty config for testing
	service := NewHealthService(config, log.DefaultLogger)
	
	// Initially db should be nil
	if service.db != nil {
		t.Error("Expected db to be nil initially")
	}
	
	// SetDatabase should be callable (we can't easily test with real DB in unit test)
	service.SetDatabase(nil)
	
	// Should still be nil after setting to nil
	if service.db != nil {
		t.Error("Expected db to remain nil after SetDatabase(nil)")
	}
}

func TestHealthService_StartTimeTracking(t *testing.T) {
	before := time.Now()
	config := &conf.Health{} // Empty config for testing
	service := NewHealthService(config, log.DefaultLogger)
	after := time.Now()

	// Start time should be between our before and after timestamps
	if service.startTime.Before(before) || service.startTime.After(after) {
		t.Errorf("Expected start time between %v and %v, got %v", before, after, service.startTime)
	}
}