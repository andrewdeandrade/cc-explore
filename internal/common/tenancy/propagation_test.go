package tenancy

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/metadata"
)

func TestNewTenancyPropagator(t *testing.T) {
	tests := []struct {
		name        string
		expectValid bool
	}{
		{
			name:        "creates valid propagator",
			expectValid: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			propagator := NewTenancyPropagator()

			if tt.expectValid {
				assert.NotNil(t, propagator)
				assert.NotNil(t, propagator.propagator)
			}
		})
	}
}

func TestTenancyPropagator_InjectHTTP(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		tenancy  string
		testName string
	}{
		{
			name:     "inject production tenancy",
			ctx:      context.Background(),
			tenancy:  ProductionTenancy,
			testName: "",
		},
		{
			name:     "inject test tenancy with test name",
			ctx:      context.Background(),
			tenancy:  "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			testName: "test_sensor_creation",
		},
		{
			name:     "inject empty tenancy",
			ctx:      context.Background(),
			tenancy:  "",
			testName: "",
		},
		{
			name:     "inject only test name",
			ctx:      context.Background(),
			tenancy:  "",
			testName: "test_database_queries",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			propagator := NewTenancyPropagator()

			// Set up context with tenancy and test name
			ctx := tt.ctx
			if tt.tenancy != "" {
				ctx = WithTenancy(ctx, tt.tenancy)
			}
			if tt.testName != "" {
				ctx = WithTestName(ctx, tt.testName)
			}

			// Create HTTP header and inject
			header := make(http.Header)
			propagator.InjectHTTP(ctx, header)

			// Verify baggage header was set (W3C Baggage format)
			baggageHeader := header.Get("baggage")
			if tt.tenancy != "" || tt.testName != "" {
				assert.NotEmpty(t, baggageHeader, "baggage header should be set when tenancy or test name provided")
			}
		})
	}
}

func TestTenancyPropagator_ExtractHTTP(t *testing.T) {
	tests := []struct {
		name             string
		baggageHeader    string
		expectedTenancy  string
		expectedTestName string
		expectTenancy    bool
		expectTestName   bool
	}{
		{
			name:            "extract production tenancy",
			baggageHeader:   "tenancy=production",
			expectedTenancy: ProductionTenancy,
			expectTenancy:   true,
			expectTestName:  false,
		},
		{
			name:             "extract test tenancy with test name",
			baggageHeader:    "tenancy=testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234,test_name=test_sensor_creation",
			expectedTenancy:  "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectedTestName: "test_sensor_creation",
			expectTenancy:    true,
			expectTestName:   true,
		},
		{
			name:           "extract from empty header",
			baggageHeader:  "",
			expectTenancy:  false,
			expectTestName: false,
		},
		{
			name:             "extract only test name",
			baggageHeader:    "test_name=test_database_queries",
			expectedTestName: "test_database_queries",
			expectTenancy:    false,
			expectTestName:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			propagator := NewTenancyPropagator()

			// Create HTTP header with baggage
			header := make(http.Header)
			if tt.baggageHeader != "" {
				header.Set("baggage", tt.baggageHeader)
			}

			// Extract context
			ctx := context.Background()
			extractedCtx := propagator.ExtractHTTP(ctx, header)

			// Verify tenancy extraction
			if tt.expectTenancy {
				tenancy, err := GetTenancy(extractedCtx)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedTenancy, tenancy)
			} else {
				_, err := GetTenancy(extractedCtx)
				assert.Error(t, err)
			}

			// Verify test name extraction
			if tt.expectTestName {
				testName, found := GetTestName(extractedCtx)
				assert.True(t, found)
				assert.Equal(t, tt.expectedTestName, testName)
			} else {
				_, found := GetTestName(extractedCtx)
				assert.False(t, found)
			}
		})
	}
}

func TestTenancyPropagator_InjectGRPC(t *testing.T) {
	tests := []struct {
		name     string
		ctx      context.Context
		tenancy  string
		testName string
	}{
		{
			name:     "inject production tenancy to gRPC",
			ctx:      context.Background(),
			tenancy:  ProductionTenancy,
			testName: "",
		},
		{
			name:     "inject test tenancy with test name to gRPC",
			ctx:      context.Background(),
			tenancy:  "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			testName: "test_grpc_calls",
		},
		{
			name:     "inject empty context to gRPC",
			ctx:      context.Background(),
			tenancy:  "",
			testName: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			propagator := NewTenancyPropagator()

			// Set up context with tenancy and test name
			ctx := tt.ctx
			if tt.tenancy != "" {
				ctx = WithTenancy(ctx, tt.tenancy)
			}
			if tt.testName != "" {
				ctx = WithTestName(ctx, tt.testName)
			}

			// Inject into gRPC context
			grpcCtx := propagator.InjectGRPC(ctx)

			// Verify outgoing metadata was set
			md, ok := metadata.FromOutgoingContext(grpcCtx)
			assert.True(t, ok, "outgoing metadata should be present")

			if tt.tenancy != "" || tt.testName != "" {
				assert.NotEmpty(t, md, "metadata should not be empty when tenancy or test name provided")
			}
		})
	}
}

func TestTenancyPropagator_ExtractGRPC(t *testing.T) {
	tests := []struct {
		name             string
		metadata         metadata.MD
		expectedTenancy  string
		expectedTestName string
		expectTenancy    bool
		expectTestName   bool
	}{
		{
			name: "extract from gRPC metadata with baggage",
			metadata: metadata.Pairs(
				"baggage", "tenancy=production",
			),
			expectedTenancy: ProductionTenancy,
			expectTenancy:   true,
			expectTestName:  false,
		},
		{
			name: "extract from gRPC metadata with tenancy and test name",
			metadata: metadata.Pairs(
				"baggage", "tenancy=testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234,test_name=test_grpc_calls",
			),
			expectedTenancy:  "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectedTestName: "test_grpc_calls",
			expectTenancy:    true,
			expectTestName:   true,
		},
		{
			name:           "extract from empty metadata",
			metadata:       metadata.MD{},
			expectTenancy:  false,
			expectTestName: false,
		},
		{
			name:           "extract from context without metadata",
			metadata:       nil,
			expectTenancy:  false,
			expectTestName: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			propagator := NewTenancyPropagator()

			// Create context with incoming metadata
			var ctx context.Context
			if tt.metadata != nil {
				ctx = metadata.NewIncomingContext(context.Background(), tt.metadata)
			} else {
				ctx = context.Background()
			}

			// Extract context
			extractedCtx := propagator.ExtractGRPC(ctx)

			// Verify tenancy extraction
			if tt.expectTenancy {
				tenancy, err := GetTenancy(extractedCtx)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedTenancy, tenancy)
			} else {
				_, err := GetTenancy(extractedCtx)
				assert.Error(t, err)
			}

			// Verify test name extraction
			if tt.expectTestName {
				testName, found := GetTestName(extractedCtx)
				assert.True(t, found)
				assert.Equal(t, tt.expectedTestName, testName)
			} else {
				_, found := GetTestName(extractedCtx)
				assert.False(t, found)
			}
		})
	}
}

func TestMetadataCarrier_Get(t *testing.T) {
	tests := []struct {
		name     string
		metadata metadata.MD
		key      string
		expected string
	}{
		{
			name:     "get existing key",
			metadata: metadata.Pairs("key1", "value1", "key2", "value2"),
			key:      "key1",
			expected: "value1",
		},
		{
			name:     "get non-existing key",
			metadata: metadata.Pairs("key1", "value1"),
			key:      "missing",
			expected: "",
		},
		{
			name:     "get from empty metadata",
			metadata: metadata.MD{},
			key:      "any",
			expected: "",
		},
		{
			name:     "get first value when multiple",
			metadata: metadata.Pairs("key", "value1", "key", "value2"),
			key:      "key",
			expected: "value1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			carrier := MetadataCarrier(tt.metadata)
			result := carrier.Get(tt.key)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestMetadataCarrier_Set(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		value    string
		expected string
	}{
		{
			name:     "set new key",
			key:      "new-key",
			value:    "new-value",
			expected: "new-value",
		},
		{
			name:     "set empty value",
			key:      "empty-key",
			value:    "",
			expected: "",
		},
		{
			name:     "overwrite existing key",
			key:      "existing",
			value:    "overwritten",
			expected: "overwritten",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			carrier := MetadataCarrier(metadata.MD{})
			carrier.Set(tt.key, tt.value)

			result := carrier.Get(tt.key)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestMetadataCarrier_Keys(t *testing.T) {
	tests := []struct {
		name         string
		metadata     metadata.MD
		expectedKeys []string
	}{
		{
			name:         "empty metadata",
			metadata:     metadata.MD{},
			expectedKeys: []string{},
		},
		{
			name:         "single key",
			metadata:     metadata.Pairs("key1", "value1"),
			expectedKeys: []string{"key1"},
		},
		{
			name:         "multiple keys",
			metadata:     metadata.Pairs("key1", "value1", "key2", "value2", "key3", "value3"),
			expectedKeys: []string{"key1", "key2", "key3"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			carrier := MetadataCarrier(tt.metadata)
			keys := carrier.Keys()

			assert.ElementsMatch(t, tt.expectedKeys, keys)
			assert.Len(t, keys, len(tt.expectedKeys))
		})
	}
}

func TestExtractTenancyFromRequest(t *testing.T) {
	tests := []struct {
		name            string
		baggageHeader   string
		expectedTenancy string
		expectError     bool
	}{
		{
			name:            "extract production tenancy from request",
			baggageHeader:   "tenancy=production",
			expectedTenancy: ProductionTenancy,
			expectError:     false,
		},
		{
			name:            "extract test tenancy from request",
			baggageHeader:   "tenancy=testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectedTenancy: "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectError:     false,
		},
		{
			name:            "no tenancy in request",
			baggageHeader:   "",
			expectedTenancy: "",
			expectError:     true,
		},
		{
			name:            "other baggage items but no tenancy",
			baggageHeader:   "test_name=some_test",
			expectedTenancy: "",
			expectError:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create HTTP request with baggage header
			req, err := http.NewRequest("GET", "/test", http.NoBody)
			require.NoError(t, err)

			if tt.baggageHeader != "" {
				req.Header.Set("baggage", tt.baggageHeader)
			}

			// Extract tenancy
			tenancy, err := ExtractTenancyFromRequest(req)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedTenancy, tenancy)
			}
		})
	}
}

func TestExtractTestNameFromRequest(t *testing.T) {
	tests := []struct {
		name             string
		baggageHeader    string
		expectedTestName string
	}{
		{
			name:             "extract test name from request",
			baggageHeader:    "test_name=test_sensor_creation",
			expectedTestName: "test_sensor_creation",
		},
		{
			name:             "extract test name with tenancy",
			baggageHeader:    "tenancy=production,test_name=test_database_queries",
			expectedTestName: "test_database_queries",
		},
		{
			name:             "no test name in request",
			baggageHeader:    "tenancy=production",
			expectedTestName: "",
		},
		{
			name:             "empty baggage header",
			baggageHeader:    "",
			expectedTestName: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create HTTP request with baggage header
			req, err := http.NewRequest("GET", "/test", http.NoBody)
			require.NoError(t, err)

			if tt.baggageHeader != "" {
				req.Header.Set("baggage", tt.baggageHeader)
			}

			// Extract test name
			testName := ExtractTestNameFromRequest(req)
			assert.Equal(t, tt.expectedTestName, testName)
		})
	}
}

func TestExtractTenancyFromMetadata(t *testing.T) {
	tests := []struct {
		name            string
		metadata        metadata.MD
		expectedTenancy string
		expectError     bool
	}{
		{
			name: "extract production tenancy from metadata",
			metadata: metadata.Pairs(
				"baggage", "tenancy=production",
			),
			expectedTenancy: ProductionTenancy,
			expectError:     false,
		},
		{
			name: "extract test tenancy from metadata",
			metadata: metadata.Pairs(
				"baggage", "tenancy=testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			),
			expectedTenancy: "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			expectError:     false,
		},
		{
			name:            "no metadata",
			metadata:        nil,
			expectedTenancy: "",
			expectError:     true,
		},
		{
			name: "metadata without tenancy",
			metadata: metadata.Pairs(
				"other", "value",
			),
			expectedTenancy: "",
			expectError:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create context with incoming metadata
			var ctx context.Context
			if tt.metadata != nil {
				ctx = metadata.NewIncomingContext(context.Background(), tt.metadata)
			} else {
				ctx = context.Background()
			}

			// Extract tenancy
			tenancy, err := ExtractTenancyFromMetadata(ctx)

			if tt.expectError {
				assert.Error(t, err)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedTenancy, tenancy)
			}
		})
	}
}

func TestExtractTestNameFromMetadata(t *testing.T) {
	tests := []struct {
		name             string
		metadata         metadata.MD
		expectedTestName string
	}{
		{
			name: "extract test name from metadata",
			metadata: metadata.Pairs(
				"baggage", "test_name=test_grpc_calls",
			),
			expectedTestName: "test_grpc_calls",
		},
		{
			name: "extract test name with tenancy from metadata",
			metadata: metadata.Pairs(
				"baggage", "tenancy=production,test_name=test_sensor_operations",
			),
			expectedTestName: "test_sensor_operations",
		},
		{
			name:             "no metadata",
			metadata:         nil,
			expectedTestName: "",
		},
		{
			name: "metadata without test name",
			metadata: metadata.Pairs(
				"baggage", "tenancy=production",
			),
			expectedTestName: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create context with incoming metadata
			var ctx context.Context
			if tt.metadata != nil {
				ctx = metadata.NewIncomingContext(context.Background(), tt.metadata)
			} else {
				ctx = context.Background()
			}

			// Extract test name
			testName := ExtractTestNameFromMetadata(ctx)
			assert.Equal(t, tt.expectedTestName, testName)
		})
	}
}

func TestCreateTenancyContext(t *testing.T) {
	tests := []struct {
		name             string
		inputTenancy     string
		inputTestName    string
		expectTenancy    bool
		expectTestName   bool
		expectedTenancy  string
		expectedTestName string
	}{
		{
			name:             "create context with tenancy and test name",
			inputTenancy:     ProductionTenancy,
			inputTestName:    "test_create_context",
			expectTenancy:    true,
			expectTestName:   true,
			expectedTenancy:  ProductionTenancy,
			expectedTestName: "test_create_context",
		},
		{
			name:            "create context with only tenancy",
			inputTenancy:    "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
			inputTestName:   "",
			expectTenancy:   true,
			expectTestName:  false,
			expectedTenancy: "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234",
		},
		{
			name:             "create context with only test name",
			inputTenancy:     "",
			inputTestName:    "test_only_test_name",
			expectTenancy:    false,
			expectTestName:   true,
			expectedTestName: "test_only_test_name",
		},
		{
			name:           "create context with empty values",
			inputTenancy:   "",
			inputTestName:  "",
			expectTenancy:  false,
			expectTestName: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := CreateTenancyContext(context.Background(), tt.inputTenancy, tt.inputTestName)

			// Verify tenancy
			if tt.expectTenancy {
				tenancy, err := GetTenancy(ctx)
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedTenancy, tenancy)
			} else {
				_, err := GetTenancy(ctx)
				assert.Error(t, err)
			}

			// Verify test name
			if tt.expectTestName {
				testName, found := GetTestName(ctx)
				assert.True(t, found)
				assert.Equal(t, tt.expectedTestName, testName)
			} else {
				_, found := GetTestName(ctx)
				assert.False(t, found)
			}
		})
	}
}

// Integration tests for propagation workflow
func TestTenancyPropagationIntegration(t *testing.T) {
	t.Run("HTTP propagation round-trip", func(t *testing.T) {
		propagator := NewTenancyPropagator()
		originalTenancy := ProductionTenancy
		originalTestName := "test_http_propagation"

		// Create context with tenancy and test name
		ctx := CreateTenancyContext(context.Background(), originalTenancy, originalTestName)

		// Inject into HTTP headers
		headers := make(http.Header)
		propagator.InjectHTTP(ctx, headers)

		// Extract from HTTP headers
		extractedCtx := propagator.ExtractHTTP(context.Background(), headers)

		// Verify round-trip preservation
		tenancy, err := GetTenancy(extractedCtx)
		require.NoError(t, err)
		assert.Equal(t, originalTenancy, tenancy)

		testName, found := GetTestName(extractedCtx)
		assert.True(t, found)
		assert.Equal(t, originalTestName, testName)
	})

	t.Run("gRPC propagation round-trip", func(t *testing.T) {
		propagator := NewTenancyPropagator()
		originalTenancy := "testing/abcd1234567890abcd1234567890abcd1234567890abcd1234567890abcd1234"
		originalTestName := "test_grpc_propagation"

		// Create context with tenancy and test name
		ctx := CreateTenancyContext(context.Background(), originalTenancy, originalTestName)

		// Inject into gRPC metadata
		grpcCtx := propagator.InjectGRPC(ctx)

		// Simulate receiving the request by extracting outgoing metadata as incoming
		md, ok := metadata.FromOutgoingContext(grpcCtx)
		require.True(t, ok)
		incomingCtx := metadata.NewIncomingContext(context.Background(), md)

		// Extract from gRPC metadata
		extractedCtx := propagator.ExtractGRPC(incomingCtx)

		// Verify round-trip preservation
		tenancy, err := GetTenancy(extractedCtx)
		require.NoError(t, err)
		assert.Equal(t, originalTenancy, tenancy)

		testName, found := GetTestName(extractedCtx)
		assert.True(t, found)
		assert.Equal(t, originalTestName, testName)
	})
}
