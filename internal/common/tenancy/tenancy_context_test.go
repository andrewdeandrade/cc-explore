package tenancy

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/baggage"
)

func TestWithTenancy(t *testing.T) {
	tests := []struct {
		name           string
		ctx            context.Context
		tenancyID      string
		expectSuccess  bool
		expectedValue  string
	}{
		{
			name:           "valid production tenancy",
			ctx:            context.Background(),
			tenancyID:      ProductionTenancy,
			expectSuccess:  true,
			expectedValue:  ProductionTenancy,
		},
		{
			name:           "valid test tenancy",
			ctx:            context.Background(),
			tenancyID:      "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectSuccess:  true,
			expectedValue:  "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
		},
		{
			name:           "empty tenancy ID",
			ctx:            context.Background(),
			tenancyID:      "",
			expectSuccess:  true, // baggage allows empty values
			expectedValue:  "",
		},
		{
			name:           "custom tenancy ID",
			ctx:            context.Background(),
			tenancyID:      "custom-tenant-123",
			expectSuccess:  true,
			expectedValue:  "custom-tenant-123",
		},
		{
			name:           "existing context with baggage",
			ctx:            func() context.Context {
				bag, _ := baggage.Parse("existing=value")
				return baggage.ContextWithBaggage(context.Background(), bag)
			}(),
			tenancyID:      ProductionTenancy,
			expectSuccess:  true,
			expectedValue:  ProductionTenancy,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := WithTenancy(tt.ctx, tt.tenancyID)
			
			// Context should never be nil
			assert.NotNil(t, result)
			
			if tt.expectSuccess {
				// Verify tenancy was set correctly
				bag := baggage.FromContext(result)
				member := bag.Member(TenancyBaggageKey)
				assert.Equal(t, tt.expectedValue, member.Value())
			}
		})
	}
}

func TestGetTenancy(t *testing.T) {
	tests := []struct {
		name           string
		ctx            context.Context
		expectedTenancy string
		expectError    bool
		expectedError  error
	}{
		{
			name: "context with valid tenancy",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), ProductionTenancy)
			}(),
			expectedTenancy: ProductionTenancy,
			expectError:     false,
		},
		{
			name: "context with test tenancy",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234")
			}(),
			expectedTenancy: "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectError:     false,
		},
		{
			name:            "context without tenancy",
			ctx:             context.Background(),
			expectedTenancy: "",
			expectError:     true,
			expectedError:   ErrTenancyRequired,
		},
		{
			name: "context with empty tenancy",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), "")
			}(),
			expectedTenancy: "",
			expectError:     false,
		},
		{
			name: "context with other baggage but no tenancy",
			ctx: func() context.Context {
				bag, _ := baggage.Parse("other=value")
				return baggage.ContextWithBaggage(context.Background(), bag)
			}(),
			expectedTenancy: "",
			expectError:     true,
			expectedError:   ErrTenancyRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tenancy, err := GetTenancy(tt.ctx)
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.expectedError != nil {
					assert.Equal(t, tt.expectedError, err)
				}
			} else {
				assert.NoError(t, err)
			}
			
			assert.Equal(t, tt.expectedTenancy, tenancy)
		})
	}
}

func TestWithTestName(t *testing.T) {
	tests := []struct {
		name          string
		ctx           context.Context
		testName      string
		expectSuccess bool
		expectedValue string
	}{
		{
			name:          "valid test name",
			ctx:           context.Background(),
			testName:      "TestSensorCreation",
			expectSuccess: true,
			expectedValue: "TestSensorCreation",
		},
		{
			name:          "empty test name",
			ctx:           context.Background(),
			testName:      "",
			expectSuccess: true,
			expectedValue: "",
		},
		{
			name:          "test name with underscores",
			ctx:           context.Background(),
			testName:      "test_sensor_creation",
			expectSuccess: true,
			expectedValue: "test_sensor_creation",
		},
		{
			name: "context with existing baggage",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), ProductionTenancy)
			}(),
			testName:      "TestWithExistingBaggage",
			expectSuccess: true,
			expectedValue: "TestWithExistingBaggage",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := WithTestName(tt.ctx, tt.testName)
			
			assert.NotNil(t, result)
			
			if tt.expectSuccess {
				// Verify test name was set correctly
				bag := baggage.FromContext(result)
				member := bag.Member(TestNameBaggageKey)
				assert.Equal(t, tt.expectedValue, member.Value())
			}
		})
	}
}

func TestGetTestName(t *testing.T) {
	tests := []struct {
		name             string
		ctx              context.Context
		expectedTestName string
		expectedFound    bool
	}{
		{
			name: "context with test name",
			ctx: func() context.Context {
				return WithTestName(context.Background(), "TestGetTestName")
			}(),
			expectedTestName: "TestGetTestName",
			expectedFound:    true,
		},
		{
			name: "context with empty test name",
			ctx: func() context.Context {
				return WithTestName(context.Background(), "")
			}(),
			expectedTestName: "",
			expectedFound:    true,
		},
		{
			name:             "context without test name",
			ctx:              context.Background(),
			expectedTestName: "",
			expectedFound:    false,
		},
		{
			name: "context with other baggage but no test name",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), ProductionTenancy)
			}(),
			expectedTestName: "",
			expectedFound:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testName, found := GetTestName(tt.ctx)
			
			assert.Equal(t, tt.expectedTestName, testName)
			assert.Equal(t, tt.expectedFound, found)
		})
	}
}

func TestGenerateTestTenancy(t *testing.T) {
	tests := []struct {
		name        string
		iterations  int
	}{
		{
			name:       "single generation",
			iterations: 1,
		},
		{
			name:       "multiple generations for uniqueness",
			iterations: 100,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			generated := make(map[string]bool)
			
			for i := 0; i < tt.iterations; i++ {
				tenancy := GenerateTestTenancy()
				
				// Verify format
				assert.True(t, strings.HasPrefix(tenancy, TestTenancyPrefix), "should start with test prefix")
				
				// Verify length (prefix + 64 hex chars)
				expectedLength := len(TestTenancyPrefix) + 64
				assert.Equal(t, expectedLength, len(tenancy), "should have correct length")
				
				// Verify hex characters after prefix
				suffix := strings.TrimPrefix(tenancy, TestTenancyPrefix)
				assert.Len(t, suffix, 64, "suffix should be 64 characters")
				
				for _, r := range suffix {
					assert.True(t, isHexChar(r), "suffix should contain only hex characters")
				}
				
				// Verify uniqueness (for multiple iterations)
				if tt.iterations > 1 {
					assert.False(t, generated[tenancy], "generated tenancy should be unique")
					generated[tenancy] = true
				}
			}
		})
	}
}

func TestIsProductionTenancy(t *testing.T) {
	tests := []struct {
		name       string
		tenancyID  string
		expected   bool
	}{
		{
			name:      "production tenancy",
			tenancyID: ProductionTenancy,
			expected:  true,
		},
		{
			name:      "test tenancy",
			tenancyID: "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expected:  false,
		},
		{
			name:      "empty string",
			tenancyID: "",
			expected:  false,
		},
		{
			name:      "custom tenancy",
			tenancyID: "custom-tenant",
			expected:  false,
		},
		{
			name:      "production with extra chars",
			tenancyID: "production-extra",
			expected:  false,
		},
		{
			name:      "case sensitive check",
			tenancyID: "Production",
			expected:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsProductionTenancy(tt.tenancyID)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsTestTenancy(t *testing.T) {
	tests := []struct {
		name       string
		tenancyID  string
		expected   bool
	}{
		{
			name:      "valid test tenancy",
			tenancyID: "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expected:  true,
		},
		{
			name:      "test prefix only",
			tenancyID: TestTenancyPrefix,
			expected:  true,
		},
		{
			name:      "production tenancy",
			tenancyID: ProductionTenancy,
			expected:  false,
		},
		{
			name:      "empty string",
			tenancyID: "",
			expected:  false,
		},
		{
			name:      "partial match",
			tenancyID: "testing",
			expected:  false,
		},
		{
			name:      "test prefix with extra content",
			tenancyID: "testing/anything",
			expected:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := IsTestTenancy(tt.tenancyID)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetTenancyType(t *testing.T) {
	tests := []struct {
		name         string
		tenancyID    string
		expectedType string
	}{
		{
			name:         "production tenancy",
			tenancyID:    ProductionTenancy,
			expectedType: "production",
		},
		{
			name:         "test tenancy",
			tenancyID:    "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectedType: "testing",
		},
		{
			name:         "empty string",
			tenancyID:    "",
			expectedType: "unknown",
		},
		{
			name:         "custom tenancy",
			tenancyID:    "custom-tenant-123",
			expectedType: "unknown",
		},
		{
			name:         "invalid format",
			tenancyID:    "invalid/format",
			expectedType: "unknown",
		},
		{
			name:         "test prefix only",
			tenancyID:    TestTenancyPrefix,
			expectedType: "testing",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := GetTenancyType(tt.tenancyID)
			assert.Equal(t, tt.expectedType, result)
		})
	}
}

func TestValidateTenancyRequired(t *testing.T) {
	tests := []struct {
		name          string
		tenancy       string
		expectError   bool
		expectedError error
	}{
		{
			name:        "valid production tenancy",
			tenancy:     ProductionTenancy,
			expectError: false,
		},
		{
			name:        "valid test tenancy",
			tenancy:     "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectError: false,
		},
		{
			name:          "empty tenancy",
			tenancy:       "",
			expectError:   true,
			expectedError: ErrTenancyRequired,
		},
		{
			name:          "invalid format",
			tenancy:       "invalid-format",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "test tenancy too short",
			tenancy:       "testing/abc123",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "test tenancy too long",
			tenancy:       "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234extra",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "test tenancy with invalid chars",
			tenancy:       "testing/abcd1234567890ABCD1234567890abcd1234567890abcd1234567890abcd1234",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "test tenancy with non-hex chars",
			tenancy:       "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcdghij",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateTenancyRequired(tt.tenancy)
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.expectedError != nil {
					assert.Equal(t, tt.expectedError, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateTestTenancyFormat(t *testing.T) {
	tests := []struct {
		name          string
		tenancy       string
		expectError   bool
		expectedError error
	}{
		{
			name:        "valid test tenancy format",
			tenancy:     "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectError: false,
		},
		{
			name:          "too short suffix",
			tenancy:       "testing/abc123",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "too long suffix",
			tenancy:       "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234extra",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "non-hex characters",
			tenancy:       "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcdghij",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "uppercase hex characters",
			tenancy:       "testing/ABCD1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateTestTenancyFormat(tt.tenancy)
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.expectedError != nil {
					assert.Equal(t, tt.expectedError, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateHexString(t *testing.T) {
	tests := []struct {
		name          string
		input         string
		expectError   bool
		expectedError error
	}{
		{
			name:        "valid hex string lowercase",
			input:       "abcd1234567890ef",
			expectError: false,
		},
		{
			name:        "valid hex string with zeros",
			input:       "0000000000000000",
			expectError: false,
		},
		{
			name:        "empty string",
			input:       "",
			expectError: false,
		},
		{
			name:          "uppercase hex characters",
			input:         "ABCD1234",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "non-hex characters",
			input:         "abcdghij",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "mixed valid and invalid",
			input:         "abcd1234xyz",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
		{
			name:          "special characters",
			input:         "abcd-1234",
			expectError:   true,
			expectedError: ErrTenancyInvalid,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHexString(tt.input)
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.expectedError != nil {
					assert.Equal(t, tt.expectedError, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestIsHexChar(t *testing.T) {
	tests := []struct {
		name     string
		input    rune
		expected bool
	}{
		// Valid hex characters
		{"digit 0", '0', true},
		{"digit 9", '9', true},
		{"lowercase a", 'a', true},
		{"lowercase f", 'f', true},
		
		// Invalid hex characters
		{"uppercase A", 'A', false},
		{"uppercase F", 'F', false},
		{"letter g", 'g', false},
		{"letter z", 'z', false},
		{"special char -", '-', false},
		{"special char +", '+', false},
		{"space", ' ', false},
		{"newline", '\n', false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := isHexChar(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestRequiredTenancyFromContext(t *testing.T) {
	tests := []struct {
		name             string
		ctx              context.Context
		expectedTenancy  string
		expectError      bool
		expectedError    error
	}{
		{
			name: "context with valid production tenancy",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), ProductionTenancy)
			}(),
			expectedTenancy: ProductionTenancy,
			expectError:     false,
		},
		{
			name: "context with valid test tenancy",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234")
			}(),
			expectedTenancy: "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectError:     false,
		},
		{
			name:            "context without tenancy",
			ctx:             context.Background(),
			expectedTenancy: "",
			expectError:     true,
			expectedError:   ErrTenancyRequired,
		},
		{
			name: "context with invalid tenancy format",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), "invalid-format")
			}(),
			expectedTenancy: "",
			expectError:     true,
			expectedError:   ErrTenancyInvalid,
		},
		{
			name: "context with empty tenancy",
			ctx: func() context.Context {
				return WithTenancy(context.Background(), "")
			}(),
			expectedTenancy: "",
			expectError:     true,
			expectedError:   ErrTenancyRequired,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tenancy, err := RequiredTenancyFromContext(tt.ctx)
			
			if tt.expectError {
				assert.Error(t, err)
				if tt.expectedError != nil {
					assert.Equal(t, tt.expectedError, err)
				}
				assert.Empty(t, tenancy)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedTenancy, tenancy)
			}
		})
	}
}

// Integration tests combining multiple functions
func TestTenancyContextIntegration(t *testing.T) {
	t.Run("complete workflow with production tenancy", func(t *testing.T) {
		// Start with empty context
		ctx := context.Background()
		
		// Add production tenancy
		ctx = WithTenancy(ctx, ProductionTenancy)
		
		// Verify it can be retrieved
		tenancy, err := GetTenancy(ctx)
		require.NoError(t, err)
		assert.Equal(t, ProductionTenancy, tenancy)
		
		// Verify it passes validation
		validatedTenancy, err := RequiredTenancyFromContext(ctx)
		require.NoError(t, err)
		assert.Equal(t, ProductionTenancy, validatedTenancy)
		
		// Verify type classification
		assert.True(t, IsProductionTenancy(tenancy))
		assert.False(t, IsTestTenancy(tenancy))
		assert.Equal(t, "production", GetTenancyType(tenancy))
	})
	
	t.Run("complete workflow with test tenancy", func(t *testing.T) {
		// Generate test tenancy
		testTenancy := GenerateTestTenancy()
		
		// Verify generated tenancy is valid
		err := ValidateTenancyRequired(testTenancy)
		require.NoError(t, err)
		
		// Add to context
		ctx := WithTenancy(context.Background(), testTenancy)
		
		// Add test name
		ctx = WithTestName(ctx, "TestIntegration")
		
		// Retrieve and verify tenancy
		retrievedTenancy, err := RequiredTenancyFromContext(ctx)
		require.NoError(t, err)
		assert.Equal(t, testTenancy, retrievedTenancy)
		
		// Retrieve and verify test name
		testName, found := GetTestName(ctx)
		assert.True(t, found)
		assert.Equal(t, "TestIntegration", testName)
		
		// Verify type classification
		assert.False(t, IsProductionTenancy(testTenancy))
		assert.True(t, IsTestTenancy(testTenancy))
		assert.Equal(t, "testing", GetTenancyType(testTenancy))
	})
}