package logger

import (
	"context"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// ContextLogger provides context-aware logging with automatic tenancy field injection
type ContextLogger struct {
	logger *zap.Logger
}

// NewContextLogger creates a new context-aware logger wrapper
func NewContextLogger(logger *zap.Logger) *ContextLogger {
	return &ContextLogger{
		logger: logger,
	}
}

// WithContext returns a logger that automatically includes tenancy and test name from context
func (cl *ContextLogger) WithContext(ctx context.Context) *zap.Logger {
	fields := ExtractFieldsFromContext(ctx)
	return cl.logger.With(fields...)
}

// ExtractFieldsFromContext extracts tenancy and test name fields from context
func ExtractFieldsFromContext(ctx context.Context) []zap.Field {
	var fields []zap.Field

	// Extract tenancy information
	if tenancyID, err := tenancy.GetTenancy(ctx); err == nil {
		fields = append(fields, zap.String("tenancy", tenancyID))
		fields = append(fields, zap.String("tenancy_type", tenancy.GetTenancyType(tenancyID)))

		// Add boolean flags for easy filtering in logs
		fields = append(fields, zap.Bool("is_production", tenancy.IsProductionTenancy(tenancyID)))
		fields = append(fields, zap.Bool("is_test", tenancy.IsTestTenancy(tenancyID)))
	}

	// Extract test name if present
	if testName, ok := tenancy.GetTestName(ctx); ok {
		fields = append(fields, zap.String("test_name", testName))
	}

	return fields
}

// ContextualCore wraps a zapcore.Core to automatically inject context fields
type ContextualCore struct {
	zapcore.Core
	ctx context.Context
}

// NewContextualCore creates a core that automatically injects context fields
func NewContextualCore(core zapcore.Core, ctx context.Context) zapcore.Core {
	return &ContextualCore{
		Core: core,
		ctx:  ctx,
	}
}

// With adds context fields to the provided fields
func (c *ContextualCore) With(fields []zapcore.Field) zapcore.Core {
	contextFields := ExtractFieldsFromContext(c.ctx)
	allFields := make([]zapcore.Field, 0, len(fields)+len(contextFields))
	allFields = append(allFields, contextFields...)
	allFields = append(allFields, fields...)

	return &ContextualCore{
		Core: c.Core.With(allFields),
		ctx:  c.ctx,
	}
}

// Check determines whether the supplied Entry should be logged
func (c *ContextualCore) Check(ent zapcore.Entry, ce *zapcore.CheckedEntry) *zapcore.CheckedEntry {
	return c.Core.Check(ent, ce)
}

// Write serializes the Entry and any Fields supplied at the log site
func (c *ContextualCore) Write(ent zapcore.Entry, fields []zapcore.Field) error {
	contextFields := ExtractFieldsFromContext(c.ctx)
	allFields := make([]zapcore.Field, 0, len(fields)+len(contextFields))
	allFields = append(allFields, contextFields...)
	allFields = append(allFields, fields...)

	return c.Core.Write(ent, allFields)
}

// ContextLoggerMiddleware is a helper to create context-aware loggers from existing loggers
type ContextLoggerMiddleware struct {
	baseLogger *zap.Logger
}

// NewContextLoggerMiddleware creates a new context logger middleware
func NewContextLoggerMiddleware(baseLogger *zap.Logger) *ContextLoggerMiddleware {
	return &ContextLoggerMiddleware{
		baseLogger: baseLogger,
	}
}

// GetLogger returns a context-aware logger for the current request
func (clm *ContextLoggerMiddleware) GetLogger(ctx context.Context) *zap.Logger {
	contextLogger := NewContextLogger(clm.baseLogger)
	return contextLogger.WithContext(ctx)
}

// Helper functions for common logging patterns

// InfoWithContext logs an info message with context fields
func InfoWithContext(ctx context.Context, msg string, fields ...zap.Field) {
	logger := GetGlobalLogger()
	if logger == nil {
		return
	}
	contextLogger := NewContextLogger(logger)
	contextLogger.WithContext(ctx).Info(msg, fields...)
}

// ErrorWithContext logs an error message with context fields
func ErrorWithContext(ctx context.Context, msg string, fields ...zap.Field) {
	logger := GetGlobalLogger()
	if logger == nil {
		return
	}
	contextLogger := NewContextLogger(logger)
	contextLogger.WithContext(ctx).Error(msg, fields...)
}

// WarnWithContext logs a warning message with context fields
func WarnWithContext(ctx context.Context, msg string, fields ...zap.Field) {
	logger := GetGlobalLogger()
	if logger == nil {
		return
	}
	contextLogger := NewContextLogger(logger)
	contextLogger.WithContext(ctx).Warn(msg, fields...)
}

// DebugWithContext logs a debug message with context fields
func DebugWithContext(ctx context.Context, msg string, fields ...zap.Field) {
	logger := GetGlobalLogger()
	if logger == nil {
		return
	}
	contextLogger := NewContextLogger(logger)
	contextLogger.WithContext(ctx).Debug(msg, fields...)
}
