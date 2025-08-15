# Error Scenario Tests

This package contains end-to-end tests that validate the system handles problems gracefully and provides helpful error messages.

## Overview

These tests ensure that the GridTelemetry system maintains stability and provides clear feedback when encountering various error conditions, invalid inputs, and edge cases.

## Test Cases

### InvalidSensorData
**What it does**: Tests how the system responds to incorrect or malformed sensor information.

- **Attempts to create sensors** with missing required fields
- **Tests invalid data formats** (like impossible GPS coordinates)
- **Verifies appropriate error messages** are returned
- **Ensures system remains stable** despite bad input

**Why it matters**: Protects against data corruption and provides clear feedback when users make mistakes.

### NonexistentSensorOperations
**What it does**: Tests operations on sensors that don't exist in the system.

- **Attempts to retrieve** sensors with fake identifiers
- **Tries to update** sensors that were never created
- **Tests deletion** of non-existent sensors
- **Validates proper error responses** for each scenario

**Why it matters**: Ensures the system provides clear feedback when users reference sensors that don't exist.

### InvalidSpatialQueries
**What it does**: Tests geographic searches with incorrect parameters.

- **Performs searches** with invalid coordinates (like latitude > 90°)
- **Tests malformed search areas** (like negative radius values)
- **Validates error handling** for impossible geographic queries
- **Ensures system stability** despite invalid input

**Why it matters**: Protects against crashes and provides helpful guidance when users specify invalid geographic parameters.

### ConcurrentConflicts
**What it does**: Tests how the system handles simultaneous conflicting operations.

- **Attempts simultaneous updates** to the same sensor
- **Tests conflicting operations** (like delete during update)
- **Validates conflict resolution** strategies
- **Ensures data consistency** is maintained

**Why it matters**: Ensures data integrity when multiple users or systems interact with the same sensors simultaneously.

### ServiceUnavailabilityScenarios
**What it does**: Tests system behavior when components are temporarily unavailable.

- **Simulates database connectivity issues**
- **Tests timeout scenarios** for slow operations
- **Validates graceful degradation** when services are overloaded
- **Ensures appropriate error responses** during outages

**Why it matters**: Ensures users get helpful feedback during system maintenance or unexpected outages.

## Key Features

- **Comprehensive Error Coverage**: Tests all major error scenarios and edge cases
- **Input Validation**: Validates proper handling of malformed and invalid data
- **Graceful Degradation**: Ensures system stability under adverse conditions
- **Clear Error Messages**: Validates that users receive helpful feedback
- **Protocol Testing**: Tests error handling across both gRPC and HTTP APIs
- **Service Resilience**: Tests behavior during simulated service outages
- **Data Integrity**: Ensures errors don't corrupt system data or state
