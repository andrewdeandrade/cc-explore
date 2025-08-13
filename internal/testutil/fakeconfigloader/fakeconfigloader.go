package fakeconfigloader

import (
	"testing"

	"github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/config"
	"github.com/andrewdeandrade/gridtelemetry/internal/testutil/fakeconfig"
)

// FakeConfigLoader provides a mock configuration loader for testing
type FakeConfigLoader struct {
	t      *testing.T
	config *config.Bootstrap
}

// NewFakeConfigLoader creates a fake config loader with default configuration
func NewFakeConfigLoader(t *testing.T) *FakeConfigLoader {
	config := fakeconfig.NewFakeConfig()

	// TODO: Add telemetry logging configuration for logger tests
	// This is temporarily commented out due to Bazel build issues
	// config.Telemetry = &config.Telemetry{
	//     Logging: &config.Telemetry_Logging{
	//         Level:  "info",
	//         Format: "json",
	//         Outputs: []*config.Telemetry_LogOutput{
	//             {
	//                 Type: "stdout",
	//             },
	//         },
	//     },
	// }

	return &FakeConfigLoader{
		t:      t,
		config: config,
	}
}

// NewFakeConfigLoaderWithConfig creates a fake config loader with custom configuration
func NewFakeConfigLoaderWithConfig(t *testing.T, config *config.Bootstrap) *FakeConfigLoader {
	return &FakeConfigLoader{
		t:      t,
		config: config,
	}
}

// LoadConfig implements the ConfigLoader interface for testing
func (f *FakeConfigLoader) LoadConfig(configPath string) (*config.Bootstrap, error) {
	f.t.Logf("FakeConfigLoader.LoadConfig called with path: %s", configPath)
	return f.config, nil
}

// LoadE2EConfig implements the ConfigLoader interface for testing
func (f *FakeConfigLoader) LoadE2EConfig() (*config.Bootstrap, error) {
	f.t.Log("FakeConfigLoader.LoadE2EConfig called")
	return f.config, nil
}

// Close implements the ConfigLoader interface for testing
func (f *FakeConfigLoader) Close() error {
	f.t.Log("FakeConfigLoader.Close called")
	return nil
}

// SetConfig allows updating the configuration for testing different scenarios
func (f *FakeConfigLoader) SetConfig(config *config.Bootstrap) {
	f.config = config
}