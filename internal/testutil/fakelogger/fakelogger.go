package fakelogger

import (
	"go.uber.org/zap"
)

// NewFakeLogger creates a no-op zap logger for testing
// This provides consistent logger behavior across all tests without output noise
func NewFakeLogger() *zap.Logger {
	return zap.NewNop()
}
