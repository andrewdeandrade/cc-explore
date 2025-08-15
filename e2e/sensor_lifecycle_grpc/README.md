# Sensor Lifecycle Tests (gRPC Protocol)

This package contains end-to-end tests that validate sensor management using the internal gRPC communication protocol.

## Overview

These tests ensure that sensors can be reliably managed through our internal system-to-system communication API. The gRPC protocol is used for high-performance internal communication between services.

## Test Cases

### SingleSensorCompleteLifecycleGRPC
**What it does**: Tests the complete journey of managing a single sensor using direct system-to-system communication.

- **Creates a sensor** with randomized realistic data (name like "Turtle_643", GPS coordinates, metadata)
- **Retrieves the sensor** to verify all information was stored correctly
- **Updates the sensor** with new randomized data to test modification capabilities
- **Validates data consistency** throughout the entire process

**Why it matters**: Ensures our internal API can reliably create, read, and update sensor information.

### MultipleSensorsParallelRegistrationGRPC
**What it does**: Tests that multiple sensors can be created simultaneously without conflicts.

- **Creates 5 sensors at the same time** using parallel operations
- **Verifies each sensor** gets a unique identifier and correct data
- **Confirms no data corruption** occurs during concurrent operations

**Why it matters**: Ensures the system can handle multiple simultaneous sensor registrations in real-world scenarios.

### FakeSensorCompleteLifecycleGRPC
**What it does**: Tests realistic sensor behavior using our test sensor simulator.

- **Creates a simulated sensor** with realistic random characteristics
- **Registers the sensor** in the system using gRPC
- **Verifies all sensor data** is properly stored and retrievable
- **Tests protocol-specific behavior** (gRPC ignores tags, which is expected)

**Why it matters**: Validates that real sensors can successfully join and operate within the system.

### FakeSensorWithTagsGRPC
**What it does**: Verifies that the gRPC protocol correctly handles sensor categorization tags.

- **Creates a sensor** with organizational tags (like "production", "outdoor", "mobile")
- **Confirms gRPC ignores tags** as designed (tags are HTTP-only feature)
- **Validates expected behavior** rather than treating ignored tags as an error

**Why it matters**: Ensures different communication protocols behave correctly with their intended feature sets.

### MultipleFakeSensorsRealisticBehaviorGRPC
**What it does**: Tests multiple sensors performing complex, realistic operations simultaneously.

- **Creates 5 simulated sensors** with different characteristics
- **Registers all sensors in parallel** using gRPC
- **Performs data verification** for each sensor simultaneously
- **Validates system performance** under concurrent realistic workloads

**Why it matters**: Ensures the system maintains reliability and data integrity under realistic multi-sensor loads.

## Key Features

- **Protocol-Aware Testing**: Tests gRPC-specific behavior like tag handling
- **Tenancy Isolation**: Each test runs in its own isolated workspace
- **Fuzzing**: Uses random data generation to prevent test interference
- **Parallel Processing**: Tests concurrent operations for realistic scenarios
- **Complete Coverage**: Tests create, read, update operations and error scenarios
