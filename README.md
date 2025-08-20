# GridTelemetry

A secure, scalable multi-service architecture for GPS sensor management built with modern cloud-native technologies.

## =� Quick Start

### New Developer Setup

**🚀 Automated Setup (Recommended)**: One-command setup for all dependencies:

```bash
# Clone repository
git clone <repository-url>
cd gridtelemetry

# Run automated setup (installs all dependencies)
./scripts/setup-dev-environment.sh

# Verify installation
./build.sh test
```

**📋 Manual Setup**: Use our Claude Code setup prompt for personalized guidance:

 **[Developer Setup Guide](docs/DEVELOPER_SETUP.md)** - Step-by-step manual setup instructions

**🏥 Health Check**: Verify your development environment:

```bash
./build.sh doctor  # Check all dependencies and project health
```

### Already Have Dependencies?

```bash
# Clone and setup
git clone <repository-url>
cd gridtelemetry

# Generate BUILD files and setup dependencies
./build.sh generate
./build.sh deps

# Build and test
./build.sh build
./build.sh test

# Start local development environment
./build.sh docker-up
```

## <� Architecture

**Microservice Architecture** with spatial data management:

- **Go Service**: go-kratos framework with gRPC interface
- **PostgreSQL + PostGIS**: Spatial queries with R-tree indexing
- **Envoy Proxy**: HTTP REST/gRPC translation
- **Bazel Build System**: Hermetic, reproducible builds
- **Docker**: Containerized development and deployment
- **Kubernetes**: Cloud-native deployment on GKE

📋 **[Complete Architecture Documentation](docs/ARCHITECTURE.md)** - Detailed technical architecture, configuration standards, and development principles

### Key Features

 **Spatial Queries** - Bounding box, radius, and polygon searches
 **UUIDv7 Sensors** - Animal-based naming with fuzzing support
 **Comprehensive Testing** - Table-driven tests with enum-based error types
 **Three-Tier Error Handling** - Generic, Validation, and Business errors
 **Full Observability** - Prometheus, Grafana, Jaeger tracing
 **Production Ready** - Security scanning, linting, comprehensive validation

## =� Development

### Build System

This project uses **Bazel** with a developer-friendly wrapper script:

```bash
./build.sh help              # Show all commands
./build.sh build             # Build service binary
./build.sh test              # Run all tests
./build.sh lint              # Run linting tools
./build.sh docker-build      # Build Docker image
./build.sh docker-up         # Start services with credentials display
./build.sh docker-down       # Stop all services
./build.sh validate          # Full project validation
./build.sh build-all         # Complete build validation with E2E tests
./build.sh quick-check       # Fast validation (no E2E tests)
./build.sh progress-report   # Generate development progress report
./build.sh generate-creds    # Generate secure credentials for .env file
```

**Why use `build.sh` instead of direct Bazel?**
- **Intuitive commands**: `./build.sh test` vs `bazel test //... --test_output=all`
- **Workflow automation**: `validate` combines multiple steps
- **Cross-platform**: Handles OS differences and provides consistent output
- **Tool integration**: Cleanly manages Docker, deployment, and non-Bazel operations

**Installation**: See `INSTALL_BAZEL.md` for Bazel setup instructions.

#### Advanced Bazel Usage

For power users who prefer direct Bazel commands:

```bash
# Convenient aliases (same as build.sh commands)
bazel build //:build                # Build the service
bazel test //:test --test_output=all # Run all tests
bazel build //:docker-image         # Build Docker image

# Full target paths
bazel build //cmd/gridtelemetry-service:gridtelemetry-service
bazel test //... --test_output=all
bazel build //cmd/gridtelemetry-service:gridtelemetry-service-image

# Code generation
bazel run //:gazelle                # Generate BUILD files
bazel run //:gazelle-update-repos   # Update Go dependencies

# Utilities
bazel query //...                   # Query available targets
bazel clean --expunge               # Clean all artifacts
```

**Note**: The convenient aliases provide the same core functionality as `build.sh` but without the workflow orchestration, error handling, and tool integrations.

### Enhanced Development Workflow

#### **🚀 Quick Start Development**
```bash
# 1. Start complete development environment with credentials
./build.sh docker-up
# ✅ Shows all service URLs with embedded passwords
# ✅ Auto-fixes Grafana login issues
# ✅ Displays direct dashboard links
# ✅ Ready-to-copy database connection strings

# 2. Fast iterative testing (10x faster than full E2E)
./e2e/run_tests.sh test-only          # Quick test run
./e2e/run_tests.sh test-only --verbose # Debug failures
```

#### **📊 Instant Access to All Services**
After `./build.sh docker-up`, you get clickable URLs with credentials:

- **🔗 API**: http://localhost:8000/health, http://localhost:8000/metrics
- **📊 Grafana**: http://localhost:3000 (admin/[password] - auto-login ready)
  - 📈 Overview Dashboard: Direct link provided
  - 🔍 Comprehensive Dashboard: Direct link provided
- **🗄️ PostgreSQL**: Connection string ready for copy-paste
- **🗃️ Adminer**: Pre-filled database connection URL
- **📈 Prometheus**: Targets and service discovery links
- **🔍 Jaeger**: Distributed tracing interface

#### **⚡ Fast Development Cycle**
```bash
# Traditional approach (slow):
./e2e/run_tests.sh run              # ~60+ seconds (Docker startup + tests + cleanup)

# Enhanced approach (fast):
./build.sh docker-up               # Once: Start services with credentials
./e2e/run_tests.sh test-only       # ~10 seconds: Tests only, no Docker operations
# Edit code, re-run test-only as needed - services stay running
```

#### **📋 Complete Validation Workflow**
1. **Environment Setup**: Use `docs/DEVELOPER_SETUP.md`
2. **Secure Credentials**: `./build.sh generate-creds --create-env` (production)
3. **Build and Test**: `./build.sh build-all` (complete validation)
4. **Local Services**: `./build.sh docker-up` (enhanced credential display)
5. **Fast Testing**: `./e2e/run_tests.sh test-only` (rapid iteration)
6. **Make Changes**: Follow `CLAUDE.md` guidelines
7. **Quick Check**: `./build.sh quick-check` (fast feedback)
8. **Full Validation**: `./build.sh build-all` (before committing)
9. **Track Progress**: `./build.sh progress-report` (daily summaries)

### **📊 Comprehensive Observability Stack**

GridTelemetry includes a complete observability stack with metrics, logging, and tracing:

#### **Application Metrics**
- **Service Metrics**: http://localhost:8000/metrics (RED method - Rate, Errors, Duration)
- **Host Metrics**: http://localhost:9100/metrics (CPU, memory, disk, network via Node Exporter)
- **Business Metrics**: Active sensors, database operations, spatial queries
- **System Health**: Memory usage, goroutines, service health status

#### **Monitoring Dashboards**
- **📊 Grafana**: Auto-login with direct dashboard links
  - **Overview Dashboard**: Service health, request rates, response times
  - **Comprehensive Dashboard**: Full-stack monitoring including host metrics
- **📈 Prometheus**: Raw metrics, custom queries, and alerting rules
- **🔍 Jaeger**: Distributed tracing for request flow analysis

#### **Structured Logging**
```bash
# Centralized log aggregation via Kafka
./e2e/run_tests.sh logs-follow
./e2e/run_tests.sh kafka-logs --level=error --lines=50

# Service-specific logs with filtering
docker-compose -f docker/docker-compose.yaml logs -f gridtelemetry-service
```

#### **Auto-Configuration Features**
- ✅ **Password Auto-Fix**: Grafana login issues resolved automatically
- ✅ **SSL Certificate Generation**: Dev certificates created on first run
- ✅ **Health Checks**: Service connectivity verified before tests
- ✅ **Credential Display**: All passwords shown in terminal output

## 🏢 Multi-Tenancy E2E Testing System

GridTelemetry includes a comprehensive multi-tenancy system that provides **complete data isolation** between E2E test runs, eliminating test interference and flakiness.

### **🚀 Quick Migration**

Update your existing tests with one line change for complete data isolation:

```go
// Before: Tests could see data from other test runs
client, err := endpoints.NewFakeSensorClientForTest(logger)

// After: Complete data isolation per test run
client, err := endpoints.NewTenancyAwareFakeSensorClientForTest(t, logger)
```

### **✅ Benefits**
- **Zero Test Interference**: Each test runs in complete isolation
- **Enhanced Debugging**: Automatic tenancy context in all logs
- **Parallel Execution**: Tests can run safely in parallel
- **Transparent Integration**: No changes to existing test logic needed

### **🛠️ How It Works**
- **🔑 Unique Tenancy IDs**: Each test gets cryptographically unique tenant ID
- **📡 W3C Baggage Propagation**: Standard context flow across HTTP/gRPC
- **🛡️ PostgreSQL RLS**: Database-level row security for mandatory isolation
- **📊 Enhanced Monitoring**: Built-in tenancy classification for metrics/logs

### **📚 Complete Documentation**
| Guide | Purpose |
|-------|---------|
| **[🚀 Quick Start](docs/TENANCY_README.md)** | Get started in 5 minutes |
| **[📋 Migration Guide](docs/TENANCY_MIGRATION_GUIDE.md)** | Step-by-step test updates |
| **[🔧 Technical Design](docs/TENANCY_TECHNICAL_DESIGN.md)** | Implementation deep-dive |
| **[📖 API Reference](docs/TENANCY_API_REFERENCE.md)** | Complete API docs |
| **[🐛 Troubleshooting](docs/TENANCY_TROUBLESHOOTING.md)** | Common issues & solutions |

**Problem Solved**: Before tenancy, `TestSpatialQueries` expected 0 sensors but found 10 from previous test runs. After tenancy, each test operates in complete isolation with guaranteed 0 initial state.

## =3 Local Development

### Security Configuration

**For development with default credentials:**
```bash
./build.sh docker-up  # Uses default passwords (gridtelemetry/admin)
```

**For production or secure development:**
```bash
# Generate secure random credentials
./build.sh generate-creds --create-env

# Start services with secure credentials
./build.sh docker-up
```

**Security Features:**
- Environment variable-based configuration
- Cryptographically secure password generation
- No hardcoded credentials in version control
- Environment-aware SSL/TLS configuration for PostgreSQL

**SSL Configuration:**
- **Development**: Self-signed certificates (automatically generated)
- **Production**: Use certificates from trusted Certificate Authority
- **All environments**: SSL connections required by default for security

```bash
# SSL certificates are generated automatically for development
./build.sh docker-up  # Generates SSL certs if needed

# For production, provide your own certificates in docker/postgres/ssl/
# - ca-cert.pem (Certificate Authority)
# - server-cert.pem (PostgreSQL server certificate)
# - server-key.pem (PostgreSQL server private key)
```
- Automatic .env file protection (600 permissions)

### Docker Compose Services

```bash
# Start all services
./build.sh docker-up

# Services available:
# - PostgreSQL + PostGIS: localhost:5432
# - GridTelemetry Service: localhost:9000 (gRPC), localhost:8000 (HTTP via Envoy)
# - Prometheus: localhost:9090
# - Grafana: localhost:3000
# - Jaeger: localhost:16686
# - Adminer (DB UI): localhost:8080

# Stop services
./build.sh docker-down
```

### Database

PostgreSQL with PostGIS spatial extension:

- **Spatial Indexing**: GIST indexes for fast geographic queries
- **Sample Data**: 50 test sensors with random locations
- **Triggers**: Automatic coordinate sync and timestamp updates
- **Views**: Pre-built queries for common operations

## >� Testing

### Test Strategy

- **Table-Driven Tests**: Comprehensive coverage with DRY principles
- **Fuzzing Functions**: Generate test data with animal-based sensor names
- **Enum-Based Errors**: Precise error testing without random failures
- **Mock Repository**: Testify framework for isolated unit tests

```bash
./build.sh test              # All tests
./build.sh test-unit         # Unit tests only
./build.sh test-integration  # Integration tests
./build.sh coverage          # Generate coverage report
```

## =� API

### gRPC Services

- **SensorService**: Full CRUD operations with spatial queries
- **HealthService**: Service health monitoring with streaming

### Spatial Query Types

```protobuf
// Bounding box search
SearchSensors(BoundingBox{southwest, northeast})

// Radius search
SearchSensors(RadiusSearch{center, radius_meters})

// Polygon search
SearchSensors(PolygonSearch{vertices[]})
```

### Error Handling

Three-tier error system:

- **Generic Errors**: System-level (timeouts, rate limits)
- **Validation Errors**: Input validation (invalid coordinates, formats)
- **Business Errors**: Domain logic (sensor not found, permission denied)

## =' Tools & Dependencies

### Automated Installation

The `./scripts/setup-dev-environment.sh` script automatically installs all required dependencies:

**Supported Platforms:**
- **Debian/Ubuntu**: apt-get based installation
- **RHEL/CentOS/Fedora**: yum/dnf based installation
- **macOS**: Homebrew based installation

**What it installs:**
- System build tools (curl, wget, gnupg, build-essential)
- Docker and Docker Compose
- Go 1.24.6 (latest stable)
- Bazel (via Bazelisk for automatic version management)
- All project-specific Go tools

### Required Tools

- **Bazel 6.0+** - Build system
- **Go 1.21+** - Programming language
- **Docker & Compose** - Containerization
- **PostgreSQL client** - Database access

### Development Tools

- **golangci-lint** - Go code linting
- **gitleaks** - Secret detection
- **shellcheck** - Shell script linting
- **protoc** - Protocol buffer compiler

## =� Deployment

### Kubernetes (GKE)

Production deployment on Google Kubernetes Engine:

```bash
# Build and deploy (coming soon)
./build.sh k8s-deploy
```

### Docker

```bash
# Build production image
./build.sh docker-build

# Run standalone
docker run -p 8000:8000 -p 9000:9000 gridtelemetry:latest
```

## =� Documentation

- **[Developer Setup](docs/DEVELOPER_SETUP.md)** - Environment setup with Claude Code
- **[Bazel Installation](INSTALL_BAZEL.md)** - Build system setup
- **[Development Guidelines](CLAUDE.md)** - Code standards and workflow
- **[Architecture](docs/ARCHITECTURE.md)** - System design and components _(coming soon)_
- **[E2E Testing Environment](e2e/README.md)** - Complete development environment guide
- **[Progress Reports](progress/)** - Daily development sprint summaries

### Progress Tracking

Track and document development progress with comprehensive daily reports:

```bash
# Generate progress report prompt for Claude analysis
./build.sh progress-report --since [LAST_COMMIT_HASH]

# Example: Continue from yesterday's endpoint
./build.sh progress-report --since 531fe1a
```

**Progress reports include:**
- Detailed productivity metrics and code statistics
- Strategic analysis of technical accomplishments
- Architecture decisions and problem-solving insights
- Future planning and technical debt assessment
- Professional documentation suitable for stakeholders

## > Contributing

1. **Setup Environment**: Use `docs/DEVELOPER_SETUP.md`
2. **Follow Guidelines**: See `CLAUDE.md` for development workflow
3. **Run Tests**: `./build.sh validate` before committing
4. **Submit PR**: Include tests and documentation updates

## =� License

[Add your license here]

---

**<� Ready to start?** Follow the [Developer Setup Guide](docs/DEVELOPER_SETUP.md) to get your environment running in minutes!
