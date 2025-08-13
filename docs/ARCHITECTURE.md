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

**TODO: Audit and migrate all existing Go configuration loading:**
1. ✅ GridTelemetry service (already using kratos config)
2. 🔲 E2E test configuration (currently using environment variables directly)
3. 🔲 Database utility scripts (Go portions)
4. 🔲 Any other Go utilities that read configuration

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
- **Caching**: Redis
- **Message Queue**: Kafka (for logging/events)
- **Observability**: Prometheus, Grafana, Jaeger

### 3. Data Architecture

**Database**: PostgreSQL with PostGIS
- **Spatial Indexing**: GIST indexes for geographic queries
- **Schema**: Sensors, sensor_data, sensor_updates tables
- **Triggers**: Automatic timestamp and version management
- **Spatial Types**: GEOMETRY(POINT, 4326) for location data

**Caching Strategy**: Redis
- **Session Data**: User sessions and temporary data
- **Query Caching**: Spatial query result caching
- **Rate Limiting**: API rate limiting counters

### 4. Security Architecture

**Authentication & Authorization**:
- **API Keys**: Service-to-service authentication
- **JWT Tokens**: User authentication (when implemented)
- **Network Policies**: Kubernetes network segmentation
- **Secret Management**: Kubernetes secrets, no hardcoded credentials

**Data Protection**:
- **Encryption at Rest**: Database and Redis encryption
- **Encryption in Transit**: TLS for all network communication
- **Input Validation**: Comprehensive request validation
- **SQL Injection Prevention**: Parameterized queries only

### 5. Observability Architecture

**Metrics**: Prometheus
- **Service Metrics**: Request rate, latency, error rate
- **Business Metrics**: Sensor count, spatial query performance
- **Infrastructure Metrics**: Database, cache, message queue health

**Tracing**: Jaeger
- **Distributed Tracing**: Full request tracing across services
- **Performance Analysis**: Identify bottlenecks and latency issues
- **Error Analysis**: Detailed error context and stack traces

**Logging**: Structured JSON logging to Kafka
- **Log Levels**: DEBUG, INFO, WARN, ERROR
- **Log Aggregation**: Centralized logging with Kafka
- **Log Analysis**: Searchable logs for debugging and monitoring

### 6. Testing Architecture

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
│   ├── biz/               # Business logic layer
│   ├── data/              # Data access layer
│   ├── service/           # Service layer (gRPC/HTTP handlers)
│   └── conf/              # Configuration definitions
├── configs/               # Configuration files (YAML)
├── e2e/                   # End-to-end tests with FakeSensor
├── docker/                # Docker and docker-compose configuration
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

1. **Configuration Changes**: Update protobuf definitions in `internal/conf/`
2. **Code Generation**: `./build.sh generate` to update generated code
3. **Local Testing**: `./build.sh docker-up` for full local environment
4. **Validation**: `./build.sh build-all` for complete validation including E2E tests
5. **Documentation**: Update relevant documentation for architecture changes

---

This architecture document is living documentation that should be updated as the system evolves. All architectural decisions should align with these principles and be documented with rationale.