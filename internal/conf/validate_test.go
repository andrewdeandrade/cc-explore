package conf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestValidateConfigFile(t *testing.T) {
	tests := []struct {
		name        string
		setupFile   func(t *testing.T) string
		expectError bool
		errorSubstring string
		validateConfig func(t *testing.T, config *Bootstrap)
	}{
		{
			name: "valid complete config",
			setupFile: func(t *testing.T) string {
				content := `
server:
  http:
    addr: 0.0.0.0:8080
    timeout: 10
  grpc:
    addr: 0.0.0.0:9090
    timeout: 10

data:
  database:
    driver: postgres
    source: postgres://user:pass@localhost:5432/db?sslmode=disable
    max_idle_conns: 10
    max_open_conns: 100
    max_lifetime: 3600
  redis:
    network: tcp
    addr: 127.0.0.1:6379
    db: 0
    dial_timeout: 5
    read_timeout: 5
    write_timeout: 5

e2e:
  service:
    http_url: http://localhost:8000
    grpc_url: localhost:9000
  test:
    timeout_seconds: 120
    parallel_sensors: 5
    verbose: false

health:
  checks:
    - name: redis
      addr: 127.0.0.1:6379
      timeout_seconds: 2
`
				return createTempConfigFile(t, content)
			},
			expectError: false,
			validateConfig: func(t *testing.T, config *Bootstrap) {
				require.NotNil(t, config)
				require.NotNil(t, config.Server)
				require.NotNil(t, config.Server.Http)
				assert.Equal(t, "0.0.0.0:8080", config.Server.Http.Addr)
				assert.Equal(t, int32(10), config.Server.Http.Timeout)
				
				require.NotNil(t, config.Data)
				require.NotNil(t, config.Data.Database)
				assert.Equal(t, "postgres", config.Data.Database.Driver)
				assert.Contains(t, config.Data.Database.Source, "postgres://")
				
				require.NotNil(t, config.E2E)
				require.NotNil(t, config.E2E.Service)
				assert.Equal(t, "http://localhost:8000", config.E2E.Service.HttpUrl)
			},
		},
		{
			name: "minimal valid config",
			setupFile: func(t *testing.T) string {
				content := `
server:
  http:
    addr: localhost:8080
    timeout: 5

data:
  database:
    driver: sqlite
    source: ":memory:"

e2e:
  service:
    http_url: http://localhost:8000
`
				return createTempConfigFile(t, content)
			},
			expectError: false,
			validateConfig: func(t *testing.T, config *Bootstrap) {
				assert.NotNil(t, config.Server)
				assert.NotNil(t, config.Data)
				assert.NotNil(t, config.E2E)
			},
		},
		{
			name: "file not found",
			setupFile: func(t *testing.T) string {
				return "/nonexistent/path/config.yaml"
			},
			expectError: true,
			errorSubstring: "failed to load config",
		},
		{
			name: "invalid yaml syntax",
			setupFile: func(t *testing.T) string {
				content := `
server:
  http:
    addr: 0.0.0.0:8080
    timeout: invalid_yaml_syntax
	malformed_indent
`
				return createTempConfigFile(t, content)
			},
			expectError: true,
			errorSubstring: "failed to load config",
		},
		{
			name: "empty file",
			setupFile: func(t *testing.T) string {
				return createTempConfigFile(t, "")
			},
			expectError: false,
			validateConfig: func(t *testing.T, config *Bootstrap) {
				assert.NotNil(t, config)
				// Empty config should still be parseable, just with nil fields
			},
		},
		{
			name: "config with wrong data types",
			setupFile: func(t *testing.T) string {
				content := `
server:
  http:
    addr: 12345  # Should be string, not number
    timeout: "not_a_number"  # Should be number, not string
`
				return createTempConfigFile(t, content)
			},
			expectError: true,
			errorSubstring: "failed to scan config",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			configPath := tt.setupFile(t)
			
			// Clean up temp file if it exists
			if strings.Contains(configPath, "temp_config_") {
				defer func() {
					_ = os.Remove(configPath)
				}()
			}
			
			result, err := ValidateConfigFile(configPath)
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.errorSubstring != "" {
					assert.Contains(t, err.Error(), tt.errorSubstring)
				}
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, result)
				if tt.validateConfig != nil {
					tt.validateConfig(t, result)
				}
			}
		})
	}
}

func TestValidateAllConfigurations(t *testing.T) {
	tests := []struct {
		name           string
		setupConfigs   func(t *testing.T)
		expectError    bool
		errorSubstring string
	}{
		{
			name: "missing config files",
			setupConfigs: func(t *testing.T) {
				// Don't create any config files, expect them to be missing
			},
			expectError: true,
			errorSubstring: "validation failed for configs/config.yaml",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Save current directory
			originalDir, err := os.Getwd()
			require.NoError(t, err)
			defer func() {
				_ = os.Chdir(originalDir)
			}()
			
			// Create temporary directory for test
			tempDir := t.TempDir()
			err = os.Chdir(tempDir)
			require.NoError(t, err)
			
			tt.setupConfigs(t)
			
			err = ValidateAllConfigurations()
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.errorSubstring != "" {
					assert.Contains(t, err.Error(), tt.errorSubstring)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateAllConfigurationsWithValidFiles(t *testing.T) {
	// Save current directory
	originalDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		_ = os.Chdir(originalDir)
	}()
	
	// Create temporary directory for test
	tempDir := t.TempDir()
	err = os.Chdir(tempDir)
	require.NoError(t, err)
	
	// Create configs directory
	err = os.MkdirAll("configs", 0o755)
	require.NoError(t, err)
	
	// Create valid config files
	validConfig := `
server:
  http:
    addr: 0.0.0.0:8080
    timeout: 10
  grpc:
    addr: 0.0.0.0:9090
    timeout: 10

data:
  database:
    driver: postgres
    source: postgres://user:pass@localhost:5432/db?sslmode=disable

e2e:
  service:
    http_url: http://localhost:8000
    grpc_url: localhost:9000
  test:
    timeout_seconds: 120
`
	
	configs := []string{"config.yaml", "docker.yaml", "e2e.yaml"}
	for _, configName := range configs {
		configPath := filepath.Join("configs", configName)
		err = os.WriteFile(configPath, []byte(validConfig), 0o644)
		require.NoError(t, err)
	}
	
	// Test validation
	err = ValidateAllConfigurations()
	assert.NoError(t, err)
}

func TestValidateAllConfigurationsWithInvalidFile(t *testing.T) {
	// Save current directory
	originalDir, err := os.Getwd()
	require.NoError(t, err)
	defer func() {
		_ = os.Chdir(originalDir)
	}()
	
	// Create temporary directory for test
	tempDir := t.TempDir()
	err = os.Chdir(tempDir)
	require.NoError(t, err)
	
	// Create configs directory
	err = os.MkdirAll("configs", 0o755)
	require.NoError(t, err)
	
	// Create first valid config
	validConfig := `
server:
  http:
    addr: 0.0.0.0:8080
    timeout: 10

data:
  database:
    driver: postgres
    source: postgres://user:pass@localhost:5432/db?sslmode=disable

e2e:
  service:
    http_url: http://localhost:8000
`
	
	err = os.WriteFile("configs/config.yaml", []byte(validConfig), 0o644)
	require.NoError(t, err)
	
	// Create invalid config (missing required fields)
	invalidConfig := `
server:
  http:
    addr: 0.0.0.0:8080
# Missing data and e2e sections
`
	
	err = os.WriteFile("configs/docker.yaml", []byte(invalidConfig), 0o644)
	require.NoError(t, err)
	
	// Test validation - should fail on docker.yaml
	err = ValidateAllConfigurations()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "data configuration missing in configs/docker.yaml")
}

// Helper function to create temporary config files for testing
func createTempConfigFile(t *testing.T, content string) string {
	tempFile, err := os.CreateTemp("", "temp_config_*.yaml")
	require.NoError(t, err)
	
	_, err = tempFile.WriteString(content)
	require.NoError(t, err)
	
	err = tempFile.Close()
	require.NoError(t, err)
	
	return tempFile.Name()
}

// Test edge cases and error conditions
func TestValidateConfigFileEdgeCases(t *testing.T) {
	t.Run("config file with permissions issue", func(t *testing.T) {
		if os.Getuid() == 0 {
			t.Skip("Skipping permission test when running as root")
		}
		
		// Create a file with no read permissions
		tempFile := createTempConfigFile(t, "server:\n  http:\n    addr: localhost:8080")
		defer func() { _ = os.Remove(tempFile) }()
		
		// Remove read permissions
		err := os.Chmod(tempFile, 0o000)
		require.NoError(t, err)
		
		_, err = ValidateConfigFile(tempFile)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to load config")
		
		// Restore permissions for cleanup
		_ = os.Chmod(tempFile, 0o644)
	})
	
	t.Run("config with unicode content", func(t *testing.T) {
		content := `
server:
  http:
    addr: "🌐:8080"  # Unicode in config
    timeout: 10

data:
  database:
    driver: "データベース"  # Japanese characters
    source: "test://用户:密码@localhost/数据库"

e2e:
  service:
    http_url: "http://测试服务器:8000"
`
		configPath := createTempConfigFile(t, content)
		defer func() { _ = os.Remove(configPath) }()
		
		result, err := ValidateConfigFile(configPath)
		assert.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "🌐:8080", result.Server.Http.Addr)
	})
}