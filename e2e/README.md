# GridTelemetry Local Development Environment

This guide helps developers set up and work with the complete GridTelemetry development environment, including comprehensive monitoring, logging, and debugging capabilities.

## 🚀 Quick Start

### Start the Complete Environment

```bash
# From project root - starts all services in the background
./build.sh docker-up
```

**Services Started:**
- **GridTelemetry API**: `localhost:8000` (HTTP), `localhost:9000` (gRPC)
- **PostgreSQL + PostGIS**: `localhost:5432` (spatial database)
- **Redis**: `localhost:6379` (caching layer)
- **Kafka**: `localhost:9092` (log aggregation)
- **Prometheus**: `localhost:9090` (metrics collection)
- **Grafana**: `localhost:3000` (metrics visualization)
- **Jaeger**: `localhost:16686` (distributed tracing)
- **Kafka UI**: `localhost:8082` (message queue management)
- **Adminer**: `localhost:8080` (database admin)
- **Redis Commander**: `localhost:8081` (Redis admin)

> **Note**: The GridTelemetry service build may take several minutes on first startup due to Bazel compilation. Subsequent starts will be faster due to Docker layer caching.

### Stop the Environment

```bash
# Stops and removes all containers and volumes
./build.sh docker-down
```

> **Note:** The environment runs in detached mode (background). You cannot stop with Ctrl+C - you must use `docker-down`.

## 📊 Monitoring & Observability

### Grafana Dashboard (Recommended)

**Access:** http://localhost:3000  
**Login:** admin / admin

Grafana provides unified monitoring of all services:
- GridTelemetry service metrics (requests, latency, errors)
- PostgreSQL database metrics
- Redis performance metrics  
- Kafka message throughput
- System resource utilization

### Individual Monitoring Tools

- **Prometheus**: http://localhost:9090 - Raw metrics and queries
- **Jaeger**: http://localhost:16686 - Distributed request tracing
- **Kafka UI**: http://localhost:8082 - Message queue monitoring
- **Adminer**: http://localhost:8080 - Database inspection
- **Redis Commander**: http://localhost:8081 - Redis data browser

## 📝 Logging & Debugging

### View All Service Logs (Recommended)

```bash
# Tail logs from ALL services with container name prefixes
docker-compose -f docker/docker-compose.yaml logs -f

# Recent logs from all services (last 100 lines per service)
docker-compose -f docker/docker-compose.yaml logs --tail=100
```

**Output Format:**
```
gridtelemetry-postgres  | 2024-01-15 10:30:45 [INFO] Database ready
gridtelemetry-kafka     | 2024-01-15 10:30:46 [INFO] Topic created: gridtelemetry-logs
gridtelemetry-service   | 2024-01-15 10:30:47 [INFO] Sensor registered: uuid=123...
```

### Service-Specific Logs

```bash
# Individual service logs
docker-compose -f docker/docker-compose.yaml logs -f postgres
docker-compose -f docker/docker-compose.yaml logs -f kafka
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service

# Multiple services
docker-compose -f docker/docker-compose.yaml logs -f postgres redis kafka
```

### Structured Application Logs (GridTelemetry Service)

The GridTelemetry service produces structured JSON logs to Kafka for advanced filtering:

```bash
# Tail structured logs from GridTelemetry service
./e2e/run_tests.sh logs-follow

# Filter by log level
./e2e/run_tests.sh logs-follow --level=error
./e2e/run_tests.sh logs-follow --level=warn

# Filter by service component  
./e2e/run_tests.sh logs-follow --service=database
./e2e/run_tests.sh logs-follow --service=gridtelemetry

# Show recent logs (batch mode)
./e2e/run_tests.sh kafka-logs --lines=50
./e2e/run_tests.sh kafka-logs --level=error --service=gridtelemetry
```

**Structured Log Format:**
```json
{
  "timestamp": "2025-08-12T10:30:45.123Z",
  "level": "info",
  "msg": "sensors_processed",
  "component": "data_pipeline",
  "processed": 150,
  "stored": 148,
  "errors": 2
}
```

**Production vs Debug Log Levels:**
The service uses optimized log levels to reduce production noise while maintaining debugging capability:

**INFO Level (Production Monitoring):**
- `sensors_processed` - Business metrics (throughput, error counts)
- `spatial_query_executed` - Query performance and database operations
- Error conditions and significant events

**DEBUG Level (Development/Troubleshooting):**
- `service_running` - Heartbeat/health status messages  
- `processing_batch` - Batch processing start notifications
- `database_connected` - Database connection events
- `metrics_exported` - Prometheus metrics scraping
- `health_check` - Health check endpoint calls
- `cache_updated` - Cache maintenance operations

**Production Filtering Examples:**
```bash
# Production monitoring (business events only) - ~70% log volume reduction
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -E '"level":"(info|warn|error)"'

# Troubleshooting mode (full visibility)
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -E '"level":"(debug|info|warn|error)"'

# Error monitoring only
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -E '"level":"(error|warn)"'

# Business metrics monitoring (data pipeline health)
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep '"msg":"sensors_processed"'

# Filter out routine operational noise
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -v -E '"msg":"(service_running|processing_batch|health_check)"'
```

## 🔍 Developer Investigation Workflow

### 1. Start Environment & Check Health
```bash
./build.sh docker-up
docker-compose -f docker/docker-compose.yaml ps  # Verify all services healthy
```

### 2. Open Monitoring Dashboard
- Open http://localhost:3000 in browser
- View GridTelemetry Overview dashboard
- Monitor request rates, errors, and performance

### 3. Tail Logs in Terminal
```bash
# In a dedicated terminal window - shows ALL services
docker-compose -f docker/docker-compose.yaml logs -f
```

### 4. Investigate Issues
- **Performance Issues**: Check Grafana metrics → Prometheus queries
- **Application Errors**: Filter structured logs by level/service
- **Database Issues**: Use Adminer web interface or postgres logs
- **Message Queue Issues**: Check Kafka UI for topic health
- **Request Tracing**: Use Jaeger for distributed trace analysis

### 5. Debug Specific Components
```bash
# Deep dive into specific service logs
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service

# Check database queries and spatial operations  
docker-compose -f docker/docker-compose.yaml logs -f postgres

# Monitor message production/consumption
./e2e/run_tests.sh logs-follow --service=kafka
```

## 🧪 End-to-End Testing

### Run Complete E2E Test Suite

```bash
# Full E2E test suite (automatically manages environment)
./e2e/run_tests.sh run

# Verbose output for debugging test failures
./e2e/run_tests.sh run --verbose
```

### Run Specific Test Categories

```bash
./e2e/run_tests.sh lifecycle    # Sensor CRUD operations
./e2e/run_tests.sh spatial      # PostGIS spatial queries  
./e2e/run_tests.sh errors       # Error handling scenarios
```

### E2E Test Environment Management

```bash
./e2e/run_tests.sh setup        # Start services only (no tests)
./e2e/run_tests.sh cleanup      # Stop services only  
./e2e/run_tests.sh status       # Check service health
```

### Monitor Tests in Real-Time

```bash
# Terminal 1: Start environment and run tests
./e2e/run_tests.sh run --no-cleanup

# Terminal 2: Watch structured logs during testing  
./e2e/run_tests.sh logs-follow --service=gridtelemetry

# Browser: Monitor metrics during test execution
# http://localhost:3000 - Grafana dashboard
```

## 🏗️ Test Framework Details

### FakeSensor Framework

The E2E tests use a sophisticated **FakeSensor** framework for realistic sensor simulation:

#### Core Components
- **`FakeSensor`** - Main sensor simulation with lifecycle management
- **`FakeSensorState`** - Thread-safe state tracking and history
- **`FakeSensorClient`** - Unified HTTP/gRPC client interface
- **Test Utilities** - Data fuzzing and validation helpers

#### Key Features
✅ **Realistic Simulation** - Animal-based naming, realistic coordinates  
✅ **Dual Protocol Support** - HTTP REST and gRPC operations  
✅ **Thread-Safe Operations** - Concurrent sensor management  
✅ **Complete Audit Trail** - Update history for validation  
✅ **Comprehensive Logging** - Detailed test execution logs

### Test Suites

#### 1. Sensor Lifecycle Tests (`sensor_lifecycle_test.go`)
- **Self-Registration** - Sensors register via HTTP/gRPC
- **State Synchronization** - Local vs server consistency
- **Update Operations** - Name, location, metadata changes
- **Parallel Operations** - Concurrent multi-sensor behavior
- **Data Integrity** - End-to-end verification

#### 2. Spatial Query Tests (`spatial_queries_test.go`) 
- **Nearest Neighbor** - Distance-based sensor discovery
- **Bounding Box Queries** - Rectangle area searches
- **Radius Searches** - Circular area queries  
- **Polygon Queries** - Complex geometric shapes
- **Edge Cases** - Empty results and boundary conditions

#### 3. Error Scenario Tests (`error_scenarios_test.go`)
- **Input Validation** - Invalid coordinates, data, formats
- **Resource Not Found** - Missing sensor operations
- **Spatial Edge Cases** - Invalid geometric queries
- **Concurrency Conflicts** - Race condition handling
- **Service Degradation** - Network failure scenarios

## ⚙️ Configuration & Customization

### Environment Variables

```bash
# Service endpoints
export E2E_HTTP_URL="http://localhost:8000"
export E2E_GRPC_URL="localhost:9000"

# Test behavior
export E2E_TIMEOUT="120s"
export E2E_PARALLEL_SENSORS="5"
export E2E_VERBOSE="true"
```

### Docker Compose Customization

The environment automatically handles:
- **Health Checks** - Waits for all services to be ready
- **Volume Management** - Persistent data storage
- **Network Isolation** - Dedicated gridtelemetry network
- **Resource Limits** - Optimized for development

## 🐛 Troubleshooting

### Common Issues

**Services not starting:**
```bash
# Check service status
docker-compose -f docker/docker-compose.yaml ps

# View startup logs  
docker-compose -f docker/docker-compose.yaml logs postgres redis kafka

# Manual restart
./build.sh docker-down && ./build.sh docker-up
```

**GridTelemetry service connection failures:**
```bash
# Verify service is running
curl http://localhost:8000/health

# Check gRPC endpoint
grpc_health_probe -addr=localhost:9000
```

**Database connection issues:**
```bash
# Test PostgreSQL connection
docker exec -it gridtelemetry-postgres psql -U gridtelemetry -d gridtelemetry -c "SELECT PostGIS_Version();"

# View database logs
docker-compose -f docker/docker-compose.yaml logs -f postgres
```

**Kafka/logging problems:**
```bash
# Check Kafka health
./e2e/run_tests.sh kafka-logs --lines=5

# Verify topics exist
docker exec -it gridtelemetry-kafka kafka-topics --bootstrap-server localhost:9092 --list
```

### Advanced Debugging

```bash
# Enable verbose logging for all tests
./e2e/run_tests.sh run --verbose

# Debug individual test with Bazel
bazel test //e2e/tests:sensor_lifecycle_test --test_output=all --test_arg=-v

# Check resource usage
docker stats
```

### Performance Monitoring

```bash
# Monitor resource usage during development
docker-compose -f docker/docker-compose.yaml top

# Check database performance
docker exec -it gridtelemetry-postgres psql -U gridtelemetry -d gridtelemetry -c "SELECT * FROM pg_stat_activity;"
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
└── README.md                     # This guide

docker/
├── docker-compose.yaml           # Multi-service environment
├── grafana/                      # Monitoring dashboards
├── prometheus/                   # Metrics collection config
└── postgres/                     # Database initialization
```

---

**🎯 This development environment provides everything needed for productive GridTelemetry development: unified logging, comprehensive monitoring, and realistic testing capabilities.**