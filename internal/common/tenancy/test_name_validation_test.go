package tenancy

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewTestNameValidator(t *testing.T) {
	tests := []struct {
		name        string
		expectValid bool
	}{
		{
			name:        "creates valid validator",
			expectValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			validator := NewTestNameValidator()

			if tt.expectValid {
				assert.NotNil(t, validator)
				assert.NotNil(t, validator.validator)
			}
		})
	}
}

func TestTestNameValidator_ValidateSnakeCase(t *testing.T) {
	validator := NewTestNameValidator()

	tests := []struct {
		name        string
		testName    string
		expectError bool
	}{
		{
			name:        "valid snake_case",
			testName:    "test_sensor_creation",
			expectError: false,
		},
		{
			name:        "valid snake_case with numbers",
			testName:    "test_http2_client",
			expectError: false,
		},
		{
			name:        "valid snake_case with multiple underscores",
			testName:    "test_spatial_query_with_bounding_box",
			expectError: false,
		},
		{
			name:        "valid single word",
			testName:    "test",
			expectError: false,
		},
		{
			name:        "valid short name",
			testName:    "ab",
			expectError: false,
		},
		{
			name:        "invalid - starts with uppercase",
			testName:    "Test_sensor_creation",
			expectError: true,
		},
		{
			name:        "invalid - contains uppercase",
			testName:    "test_Sensor_creation",
			expectError: true,
		},
		{
			name:        "invalid - starts with number",
			testName:    "2_test_case",
			expectError: true,
		},
		{
			name:        "invalid - starts with underscore",
			testName:    "_test_case",
			expectError: true,
		},
		{
			name:        "invalid - ends with underscore",
			testName:    "test_case_",
			expectError: true,
		},
		{
			name:        "invalid - double underscore",
			testName:    "test__case",
			expectError: true,
		},
		{
			name:        "invalid - contains spaces",
			testName:    "test sensor creation",
			expectError: true,
		},
		{
			name:        "invalid - contains hyphens",
			testName:    "test-sensor-creation",
			expectError: true,
		},
		{
			name:        "invalid - empty string",
			testName:    "",
			expectError: true,
		},
		{
			name:        "invalid - single character",
			testName:    "a",
			expectError: true,
		},
		{
			name:        "invalid - single underscore",
			testName:    "_",
			expectError: true,
		},
		{
			name:        "invalid - only numbers",
			testName:    "123",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validator.ValidateSnakeCase(tt.testName)

			if tt.expectError {
				assert.Error(t, err)
				assert.Equal(t, ErrTestNameInvalid, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateTestNameSlug(t *testing.T) {
	tests := []struct {
		name        string
		testName    string
		expectError bool
	}{
		{
			name:        "valid slug",
			testName:    "test_api_endpoint",
			expectError: false,
		},
		{
			name:        "valid slug with numbers",
			testName:    "test_http2_performance",
			expectError: false,
		},
		{
			name:        "invalid slug - uppercase",
			testName:    "Test_API_Endpoint",
			expectError: true,
		},
		{
			name:        "invalid slug - spaces",
			testName:    "test api endpoint",
			expectError: true,
		},
		{
			name:        "invalid slug - empty",
			testName:    "",
			expectError: true,
		},
		{
			name:        "invalid slug - starts with underscore",
			testName:    "_test_case",
			expectError: true,
		},
		{
			name:        "invalid slug - ends with underscore",
			testName:    "test_case_",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTestNameSlug(tt.testName)

			if tt.expectError {
				assert.Error(t, err)
				assert.Equal(t, ErrTestNameInvalid, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestConvertTestNameToSlug(t *testing.T) {
	tests := []struct {
		name     string
		testName string
		expected string
	}{
		{
			name:     "simple test name",
			testName: "TestSensorCreation",
			expected: "test_sensor_creation",
		},
		{
			name:     "test name with multiple words",
			testName: "TestSpatialQueryWithBoundingBox",
			expected: "test_spatial_query_with_bounding_box",
		},
		{
			name:     "test name with numbers",
			testName: "TestHTTP2Client",
			expected: "test_http2_client",
		},
		{
			name:     "test name with acronyms",
			testName: "TestAPIEndpointValidation",
			expected: "test_apiendpoint_validation",
		},
		{
			name:     "test name already without Test prefix",
			testName: "SensorLifecycle",
			expected: "test_sensor_lifecycle",
		},
		{
			name:     "single word test",
			testName: "TestValidation",
			expected: "test_validation",
		},
		{
			name:     "test name with consecutive capitals",
			testName: "TestXMLHTTPRequest",
			expected: "test_xmlhttprequest",
		},
		{
			name:     "test name ending with numbers",
			testName: "TestDatabase123",
			expected: "test_database123",
		},
		{
			name:     "test name with mixed case and numbers",
			testName: "TestHTTP2ProxyV1Setup",
			expected: "test_http2_proxy_v1_setup",
		},
		{
			name:     "empty test name",
			testName: "Test",
			expected: "test_",
		},
		{
			name:     "only Test prefix",
			testName: "",
			expected: "test_",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := ConvertTestNameToSlug(tt.testName)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestToSnakeCase(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "simple camel case",
			input:    "SensorCreation",
			expected: "sensor_creation",
		},
		{
			name:     "multiple words",
			input:    "SpatialQueryWithBoundingBox",
			expected: "spatial_query_with_bounding_box",
		},
		{
			name:     "single word",
			input:    "Validation",
			expected: "validation",
		},
		{
			name:     "already snake case",
			input:    "already_snake_case",
			expected: "already_snake_case",
		},
		{
			name:     "with numbers",
			input:    "HTTP2Client",
			expected: "http2_client",
		},
		{
			name:     "consecutive capitals",
			input:    "XMLHTTPRequest",
			expected: "xmlhttprequest",
		},
		{
			name:     "ending with number",
			input:    "Database123",
			expected: "database123",
		},
		{
			name:     "mixed case and numbers",
			input:    "HTTP2ProxyV1Setup",
			expected: "http2_proxy_v1_setup",
		},
		{
			name:     "lowercase input",
			input:    "lowercase",
			expected: "lowercase",
		},
		{
			name:     "empty string",
			input:    "",
			expected: "",
		},
		{
			name:     "single character uppercase",
			input:    "A",
			expected: "a",
		},
		{
			name:     "single character lowercase",
			input:    "a",
			expected: "a",
		},
		{
			name:     "numbers only",
			input:    "123",
			expected: "123",
		},
		{
			name:     "camel case starting with lowercase",
			input:    "camelCaseString",
			expected: "camel_case_string",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := toSnakeCase(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

// Integration tests for test name validation workflow
func TestTestNameValidationIntegration(t *testing.T) {
	t.Run("convert and validate workflow", func(t *testing.T) {
		testFunctionNames := []string{
			"TestSensorCreation",
			"TestSpatialQuery",
			"TestDatabaseOperations",
			"TestHTTPEndpoints",
		}

		for _, testFunc := range testFunctionNames {
			// Convert test function name to slug
			slug := ConvertTestNameToSlug(testFunc)
			
			// Validate the generated slug
			err := ValidateTestNameSlug(slug)
			assert.NoError(t, err, "Generated slug should be valid: %s -> %s", testFunc, slug)
			
			// Verify slug format
			assert.True(t, len(slug) > 0, "Slug should not be empty")
			assert.Contains(t, slug, "test_", "Slug should start with test_ prefix")
		}
	})

	t.Run("validator consistency", func(t *testing.T) {
		validator1 := NewTestNameValidator()
		validator2 := NewTestNameValidator()

		testCases := []string{
			"valid_test_name",
			"invalid_Test_name",
			"invalid-test-name",
			"test_with_123_numbers",
		}

		for _, testCase := range testCases {
			err1 := validator1.ValidateSnakeCase(testCase)
			err2 := validator2.ValidateSnakeCase(testCase)

			// Both validators should give same result
			if err1 != nil && err2 != nil {
				assert.Equal(t, err1.Error(), err2.Error())
			} else {
				assert.Equal(t, err1, err2)
			}
		}
	})
}