package tenancyclient

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
)

// TestClient provides tenancy-aware HTTP client for E2E tests
type TestClient struct {
	baseClient *http.Client
	baseURL    string
	tenancyID  string
	testName   string
}

// TestClientConfig holds configuration for test client
type TestClientConfig struct {
	BaseURL   string
	TestName  string
	TenancyID string // Optional: if not provided, will be auto-generated
	Timeout   time.Duration
}

// NewTestClient creates a new tenancy-aware test client
func NewTestClient(t *testing.T, config TestClientConfig) *TestClient {
	if config.Timeout == 0 {
		config.Timeout = 30 * time.Second
	}

	// Generate test tenancy if not provided
	tenancyID := config.TenancyID
	if tenancyID == "" {
		tenancyID = tenancy.GenerateTestTenancy()
	}

	// Convert test name to slug if needed
	testNameSlug := config.TestName
	if testNameSlug == "" {
		testNameSlug = tenancy.ConvertTestNameToSlug(t.Name())
	}

	// Validate test name format
	require.NoError(t, tenancy.ValidateTestNameSlug(testNameSlug),
		"Test name must be in valid snake_case format")

	client := &TestClient{
		baseClient: &http.Client{
			Timeout: config.Timeout,
		},
		baseURL:   config.BaseURL,
		tenancyID: tenancyID,
		testName:  testNameSlug,
	}

	// Log test initialization
	t.Logf("Initialized test client: tenancy=%s, test_name=%s", tenancyID, testNameSlug)

	return client
}

// NewRequest creates a new HTTP request with tenancy context
func (tc *TestClient) NewRequest(ctx context.Context, method, endpoint string) (*http.Request, error) {
	url := tc.baseURL + endpoint

	req, err := http.NewRequestWithContext(ctx, method, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Add tenancy and test name to context
	ctx = tenancy.WithTenancy(ctx, tc.tenancyID)
	ctx = tenancy.WithTestName(ctx, tc.testName)

	// Inject tenancy context into HTTP headers using W3C Baggage
	propagator := tenancy.NewTenancyPropagator()
	propagator.InjectHTTP(ctx, req.Header)

	return req.WithContext(ctx), nil
}

// Do executes an HTTP request with tenancy context
func (tc *TestClient) Do(req *http.Request) (*http.Response, error) {
	return tc.baseClient.Do(req)
}

// Get performs a GET request with tenancy context
func (tc *TestClient) Get(ctx context.Context, endpoint string) (*http.Response, error) {
	req, err := tc.NewRequest(ctx, "GET", endpoint)
	if err != nil {
		return nil, err
	}

	return tc.Do(req)
}

// Post performs a POST request with tenancy context
func (tc *TestClient) Post(ctx context.Context, endpoint string, body *http.Request) (*http.Response, error) {
	req, err := tc.NewRequest(ctx, "POST", endpoint)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Body = body.Body
		req.ContentLength = body.ContentLength
		req.Header.Set("Content-Type", body.Header.Get("Content-Type"))
	}

	return tc.Do(req)
}

// Put performs a PUT request with tenancy context
func (tc *TestClient) Put(ctx context.Context, endpoint string, body *http.Request) (*http.Response, error) {
	req, err := tc.NewRequest(ctx, "PUT", endpoint)
	if err != nil {
		return nil, err
	}

	if body != nil {
		req.Body = body.Body
		req.ContentLength = body.ContentLength
		req.Header.Set("Content-Type", body.Header.Get("Content-Type"))
	}

	return tc.Do(req)
}

// Delete performs a DELETE request with tenancy context
func (tc *TestClient) Delete(ctx context.Context, endpoint string) (*http.Response, error) {
	req, err := tc.NewRequest(ctx, "DELETE", endpoint)
	if err != nil {
		return nil, err
	}

	return tc.Do(req)
}

// GetTenancy returns the tenancy ID for this client
func (tc *TestClient) GetTenancy() string {
	return tc.tenancyID
}

// GetTestName returns the test name for this client
func (tc *TestClient) GetTestName() string {
	return tc.testName
}

// CreateContext creates a context with tenancy and test name
func (tc *TestClient) CreateContext(parent context.Context) context.Context {
	if parent == nil {
		parent = context.Background()
	}

	ctx := tenancy.WithTenancy(parent, tc.tenancyID)
	ctx = tenancy.WithTestName(ctx, tc.testName)

	return ctx
}

// TenancyTestHelper provides helper functions for tenancy-based testing
type TenancyTestHelper struct {
	t *testing.T
}

// NewTenancyTestHelper creates a new tenancy test helper
func NewTenancyTestHelper(t *testing.T) *TenancyTestHelper {
	return &TenancyTestHelper{t: t}
}

// WithTenancy creates a test context with tenancy
func (h *TenancyTestHelper) WithTenancy(tenancyID string) context.Context {
	ctx := context.Background()
	return tenancy.WithTenancy(ctx, tenancyID)
}

// WithTestTenancy creates a test context with auto-generated test tenancy
func (h *TenancyTestHelper) WithTestTenancy() (context.Context, string) {
	tenancyID := tenancy.GenerateTestTenancy()
	ctx := context.Background()
	ctx = tenancy.WithTenancy(ctx, tenancyID)
	ctx = tenancy.WithTestName(ctx, tenancy.ConvertTestNameToSlug(h.t.Name()))

	h.t.Logf("Created test tenancy: %s", tenancyID)
	return ctx, tenancyID
}

// AssertTenancyInContext asserts that tenancy is present in context
func (h *TenancyTestHelper) AssertTenancyInContext(ctx context.Context, expectedTenancy string) {
	actualTenancy, err := tenancy.GetTenancy(ctx)
	require.NoError(h.t, err, "Tenancy should be present in context")
	require.Equal(h.t, expectedTenancy, actualTenancy, "Tenancy should match expected value")
}

// AssertTestNameInContext asserts that test name is present in context
func (h *TenancyTestHelper) AssertTestNameInContext(ctx context.Context, expectedTestName string) {
	actualTestName, ok := tenancy.GetTestName(ctx)
	require.True(h.t, ok, "Test name should be present in context")
	require.Equal(h.t, expectedTestName, actualTestName, "Test name should match expected value")
}
