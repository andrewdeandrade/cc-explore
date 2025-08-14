// Package logger provides bootstrap and production logging functionality for GridTelemetry.
// It integrates with go-kratos/kratos for structured logging with optional Kafka output.
package logger

import (
	"fmt"
	"sync"
	"sync/atomic"
	"unsafe"

	kratoslog "github.com/go-kratos/kratos/v2/log"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Global logger pointer for atomic operations
var loggerPtr unsafe.Pointer

// Logger is the global logger instance for compatibility
var Logger *zap.Logger

// loggerMutex protects logger initialization
var loggerMutex sync.RWMutex

// Config represents the configuration for logger
type Config struct {
	Level   string `json:"level" yaml:"level"`     // info, debug, warn, error
	Format  string `json:"format" yaml:"format"`   // json, console
	Outputs []struct {
		Type        string   `json:"type" yaml:"type"`                 // stdout, kafka, file  
		Brokers     []string `json:"brokers" yaml:"brokers"`           // For kafka output type
		Topic       string   `json:"topic" yaml:"topic"`               // For kafka output type
		Async       bool     `json:"async" yaml:"async"`               // For kafka output type
		Compression string   `json:"compression" yaml:"compression"`   // For kafka output type
		FilePath    string   `json:"file_path" yaml:"file_path"`       // For file output type
	} `json:"outputs" yaml:"outputs"`
}

// NewBootstrapLogger creates a minimal bootstrap logger for early application startup.
// It outputs to stdout/stderr with INFO level logging, suitable for configuration loading phase.
func NewBootstrapLogger() (*zap.Logger, error) {
	bootstrapCfg := zap.NewProductionConfig()
	bootstrapCfg.Level = zap.NewAtomicLevelAt(zapcore.InfoLevel)
	bootstrapCfg.OutputPaths = []string{"stdout"}
	bootstrapCfg.ErrorOutputPaths = []string{"stderr"}
	bootstrapCfg.EncoderConfig.TimeKey = "ts"
	bootstrapCfg.EncoderConfig.LevelKey = "level"
	bootstrapCfg.EncoderConfig.MessageKey = "msg"
	bootstrapCfg.EncoderConfig.CallerKey = "caller"

	logger, err := bootstrapCfg.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to build bootstrap logger: %w", err)
	}

	return logger, nil
}

// NewLogger creates a production logger with the provided configuration.
// It supports multiple output destinations including stdout and Kafka based on configuration.
func NewLogger(cfg *Config) (*zap.Logger, error) {
	if cfg == nil {
		// Return a default production logger if no config provided
		return zap.NewProduction()
	}

	// Start with production config as base
	prodCfg := zap.NewProductionConfig()

	// Set log level from configuration
	level, err := parseLogLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", cfg.Level, err)
	}
	prodCfg.Level = zap.NewAtomicLevelAt(level)

	// Configure encoder based on format
	if cfg.Format == "console" {
		prodCfg.Encoding = "console"
		prodCfg.EncoderConfig = zap.NewDevelopmentEncoderConfig()
	} else {
		prodCfg.Encoding = "json"
		prodCfg.EncoderConfig = zap.NewProductionEncoderConfig()
	}

	// Configure output paths based on configured outputs
	outputPaths, errorOutputPaths := configureOutputPaths(cfg.Outputs)
	prodCfg.OutputPaths = outputPaths
	prodCfg.ErrorOutputPaths = errorOutputPaths

	logger, err := prodCfg.Build()
	if err != nil {
		return nil, fmt.Errorf("failed to build production logger: %w", err)
	}

	return logger, nil
}

// SetGlobalLogger atomically sets the global logger instance and integrates with kratos.
// It properly syncs the old logger before replacing it and configures kratos to use the new logger.
func SetGlobalLogger(newLogger *zap.Logger, bootstrapLogger *zap.Logger) error {
	if newLogger == nil {
		return fmt.Errorf("new logger cannot be nil")
	}

	loggerMutex.Lock()
	defer loggerMutex.Unlock()

	// Sync old logger if it exists
	if oldPtr := atomic.LoadPointer(&loggerPtr); oldPtr != nil {
		if oldLogger := (*zap.Logger)(oldPtr); oldLogger != nil {
			if err := oldLogger.Sync(); err != nil && bootstrapLogger != nil {
				// Only log sync errors that aren't common test environment issues
				if err.Error() != "sync /dev/stdout: bad file descriptor" &&
					err.Error() != "sync /dev/stderr: bad file descriptor" {
					bootstrapLogger.Error("Failed to sync old logger", zap.Error(err))
				}
			}
		}
	}

	// Atomically store the new logger
	atomic.StorePointer(&loggerPtr, unsafe.Pointer(newLogger))
	Logger = newLogger

	// Configure kratos to use the new logger
	// Note: We'll need to add kratos zap integration dependency for this
	kratosLogger := NewKratosZapLogger(newLogger)
	kratoslog.SetLogger(kratosLogger)

	return nil
}

// GetGlobalLogger atomically loads the current global logger
func GetGlobalLogger() *zap.Logger {
	if ptr := atomic.LoadPointer(&loggerPtr); ptr != nil {
		return (*zap.Logger)(ptr)
	}
	return nil
}

// parseLogLevel converts string log level to zapcore.Level
func parseLogLevel(level string) (zapcore.Level, error) {
	switch level {
	case "debug", "DEBUG":
		return zapcore.DebugLevel, nil
	case "info", "INFO", "":
		return zapcore.InfoLevel, nil
	case "warn", "WARN", "warning", "WARNING":
		return zapcore.WarnLevel, nil
	case "error", "ERROR":
		return zapcore.ErrorLevel, nil
	case "fatal", "FATAL":
		return zapcore.FatalLevel, nil
	default:
		return zapcore.InfoLevel, fmt.Errorf("unknown log level: %s", level)
	}
}

// configureOutputPaths converts log outputs to zap output paths
// For now, we support stdout and defer Kafka integration to future implementation
func configureOutputPaths(outputs []struct {
	Type        string   `json:"type" yaml:"type"`
	Brokers     []string `json:"brokers" yaml:"brokers"`
	Topic       string   `json:"topic" yaml:"topic"`
	Async       bool     `json:"async" yaml:"async"`
	Compression string   `json:"compression" yaml:"compression"`
	FilePath    string   `json:"file_path" yaml:"file_path"`
}) ([]string, []string) {
	if len(outputs) == 0 {
		return []string{"stdout"}, []string{"stderr"}
	}

	var outputPaths, errorOutputPaths []string

	for _, output := range outputs {
		switch output.Type {
		case "stdout", "":
			outputPaths = append(outputPaths, "stdout")
			errorOutputPaths = append(errorOutputPaths, "stderr")
		case "file":
			if output.FilePath != "" {
				outputPaths = append(outputPaths, output.FilePath)
				errorOutputPaths = append(errorOutputPaths, output.FilePath)
			}
		case "kafka":
			// TODO: Implement Kafka output integration
			// For now, fall back to stdout when Kafka is configured
			outputPaths = append(outputPaths, "stdout")
			errorOutputPaths = append(errorOutputPaths, "stderr")
		}
	}

	// Ensure we have at least stdout if nothing was configured
	if len(outputPaths) == 0 {
		outputPaths = []string{"stdout"}
	}
	if len(errorOutputPaths) == 0 {
		errorOutputPaths = []string{"stderr"}
	}

	return outputPaths, errorOutputPaths
}

// NewKratosZapLogger creates a kratos logger adapter for zap
// This is a simple implementation that wraps zap for kratos compatibility
func NewKratosZapLogger(zapLogger *zap.Logger) kratoslog.Logger {
	return &kratosZapLogger{
		logger: zapLogger,
	}
}

// kratosZapLogger implements kratoslog.Logger interface
type kratosZapLogger struct {
	logger *zap.Logger
}

// Log implements kratoslog.Logger.Log method
func (l *kratosZapLogger) Log(level kratoslog.Level, keyvals ...interface{}) error {
	if len(keyvals) == 0 {
		return nil
	}
	if len(keyvals)%2 != 0 {
		keyvals = append(keyvals, "")
	}

	// Convert keyvals to zap fields
	fields := make([]zap.Field, 0, len(keyvals)/2)
	for i := 0; i < len(keyvals); i += 2 {
		key, ok := keyvals[i].(string)
		if !ok {
			key = fmt.Sprintf("%v", keyvals[i])
		}
		value := keyvals[i+1]
		fields = append(fields, zap.Any(key, value))
	}

	// Convert kratos level to zap level and log
	switch level {
	case kratoslog.LevelDebug:
		l.logger.Debug("", fields...)
	case kratoslog.LevelInfo:
		l.logger.Info("", fields...)
	case kratoslog.LevelWarn:
		l.logger.Warn("", fields...)
	case kratoslog.LevelError:
		l.logger.Error("", fields...)
	case kratoslog.LevelFatal:
		l.logger.Fatal("", fields...)
	default:
		l.logger.Info("", fields...)
	}

	return nil
}
