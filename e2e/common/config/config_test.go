package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestE2ETestEndpoints_DependencyInjection verifies that our dependency injection approach works
// This follows the established pattern in internal/biz/sensor_test.go of not relying on environment variables
func TestE2ETestEndpoints_DependencyInjection(t *testing.T) {
	// Test that we can create default endpoints without any environment variables
	// This is the key improvement - tests are self-contained and don't need external config
	endpoints := NewDefaultE2ETestEndpoints()
	assert.NotNil(t, endpoints, "Should create default endpoints without environment variables")

	httpUrl, grpcUrl := endpoints.GetEndpoints()
	assert.Equal(t, "http://localhost:8000", httpUrl, "Should have predictable default HTTP URL")
	assert.Equal(t, "localhost:9000", grpcUrl, "Should have predictable default gRPC URL")

	// Test custom endpoints for test isolation
	customEndpoints := NewCustomE2ETestEndpoints("http://custom:8080", "custom:9090")
	customHttp, customGrpc := customEndpoints.GetEndpoints()
	assert.Equal(t, "http://custom:8080", customHttp)
	assert.Equal(t, "custom:9090", customGrpc)

	t.Log("✅ E2E tests now use dependency injection instead of environment variables")
	t.Log("✅ Following established patterns from internal/biz/sensor_test.go")
	t.Log("✅ Tests are self-contained and predictable")
}
