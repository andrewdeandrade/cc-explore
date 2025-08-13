# GridTelemetry REST API Documentation

This directory contains the OpenAPI 3.0 specification for the GridTelemetry HTTP REST API.

## Files

- `openapi.yaml` - Complete OpenAPI 3.0.3 specification
- `v1/proto/` - Protocol Buffer definitions (source of truth)
- `README.md` - This file

## Quick Start

### Viewing the Documentation

You can view the API documentation in several ways:

1. **Swagger UI** (recommended for interactive testing):
   ```bash
   # Using Docker
   docker run -p 8080:8080 -e SWAGGER_JSON=/api/openapi.yaml -v $(pwd):/api swaggerapi/swagger-ui
   
   # Open http://localhost:8080 in your browser
   ```

2. **Redoc** (for clean, printable documentation):
   ```bash
   # Using Docker
   docker run -p 8080:80 -e SPEC_URL=/api/openapi.yaml -v $(pwd):/usr/share/nginx/html/api redocly/redoc
   
   # Open http://localhost:8080 in your browser
   ```

3. **VS Code** with OpenAPI extension:
   - Install the "OpenAPI (Swagger) Editor" extension
   - Open `openapi.yaml` and use the preview feature

### Testing the API

1. **Start the development environment**:
   ```bash
   ./build.sh up
   ```

2. **Test basic health check**:
   ```bash
   curl http://localhost:8000/health
   ```

3. **Create a sensor**:
   ```bash
   curl -X POST http://localhost:8000/sensors \
     -H "Content-Type: application/json" \
     -d '{
       "name": "Arctic_Fox_42",
       "description": "Test sensor",
       "type": "SENSOR_TYPE_GPS_TRACKER",
       "location": {
         "latitude": 40.7128,
         "longitude": -74.0060
       },
       "owner_id": "test-owner"
     }'
   ```

4. **Find nearest sensors**:
   ```bash
   curl "http://localhost:8000/sensors/nearest?latitude=40.7128&longitude=-74.0060&limit=5"
   ```

## API Endpoints

### Core Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/health` | Service health check |
| GET | `/sensors` | List sensors with filtering |
| POST | `/sensors` | Create a new sensor |
| GET | `/sensors/{id}` | Get sensor by ID |
| PUT | `/sensors/{id}` | Update sensor |
| DELETE | `/sensors/{id}` | Delete sensor |

### Spatial Query Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET | `/sensors/nearest` | Find nearest sensors to coordinates |
| POST | `/sensors/search` | Advanced spatial search (bounding box, radius, polygon) |

## Data Models

### Key Types

- **Sensor**: Main sensor entity with GPS coordinates and metadata
- **Coordinates**: GPS coordinates (latitude, longitude, altitude)
- **SensorType**: Enum of supported sensor types (GPS_TRACKER, WEATHER_STATION, etc.)
- **SensorStatus**: Operational status (ACTIVE, INACTIVE, MAINTENANCE, ERROR)

### Spatial Queries

The API supports three types of spatial queries:

1. **Bounding Box**: Rectangular area defined by southwest and northeast corners
2. **Radius Search**: Circular area with center point and radius in kilometers
3. **Polygon Search**: Complex polygon defined by ordered vertices

## Development

### Updating the API Documentation

The OpenAPI specification should be updated when:

1. **New endpoints are added** to `internal/service/http_routes.go`
2. **Request/response schemas change** in the proto files
3. **Error codes or status codes change**
4. **Query parameters are added or modified**

### Validation

Use OpenAPI tools to validate the specification:

```bash
# Install swagger-codegen-cli
npm install -g @apidevtools/swagger-cli

# Validate the specification
swagger-cli validate api/openapi.yaml

# Generate TypeScript client (optional)
swagger-codegen generate -i api/openapi.yaml -l typescript-fetch -o client/
```

### Integration with Build System

The API documentation is automatically validated as part of the build process:

```bash
# Full validation including API spec
./build.sh validate
```

## Examples

### Complete Sensor Lifecycle

```bash
# 1. Create a sensor
SENSOR_ID=$(curl -X POST http://localhost:8000/sensors \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test_Penguin_123",
    "type": "SENSOR_TYPE_WEATHER_STATION", 
    "location": {"latitude": 64.0685, "longitude": -21.982},
    "owner_id": "weather-team"
  }' | jq -r '.sensor.id')

# 2. Get the sensor
curl http://localhost:8000/sensors/$SENSOR_ID

# 3. Update sensor location
curl -X PUT http://localhost:8000/sensors/$SENSOR_ID \
  -H "Content-Type: application/json" \
  -d '{
    "location": {"latitude": 64.0700, "longitude": -21.980},
    "battery_level": 85.2
  }'

# 4. Search for nearby sensors
curl -X POST http://localhost:8000/sensors/search \
  -H "Content-Type: application/json" \
  -d '{
    "spatial_query": {
      "radius_search": {
        "center": {"latitude": 64.0685, "longitude": -21.982},
        "radius_km": 10.0
      }
    },
    "owner_id": "weather-team"
  }'

# 5. Delete the sensor
curl -X DELETE http://localhost:8000/sensors/$SENSOR_ID
```

### Spatial Query Examples

```bash
# Bounding box search (Manhattan area)
curl -X POST http://localhost:8000/sensors/search \
  -H "Content-Type: application/json" \
  -d '{
    "spatial_query": {
      "bounding_box": {
        "southwest": {"latitude": 40.7000, "longitude": -74.0200},
        "northeast": {"latitude": 40.7500, "longitude": -73.9500}
      }
    },
    "filters": {"status": "SENSOR_STATUS_ACTIVE"},
    "pagination": {"page_size": 20}
  }'

# Polygon search (custom area)
curl -X POST http://localhost:8000/sensors/search \
  -H "Content-Type: application/json" \
  -d '{
    "spatial_query": {
      "polygon_search": {
        "vertices": [
          {"latitude": 40.7000, "longitude": -74.0200},
          {"latitude": 40.7500, "longitude": -74.0200},
          {"latitude": 40.7500, "longitude": -73.9500},
          {"latitude": 40.7250, "longitude": -73.9700},
          {"latitude": 40.7000, "longitude": -74.0200}
        ]
      }
    }
  }'
```

## Error Handling

The API uses standard HTTP status codes:

- `200` - Success (GET, PUT)
- `201` - Created (POST)
- `204` - No Content (DELETE)
- `400` - Bad Request (validation errors)
- `404` - Not Found
- `409` - Conflict (duplicate names)
- `500` - Internal Server Error
- `503` - Service Unavailable (health check failures)

Error responses follow the standard format:

```json
{
  "error": "Human-readable error message",
  "code": "MACHINE_READABLE_ERROR_CODE",
  "details": {
    "field": "additional context"
  }
}
```

## Performance Notes

- **Spatial queries** are optimized with PostGIS R-tree indexes
- **Pagination** uses cursor-based tokens for consistent results
- **Rate limiting** applies different limits based on operation type
- **Caching** is available for frequently accessed sensor data

## Multi-tenancy

All operations are scoped by `owner_id` to provide tenant isolation:

- Sensors can only be accessed by their owner
- Spatial queries are automatically filtered by owner
- List operations respect owner boundaries

## Version Compatibility

- API Version: `v1.0.0`
- OpenAPI Version: `3.0.3` 
- Protobuf Version: `proto3`
- Minimum Client Support: HTTP/1.1

The API follows semantic versioning. Breaking changes will increment the major version and be reflected in the URL path (e.g., `/v2/sensors`).