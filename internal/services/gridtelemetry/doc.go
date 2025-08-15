// Package gridtelemetry implements the core GridTelemetry service for GPS sensor management.
//
// This package provides the main service implementation with comprehensive sensor
// management capabilities, spatial queries, and multi-protocol API support.
//
// # Service Architecture
//
// The GridTelemetry service follows a layered architecture:
//
//	┌─────────────────┐
//	│   API Layer     │  ← gRPC & HTTP handlers
//	├─────────────────┤
//	│ Controller Layer│  ← Business logic orchestration
//	├─────────────────┤
//	│  Entity Layer   │  ← Domain models and queries
//	├─────────────────┤
//	│ Gateway Layer   │  ← Data access and persistence
//	└─────────────────┘
//
// # Key Components
//
//   - controllers: Business logic and request orchestration
//   - entities: Domain models and spatial query operations
//   - gateways: Database access and data persistence
//   - handlers: gRPC and HTTP API implementations
//   - mappers: Data transformation between layers
//   - errors: Domain-specific error handling
//
// # Sensor Management
//
// The service provides comprehensive sensor lifecycle management:
//
//   - **Registration**: Sensor self-registration with UUIDv7 IDs
//   - **CRUD Operations**: Create, read, update, delete sensors
//   - **Spatial Queries**: Geographic searches with PostGIS integration
//   - **Metadata Management**: Flexible sensor attributes and tagging
//
// # API Protocols
//
//   - **gRPC**: High-performance internal service communication
//   - **HTTP REST**: External API for web applications and integrations
//   - **Protocol Buffers**: Strongly-typed API definitions with backward compatibility
//
// # Observability
//
//   - **Metrics**: Prometheus metrics for monitoring and alerting
//   - **Logging**: Structured JSON logging with contextual information
//   - **Tracing**: Distributed tracing with OpenTelemetry integration
//   - **Health Checks**: Kubernetes-ready health and readiness probes
//
// # Multi-Tenancy
//
// The service supports secure multi-tenant operations:
//
//   - **Tenant Isolation**: Complete data isolation between tenants
//   - **Context Propagation**: Tenant information flows through all layers
//   - **Security**: Tenant validation and access control
//
// # Example Usage
//
//	// Start the GridTelemetry service
//	import "github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry"
//
//	service := gridtelemetry.NewService(config)
//	server := service.CreateServer()
//	server.Start()
//
// For complete examples and API documentation, see the individual package documentation
// and the end-to-end tests in the e2e/ directory.
package gridtelemetry
