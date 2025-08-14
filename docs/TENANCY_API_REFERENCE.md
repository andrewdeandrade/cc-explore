# Tenancy API Reference

This document provides comprehensive API documentation for the multi-tenancy E2E testing system.

## Core Tenancy Library

### Package: `internal/common/tenancy`

#### Constants

```go
const (
    ProductionTenancy  = "production"
    TestTenancyPrefix  = "testing/"
    TenancyBaggageKey  = "tenancy"
    TestNameBaggageKey = "test_name"
)
```

**Description**: Core tenancy constants defining formats and baggage keys.

---

### Context Management Functions

#### `GenerateTestTenancy() string`

Generates a unique tenancy ID for test execution.

**Returns**:
- `string`: Unique tenancy ID in format `testing/<sha256hash>`

**Example**:
```go
tenancy := tenancy.GenerateTestTenancy()
// Returns: "testing/abc123def456..."
```

**Thread Safety**: Safe for concurrent use.

---

#### `WithTenancy(ctx context.Context, tenancyID string) context.Context`

Adds tenancy information to a context using OpenTelemetry baggage.

**Parameters**:
- `ctx context.Context`: Parent context
- `tenancyID string`: Tenancy identifier

**Returns**:
- `context.Context`: New context with tenancy baggage

**Example**:
```go
ctx := context.Background()
tenancyCtx := tenancy.WithTenancy(ctx, "testing/abc123")
```

---

#### `WithTestName(ctx context.Context, testName string) context.Context`

Adds test name information to a context using OpenTelemetry baggage.

**Parameters**:
- `ctx context.Context`: Parent context  
- `testName string`: Test name slug (snake_case)

**Returns**:
- `context.Context`: New context with test name baggage

**Example**:
```go
ctx := tenancy.WithTestName(ctx, "spatial_queries_test")
```

---

#### `GetTenancy(ctx context.Context) (string, error)`

Extracts tenancy ID from context baggage.

**Parameters**:
- `ctx context.Context`: Context containing tenancy baggage

**Returns**:
- `string`: Tenancy ID if found
- `error`: Error if tenancy not found or invalid

**Errors**:
- `ErrTenancyNotFound`: Tenancy not present in context
- `ErrTenancyInvalid`: Tenancy format validation failed

**Example**:
```go
tenancyID, err := tenancy.GetTenancy(ctx)
if err != nil {
    log.Printf("No tenancy found: %v", err)
}
```

---

#### `RequiredTenancyFromContext(ctx context.Context) (string, error)`

Extracts tenancy from context, returning error if not found. Used by database operations.

**Parameters**:
- `ctx context.Context`: Context that must contain tenancy

**Returns**:
- `string`: Tenancy ID
- `error`: Error if tenancy not found or invalid

**Example**:
```go
tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
if err != nil {
    return fmt.Errorf("database operation requires tenancy: %w", err)
}
```

---

### Validation Functions

#### `ValidateTenancyRequired(tenancyID string) error`

Validates tenancy format and requirements.

**Parameters**:
- `tenancyID string`: Tenancy ID to validate

**Returns**:
- `error`: Validation error or nil if valid

**Validation Rules**:
- Production tenancy: Must equal `"production"`
- Test tenancy: Must start with `"testing/"` followed by 64-character hex hash
- Cannot be empty or whitespace

**Example**:
```go
err := tenancy.ValidateTenancyRequired("testing/abc123...")
if err != nil {
    return fmt.Errorf("invalid tenancy: %w", err)
}
```

---

#### `ConvertTestNameToSlug(testName string) string`

Converts Go test name to valid slug format for tenancy system.

**Parameters**:
- `testName string`: Raw test name (e.g., "TestMyFeature/SubTest")

**Returns**:
- `string`: Converted slug in snake_case format

**Conversion Rules**:
- Removes `Test` prefix
- Converts `/` to `_`  
- Converts camelCase to snake_case
- Lowercases entire string

**Example**:
```go
slug := tenancy.ConvertTestNameToSlug("TestSpatialQueries/NearestNeighbor")
// Returns: "spatial_queries_nearest_neighbor"
```

---

## Propagation API

### Package: `internal/common/tenancy`

#### `type TenancyPropagator struct`

Handles W3C Baggage propagation for HTTP and gRPC protocols.

#### `NewTenancyPropagator() *TenancyPropagator`

Creates a new tenancy propagator instance.

**Returns**:
- `*TenancyPropagator`: New propagator instance

**Example**:
```go
propagator := tenancy.NewTenancyPropagator()
```

---

#### `InjectHTTP(ctx context.Context, headers http.Header) context.Context`

Injects tenancy context into HTTP headers using W3C Baggage format.

**Parameters**:
- `ctx context.Context`: Context containing tenancy baggage
- `headers http.Header`: HTTP headers to modify

**Returns**:
- `context.Context`: Input context (unchanged)

**Side Effects**: Modifies `headers` to include baggage header

**Example**:
```go
req, _ := http.NewRequest("GET", url, nil)
ctx = propagator.InjectHTTP(ctx, req.Header)
// req.Header now contains: "baggage: tenancy=testing/abc123,test_name=my_test"
```

---

#### `InjectGRPC(ctx context.Context) context.Context`

Injects tenancy context into gRPC metadata using W3C Baggage format.

**Parameters**:
- `ctx context.Context`: Context containing tenancy baggage

**Returns**:
- `context.Context`: New context with gRPC metadata

**Example**:
```go
ctx = propagator.InjectGRPC(ctx)
// Context now contains gRPC metadata with baggage
```

---

## Database API

### Package: `internal/common/data`

#### `type TenancyDatabase struct`

Database wrapper that automatically applies tenancy context to all operations.

#### `NewTenancyDatabase(db *sql.DB) *TenancyDatabase`

Creates a new tenancy-aware database wrapper.

**Parameters**:
- `db *sql.DB`: Standard database connection

**Returns**:
- `*TenancyDatabase`: Wrapped database with tenancy support

**Example**:
```go
db, err := sql.Open("postgres", connectionString)
tenancyDB := data.NewTenancyDatabase(db)
```

---

#### `BeginTx(ctx context.Context) (*TenancyTx, error)`

Begins a database transaction with tenancy context automatically applied.

**Parameters**:
- `ctx context.Context`: Context containing required tenancy

**Returns**:
- `*TenancyTx`: Transaction with tenancy context set
- `error`: Error if tenancy missing or transaction failed

**Behavior**:
1. Extracts tenancy from context (fails if missing)
2. Begins standard SQL transaction
3. Executes `SELECT set_tenancy_context($1)` with tenancy ID
4. Returns wrapped transaction

**Example**:
```go
tx, err := tenancyDB.BeginTx(ctx)
if err != nil {
    return fmt.Errorf("failed to begin tenancy transaction: %w", err)
}
defer tx.Rollback() // Safe to call - no-op after Commit
```

---

#### `type TenancyTx struct`

Transaction wrapper with tenancy context pre-applied.

#### `Exec(query string, args ...interface{}) (sql.Result, error)`

Executes a query within the tenancy-aware transaction.

**Parameters**:
- `query string`: SQL query
- `args ...interface{}`: Query parameters

**Returns**:
- `sql.Result`: Query result
- `error`: Execution error

**Note**: All queries automatically use RLS policies based on set tenancy.

**Example**:
```go
result, err := tx.Exec("INSERT INTO sensors (name, location, tenancy) VALUES ($1, $2, $3)", 
    name, location, tenancyID)
```

---

## Client Library API

### Package: `e2e/pkg`

#### `type TenancyAwareFakeSensorClient struct`

HTTP/gRPC client wrapper that automatically injects tenancy context.

#### `NewTenancyAwareFakeSensorClient(t *testing.T, logger *zap.Logger, httpBaseURL, grpcAddress string) (*TenancyAwareFakeSensorClient, error)`

Creates a new tenancy-aware sensor client for testing.

**Parameters**:
- `t *testing.T`: Test instance for automatic tenancy generation
- `logger *zap.Logger`: Logger for debugging
- `httpBaseURL string`: HTTP service URL
- `grpcAddress string`: gRPC service address

**Returns**:
- `*TenancyAwareFakeSensorClient`: Configured client
- `error`: Initialization error

**Example**:
```go
client, err := pkg.NewTenancyAwareFakeSensorClient(t, logger, "http://localhost:8000", "localhost:9000")
require.NoError(t, err)
defer client.Close()
```

---

#### `GetTenancy() string`

Returns the tenancy ID for this client instance.

**Returns**:
- `string`: Tenancy ID in format `testing/<hash>`

**Example**:
```go
tenancyID := client.GetTenancy()
logger.Info("Using tenancy", zap.String("tenancy", tenancyID))
```

---

#### `GetTestName() string`

Returns the test name slug for this client instance.

**Returns**:
- `string`: Test name in snake_case format

**Example**:
```go
testName := client.GetTestName()
logger.Info("Running test", zap.String("test_name", testName))
```

---

### HTTP API Methods

All HTTP methods automatically inject tenancy via W3C Baggage headers.

#### `CreateSensorHTTP(ctx context.Context, req HTTPSensorRequest) (*HTTPSensorResponse, error)`

Creates a sensor via HTTP REST API with tenancy context.

**Parameters**:
- `ctx context.Context`: Request context
- `req HTTPSensorRequest`: Sensor creation request

**Returns**:
- `*HTTPSensorResponse`: Created sensor response
- `error`: HTTP or service error

**Headers Added**:
- `baggage: tenancy=testing/abc123,test_name=my_test`

**Example**:
```go
req := HTTPSensorRequest{
    Name:     "test-sensor",
    Location: HTTPLocation{Latitude: 37.7749, Longitude: -122.4194},
    Type:     "GPS_TRACKER",
}

resp, err := client.CreateSensorHTTP(ctx, req)
require.NoError(t, err)
```

---

#### `GetNearestSensorHTTP(ctx context.Context, lat, lng float64) (*HTTPSensorResponse, error)`

Finds nearest sensor via HTTP with tenancy isolation.

**Parameters**:
- `ctx context.Context`: Request context
- `lat float64`: Query latitude
- `lng float64`: Query longitude

**Returns**:
- `*HTTPSensorResponse`: Nearest sensor (within same tenancy)
- `error`: HTTP or service error

**Example**:
```go
nearest, err := client.GetNearestSensorHTTP(ctx, 37.7749, -122.4194)
require.NoError(t, err)
```

---

### gRPC API Methods

All gRPC methods automatically inject tenancy via gRPC metadata.

#### `SearchSensorsGRPC(ctx context.Context, req *pb.SearchSensorsRequest) (*pb.SearchSensorsResponse, error)`

Performs spatial search via gRPC with tenancy isolation.

**Parameters**:
- `ctx context.Context`: Request context
- `req *pb.SearchSensorsRequest`: Search request

**Returns**:
- `*pb.SearchSensorsResponse`: Search results (within same tenancy only)
- `error`: gRPC or service error

**Metadata Added**:
- `baggage: tenancy=testing/abc123,test_name=my_test`

**Example**:
```go
searchReq := &pb.SearchSensorsRequest{
    Query: &pb.SearchSensorsRequest_BoundingBox{
        BoundingBox: &pb.BoundingBox{
            Southwest: &pb.Coordinates{Latitude: 37.0, Longitude: -123.0},
            Northeast: &pb.Coordinates{Latitude: 38.0, Longitude: -122.0},
        },
    },
}

resp, err := client.SearchSensorsGRPC(ctx, searchReq)
require.NoError(t, err)
```

---

## Test Utility API

### Package: `internal/testutil/tenancyclient`

#### `type TestClient struct`

Test-specific client for tenancy context management.

#### `NewTestClient(t *testing.T, config TestClientConfig) *TestClient`

Creates a test client with automatic tenancy generation.

**Parameters**:
- `t *testing.T`: Test instance
- `config TestClientConfig`: Configuration options

**Returns**:
- `*TestClient`: Configured test client

**Example**:
```go
client := tenancyclient.NewTestClient(t, tenancyclient.TestClientConfig{
    BaseURL:  "http://localhost:8000",
    TestName: "custom_test_name", // Optional override
})
```

---

#### `CreateContext(parent context.Context) context.Context`

Creates a context with tenancy and test name baggage.

**Parameters**:
- `parent context.Context`: Parent context

**Returns**:
- `context.Context`: Context with tenancy baggage

**Example**:
```go
ctx := client.CreateContext(context.Background())
// Context now contains tenancy and test name baggage
```

---

## Error Types

### Package: `internal/common/tenancy`

#### `type TenancyError struct`

Base error type for tenancy-related errors.

```go
type TenancyError struct {
    Code    string `json:"code"`
    Message string `json:"message"`
    Cause   error  `json:"cause,omitempty"`
}

func (e *TenancyError) Error() string
func (e *TenancyError) Unwrap() error
```

**Error Codes**:
- `MISSING_TENANCY`: Tenancy not found in context
- `INVALID_TENANCY`: Tenancy format validation failed
- `DATABASE_TENANCY`: Database tenancy setup failed
- `TEST_NAME_INVALID`: Test name format invalid

---

#### `var ErrTenancyNotFound = &TenancyError{...}`

Standard error for missing tenancy in context.

#### `var ErrTenancyInvalid = &TenancyError{...}`

Standard error for invalid tenancy format.

#### `var ErrTestNameInvalid = &TenancyError{...}`

Standard error for invalid test name format.

---

## Configuration Types

### `type TestClientConfig struct`

Configuration for test client initialization.

```go
type TestClientConfig struct {
    BaseURL  string `json:"base_url"`
    TestName string `json:"test_name,omitempty"` // Optional override
}
```

**Fields**:
- `BaseURL`: HTTP service base URL
- `TestName`: Optional test name override (auto-generated from `testing.T` if not provided)

---

## Usage Examples

### Basic Test Setup

```go
func TestMyFeature(t *testing.T) {
    logger, _ := zap.NewProduction()
    endpoints := pkg.NewDefaultE2ETestEndpoints()
    
    // Create tenancy-aware client
    client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
    require.NoError(t, err)
    defer client.Close()
    
    // Log tenancy information
    logger.Info("Test started",
        zap.String("tenancy", client.GetTenancy()),
        zap.String("test_name", client.GetTestName()))
    
    // Use client normally - tenancy automatically handled
    sensor := pkg.NewFakeSensor(logger, "test-sensor", location, tags, client)
    err = sensor.SelfRegister(ctx)
    require.NoError(t, err)
}
```

### Manual Context Creation

```go
func TestWithManualTenancy(t *testing.T) {
    ctx := context.Background()
    
    // Add tenancy to context
    tenancyID := tenancy.GenerateTestTenancy()
    ctx = tenancy.WithTenancy(ctx, tenancyID)
    ctx = tenancy.WithTestName(ctx, "manual_test")
    
    // Context now ready for database operations
    db := data.NewTenancyDatabase(sqlDB)
    tx, err := db.BeginTx(ctx)
    require.NoError(t, err)
    
    // All queries in this transaction use the tenancy
    result, err := tx.Exec("INSERT INTO sensors ...")
}
```

### Error Handling

```go
func TestWithErrorHandling(t *testing.T) {
    ctx := context.Background()
    // Note: no tenancy in context
    
    tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
    if errors.Is(err, tenancy.ErrTenancyNotFound) {
        t.Log("No tenancy found, creating one...")
        tenancyID = tenancy.GenerateTestTenancy()
        ctx = tenancy.WithTenancy(ctx, tenancyID)
    }
    
    // Validate tenancy format
    if err := tenancy.ValidateTenancyRequired(tenancyID); err != nil {
        t.Fatalf("Invalid tenancy: %v", err)
    }
}
```