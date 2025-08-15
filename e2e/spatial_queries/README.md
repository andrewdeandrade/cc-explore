# Spatial Query Tests

This package contains end-to-end tests that validate the system's ability to find sensors based on their geographic location.

## Overview

These tests ensure that the GridTelemetry system can accurately perform geographic searches and location-based queries using various spatial search patterns.

## Test Cases

### NearestNeighborSearch
**What it does**: Tests finding the closest sensor to a specific location.

- **Places sensors** at known GPS coordinates around the world
- **Searches for the nearest sensor** to a target location
- **Verifies the correct sensor** is returned based on distance calculations
- **Validates geographic accuracy** of the search results

**Why it matters**: Enables users to find the closest weather station, security camera, or monitoring device to any location.

### BoundingBoxSearch
**What it does**: Tests finding all sensors within a rectangular geographic area.

- **Creates sensors** at various locations globally
- **Defines a rectangular area** (like "all of San Francisco")
- **Searches for sensors** within those boundaries
- **Verifies only sensors** in the specified area are returned

**Why it matters**: Allows users to find all monitoring equipment in a city, region, or specific area of interest.

### RadiusSearch
**What it does**: Tests finding sensors within a circular area around a central point.

- **Places sensors** at calculated distances from a center point
- **Performs radius-based searches** (like "within 5 miles of downtown")
- **Validates distance calculations** and inclusion/exclusion logic
- **Tests edge cases** for sensors exactly at the boundary

**Why it matters**: Enables users to find all sensors within a specific distance of any location, like "all weather stations within 10 km."

### PolygonSearch
**What it does**: Tests finding sensors within complex, custom-shaped geographic areas.

- **Creates sensors** across different regions
- **Defines custom polygon shapes** (like city boundaries or irregular zones)
- **Searches for sensors** within these complex areas
- **Verifies geometric accuracy** of the polygon containment logic

**Why it matters**: Allows users to search within complex areas like state boundaries, watershed areas, or custom operational zones.

### EmptySearchResults
**What it does**: Tests that searches return appropriate responses when no sensors are found.

- **Performs searches** in areas with no sensors
- **Validates empty result handling** without errors
- **Ensures system stability** when no matches exist

**Why it matters**: Ensures the system gracefully handles cases where searches don't find any sensors.

## Key Features

- **Multiple Search Types**: Supports bounding box, radius, polygon, and nearest neighbor searches
- **Geographic Accuracy**: Uses real-world coordinate systems and accurate distance calculations
- **Edge Case Handling**: Tests boundary conditions and empty results
- **Performance Testing**: Validates search performance under various conditions
- **gRPC Protocol**: Uses high-performance gRPC for spatial query operations
- **Tenancy Isolation**: Each test runs in its own isolated workspace
