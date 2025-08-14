package fakekratoslogger

import (
	"github.com/go-kratos/kratos/v2/log"
)

// FakeKratosLogger creates a no-op Kratos logger for testing
// This is used when components require log.Logger interface
type FakeKratosLogger struct{}

func (f *FakeKratosLogger) Log(level log.Level, keyvals ...interface{}) error {
	// No-op implementation for tests
	return nil
}

// NewFakeKratosLogger creates a no-op Kratos logger
func NewFakeKratosLogger() log.Logger {
	return &FakeKratosLogger{}
}
