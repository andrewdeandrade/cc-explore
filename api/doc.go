// Package api defines the public API interfaces for the GridTelemetry service.
//
// This package contains Protocol Buffer definitions that generate both gRPC
// service interfaces and HTTP REST API endpoints, providing a unified API
// specification for GPS sensor management operations.
//
// # API Design Philosophy
//
// The GridTelemetry API follows modern API design principles:
//
//   - **Protocol Buffer First**: Strongly-typed API definitions with code generation
//   - **Dual Protocol Support**: Both gRPC (high-performance) and HTTP REST (web-friendly)
//   - **Backward Compatibility**: Versioned APIs with non-breaking evolution
//   - **Error Handling**: Comprehensive error types with detailed error messages
//   - **Documentation**: Self-documenting through protobuf comments
//
// # API Versioning
//
// The API uses semantic versioning with the current version being v1:
//
//	api/v1/proto/  ← Current stable API version
//
// Future versions will be added as separate packages to maintain compatibility.
//
// # Protocol Buffer Packages
//
//   - v1/proto: Version 1 API definitions including:
//   - service.proto: Main gRPC service definitions
//   - sensor.proto: Sensor data types and operations
//   - common.proto: Shared types and utilities
//   - errors.proto: Error types and error handling
//
// # Generated Code
//
// The Protocol Buffer definitions generate:
//
//   - **Go Types**: Strongly-typed Go structs for all message types
//   - **gRPC Client/Server**: Complete gRPC service implementations
//   - **HTTP Gateway**: HTTP REST endpoints via grpc-gateway
//   - **Documentation**: API documentation and examples
//
// # Service Operations
//
// The API provides comprehensive sensor management operations:
//
//	// Sensor Lifecycle Operations
//	CreateSensor(CreateSensorRequest) → CreateSensorResponse
//	GetSensor(GetSensorRequest) → GetSensorResponse
//	UpdateSensor(UpdateSensorRequest) → UpdateSensorResponse
//	DeleteSensor(DeleteSensorRequest) → DeleteSensorResponse
//
//	// Spatial Query Operations
//	FindSensorsInRadius(RadiusSearchRequest) → SensorListResponse
//	FindSensorsInBoundingBox(BoundingBoxRequest) → SensorListResponse
//	FindSensorsInPolygon(PolygonSearchRequest) → SensorListResponse
//
//	// Health and Status
//	Health(HealthRequest) → HealthResponse
//
// # Data Types
//
// Key data types defined in the API:
//
//   - **Sensor**: Core sensor entity with location, metadata, and tags
//   - **Coordinates**: Geographic coordinates with latitude/longitude
//   - **SensorType**: Enumeration of supported sensor types
//   - **ErrorCode**: Comprehensive error code enumeration
//   - **Metadata**: Flexible key-value metadata support
//
// # Error Handling
//
// The API uses a three-tier error system:
//
//  1. **Transport Errors**: gRPC status codes, HTTP status codes
//
//  2. **Business Errors**: Domain-specific error codes and messages
//
//  3. **Validation Errors**: Field-level validation with detailed feedback
//
//     message ErrorResponse {
//     ErrorCode code = 1;
//     string message = 2;
//     repeated FieldError field_errors = 3;
//     }
//
// # Usage Examples
//
// gRPC Client Usage:
//
//	import pb "github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
//
//	conn, _ := grpc.Dial("localhost:9000", grpc.WithInsecure())
//	client := pb.NewGridTelemetryServiceClient(conn)
//
//	response, err := client.CreateSensor(ctx, &pb.CreateSensorRequest{
//	  Name: "GPS-Tracker-001",
//	  Type: pb.SensorType_SENSOR_TYPE_GPS_TRACKER,
//	  Location: &pb.Coordinates{Latitude: 37.7749, Longitude: -122.4194},
//	})
//
// HTTP REST Usage:
//
//	POST /v1/sensors
//	Content-Type: application/json
//
//	{
//	  "name": "GPS-Tracker-001",
//	  "type": "SENSOR_TYPE_GPS_TRACKER",
//	  "location": {
//	    "latitude": 37.7749,
//	    "longitude": -122.4194
//	  }
//	}
//
// # API Documentation
//
// Complete API documentation is available through:
//
//   - **Generated Docs**: Protobuf-generated documentation
//   - **OpenAPI Spec**: HTTP REST API specification
//   - **Interactive Docs**: Available when running the service locally
//
// To browse the complete API documentation:
//
//	./build.sh docker-up     # Start the service
//	./build.sh docs-serve    # Browse documentation
//
// For implementation examples, see the end-to-end tests in the e2e/ directory
// and the service handlers in internal/services/gridtelemetry/handlers/.
package api
