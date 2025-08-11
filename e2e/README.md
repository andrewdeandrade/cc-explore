# End-to-End Testing Framework

This directory contains the comprehensive E2E testing framework for GridTelemetry, featuring the **FakeSensor** framework for realistic sensor simulation.

## 🎯 Overview

The E2E testing framework validates the complete multi-service architecture by running realistic scenarios against the full system stack:

- **HTTP REST API** via Envoy proxy
- **gRPC services** direct communication  
- **PostgreSQL + PostGIS** spatial operations
- **Service mesh** behavior and reliability
- **Error handling** across all layers

## 🤖 FakeSensor Framework

The FakeSensor framework simulates realistic sensor behavior for comprehensive testing:

### Core Components

- **`FakeSensor`** - Main sensor simulation class with lifecycle management
- **`FakeSensorState`** - Thread-safe state tracking with update history
- **`FakeSensorClient`** - Unified HTTP/gRPC client interface
- **Test Utilities** - Fuzzing functions and test helpers

### Key Features

✅ **Realistic Simulation** - Animal-based naming, fuzzing data generation  
✅ **Dual Protocol Support** - HTTP REST and gRPC operations  
✅ **Thread-Safe State** - Concurrent operations with state validation  
✅ **Update History** - Complete audit trail for testing validation  
✅ **Literate Style** - Detailed logging for easy debugging  

## 📋 Test Suites

### 1. Sensor Lifecycle Tests (`sensor_lifecycle_test.go`)

Validates complete CRUD operations and sensor management:

- **Self-Registration** - Sensors register themselves via HTTP/gRPC
- **State Synchronization** - Local vs server state consistency
- **Update Operations** - Name, location, tags modifications
- **Parallel Operations** - Multiple sensors concurrent behavior
- **Data Verification** - End-to-end data integrity

### 2. Spatial Query Tests (`spatial_queries_test.go`)

Validates PostGIS spatial operations and R-tree indexing:

- **Nearest Neighbor** - Distance-based sensor discovery
- **Bounding Box** - Rectangle area searches
- **Radius Search** - Circular area queries
- **Polygon Search** - Complex shape queries
- **Empty Results** - Edge case handling

### 3. Error Scenario Tests (`error_scenarios_test.go`)

Validates error handling and system resilience:

- **Input Validation** - Invalid coordinates, names, data
- **Nonexistent Resources** - Missing sensor operations
- **Spatial Edge Cases** - Invalid geometric queries
- **Concurrent Conflicts** - Race condition handling
- **Service Unavailability** - Network failure scenarios

## 📝 Structured Logging with Kafka

The GridTelemetry service produces structured JSON logs to Kafka using uber-go/zap. This enables centralized log aggregation and real-time monitoring during E2E tests.

### Log Infrastructure

- **Kafka Topic**: `gridtelemetry-logs`  
- **Format**: JSON with structured fields (`timestamp`, `level`, `service`, `message`)
- **Compression**: Gzip for efficient storage
- **Async Logging**: Non-blocking log production

### Viewing Logs During E2E Tests

```bash
# Show recent structured logs from Kafka
./e2e/run_tests.sh kafka-logs

# Follow logs in real-time (like tail -f)
./e2e/run_tests.sh logs-follow

# Filter by log level
./e2e/run_tests.sh kafka-logs --level=error
./e2e/run_tests.sh logs-follow --level=warn

# Filter by service component
./e2e/run_tests.sh kafka-logs --service=gridtelemetry
./e2e/run_tests.sh logs-follow --service=database

# Limit number of log messages
./e2e/run_tests.sh kafka-logs --lines=50

# Combine filters for precise debugging
./e2e/run_tests.sh logs-follow --level=error --service=gridtelemetry
```

### Log Format Example

```json
{
  "timestamp": "2024-01-15T10:30:45.123Z",
  "level": "info",
  "service": "gridtelemetry",
  "message": "Sensor registered successfully",
  "sensor_id": "01933f4c-4c4c-7891-9b45-123456789abc",
  "location": {"lat": 37.7749, "lng": -122.4194}
}
```

## 🚀 Quick Start

### Prerequisites

All services must be running for E2E tests:

```bash
# From project root
./build.sh docker-up
```

Services started:
- GridTelemetry: `localhost:8000` (HTTP), `localhost:9000` (gRPC)
- PostgreSQL: `localhost:5432`
- Redis: `localhost:6379`
- Prometheus: `localhost:9090`
- Grafana: `localhost:3000`
- Kafka: `localhost:9092` with Kafka UI on `localhost:8082`

**To stop all services:**
```bash
# From project root
./build.sh docker-down
```

> **Note:** The `docker-up` command runs in the background (detached mode). You cannot stop services with Ctrl+C - you must use `docker-down` to properly stop and remove all containers and volumes.

### Running Tests

```bash
# Run all E2E tests
./e2e/run_tests.sh run

# Run specific test suites
./e2e/run_tests.sh lifecycle    # Sensor lifecycle tests
./e2e/run_tests.sh spatial      # Spatial query tests  
./e2e/run_tests.sh errors       # Error scenario tests

# Advanced options
./e2e/run_tests.sh run --verbose      # Detailed output
./e2e/run_tests.sh setup              # Start services only
./e2e/run_tests.sh cleanup            # Stop services only
./e2e/run_tests.sh status             # Check service health
```

## 🔧 Test Framework Usage

### Creating FakeSensors

```go
// Random sensor with fuzzing
sensor := pkg.NewRandomFakeSensor(logger, client)

// Specific sensor data
sensor := pkg.NewFakeSensor(logger, "Eagle_Alpha", location, tags, client)

// Self-register via HTTP
err := sensor.SelfRegister(ctx)

// Self-register via gRPC  
err := sensor.SelfRegisterGRPC(ctx)
```

### Realistic Behavior Simulation

```go
// Complete lifecycle simulation
err := sensor.SimulateRealisticBehavior(ctx)

// Manual operations
err := sensor.UpdateName(ctx, "NewEagleName")
err := sensor.UpdateLocation(ctx, newLocation)
err := sensor.UpdateTags(ctx, []string{"updated", "testing"})
err := sensor.VerifyData(ctx)
```

### State Tracking and Validation

```go
// Get current state
state := sensor.GetState()
uuid := state.GetUUID()
location := state.GetLocation()
updateHistory := state.GetUpdateHistory()

// Validate consistency
err := sensor.VerifyData(ctx)
```

## 📊 Test Results and Reporting

### Bazel Test Execution

```bash
# Via Bazel (from project root)
bazel test //e2e/tests:e2e_tests --test_output=all

# Individual tests
bazel test //e2e/tests:sensor_lifecycle_test
bazel test //e2e/tests:spatial_queries_test  
bazel test //e2e/tests:error_scenarios_test
```

### Test Output

The framework provides detailed structured logging:

```
=== STARTING SENSOR LIFECYCLE E2E TEST ===
This test validates the complete sensor lifecycle from registration to data updates

--- SUBTEST: Single Sensor Complete Lifecycle ---
Created fake sensor for testing name="Eagle_Alpha_1234" lat=37.7749 lng=-122.4194
Step 1: Testing sensor self-registration
Sensor successfully registered uuid="01933f4c-4c4c-7891-9b45-123456789abc"
Step 2: Testing initial data verification
✅ Initial data verification passed
...
```

## ⚙️ Configuration

### Test Environment Variables

```bash
# Service endpoints
export E2E_HTTP_URL="http://localhost:8000"
export E2E_GRPC_URL="localhost:9000"

# Test behavior
export E2E_TIMEOUT="120s"
export E2E_PARALLEL_SENSORS="5"
export E2E_VERBOSE="true"
```

### Docker Compose Integration

The test runner automatically manages the Docker Compose environment:

- **Setup Phase** - Builds images, starts services, waits for health
- **Test Phase** - Runs test suites with proper error handling
- **Cleanup Phase** - Stops services, removes volumes

## 🐛 Debugging and Troubleshooting

### Common Issues

**Services not ready**:
```bash
# Check service status
./e2e/run_tests.sh status

# View service logs
./e2e/run_tests.sh logs

# Manual service restart
./build.sh docker-down && ./build.sh docker-up
```

**gRPC connection failures**:
```bash
# Verify service is listening
netstat -an | grep 9000

# Check Envoy proxy configuration
curl http://localhost:8000/health
```

**Database connection issues**:
```bash
# Verify PostgreSQL + PostGIS
docker exec -it gridtelemetry_postgres psql -U gridtelemetry -d gridtelemetry -c "SELECT PostGIS_Version();"
```

### Verbose Debugging

```bash
# Enable detailed logging
./e2e/run_tests.sh run --verbose

# Individual test with Bazel
bazel test //e2e/tests:sensor_lifecycle_test --test_output=all --test_arg=-v
```

### Kafka Log Debugging

```bash
# Check if Kafka is receiving logs
./e2e/run_tests.sh kafka-logs --lines=10

# Monitor logs while running tests (run in separate terminal)
./e2e/run_tests.sh logs-follow &
./e2e/run_tests.sh lifecycle --no-cleanup

# Debug specific errors during test execution
./e2e/run_tests.sh logs-follow --level=error --service=gridtelemetry

# View Kafka topics and messages in web UI
open http://localhost:8082  # Kafka UI
```

## 🏗️ Framework Architecture

```
e2e/
├── pkg/                          # FakeSensor framework
│   ├── fake_sensor.go           # Main sensor simulation
│   ├── fake_sensor_state.go     # Thread-safe state management
│   ├── fake_sensor_client.go    # HTTP/gRPC client wrapper
│   └── BUILD.bazel
├── tests/                        # Test suites
│   ├── sensor_lifecycle_test.go  # CRUD and lifecycle tests
│   ├── spatial_queries_test.go   # PostGIS spatial tests
│   ├── error_scenarios_test.go   # Error handling tests
│   └── BUILD.bazel
├── run_tests.sh                  # Test runner script
└── README.md                     # This documentation
```

## 🔄 CI/CD Integration

### GitHub Actions

```yaml
- name: Run E2E Tests
  run: |
    ./build.sh docker-build
    ./e2e/run_tests.sh run --no-cleanup
    
- name: Collect Test Results
  if: always()
  run: |
    ./e2e/run_tests.sh logs > e2e-logs.txt
```

### Test Tagging

All E2E tests are tagged with `"e2e"` for selective execution:

```bash
# Run only E2E tests
bazel test //... --test_tag_filters=e2e

# Skip E2E tests  
bazel test //... --test_tag_filters=-e2e
```

## 📈 Performance and Scalability

### Parallel Test Execution

The framework supports concurrent sensor operations:

- **Parallel Registration** - Multiple sensors register simultaneously
- **Concurrent Updates** - Race condition testing
- **Load Testing** - Configurable sensor count for stress testing

### Resource Management

- **Connection Pooling** - Efficient HTTP/gRPC client reuse
- **State Isolation** - Each test uses isolated sensor instances
- **Cleanup Automation** - Proper resource cleanup after tests

---

**🎯 The FakeSensor framework provides comprehensive, realistic E2E testing that validates the complete GridTelemetry system under various conditions and loads.**