# Tenancy Migration Guide

This guide helps developers migrate existing E2E tests to use the new tenancy-aware system for complete data isolation.

## Quick Start

### 1. Update Test Client Initialization

**Before:**
```go
func TestMyFeature(t *testing.T) {
    logger, _ := zap.NewProduction()
    endpoints := pkg.NewDefaultE2ETestEndpoints()
    
    client, err := endpoints.NewFakeSensorClientForTest(logger)
    require.NoError(t, err)
    defer client.Close()
    
    // ... rest of test
}
```

**After:**
```go
func TestMyFeature(t *testing.T) {
    logger, _ := zap.NewProduction()
    endpoints := pkg.NewDefaultE2ETestEndpoints()
    
    client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
    require.NoError(t, err)
    defer client.Close()
    
    logger.Info("Test initialized with tenancy",
        zap.String("tenancy", client.GetTenancy()),
        zap.String("test_name", client.GetTestName()))
    
    // ... rest of test (no other changes needed!)
}
```

### 2. Update Imports (if needed)

Add to your test file imports:
```go
import (
    "context"
    "testing"
    "time"
    
    pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
    pkg "github.com/andrewdeandrade/gridtelemetry/e2e/pkg"
    "github.com/stretchr/testify/require"
    "go.uber.org/zap"
)
```

## Detailed Migration Steps

### Step 1: Identify Test Files to Migrate

Find all E2E test files that use `FakeSensorClient`:
```bash
grep -r "NewFakeSensorClientForTest" e2e/tests/
```

### Step 2: Update Each Test File

For each test file found:

1. **Change client creation:**
   ```go
   // Old
   client, err := endpoints.NewFakeSensorClientForTest(logger)
   
   // New  
   client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
   ```

2. **Add tenancy logging (recommended):**
   ```go
   logger.Info("Test initialized with tenancy",
       zap.String("tenancy", client.GetTenancy()),
       zap.String("test_name", client.GetTestName()))
   ```

3. **Update any direct client type assertions:**
   ```go
   // If you have code that casts to *FakeSensorClient, update to use interface:
   // Old
   realClient := client.(*FakeSensorClient)
   
   // New - use the interface methods directly
   // No casting needed - all methods available on TenancyAwareFakeSensorClient
   ```

### Step 3: Run Tests to Verify

```bash
# Build to check compilation
./build.sh build

# Run specific test to verify (with services running)
./build.sh test --target //e2e/tests:your_test_name
```

## Complete Migration Example

### Before Migration: `spatial_queries_test.go`

```go
func TestSpatialQueries(t *testing.T) {
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
    defer cancel()

    endpoints := pkg.NewDefaultE2ETestEndpoints()
    client, err := endpoints.NewFakeSensorClientForTest(logger)  // OLD
    require.NoError(t, err)
    defer client.Close()

    t.Run("NearestNeighborSearch", func(t *testing.T) {
        // Test creates sensors and searches - may see data from other tests!
        sensor := pkg.NewFakeSensor(logger, name, location, tags, client)
        err := sensor.SelfRegister(ctx)
        // ... rest of test
    })
}
```

### After Migration: `spatial_queries_test.go`

```go
func TestSpatialQueries(t *testing.T) {
    logger, _ := zap.NewProduction()
    defer logger.Sync()

    ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
    defer cancel()

    // Using tenancy-aware client for data isolation between test runs
    endpoints := pkg.NewDefaultE2ETestEndpoints()
    client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)  // NEW
    require.NoError(t, err)
    defer client.Close()

    logger.Info("Initialized tenancy-aware client",                           // NEW
        zap.String("tenancy", client.GetTenancy()),                          // NEW
        zap.String("test_name", client.GetTestName()))                       // NEW

    t.Run("NearestNeighborSearch", func(t *testing.T) {
        // Test creates sensors with automatic tenancy - completely isolated!
        sensor := pkg.NewFakeSensor(logger, name, location, tags, client)
        err := sensor.SelfRegister(ctx)
        // ... rest of test (unchanged)
    })
}
```

## Key Benefits After Migration

### 1. Complete Data Isolation
```go
// Test Run 1: tenancy=testing/abc123
sensor1 := pkg.NewFakeSensor(logger, "sensor1", location, tags, client)
sensor1.SelfRegister(ctx)

// Test Run 2: tenancy=testing/def456 (different tenancy!)  
// This test will not see sensor1 from the previous run
searchResp, err := client.SearchSensorsGRPC(ctx, searchReq)
// Will only find sensors created with tenancy=testing/def456
```

### 2. Enhanced Debugging
```go
// Automatic tenancy logging helps debug test issues
logger.Info("Creating sensor",
    zap.String("tenancy", client.GetTenancy()),    // Automatically added
    zap.String("test_name", client.GetTestName())) // Automatically added
```

### 3. Zero Test Changes Required
- All existing test logic works unchanged
- Same HTTP/gRPC API methods
- Same response handling
- Same error patterns

## Common Migration Issues

### Issue 1: Type Assertion Errors
```go
// Problem: Direct casting to FakeSensorClient
realClient := client.(*FakeSensorClient)  // FAILS

// Solution: Use interface methods directly
// All methods available on TenancyAwareFakeSensorClient
client.CreateSensorHTTP(ctx, req)  // Works directly
```

### Issue 2: Test Name Format
```go
// Problem: Test names with spaces/special characters
func TestMy Feature(t *testing.T) {}  // Invalid

// Solution: Use snake_case or camelCase
func TestMyFeature(t *testing.T) {}   // Valid
func TestMy_Feature(t *testing.T) {}  // Valid
```

### Issue 3: Missing Testing.T Parameter
```go
// Problem: Forgot to pass testing.T
client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(logger)  // FAILS

// Solution: Pass testing.T as first parameter
client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)  // Works
```

## Verification Checklist

After migration, verify:

- [ ] Test compiles without errors: `./build.sh build`
- [ ] Test runs without errors (with services): `./build.sh test --target //e2e/tests:your_test`
- [ ] Tenancy logged in test output: Look for `"tenancy":"testing/..."`
- [ ] Test isolation working: Run same test twice, should not interfere

## Rollback Plan

If issues arise, you can temporarily rollback:

```go
// Temporary rollback - change this line:
client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)

// Back to:
client, err := endpoints.NewFakeSensorClientForTest(logger)
```

## File-by-File Migration Status

### Completed ✅
- [x] `spatial_queries_test.go` - Migrated to tenancy-aware client

### Pending 🔄
- [ ] `sensor_lifecycle_http_test.go` - Needs migration
- [ ] `sensor_lifecycle_grpc_test.go` - Needs migration  
- [ ] `error_scenarios_test.go` - Needs migration

### Migration Script

For bulk migration, you can use this sed command:
```bash
# Replace NewFakeSensorClientForTest calls
sed -i '' 's/endpoints\.NewFakeSensorClientForTest(logger)/endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)/g' e2e/tests/*.go

# Add tenancy logging after client creation (manual verification recommended)
```

## Support

If you encounter issues during migration:

1. **Check the build**: `./build.sh build` should succeed
2. **Review logs**: Look for tenancy field in test output
3. **Compare working example**: See `spatial_queries_test.go` as reference
4. **Ask for help**: Reference this migration guide and tenancy documentation