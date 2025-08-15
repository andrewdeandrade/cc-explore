# GridTelemetry Local Development Environment

This guide helps developers set up and work with the complete GridTelemetry development environment, including comprehensive monitoring, logging, and debugging capabilities.

## 🚀 Quick Start

### **⚡ Enhanced Development Workflow (Recommended)**

```bash
# 1. Start services once with credential display and auto-fix
./build.sh docker-up
# ✅ Shows all service URLs with actual passwords
# ✅ Auto-fixes Grafana login issues
# ✅ Provides clickable dashboard links
# ✅ Ready-to-copy database connection strings

# 2. Fast iterative testing (10x faster - no Docker operations)
./e2e/run_tests.sh test-only          # Quick test run (~10 seconds)
./e2e/run_tests.sh test-only --verbose # Debug with detailed output
# Edit code, re-run test-only as needed - services stay running
```

### Start the Complete Environment (Traditional)

```bash
# From project root - starts all services in the background
./build.sh docker-up
```

**Services Started with Enhanced Credentials:**
- **🔗 GridTelemetry API**:
  - HTTP: http://localhost:8000 (health, metrics endpoints)
  - gRPC: localhost:9000 *[Real service implementation]*
- **📊 Grafana**: http://localhost:3000 (admin/[password shown] with direct dashboard links)
- **🗄️ PostgreSQL + PostGIS**: localhost:5432 (connection string provided)
- **🗃️ Adminer**: Pre-filled database connection URL
- **📈 Prometheus**: Targets and service discovery links
- **🔍 Jaeger**: Distributed tracing interface
- **🔄 Kafka UI**: Message queue management
- **📊 Node Exporter**: Host system metrics (CPU, memory, disk)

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
**Login:** admin / [password shown in docker-up output]
> ✅ **Auto-Fix**: Login issues are automatically resolved during startup

**Direct Dashboard Access:**
- **📈 Overview Dashboard**: Direct link provided in docker-up output
- **🔍 Comprehensive Dashboard**: Full-stack monitoring with host metrics

**Unified Monitoring:**
- GridTelemetry service metrics (requests, latency, errors) - http://localhost:8000/metrics
- Host system metrics (CPU, memory, disk) - http://localhost:9100/metrics
- PostgreSQL database metrics
- Kafka message throughput
- System resource utilization with percentile filtering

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

### Structured Application Logs (Real GridTelemetry Service)

The real GridTelemetry service (not a mock) produces structured JSON logs to Kafka for advanced filtering:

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
  "level": "debug",
  "msg": "service_running",
  "component": "gridtelemetry"
}
```

**Production vs Debug Log Levels:**
The service uses optimized log levels to reduce production noise while maintaining debugging capability:

**INFO Level (Production Monitoring):**
- `sensors_processed` - Business metrics (throughput, error counts) *[Generated when sensors exist]*
- `spatial_query_executed` - Query performance and database operations *[Generated when queries occur]*
- Error conditions and significant events

**DEBUG Level (Development/Troubleshooting):**
- `service_running` - Heartbeat/health status messages
- `database_connected` - Database connection events
- `metrics_exported` - Prometheus metrics scraping
- `health_check` - Health check endpoint calls
- `cache_updated` - Cache maintenance operations

**Note**: In a clean E2E environment with no sensors, business-level logs like `sensors_processed` and `spatial_query_executed` won't appear until sensors are registered and operations occur.

**Production Filtering Examples:**
```bash
# Production monitoring (business events only) - ~70% log volume reduction
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -E '"level":"(info|warn|error)"'

# Troubleshooting mode (full visibility)
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -E '"level":"(debug|info|warn|error)"'

# Error monitoring only
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -E '"level":"(error|warn)"'

# Business metrics monitoring (data pipeline health - only when sensors exist)
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep '"msg":"sensors_processed"'

# Filter out routine operational noise
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service | grep -v -E '"msg":"(service_running|health_check)"'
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

## 🗄️ Database Management

### Clean E2E Testing Environment

The database starts completely clean with no sample data to ensure reliable E2E testing:

```bash
# Check database status
./scripts/db-utils.sh status

# Clean database for E2E tests (removes all sensors)
./scripts/db-utils.sh cleanup-e2e

# Create sample data for development (50 sensors)
./scripts/db-utils.sh create-sample-data

# Reset to development state (clean + sample data)
./scripts/db-utils.sh reset-dev
```

**Available Database Operations:**
- `cleanup-e2e` - Clean database for E2E test runs
- `create-sample-data` - Create 50 sample sensors for development
- `count-sensors` - Show current sensor count
- `status` - Show database status
- `reset-dev` - Clean database and add sample data
- `psql` - Connect to database with psql

### Three Environment Modes

1. **Clean Development** - Services running with clean database
   ```bash
   ./build.sh docker-up
   # Database is clean, no sensors
   ```

2. **Development with Sample Data** - Services with 50 sample sensors
   ```bash
   ./build.sh docker-up
   ./scripts/db-utils.sh create-sample-data
   # Database has 50 sample sensors for development
   ```

3. **E2E Testing** - Real service with robust fake sensors as test doubles
   ```bash
   ./build.sh docker-up
   ./scripts/db-utils.sh cleanup-e2e  # Ensures clean state
   # E2E tests use FakeSensor implementations against real GridTelemetry service
   ```

4. **Simulation Testing** - Real service with fake sensor "world" simulation
   ```bash
   ./build.sh docker-up
   ./scripts/db-utils.sh cleanup-e2e  # Clean start
   # Simulation runs multiple FakeSensor instances sending periodic updates
   ```

## 🏗️ Testing Philosophy

### No Mocks in E2E/Simulation Testing

GridTelemetry uses a **robust fake** approach for comprehensive testing:

- **Real GridTelemetry Service**: E2E and simulation tests always run against the actual service implementation
- **FakeSensor Test Doubles**: Complete sensor implementations that behave like real sensors
- **No Service Mocks**: The GridTelemetry service itself is never mocked in E2E/simulation tests
- **Clean Database State**: Each test run starts with a clean database to ensure reliability

### Testing Levels

1. **Unit Tests** - Test individual components in isolation (may use mocks/stubs)
2. **Integration Tests** - Test component interactions (real database, real services)
3. **E2E Tests** - Complete workflows using FakeSensor test doubles against real service
4. **Simulation Tests** - Long-running "world" simulation with multiple FakeSensors sending data

## 🧪 End-to-End Testing

### **⚡ Fast Development Testing (Recommended)**

```bash
# Prerequisites: Services already running from ./build.sh docker-up
./e2e/run_tests.sh test-only          # Quick test run (~10 seconds)
./e2e/run_tests.sh test-only --verbose # Debug with detailed output

# Benefits:
# ✅ 10x faster than full E2E (no Docker startup/cleanup)
# ✅ Perfect for iterative development
# ✅ Health check validation before tests
# ✅ Keeps services running between test runs
```

### Run Complete E2E Test Suite (Traditional)

```bash
# Full E2E test suite (automatically manages environment ~60+ seconds)
./e2e/run_tests.sh run

# Verbose output for debugging test failures
./e2e/run_tests.sh run --verbose

# Advanced options
./e2e/run_tests.sh run --no-setup    # Skip setup (services running)
./e2e/run_tests.sh run --no-cleanup  # Keep services running after
```

### Run Specific Test Categories

```bash
# With automatic environment management
./e2e/run_tests.sh lifecycle    # Sensor CRUD operations
./e2e/run_tests.sh spatial      # PostGIS spatial queries
./e2e/run_tests.sh errors       # Error handling scenarios

# Fast versions (services already running)
./e2e/run_tests.sh lifecycle --no-setup --no-cleanup
./e2e/run_tests.sh spatial --no-setup --no-cleanup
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

### Robust FakeSensor Framework (Test Doubles)

E2E and simulation testing use sophisticated **FakeSensor** implementations as test doubles - these are complete, realistic sensor implementations that communicate with the real GridTelemetry service:

#### Core Components
- **`e2e/common/fake_sensor_client`** - Complete sensor simulation framework including:
  - **`FakeSensor`** - Main sensor simulation with lifecycle management
  - **`FakeSensorState`** - Thread-safe state tracking and history
  - **`FakeSensorClient`** - Unified HTTP/gRPC client interface
  - **`TenancyAwareFakeSensorClient`** - Tenancy-enabled client wrapper
- **`e2e/common/config`** - Configuration management for test environments
- **Test Utilities** - Data fuzzing and validation helpers

#### Key Features
✅ **Complete Implementation** - Not mocks, but full sensor implementations
✅ **Realistic Simulation** - Animal-based naming, realistic coordinates
✅ **Dual Protocol Support** - HTTP REST and gRPC operations
✅ **Thread-Safe Operations** - Concurrent sensor management
✅ **Complete Audit Trail** - Update history for validation
✅ **Comprehensive Logging** - Detailed test execution logs
✅ **Real Service Integration** - Tests against actual GridTelemetry service

### Test Suites

Each test suite is now organized into its own package with dedicated README documentation:

#### 1. [Sensor Lifecycle Tests (gRPC)](sensor_lifecycle_grpc/README.md)
- **Self-Registration** - Sensors register via gRPC
- **State Synchronization** - Local vs server consistency
- **Update Operations** - Name, location, metadata changes
- **Parallel Operations** - Concurrent multi-sensor behavior
- **Protocol-Specific Testing** - gRPC tag handling and behavior

#### 2. [Sensor Lifecycle Tests (HTTP)](sensor_lifecycle_http/README.md)
- **Self-Registration** - Sensors register via HTTP REST API
- **Complete CRUD Operations** - Create, Read, Update, Delete
- **Tag Management** - Sensor categorization and organization
- **Update History** - Audit trail functionality
- **Multi-Client Testing** - Concurrent external application usage

#### 3. [Spatial Query Tests](spatial_queries/README.md)
- **Nearest Neighbor** - Distance-based sensor discovery
- **Bounding Box Queries** - Rectangle area searches
- **Radius Searches** - Circular area queries
- **Polygon Queries** - Complex geometric shapes
- **Edge Cases** - Empty results and boundary conditions

#### 4. [Error Scenario Tests](error_scenarios/README.md)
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
├── common/                       # Shared test infrastructure
│   ├── setup.go                 # Common test setup and teardown
│   ├── config/                  # Configuration management
│   │   ├── config.go            # Environment and endpoint configuration
│   │   └── BUILD.bazel
│   ├── fake_sensor_client/      # FakeSensor framework
│   │   ├── client.go            # HTTP/gRPC client wrapper
│   │   ├── fake_sensor.go       # Main sensor simulation
│   │   ├── state.go             # Thread-safe state management
│   │   ├── tenancy_client.go    # Tenancy-aware client wrapper
│   │   └── BUILD.bazel
│   └── BUILD.bazel
├── sensor_lifecycle_grpc/        # gRPC protocol tests
│   ├── sensor_lifecycle_grpc_test.go
│   ├── README.md
│   └── BUILD.bazel
├── sensor_lifecycle_http/        # HTTP REST API tests
│   ├── sensor_lifecycle_http_test.go
│   ├── README.md
│   └── BUILD.bazel
├── spatial_queries/              # Geographic search tests
│   ├── spatial_queries_test.go
│   ├── README.md
│   └── BUILD.bazel
├── error_scenarios/              # Error handling tests
│   ├── error_scenarios_test.go
│   ├── README.md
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
