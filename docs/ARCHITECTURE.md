# GridTelemetry Architecture

## Overview

GridTelemetry is a secure, scalable microservice for GPS sensor management built with modern cloud-native technologies and Go-first principles.

## Core Architecture Principles

### 1. Configuration Management Strategy

**All Go code in the GridTelemetry repository MUST use `github.com/go-kratos/kratos/v2/config` for configuration loading.**

#### Rationale

After evaluating multiple configuration libraries including Uber's `go.uber.org/config`, we have standardized on the go-kratos config library for the following reasons:

**go-kratos/config Benefits:**
- **Framework Integration**: Seamless integration with our existing go-kratos microservice framework
- **Multiple Source Support**: File, environment variable, and external config center support
- **Configuration Watching**: Built-in capability to watch for configuration changes
- **Flexible Decoders**: Support for YAML, JSON, XML, and Protocol Buffer formats
- **Microservice-Oriented**: Designed specifically for cloud-native microservice architectures
- **Protocol Buffer First**: Aligns with our protobuf-first development philosophy

**Compared to Uber's go.uber.org/config:**
- Uber's solution is excellent and battle-tested, but requires additional Fx dependency injection framework
- go-kratos/config provides equivalent functionality with tighter kratos framework integration
- Both support multiple sources, priority systems, and type-safe configuration
- go-kratos is more aligned with our existing architecture decisions

#### Configuration Loading Standards

**For the GridTelemetry Service:**
```go
// Use kratos config with multiple sources
c := config.New(
    config.WithSource(
        file.NewSource("configs/config.yaml"),
        env.NewSource(""), // Load environment variables without prefix
    ),
)

// Scan into protobuf-generated config structs
var bc conf.Bootstrap
if err := c.Scan(&bc); err != nil {
    panic(err)
}
```

**For E2E Tests and Utilities:**
```go
// Standardize all Go configuration loading on kratos config
c := config.New(
    config.WithSource(
        file.NewSource("e2e-config.yaml"),
        env.NewSource("E2E_"),
    ),
)

// Use typed configuration structs
var e2eConfig E2EConfig
if err := c.Scan(&e2eConfig); err != nil {
    return err
}
```

#### Migration Requirements

**Configuration Migration Status (Audit Complete):**
1. ✅ GridTelemetry service (already using kratos config with file + env sources)
2. ✅ E2E test configuration (uses structured config with environment fallbacks via LoadE2EConfig)
3. ✅ Database utility scripts (No Go-based database utilities found - only shell scripts)
4. ✅ Other Go utilities (tools/tools.go is dependency-only, no config needed)

**Migration Complete**: All Go components are using appropriate configuration patterns:
- Main service uses go-kratos/config with YAML files + environment variables
- E2E tests use structured config with environment-aware defaults
- No additional Go utilities requiring configuration migration were found

**Configuration Sources Priority (High to Low):**
1. Environment variables (highest priority)
2. Configuration files (YAML/JSON)
3. Default values in code (lowest priority)

#### Future Considerations

If go-kratos/config proves insufficient for advanced use cases, we may consider:
- `go.uber.org/config` for more complex configuration scenarios
- External configuration management systems (Consul, etcd)
- GitOps-based configuration with Kubernetes ConfigMaps

### 2. Service Architecture

**Framework**: go-kratos microservice framework
- **Protocol Buffer First**: All APIs defined in protobuf
- **Dual Protocol**: HTTP REST and gRPC interfaces
- **Middleware**: Recovery, tracing, metrics, authentication
- **Clean Architecture**: Separation of concerns with biz/data/service layers

**Technology Stack:**
- **Language**: Go 1.21+
- **Framework**: go-kratos/kratos v2
- **Build System**: Bazel with Gazelle
- **Database**: PostgreSQL with PostGIS spatial extension
- **Message Queue**: Kafka (for structured logging and event streaming)
- **Kafka Client**: segmentio/kafka-go (pure Go, context-aware)
- **Observability**: Prometheus, Grafana, Jaeger

### 3. Data Architecture

**Database**: PostgreSQL with PostGIS
- **Spatial Indexing**: GIST indexes for geographic queries
- **Schema**: Sensors, sensor_data, sensor_updates tables
- **Triggers**: Automatic timestamp and version management
- **Spatial Types**: GEOMETRY(POINT, 4326) for location data


### 4. Security Architecture

**Authentication & Authorization**:
- **API Keys**: Service-to-service authentication
- **JWT Tokens**: User authentication (when implemented)
- **Network Policies**: Kubernetes network segmentation
- **Secret Management**: Kubernetes secrets, no hardcoded credentials

**Data Protection**:
- **Encryption at Rest**: Database encryption
- **Encryption in Transit**: TLS for all network communication
- **Input Validation**: Comprehensive request validation
- **SQL Injection Prevention**: Parameterized queries only

### 5. Observability Architecture

**Metrics**: Prometheus
- **Service Metrics**: Request rate, latency, error rate (RED method)
- **Database Metrics**: Query performance, connection pool health
- **Business Metrics**: Sensor count, spatial query performance
- **Kafka Producer Metrics**: Message rate, bytes sent, latency, errors
- **System Metrics**: Goroutines, memory usage, service health

**Tracing**: Jaeger
- **Distributed Tracing**: Full request tracing across services
- **Performance Analysis**: Identify bottlenecks and latency issues
- **Error Analysis**: Detailed error context and stack traces

**Logging**: Structured JSON logging with Kafka integration
- **Architecture**: Multi-output logging via custom zapcore implementations
- **Outputs**:
  - **stdout**: Development and fallback logging
  - **Kafka**: Production structured log aggregation (topic: `gridtelemetry-logs`)
  - **file**: Optional file-based logging
- **Log Levels**: DEBUG, INFO, WARN, ERROR with optimized production filtering
- **Kafka Integration**:
  - **Client**: segmentio/kafka-go (pure Go, high-performance)
  - **Compression**: Gzip compression for log efficiency
  - **Async Mode**: Non-blocking async logging to prevent service delays
  - **Error Handling**: Graceful degradation to stdout if Kafka unavailable
  - **Metrics**: Full instrumentation of Kafka producer operations
- **Log Structure**: JSON format with contextual fields for searchability
- **Production Optimization**: ~70% log volume reduction through level filtering

**Kafka Producer Observability**:
- `gridtelemetry_service_kafka_producer_messages_total`: Messages sent by topic/status
- `gridtelemetry_service_kafka_producer_bytes_total`: Bytes transmitted by topic
- `gridtelemetry_service_kafka_producer_latency_seconds`: Producer latency distribution
- `gridtelemetry_service_kafka_producer_errors_total`: Error count by topic/type

### 6. Logging Architecture

**Design Philosophy**: Structured logging with multiple outputs and comprehensive observability

**Logger Implementation**:
- **Framework**: Uber Zap with custom zapcore implementations
- **Interface**: Standard io.Writer interface for Kafka integration
- **Thread Safety**: Concurrent-safe operations with proper mutex protection
- **Configuration**: YAML-based output configuration with environment override

**Kafka Writer Architecture**:
```go
type KafkaWriter struct {
    writer      *kafka.Writer     // segmentio/kafka-go writer
    config      KafkaWriterConfig // Configuration
    ctx         context.Context   // Cancellation context
    metrics     KafkaMetrics     // Prometheus metrics integration
    errorLogger func(error)      // Error callback for fallback
}
```

**Output Configuration**:
```yaml
telemetry:
  logging:
    level: info
    format: json
    outputs:
      - type: stdout               # Always available fallback
      - type: kafka
        brokers: ["kafka:9092"]   # Kafka cluster endpoints
        topic: gridtelemetry-logs  # Log aggregation topic
        async: true               # Non-blocking async mode
        compression: gzip         # Log compression for efficiency
```

**Metrics Integration**:
- Logger creates metrics-aware Kafka writers during initialization
- All Kafka operations (messages, bytes, latency, errors) are instrumented
- Metrics exposed via standard Prometheus `/metrics` endpoint
- Dashboard visualization in Grafana for real-time monitoring

**Error Handling & Resilience**:
- Automatic fallback to stdout if Kafka is unavailable
- Graceful error reporting without breaking service operation
- Configurable retry logic with exponential backoff
- Connection pooling and management via kafka-go client

### 7. Testing Architecture

**Testing Philosophy**: No mocks in E2E tests
- **Unit Tests**: Isolated component testing with mocks where appropriate
- **Integration Tests**: Real database and external service integration
- **E2E Tests**: FakeSensor test doubles against real service
- **Load Tests**: Performance and scalability validation

**Test Doubles Strategy**:
- **FakeSensor**: Complete sensor implementations for E2E testing
- **Real Service**: E2E tests always run against production service code
- **Clean State**: Database reset for every E2E test run

### 7. Deployment Architecture

**Containerization**: Docker
- **Multi-stage Builds**: Optimized container images
- **Non-root User**: Security-hardened containers
- **Health Checks**: Container and service health monitoring

**Orchestration**: Kubernetes
- **Deployments**: Rolling updates with zero-downtime
- **Services**: Load balancing and service discovery
- **ConfigMaps**: Environment-specific configuration
- **Secrets**: Secure credential management
- **HPA**: Horizontal pod autoscaling based on metrics

**CI/CD**: GitHub Actions (when implemented)
- **Build Pipeline**: Bazel build, test, and container creation
- **Security Scanning**: Vulnerability and secret scanning
- **Deployment**: Automated deployment to staging and production

## Directory Structure

```
gridtelemetry/
├── api/v1/proto/          # Protocol buffer definitions
├── cmd/gridtelemetry-service/ # Main service entry point
├── internal/
│   ├── common/
│   │   ├── logger/        # Multi-output logging with Kafka integration
│   │   │   ├── logger.go     # Main logger with custom zapcore
│   │   │   └── kafka_writer.go # Kafka writer implementing io.Writer
│   │   ├── metrics/       # Prometheus metrics including Kafka producer
│   │   └── middleware/    # HTTP/gRPC middleware with metrics
│   ├── services/gridtelemetry/
│   │   ├── controllers/   # Business logic layer
│   │   ├── gateways/      # Data access layer
│   │   ├── handlers/      # Service layer (gRPC/HTTP handlers)
│   │   └── config/        # Configuration files and definitions
│   └── testutil/          # Test utilities and fakes
├── configs/               # Configuration files (YAML)
├── e2e/                   # End-to-end tests with FakeSensor
├── docker/                # Docker and docker-compose configuration
│   ├── grafana/dashboards/ # Kafka producer metrics dashboards
│   └── prometheus/        # Updated metrics scraping config
├── k8s/                   # Kubernetes deployment manifests
├── docs/                  # Documentation (including this file)
├── scripts/               # Build, deployment, and utility scripts
└── build.sh               # Developer-friendly build script
```

## Configuration File Standards

**File Format**: YAML (primary), JSON (secondary)
**Environment Variables**: Uppercase with service prefix
**Secrets**: Never in configuration files, always via environment variables or Kubernetes secrets
**Validation**: All configuration validated at startup with clear error messages

## Development Workflow

1. **Configuration Changes**: Update YAML configurations in `internal/services/gridtelemetry/config/`
2. **Code Generation**: `./build.sh generate` to update generated code
3. **Local Testing**: `./build.sh docker-up` for full local environment with Kafka
4. **Log Monitoring**:
   - View structured logs: `docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service`
   - Monitor Kafka metrics: http://localhost:3000 (Grafana dashboard)
   - Check metrics endpoint: http://localhost:8000/metrics (search for `kafka_producer`)
5. **Validation**: `./build.sh build-all` for complete validation including E2E tests
6. **Documentation**: Update relevant documentation for architecture changes

## Kafka Logging Configuration

**Development Environment**:
```yaml
telemetry:
  logging:
    level: debug
    format: json
    outputs:
      - type: stdout    # For docker logs
      - type: kafka
        brokers: ["kafka:9092"]
        topic: gridtelemetry-logs
        async: true
        compression: gzip
```

**Production Environment** (via environment variables):
```bash
TELEMETRY_LOGGING_LEVEL=info
TELEMETRY_LOGGING_OUTPUTS_1_BROKERS=kafka-cluster:9092,kafka-cluster:9093
TELEMETRY_LOGGING_OUTPUTS_1_TOPIC=gridtelemetry-prod-logs
```

**Monitoring Kafka Integration**:
- **Grafana Dashboards**: Monitor producer metrics in real-time
- **Prometheus Queries**: Direct access to Kafka producer metrics
- **Log Analysis**: Structured logs in Kafka topic for centralized analysis
- **Error Monitoring**: Automatic fallback with error rate tracking

---

This architecture document is living documentation that should be updated as the system evolves. All architectural decisions should align with these principles and be documented with rationale.
