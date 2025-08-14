// Package logger provides bootstrap and production logging functionality for GridTelemetry.
// It integrates with go-kratos/kratos for structured logging with optional Kafka output.
package logger

import (
	"fmt"
	"os"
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
	Level   string `json:"level" yaml:"level"`   // info, debug, warn, error
	Format  string `json:"format" yaml:"format"` // json, console
	Outputs []struct {
		Type        string   `json:"type" yaml:"type"`               // stdout, kafka, file
		Brokers     []string `json:"brokers" yaml:"brokers"`         // For kafka output type
		Topic       string   `json:"topic" yaml:"topic"`             // For kafka output type
		Async       bool     `json:"async" yaml:"async"`             // For kafka output type
		Compression string   `json:"compression" yaml:"compression"` // For kafka output type
		FilePath    string   `json:"file_path" yaml:"file_path"`     // For file output type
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

// LoggerParams holds parameters for creating a new logger
type LoggerParams struct {
	Config  *Config
	Metrics KafkaMetrics
}

// NewLogger creates a production logger with the provided configuration.
// It supports multiple output destinations including stdout and Kafka based on configuration.
func NewLogger(params LoggerParams) (*zap.Logger, error) {
	cfg := params.Config
	if cfg == nil {
		// Return a default production logger if no config provided
		return zap.NewProduction()
	}

	// Set log level from configuration
	level, err := parseLogLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", cfg.Level, err)
	}

	// Configure encoder based on format
	var encoder zapcore.Encoder
	if cfg.Format == "console" {
		encoderConfig := zap.NewDevelopmentEncoderConfig()
		encoder = zapcore.NewConsoleEncoder(encoderConfig)
	} else {
		encoderConfig := zap.NewProductionEncoderConfig()
		encoder = zapcore.NewJSONEncoder(encoderConfig)
	}

	// Create cores for different output destinations
	var cores []zapcore.Core

	// Process each output configuration
	for _, output := range cfg.Outputs {
		core, err := createCoreForOutput(output, encoder, level, params.Metrics)
		if err != nil {
			return nil, fmt.Errorf("failed to create core for output %s: %w", output.Type, err)
		}
		if core != nil {
			cores = append(cores, core)
		}
	}

	// If no cores were created, add stdout as fallback
	if len(cores) == 0 {
		stdoutSyncer := zapcore.Lock(zapcore.AddSync(os.Stdout))
		stdoutCore := zapcore.NewCore(encoder, stdoutSyncer, level)
		cores = append(cores, stdoutCore)
	}

	// Combine all cores
	var core zapcore.Core
	if len(cores) == 1 {
		core = cores[0]
	} else {
		core = zapcore.NewTee(cores...)
	}

	// Create the logger
	logger := zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))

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

// createCoreForOutput creates a zapcore.Core for the specified output type
func createCoreForOutput(output struct {
	Type        string   `json:"type" yaml:"type"`
	Brokers     []string `json:"brokers" yaml:"brokers"`
	Topic       string   `json:"topic" yaml:"topic"`
	Async       bool     `json:"async" yaml:"async"`
	Compression string   `json:"compression" yaml:"compression"`
	FilePath    string   `json:"file_path" yaml:"file_path"`
}, encoder zapcore.Encoder, level zapcore.Level, metrics KafkaMetrics) (zapcore.Core, error) {

	switch output.Type {
	case "stdout", "":
		// Create stdout core
		stdoutSyncer := zapcore.Lock(zapcore.AddSync(os.Stdout))
		return zapcore.NewCore(encoder, stdoutSyncer, level), nil

	case "file":
		if output.FilePath == "" {
			return nil, fmt.Errorf("file output requires file_path to be specified")
		}
		// Create file core
		file, err := os.OpenFile(output.FilePath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
		if err != nil {
			return nil, fmt.Errorf("failed to open file %s: %w", output.FilePath, err)
		}
		fileSyncer := zapcore.Lock(zapcore.AddSync(file))
		return zapcore.NewCore(encoder, fileSyncer, level), nil

	case "kafka":
		// Create Kafka core
		if len(output.Brokers) == 0 {
			return nil, fmt.Errorf("kafka output requires brokers to be specified")
		}
		if output.Topic == "" {
			return nil, fmt.Errorf("kafka output requires topic to be specified")
		}

		// Create Kafka writer with configuration
		kafkaConfig := KafkaWriterConfig{
			Brokers:     output.Brokers,
			Topic:       output.Topic,
			Async:       output.Async,
			Compression: output.Compression,
		}

		kafkaWriter, err := NewKafkaWriter(kafkaConfig)
		if err != nil {
			// If Kafka writer creation fails, fall back to stdout with error logging
			fmt.Printf("Failed to create Kafka writer, falling back to stdout: %v\n", err)
			stdoutSyncer := zapcore.Lock(zapcore.AddSync(os.Stdout))
			return zapcore.NewCore(encoder, stdoutSyncer, level), nil
		}

		// Set metrics if available
		if metrics != nil {
			kafkaWriter.SetMetrics(metrics)
		}

		// Set error logger
		kafkaWriter.SetErrorLogger(func(err error) {
			// Log errors to stderr as a fallback
			fmt.Printf("Kafka writer error: %v\n", err)
		})

		// Create core with Kafka writer
		kafkaSyncer := zapcore.Lock(zapcore.AddSync(kafkaWriter))
		return zapcore.NewCore(encoder, kafkaSyncer, level), nil

	default:
		return nil, fmt.Errorf("unsupported output type: %s", output.Type)
	}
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
