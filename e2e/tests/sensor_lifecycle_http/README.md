# Sensor Lifecycle Tests (HTTP REST API)

This package contains end-to-end tests that validate sensor management using the public HTTP REST API that external applications use.

## Overview

These tests ensure that sensors can be reliably managed through our public web interface. The HTTP REST API is the primary interface for external applications and user-facing features.

## Test Cases

### SingleSensorCompleteLifecycle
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

### MultipleSensorsParallelRegistration
**What it does**: Tests that multiple external applications can register sensors simultaneously.

- **Creates 5 different sensors** with unique characteristics
- **Registers all sensors simultaneously** through HTTP API
- **Verifies unique identifiers** and data integrity for each
- **Simulates realistic behavior** with complex operations on each sensor
- **Validates parallel processing** without data corruption

**Why it matters**: Ensures multiple customers or applications can use our service simultaneously without issues.

## Key Features

- **Public API Testing**: Validates the external-facing HTTP REST interface
- **Complete CRUD Operations**: Tests Create, Read, Update, Delete operations
- **Tag Management**: Tests sensor categorization and organization features
- **Update History**: Validates audit trail functionality
- **Tenancy Isolation**: Each test runs in its own isolated workspace
- **Fuzzing**: Uses random data generation to prevent test interference
- **Parallel Processing**: Tests concurrent operations for realistic multi-client scenarios
- **Real-World Data**: Uses realistic sensor names, coordinates, and metadata patterns
