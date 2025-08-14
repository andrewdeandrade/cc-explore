package logger

import (
	"os"
	"sync"
	"testing"

	kratoslog "github.com/go-kratos/kratos/v2/log"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestNewBootstrapLogger(t *testing.T) {
	t.Run("creates valid bootstrap logger", func(t *testing.T) {
		logger, err := NewBootstrapLogger()
		require.NoError(t, err)
		assert.NotNil(t, logger)

		// Test that we can log with it
		logger.Info("test bootstrap message",
			zap.String("component", "test"),
			zap.String("phase", "bootstrap"))

		// Clean up - ignore sync errors in tests (common with stdout/stderr)
		_ = logger.Sync()
	})

	t.Run("bootstrap logger has correct configuration", func(t *testing.T) {
		logger, err := NewBootstrapLogger()
		require.NoError(t, err)
		defer func() { _ = logger.Sync() }()

		// Verify logger is not nil and functional
		assert.NotNil(t, logger)

		// Test logging at different levels
		logger.Debug("debug message")  // Should not appear (INFO level)
		logger.Info("info message")    // Should appear
		logger.Warn("warning message") // Should appear
		logger.Error("error message")  // Should appear
	})
}

func TestNewLogger(t *testing.T) {
	t.Run("creates logger with minimal config", func(t *testing.T) {
		cfg := &Config{
			Level:  "info",
			Format: "json",
			Outputs: []struct {
				Type        string   `json:"type" yaml:"type"`
				Brokers     []string `json:"brokers" yaml:"brokers"`
				Topic       string   `json:"topic" yaml:"topic"`
				Async       bool     `json:"async" yaml:"async"`
				Compression string   `json:"compression" yaml:"compression"`
				FilePath    string   `json:"file_path" yaml:"file_path"`
			}{
				{Type: "stdout"},
			},
		}
		logger, err := NewLogger(cfg)
		require.NoError(t, err)
		assert.NotNil(t, logger)

		// Test logging
		logger.Info("test production logger", zap.String("test", "value"))

		// Clean up - ignore sync errors in tests
		_ = logger.Sync()
	})

	t.Run("creates logger with nil config", func(t *testing.T) {
		logger, err := NewLogger(nil)
		require.NoError(t, err)
		assert.NotNil(t, logger)

		// Test logging
		logger.Info("test with default config", zap.String("test", "value"))

		// Clean up
		_ = logger.Sync()
	})

	t.Run("respects log level configuration", func(t *testing.T) {
		cfg := &Config{
			Level:  "debug",
			Format: "console",
			Outputs: []struct {
				Type        string   `json:"type" yaml:"type"`
				Brokers     []string `json:"brokers" yaml:"brokers"`
				Topic       string   `json:"topic" yaml:"topic"`
				Async       bool     `json:"async" yaml:"async"`
				Compression string   `json:"compression" yaml:"compression"`
				FilePath    string   `json:"file_path" yaml:"file_path"`
			}{
				{Type: "stdout"},
			},
		}
		logger, err := NewLogger(cfg)
		require.NoError(t, err)
		assert.NotNil(t, logger)

		// Test logging at debug level
		logger.Debug("debug message should appear")
		logger.Info("info message")

		// Clean up
		_ = logger.Sync()
	})
}

func TestSetGlobalLogger(t *testing.T) {
	t.Run("fails with nil logger", func(t *testing.T) {
		err := SetGlobalLogger(nil, nil)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "new logger cannot be nil")
	})

	t.Run("sets global logger successfully", func(t *testing.T) {
		// Create loggers
		bootstrapLogger, err := NewBootstrapLogger()
		require.NoError(t, err)
		defer func() { _ = bootstrapLogger.Sync() }()

		newLogger, err := NewBootstrapLogger()
		require.NoError(t, err)
		defer func() { _ = newLogger.Sync() }()

		// Set global logger
		err = SetGlobalLogger(newLogger, bootstrapLogger)
		assert.NoError(t, err)

		// Verify global logger is set
		globalLogger := GetGlobalLogger()
		assert.Equal(t, newLogger, globalLogger)
		assert.Equal(t, newLogger, Logger) // Compatibility check
	})

	t.Run("handles concurrent access safely", func(t *testing.T) {
		const numGoroutines = 10

		var wg sync.WaitGroup
		wg.Add(numGoroutines)

		// Create test loggers
		loggers := make([]*zap.Logger, numGoroutines)
		for i := 0; i < numGoroutines; i++ {
			logger, err := NewBootstrapLogger()
			require.NoError(t, err)
			loggers[i] = logger
		}

		// Defer cleanup for all loggers after creation
		defer func() {
			for _, logger := range loggers {
				_ = logger.Sync()
			}
		}()

		bootstrapLogger, err := NewBootstrapLogger()
		require.NoError(t, err)
		defer func() { _ = bootstrapLogger.Sync() }()

		// Concurrently set different loggers
		for i := 0; i < numGoroutines; i++ {
			go func(logger *zap.Logger) {
				defer wg.Done()
				err := SetGlobalLogger(logger, bootstrapLogger)
				assert.NoError(t, err)
			}(loggers[i])
		}

		wg.Wait()

		// Verify that a logger is set (any one is fine for this test)
		globalLogger := GetGlobalLogger()
		assert.NotNil(t, globalLogger)
	})
}

func TestGetGlobalLogger(t *testing.T) {
	t.Run("returns nil when no logger set", func(t *testing.T) {
		// Reset global logger
		loggerPtr = nil
		Logger = nil

		globalLogger := GetGlobalLogger()
		assert.Nil(t, globalLogger)
	})

	t.Run("returns set logger", func(t *testing.T) {
		logger, err := NewBootstrapLogger()
		require.NoError(t, err)
		defer func() { _ = logger.Sync() }()

		bootstrapLogger, err := NewBootstrapLogger()
		require.NoError(t, err)
		defer func() { _ = bootstrapLogger.Sync() }()

		err = SetGlobalLogger(logger, bootstrapLogger)
		require.NoError(t, err)

		globalLogger := GetGlobalLogger()
		assert.Equal(t, logger, globalLogger)
	})
}

func TestParseLogLevel(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected zapcore.Level
		hasError bool
	}{
		{"debug lowercase", "debug", zapcore.DebugLevel, false},
		{"debug uppercase", "DEBUG", zapcore.DebugLevel, false},
		{"info lowercase", "info", zapcore.InfoLevel, false},
		{"info uppercase", "INFO", zapcore.InfoLevel, false},
		{"empty string defaults to info", "", zapcore.InfoLevel, false},
		{"warn lowercase", "warn", zapcore.WarnLevel, false},
		{"warn uppercase", "WARN", zapcore.WarnLevel, false},
		{"warning lowercase", "warning", zapcore.WarnLevel, false},
		{"warning uppercase", "WARNING", zapcore.WarnLevel, false},
		{"error lowercase", "error", zapcore.ErrorLevel, false},
		{"error uppercase", "ERROR", zapcore.ErrorLevel, false},
		{"fatal lowercase", "fatal", zapcore.FatalLevel, false},
		{"fatal uppercase", "FATAL", zapcore.FatalLevel, false},
		{"invalid level", "invalid", zapcore.InfoLevel, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			level, err := parseLogLevel(tt.input)
			if tt.hasError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), "unknown log level")
			} else {
				assert.NoError(t, err)
			}
			assert.Equal(t, tt.expected, level)
		})
	}
}

func TestConfigureOutputPaths(t *testing.T) {
	t.Run("empty outputs defaults to stdout/stderr", func(t *testing.T) {
		outputPaths, errorOutputPaths := configureOutputPaths(nil)
		assert.Equal(t, []string{"stdout"}, outputPaths)
		assert.Equal(t, []string{"stderr"}, errorOutputPaths)
	})

	t.Run("stdout output type", func(t *testing.T) {
		outputs := []struct {
			Type        string   `json:"type" yaml:"type"`
			Brokers     []string `json:"brokers" yaml:"brokers"`
			Topic       string   `json:"topic" yaml:"topic"`
			Async       bool     `json:"async" yaml:"async"`
			Compression string   `json:"compression" yaml:"compression"`
			FilePath    string   `json:"file_path" yaml:"file_path"`
		}{
			{Type: "stdout"},
		}
		outputPaths, errorOutputPaths := configureOutputPaths(outputs)
		assert.Equal(t, []string{"stdout"}, outputPaths)
		assert.Equal(t, []string{"stderr"}, errorOutputPaths)
	})

	t.Run("empty output type defaults to stdout", func(t *testing.T) {
		outputs := []struct {
			Type        string   `json:"type" yaml:"type"`
			Brokers     []string `json:"brokers" yaml:"brokers"`
			Topic       string   `json:"topic" yaml:"topic"`
			Async       bool     `json:"async" yaml:"async"`
			Compression string   `json:"compression" yaml:"compression"`
			FilePath    string   `json:"file_path" yaml:"file_path"`
		}{
			{Type: ""},
		}
		outputPaths, errorOutputPaths := configureOutputPaths(outputs)
		assert.Equal(t, []string{"stdout"}, outputPaths)
		assert.Equal(t, []string{"stderr"}, errorOutputPaths)
	})

	t.Run("file output type", func(t *testing.T) {
		outputs := []struct {
			Type        string   `json:"type" yaml:"type"`
			Brokers     []string `json:"brokers" yaml:"brokers"`
			Topic       string   `json:"topic" yaml:"topic"`
			Async       bool     `json:"async" yaml:"async"`
			Compression string   `json:"compression" yaml:"compression"`
			FilePath    string   `json:"file_path" yaml:"file_path"`
		}{
			{Type: "file", FilePath: "/tmp/test.log"},
		}
		outputPaths, errorOutputPaths := configureOutputPaths(outputs)
		assert.Equal(t, []string{"/tmp/test.log"}, outputPaths)
		assert.Equal(t, []string{"/tmp/test.log"}, errorOutputPaths)
	})

	t.Run("file output without path ignored", func(t *testing.T) {
		outputs := []struct {
			Type        string   `json:"type" yaml:"type"`
			Brokers     []string `json:"brokers" yaml:"brokers"`
			Topic       string   `json:"topic" yaml:"topic"`
			Async       bool     `json:"async" yaml:"async"`
			Compression string   `json:"compression" yaml:"compression"`
			FilePath    string   `json:"file_path" yaml:"file_path"`
		}{
			{Type: "file", FilePath: ""},
		}
		outputPaths, errorOutputPaths := configureOutputPaths(outputs)
		// Should fall back to default
		assert.Equal(t, []string{"stdout"}, outputPaths)
		assert.Equal(t, []string{"stderr"}, errorOutputPaths)
	})

	t.Run("kafka output falls back to stdout", func(t *testing.T) {
		outputs := []struct {
			Type        string   `json:"type" yaml:"type"`
			Brokers     []string `json:"brokers" yaml:"brokers"`
			Topic       string   `json:"topic" yaml:"topic"`
			Async       bool     `json:"async" yaml:"async"`
			Compression string   `json:"compression" yaml:"compression"`
			FilePath    string   `json:"file_path" yaml:"file_path"`
		}{
			{
				Type:        "kafka",
				Brokers:     []string{"localhost:9092"},
				Topic:       "logs",
				Async:       true,
				Compression: "gzip",
			},
		}
		outputPaths, errorOutputPaths := configureOutputPaths(outputs)
		// Kafka not implemented yet, should fall back to stdout
		assert.Equal(t, []string{"stdout"}, outputPaths)
		assert.Equal(t, []string{"stderr"}, errorOutputPaths)
	})

	t.Run("multiple outputs", func(t *testing.T) {
		outputs := []struct {
			Type        string   `json:"type" yaml:"type"`
			Brokers     []string `json:"brokers" yaml:"brokers"`
			Topic       string   `json:"topic" yaml:"topic"`
			Async       bool     `json:"async" yaml:"async"`
			Compression string   `json:"compression" yaml:"compression"`
			FilePath    string   `json:"file_path" yaml:"file_path"`
		}{
			{Type: "stdout"},
			{Type: "file", FilePath: "/tmp/app.log"},
		}
		outputPaths, errorOutputPaths := configureOutputPaths(outputs)
		assert.Equal(t, []string{"stdout", "/tmp/app.log"}, outputPaths)
		assert.Equal(t, []string{"stderr", "/tmp/app.log"}, errorOutputPaths)
	})
}

func TestKratosZapLogger(t *testing.T) {
	t.Run("implements kratos logger interface", func(t *testing.T) {
		// Create observed zap logger for testing
		core, observed := observer.New(zapcore.InfoLevel)
		zapLogger := zap.New(core)

		kratosLogger := NewKratosZapLogger(zapLogger)

		// Verify it implements the interface
		var _ kratoslog.Logger = kratosLogger

		// Test logging
		err := kratosLogger.Log(kratoslog.LevelInfo, "msg", "test message", "key", "value")
		assert.NoError(t, err)

		// Verify the log was captured
		logs := observed.All()
		assert.Len(t, logs, 1)
		assert.Equal(t, zapcore.InfoLevel, logs[0].Level)
	})

	t.Run("handles different log levels", func(t *testing.T) {
		core, observed := observer.New(zapcore.DebugLevel)
		zapLogger := zap.New(core)
		kratosLogger := NewKratosZapLogger(zapLogger)

		tests := []struct {
			kratosLevel kratoslog.Level
			expectedZap zapcore.Level
		}{
			{kratoslog.LevelDebug, zapcore.DebugLevel},
			{kratoslog.LevelInfo, zapcore.InfoLevel},
			{kratoslog.LevelWarn, zapcore.WarnLevel},
			{kratoslog.LevelError, zapcore.ErrorLevel},
		}

		for _, tt := range tests {
			t.Run(tt.kratosLevel.String(), func(t *testing.T) {
				err := kratosLogger.Log(tt.kratosLevel, "msg", "test")
				assert.NoError(t, err)
			})
		}

		// Check that we got the expected number of logs
		logs := observed.All()
		assert.Len(t, logs, len(tests))
	})

	t.Run("handles odd number of keyvals", func(t *testing.T) {
		core, observed := observer.New(zapcore.InfoLevel)
		zapLogger := zap.New(core)
		kratosLogger := NewKratosZapLogger(zapLogger)

		// Odd number of keyvals should be handled gracefully
		err := kratosLogger.Log(kratoslog.LevelInfo, "msg", "test", "odd")
		assert.NoError(t, err)

		logs := observed.All()
		assert.Len(t, logs, 1)
	})

	t.Run("handles empty keyvals", func(t *testing.T) {
		core, observed := observer.New(zapcore.InfoLevel)
		zapLogger := zap.New(core)
		kratosLogger := NewKratosZapLogger(zapLogger)

		err := kratosLogger.Log(kratoslog.LevelInfo)
		assert.NoError(t, err)

		// Should not create any logs for empty keyvals
		logs := observed.All()
		assert.Len(t, logs, 0)
	})

	t.Run("handles non-string keys", func(t *testing.T) {
		core, observed := observer.New(zapcore.InfoLevel)
		zapLogger := zap.New(core)
		kratosLogger := NewKratosZapLogger(zapLogger)

		err := kratosLogger.Log(kratoslog.LevelInfo, 123, "numeric key", true, "boolean key")
		assert.NoError(t, err)

		logs := observed.All()
		assert.Len(t, logs, 1)
	})
}

// TestLoggerIntegration tests the full logger lifecycle
func TestLoggerIntegration(t *testing.T) {
	// Skip this test if we don't have a proper test environment
	if os.Getenv("SKIP_INTEGRATION_TESTS") == "true" {
		t.Skip("Skipping integration test")
	}

	t.Run("full logger lifecycle", func(t *testing.T) {
		// 1. Create bootstrap logger
		bootstrapLogger, err := NewBootstrapLogger()
		require.NoError(t, err)
		defer func() { _ = bootstrapLogger.Sync() }()

		bootstrapLogger.Info("Starting logger integration test")

		// 2. Create production logger with config
		cfg := &Config{
			Level:  "info",
			Format: "json",
			Outputs: []struct {
				Type        string   `json:"type" yaml:"type"`
				Brokers     []string `json:"brokers" yaml:"brokers"`
				Topic       string   `json:"topic" yaml:"topic"`
				Async       bool     `json:"async" yaml:"async"`
				Compression string   `json:"compression" yaml:"compression"`
				FilePath    string   `json:"file_path" yaml:"file_path"`
			}{
				{Type: "stdout"},
			},
		}
		prodLogger, err := NewLogger(cfg)
		require.NoError(t, err)
		defer func() { _ = prodLogger.Sync() }()

		// 3. Set global logger
		err = SetGlobalLogger(prodLogger, bootstrapLogger)
		require.NoError(t, err)

		// 4. Verify global logger is set
		globalLogger := GetGlobalLogger()
		assert.Equal(t, prodLogger, globalLogger)

		// 5. Test logging through global logger
		globalLogger.Info("Integration test completed successfully",
			zap.String("test", "integration"),
			zap.Bool("success", true))
	})
}
