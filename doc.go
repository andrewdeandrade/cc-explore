// GridTelemetry is a comprehensive secure multi-service GPS sensor management system
// built with Go, gRPC, and modern cloud-native technologies.
//
// # Architecture Overview
//
// GridTelemetry provides a complete solution for GPS sensor management with:
//
//   - High-performance gRPC and HTTP REST APIs
//   - PostgreSQL with PostGIS for spatial queries and R-tree indexing
//   - Comprehensive observability with Prometheus, Grafana, and Jaeger
//   - Multi-tenant architecture with secure tenancy isolation
//   - Kubernetes-ready deployment with Docker containerization
//
// # Key Features
//
//   - **Sensor Management**: Complete CRUD operations for GPS sensors
//   - **Spatial Queries**: Advanced geographic searches (bounding box, radius, polygon)
//   - **UUIDv7 Identification**: Time-ordered sensor IDs with animal-based naming
//   - **Multi-Protocol Support**: Both gRPC (internal) and HTTP REST (external) APIs
//   - **Observability**: Comprehensive metrics, logging, and distributed tracing
//   - **Testing Framework**: Robust end-to-end testing with realistic sensor simulations
//
// # Service Architecture
//
// The system follows a clean architecture pattern:
//
//   - **API Layer**: Protocol buffer definitions for gRPC and HTTP interfaces
//   - **Service Layer**: Business logic and request/response handling
//   - **Data Layer**: PostgreSQL integration with spatial query optimization
//   - **Common Layer**: Shared utilities, middleware, and tenancy management
//
// # Getting Started
//
// To start the development environment:
//
//	./build.sh docker-up    # Start all services
//	./build.sh docs-serve   # Browse this documentation
//	./build.sh test-e2e     # Run end-to-end tests
//
// # Key Packages
//
//   - cmd/gridtelemetry-service: Main service binary
//   - api/v1/proto: Protocol buffer definitions
//   - internal/services/gridtelemetry: Core service implementation
//   - internal/common: Shared utilities and middleware
//   - e2e/common: End-to-end testing framework
//
// # Documentation
//
// For complete API documentation and examples, run the documentation server:
//
//	./build.sh docs-serve
//
// Then visit http://localhost:8080 to browse the full package documentation.
package main
