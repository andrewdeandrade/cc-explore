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
			Outputs: []OutputConfig{
				{Type: "stdout"},
			},
		}
		logger, err := NewLogger(LoggerParams{Config: cfg})
		require.NoError(t, err)
		assert.NotNil(t, logger)

		// Test logging
		logger.Info("test production logger", zap.String("test", "value"))

		// Clean up - ignore sync errors in tests
		_ = logger.Sync()
	})

	t.Run("creates logger with nil config", func(t *testing.T) {
		logger, err := NewLogger(LoggerParams{Config: nil})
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
			Outputs: []OutputConfig{
				{Type: "stdout"},
			},
		}
		logger, err := NewLogger(LoggerParams{Config: cfg})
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

func TestCreateEncoder(t *testing.T) {
	tests := []struct {
		name         string
		format       string
		expectedType string
	}{
		{"console encoder", "console", "*zapcore.consoleEncoder"},
		{"json encoder with json format", "json", "*zapcore.jsonEncoder"},
		{"json encoder with empty format", "", "*zapcore.jsonEncoder"},
		{"json encoder with unknown format", "unknown", "*zapcore.jsonEncoder"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoder := createEncoder(tt.format)
			assert.NotNil(t, encoder)
			// Note: We can't easily test the exact type without reflection,
			// but we can verify the encoder is functional
			buf, err := encoder.EncodeEntry(zapcore.Entry{
				Level:   zapcore.InfoLevel,
				Message: "test",
			}, nil)
			assert.NoError(t, err)
			assert.NotEmpty(t, buf.String())
		})
	}
}

func TestCreateCores(t *testing.T) {
	tests := []struct {
		name        string
		cfg         *Config
		expectError bool
		expectedLen int
	}{
		{
			name: "stdout output",
			cfg: &Config{
				Outputs: []OutputConfig{{Type: "stdout"}},
			},
			expectError: false,
			expectedLen: 1,
		},
		{
			name: "multiple outputs",
			cfg: &Config{
				Outputs: []OutputConfig{
					{Type: "stdout"},
					{Type: "stdout"}, // Another stdout for testing
				},
			},
			expectError: false,
			expectedLen: 2,
		},
		{
			name: "no outputs fallback to stdout",
			cfg: &Config{
				Outputs: []OutputConfig{},
			},
			expectError: false,
			expectedLen: 1, // Fallback creates stdout core
		},
		{
			name: "file output without path",
			cfg: &Config{
				Outputs: []OutputConfig{{Type: "file"}},
			},
			expectError: true,
			expectedLen: 0,
		},
		{
			name: "kafka output without brokers",
			cfg: &Config{
				Outputs: []OutputConfig{{Type: "kafka"}},
			},
			expectError: true,
			expectedLen: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoder := createEncoder("json")
			level := zapcore.InfoLevel
			var metrics KafkaMetrics // nil is fine for testing

			cores, err := createCores(tt.cfg, encoder, level, metrics)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Len(t, cores, tt.expectedLen)
				for _, core := range cores {
					assert.NotNil(t, core)
				}
			}
		})
	}
}

func TestCombineCores(t *testing.T) {
	tests := []struct {
		name       string
		coresCount int
	}{
		{"single core", 1},
		{"multiple cores", 3},
		{"two cores", 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create test cores
			cores := make([]zapcore.Core, tt.coresCount)
			for i := 0; i < tt.coresCount; i++ {
				encoder := createEncoder("json")
				cores[i] = createStdoutCore(encoder, zapcore.InfoLevel)
			}

			combined := combineCores(cores)
			assert.NotNil(t, combined)

			// Test that the combined core is functional
			entry := zapcore.Entry{
				Level:   zapcore.InfoLevel,
				Message: "test message",
			}
			err := combined.Write(entry, nil)
			assert.NoError(t, err)
		})
	}
}

func TestIsIgnorableSyncError(t *testing.T) {
	tests := []struct {
		name     string
		errorMsg string
		expected bool
	}{
		{"stdout bad file descriptor", "sync /dev/stdout: bad file descriptor", true},
		{"stderr bad file descriptor", "sync /dev/stderr: bad file descriptor", true},
		{"other sync error", "sync /tmp/logfile: permission denied", false},
		{"different error", "connection refused", false},
		{"empty error", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := &mockError{msg: tt.errorMsg}
			result := isIgnorableSyncError(err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestCreateCoreForOutput(t *testing.T) {
	tests := []struct {
		name        string
		output      OutputConfig
		expectError bool
		expectNil   bool
	}{
		{"stdout output", OutputConfig{Type: "stdout"}, false, false},
		{"empty type defaults to stdout", OutputConfig{Type: ""}, false, false},
		{"file output without path", OutputConfig{Type: "file"}, true, false},
		{"kafka output without brokers", OutputConfig{Type: "kafka"}, true, false},
		{"kafka output without topic", OutputConfig{Type: "kafka", Brokers: []string{"localhost:9092"}}, true, false},
		{"unsupported output type", OutputConfig{Type: "unsupported"}, true, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoder := createEncoder("json")
			level := zapcore.InfoLevel
			var metrics KafkaMetrics // nil is fine for testing

			core, err := createCoreForOutput(tt.output, encoder, level, metrics)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
			}

			if tt.expectNil {
				assert.Nil(t, core)
			} else if !tt.expectError {
				assert.NotNil(t, core)
			}
		})
	}
}

func TestCreateStdoutCore(t *testing.T) {
	tests := []struct {
		name   string
		format string
		level  zapcore.Level
	}{
		{"json encoder with info level", "json", zapcore.InfoLevel},
		{"console encoder with debug level", "console", zapcore.DebugLevel},
		{"json encoder with error level", "json", zapcore.ErrorLevel},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoder := createEncoder(tt.format)
			core := createStdoutCore(encoder, tt.level)

			assert.NotNil(t, core)

			// Test that the core is functional
			entry := zapcore.Entry{
				Level:   tt.level,
				Message: "test stdout core",
			}
			err := core.Write(entry, nil)
			assert.NoError(t, err)
		})
	}
}

func TestValidateKafkaConfig(t *testing.T) {
	tests := []struct {
		name        string
		output      OutputConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid config",
			output: OutputConfig{
				Type:    "kafka",
				Brokers: []string{"localhost:9092"},
				Topic:   "test-topic",
			},
			expectError: false,
		},
		{
			name: "missing brokers",
			output: OutputConfig{
				Type:  "kafka",
				Topic: "test-topic",
			},
			expectError: true,
			errorMsg:    "kafka output requires brokers",
		},
		{
			name: "empty brokers",
			output: OutputConfig{
				Type:    "kafka",
				Brokers: []string{},
				Topic:   "test-topic",
			},
			expectError: true,
			errorMsg:    "kafka output requires brokers",
		},
		{
			name: "missing topic",
			output: OutputConfig{
				Type:    "kafka",
				Brokers: []string{"localhost:9092"},
			},
			expectError: true,
			errorMsg:    "kafka output requires topic",
		},
		{
			name: "empty topic",
			output: OutputConfig{
				Type:    "kafka",
				Brokers: []string{"localhost:9092"},
				Topic:   "",
			},
			expectError: true,
			errorMsg:    "kafka output requires topic",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateKafkaConfig(tt.output)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestSyncOldLogger(t *testing.T) {
	tests := []struct {
		name            string
		setupOldLogger  bool
		bootstrapLogger bool
		expectedNoError bool
	}{
		{"no old logger set", false, true, true},
		{"old logger set with bootstrap logger", true, true, true},
		{"old logger set without bootstrap logger", true, false, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			originalPtr := loggerPtr
			defer func() {
				loggerPtr = originalPtr
			}()

			if tt.setupOldLogger {
				oldLogger, err := NewBootstrapLogger()
				require.NoError(t, err)
				defer func() { _ = oldLogger.Sync() }()
				err = SetGlobalLogger(oldLogger, nil)
				require.NoError(t, err)
			} else {
				loggerPtr = nil
			}

			var bootstrapLogger *zap.Logger
			if tt.bootstrapLogger {
				var err error
				bootstrapLogger, err = NewBootstrapLogger()
				require.NoError(t, err)
				defer func() { _ = bootstrapLogger.Sync() }()
			}

			// Test - this should not panic or cause errors
			assert.NotPanics(t, func() {
				syncOldLogger(bootstrapLogger)
			})
		})
	}
}

func TestSetNewLogger(t *testing.T) {
	tests := []struct {
		name string
	}{
		{"sets new logger successfully"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			originalPtr := loggerPtr
			originalLogger := Logger
			defer func() {
				loggerPtr = originalPtr
				Logger = originalLogger
			}()

			newLogger, err := NewBootstrapLogger()
			require.NoError(t, err)
			defer func() { _ = newLogger.Sync() }()

			setNewLogger(newLogger)

			// Verify logger is set
			assert.Equal(t, newLogger, GetGlobalLogger())
			assert.Equal(t, newLogger, Logger)

			// Verify kratos logger is configured (we can't easily test this directly,
			// but setNewLogger should complete without error)
		})
	}
}

func TestCreateFileCore(t *testing.T) {
	// Create temporary files for testing
	tempFile, err := os.CreateTemp("", "logger_test_*.log")
	require.NoError(t, err)
	tempFile.Close()
	defer os.Remove(tempFile.Name())

	tests := []struct {
		name        string
		output      OutputConfig
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid file path",
			output: OutputConfig{
				Type:     "file",
				FilePath: tempFile.Name(),
			},
			expectError: false,
		},
		{
			name: "missing file path",
			output: OutputConfig{
				Type: "file",
			},
			expectError: true,
			errorMsg:    "file output requires file_path",
		},
		{
			name: "empty file path",
			output: OutputConfig{
				Type:     "file",
				FilePath: "",
			},
			expectError: true,
			errorMsg:    "file output requires file_path",
		},
		{
			name: "invalid file path",
			output: OutputConfig{
				Type:     "file",
				FilePath: "/nonexistent/directory/file.log",
			},
			expectError: true,
			errorMsg:    "failed to open file",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoder := createEncoder("json")
			level := zapcore.InfoLevel

			core, err := createFileCore(tt.output, encoder, level)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, core)

				// Test that the core is functional
				entry := zapcore.Entry{
					Level:   level,
					Message: "test file core",
				}
				err = core.Write(entry, nil)
				assert.NoError(t, err)
			}
		})
	}
}

func TestCreateKafkaCore(t *testing.T) {
	tests := []struct {
		name           string
		output         OutputConfig
		expectError    bool
		expectFallback bool
		errorMsg       string
	}{
		{
			name: "missing brokers",
			output: OutputConfig{
				Type:  "kafka",
				Topic: "test-topic",
			},
			expectError: true,
			errorMsg:    "kafka output requires brokers",
		},
		{
			name: "missing topic",
			output: OutputConfig{
				Type:    "kafka",
				Brokers: []string{"localhost:9092"},
			},
			expectError: true,
			errorMsg:    "kafka output requires topic",
		},
		{
			name: "valid config but kafka unavailable",
			output: OutputConfig{
				Type:        "kafka",
				Brokers:     []string{"nonexistent:9092"},
				Topic:       "test-topic",
				Async:       true,
				Compression: "snappy",
			},
			expectError:    false, // Should fallback to stdout, not error
			expectFallback: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoder := createEncoder("json")
			level := zapcore.InfoLevel
			var metrics KafkaMetrics // nil is fine for testing

			core, err := createKafkaCore(tt.output, encoder, level, metrics)

			if tt.expectError {
				assert.Error(t, err)
				assert.Contains(t, err.Error(), tt.errorMsg)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, core)

				if !tt.expectFallback {
					// Test that the core is functional
					entry := zapcore.Entry{
						Level:   level,
						Message: "test kafka core",
					}
					err = core.Write(entry, nil)
					assert.NoError(t, err)
				}
			}
		})
	}
}

func TestConfigureKafkaWriter(t *testing.T) {
	tests := []struct {
		name       string
		hasMetrics bool
		hasWriter  bool
	}{
		{"with metrics and writer", true, true},
		{"without metrics with writer", false, true},
		{"nil writer", false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var writer *KafkaWriter
			var metrics KafkaMetrics

			if tt.hasWriter {
				// Create a real writer for testing (but it doesn't need to connect)
				config := KafkaWriterConfig{
					Brokers: []string{"localhost:9092"},
					Topic:   "test-topic",
				}
				writer, _ = NewKafkaWriter(config) // Ignore error for this test
				if writer != nil {
					defer writer.Close()
				}
			}

			if tt.hasMetrics {
				// Create a mock metrics implementation
				metrics = &mockKafkaMetrics{}
			}

			// This should not panic regardless of inputs
			assert.NotPanics(t, func() {
				configureKafkaWriter(writer, metrics)
			})
		})
	}
}

// Mock error for testing
type mockError struct {
	msg string
}

func (e *mockError) Error() string {
	return e.msg
}

// Mock KafkaMetrics for testing
type mockKafkaMetrics struct{}

func (m *mockKafkaMetrics) IncrementKafkaMessages(topic string, partition int, success bool) {}
func (m *mockKafkaMetrics) IncrementKafkaBytes(topic string, bytes int64)                    {}
func (m *mockKafkaMetrics) ObserveKafkaLatency(topic string, duration float64)               {}
func (m *mockKafkaMetrics) IncrementKafkaErrors(topic, errorType string)                     {}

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
			Outputs: []OutputConfig{
				{Type: "stdout"},
			},
		}
		prodLogger, err := NewLogger(LoggerParams{Config: cfg})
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
