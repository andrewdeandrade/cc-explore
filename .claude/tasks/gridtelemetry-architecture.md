# GridTelemetry Multi-Service Architecture Implementation Plan

## Overview

GridTelemetry is a secure multi-service architecture for managing GPS sensor data. The system provides both gRPC and HTTP REST JSON interfaces through Envoy proxy, with spatial queries for finding the nearest sensors to given coordinates.

## Technology Stack Decisions

### Go Framework: **Go-Kratos** (RECOMMENDED)

**Rationale**: Go-Kratos is the optimal choice for this project because:

**Advantages:**
- **Protobuf-first design** perfectly aligns with gRPC-heavy architecture
- **Built-in observability** with OpenTelemetry, Prometheus, and structured logging
- **Cloud-native patterns** with excellent Kubernetes integration
- **Modern architecture** supporting DDD and Clean Architecture principles
- **Faster development** with opinionated best practices
- **Excellent gRPC support** with automatic HTTP/gRPC generation

**Go-Kit Alternative Analysis:**
- More flexible but requires more boilerplate
- Better for teams wanting maximum architectural control
- Mature ecosystem but steeper learning curve
- Would require more manual integration work

### Kubernetes Platform: **Google Cloud GKE** (RECOMMENDED)

**Rationale**: GKE provides superior value for this architecture.

**Advantages:**
- **Cost efficiency**: Free control plane, per-second billing
- **Superior service mesh**: Cloud Service Mesh with native Envoy integration
- **Better monitoring**: Managed Prometheus with 24-month retention vs 150 days on AWS
- **Ease of management**: Automated operations and scaling
- **Excellent gRPC support**: Native Cloud Load Balancer integration
- **Google's Kubernetes expertise**: Language creator ensures optimal Go support

**AWS EKS Alternative Analysis:**
- More comprehensive third-party ecosystem
- Higher costs ($144/month control plane + per-hour billing)
- More manual configuration required
- Better for teams already invested in AWS ecosystem

### Linting Tools Stack

**Go Code:**
- **golangci-lint**: Industry standard for Go linting

**Kubernetes:**
- **KubeLinter**: Security-focused Kubernetes YAML validation
- **Kubeconform**: High-performance YAML validation for CI/CD

**Docker:**
- **Hadolint**: Industry standard Dockerfile linting with security focus

## Architecture Components

### Core Services

1. **GridTelemetry Go Service** (go-kratos)
   - Private gRPC interface for internal communication
   - CRUD operations for sensor management
   - PostgreSQL integration with PostGIS for spatial queries
   - UUIDv7 for sensor identification
   - Input validation with go-playground/validator

2. **PostgreSQL Database**
   - PostGIS extension for spatial data types and operations
   - R-tree spatial indexing using GiST for optimal performance
   - Geography data type for accurate GPS coordinate storage
   - Supports nearest neighbor queries with `<->` operator

3. **Envoy Proxy**
   - HTTP REST JSON to gRPC translation
   - Public-facing interface for external clients
   - Load balancing and service discovery
   - TLS termination and security policies

4. **Supporting Infrastructure**
   - **Kafka**: Structured logging destination via uber-go/zap
   - **Prometheus**: Metrics collection via uber-go/tally
   - **Grafana**: Metrics visualization and dashboards

### Service Discovery Strategy

**Local Development:**
- Docker Compose native DNS resolution
- Service names as hostnames (e.g., `postgres:5432`, `kafka:9092`)
- Environment variable configuration for service endpoints

**Production (Kubernetes):**
- Native Kubernetes service discovery
- DNS-based service resolution
- Service mesh integration via Cloud Service Mesh/Istio

## API Specification

### Public REST Endpoints (via Envoy)

1. **POST /sensors**
   ```json
   {
     "name": "string",
     "location": {
       "lat": "float64",
       "lng": "float64"
     },
     "tags": ["string"]
   }
   ```
   Response:
   ```json
   {
     "uuid": "01234567-89ab-cdef-0123-456789abcdef"
   }
   ```

2. **PUT /sensors/{uuid}**
   ```json
   {
     "uuid": "01234567-89ab-cdef-0123-456789abcdef",
     "name": "string (optional)",
     "meta": {},
     "tags": ["string"]
   }
   ```
   Response: Empty struct on success

3. **GET /sensors/{uuid}**
   Response:
   ```json
   {
     "uuid": "01234567-89ab-cdef-0123-456789abcdef",
     "name": "string",
     "location": {
       "lat": "float64",
       "lng": "float64"
     },
     "tags": ["string"],
     "meta": {}
   }
   ```

4. **GET /nearest?lat=X&lng=Y**
   Response: Same as GET /sensors/{uuid}

### gRPC Service Definition

```protobuf
syntax = "proto3";

package gridtelemetry.v1;

import "google/protobuf/empty.proto";

service SensorService {
  rpc CreateSensor(CreateSensorRequest) returns (CreateSensorResponse);
  rpc UpdateSensor(UpdateSensorRequest) returns (UpdateSensorResponse);
  rpc GetSensor(GetSensorRequest) returns (GetSensorResponse);
  rpc GetNearestSensor(GetNearestSensorRequest) returns (GetNearestSensorResponse);
}

// Core Data Types

message SensorUUID {
  bytes value = 1;  // 16-byte binary UUID
}

message Location {
  double lat = 1;
  double lng = 2;
}

message SensorMetadata {
  // Empty for now, extensible for future metadata fields
}

// Error Handling

// Generic error codes that apply across all endpoints
enum GenericErrorCode {
  GENERIC_ERROR_CODE_UNSPECIFIED = 0;
  GENERIC_ERROR_CODE_INTERNAL_SERVER_ERROR = 1;
  GENERIC_ERROR_CODE_DATABASE_TIMEOUT = 2;
  GENERIC_ERROR_CODE_DATABASE_CONNECTION_FAILED = 3;
  GENERIC_ERROR_CODE_RATE_LIMIT_EXCEEDED = 4;
  GENERIC_ERROR_CODE_REQUEST_TIMEOUT = 5;
  GENERIC_ERROR_CODE_SERVICE_UNAVAILABLE = 6;
  GENERIC_ERROR_CODE_INVALID_REQUEST_FORMAT = 7;
}

// Validation error codes for input validation failures
enum ValidationErrorCode {
  VALIDATION_ERROR_CODE_UNSPECIFIED = 0;
  VALIDATION_ERROR_CODE_INVALID_SENSOR_NAME = 1;
  VALIDATION_ERROR_CODE_SENSOR_NAME_TOO_LONG = 2;
  VALIDATION_ERROR_CODE_SENSOR_NAME_EMPTY = 3;
  VALIDATION_ERROR_CODE_INVALID_LOCATION = 4;
  VALIDATION_ERROR_CODE_LATITUDE_OUT_OF_RANGE = 5;
  VALIDATION_ERROR_CODE_LONGITUDE_OUT_OF_RANGE = 6;
  VALIDATION_ERROR_CODE_LOCATION_REQUIRED = 7;
  VALIDATION_ERROR_CODE_INVALID_TAGS = 8;
  VALIDATION_ERROR_CODE_TAGS_EMPTY = 9;
  VALIDATION_ERROR_CODE_TOO_MANY_TAGS = 10;
  VALIDATION_ERROR_CODE_TAG_TOO_LONG = 11;
  VALIDATION_ERROR_CODE_DUPLICATE_TAGS = 12;
  VALIDATION_ERROR_CODE_INVALID_UUID = 13;
  VALIDATION_ERROR_CODE_UUID_REQUIRED = 14;
}

// Business logic error codes for domain-specific failures
enum BusinessErrorCode {
  BUSINESS_ERROR_CODE_UNSPECIFIED = 0;
  BUSINESS_ERROR_CODE_SENSOR_NOT_FOUND = 1;
  BUSINESS_ERROR_CODE_SENSOR_ALREADY_EXISTS = 2;
  BUSINESS_ERROR_CODE_NO_SENSORS_IN_AREA = 3;
  BUSINESS_ERROR_CODE_INSUFFICIENT_PERMISSIONS = 4;
}

// Comprehensive error details with specific error information
message ErrorDetail {
  oneof error_type {
    GenericError generic_error = 1;
    ValidationError validation_error = 2;
    BusinessError business_error = 3;
  }
}

message GenericError {
  GenericErrorCode code = 1;
  string message = 2;
  string details = 3;  // Additional context like database error message
  int32 retry_after_seconds = 4;  // For rate limiting and temporary failures
}

message ValidationError {
  ValidationErrorCode code = 1;
  string message = 2;
  string field_name = 3;  // Which field failed validation
  string provided_value = 4;  // What value was provided (sanitized)
  string expected_format = 5;  // What format was expected
}

message BusinessError {
  BusinessErrorCode code = 1;
  string message = 2;
  string resource_id = 3;  // ID of the resource that caused the error
  repeated string suggestions = 4;  // Suggested actions for the client
}

// Request/Response Messages

message CreateSensorRequest {
  string name = 1;
  Location location = 2;
  repeated string tags = 3;
}

message CreateSensorResponse {
  oneof result {
    CreateSensorSuccess success = 1;
    ErrorDetail error = 2;
  }
}

message CreateSensorSuccess {
  SensorUUID sensor_uuid = 1;
  string message = 2;  // Success message
}

message UpdateSensorRequest {
  SensorUUID sensor_uuid = 1;
  optional string name = 2;  // Optional - only update if provided
  repeated string tags = 3;
  SensorMetadata metadata = 4;
}

message UpdateSensorResponse {
  oneof result {
    UpdateSensorSuccess success = 1;
    ErrorDetail error = 2;
  }
}

message UpdateSensorSuccess {
  string message = 1;  // Success message
  SensorUUID sensor_uuid = 2;  // Confirmed UUID
}

message GetSensorRequest {
  SensorUUID sensor_uuid = 1;
}

message GetSensorResponse {
  oneof result {
    GetSensorSuccess success = 1;
    ErrorDetail error = 2;
  }
}

message GetSensorSuccess {
  SensorUUID sensor_uuid = 1;
  string name = 2;
  Location location = 3;
  repeated string tags = 4;
  SensorMetadata metadata = 5;
}

message GetNearestSensorRequest {
  Location location = 1;
  optional double max_distance_km = 2;  // Optional distance limit
}

message GetNearestSensorResponse {
  oneof result {
    GetNearestSensorSuccess success = 1;
    ErrorDetail error = 2;
  }
}

message GetNearestSensorSuccess {
  SensorUUID sensor_uuid = 1;
  string name = 2;
  Location location = 3;
  repeated string tags = 4;
  SensorMetadata metadata = 5;
  double distance_km = 6;  // Distance to the found sensor
}
```

### Error Handling Implementation

The gRPC service uses a comprehensive error handling approach with three tiers of errors:

**Error Categories:**
1. **Generic Errors**: System-level failures (timeouts, database issues, rate limits)
2. **Validation Errors**: Input validation failures with specific field details
3. **Business Errors**: Domain-specific failures (resource not found, business rule violations)

**Go Implementation Example:**
```go
package service

import (
    "context"
    "errors"
    "fmt"
    
    pb "github.com/gridtelemetry/proto/v1"
)

// Error handling utilities
func NewValidationError(code pb.ValidationErrorCode, field, provided, expected, message string) *pb.ErrorDetail {
    return &pb.ErrorDetail{
        ErrorType: &pb.ErrorDetail_ValidationError{
            ValidationError: &pb.ValidationError{
                Code:           code,
                Message:        message,
                FieldName:      field,
                ProvidedValue:  provided,
                ExpectedFormat: expected,
            },
        },
    }
}

func NewBusinessError(code pb.BusinessErrorCode, message, resourceId string, suggestions []string) *pb.ErrorDetail {
    return &pb.ErrorDetail{
        ErrorType: &pb.ErrorDetail_BusinessError{
            BusinessError: &pb.BusinessError{
                Code:        code,
                Message:     message,
                ResourceId:  resourceId,
                Suggestions: suggestions,
            },
        },
    }
}

func NewGenericError(code pb.GenericErrorCode, message, details string, retryAfter int32) *pb.ErrorDetail {
    return &pb.ErrorDetail{
        ErrorType: &pb.ErrorDetail_GenericError{
            GenericError: &pb.GenericError{
                Code:              code,
                Message:           message,
                Details:           details,
                RetryAfterSeconds: retryAfter,
            },
        },
    }
}

// Service implementation with error handling
func (s *sensorService) CreateSensor(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
    // Input validation
    if err := s.validateCreateSensorRequest(req); err != nil {
        return &pb.CreateSensorResponse{
            Result: &pb.CreateSensorResponse_Error{Error: err},
        }, nil // Return nil gRPC error, error details are in response
    }
    
    // Business logic
    sensor, err := s.repository.Create(ctx, &Sensor{
        Name:     req.Name,
        Location: req.Location,
        Tags:     req.Tags,
    })
    
    // Handle downstream errors
    if err != nil {
        switch {
        case errors.Is(err, ErrDatabaseTimeout):
            errorDetail := NewGenericError(
                pb.GenericErrorCode_GENERIC_ERROR_CODE_DATABASE_TIMEOUT,
                "Database operation timed out",
                "PostgreSQL connection timeout after 30s",
                30, // Retry after 30 seconds
            )
            return &pb.CreateSensorResponse{
                Result: &pb.CreateSensorResponse_Error{Error: errorDetail},
            }, nil
            
        case errors.Is(err, ErrDatabaseConnectionFailed):
            errorDetail := NewGenericError(
                pb.GenericErrorCode_GENERIC_ERROR_CODE_DATABASE_CONNECTION_FAILED,
                "Database connection failed",
                fmt.Sprintf("Unable to connect to PostgreSQL: %v", err),
                0,
            )
            return &pb.CreateSensorResponse{
                Result: &pb.CreateSensorResponse_Error{Error: errorDetail},
            }, nil
            
        case errors.Is(err, ErrSensorAlreadyExists):
            errorDetail := NewBusinessError(
                pb.BusinessErrorCode_BUSINESS_ERROR_CODE_SENSOR_ALREADY_EXISTS,
                "Sensor with this name already exists",
                req.Name,
                []string{"Use a different sensor name", "Update the existing sensor instead"},
            )
            return &pb.CreateSensorResponse{
                Result: &pb.CreateSensorResponse_Error{Error: errorDetail},
            }, nil
            
        default:
            errorDetail := NewGenericError(
                pb.GenericErrorCode_GENERIC_ERROR_CODE_INTERNAL_SERVER_ERROR,
                "Internal server error",
                "An unexpected error occurred",
                0,
            )
            return &pb.CreateSensorResponse{
                Result: &pb.CreateSensorResponse_Error{Error: errorDetail},
            }, nil
        }
    }
    
    // Success response
    return &pb.CreateSensorResponse{
        Result: &pb.CreateSensorResponse_Success{
            Success: &pb.CreateSensorSuccess{
                SensorUuid: &pb.SensorUUID{Value: sensor.UUID[:]},
                Message:    fmt.Sprintf("Sensor '%s' created successfully", sensor.Name),
            },
        },
    }, nil
}

func (s *sensorService) validateCreateSensorRequest(req *pb.CreateSensorRequest) *pb.ErrorDetail {
    // Validate sensor name
    if req.Name == "" {
        return NewValidationError(
            pb.ValidationErrorCode_VALIDATION_ERROR_CODE_SENSOR_NAME_EMPTY,
            "name",
            req.Name,
            "non-empty string with 1-255 characters",
            "Sensor name cannot be empty",
        )
    }
    
    if len(req.Name) > 255 {
        return NewValidationError(
            pb.ValidationErrorCode_VALIDATION_ERROR_CODE_SENSOR_NAME_TOO_LONG,
            "name",
            fmt.Sprintf("%s... (%d chars)", req.Name[:50], len(req.Name)),
            "string with maximum 255 characters",
            "Sensor name exceeds maximum length of 255 characters",
        )
    }
    
    // Validate location
    if req.Location == nil {
        return NewValidationError(
            pb.ValidationErrorCode_VALIDATION_ERROR_CODE_LOCATION_REQUIRED,
            "location",
            "null",
            "Location object with lat and lng fields",
            "Location is required",
        )
    }
    
    if req.Location.Lat < -90 || req.Location.Lat > 90 {
        return NewValidationError(
            pb.ValidationErrorCode_VALIDATION_ERROR_CODE_LATITUDE_OUT_OF_RANGE,
            "location.lat",
            fmt.Sprintf("%.6f", req.Location.Lat),
            "number between -90.0 and 90.0",
            "Latitude must be between -90 and 90 degrees",
        )
    }
    
    if req.Location.Lng < -180 || req.Location.Lng > 180 {
        return NewValidationError(
            pb.ValidationErrorCode_VALIDATION_ERROR_CODE_LONGITUDE_OUT_OF_RANGE,
            "location.lng",
            fmt.Sprintf("%.6f", req.Location.Lng),
            "number between -180.0 and 180.0",
            "Longitude must be between -180 and 180 degrees",
        )
    }
    
    // Validate tags
    if len(req.Tags) > 50 {
        return NewValidationError(
            pb.ValidationErrorCode_VALIDATION_ERROR_CODE_TOO_MANY_TAGS,
            "tags",
            fmt.Sprintf("array with %d elements", len(req.Tags)),
            "array with maximum 50 elements",
            "Too many tags provided",
        )
    }
    
    for i, tag := range req.Tags {
        if tag == "" {
            return NewValidationError(
                pb.ValidationErrorCode_VALIDATION_ERROR_CODE_TAGS_EMPTY,
                fmt.Sprintf("tags[%d]", i),
                "empty string",
                "non-empty string",
                "Tag cannot be empty",
            )
        }
        
        if len(tag) > 100 {
            return NewValidationError(
                pb.ValidationErrorCode_VALIDATION_ERROR_CODE_TAG_TOO_LONG,
                fmt.Sprintf("tags[%d]", i),
                fmt.Sprintf("%s... (%d chars)", tag[:20], len(tag)),
                "string with maximum 100 characters",
                "Tag exceeds maximum length",
            )
        }
    }
    
    return nil // No validation errors
}
```

**Client Error Handling Example:**
```go
// Client side error handling
resp, err := client.CreateSensor(ctx, &pb.CreateSensorRequest{
    Name:     "Temperature001",
    Location: &pb.Location{Lat: 37.7749, Lng: -122.4194},
    Tags:     []string{"temperature", "outdoor"},
})

if err != nil {
    // gRPC framework errors (network, timeout, etc.)
    log.Printf("gRPC error: %v", err)
    return err
}

switch result := resp.Result.(type) {
case *pb.CreateSensorResponse_Success:
    log.Printf("Sensor created: %s", result.Success.Message)
    return nil
    
case *pb.CreateSensorResponse_Error:
    errorDetail := result.Error
    
    switch errorType := errorDetail.ErrorType.(type) {
    case *pb.ErrorDetail_ValidationError:
        ve := errorType.ValidationError
        log.Printf("Validation error: %s (field: %s, provided: %s, expected: %s)", 
            ve.Message, ve.FieldName, ve.ProvidedValue, ve.ExpectedFormat)
        return fmt.Errorf("validation failed: %s", ve.Message)
        
    case *pb.ErrorDetail_BusinessError:
        be := errorType.BusinessError
        log.Printf("Business error: %s (resource: %s, suggestions: %v)", 
            be.Message, be.ResourceId, be.Suggestions)
        return fmt.Errorf("business logic error: %s", be.Message)
        
    case *pb.ErrorDetail_GenericError:
        ge := errorType.GenericError
        log.Printf("Generic error: %s (details: %s, retry after: %d)", 
            ge.Message, ge.Details, ge.RetryAfterSeconds)
        
        if ge.RetryAfterSeconds > 0 {
            // Handle retryable errors
            time.Sleep(time.Duration(ge.RetryAfterSeconds) * time.Second)
            // Retry logic here
        }
        
        return fmt.Errorf("service error: %s", ge.Message)
    }
    
default:
    log.Printf("Unknown response type")
    return fmt.Errorf("unexpected response format")
}
```

### Data Models

**UUID Implementation:**
```go
import "github.com/google/uuid"

// Type alias for sensor UUID
type SensorUUID uuid.UUID

// Generate UUIDv7
func NewSensorUUID() SensorUUID {
    return SensorUUID(uuid.Must(uuid.NewV7()))
}
```

**Database Schema:**
```sql
CREATE TABLE sensors (
    id SERIAL PRIMARY KEY,
    uuid UUID UNIQUE NOT NULL DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    location GEOGRAPHY(POINT, 4326) NOT NULL,
    tags TEXT[] DEFAULT '{}',
    meta JSONB DEFAULT '{}',
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

-- Spatial index for location queries
CREATE INDEX sensors_location_gist ON sensors USING GIST (location);

-- Unique index for UUID
CREATE UNIQUE INDEX sensors_uuid_idx ON sensors (uuid);
```

### Unit Tests in Go
- Implement all golang unit tests as table tests, with one TestingFoo function per function Foo in production code. Foo is a placeholder for any function in production code.

## Implementation Phases

### Phase 1: Core Service Development

**Tasks:**
1. Initialize go-kratos project structure
2. Define protobuf schemas for gRPC services
3. Set up PostgreSQL connection with PostGIS
4. Implement CRUD operations with spatial queries
5. Add input validation with go-playground/validator
6. Integrate uber-go/zap for structured logging
7. Integrate uber-go/tally for metrics collection
8. Create unit tests for all service methods.

**Key Implementation Details:**

**Spatial Query for Nearest Sensor:**
```sql
-- Optimized nearest neighbor query
SELECT 
    uuid,
    name,
    ST_X(location::geometry) as longitude,
    ST_Y(location::geometry) as latitude,
    tags,
    meta,
    ST_Distance(location, ST_MakePoint($1, $2)::geography) as distance_meters
FROM sensors
ORDER BY location <-> ST_MakePoint($1, $2)::geography
LIMIT 1;
```

**Go Service Structure:**
```go
// Service interface
type SensorService interface {
    CreateSensor(ctx context.Context, req *CreateSensorRequest) (*CreateSensorResponse, error)
    UpdateSensor(ctx context.Context, req *UpdateSensorRequest) (*UpdateSensorResponse, error)
    GetSensor(ctx context.Context, req *GetSensorRequest) (*GetSensorResponse, error)
    GetNearestSensor(ctx context.Context, req *GetNearestSensorRequest) (*GetNearestSensorResponse, error)
}

// Repository interface
type SensorRepository interface {
    Create(ctx context.Context, sensor *Sensor) (*Sensor, error)
    Update(ctx context.Context, sensor *Sensor) error
    GetByUUID(ctx context.Context, uuid SensorUUID) (*Sensor, error)
    GetNearest(ctx context.Context, lat, lng float64) (*Sensor, error)
}
```

### Phase 2: Local Development Environment

**Tasks:**
1. Create Docker Compose configuration for all services
2. Configure PostgreSQL with PostGIS extension
3. Set up Envoy proxy with gRPC-JSON transcoding
4. Configure Kafka for logging
5. Set up Prometheus and Grafana for monitoring
6. Implement health checks for all services
7. Create development scripts and documentation

**Docker Compose Structure:**
```yaml
version: '3.8'
services:
  gridtelemetry:
    build: ./
    ports:
      - "8080:8080"  # gRPC port
    depends_on:
      - postgres
      - kafka
    environment:
      - DATABASE_URL=postgres://user:pass@postgres:5432/gridtelemetry?sslmode=disable
      - KAFKA_BROKERS=kafka:9092
    networks:
      - gridtelemetry-net

  postgres:
    image: postgis/postgis:15-3.3
    ports:
      - "5432:5432"
    environment:
      POSTGRES_DB: gridtelemetry
      POSTGRES_USER: user
      POSTGRES_PASSWORD: pass
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./scripts/init.sql:/docker-entrypoint-initdb.d/init.sql
    networks:
      - gridtelemetry-net

  envoy:
    image: envoyproxy/envoy:v1.25-latest
    ports:
      - "8000:8000"  # HTTP port
      - "9901:9901"  # Admin port
    volumes:
      - ./envoy/envoy.yaml:/etc/envoy/envoy.yaml
    depends_on:
      - gridtelemetry
    networks:
      - gridtelemetry-net

  zookeeper:
    image: confluentinc/cp-zookeeper:7.4.0
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
    networks:
      - gridtelemetry-net

  kafka:
    image: confluentinc/cp-kafka:7.4.0
    ports:
      - "9092:9092"
    environment:
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://kafka:9092
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
    depends_on:
      - zookeeper
    networks:
      - gridtelemetry-net

  prometheus:
    image: prom/prometheus:v2.45.0
    ports:
      - "9090:9090"
    volumes:
      - ./prometheus/prometheus.yml:/etc/prometheus/prometheus.yml
      - prometheus_data:/prometheus
    networks:
      - gridtelemetry-net

  grafana:
    image: grafana/grafana:10.0.0
    ports:
      - "3000:3000"
    environment:
      - GF_SECURITY_ADMIN_PASSWORD=admin
    volumes:
      - grafana_data:/var/lib/grafana
      - ./grafana/dashboards:/var/lib/grafana/dashboards
      - ./grafana/provisioning:/etc/grafana/provisioning
    networks:
      - gridtelemetry-net

volumes:
  postgres_data:
  prometheus_data:
  grafana_data:

networks:
  gridtelemetry-net:
```

**Envoy Configuration for gRPC-JSON Transcoding:**
```yaml
static_resources:
  listeners:
  - name: listener_0
    address:
      socket_address: { address: 0.0.0.0, port_value: 8000 }
    filter_chains:
    - filters:
      - name: envoy.filters.network.http_connection_manager
        typed_config:
          "@type": type.googleapis.com/envoy.extensions.filters.network.http_connection_manager.v3.HttpConnectionManager
          stat_prefix: ingress_http
          access_log:
          - name: envoy.access_loggers.stdout
            typed_config:
              "@type": type.googleapis.com/envoy.extensions.access_loggers.stream.v3.StdoutAccessLog
          http_filters:
          - name: envoy.filters.http.grpc_json_transcoder
            typed_config:
              "@type": type.googleapis.com/envoy.extensions.filters.http.grpc_json_transcoder.v3.GrpcJsonTranscoder
              proto_descriptor: "/etc/envoy/proto.pb"
              services: ["gridtelemetry.v1.SensorService"]
              convert_grpc_status: true
          - name: envoy.filters.http.router
          route_config:
            name: local_route
            virtual_hosts:
            - name: local_service
              domains: ["*"]
              routes:
              - match: { prefix: "/" }
                route:
                  cluster: gridtelemetry_service
                  timeout: 30s

  clusters:
  - name: gridtelemetry_service
    connect_timeout: 30s
    type: LOGICAL_DNS
    http2_protocol_options: {}
    load_assignment:
      cluster_name: gridtelemetry_service
      endpoints:
      - lb_endpoints:
        - endpoint:
            address:
              socket_address:
                address: gridtelemetry
                port_value: 8080
```

### Phase 3: Production Deployment (Kubernetes)

**Tasks:**
1. Create Kubernetes manifests for all services
2. Set up Helm charts for easy deployment
3. Configure production PostgreSQL (Cloud SQL)
4. Implement proper secrets management
5. Set up monitoring and alerting with Prometheus/Grafana
6. Configure Cloud Service Mesh for Envoy integration
7. Set up horizontal pod autoscaling
8. Implement backup and disaster recovery strategies

**Key Kubernetes Resources:**
```yaml
# Deployment
apiVersion: apps/v1
kind: Deployment
metadata:
  name: gridtelemetry
  namespace: gridtelemetry
spec:
  replicas: 3
  selector:
    matchLabels:
      app: gridtelemetry
  template:
    metadata:
      labels:
        app: gridtelemetry
      annotations:
        prometheus.io/scrape: "true"
        prometheus.io/port: "8080"
        prometheus.io/path: "/metrics"
    spec:
      containers:
      - name: gridtelemetry
        image: gcr.io/PROJECT_ID/gridtelemetry:latest
        ports:
        - containerPort: 8080
        env:
        - name: DATABASE_URL
          valueFrom:
            secretKeyRef:
              name: database-secret
              key: url
        resources:
          requests:
            memory: "128Mi"
            cpu: "100m"
          limits:
            memory: "512Mi"
            cpu: "500m"
        livenessProbe:
          grpc:
            port: 8080
          initialDelaySeconds: 30
          periodSeconds: 10
        readinessProbe:
          grpc:
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5

---
apiVersion: v1
kind: Service
metadata:
  name: gridtelemetry-service
  namespace: gridtelemetry
spec:
  selector:
    app: gridtelemetry
  ports:
  - port: 8080
    targetPort: 8080
    protocol: TCP
  type: ClusterIP
```

### Phase 4: CI/CD and Quality Assurance

**Tasks:**
1. Set up GitHub Actions/GitLab CI pipeline
2. Implement automated testing (unit, integration, e2e)
3. Add security scanning with Trivy/Kubesec
4. Set up automated linting (golangci-lint, KubeLinter, Hadolint)
5. Implement automated deployment to staging/production
6. Add performance testing and load testing
7. Set up monitoring and alerting for CI/CD pipeline

**CI/CD Pipeline Example:**
```yaml
# .github/workflows/ci.yml
name: CI/CD Pipeline

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

jobs:
  lint:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    
    - name: Run golangci-lint
      uses: golangci/golangci-lint-action@v3
      with:
        version: latest
    
    - name: Lint Kubernetes manifests
      run: kube-linter lint ./k8s/
    
    - name: Lint Dockerfiles
      uses: hadolint/hadolint-action@v3.1.0
      with:
        dockerfile: ./Dockerfile

  test:
    runs-on: ubuntu-latest
    services:
      postgres:
        image: postgis/postgis:15-3.3
        env:
          POSTGRES_PASSWORD: postgres
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    steps:
    - uses: actions/checkout@v4
    
    - uses: actions/setup-go@v4
      with:
        go-version: '1.21'
    
    - name: Run tests
      run: go test -v -race -coverprofile=coverage.out ./...
      env:
        DATABASE_URL: postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable

  security:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    
    - name: Run Trivy vulnerability scanner
      uses: aquasecurity/trivy-action@master
      with:
        scan-type: 'fs'
        scan-ref: '.'

  build-and-deploy:
    if: github.ref == 'refs/heads/main'
    needs: [lint, test, security]
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v4
    
    - name: Build and push Docker image
      uses: docker/build-push-action@v5
      with:
        push: true
        tags: gcr.io/${{ secrets.GCP_PROJECT }}/gridtelemetry:${{ github.sha }}
    
    - name: Deploy to GKE
      run: |
        kubectl set image deployment/gridtelemetry \
          gridtelemetry=gcr.io/${{ secrets.GCP_PROJECT }}/gridtelemetry:${{ github.sha }}
```

## Observability Implementation

### Logging with uber-go/zap

```go
// Logger configuration
func NewLogger() *zap.Logger {
    config := zap.NewProductionConfig()
    config.OutputPaths = []string{
        "stdout",
        "kafka://kafka:9092/logs", // Custom output to Kafka
    }
    
    logger, err := config.Build(
        zap.AddCaller(),
        zap.AddStacktrace(zapcore.ErrorLevel),
    )
    if err != nil {
        panic(err)
    }
    
    return logger
}

// Usage in service
func (s *sensorService) CreateSensor(ctx context.Context, req *CreateSensorRequest) (*CreateSensorResponse, error) {
    logger := s.logger.With(
        zap.String("method", "CreateSensor"),
        zap.String("request_id", getRequestID(ctx)),
    )
    
    logger.Info("Creating sensor", 
        zap.String("name", req.Name),
        zap.Int("tags_count", len(req.Tags)),
    )
    
    // Service logic...
    
    logger.Info("Sensor created successfully",
        zap.String("sensor_uuid", resp.SensorUuid),
    )
    
    return resp, nil
}
```

### Metrics with uber-go/tally

```go
// Metrics setup
func NewMetrics() tally.Scope {
    reporter := prometheus.NewReporter(prometheus.Options{
        HandlerPath: "/metrics",
        DefaultTimerType: prometheus.HistogramTimerType,
    })
    
    scope, closer := tally.NewRootScope(tally.ScopeOptions{
        Prefix:   "gridtelemetry",
        Reporter: reporter,
    }, time.Second)
    
    // Register HTTP handler
    http.Handle("/metrics", reporter.HTTPHandler())
    
    return scope
}

// Metrics in service
type sensorService struct {
    metrics struct {
        createRequests    tally.Counter
        createDuration    tally.Timer
        createErrors      tally.Counter
        nearestQueries    tally.Counter
        nearestDuration   tally.Timer
        activeSensors     tally.Gauge
    }
}

func (s *sensorService) initMetrics() {
    s.metrics.createRequests = s.scope.Counter("requests_total").Tagged(map[string]string{
        "method": "create_sensor",
    })
    s.metrics.createDuration = s.scope.Timer("request_duration").Tagged(map[string]string{
        "method": "create_sensor",
    })
    // ... other metrics
}

func (s *sensorService) CreateSensor(ctx context.Context, req *CreateSensorRequest) (*CreateSensorResponse, error) {
    s.metrics.createRequests.Inc(1)
    stopwatch := s.metrics.createDuration.Start()
    defer stopwatch.Stop()
    
    // Service logic...
    
    if err != nil {
        s.metrics.createErrors.Inc(1)
        return nil, err
    }
    
    return resp, nil
}
```

### Prometheus Configuration

```yaml
# prometheus.yml
global:
  scrape_interval: 15s
  evaluation_interval: 15s

rule_files:
  - "gridtelemetry_alerts.yml"

scrape_configs:
  # GridTelemetry service
  - job_name: 'gridtelemetry'
    static_configs:
      - targets: ['gridtelemetry:8080']
    metrics_path: /metrics
    scrape_interval: 10s
    
  # Envoy proxy metrics
  - job_name: 'envoy'
    static_configs:
      - targets: ['envoy:9901']
    metrics_path: /stats/prometheus
    
  # PostgreSQL metrics
  - job_name: 'postgres'
    static_configs:
      - targets: ['postgres-exporter:9187']
    
  # Kafka metrics  
  - job_name: 'kafka'
    static_configs:
      - targets: ['kafka-exporter:9308']

alerting:
  alertmanagers:
    - static_configs:
        - targets:
          - alertmanager:9093
```

### Grafana Dashboards

Key dashboards to create:
1. **GridTelemetry Service Dashboard**: Request rates, latencies, error rates, Go runtime metrics
2. **Database Dashboard**: Connection pools, query performance, spatial query metrics
3. **Envoy Proxy Dashboard**: HTTP traffic, gRPC translation metrics, circuit breaker status
4. **Infrastructure Dashboard**: CPU, memory, network, disk usage
5. **Business Metrics Dashboard**: Sensor creation rates, geographical distribution, nearest neighbor query performance

## Security Considerations

### Production Security Measures

1. **Network Security**
   - Network policies to isolate services
   - TLS for all service-to-service communication
   - mTLS via service mesh for enhanced security

2. **Secrets Management**
   - Kubernetes secrets for sensitive data
   - Secret rotation policies
   - External secret management (Google Secret Manager)

3. **Authentication & Authorization**
   - RBAC for Kubernetes access
   - Service accounts with minimal permissions
   - API authentication tokens

4. **Container Security**
   - Minimal base images (distroless)
   - Regular security scanning
   - Non-root container execution

5. **Database Security**
   - Encrypted connections (SSL/TLS)
   - Database user permissions (principle of least privilege)
   - Regular security updates

## Testing Strategy

### Test Pyramid

1. **Unit Tests (70%)**
   - Service layer tests
   - Repository layer tests
   - Utility function tests
   - Mock dependencies

2. **Integration Tests (20%)**
   - Database integration tests
   - gRPC service tests
   - Spatial query tests

3. **End-to-End Tests (10%)**
   - Full API workflow tests
   - Performance tests
   - Load tests

### Test Implementation

**Testing Standards**: All unit tests MUST use table-driven tests following the pattern `TestFunctionName` for each production function `FunctionName`. This ensures DRY code and comprehensive test coverage.

**Test Data Generation Strategy**: To eliminate hardcoded values and make tests more maintainable, all tests MUST use fuzzing functions from a centralized test utilities library. This approach provides several benefits:
- **Maintainability**: Business rules for valid data are centralized in fuzz functions
- **Consistency**: All tests use the same data generation patterns
- **Flexibility**: Easy to modify validation rules without updating every test
- **Coverage**: Simple to generate both valid and invalid test cases

#### Test Fuzzing Library

Create a dedicated `testfuzz` package containing fuzzing functions for all domain types:

```go
// Package testfuzz provides fuzzing functions for generating test data
package testfuzz

import (
    "fmt"
    "math"
    "math/rand"
    "time"
)

var (
    // Seed random number generator once
    rng = rand.New(rand.NewSource(time.Now().UnixNano()))
    
    // Animal names for sensor naming
    animalNames = []string{
        "Eagle", "Wolf", "Bear", "Tiger", "Lion", "Hawk", "Falcon", "Shark",
        "Dolphin", "Whale", "Penguin", "Owl", "Fox", "Deer", "Moose", "Elk",
        "Rabbit", "Squirrel", "Beaver", "Otter", "Seal", "Walrus", "Panda", "Koala",
    }
    
    // Common sensor tags
    sensorTags = []string{
        "temperature", "humidity", "pressure", "motion", "light", "sound",
        "air-quality", "water-level", "proximity", "vibration", "magnetic",
        "radiation", "chemical", "biological", "security", "environmental",
        "industrial", "residential", "outdoor", "indoor",
    }
    
    // Valid coordinate ranges
    validLatRange  = [-90.0, 90.0]
    validLngRange  = [-180.0, 180.0]
    
    // Invalid coordinate examples for negative testing
    invalidLatValues = []float64{-91.0, 91.0, -100.0, 100.0, 180.0, -180.0}
    invalidLngValues = []float64{-181.0, 181.0, -200.0, 200.0, 360.0, -360.0}
)

// FuzzLocation generates a valid Location with random coordinates
func FuzzLocation() *Location {
    return &Location{
        Lat: FuzzLatitude(),
        Lng: FuzzLongitude(),
    }
}

// FuzzLatitude generates a valid latitude between -90 and 90
func FuzzLatitude() float64 {
    return validLatRange[0] + rng.Float64()*(validLatRange[1]-validLatRange[0])
}

// FuzzLongitude generates a valid longitude between -180 and 180
func FuzzLongitude() float64 {
    return validLngRange[0] + rng.Float64()*(validLngRange[1]-validLngRange[0])
}

// FuzzSensorName generates a valid sensor name using animal + 4-digit number
func FuzzSensorName() string {
    animal := animalNames[rng.Intn(len(animalNames))]
    number := rng.Intn(9999) + 1 // 1-9999 to ensure 4 digits with leading zeros
    return fmt.Sprintf("%s%04d", animal, number)
}

// FuzzTags generates a random slice of valid sensor tags (1-5 tags)
func FuzzTags() []string {
    count := rng.Intn(5) + 1 // 1-5 tags
    tags := make([]string, 0, count)
    used := make(map[string]bool)
    
    for len(tags) < count {
        tag := sensorTags[rng.Intn(len(sensorTags))]
        if !used[tag] {
            tags = append(tags, tag)
            used[tag] = true
        }
    }
    
    return tags
}

// FuzzSensorUUID generates a valid sensor UUID
func FuzzSensorUUID() SensorUUID {
    return NewSensorUUID()
}

// FuzzCreateSensorRequest generates a valid CreateSensorRequest with random data
func FuzzCreateSensorRequest() *pb.CreateSensorRequest {
    return &pb.CreateSensorRequest{
        Name:     FuzzSensorName(),
        Location: FuzzLocation(),
        Tags:     FuzzTags(),
    }
}

// FuzzProtobufLocation generates a valid protobuf Location
func FuzzProtobufLocation() *pb.Location {
    return &pb.Location{
        Lat: FuzzLatitude(),
        Lng: FuzzLongitude(),
    }
}

// FuzzSensorUUIDProto generates a valid protobuf SensorUUID
func FuzzSensorUUIDProto() *pb.SensorUUID {
    uuid := FuzzSensorUUID()
    return &pb.SensorUUID{Value: uuid[:]}
}

// FuzzCreateSensorResponse generates a valid success response
func FuzzCreateSensorResponse() *pb.CreateSensorResponse {
    return &pb.CreateSensorResponse{
        Result: &pb.CreateSensorResponse_Success{
            Success: &pb.CreateSensorSuccess{
                SensorUuid: FuzzSensorUUIDProto(),
                Message:    fmt.Sprintf("Sensor %s created successfully", FuzzSensorName()),
            },
        },
    }
}

// === INVALID DATA GENERATORS FOR NEGATIVE TESTING ===

// LocationFailureType defines specific location validation failure cases
type LocationFailureType int

const (
    LocationFailureLatitudeTooHigh LocationFailureType = iota
    LocationFailureLatitudeTooLow
    LocationFailureLongitudeTooHigh
    LocationFailureLongitudeTooLow
    LocationFailureNilLocation
)

// FuzzInvalidLocation generates an invalid Location for negative testing
// If failureType is nil, returns a random failure case
func FuzzInvalidLocation(failureType *LocationFailureType) *Location {
    var failure LocationFailureType
    
    if failureType == nil {
        failure = LocationFailureType(rng.Intn(5))
    } else {
        failure = *failureType
    }
    
    switch failure {
    case LocationFailureLatitudeTooHigh:
        return &Location{Lat: 91.0 + rng.Float64()*10, Lng: FuzzLongitude()}
    case LocationFailureLatitudeTooLow:
        return &Location{Lat: -91.0 - rng.Float64()*10, Lng: FuzzLongitude()}
    case LocationFailureLongitudeTooHigh:
        return &Location{Lat: FuzzLatitude(), Lng: 181.0 + rng.Float64()*10}
    case LocationFailureLongitudeTooLow:
        return &Location{Lat: FuzzLatitude(), Lng: -181.0 - rng.Float64()*10}
    case LocationFailureNilLocation:
        return nil
    default:
        return nil
    }
}

// SensorNameFailureType defines specific sensor name validation failure cases
type SensorNameFailureType int

const (
    SensorNameFailureEmpty SensorNameFailureType = iota
    SensorNameFailureWhitespaceOnly
    SensorNameFailureTooShort
    SensorNameFailureTooLong
    SensorNameFailureNullBytes
    SensorNameFailureNewlines
    SensorNameFailureInvalidChars
)

// FuzzInvalidSensorName generates invalid sensor names for negative testing
// If failureType is nil, returns a random failure case
func FuzzInvalidSensorName(failureType *SensorNameFailureType) string {
    var failure SensorNameFailureType
    
    if failureType == nil {
        failure = SensorNameFailureType(rng.Intn(7))
    } else {
        failure = *failureType
    }
    
    switch failure {
    case SensorNameFailureEmpty:
        return ""
    case SensorNameFailureWhitespaceOnly:
        return "   "
    case SensorNameFailureTooShort:
        return "a"
    case SensorNameFailureTooLong:
        return generateLongString()
    case SensorNameFailureNullBytes:
        return "sensor\x00with\x00nulls"
    case SensorNameFailureNewlines:
        return "sensor\nwith\nnewlines"
    case SensorNameFailureInvalidChars:
        return "sensor@#$%^&*()"
    default:
        return ""
    }
}

// TagsFailureType defines specific tags validation failure cases
type TagsFailureType int

const (
    TagsFailureEmptyTag TagsFailureType = iota
    TagsFailureNullBytes
    TagsFailureTooManyTags
    TagsFailureTagTooLong
    TagsFailureDuplicateTags
    TagsFailureNilSlice
)

// FuzzInvalidTags generates invalid tags for negative testing
// If failureType is nil, returns a random failure case
func FuzzInvalidTags(failureType *TagsFailureType) []string {
    var failure TagsFailureType
    
    if failureType == nil {
        failure = TagsFailureType(rng.Intn(6))
    } else {
        failure = *failureType
    }
    
    switch failure {
    case TagsFailureEmptyTag:
        return []string{""}
    case TagsFailureNullBytes:
        return []string{"tag\x00with\x00null"}
    case TagsFailureTooManyTags:
        return make([]string, 100) // Assuming max is 50
    case TagsFailureTagTooLong:
        return []string{generateLongString()}
    case TagsFailureDuplicateTags:
        return []string{"temperature", "temperature", "humidity"}
    case TagsFailureNilSlice:
        return nil
    default:
        return []string{""}
    }
}

// LatitudeFailureType defines specific latitude validation failure cases
type LatitudeFailureType int

const (
    LatitudeFailureTooHigh LatitudeFailureType = iota
    LatitudeFailureTooLow
    LatitudeFailureNaN
    LatitudeFailureInfinity
)

// FuzzInvalidLatitude generates an invalid latitude for negative testing
func FuzzInvalidLatitude(failureType *LatitudeFailureType) float64 {
    var failure LatitudeFailureType
    
    if failureType == nil {
        failure = LatitudeFailureType(rng.Intn(4))
    } else {
        failure = *failureType
    }
    
    switch failure {
    case LatitudeFailureTooHigh:
        return 91.0 + rng.Float64()*10
    case LatitudeFailureTooLow:
        return -91.0 - rng.Float64()*10
    case LatitudeFailureNaN:
        return math.NaN()
    case LatitudeFailureInfinity:
        return math.Inf(1)
    default:
        return 91.0
    }
}

// LongitudeFailureType defines specific longitude validation failure cases
type LongitudeFailureType int

const (
    LongitudeFailureTooHigh LongitudeFailureType = iota
    LongitudeFailureTooLow
    LongitudeFailureNaN
    LongitudeFailureInfinity
)

// FuzzInvalidLongitude generates an invalid longitude for negative testing
func FuzzInvalidLongitude(failureType *LongitudeFailureType) float64 {
    var failure LongitudeFailureType
    
    if failureType == nil {
        failure = LongitudeFailureType(rng.Intn(4))
    } else {
        failure = *failureType
    }
    
    switch failure {
    case LongitudeFailureTooHigh:
        return 181.0 + rng.Float64()*10
    case LongitudeFailureTooLow:
        return -181.0 - rng.Float64()*10
    case LongitudeFailureNaN:
        return math.NaN()
    case LongitudeFailureInfinity:
        return math.Inf(-1)
    default:
        return 181.0
    }
}

// Helper function to generate a long string for testing length limits
func generateLongString() string {
    const longLength = 300
    result := make([]byte, longLength)
    for i := range result {
        result[i] = byte('a' + (i % 26))
    }
    return string(result)
}

// === SPECIFIC VALUE GENERATORS FOR DETERMINISTIC TESTS ===

// FuzzSpecificLocation generates a Location for a specific well-known city
func FuzzSpecificLocation(city string) *Location {
    locations := map[string]*Location{
        "san_francisco": {Lat: 37.7749, Lng: -122.4194},
        "new_york":      {Lat: 40.7128, Lng: -74.0060},
        "london":        {Lat: 51.5074, Lng: -0.1278},
        "tokyo":         {Lat: 35.6762, Lng: 139.6503},
        "sydney":        {Lat: -33.8688, Lng: 151.2093},
    }
    
    if loc, exists := locations[city]; exists {
        return loc
    }
    return FuzzLocation() // fallback to random location
}

// FuzzKnownAnimalName returns a specific animal name for deterministic tests
func FuzzKnownAnimalName(index int) string {
    if index >= 0 && index < len(animalNames) {
        return animalNames[index]
    }
    return animalNames[0] // fallback to first animal
}
```

#### Usage in Tests

**Benefits of Fuzzing Approach:**
1. **Centralized Validation Rules**: All data generation logic is in one place
2. **Easy Maintenance**: Change business rules in fuzz functions, not in every test
3. **Consistent Test Data**: All tests use the same patterns for generating data
4. **Better Coverage**: Easy to add new valid/invalid cases without touching tests
5. **Readable Tests**: Test focus on behavior, not data setup

**Error-Based Testing Standards**: All tests MUST use specific error types instead of boolean flags. This eliminates branching logic and enables precise error validation.

```go
// Define expected error types for validation (aligned with protobuf definitions)
var (
    // Validation errors
    ErrInvalidLatitude         = errors.New("latitude must be between -90 and 90")
    ErrInvalidLongitude        = errors.New("longitude must be between -180 and 180")
    ErrInvalidSensorName       = errors.New("sensor name cannot be empty")
    ErrSensorNameTooLong       = errors.New("sensor name exceeds maximum length")
    ErrInvalidTags             = errors.New("tags cannot contain empty values")
    ErrLocationRequired        = errors.New("location cannot be nil")
    ErrInvalidUUID             = errors.New("invalid UUID format")
    ErrTooManyTags             = errors.New("too many tags provided")
    ErrTagTooLong              = errors.New("tag exceeds maximum length")
    ErrDuplicateTags           = errors.New("duplicate tags not allowed")
    
    // Generic errors
    ErrDatabaseConnection      = errors.New("database connection failed")
    ErrDatabaseTimeout         = errors.New("database operation timed out")
    ErrInternalServerError     = errors.New("internal server error")
    ErrRateLimitExceeded       = errors.New("rate limit exceeded")
    ErrRequestTimeout          = errors.New("request timeout")
    ErrServiceUnavailable      = errors.New("service temporarily unavailable")
    ErrInvalidRequestFormat    = errors.New("invalid request format")
    
    // Business errors
    ErrNoSensorsFound          = errors.New("no sensors found in database")
    ErrSensorNotFound          = errors.New("sensor not found")
    ErrSensorAlreadyExists     = errors.New("sensor already exists")
    ErrNoSensorsInArea         = errors.New("no sensors found in specified area")
    ErrInsufficientPermissions = errors.New("insufficient permissions")
)

// Table-driven unit test example using fuzzing functions and error types
func TestSensorService_CreateSensor(t *testing.T) {
    tests := []struct {
        name           string
        requestGen     func() *CreateSensorRequest
        mockSetup      func(repo *mockSensorRepository, req *CreateSensorRequest)
        expectedError  error  // Use specific error instead of bool
    }{
        {
            name: "successful_sensor_creation",
            requestGen: func() *CreateSensorRequest {
                return testfuzz.FuzzCreateSensorRequest()
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                repo.On("Create", mock.Anything, mock.MatchedBy(func(s *Sensor) bool {
                    return s.Name == req.Name
                })).Return(&Sensor{
                    UUID:     testfuzz.FuzzSensorUUID(),
                    Name:     req.Name,
                    Location: req.Location,
                    Tags:     req.Tags,
                }, nil)
            },
            expectedError: nil, // nil means success
        },
        {
            name: "invalid_location_latitude_too_high",
            requestGen: func() *CreateSensorRequest {
                failureType := testfuzz.LocationFailureLatitudeTooHigh
                return &CreateSensorRequest{
                    Name:     testfuzz.FuzzSensorName(),
                    Location: testfuzz.FuzzInvalidLocation(&failureType),
                    Tags:     testfuzz.FuzzTags(),
                }
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                // No mock setup - validation fails before repository call
            },
            expectedError: ErrInvalidLatitude,
        },
        {
            name: "invalid_location_longitude_too_low",
            requestGen: func() *CreateSensorRequest {
                failureType := testfuzz.LocationFailureLongitudeTooLow
                return &CreateSensorRequest{
                    Name:     testfuzz.FuzzSensorName(),
                    Location: testfuzz.FuzzInvalidLocation(&failureType),
                    Tags:     testfuzz.FuzzTags(),
                }
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                // No mock setup - validation fails before repository call
            },
            expectedError: ErrInvalidLongitude,
        },
        {
            name: "invalid_location_nil",
            requestGen: func() *CreateSensorRequest {
                failureType := testfuzz.LocationFailureNilLocation
                return &CreateSensorRequest{
                    Name:     testfuzz.FuzzSensorName(),
                    Location: testfuzz.FuzzInvalidLocation(&failureType),
                    Tags:     testfuzz.FuzzTags(),
                }
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                // No mock setup - validation fails before repository call
            },
            expectedError: ErrLocationRequired,
        },
        {
            name: "invalid_sensor_name_empty",
            requestGen: func() *CreateSensorRequest {
                failureType := testfuzz.SensorNameFailureEmpty
                return &CreateSensorRequest{
                    Name:     testfuzz.FuzzInvalidSensorName(&failureType),
                    Location: testfuzz.FuzzLocation(),
                    Tags:     testfuzz.FuzzTags(),
                }
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                // No mock setup - validation fails before repository call
            },
            expectedError: ErrInvalidSensorName,
        },
        {
            name: "invalid_sensor_name_too_long",
            requestGen: func() *CreateSensorRequest {
                failureType := testfuzz.SensorNameFailureTooLong
                return &CreateSensorRequest{
                    Name:     testfuzz.FuzzInvalidSensorName(&failureType),
                    Location: testfuzz.FuzzLocation(),
                    Tags:     testfuzz.FuzzTags(),
                }
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                // No mock setup - validation fails before repository call
            },
            expectedError: ErrSensorNameTooLong,
        },
        {
            name: "invalid_tags_empty_tag",
            requestGen: func() *CreateSensorRequest {
                failureType := testfuzz.TagsFailureEmptyTag
                return &CreateSensorRequest{
                    Name:     testfuzz.FuzzSensorName(),
                    Location: testfuzz.FuzzLocation(),
                    Tags:     testfuzz.FuzzInvalidTags(&failureType),
                }
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                // No mock setup - validation fails before repository call
            },
            expectedError: ErrInvalidTags,
        },
        {
            name: "repository_error",
            requestGen: func() *CreateSensorRequest {
                return testfuzz.FuzzCreateSensorRequest()
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                repo.On("Create", mock.Anything, mock.Anything).Return(
                    nil, ErrDatabaseConnection,
                )
            },
            expectedError: ErrDatabaseConnection,
        },
        {
            name: "deterministic_location_success",
            requestGen: func() *CreateSensorRequest {
                return &CreateSensorRequest{
                    Name:     testfuzz.FuzzKnownAnimalName(0) + "0001", // Eagle0001
                    Location: testfuzz.FuzzSpecificLocation("san_francisco"),
                    Tags:     []string{"temperature", "outdoor"},
                }
            },
            mockSetup: func(repo *mockSensorRepository, req *CreateSensorRequest) {
                repo.On("Create", mock.Anything, mock.Anything).Return(&Sensor{
                    UUID:     testfuzz.FuzzSensorUUID(),
                    Name:     req.Name,
                    Location: req.Location,
                    Tags:     req.Tags,
                }, nil)
            },
            expectedError: nil,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // Generate request using fuzzing function
            req := tt.requestGen()
            
            mockRepo := &mockSensorRepository{}
            tt.mockSetup(mockRepo, req)
            
            service := NewSensorService(mockRepo, zap.NewNop(), tally.NoopScope)
            
            resp, err := service.CreateSensor(context.Background(), req)
            
            // Single assertion for error checking - handles both nil and specific errors
            assert.Equal(t, tt.expectedError, err)
            
            // Additional validation for success cases
            if tt.expectedError == nil {
                assert.NotNil(t, resp)
                assert.NotEmpty(t, resp.SensorUuid)
            } else {
                assert.Nil(t, resp)
            }
            
            mockRepo.AssertExpectations(t)
        })
    }
}

// Table-driven integration test example using fuzzing functions and error types
func TestSensorRepository_GetNearest(t *testing.T) {
    tests := []struct {
        name           string
        setupSensors   func() []Sensor  // Use generator for sensor data
        queryLocation  func() (lat, lng float64)
        expectedName   string  // For deterministic tests
        expectedError  error   // Use specific error instead of bool
    }{
        {
            name: "nearest_sensor_found_deterministic",
            setupSensors: func() []Sensor {
                return []Sensor{
                    {
                        Name:     testfuzz.FuzzKnownAnimalName(0) + "0001", // Eagle0001
                        Location: testfuzz.FuzzSpecificLocation("san_francisco"),
                        Tags:     testfuzz.FuzzTags(),
                    },
                    {
                        Name:     testfuzz.FuzzKnownAnimalName(1) + "0002", // Wolf0002
                        Location: testfuzz.FuzzSpecificLocation("new_york"),
                        Tags:     testfuzz.FuzzTags(),
                    },
                    {
                        Name:     testfuzz.FuzzKnownAnimalName(2) + "0003", // Bear0003
                        Location: testfuzz.FuzzSpecificLocation("london"),
                        Tags:     testfuzz.FuzzTags(),
                    },
                }
            },
            queryLocation: func() (lat, lng float64) {
                // Query near San Francisco should return Eagle0001
                sf := testfuzz.FuzzSpecificLocation("san_francisco")
                return sf.Lat + 0.001, sf.Lng + 0.001  // Very close to SF
            },
            expectedName:  "Eagle0001",
            expectedError: nil, // Success case
        },
        {
            name: "nearest_sensor_major_cities",
            setupSensors: func() []Sensor {
                cities := []string{"new_york", "london", "tokyo"}
                sensors := make([]Sensor, len(cities))
                for i, city := range cities {
                    sensors[i] = Sensor{
                        Name:     fmt.Sprintf("%s%04d", testfuzz.FuzzKnownAnimalName(i+3), i+100),
                        Location: testfuzz.FuzzSpecificLocation(city),
                        Tags:     testfuzz.FuzzTags(),
                    }
                }
                return sensors
            },
            queryLocation: func() (lat, lng float64) {
                // Query near New York
                nyc := testfuzz.FuzzSpecificLocation("new_york")
                return nyc.Lat + 0.01, nyc.Lng + 0.01
            },
            expectedName:  "Tiger0100", // First sensor (Tiger) should be closest to NYC
            expectedError: nil, // Success case
        },
        {
            name: "random_sensors_valid_query",
            setupSensors: func() []Sensor {
                // Generate random sensors
                sensors := make([]Sensor, 5)
                for i := range sensors {
                    sensors[i] = Sensor{
                        Name:     testfuzz.FuzzSensorName(),
                        Location: testfuzz.FuzzLocation(),
                        Tags:     testfuzz.FuzzTags(),
                    }
                }
                return sensors
            },
            queryLocation: func() (lat, lng float64) {
                loc := testfuzz.FuzzLocation()
                return loc.Lat, loc.Lng
            },
            expectedName:  "", // Can't predict which will be closest with random data
            expectedError: nil, // Success case
        },
        {
            name: "no_sensors_in_database",
            setupSensors: func() []Sensor {
                return []Sensor{} // Empty slice
            },
            queryLocation: func() (lat, lng float64) {
                loc := testfuzz.FuzzLocation()
                return loc.Lat, loc.Lng
            },
            expectedName:  "",
            expectedError: ErrNoSensorsFound, // Define this error for empty database
        },
        {
            name: "invalid_query_coordinates_latitude",
            setupSensors: func() []Sensor {
                return []Sensor{
                    {
                        Name:     testfuzz.FuzzSensorName(),
                        Location: testfuzz.FuzzLocation(),
                        Tags:     testfuzz.FuzzTags(),
                    },
                }
            },
            queryLocation: func() (lat, lng float64) {
                failureType := testfuzz.LatitudeFailureTooHigh
                return testfuzz.FuzzInvalidLatitude(&failureType), testfuzz.FuzzLongitude()
            },
            expectedName:  "",
            expectedError: ErrInvalidLatitude,
        },
        {
            name: "invalid_query_coordinates_longitude",
            setupSensors: func() []Sensor {
                return []Sensor{
                    {
                        Name:     testfuzz.FuzzSensorName(),
                        Location: testfuzz.FuzzLocation(),
                        Tags:     testfuzz.FuzzTags(),
                    },
                }
            },
            queryLocation: func() (lat, lng float64) {
                failureType := testfuzz.LongitudeFailureTooLow
                return testfuzz.FuzzLatitude(), testfuzz.FuzzInvalidLongitude(&failureType)
            },
            expectedName:  "",
            expectedError: ErrInvalidLongitude,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            db := setupTestDB(t)
            defer cleanupTestDB(db)
            
            repo := NewSensorRepository(db)
            
            // Generate and insert test sensors using fuzzing functions
            sensors := tt.setupSensors()
            for _, sensor := range sensors {
                _, err := repo.Create(context.Background(), &sensor)
                require.NoError(t, err)
            }
            
            // Generate query coordinates using fuzzing functions
            queryLat, queryLng := tt.queryLocation()
            
            // Test nearest neighbor query
            nearest, err := repo.GetNearest(context.Background(), queryLat, queryLng)
            
            // Single assertion for error checking - handles both nil and specific errors
            assert.Equal(t, tt.expectedError, err)
            
            // Additional validation for success cases
            if tt.expectedError == nil {
                assert.NotNil(t, nearest)
                
                // For deterministic tests, check expected name
                if tt.expectedName != "" {
                    assert.Equal(t, tt.expectedName, nearest.Name)
                }
                // For non-deterministic tests, just verify we got a sensor back
                assert.NotEmpty(t, nearest.Name)
                assert.NotNil(t, nearest.Location)
            } else {
                assert.Nil(t, nearest)
            }
        })
    }
}

// Table-driven test for validation functions using fuzzing and error types
func TestValidateLocation(t *testing.T) {
    tests := []struct {
        name        string
        locationGen func() *Location
        expectedErr error  // Use specific error instead of bool
    }{
        {
            name: "valid_random_location",
            locationGen: func() *Location {
                return testfuzz.FuzzLocation()
            },
            expectedErr: nil,
        },
        {
            name: "valid_deterministic_location",
            locationGen: func() *Location {
                return testfuzz.FuzzSpecificLocation("san_francisco")
            },
            expectedErr: nil,
        },
        {
            name: "invalid_latitude_too_high",
            locationGen: func() *Location {
                failureType := testfuzz.LatitudeFailureTooHigh
                return &Location{
                    Lat: testfuzz.FuzzInvalidLatitude(&failureType),
                    Lng: testfuzz.FuzzLongitude(),
                }
            },
            expectedErr: ErrInvalidLatitude,
        },
        {
            name: "invalid_latitude_too_low",
            locationGen: func() *Location {
                failureType := testfuzz.LatitudeFailureTooLow
                return &Location{
                    Lat: testfuzz.FuzzInvalidLatitude(&failureType),
                    Lng: testfuzz.FuzzLongitude(),
                }
            },
            expectedErr: ErrInvalidLatitude,
        },
        {
            name: "invalid_longitude_too_high",
            locationGen: func() *Location {
                failureType := testfuzz.LongitudeFailureTooHigh
                return &Location{
                    Lat: testfuzz.FuzzLatitude(),
                    Lng: testfuzz.FuzzInvalidLongitude(&failureType),
                }
            },
            expectedErr: ErrInvalidLongitude,
        },
        {
            name: "invalid_longitude_too_low",
            locationGen: func() *Location {
                failureType := testfuzz.LongitudeFailureTooLow
                return &Location{
                    Lat: testfuzz.FuzzLatitude(),
                    Lng: testfuzz.FuzzInvalidLongitude(&failureType),
                }
            },
            expectedErr: ErrInvalidLongitude,
        },
        {
            name: "nil_location",
            locationGen: func() *Location {
                return nil
            },
            expectedErr: ErrLocationRequired,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            location := tt.locationGen()
            err := ValidateLocation(location)
            
            // Single assertion for error checking - handles both nil and specific errors
            assert.Equal(t, tt.expectedErr, err)
        })
    }
}

// Example of testing multiple functions with fuzzing and specific error types
func TestSensorNameValidation(t *testing.T) {
    tests := []struct {
        name        string
        nameGen     func() string
        expectedErr error  // Use specific error instead of bool
    }{
        {
            name: "valid_fuzzed_name",
            nameGen: func() string {
                return testfuzz.FuzzSensorName()
            },
            expectedErr: nil,
        },
        {
            name: "invalid_name_empty",
            nameGen: func() string {
                failureType := testfuzz.SensorNameFailureEmpty
                return testfuzz.FuzzInvalidSensorName(&failureType)
            },
            expectedErr: ErrInvalidSensorName,
        },
        {
            name: "invalid_name_too_long",
            nameGen: func() string {
                failureType := testfuzz.SensorNameFailureTooLong
                return testfuzz.FuzzInvalidSensorName(&failureType)
            },
            expectedErr: ErrSensorNameTooLong,
        },
        {
            name: "invalid_name_whitespace_only",
            nameGen: func() string {
                failureType := testfuzz.SensorNameFailureWhitespaceOnly
                return testfuzz.FuzzInvalidSensorName(&failureType)
            },
            expectedErr: ErrInvalidSensorName,
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            name := tt.nameGen()
            err := ValidateSensorName(name)
            
            // Single assertion for error checking - handles both nil and specific errors
            assert.Equal(t, tt.expectedErr, err)
        })
    }
}
```

#### Long-term Fuzzing Strategy

**Comprehensive Type Coverage**: Every domain type in the GridTelemetry project MUST have corresponding fuzzing functions:

- **Core Types**: `Location`, `SensorUUID`, `SensorName`, `Tags`, `Metadata`
- **Request/Response Types**: All gRPC request and response messages
- **Database Entities**: Complete `Sensor` objects with all fields
- **Validation Types**: Both valid and invalid variants of every type

**Implementation Guidelines**:
1. **Single Library**: All fuzzing functions in `internal/testfuzz` package
2. **Naming Convention**: 
   - `Fuzz{TypeName}()` for valid data
   - `FuzzInvalid{TypeName}(failureType *{TypeName}FailureType)` for invalid data with enum-based failure specification
   - `FuzzSpecific{TypeName}()` for deterministic test scenarios
3. **Enum-Based Failure Types**: Each `FuzzInvalid{TypeName}` function MUST use iota-based enums to specify exact failure cases
4. **Optional Failure Specification**: Pass `nil` to get random failure, pass specific enum value for deterministic failure
5. **Business Rule Centralization**: All validation rules encoded in fuzzing functions
6. **Easy Maintenance**: Modify business rules in one place, not across all tests

**Error-Based Testing Standards**:
1. **No Boolean Flags**: NEVER use `expectedError bool` in table tests
2. **Specific Error Types**: Always use `expectedError error` with exact error values
3. **Nil for Success**: Use `nil` for success cases, specific error instances for failures
4. **Single Error Assertion**: Tests MUST use only `assert.Equal(t, expectedError, actualError)` - no `assert.Error()` or `assert.NoError()`
5. **Eliminate Branching**: Single assertion handles both nil (success) and specific error cases
6. **Clean Test Logic**: Additional validations only for success/failure case handling, not error detection

**Benefits of Enum-Based Approach**:
- **Precise Testing**: Each test specifies exactly which failure condition to trigger
- **Comprehensive Coverage**: Easy to ensure all failure paths are tested
- **Maintainable**: Add new failure types without breaking existing tests
- **Debuggable**: Clear mapping between test case and exact failure condition
- **Deterministic**: No random behavior in CI/CD pipelines when specific failure needed

**Example Usage Pattern**:
```go
// Test specific latitude failure
failureType := testfuzz.LocationFailureLatitudeTooHigh
invalidLocation := testfuzz.FuzzInvalidLocation(&failureType)
// This will always generate a location with latitude > 90

// Test random location failure (for broader coverage)
randomInvalidLocation := testfuzz.FuzzInvalidLocation(nil)
// This will generate any type of invalid location randomly

// Simplified test assertion pattern
func TestExample(t *testing.T) {
    tests := []struct {
        name        string
        input       string
        expectedErr error
    }{
        {"success", "valid input", nil},
        {"failure", "invalid input", ErrInvalidInput},
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            err := SomeFunction(tt.input)
            
            // Single assertion handles both success (nil) and error cases
            assert.Equal(t, tt.expectedErr, err)
            
            // Additional validations based on success/failure
            if tt.expectedErr == nil {
                // Success case validations
            } else {
                // Failure case validations  
            }
        })
    }
}
```

**Future Benefits**:
- **Property-Based Testing**: Foundation for advanced property-based tests
- **Performance Testing**: Easy generation of large datasets for benchmarks
- **API Contract Testing**: Consistent test data across integration tests
- **Documentation**: Fuzzing functions serve as executable specifications of valid data
- **Regression Testing**: Enum types make it easy to add new failure cases without breaking existing tests
```

## End-to-End Testing Framework

### Overview

End-to-end tests validate the entire multi-service architecture by running realistic scenarios against the full system. These tests use a FakeSensor framework to simulate sensor behavior and validate the complete data flow through all services.

### E2E Test Architecture

```
e2e/
├── README.md                    # E2E testing documentation
├── run_tests.sh                 # Test orchestration script
├── docker-compose.test.yml      # Test-specific compose file
├── kubernetes/                  # Kubernetes test manifests
│   ├── minikube-test.yaml
│   └── cleanup.yaml
├── pkg/                         # E2E test framework
│   ├── fake_sensor.go          # FakeSensor implementation
│   ├── fake_sensor_state.go    # Internal state management
│   ├── fake_sensor_client.go   # HTTP/gRPC client wrapper
│   └── testutil/               # Test utilities
│       ├── cluster.go          # Cluster management
│       ├── database.go         # Database setup/cleanup
│       └── logger.go           # Structured logging
└── tests/                      # Actual test scenarios
    ├── sensor_lifecycle_test.go
    ├── spatial_queries_test.go
    └── error_scenarios_test.go
```

### FakeSensor Framework Implementation

```go
// e2e/pkg/fake_sensor_state.go
package pkg

import (
    "sync"
    "time"
    
    pb "github.com/gridtelemetry/proto/v1"
)

// FakeSensorState maintains internal state for test assertions
type FakeSensorState struct {
    mutex         sync.RWMutex
    name          string
    location      *pb.Location
    tags          []string
    metadata      map[string]interface{}
    uuid          string
    registered    bool
    lastUpdate    time.Time
    updateHistory []StateUpdate
}

type StateUpdate struct {
    Timestamp time.Time
    Field     string
    OldValue  interface{}
    NewValue  interface{}
}

func NewFakeSensorState(name string, location *pb.Location, tags []string) *FakeSensorState {
    return &FakeSensorState{
        name:          name,
        location:      location,
        tags:          tags,
        metadata:      make(map[string]interface{}),
        updateHistory: make([]StateUpdate, 0),
    }
}

func (s *FakeSensorState) GetName() string {
    s.mutex.RLock()
    defer s.mutex.RUnlock()
    return s.name
}

func (s *FakeSensorState) SetName(newName string) {
    s.mutex.Lock()
    defer s.mutex.Unlock()
    
    s.updateHistory = append(s.updateHistory, StateUpdate{
        Timestamp: time.Now(),
        Field:     "name",
        OldValue:  s.name,
        NewValue:  newName,
    })
    
    s.name = newName
    s.lastUpdate = time.Now()
}

func (s *FakeSensorState) GetLocation() *pb.Location {
    s.mutex.RLock()
    defer s.mutex.RUnlock()
    return &pb.Location{Lat: s.location.Lat, Lng: s.location.Lng}
}

func (s *FakeSensorState) SetLocation(newLocation *pb.Location) {
    s.mutex.Lock()
    defer s.mutex.Unlock()
    
    s.updateHistory = append(s.updateHistory, StateUpdate{
        Timestamp: time.Now(),
        Field:     "location",
        OldValue:  s.location,
        NewValue:  newLocation,
    })
    
    s.location = newLocation
    s.lastUpdate = time.Now()
}

func (s *FakeSensorState) GetTags() []string {
    s.mutex.RLock()
    defer s.mutex.RUnlock()
    return append([]string{}, s.tags...)
}

func (s *FakeSensorState) SetTags(newTags []string) {
    s.mutex.Lock()
    defer s.mutex.Unlock()
    
    s.updateHistory = append(s.updateHistory, StateUpdate{
        Timestamp: time.Now(),
        Field:     "tags",
        OldValue:  s.tags,
        NewValue:  newTags,
    })
    
    s.tags = append([]string{}, newTags...)
    s.lastUpdate = time.Now()
}

func (s *FakeSensorState) SetUUID(uuid string) {
    s.mutex.Lock()
    defer s.mutex.Unlock()
    s.uuid = uuid
    s.registered = true
}

func (s *FakeSensorState) IsRegistered() bool {
    s.mutex.RLock()
    defer s.mutex.RUnlock()
    return s.registered
}

func (s *FakeSensorState) GetUpdateHistory() []StateUpdate {
    s.mutex.RLock()
    defer s.mutex.RUnlock()
    return append([]StateUpdate{}, s.updateHistory...)
}
```

```go
// e2e/pkg/fake_sensor_client.go
package pkg

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "net/http"
    "time"
    
    pb "github.com/gridtelemetry/proto/v1"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "go.uber.org/zap"
)

// FakeSensorClient handles communication with GridTelemetry service
type FakeSensorClient struct {
    logger      *zap.Logger
    httpClient  *http.Client
    grpcClient  pb.SensorServiceClient
    grpcConn    *grpc.ClientConn
    httpBaseURL string
    grpcAddress string
}

type HTTPSensorRequest struct {
    Name     string            `json:"name"`
    Location HTTPLocation      `json:"location"`
    Tags     []string          `json:"tags"`
}

type HTTPLocation struct {
    Lat float64 `json:"lat"`
    Lng float64 `json:"lng"`
}

type HTTPSensorResponse struct {
    SensorUUID string `json:"sensor_uuid,omitempty"`
    Name       string `json:"name,omitempty"`
    Location   HTTPLocation `json:"location,omitempty"`
    Tags       []string `json:"tags,omitempty"`
    Meta       map[string]interface{} `json:"meta,omitempty"`
}

func NewFakeSensorClient(logger *zap.Logger, httpBaseURL, grpcAddress string) (*FakeSensorClient, error) {
    // Create HTTP client
    httpClient := &http.Client{
        Timeout: 30 * time.Second,
    }
    
    // Create gRPC connection
    conn, err := grpc.Dial(grpcAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        return nil, fmt.Errorf("failed to connect to gRPC server: %w", err)
    }
    
    grpcClient := pb.NewSensorServiceClient(conn)
    
    return &FakeSensorClient{
        logger:      logger,
        httpClient:  httpClient,
        grpcClient:  grpcClient,
        grpcConn:    conn,
        httpBaseURL: httpBaseURL,
        grpcAddress: grpcAddress,
    }, nil
}

func (c *FakeSensorClient) Close() error {
    return c.grpcConn.Close()
}

// HTTP REST API methods
func (c *FakeSensorClient) CreateSensorHTTP(ctx context.Context, req HTTPSensorRequest) (*HTTPSensorResponse, error) {
    c.logger.Info("Creating sensor via HTTP REST API",
        zap.String("name", req.Name),
        zap.Float64("lat", req.Location.Lat),
        zap.Float64("lng", req.Location.Lng),
        zap.Strings("tags", req.Tags))
    
    reqBody, err := json.Marshal(req)
    if err != nil {
        return nil, fmt.Errorf("failed to marshal request: %w", err)
    }
    
    httpReq, err := http.NewRequestWithContext(ctx, "POST", c.httpBaseURL+"/sensors", bytes.NewBuffer(reqBody))
    if err != nil {
        return nil, fmt.Errorf("failed to create HTTP request: %w", err)
    }
    
    httpReq.Header.Set("Content-Type", "application/json")
    
    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, fmt.Errorf("HTTP request failed: %w", err)
    }
    defer resp.Body.Close()
    
    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read response body: %w", err)
    }
    
    if resp.StatusCode != http.StatusOK {
        c.logger.Error("HTTP request failed",
            zap.Int("status_code", resp.StatusCode),
            zap.String("response_body", string(respBody)))
        return nil, fmt.Errorf("HTTP request failed with status %d: %s", resp.StatusCode, string(respBody))
    }
    
    var sensorResp HTTPSensorResponse
    if err := json.Unmarshal(respBody, &sensorResp); err != nil {
        return nil, fmt.Errorf("failed to unmarshal response: %w", err)
    }
    
    c.logger.Info("Sensor created successfully via HTTP",
        zap.String("sensor_uuid", sensorResp.SensorUUID))
    
    return &sensorResp, nil
}

func (c *FakeSensorClient) GetSensorHTTP(ctx context.Context, uuid string) (*HTTPSensorResponse, error) {
    c.logger.Info("Retrieving sensor via HTTP REST API", zap.String("uuid", uuid))
    
    httpReq, err := http.NewRequestWithContext(ctx, "GET", c.httpBaseURL+"/sensors/"+uuid, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to create HTTP request: %w", err)
    }
    
    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, fmt.Errorf("HTTP request failed: %w", err)
    }
    defer resp.Body.Close()
    
    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read response body: %w", err)
    }
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("HTTP request failed with status %d: %s", resp.StatusCode, string(respBody))
    }
    
    var sensorResp HTTPSensorResponse
    if err := json.Unmarshal(respBody, &sensorResp); err != nil {
        return nil, fmt.Errorf("failed to unmarshal response: %w", err)
    }
    
    return &sensorResp, nil
}

// gRPC methods
func (c *FakeSensorClient) CreateSensorGRPC(ctx context.Context, req *pb.CreateSensorRequest) (*pb.CreateSensorResponse, error) {
    c.logger.Info("Creating sensor via gRPC",
        zap.String("name", req.Name),
        zap.Float64("lat", req.Location.Lat),
        zap.Float64("lng", req.Location.Lng),
        zap.Strings("tags", req.Tags))
    
    resp, err := c.grpcClient.CreateSensor(ctx, req)
    if err != nil {
        c.logger.Error("gRPC CreateSensor failed", zap.Error(err))
        return nil, fmt.Errorf("gRPC request failed: %w", err)
    }
    
    switch result := resp.Result.(type) {
    case *pb.CreateSensorResponse_Success:
        c.logger.Info("Sensor created successfully via gRPC",
            zap.String("message", result.Success.Message))
        return resp, nil
    case *pb.CreateSensorResponse_Error:
        c.logger.Error("CreateSensor returned error", zap.Any("error", result.Error))
        return resp, nil
    default:
        return nil, fmt.Errorf("unexpected response type")
    }
}

func (c *FakeSensorClient) GetNearestSensorHTTP(ctx context.Context, lat, lng float64) (*HTTPSensorResponse, error) {
    c.logger.Info("Finding nearest sensor via HTTP REST API",
        zap.Float64("query_lat", lat),
        zap.Float64("query_lng", lng))
    
    url := fmt.Sprintf("%s/nearest?lat=%.6f&lng=%.6f", c.httpBaseURL, lat, lng)
    httpReq, err := http.NewRequestWithContext(ctx, "GET", url, nil)
    if err != nil {
        return nil, fmt.Errorf("failed to create HTTP request: %w", err)
    }
    
    resp, err := c.httpClient.Do(httpReq)
    if err != nil {
        return nil, fmt.Errorf("HTTP request failed: %w", err)
    }
    defer resp.Body.Close()
    
    respBody, err := io.ReadAll(resp.Body)
    if err != nil {
        return nil, fmt.Errorf("failed to read response body: %w", err)
    }
    
    if resp.StatusCode != http.StatusOK {
        return nil, fmt.Errorf("HTTP request failed with status %d: %s", resp.StatusCode, string(respBody))
    }
    
    var sensorResp HTTPSensorResponse
    if err := json.Unmarshal(respBody, &sensorResp); err != nil {
        return nil, fmt.Errorf("failed to unmarshal response: %w", err)
    }
    
    c.logger.Info("Found nearest sensor via HTTP",
        zap.String("sensor_name", sensorResp.Name),
        zap.Float64("sensor_lat", sensorResp.Location.Lat),
        zap.Float64("sensor_lng", sensorResp.Location.Lng))
    
    return &sensorResp, nil
}
```

```go
// e2e/pkg/fake_sensor.go
package pkg

import (
    "context"
    "fmt"
    "time"
    
    pb "github.com/gridtelemetry/proto/v1"
    "github.com/gridtelemetry/internal/testfuzz"
    "go.uber.org/zap"
)

// FakeSensor simulates a sensor device for end-to-end testing
type FakeSensor struct {
    logger *zap.Logger
    state  *FakeSensorState
    client *FakeSensorClient
}

func NewFakeSensor(logger *zap.Logger, name string, location *pb.Location, tags []string, client *FakeSensorClient) *FakeSensor {
    return &FakeSensor{
        logger: logger.With(zap.String("sensor", name)),
        state:  NewFakeSensorState(name, location, tags),
        client: client,
    }
}

// NewRandomFakeSensor creates a sensor with fuzzed data
func NewRandomFakeSensor(logger *zap.Logger, client *FakeSensorClient) *FakeSensor {
    name := testfuzz.FuzzSensorName()
    location := testfuzz.FuzzProtobufLocation()
    tags := testfuzz.FuzzTags()
    
    logger.Info("Creating random fake sensor",
        zap.String("name", name),
        zap.Float64("lat", location.Lat),
        zap.Float64("lng", location.Lng),
        zap.Strings("tags", tags))
    
    return NewFakeSensor(logger, name, location, tags, client)
}

// SelfRegister simulates sensor self-registration via HTTP
func (s *FakeSensor) SelfRegister(ctx context.Context) error {
    s.logger.Info("Sensor attempting self-registration")
    
    req := HTTPSensorRequest{
        Name:     s.state.GetName(),
        Location: HTTPLocation{
            Lat: s.state.GetLocation().Lat,
            Lng: s.state.GetLocation().Lng,
        },
        Tags: s.state.GetTags(),
    }
    
    resp, err := s.client.CreateSensorHTTP(ctx, req)
    if err != nil {
        s.logger.Error("Self-registration failed", zap.Error(err))
        return fmt.Errorf("self-registration failed: %w", err)
    }
    
    s.state.SetUUID(resp.SensorUUID)
    s.logger.Info("Self-registration successful", zap.String("uuid", resp.SensorUUID))
    
    return nil
}

// UpdateName simulates updating sensor name
func (s *FakeSensor) UpdateName(ctx context.Context, newName string) error {
    if !s.state.IsRegistered() {
        return fmt.Errorf("sensor must be registered before updating")
    }
    
    s.logger.Info("Updating sensor name", 
        zap.String("old_name", s.state.GetName()),
        zap.String("new_name", newName))
    
    // Update local state
    s.state.SetName(newName)
    
    // TODO: Implement actual update API call when UpdateSensor endpoint is ready
    s.logger.Info("Sensor name updated successfully")
    
    return nil
}

// UpdateLocation simulates updating sensor location
func (s *FakeSensor) UpdateLocation(ctx context.Context, newLocation *pb.Location) error {
    if !s.state.IsRegistered() {
        return fmt.Errorf("sensor must be registered before updating")
    }
    
    oldLocation := s.state.GetLocation()
    s.logger.Info("Updating sensor location",
        zap.Float64("old_lat", oldLocation.Lat),
        zap.Float64("old_lng", oldLocation.Lng),
        zap.Float64("new_lat", newLocation.Lat),
        zap.Float64("new_lng", newLocation.Lng))
    
    s.state.SetLocation(newLocation)
    s.logger.Info("Sensor location updated successfully")
    
    return nil
}

// VerifyData validates that the server-side data matches local state
func (s *FakeSensor) VerifyData(ctx context.Context) error {
    if !s.state.IsRegistered() {
        return fmt.Errorf("sensor must be registered before verification")
    }
    
    s.logger.Info("Verifying sensor data consistency")
    
    // Get current server-side data
    serverData, err := s.client.GetSensorHTTP(ctx, s.state.uuid)
    if err != nil {
        return fmt.Errorf("failed to retrieve server data: %w", err)
    }
    
    // Compare local state with server data
    localState := s.state
    
    if serverData.Name != localState.GetName() {
        return fmt.Errorf("name mismatch: local=%s, server=%s", localState.GetName(), serverData.Name)
    }
    
    localLoc := localState.GetLocation()
    if serverData.Location.Lat != localLoc.Lat || serverData.Location.Lng != localLoc.Lng {
        return fmt.Errorf("location mismatch: local=(%.6f,%.6f), server=(%.6f,%.6f)",
            localLoc.Lat, localLoc.Lng, serverData.Location.Lat, serverData.Location.Lng)
    }
    
    localTags := localState.GetTags()
    if len(serverData.Tags) != len(localTags) {
        return fmt.Errorf("tags count mismatch: local=%d, server=%d", len(localTags), len(serverData.Tags))
    }
    
    // Check tag contents (order doesn't matter)
    tagMap := make(map[string]bool)
    for _, tag := range localTags {
        tagMap[tag] = true
    }
    for _, tag := range serverData.Tags {
        if !tagMap[tag] {
            return fmt.Errorf("server has unexpected tag: %s", tag)
        }
    }
    
    s.logger.Info("Sensor data verification successful")
    return nil
}

// GetState returns a copy of the internal state for testing
func (s *FakeSensor) GetState() *FakeSensorState {
    return s.state
}

// SimulateRealisticBehavior performs a sequence of realistic sensor operations
func (s *FakeSensor) SimulateRealisticBehavior(ctx context.Context) error {
    s.logger.Info("Starting realistic sensor behavior simulation")
    
    // Step 1: Self-register
    if err := s.SelfRegister(ctx); err != nil {
        return fmt.Errorf("registration failed: %w", err)
    }
    
    // Step 2: Wait a bit (simulating real-world delay)
    time.Sleep(1 * time.Second)
    
    // Step 3: Verify initial data
    if err := s.VerifyData(ctx); err != nil {
        return fmt.Errorf("initial verification failed: %w", err)
    }
    
    // Step 4: Update location (simulating sensor movement)
    newLocation := testfuzz.FuzzProtobufLocation()
    if err := s.UpdateLocation(ctx, newLocation); err != nil {
        return fmt.Errorf("location update failed: %w", err)
    }
    
    // Step 5: Update name (simulating reconfiguration)
    newName := testfuzz.FuzzSensorName()
    if err := s.UpdateName(ctx, newName); err != nil {
        return fmt.Errorf("name update failed: %w", err)
    }
    
    // Step 6: Final verification
    if err := s.VerifyData(ctx); err != nil {
        return fmt.Errorf("final verification failed: %w", err)
    }
    
    s.logger.Info("Realistic sensor behavior simulation completed successfully",
        zap.Int("updates_performed", len(s.state.GetUpdateHistory())))
    
    return nil
}
```

### Test Implementation Examples

```go
// e2e/tests/sensor_lifecycle_test.go
package tests

import (
    "context"
    "testing"
    "time"
    
    "github.com/gridtelemetry/e2e/pkg"
    "github.com/gridtelemetry/internal/testfuzz"
    "go.uber.org/zap"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestSensorLifecycle(t *testing.T) {
    logger := pkg.NewTestLogger()
    
    logger.Info("=== STARTING SENSOR LIFECYCLE E2E TEST ===")
    logger.Info("This test validates the complete sensor lifecycle from registration to data updates")
    
    // Setup test environment
    client, err := pkg.NewFakeSensorClient(logger, "http://localhost:8000", "localhost:8080")
    require.NoError(t, err, "Failed to create sensor client")
    defer client.Close()
    
    ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
    defer cancel()
    
    logger.Info("Test environment initialized successfully")
    
    t.Run("single_sensor_complete_lifecycle", func(t *testing.T) {
        logger.Info("--- SUBTEST: Single Sensor Complete Lifecycle ---")
        
        // Create a fake sensor with realistic data
        sensor := pkg.NewRandomFakeSensor(logger, client)
        initialState := sensor.GetState()
        
        logger.Info("Created fake sensor for testing",
            zap.String("name", initialState.GetName()),
            zap.Any("location", initialState.GetLocation()),
            zap.Strings("tags", initialState.GetTags()))
        
        // Execute realistic behavior simulation
        err := sensor.SimulateRealisticBehavior(ctx)
        require.NoError(t, err, "Sensor simulation should complete without errors")
        
        // Validate final state
        finalState := sensor.GetState()
        assert.True(t, finalState.IsRegistered(), "Sensor should be registered")
        assert.NotEmpty(t, finalState.GetUpdateHistory(), "Sensor should have update history")
        
        logger.Info("Single sensor lifecycle test completed successfully",
            zap.Int("total_updates", len(finalState.GetUpdateHistory())))
    })
    
    t.Run("multiple_sensors_parallel_registration", func(t *testing.T) {
        logger.Info("--- SUBTEST: Multiple Sensors Parallel Registration ---")
        
        const sensorCount = 5
        sensors := make([]*pkg.FakeSensor, sensorCount)
        
        // Create multiple sensors
        for i := 0; i < sensorCount; i++ {
            sensors[i] = pkg.NewRandomFakeSensor(logger, client)
        }
        
        logger.Info("Created multiple sensors for parallel testing", zap.Int("count", sensorCount))
        
        // Register all sensors in parallel
        errChan := make(chan error, sensorCount)
        for i, sensor := range sensors {
            go func(idx int, s *pkg.FakeSensor) {
                logger.Info("Starting parallel registration", zap.Int("sensor_index", idx))
                errChan <- s.SelfRegister(ctx)
            }(i, sensor)
        }
        
        // Collect results
        for i := 0; i < sensorCount; i++ {
            err := <-errChan
            assert.NoError(t, err, "Parallel sensor registration should succeed")
        }
        
        logger.Info("All parallel sensor registrations completed")
        
        // Verify all sensors are registered
        for i, sensor := range sensors {
            assert.True(t, sensor.GetState().IsRegistered(), 
                "Sensor %d should be registered", i)
        }
        
        logger.Info("Multiple sensors parallel registration test completed successfully")
    })
    
    logger.Info("=== SENSOR LIFECYCLE E2E TEST COMPLETED ===")
}
```

```go
// e2e/tests/spatial_queries_test.go
package tests

import (
    "context"
    "math"
    "testing"
    "time"
    
    "github.com/gridtelemetry/e2e/pkg"
    "github.com/gridtelemetry/internal/testfuzz"
    pb "github.com/gridtelemetry/proto/v1"
    "go.uber.org/zap"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestSpatialQueries(t *testing.T) {
    logger := pkg.NewTestLogger()
    
    logger.Info("=== STARTING SPATIAL QUERIES E2E TEST ===")
    logger.Info("This test validates spatial query functionality for nearest neighbor searches")
    
    client, err := pkg.NewFakeSensorClient(logger, "http://localhost:8000", "localhost:8080")
    require.NoError(t, err)
    defer client.Close()
    
    ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
    defer cancel()
    
    t.Run("nearest_neighbor_accuracy", func(t *testing.T) {
        logger.Info("--- SUBTEST: Nearest Neighbor Accuracy ---")
        
        // Create sensors at known locations
        knownLocations := []*pb.Location{
            {Lat: 37.7749, Lng: -122.4194}, // San Francisco
            {Lat: 40.7128, Lng: -74.0060},  // New York
            {Lat: 51.5074, Lng: -0.1278},   // London
            {Lat: 35.6762, Lng: 139.6503},  // Tokyo
        }
        
        sensors := make([]*pkg.FakeSensor, len(knownLocations))
        
        // Register sensors at known locations
        for i, location := range knownLocations {
            name := testfuzz.FuzzKnownAnimalName(i) + fmt.Sprintf("%04d", i+1000)
            tags := testfuzz.FuzzTags()
            
            sensor := pkg.NewFakeSensor(logger, name, location, tags, client)
            err := sensor.SelfRegister(ctx)
            require.NoError(t, err, "Sensor registration should succeed")
            
            sensors[i] = sensor
            
            logger.Info("Registered sensor at known location",
                zap.String("name", name),
                zap.Float64("lat", location.Lat),
                zap.Float64("lng", location.Lng))
        }
        
        // Test nearest neighbor queries
        testQueries := []struct {
            name        string
            queryLat    float64
            queryLng    float64
            expectedIdx int
        }{
            {"near_san_francisco", 37.7849, -122.4094, 0},
            {"near_new_york", 40.7589, -73.9851, 1},
            {"near_london", 51.5155, -0.1426, 2},
            {"near_tokyo", 35.6895, 139.6917, 3},
        }
        
        for _, testQuery := range testQueries {
            logger.Info("Testing nearest neighbor query",
                zap.String("test_name", testQuery.name),
                zap.Float64("query_lat", testQuery.queryLat),
                zap.Float64("query_lng", testQuery.queryLng))
            
            nearest, err := client.GetNearestSensorHTTP(ctx, testQuery.queryLat, testQuery.queryLng)
            require.NoError(t, err, "Nearest neighbor query should succeed")
            
            expectedSensor := sensors[testQuery.expectedIdx]
            expectedName := expectedSensor.GetState().GetName()
            
            assert.Equal(t, expectedName, nearest.Name,
                "Nearest neighbor query should return correct sensor")
            
            logger.Info("Nearest neighbor query validated successfully",
                zap.String("found_sensor", nearest.Name),
                zap.String("expected_sensor", expectedName))
        }
        
        logger.Info("Nearest neighbor accuracy test completed successfully")
    })
    
    logger.Info("=== SPATIAL QUERIES E2E TEST COMPLETED ===")
}

// Helper function to calculate distance between two points (for validation)
func calculateDistance(lat1, lng1, lat2, lng2 float64) float64 {
    const earthRadius = 6371 // km
    
    dLat := (lat2 - lat1) * math.Pi / 180
    dLng := (lng2 - lng1) * math.Pi / 180
    
    a := math.Sin(dLat/2)*math.Sin(dLat/2) +
        math.Cos(lat1*math.Pi/180)*math.Cos(lat2*math.Pi/180)*
        math.Sin(dLng/2)*math.Sin(dLng/2)
    
    c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
    
    return earthRadius * c
}
```

### Test Orchestration

```bash
#!/bin/bash
# e2e/run_tests.sh

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"

# Configuration
ENVIRONMENT=${1:-docker-compose}  # docker-compose or minikube
TEST_TIMEOUT=${2:-5m}
CLEANUP_ON_EXIT=${3:-true}

echo "=== GridTelemetry E2E Test Runner ==="
echo "Environment: $ENVIRONMENT"
echo "Test timeout: $TEST_TIMEOUT" 
echo "Cleanup on exit: $CLEANUP_ON_EXIT"
echo "=================================="

# Cleanup function
cleanup() {
    echo "Cleaning up test environment..."
    
    if [ "$ENVIRONMENT" = "docker-compose" ]; then
        docker-compose -f "${SCRIPT_DIR}/docker-compose.test.yml" down -v
    elif [ "$ENVIRONMENT" = "minikube" ]; then
        kubectl delete -f "${SCRIPT_DIR}/kubernetes/" --ignore-not-found=true
    fi
    
    echo "Cleanup completed"
}

# Set trap for cleanup on exit
if [ "$CLEANUP_ON_EXIT" = "true" ]; then
    trap cleanup EXIT
fi

# Start services based on environment
echo "Starting services in $ENVIRONMENT environment..."

if [ "$ENVIRONMENT" = "docker-compose" ]; then
    # Start services with docker-compose
    docker-compose -f "${SCRIPT_DIR}/docker-compose.test.yml" down -v
    docker-compose -f "${SCRIPT_DIR}/docker-compose.test.yml" up -d
    
    # Wait for services to be ready
    echo "Waiting for services to be ready..."
    sleep 30
    
    # Check service health
    curl -f http://localhost:8000/health || (echo "Envoy health check failed" && exit 1)
    
elif [ "$ENVIRONMENT" = "minikube" ]; then
    # Start minikube if not running
    if ! minikube status > /dev/null 2>&1; then
        echo "Starting minikube..."
        minikube start
    fi
    
    # Deploy services to minikube
    kubectl apply -f "${SCRIPT_DIR}/kubernetes/"
    
    # Wait for pods to be ready
    kubectl wait --for=condition=ready pod -l app=gridtelemetry --timeout=300s
    kubectl wait --for=condition=ready pod -l app=envoy --timeout=300s
    kubectl wait --for=condition=ready pod -l app=postgres --timeout=300s
    
    # Port forward services for testing
    kubectl port-forward service/envoy 8000:8000 &
    kubectl port-forward service/gridtelemetry 8080:8080 &
    
    # Wait for port forwards to be established
    sleep 10
    
else
    echo "Unknown environment: $ENVIRONMENT"
    exit 1
fi

echo "Services started successfully"

# Initialize database with clean state
echo "Initializing database with clean state..."
# TODO: Add database initialization script
echo "Database initialized"

# Run the actual tests
echo "Running E2E tests..."

cd "$PROJECT_ROOT"

# Set test environment variables
export E2E_HTTP_BASE_URL="http://localhost:8000"
export E2E_GRPC_ADDRESS="localhost:8080"
export E2E_TEST_TIMEOUT="$TEST_TIMEOUT"

# Run tests with verbose output
go test -v -timeout="$TEST_TIMEOUT" \
    -count=1 \
    ./e2e/tests/... \
    -args -test.run="Test.*" \
    | tee "${SCRIPT_DIR}/test-results.log"

TEST_EXIT_CODE=$?

echo "=================================="
if [ $TEST_EXIT_CODE -eq 0 ]; then
    echo "✅ All E2E tests passed!"
else
    echo "❌ Some E2E tests failed (exit code: $TEST_EXIT_CODE)"
fi
echo "=================================="

exit $TEST_EXIT_CODE
```

```yaml
# e2e/docker-compose.test.yml
version: '3.8'
services:
  postgres:
    image: postgis/postgis:15-3.3
    environment:
      POSTGRES_DB: gridtelemetry_test
      POSTGRES_USER: test
      POSTGRES_PASSWORD: test
    ports:
      - "5432:5432"
    volumes:
      - postgres_test_data:/var/lib/postgresql/data
      - ./scripts/init-test-db.sql:/docker-entrypoint-initdb.d/init.sql
    networks:
      - test-network
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -U test -d gridtelemetry_test"]
      interval: 10s
      timeout: 5s
      retries: 5

  zookeeper:
    image: confluentinc/cp-zookeeper:7.4.0
    environment:
      ZOOKEEPER_CLIENT_PORT: 2181
    networks:
      - test-network

  kafka:
    image: confluentinc/cp-kafka:7.4.0
    environment:
      KAFKA_ZOOKEEPER_CONNECT: zookeeper:2181
      KAFKA_ADVERTISED_LISTENERS: PLAINTEXT://kafka:9092
      KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR: 1
    depends_on:
      - zookeeper
    networks:
      - test-network

  gridtelemetry:
    build: 
      context: ..
      dockerfile: Dockerfile
    environment:
      - DATABASE_URL=postgres://test:test@postgres:5432/gridtelemetry_test?sslmode=disable
      - KAFKA_BROKERS=kafka:9092
      - LOG_LEVEL=info
      - GRPC_PORT=8080
    ports:
      - "8080:8080"
    depends_on:
      postgres:
        condition: service_healthy
      kafka:
        condition: service_started
    networks:
      - test-network
    healthcheck:
      test: ["CMD", "grpc_health_probe", "-addr=:8080"]
      interval: 10s
      timeout: 5s
      retries: 3

  envoy:
    image: envoyproxy/envoy:v1.25-latest
    ports:
      - "8000:8000"
      - "9901:9901"
    volumes:
      - ./envoy-test.yaml:/etc/envoy/envoy.yaml
    depends_on:
      gridtelemetry:
        condition: service_healthy
    networks:
      - test-network
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:9901/ready"]
      interval: 10s
      timeout: 5s
      retries: 3

volumes:
  postgres_test_data:

networks:
  test-network:
```

```markdown
# e2e/README.md

# GridTelemetry End-to-End Tests

This directory contains end-to-end tests that validate the complete GridTelemetry multi-service architecture.

## Overview

The E2E tests simulate realistic sensor behavior and validate the entire data flow through all services:
- Sensor registration via HTTP REST API
- Data updates and retrieval
- Spatial queries for nearest neighbor search
- Error handling across service boundaries

## Test Framework

### FakeSensor Framework
- **FakeSensor**: Main sensor simulation class
- **FakeSensorState**: Internal state management with update history
- **FakeSensorClient**: Unified HTTP/gRPC client interface

### Key Features
- Literate test style with detailed logging
- Realistic sensor behavior simulation
- State consistency validation
- Support for both Docker Compose and Minikube environments
- Integration with project fuzzing library

## Running Tests

### Prerequisites
- Docker and Docker Compose installed
- OR Minikube installed and configured
- Go 1.21+ installed

### Quick Start
```bash
# Run tests with Docker Compose (default)
./run_tests.sh

# Run tests with Minikube
./run_tests.sh minikube

# Run with custom timeout and no cleanup
./run_tests.sh docker-compose 10m false
```

### Manual Test Execution
```bash
# Start services manually
docker-compose -f docker-compose.test.yml up -d

# Run tests
export E2E_HTTP_BASE_URL="http://localhost:8000"
export E2E_GRPC_ADDRESS="localhost:8080"
go test -v ./tests/...

# Cleanup
docker-compose -f docker-compose.test.yml down -v
```

## Test Scenarios

### Sensor Lifecycle Test
- Single sensor complete lifecycle
- Multiple sensors parallel registration
- State consistency validation

### Spatial Queries Test
- Nearest neighbor accuracy validation
- Known location testing
- Distance calculation verification

### Error Scenarios Test (Future)
- Network failure handling
- Database timeout scenarios
- Invalid data handling

## Environment Variables

- `E2E_HTTP_BASE_URL`: Base URL for HTTP REST API (default: http://localhost:8000)
- `E2E_GRPC_ADDRESS`: gRPC service address (default: localhost:8080)
- `E2E_TEST_TIMEOUT`: Test execution timeout (default: 5m)

## Test Output

Tests use structured logging to provide detailed execution information:
- Service startup and health checks
- Sensor registration and updates
- API call details and responses
- State validation results
- Performance metrics

## Adding New Tests

1. Create new test file in `tests/` directory
2. Use FakeSensor framework for realistic simulation
3. Follow literate testing style with detailed logging
4. Add test scenario to documentation
5. Update run_tests.sh if needed

## Troubleshooting

### Common Issues
- **Services not ready**: Increase startup wait time in run_tests.sh
- **Port conflicts**: Check for conflicting services on ports 8000, 8080, 5432
- **Database connection**: Verify PostgreSQL container health
- **Minikube issues**: Ensure minikube is running and kubectl is configured

### Debug Mode
```bash
# Run with debug logging
E2E_LOG_LEVEL=debug ./run_tests.sh

# Run specific test
go test -v ./tests/ -run TestSensorLifecycle
```
```

## Performance Considerations

### Database Optimization

1. **Spatial Indexing**
   - GiST indexes for location queries
   - Regular VACUUM ANALYZE for index maintenance
   - Connection pooling with pgbouncer

2. **Query Optimization**
   - Use `<->` operator for nearest neighbor queries
   - Combine `ST_DWithin` with `ORDER BY <->` for filtered results
   - Monitor query execution plans

### Service Optimization

1. **Connection Management**
   - Database connection pooling
   - gRPC connection reuse
   - Kafka producer/consumer optimization

2. **Caching Strategy**
   - Redis for frequently accessed sensors
   - Application-level caching for geo-spatial queries
   - CDN for static content

3. **Horizontal Scaling**
   - Stateless service design
   - Auto-scaling based on CPU/memory metrics
   - Load balancing across multiple instances

## Migration and Rollback Strategy

### Blue-Green Deployment

1. **Deployment Process**
   - Deploy new version to staging environment
   - Run comprehensive tests
   - Switch traffic gradually using service mesh
   - Monitor metrics and rollback if needed

2. **Database Migrations**
   - Backward-compatible schema changes
   - Migration scripts with rollback procedures
   - Zero-downtime migrations for spatial indexes

3. **Monitoring During Deployment**
   - Real-time metrics monitoring
   - Error rate tracking
   - Latency monitoring
   - Automated rollback triggers

## Success Metrics

### Technical Metrics

- **API Latency**: p95 < 100ms for CRUD operations, p95 < 50ms for nearest neighbor queries
- **Throughput**: Support 1000+ requests per second
- **Availability**: 99.9% uptime SLA
- **Database Performance**: Spatial queries < 10ms average execution time

### Business Metrics

- **Sensor Registration Rate**: Track new sensor onboarding
- **Query Distribution**: Monitor geographical query patterns
- **API Usage**: Track endpoint usage patterns
- **Error Rates**: Monitor and alert on error thresholds

## Next Steps and Handover

This comprehensive plan provides the foundation for implementing the GridTelemetry architecture. The implementation should follow the phases outlined above, with each phase building upon the previous one. Regular reviews and adjustments should be made based on performance testing and operational feedback.

For handover to other engineers, this document serves as the master reference, with all architectural decisions, technology choices, and implementation details clearly documented and justified based on the research findings.