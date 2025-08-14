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
	Level   string         `json:"level" yaml:"level"`   // info, debug, warn, error
	Format  string         `json:"format" yaml:"format"` // json, console
	Outputs []OutputConfig `json:"outputs" yaml:"outputs"`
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

	logger, err := bootstrapCfg.Build(zap.AddCaller(), zap.AddCallerSkip(2))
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
		return zap.NewProduction()
	}

	level, err := parseLogLevel(cfg.Level)
	if err != nil {
		return nil, fmt.Errorf("invalid log level %q: %w", cfg.Level, err)
	}

	encoder := createEncoder(cfg.Format)
	cores, err := createCores(cfg, encoder, level, params.Metrics)
	if err != nil {
		return nil, err
	}

	core := combineCores(cores)
	logger := zap.New(core, zap.AddCaller(), zap.AddCallerSkip(2), zap.AddStacktrace(zapcore.ErrorLevel))

	return logger, nil
}

// createEncoder creates the appropriate encoder based on format
func createEncoder(format string) zapcore.Encoder {
	if format == "console" {
		encoderConfig := zap.NewDevelopmentEncoderConfig()
		return zapcore.NewConsoleEncoder(encoderConfig)
	}
	encoderConfig := zap.NewProductionEncoderConfig()
	return zapcore.NewJSONEncoder(encoderConfig)
}

// createCores creates cores for all configured outputs
func createCores(cfg *Config, encoder zapcore.Encoder, level zapcore.Level, metrics KafkaMetrics) ([]zapcore.Core, error) {
	var cores []zapcore.Core

	for _, output := range cfg.Outputs {
		core, err := createCoreForOutput(output, encoder, level, metrics)
		if err != nil {
			return nil, fmt.Errorf("failed to create core for output %s: %w", output.Type, err)
		}
		if core != nil {
			cores = append(cores, core)
		}
	}

	// Add stdout as fallback if no cores were created
	if len(cores) == 0 {
		stdoutSyncer := zapcore.Lock(zapcore.AddSync(os.Stdout))
		stdoutCore := zapcore.NewCore(encoder, stdoutSyncer, level)
		cores = append(cores, stdoutCore)
	}

	return cores, nil
}

// combineCores combines multiple cores into a single core
func combineCores(cores []zapcore.Core) zapcore.Core {
	if len(cores) == 1 {
		return cores[0]
	}
	return zapcore.NewTee(cores...)
}

// SetGlobalLogger atomically sets the global logger instance and integrates with kratos.
// It properly syncs the old logger before replacing it and configures kratos to use the new logger.
func SetGlobalLogger(newLogger, bootstrapLogger *zap.Logger) error {
	if newLogger == nil {
		return fmt.Errorf("new logger cannot be nil")
	}

	loggerMutex.Lock()
	defer loggerMutex.Unlock()

	syncOldLogger(bootstrapLogger)
	setNewLogger(newLogger)

	return nil
}

// syncOldLogger synchronizes the old logger if it exists
func syncOldLogger(bootstrapLogger *zap.Logger) {
	oldPtr := atomic.LoadPointer(&loggerPtr)
	if oldPtr == nil {
		return
	}

	oldLogger := (*zap.Logger)(oldPtr)
	if oldLogger == nil {
		return
	}

	if err := oldLogger.Sync(); err != nil && bootstrapLogger != nil {
		if !isIgnorableSyncError(err) {
			bootstrapLogger.Error("Failed to sync old logger", zap.Error(err))
		}
	}
}

// isIgnorableSyncError checks if the sync error is a common test environment issue
func isIgnorableSyncError(err error) bool {
	errStr := err.Error()
	return errStr == "sync /dev/stdout: bad file descriptor" ||
		errStr == "sync /dev/stderr: bad file descriptor"
}

// setNewLogger atomically sets the new logger and configures kratos
func setNewLogger(newLogger *zap.Logger) {
	atomic.StorePointer(&loggerPtr, unsafe.Pointer(newLogger))
	Logger = newLogger

	kratosLogger := NewKratosZapLogger(newLogger)
	kratoslog.SetLogger(kratosLogger)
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

// OutputConfig represents output configuration for logging
type OutputConfig struct {
	Type        string   `json:"type" yaml:"type"`
	Brokers     []string `json:"brokers" yaml:"brokers"`
	Topic       string   `json:"topic" yaml:"topic"`
	Async       bool     `json:"async" yaml:"async"`
	Compression string   `json:"compression" yaml:"compression"`
	FilePath    string   `json:"file_path" yaml:"file_path"`
}

// createCoreForOutput creates a zapcore.Core for the specified output type
func createCoreForOutput(output OutputConfig, encoder zapcore.Encoder, level zapcore.Level, metrics KafkaMetrics) (zapcore.Core, error) {
	switch output.Type {
	case "stdout", "":
		return createStdoutCore(encoder, level), nil
	case "file":
		return createFileCore(output, encoder, level)
	case "kafka":
		return createKafkaCore(output, encoder, level, metrics)
	default:
		return nil, fmt.Errorf("unsupported output type: %s", output.Type)
	}
}

// createStdoutCore creates a stdout core
func createStdoutCore(encoder zapcore.Encoder, level zapcore.Level) zapcore.Core {
	stdoutSyncer := zapcore.Lock(zapcore.AddSync(os.Stdout))
	return zapcore.NewCore(encoder, stdoutSyncer, level)
}

// createFileCore creates a file core
func createFileCore(output OutputConfig, encoder zapcore.Encoder, level zapcore.Level) (zapcore.Core, error) {
	if output.FilePath == "" {
		return nil, fmt.Errorf("file output requires file_path to be specified")
	}

	file, err := os.OpenFile(output.FilePath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0o644)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", output.FilePath, err)
	}

	fileSyncer := zapcore.Lock(zapcore.AddSync(file))
	return zapcore.NewCore(encoder, fileSyncer, level), nil
}

// createKafkaCore creates a Kafka core with fallback to stdout
func createKafkaCore(output OutputConfig, encoder zapcore.Encoder, level zapcore.Level, metrics KafkaMetrics) (zapcore.Core, error) {
	if err := validateKafkaConfig(output); err != nil {
		return nil, err
	}

	kafkaConfig := KafkaWriterConfig{
		Brokers:     output.Brokers,
		Topic:       output.Topic,
		Async:       output.Async,
		Compression: output.Compression,
	}

	kafkaWriter, err := NewKafkaWriter(kafkaConfig)
	if err != nil {
		// Fallback to stdout with error logging
		fmt.Printf("Failed to create Kafka writer, falling back to stdout: %v\n", err)
		return createStdoutCore(encoder, level), nil
	}

	configureKafkaWriter(kafkaWriter, metrics)

	kafkaSyncer := zapcore.Lock(zapcore.AddSync(kafkaWriter))
	return zapcore.NewCore(encoder, kafkaSyncer, level), nil
}

// validateKafkaConfig validates Kafka output configuration
func validateKafkaConfig(output OutputConfig) error {
	if len(output.Brokers) == 0 {
		return fmt.Errorf("kafka output requires brokers to be specified")
	}
	if output.Topic == "" {
		return fmt.Errorf("kafka output requires topic to be specified")
	}
	return nil
}

// configureKafkaWriter configures the Kafka writer with metrics and error logging
func configureKafkaWriter(writer *KafkaWriter, metrics KafkaMetrics) {
	if writer == nil {
		return
	}

	if metrics != nil {
		writer.SetMetrics(metrics)
	}

	writer.SetErrorLogger(func(err error) {
		fmt.Printf("Kafka writer error: %v\n", err)
	})
}

// NewKratosZapLogger creates a kratos logger adapter for zap
// This is a simple implementation that wraps zap for kratos compatibility
func NewKratosZapLogger(zapLogger *zap.Logger) kratoslog.Logger {
	// Add additional caller skips for the kratos wrapper layers
	// Skip 3: base logger skip (2) + kratos wrapper layers (1)
	loggerWithSkip := zapLogger.WithOptions(zap.AddCallerSkip(1))
	return &kratosZapLogger{
		logger: loggerWithSkip,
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
