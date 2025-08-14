# Tenancy Troubleshooting Guide

This guide helps diagnose and resolve common issues with the multi-tenancy E2E testing system.

## Quick Diagnostics

### 1. Check Tenancy Context

**Problem**: Tests failing with tenancy validation errors

**Diagnosis**:
```go
// Add to your test for debugging
client.LogTenancyContext(ctx, "debug_operation")
```

**Expected Output**:
```json
{
  "level": "info",
  "msg": "Tenancy context",
  "operation": "debug_operation", 
  "tenancy": "testing/abc123def...",
  "grpc_metadata": {...}
}
```

### 2. Verify Database Tenancy

**Problem**: Tests seeing data from other test runs

**Diagnosis**:
```sql
-- Connect to database and check tenancy
SELECT current_setting('app.current_tenancy', true);

-- Check data distribution by tenancy  
SELECT tenancy, COUNT(*) FROM sensors GROUP BY tenancy;

-- Verify RLS is active
SELECT schemaname, tablename, policyname, roles, cmd, qual 
FROM pg_policies WHERE tablename = 'sensors';
```

### 3. Check HTTP Headers

**Problem**: HTTP requests not carrying tenancy

**Diagnosis**:
```bash
# Enable HTTP request logging in your test
export GODEBUG=http2client=2

# Or check with curl (against running service)
curl -H "baggage: tenancy=testing/test123,test_name=my_test" \
     http://localhost:8000/sensors/nearest?lat=37.7749&lng=-122.4194
```

## Common Issues and Solutions

### Issue 1: "tenancy required for database operations"

**Symptoms**:
```
Error: tenancy required for database operations: tenancy not found in context
```

**Root Causes**:
1. Context not properly propagated
2. Middleware not configured  
3. Service not started with tenancy support

**Solutions**:

**A. Verify Middleware Integration**:
```go
// In cmd/gridtelemetry-service/main.go, verify tenancy middleware is registered:
func initializeServers(...) (*grpc.Server, *http.Server) {
    tenancyMiddleware := middleware.TenancyMiddleware(kratosLogger)
    
    grpcServer := grpc.NewServer(
        grpc.Middleware(
            recovery.Recovery(),
            tenancyMiddleware,  // ← Should be present
            tracing.Server(),
        ),
    )
    // ...
}
```

**B. Check Context Propagation**:
```go
// Ensure context is passed through all function calls
func MyHandler(ctx context.Context, req *pb.Request) (*pb.Response, error) {
    // Pass ctx to all downstream calls
    result, err := s.controller.DoSomething(ctx, req)  // ← ctx must be passed
    return result, err
}
```

### Issue 2: "cannot set tenancy context in database"

**Symptoms**:
```
Error: cannot set tenancy context in database: function set_tenancy_context does not exist
```

**Root Cause**: Database not initialized with tenancy support

**Solution**:
```bash
# Reinitialize database with tenancy support
docker-compose down -v
docker-compose up -d postgres

# Verify init scripts ran
docker-compose logs postgres | grep "tenancy"
```

**Manual Database Fix**:
```sql
-- Connect to database and run tenancy setup
\c gridtelemetry;

-- Check if tenancy column exists
\d sensors;

-- If not, run the RLS setup manually:
\i /docker-entrypoint-initdb.d/02-add-tenancy-rls.sql
```

### Issue 3: Test Name Validation Errors

**Symptoms**:
```
Error: invalid test name format: "TestMyFeature/Subtest With Spaces": must match snake_case pattern
```

**Root Cause**: Test names contain spaces or invalid characters

**Solutions**:

**A. Fix Test Names**:
```go
// Bad
func TestMyFeature(t *testing.T) {
    t.Run("Subtest With Spaces", func(t *testing.T) {  // ← Invalid
        // ...
    })
}

// Good  
func TestMyFeature(t *testing.T) {
    t.Run("SubtestWithSpaces", func(t *testing.T) {    // ← Valid
        // ...
    })
    // Or
    t.Run("subtest_with_spaces", func(t *testing.T) {  // ← Valid snake_case
        // ...
    })
}
```

**B. Override Test Name** (if needed):
```go
// If you must keep spaces in test names, override the tenancy generation:
tenancyClient := tenancyclient.NewTestClient(t, tenancyclient.TestClientConfig{
    BaseURL:  httpBaseURL,
    TestName: "custom_test_name",  // ← Override with valid name
})
```

### Issue 4: gRPC Connection Refused

**Symptoms**:
```
Error: gRPC CreateSensor failed: rpc error: code = Unavailable desc = connection error: desc = "transport: Error while dialing: dial tcp 127.0.0.1:9000: connect: connection refused"
```

**Root Cause**: Service not running or wrong port

**Solutions**:

**A. Start Services**:
```bash
# Start all services
docker-compose up -d

# Verify services are running
docker-compose ps

# Check service health
curl http://localhost:8000/health
```

**B. Check Port Configuration**:
```bash
# Verify service ports
docker-compose logs gridtelemetry-service

# Check if ports are configured correctly
grep -r "9000" docker-compose.yaml
grep -r "8000" docker-compose.yaml
```

### Issue 5: Empty Search Results in Tests

**Symptoms**: Tests expecting to find sensors return 0 results

**Root Cause**: Tenancy isolation working correctly, but test expecting wrong behavior

**Solution**: Verify test logic:

```go
// Problem: Test expects to see data from previous runs
func TestMySearch(t *testing.T) {
    // ... no sensor creation in this test
    
    resp, err := client.SearchSensorsGRPC(ctx, searchReq)
    require.NoError(t, err)
    
    sensors := resp.GetSensors().GetSensors()
    require.Equal(t, 10, len(sensors))  // ← Will fail! No sensors created in this tenancy
}

// Solution: Create sensors in the same test
func TestMySearch(t *testing.T) {
    // Create test data first
    for i := 0; i < 10; i++ {
        sensor := pkg.NewFakeSensor(logger, name, location, tags, client)
        err := sensor.SelfRegister(ctx)
        require.NoError(t, err)
    }
    
    // Now search will find the sensors
    resp, err := client.SearchSensorsGRPC(ctx, searchReq)
    require.NoError(t, err)
    
    sensors := resp.GetSensors().GetSensors()
    require.Equal(t, 10, len(sensors))  // ← Will pass!
}
```

### Issue 6: Middleware Not Extracting Tenancy

**Symptoms**: Middleware logs show tenancy not found

**Root Cause**: HTTP headers not properly formatted

**Debugging**:
```go
// Add debugging to middleware
func TenancyMiddleware(logger log.Logger) middleware.Middleware {
    return func(handler middleware.Handler) middleware.Handler {
        return func(ctx context.Context, req interface{}) (interface{}, error) {
            // Debug: Log all headers
            if tr, ok := transport.FromServerContext(ctx); ok {
                if httpTr, ok := tr.(interface{ RequestHeader() http.Header }); ok {
                    headers := httpTr.RequestHeader()
                    logger.Log(log.LevelDebug, "msg", "HTTP headers", "headers", headers)
                }
            }
            
            // Continue with normal processing...
            return extractAndValidateTenancy(ctx, logger)
        }
    }
}
```

### Issue 7: PostgreSQL RLS Not Working

**Symptoms**: Tests can see data across tenancies

**Diagnosis**:
```sql
-- Check if RLS is enabled
SELECT schemaname, tablename, rowsecurity 
FROM pg_tables 
WHERE tablename = 'sensors';

-- Should show: rowsecurity = true

-- Check policies exist
SELECT * FROM pg_policies WHERE tablename = 'sensors';

-- Test isolation manually
-- Set tenancy for session 1
SELECT set_tenancy_context('testing/session1');
INSERT INTO sensors (id, name, location, tenancy) VALUES (gen_random_uuid(), 'test1', ST_Point(0,0), 'testing/session1');

-- Set tenancy for session 2  
SELECT set_tenancy_context('testing/session2');
SELECT * FROM sensors;  -- Should not see test1
```

**Fix**:
```sql
-- If RLS is not enabled:
ALTER TABLE sensors ENABLE ROW LEVEL SECURITY;

-- If policies don't exist, recreate:
DROP POLICY IF EXISTS sensors_tenancy_policy ON sensors;
CREATE POLICY sensors_tenancy_policy ON sensors FOR ALL
USING (tenancy = current_setting('app.current_tenancy', true));
```

## Debugging Tools

### 1. Enable Debug Logging

```go
// In your test
logger := zap.NewDevelopment()  // Use development logger for more details

// Or set log level
config := zap.NewProductionConfig()
config.Level = zap.NewAtomicLevelAt(zap.DebugLevel)
logger, _ := config.Build()
```

### 2. HTTP Request Tracing

```bash
# Set environment variable for HTTP debugging
export GODEBUG=http2client=2,http2server=2

# Run your test
./build.sh test --target //e2e/tests:your_test
```

### 3. gRPC Debugging

```go
// Enable gRPC logging in your test
import "google.golang.org/grpc/grpclog"

func TestWithGRPCDebug(t *testing.T) {
    grpclog.SetLogger(log.New(os.Stdout, "grpc: ", log.LstdFlags))
    // ... rest of test
}
```

### 4. Database Query Logging

```sql
-- Enable query logging in PostgreSQL
ALTER SYSTEM SET log_statement = 'all';
SELECT pg_reload_conf();

-- View logs
docker-compose logs postgres | grep "SELECT\|INSERT\|UPDATE"
```

## Performance Issues

### Issue: Slow Test Execution

**Symptoms**: Tests taking much longer than before

**Debugging**:
```sql
-- Check query performance
EXPLAIN ANALYZE SELECT * FROM sensors WHERE tenancy = 'testing/abc123';

-- Check if indexes exist
\d sensors  -- Look for tenancy index
```

**Solutions**:
```sql
-- Add index on tenancy column for better performance
CREATE INDEX CONCURRENTLY idx_sensors_tenancy ON sensors(tenancy);

-- Composite index for common queries  
CREATE INDEX CONCURRENTLY idx_sensors_tenancy_location ON sensors(tenancy, location);
```

## Monitoring and Alerts

### Key Metrics to Monitor

1. **Tenancy Distribution**:
```sql
-- Monitor tenancy usage
SELECT tenancy, COUNT(*) as sensor_count, 
       MIN(created_at) as first_created,
       MAX(created_at) as last_created
FROM sensors 
GROUP BY tenancy;
```

2. **RLS Policy Performance**:
```sql
-- Monitor query performance impact
SELECT schemaname, tablename, 
       pg_stat_get_tuples_returned(oid) as tuples_returned,
       pg_stat_get_tuples_fetched(oid) as tuples_fetched
FROM pg_stat_user_tables 
WHERE tablename = 'sensors';
```

3. **Test Tenancy Growth**:
```bash
# Monitor test tenancy cleanup needs
docker exec postgres psql -U gridtelemetry -d gridtelemetry \
  -c "SELECT COUNT(DISTINCT tenancy) as unique_tenancies FROM sensors WHERE tenancy LIKE 'testing/%';"
```

## Getting Help

1. **Review Documentation**: 
   - [TENANCY.md](TENANCY.md) - System overview
   - [TENANCY_MIGRATION_GUIDE.md](TENANCY_MIGRATION_GUIDE.md) - Migration steps

2. **Check Logs**:
   - Service logs: `docker-compose logs gridtelemetry-service`
   - Database logs: `docker-compose logs postgres`
   - Test output: Look for tenancy fields in JSON logs

3. **Validate Environment**:
   ```bash
   # Check service health
   curl http://localhost:8000/health
   
   # Verify database connection
   docker exec postgres psql -U gridtelemetry -d gridtelemetry -c "SELECT 1;"
   ```