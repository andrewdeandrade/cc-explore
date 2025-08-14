package logger

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/segmentio/kafka-go"
)

// KafkaWriterConfig holds configuration for Kafka writer
type KafkaWriterConfig struct {
	Brokers     []string
	Topic       string
	Async       bool
	Compression string
}

// KafkaWriter implements io.Writer interface for Kafka logging
type KafkaWriter struct {
	writer      *kafka.Writer
	config      KafkaWriterConfig
	ctx         context.Context
	cancel      context.CancelFunc
	mu          sync.RWMutex
	closed      bool
	metrics     KafkaMetrics
	errorLogger func(error) // Callback for reporting errors
}

// KafkaMetrics interface for instrumenting Kafka operations
type KafkaMetrics interface {
	IncrementKafkaMessages(topic string, partition int, success bool)
	IncrementKafkaBytes(topic string, bytes int64)
	ObserveKafkaLatency(topic string, duration float64)
	IncrementKafkaErrors(topic string, errorType string)
}

// NoOpKafkaMetrics is a no-op implementation of KafkaMetrics
type NoOpKafkaMetrics struct{}

func (n NoOpKafkaMetrics) IncrementKafkaMessages(topic string, partition int, success bool) {}
func (n NoOpKafkaMetrics) IncrementKafkaBytes(topic string, bytes int64)                    {}
func (n NoOpKafkaMetrics) ObserveKafkaLatency(topic string, duration float64)               {}
func (n NoOpKafkaMetrics) IncrementKafkaErrors(topic, errorType string)                     {}

// NewKafkaWriter creates a new Kafka writer with the given configuration
func NewKafkaWriter(config KafkaWriterConfig) (*KafkaWriter, error) {
	if len(config.Brokers) == 0 {
		return nil, fmt.Errorf("kafka brokers cannot be empty")
	}
	if config.Topic == "" {
		return nil, fmt.Errorf("kafka topic cannot be empty")
	}

	ctx, cancel := context.WithCancel(context.Background())

	// Convert compression string to kafka compression
	var compression kafka.Compression
	switch config.Compression {
	case "gzip":
		compression = kafka.Gzip
	case "snappy":
		compression = kafka.Snappy
	case "lz4":
		compression = kafka.Lz4
	case "zstd":
		compression = kafka.Zstd
	default:
		compression = kafka.Gzip // Default to gzip
	}

	// Configure the Kafka writer
	writer := &kafka.Writer{
		Addr:         kafka.TCP(config.Brokers...),
		Topic:        config.Topic,
		Balancer:     &kafka.LeastBytes{}, // Use least bytes balancer for better distribution
		Compression:  compression,
		BatchSize:    100,                                                        // Batch size for efficiency
		BatchTimeout: 10 * time.Millisecond,                                      // Small timeout for low latency
		ReadTimeout:  10 * time.Second,                                           // Network timeout
		WriteTimeout: 10 * time.Second,                                           // Network timeout
		Async:        config.Async,                                               // Use async mode based on config
		Logger:       kafka.LoggerFunc(func(msg string, args ...interface{}) {}), // Disable kafka-go internal logging
	}

	kw := &KafkaWriter{
		writer:      writer,
		config:      config,
		ctx:         ctx,
		cancel:      cancel,
		metrics:     NoOpKafkaMetrics{},
		errorLogger: func(error) {}, // No-op by default
	}

	return kw, nil
}

// SetMetrics sets the metrics collector for this writer
func (kw *KafkaWriter) SetMetrics(metrics KafkaMetrics) {
	kw.mu.Lock()
	defer kw.mu.Unlock()
	kw.metrics = metrics
}

// SetErrorLogger sets a callback function for error reporting
func (kw *KafkaWriter) SetErrorLogger(logger func(error)) {
	kw.mu.Lock()
	defer kw.mu.Unlock()
	kw.errorLogger = logger
}

// Write implements io.Writer interface
func (kw *KafkaWriter) Write(data []byte) (n int, err error) {
	kw.mu.RLock()
	if kw.closed {
		kw.mu.RUnlock()
		return 0, fmt.Errorf("kafka writer is closed")
	}
	writer := kw.writer
	config := kw.config
	metrics := kw.metrics
	errorLogger := kw.errorLogger
	ctx := kw.ctx
	kw.mu.RUnlock()

	startTime := time.Now()

	// Create Kafka message
	msg := kafka.Message{
		Value: make([]byte, len(data)),
		Time:  startTime,
	}
	copy(msg.Value, data)

	// Write to Kafka
	err = writer.WriteMessages(ctx, msg)

	duration := time.Since(startTime)
	bytesWritten := len(data)

	// Record metrics
	if err != nil {
		metrics.IncrementKafkaMessages(config.Topic, -1, false)
		metrics.IncrementKafkaErrors(config.Topic, "write_error")

		// Report error via callback
		errorLogger(fmt.Errorf("kafka write failed: %w", err))

		return 0, err
	}

	// Success metrics
	metrics.IncrementKafkaMessages(config.Topic, -1, true) // Partition unknown at this level
	metrics.IncrementKafkaBytes(config.Topic, int64(bytesWritten))
	metrics.ObserveKafkaLatency(config.Topic, duration.Seconds())

	return bytesWritten, nil
}

// Close closes the Kafka writer and releases resources
func (kw *KafkaWriter) Close() error {
	kw.mu.Lock()
	defer kw.mu.Unlock()

	if kw.closed {
		return nil
	}

	kw.closed = true
	kw.cancel() // Cancel context

	// Close the underlying writer
	if kw.writer != nil {
		err := kw.writer.Close()
		kw.writer = nil
		return err
	}

	return nil
}

// Stats returns writer statistics
func (kw *KafkaWriter) Stats() kafka.WriterStats {
	kw.mu.RLock()
	defer kw.mu.RUnlock()

	if kw.writer == nil {
		return kafka.WriterStats{}
	}

	return kw.writer.Stats()
}

// Flush ensures all buffered messages are written to Kafka
func (kw *KafkaWriter) Flush() error {
	kw.mu.RLock()
	writer := kw.writer
	kw.mu.RUnlock()

	if writer == nil {
		return fmt.Errorf("kafka writer is closed")
	}

	// For kafka-go, we need to send an empty message to trigger a flush
	// This is a limitation of the current kafka-go API
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Write an empty message to trigger flush - this will be ignored by consumers
	return writer.WriteMessages(ctx, kafka.Message{
		Value: []byte{},
		Headers: []kafka.Header{
			{Key: "flush", Value: []byte("true")},
		},
	})
}
