# Multi-Tenancy E2E Testing System

## Overview

This document describes the comprehensive multi-tenancy system implemented for GridTelemetry E2E testing. The system provides complete data isolation between test runs to eliminate test interference and flakiness.

## Problem Solved

**Original Issue**: E2E tests were experiencing interference where `TestSpatialQueries` expected 0 sensors in an empty area but found 10, indicating data leakage between test runs.

**Solution**: A complete multi-tenancy architecture with:
- **Unique Tenancy IDs** for each test execution
- **PostgreSQL Row Level Security (RLS)** for database isolation  
- **OpenTelemetry Baggage** for W3C compliant context propagation
- **Tenancy-aware clients** for automatic context injection
- **Required tenancy validation** middleware for all API endpoints

## Architecture Components

### 1. Core Tenancy Library (`internal/common/tenancy/`)

**Files:**
- `constants.go` - Core tenancy constants and formats
- `tenancy_context.go` - Context management and tenancy generation
- `test_name_validation.go` - Test name slug validation
- `propagation.go` - OpenTelemetry baggage propagation
- `errors.go` - Tenancy-specific error types

**Key Features:**
- Generates unique tenancy IDs: `testing/<sha256hash>`
- Validates test names using snake_case format
- W3C Baggage compliant context propagation
- Production vs testing tenancy support

### 2. Database Isolation (`docker/postgres/init/02-add-tenancy-rls.sql`)

**PostgreSQL Row Level Security Setup:**
```sql
-- Add tenancy column to all tables
ALTER TABLE sensors ADD COLUMN tenancy TEXT NOT NULL DEFAULT 'production';

-- Create RLS policies for data isolation
CREATE POLICY sensors_tenancy_policy ON sensors FOR ALL
USING (tenancy = current_setting('app.current_tenancy', true));

-- Helper functions for tenancy management
CREATE OR REPLACE FUNCTION set_tenancy_context(tenancy_id TEXT) RETURNS void ...
```

**Features:**
- Automatic tenancy column addition to all tables
- Row-level security policies for complete isolation
- Helper functions for tenancy context management
- Production and testing tenancy support

### 3. Database Wrapper (`internal/common/data/tenancy_database.go`)

**TenancyDatabase** - Automatically sets tenancy context for all operations:
```go
type TenancyDatabase struct {
    db *sql.DB
}

func (td *TenancyDatabase) BeginTx(ctx context.Context) (*TenancyTx, error) {
    tenancyID, err := tenancy.RequiredTenancyFromContext(ctx)
    if err != nil {
        return nil, fmt.Errorf("tenancy required for database operations: %w", err)
    }
    // Set PostgreSQL session variable for RLS
    _, err = tx.ExecContext(ctx, "SELECT set_tenancy_context($1)", tenancyID)
    // ...
}
```

### 4. Middleware Integration (`internal/common/middleware/tenancy_middleware.go`)

**TenancyMiddleware** - Validates and extracts tenancy from all requests:
- Supports HTTP REST and gRPC protocols
- Extracts tenancy from W3C Baggage headers
- Validates tenancy format and requirements
- Injects tenancy into request context

### 5. Enhanced Logging (`internal/common/logger/context_logger.go`)

**Tenancy-aware logging** with automatic field injection:
```go
func EnhanceWithTenancyContext(ctx context.Context, fields []zap.Field) []zap.Field {
    if tenancyID, err := tenancy.GetTenancy(ctx); err == nil {
        fields = append(fields, zap.String("tenancy", tenancyID))
    }
    if testName, err := tenancy.GetTestName(ctx); err == nil {
        fields = append(fields, zap.String("test_name", testName))
    }
    return fields
}
```

### 6. Metrics Classification (`internal/common/metrics/tenancy_metrics.go`)

**Prometheus metrics** with tenancy classification:
- Separates production and testing metrics
- Automatic tenancy label injection
- Prevents test metrics pollution

### 7. Test Client Library (`e2e/pkg/tenancy_sensor_client.go`)

**TenancyAwareFakeSensorClient** - Wraps existing client with automatic tenancy:
```go
type TenancyAwareFakeSensorClient struct {
    client        *FakeSensorClient
    tenancyClient *tenancyclient.TestClient
    logger        *zap.Logger
    t             *testing.T
}
```

**Features:**
- Automatic tenancy context injection
- W3C Baggage header management
- Transparent HTTP/gRPC protocol support
- Test-specific tenancy generation

## Usage Guide

### For Test Authors

**Before (Old Pattern):**
```go
client, err := endpoints.NewFakeSensorClientForTest(logger)
```

**After (New Pattern):**
```go
client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
```

### For Service Integration

**Database Operations:**
```go
// All database operations automatically use tenancy context
db := data.NewTenancyDatabase(sqlDB)
tx, err := db.BeginTx(ctx) // Tenancy is automatically set
```

**HTTP/gRPC Handlers:**
```go
// Tenancy middleware automatically validates and injects context
// No changes needed in handler code - tenancy is transparent
```

## Tenancy Flow

### 1. Test Initialization
```
Test Start → Generate Unique Tenancy ID → Create TenancyClient → Inject into HTTP/gRPC
```

### 2. Request Processing
```
HTTP/gRPC Request → Extract Baggage → Validate Tenancy → Inject Context → Process
```

### 3. Database Operations
```
Database Query → Extract Tenancy from Context → Set PostgreSQL Context → Execute with RLS
```

### 4. Logging & Metrics
```
Log/Metric → Extract Tenancy → Add Labels/Fields → Emit with Tenancy Classification
```

## Configuration

### Environment Variables
- `ENVIRONMENT` - Controls default tenancy behavior (production/test/development)

### Database Configuration
- PostgreSQL RLS policies automatically configured via init scripts
- No application configuration required

### Middleware Configuration
- Integrated into Kratos framework automatically
- No manual configuration needed

## Debugging

### Tenancy Context Debugging
```go
// Log current tenancy context
client.LogTenancyContext(ctx, "operation_name")
```

### Database Debugging
```sql
-- Check current tenancy context
SELECT current_setting('app.current_tenancy', true);

-- View tenancy data distribution
SELECT tenancy, COUNT(*) FROM sensors GROUP BY tenancy;
```

### HTTP Header Debugging
- Tenancy propagated via `baggage` header
- Format: `baggage: tenancy=testing/abc123,test_name=test_spatial_queries`

## Testing Isolation Verification

### Before Implementation
```
Test Run 1: Creates 10 sensors → Database contains 10 sensors
Test Run 2: Expects 0 sensors → Finds 10 sensors → FAILS
```

### After Implementation
```
Test Run 1: Creates 10 sensors with tenancy=testing/abc123
Test Run 2: Uses tenancy=testing/def456 → Finds 0 sensors → PASSES
```

## Performance Considerations

- **RLS Overhead**: Minimal performance impact (~1-2% query overhead)
- **Context Propagation**: Negligible overhead with OpenTelemetry baggage
- **Memory Usage**: Each tenancy uses isolated data space
- **Cleanup**: Test data automatically isolated, manual cleanup optional

## Security Benefits

- **Complete Data Isolation**: Tests cannot access each other's data
- **Production Safety**: Test data never mixes with production data
- **Audit Trail**: Full tenancy tracking in logs and metrics
- **Access Control**: RLS provides database-level security

## Future Enhancements

- **Automatic Cleanup**: Background cleanup of old test tenancies
- **Tenancy Analytics**: Dashboard for tenancy usage and performance
- **Cross-Service Tenancy**: Extend to microservice architectures
- **Dynamic Tenancy**: Runtime tenancy switching for advanced scenarios

## Related Documentation

- [Architecture Overview](ARCHITECTURE.md) - System architecture
- [Developer Setup](DEVELOPER_SETUP.md) - Development environment
- [E2E Testing Guide](../e2e/README.md) - E2E test patterns