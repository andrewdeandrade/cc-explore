package metrics

// Config represents the configuration for metrics collection
type Config struct {
	Enabled   bool   `json:"enabled" yaml:"enabled"`
	Namespace string `json:"namespace" yaml:"namespace"` // "gridtelemetry"
	Subsystem string `json:"subsystem" yaml:"subsystem"` // "service"
	Endpoint  string `json:"endpoint" yaml:"endpoint"`   // "/metrics"

	// Common tags applied to all metrics
	CommonTags struct {
		ServiceName    string `json:"service_name" yaml:"service_name"`
		ServiceVersion string `json:"service_version" yaml:"service_version"`
		Environment    string `json:"environment" yaml:"environment"`
	} `json:"common_tags" yaml:"common_tags"`

	// Latency buckets optimized for SLOs
	LatencyBuckets []float64 `json:"latency_buckets" yaml:"latency_buckets"`
}

// DefaultConfig returns a default metrics configuration
func DefaultConfig() *Config {
	return &Config{
		Enabled:   true,
		Namespace: "gridtelemetry",
		Subsystem: "service",
		Endpoint:  "/metrics",
		CommonTags: struct {
			ServiceName    string `json:"service_name" yaml:"service_name"`
			ServiceVersion string `json:"service_version" yaml:"service_version"`
			Environment    string `json:"environment" yaml:"environment"`
		}{
			ServiceName:    "gridtelemetry-service",
			ServiceVersion: "v1.0.0",
			Environment:    "development",
		},
		// Optimized for SLO monitoring - bucket at SLO boundary
		LatencyBuckets: []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0},
	}
}
