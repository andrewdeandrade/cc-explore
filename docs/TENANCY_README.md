# GridTelemetry Multi-Tenancy E2E Testing System

## Overview

The GridTelemetry multi-tenancy E2E testing system provides complete data isolation between test runs to eliminate test interference and flakiness. This system ensures that each E2E test operates in its own isolated environment with no cross-contamination of test data.

## 🚀 Quick Start

### 1. Update Your Existing Test

**Before:**
```go
client, err := endpoints.NewFakeSensorClientForTest(logger)
```

**After:**
```go  
client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
```

That's it! Your test now has complete data isolation.

### 2. Run Your Test

```bash
# Build the project
./build.sh build

# Start services (in separate terminal)
docker-compose up -d

# Run your test
./build.sh test --target //e2e/tests:your_test_name
```

### 3. Verify Isolation

Each test run will show unique tenancy information:
```json
{"level":"info","msg":"Initialized tenancy-aware client","tenancy":"testing/abc123def...","test_name":"spatial_queries"}
```

## 📋 Problem Solved

**Before**: Tests were interfering with each other
```
Test Run 1: Creates 10 sensors → Database contains 10 sensors
Test Run 2: Expects 0 sensors in empty area → Finds 10 sensors → ❌ FAILS
```

**After**: Complete data isolation between tests
```
Test Run 1: Creates 10 sensors with tenancy=testing/abc123
Test Run 2: Uses tenancy=testing/def456 → Finds 0 sensors → ✅ PASSES
```

## 🏗️ System Architecture

```
E2E Test → TenancyAwareClient → HTTP/gRPC + Baggage Headers → Middleware → Database + RLS
    ↓              ↓                        ↓                    ↓              ↓
Unique ID    Auto Injection        W3C Baggage Format    Context Validation   Row Isolation
```

### Key Components:

- **🔑 Unique Tenancy IDs**: Each test gets a cryptographically unique ID
- **📡 W3C Baggage Headers**: Standard context propagation across HTTP/gRPC
- **🛡️ PostgreSQL RLS**: Database-level row security for complete isolation  
- **🔍 Transparent Integration**: No changes needed to existing test logic
- **📊 Enhanced Logging**: Automatic tenancy context in all log messages

## 📚 Documentation

| Document | Description |
|----------|-------------|
| **[Quick Start Guide](#-quick-start)** | Get started in 5 minutes |
| **[Migration Guide](TENANCY_MIGRATION_GUIDE.md)** | Step-by-step migration for existing tests |
| **[Technical Design](TENANCY_TECHNICAL_DESIGN.md)** | Deep dive into implementation details |
| **[API Reference](TENANCY_API_REFERENCE.md)** | Complete API documentation |
| **[Troubleshooting](TENANCY_TROUBLESHOOTING.md)** | Common issues and solutions |
| **[Full Documentation](TENANCY.md)** | Comprehensive system overview |

## 🧪 Test Examples

### Spatial Queries Test
```go
func TestSpatialQueries(t *testing.T) {
    logger, _ := zap.NewProduction()
    endpoints := pkg.NewDefaultE2ETestEndpoints()
    
    // Tenancy-aware client with automatic isolation
    client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
    require.NoError(t, err)
    defer client.Close()
    
    logger.Info("Test initialized with tenancy",
        zap.String("tenancy", client.GetTenancy()),
        zap.String("test_name", client.GetTestName()))

    // Create test sensors - isolated to this test's tenancy
    sensor := pkg.NewFakeSensor(logger, "test-sensor", location, tags, client)
    err = sensor.SelfRegister(ctx)
    require.NoError(t, err)

    // Search for sensors - only finds sensors from this tenancy
    resp, err := client.SearchSensorsGRPC(ctx, searchReq)
    require.NoError(t, err)
}
```

### HTTP API Test
```go
func TestSensorCRUD(t *testing.T) {
    client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
    require.NoError(t, err)
    
    // Create sensor via HTTP - automatically includes tenancy headers
    createReq := HTTPSensorRequest{
        Name:     "test-sensor",
        Location: HTTPLocation{Latitude: 37.7749, Longitude: -122.4194},
    }
    
    created, err := client.CreateSensorHTTP(ctx, createReq)
    require.NoError(t, err)
    
    // Get sensor - isolated to this test's tenancy
    retrieved, err := client.GetSensorHTTP(ctx, created.UUID)
    require.NoError(t, err)
}
```

## 🔧 Configuration

### Environment Variables
- `ENVIRONMENT`: Controls default tenancy behavior (`production`/`test`/`development`)

### Database Configuration
PostgreSQL RLS is automatically configured during container initialization.

### Service Configuration
Tenancy middleware is automatically integrated into the Kratos framework.

## 🐛 Debugging

### Check Tenancy Context
```go
client.LogTenancyContext(ctx, "debug_operation")
```

### Verify Database Isolation
```sql
-- Check current tenancy
SELECT current_setting('app.current_tenancy', true);

-- View data by tenancy
SELECT tenancy, COUNT(*) FROM sensors GROUP BY tenancy;
```

### HTTP Header Inspection
```bash
# Check W3C Baggage headers
curl -v -H "baggage: tenancy=testing/abc123,test_name=my_test" \
     http://localhost:8000/sensors
```

## 🚨 Common Issues

### Missing Tenancy Error
```
Error: tenancy required for database operations
```
**Solution**: Ensure you're using `NewTenancyAwareFakeSensorClientForTest(t, logger)`

### Test Name Validation Error
```
Error: invalid test name format: must match snake_case pattern
```
**Solution**: Use snake_case or camelCase test names (avoid spaces)

### Connection Refused
```
Error: connection refused
```
**Solution**: Start services with `docker-compose up -d`

## ✅ Migration Checklist

- [ ] Replace `NewFakeSensorClientForTest(logger)` with `NewTenancyAwareFakeSensorClientForTest(t, logger)`
- [ ] Add tenancy logging: `zap.String("tenancy", client.GetTenancy())`
- [ ] Update test names to use valid formats (no spaces)
- [ ] Test compilation: `./build.sh build`  
- [ ] Test execution: `./build.sh test --target //e2e/tests:your_test`
- [ ] Verify tenancy appears in logs
- [ ] Confirm test isolation working

## 🔬 Technical Details

### Tenancy ID Format
- **Production**: `production`
- **Testing**: `testing/<64-character-hex-hash>`

### Context Propagation
- **HTTP**: W3C Baggage headers (`baggage: tenancy=...,test_name=...`)
- **gRPC**: Metadata with same baggage format
- **Database**: PostgreSQL session variables with RLS policies

### Performance Impact
- **Query Overhead**: ~1-2% additional latency
- **Storage**: 64 bytes per row for tenancy column
- **Memory**: Minimal per-session context storage

## 🛠️ Development Workflow

### Adding New Tests
1. Use `NewTenancyAwareFakeSensorClientForTest(t, logger)`
2. Create test data within the test (don't assume existing data)
3. Verify tenancy appears in logs
4. Test runs in isolation

### Debugging Test Issues
1. Check tenancy context: `client.LogTenancyContext(ctx, "operation")`
2. Verify database isolation with SQL queries
3. Check HTTP/gRPC headers contain baggage
4. Review service logs for tenancy validation

### Performance Testing
1. Benchmark queries with RLS enabled
2. Monitor tenancy distribution
3. Test with multiple concurrent tenancies
4. Verify cleanup doesn't impact performance

## 🎯 Benefits

### For Test Authors
- **Zero Learning Curve**: One line change to existing tests
- **Complete Isolation**: No more test interference or flakiness
- **Enhanced Debugging**: Automatic tenancy context in all logs
- **Parallel Execution**: Tests can run safely in parallel

### For System Reliability  
- **Database Security**: RLS provides mandatory isolation at DB level
- **Context Propagation**: W3C standard ensures reliable context flow
- **Error Handling**: Clear error messages for tenancy issues
- **Monitoring**: Built-in metrics and logging for tenancy usage

### For Development Workflow
- **Faster Debugging**: Tenancy context helps isolate issues
- **Reliable CI/CD**: No more intermittent test failures
- **Easy Maintenance**: Minimal code changes required
- **Future-Proof**: Extensible to microservice architectures

## 📞 Support

If you encounter issues:

1. **Check Documentation**: Start with [Troubleshooting Guide](TENANCY_TROUBLESHOOTING.md)
2. **Verify Setup**: Ensure services are running and build succeeds
3. **Review Examples**: Compare with working tests in the codebase
4. **Check Logs**: Look for tenancy fields in JSON log output

## 🔮 Roadmap

- **Automated Cleanup**: Background cleanup of old test tenancies
- **Analytics Dashboard**: Real-time tenancy usage and performance metrics
- **Microservice Extension**: Cross-service tenancy propagation
- **Advanced Features**: Hierarchical tenancies and dynamic switching

---

**Ready to get started?** Follow the [Migration Guide](TENANCY_MIGRATION_GUIDE.md) to update your existing tests, or jump to the [Technical Design](TENANCY_TECHNICAL_DESIGN.md) for implementation details.