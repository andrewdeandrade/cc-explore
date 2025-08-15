# End-to-End (E2E) Test Specification

This document provides a comprehensive overview of our end-to-end tests in plain English. These tests validate that the entire GridTelemetry system works correctly from a user's perspective, ensuring all components work together seamlessly.

## What Are E2E Tests?

End-to-end tests simulate real-world scenarios by testing the complete system flow from start to finish. Unlike unit tests that test individual functions, E2E tests validate that:
- The web interface works correctly
- The database stores data properly
- Different parts of the system communicate effectively
- Users can accomplish their goals successfully

## Test Architecture & Isolation

All tests use **tenancy isolation** to ensure they never interfere with each other:
- Each test gets its own isolated "workspace" (tenant)
- Tests can run simultaneously without conflicts
- Data from one test never affects another test
- **Fuzzing** generates unique random data for each test run to guarantee isolation

---

## 📋 Test Suite Overview

### 1. Sensor Lifecycle Tests (gRPC Protocol)

**File**: `sensor_lifecycle_grpc_test.go`
**Purpose**: Validates that sensors can be managed using our internal gRPC communication protocol

#### SingleSensorCompleteLifecycleGRPC
**What it does**: Tests the complete journey of managing a single sensor using direct system-to-system communication.

- **Creates a sensor** with randomized realistic data (name like "Turtle_643", GPS coordinates, metadata)
- **Retrieves the sensor** to verify all information was stored correctly
- **Updates the sensor** with new randomized data to test modification capabilities
- **Validates data consistency** throughout the entire process

**Why it matters**: Ensures our internal API can reliably create, read, and update sensor information.

#### MultipleSensorsParallelRegistrationGRPC
**What it does**: Tests that multiple sensors can be created simultaneously without conflicts.

- **Creates 5 sensors at the same time** using parallel operations
- **Verifies each sensor** gets a unique identifier and correct data
- **Confirms no data corruption** occurs during concurrent operations

**Why it matters**: Ensures the system can handle multiple simultaneous sensor registrations in real-world scenarios.

#### FakeSensorCompleteLifecycleGRPC
**What it does**: Tests realistic sensor behavior using our test sensor simulator.

- **Creates a simulated sensor** with realistic random characteristics
- **Registers the sensor** in the system using gRPC
- **Verifies all sensor data** is properly stored and retrievable
- **Tests protocol-specific behavior** (gRPC ignores tags, which is expected)

**Why it matters**: Validates that real sensors can successfully join and operate within the system.

#### FakeSensorWithTagsGRPC
**What it does**: Verifies that the gRPC protocol correctly handles sensor categorization tags.

- **Creates a sensor** with organizational tags (like "production", "outdoor", "mobile")
- **Confirms gRPC ignores tags** as designed (tags are HTTP-only feature)
- **Validates expected behavior** rather than treating ignored tags as an error

**Why it matters**: Ensures different communication protocols behave correctly with their intended feature sets.

#### MultipleFakeSensorsRealisticBehaviorGRPC
**What it does**: Tests multiple sensors performing complex, realistic operations simultaneously.

- **Creates 5 simulated sensors** with different characteristics
- **Registers all sensors in parallel** using gRPC
- **Performs data verification** for each sensor simultaneously
- **Validates system performance** under concurrent realistic workloads

**Why it matters**: Ensures the system maintains reliability and data integrity under realistic multi-sensor loads.

---

### 2. Sensor Lifecycle Tests (HTTP REST API)

**File**: `sensor_lifecycle_http_test.go`
**Purpose**: Validates that sensors can be managed using our public web API that external applications use

#### SingleSensorCompleteLifecycle
**What it does**: Tests the complete sensor management experience through our public web interface.

- **Creates a realistic sensor** with random name, location, and tags
- **Registers the sensor** through the web API
- **Verifies initial data** is correctly stored
- **Updates sensor name** with new random name
- **Updates sensor location** with new GPS coordinates
- **Updates sensor tags** for organization/categorization
- **Performs final verification** to ensure all changes were saved
- **Tracks update history** to maintain audit trail

**Why it matters**: Ensures external applications and users can successfully manage sensors through our public API.

#### MultipleSensorsParallelRegistration
**What it does**: Tests that multiple external applications can register sensors simultaneously.

- **Creates 5 different sensors** with unique characteristics
- **Registers all sensors simultaneously** through HTTP API
- **Verifies unique identifiers** and data integrity for each
- **Simulates realistic behavior** with complex operations on each sensor
- **Validates parallel processing** without data corruption

**Why it matters**: Ensures multiple customers or applications can use our service simultaneously without issues.

---

### 3. Spatial Query Tests

**File**: `spatial_queries_test.go`
**Purpose**: Validates that the system can find sensors based on their geographic location

#### NearestNeighborSearch
**What it does**: Tests finding the closest sensor to a specific location.

- **Places sensors** at known GPS coordinates around the world
- **Searches for the nearest sensor** to a target location
- **Verifies the correct sensor** is returned based on distance calculations
- **Validates geographic accuracy** of the search results

**Why it matters**: Enables users to find the closest weather station, security camera, or monitoring device to any location.

#### BoundingBoxSearch
**What it does**: Tests finding all sensors within a rectangular geographic area.

- **Creates sensors** at various locations globally
- **Defines a rectangular area** (like "all of San Francisco")
- **Searches for sensors** within those boundaries
- **Verifies only sensors** in the specified area are returned

**Why it matters**: Allows users to find all monitoring equipment in a city, region, or specific area of interest.

#### RadiusSearch
**What it does**: Tests finding sensors within a circular area around a central point.

- **Places sensors** at calculated distances from a center point
- **Performs radius-based searches** (like "within 5 miles of downtown")
- **Validates distance calculations** and inclusion/exclusion logic
- **Tests edge cases** for sensors exactly at the boundary

**Why it matters**: Enables users to find all sensors within a specific distance of any location, like "all weather stations within 10 km."

#### PolygonSearch
**What it does**: Tests finding sensors within complex, custom-shaped geographic areas.

- **Creates sensors** across different regions
- **Defines custom polygon shapes** (like city boundaries or irregular zones)
- **Searches for sensors** within these complex areas
- **Verifies geometric accuracy** of the polygon containment logic

**Why it matters**: Allows users to search within complex areas like state boundaries, watershed areas, or custom operational zones.

#### EmptySearchResults
**What it does**: Tests that searches return appropriate responses when no sensors are found.

- **Performs searches** in areas with no sensors
- **Validates empty result handling** without errors
- **Ensures system stability** when no matches exist

**Why it matters**: Ensures the system gracefully handles cases where searches don't find any sensors.

---

### 4. Error Scenario Tests

**File**: `error_scenarios_test.go`
**Purpose**: Validates that the system handles problems gracefully and provides helpful error messages

#### InvalidSensorData
**What it does**: Tests how the system responds to incorrect or malformed sensor information.

- **Attempts to create sensors** with missing required fields
- **Tests invalid data formats** (like impossible GPS coordinates)
- **Verifies appropriate error messages** are returned
- **Ensures system remains stable** despite bad input

**Why it matters**: Protects against data corruption and provides clear feedback when users make mistakes.

#### NonexistentSensorOperations
**What it does**: Tests operations on sensors that don't exist in the system.

- **Attempts to retrieve** sensors with fake identifiers
- **Tries to update** sensors that were never created
- **Tests deletion** of non-existent sensors
- **Validates proper error responses** for each scenario

**Why it matters**: Ensures the system provides clear feedback when users reference sensors that don't exist.

#### InvalidSpatialQueries
**What it does**: Tests geographic searches with incorrect parameters.

- **Performs searches** with invalid coordinates (like latitude > 90°)
- **Tests malformed search areas** (like negative radius values)
- **Validates error handling** for impossible geographic queries
- **Ensures system stability** despite invalid input

**Why it matters**: Protects against crashes and provides helpful guidance when users specify invalid geographic parameters.

#### ConcurrentConflicts
**What it does**: Tests how the system handles simultaneous conflicting operations.

- **Attempts simultaneous updates** to the same sensor
- **Tests conflicting operations** (like delete during update)
- **Validates conflict resolution** strategies
- **Ensures data consistency** is maintained

**Why it matters**: Ensures data integrity when multiple users or systems interact with the same sensors simultaneously.

#### ServiceUnavailabilityScenarios
**What it does**: Tests system behavior when components are temporarily unavailable.

- **Simulates database connectivity issues**
- **Tests timeout scenarios** for slow operations
- **Validates graceful degradation** when services are overloaded
- **Ensures appropriate error responses** during outages

**Why it matters**: Ensures users get helpful feedback during system maintenance or unexpected outages.

---

## 🎯 Test Quality Assurance

### Data Isolation & Uniqueness
- **Tenancy isolation** ensures tests never interfere with each other
- **Fuzzing technology** generates unique random data for every test run
- **No hardcoded values** that could cause conflicts between tests
- **Protocol-aware validation** ensures different APIs behave correctly

### Comprehensive Coverage
- **Full lifecycle testing** from creation through deletion
- **Both API protocols** (internal gRPC and public HTTP REST)
- **Geographic functionality** with real-world coordinate systems
- **Error handling** for all common failure scenarios
- **Performance testing** under realistic concurrent loads

### Real-World Scenarios
- **Realistic data generation** using actual sensor names, coordinates, and metadata
- **Parallel operations** simulating multiple simultaneous users
- **Complex geographic searches** using real-world location patterns
- **Edge case testing** for boundary conditions and error scenarios

---

## 📊 Success Metrics

These tests verify that GridTelemetry successfully provides:

- **Reliable sensor management** through both internal and public APIs
- **Accurate geographic search** capabilities for location-based queries
- **Robust error handling** that protects data integrity
- **High-performance operation** under concurrent user loads
- **Complete feature coverage** across all major system capabilities

When all tests pass, we can confidently deploy GridTelemetry knowing that it will work correctly for real users in production environments.
