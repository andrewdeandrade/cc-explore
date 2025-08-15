// Package common provides shared utilities and infrastructure components
// used throughout the GridTelemetry service.
//
// This package contains reusable components that support the core service
// functionality, including data access, logging, metrics, middleware, and
// multi-tenant architecture support.
//
// # Package Organization
//
//   - data: Database connection and transaction management
//   - logger: Structured logging with Kafka integration
//   - metrics: Prometheus metrics collection and reporting
//   - middleware: HTTP and gRPC middleware for cross-cutting concerns
//   - tenancy: Multi-tenant architecture support and context management
//
// # Data Layer
//
// The data package provides PostgreSQL integration with:
//
//   - **Connection Management**: Pool-based database connections
//
//   - **Transaction Support**: ACID transactions with proper error handling
//
//   - **Tenancy Integration**: Tenant-aware database operations
//
//   - **PostGIS Support**: Spatial data types and queries
//
//     import "github.com/andrewdeandrade/gridtelemetry/internal/common/data"
//
//     db := data.NewTenancyDatabase(config)
//     conn := db.GetConnection(ctx)
//
// # Logging Infrastructure
//
// Comprehensive logging with Kafka integration for centralized log aggregation:
//
//   - **Structured Logging**: JSON-formatted logs with contextual metadata
//
//   - **Kafka Integration**: Asynchronous log shipping to Kafka topics
//
//   - **Context Propagation**: Automatic tenant and request ID inclusion
//
//   - **Performance Optimized**: Buffered writes and connection pooling
//
//     import "github.com/andrewdeandrade/gridtelemetry/internal/common/logger"
//
//     log := logger.NewContextLogger(config)
//     log.Info("operation completed", "sensor_id", id)
//
// # Metrics Collection
//
// Prometheus-compatible metrics for monitoring and observability:
//
//   - **Request Metrics**: HTTP and gRPC request counts, latency, errors
//
//   - **Business Metrics**: Sensor counts, spatial query performance
//
//   - **System Metrics**: Database connections, cache hit rates
//
//   - **Tenancy Metrics**: Per-tenant usage and performance tracking
//
//     import "github.com/andrewdeandrade/gridtelemetry/internal/common/metrics"
//
//     metrics := metrics.NewMetrics(config)
//     metrics.IncrementSensorRequests(ctx, "create")
//
// # Middleware
//
// Cross-cutting concerns implemented as middleware:
//
//   - **Tenancy Middleware**: Tenant context extraction and validation
//
//   - **Metrics Middleware**: Automatic request metrics collection
//
//   - **Logging Middleware**: Request/response logging with correlation IDs
//
//   - **Recovery Middleware**: Panic recovery and error response formatting
//
//     import "github.com/andrewdeandrade/gridtelemetry/internal/common/middleware"
//
//     server.Use(middleware.TenancyMiddleware())
//     server.Use(middleware.MetricsMiddleware())
//
// # Multi-Tenancy
//
// Complete multi-tenant architecture support:
//
//   - **Context Management**: Tenant information propagation through request lifecycle
//
//   - **Data Isolation**: Tenant-aware database queries and transactions
//
//   - **Security**: Tenant validation and access control
//
//   - **Testing Support**: Tenant-aware test utilities and fixtures
//
//     import "github.com/andrewdeandrade/gridtelemetry/internal/common/tenancy"
//
//     ctx = tenancy.WithTenant(ctx, tenantID)
//     tenant := tenancy.FromContext(ctx)
//
// # Design Principles
//
//   - **Reusability**: Components designed for use across multiple services
//   - **Performance**: Optimized for high-throughput, low-latency operations
//   - **Observability**: Built-in metrics, logging, and tracing support
//   - **Testability**: Comprehensive test coverage with mocks and test utilities
//   - **Configuration**: Environment-based configuration with sensible defaults
//
// # Usage Patterns
//
// All common packages are designed to work together seamlessly:
//
//	// Initialize common infrastructure
//	db := data.NewTenancyDatabase(dbConfig)
//	log := logger.NewContextLogger(logConfig)
//	metrics := metrics.NewMetrics(metricsConfig)
//
//	// Set up middleware stack
//	server.Use(middleware.TenancyMiddleware())
//	server.Use(middleware.MetricsMiddleware(metrics))
//	server.Use(middleware.LoggingMiddleware(log))
//
// For detailed usage examples and API documentation, see the individual
// package documentation and the service implementation examples.
package common
