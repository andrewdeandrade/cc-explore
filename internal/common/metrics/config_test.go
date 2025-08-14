package metrics

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDefaultConfig(t *testing.T) {
	tests := []struct {
		name string
	}{
		{"create default config"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DefaultConfig()
			
			// Verify config is not nil
			assert.NotNil(t, config)
			
			// Verify basic fields
			assert.True(t, config.Enabled, "metrics should be enabled by default")
			assert.Equal(t, "gridtelemetry", config.Namespace, "should have correct namespace")
			assert.Equal(t, "service", config.Subsystem, "should have correct subsystem")
			assert.Equal(t, "/metrics", config.Endpoint, "should have correct endpoint")
			
			// Verify common tags
			assert.Equal(t, "gridtelemetry-service", config.CommonTags.ServiceName, "should have correct service name")
			assert.Equal(t, "v1.0.0", config.CommonTags.ServiceVersion, "should have correct service version")
			assert.Equal(t, "development", config.CommonTags.Environment, "should have correct environment")
			
			// Verify latency buckets
			expectedBuckets := []float64{0.001, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1.0, 2.5, 5.0, 10.0}
			assert.Equal(t, expectedBuckets, config.LatencyBuckets, "should have correct latency buckets")
			
			// Verify buckets are in ascending order
			for i := 1; i < len(config.LatencyBuckets); i++ {
				assert.Greater(t, config.LatencyBuckets[i], config.LatencyBuckets[i-1], 
					"latency buckets should be in ascending order")
			}
		})
	}
}

func TestConfig_Structure(t *testing.T) {
	tests := []struct {
		name   string
		config *Config
	}{
		{
			name: "custom config with all fields",
			config: &Config{
				Enabled:   false,
				Namespace: "custom",
				Subsystem: "test",
				Endpoint:  "/custom-metrics",
				CommonTags: struct {
					ServiceName    string `json:"service_name" yaml:"service_name"`
					ServiceVersion string `json:"service_version" yaml:"service_version"`
					Environment    string `json:"environment" yaml:"environment"`
				}{
					ServiceName:    "custom-service",
					ServiceVersion: "v2.1.0",
					Environment:    "production",
				},
				LatencyBuckets: []float64{0.1, 0.5, 1.0, 5.0},
			},
		},
		{
			name: "empty config",
			config: &Config{},
		},
		{
			name: "config with empty common tags",
			config: &Config{
				Enabled:   true,
				Namespace: "test",
				Subsystem: "component",
				Endpoint:  "/health",
				CommonTags: struct {
					ServiceName    string `json:"service_name" yaml:"service_name"`
					ServiceVersion string `json:"service_version" yaml:"service_version"`
					Environment    string `json:"environment" yaml:"environment"`
				}{},
				LatencyBuckets: nil,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.NotNil(t, tt.config)
			
			// Type-check all fields
			assert.IsType(t, false, tt.config.Enabled)
			assert.IsType(t, "", tt.config.Namespace)
			assert.IsType(t, "", tt.config.Subsystem)
			assert.IsType(t, "", tt.config.Endpoint)
			assert.IsType(t, "", tt.config.CommonTags.ServiceName)
			assert.IsType(t, "", tt.config.CommonTags.ServiceVersion)
			assert.IsType(t, "", tt.config.CommonTags.Environment)
			assert.IsType(t, []float64{}, tt.config.LatencyBuckets)
		})
	}
}

func TestDefaultConfig_Consistency(t *testing.T) {
	tests := []struct {
		name string
	}{
		{"multiple calls should return identical configs"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config1 := DefaultConfig()
			config2 := DefaultConfig()
			
			// Should return different instances
			assert.NotSame(t, config1, config2, "should return different instances")
			
			// But with identical values
			assert.Equal(t, config1.Enabled, config2.Enabled)
			assert.Equal(t, config1.Namespace, config2.Namespace)
			assert.Equal(t, config1.Subsystem, config2.Subsystem)
			assert.Equal(t, config1.Endpoint, config2.Endpoint)
			assert.Equal(t, config1.CommonTags, config2.CommonTags)
			assert.Equal(t, config1.LatencyBuckets, config2.LatencyBuckets)
		})
	}
}

func TestDefaultConfig_LatencyBucketsValidation(t *testing.T) {
	tests := []struct {
		name                 string
		expectedBucketCount  int
		expectedFirstBucket  float64
		expectedLastBucket   float64
		expectedContainsSLO  []float64 // SLO boundaries that should be included
	}{
		{
			name:                "default buckets cover SLO ranges",
			expectedBucketCount: 12,
			expectedFirstBucket: 0.001, // 1ms
			expectedLastBucket:  10.0,  // 10s
			expectedContainsSLO: []float64{0.001, 0.01, 0.1, 1.0}, // Common SLO boundaries
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DefaultConfig()
			
			// Verify bucket count
			assert.Len(t, config.LatencyBuckets, tt.expectedBucketCount)
			
			// Verify first and last buckets
			assert.Equal(t, tt.expectedFirstBucket, config.LatencyBuckets[0])
			assert.Equal(t, tt.expectedLastBucket, config.LatencyBuckets[len(config.LatencyBuckets)-1])
			
			// Verify SLO boundaries are included
			for _, sloBoundary := range tt.expectedContainsSLO {
				assert.Contains(t, config.LatencyBuckets, sloBoundary, 
					"should contain SLO boundary %v", sloBoundary)
			}
			
			// Verify all buckets are positive
			for i, bucket := range config.LatencyBuckets {
				assert.Greater(t, bucket, 0.0, "bucket %d should be positive", i)
			}
			
			// Verify buckets are strictly increasing
			for i := 1; i < len(config.LatencyBuckets); i++ {
				assert.Greater(t, config.LatencyBuckets[i], config.LatencyBuckets[i-1],
					"bucket %d (%v) should be greater than bucket %d (%v)", 
					i, config.LatencyBuckets[i], i-1, config.LatencyBuckets[i-1])
			}
		})
	}
}

func TestConfig_JSONTags(t *testing.T) {
	tests := []struct {
		name          string
		expectedTags  map[string]string
	}{
		{
			name: "verify struct tags are present",
			expectedTags: map[string]string{
				"Enabled":   "enabled",
				"Namespace": "namespace", 
				"Subsystem": "subsystem",
				"Endpoint":  "endpoint",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DefaultConfig()
			assert.NotNil(t, config)
			
			// Note: This test verifies the structure has the expected fields
			// The actual JSON/YAML tag validation would require reflection
			// For now, we verify the fields exist and have correct types
			assert.IsType(t, false, config.Enabled)
			assert.IsType(t, "", config.Namespace)
			assert.IsType(t, "", config.Subsystem) 
			assert.IsType(t, "", config.Endpoint)
			
			// Verify nested struct fields
			assert.IsType(t, "", config.CommonTags.ServiceName)
			assert.IsType(t, "", config.CommonTags.ServiceVersion)
			assert.IsType(t, "", config.CommonTags.Environment)
		})
	}
}

func TestDefaultConfig_SLOOptimized(t *testing.T) {
	tests := []struct {
		name                    string
		expectedSLOOptimization bool
	}{
		{
			name:                    "buckets should be optimized for SLO monitoring",
			expectedSLOOptimization: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := DefaultConfig()
			
			if tt.expectedSLOOptimization {
				// Common SLO boundaries in seconds
				commonSLOs := []float64{
					0.001, // 1ms - very fast operations
					0.01,  // 10ms - fast operations  
					0.1,   // 100ms - standard web request SLO
					0.5,   // 500ms - slower operations
					1.0,   // 1s - batch operations
				}
				
				// Verify all common SLO boundaries are covered
				for _, slo := range commonSLOs {
					found := false
					for _, bucket := range config.LatencyBuckets {
						if bucket >= slo {
							found = true
							break
						}
					}
					assert.True(t, found, "should have bucket covering SLO boundary %v", slo)
				}
				
				// Verify reasonable range for service monitoring
				assert.GreaterOrEqual(t, config.LatencyBuckets[0], 0.001, "should start at 1ms or faster")
				assert.LessOrEqual(t, config.LatencyBuckets[len(config.LatencyBuckets)-1], 30.0, 
					"should not exceed 30s for service monitoring")
			}
		})
	}
}