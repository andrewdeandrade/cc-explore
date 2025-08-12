-- GridTelemetry Database Initialization Script
-- This script sets up the initial database schema with PostGIS support

-- Enable PostGIS extension
CREATE EXTENSION IF NOT EXISTS postgis;
CREATE EXTENSION IF NOT EXISTS postgis_topology;

-- Create enum types
CREATE TYPE sensor_type AS ENUM (
    'unspecified',
    'gps_tracker',
    'weather_station', 
    'vehicle_tracker',
    'iot_device'
);

CREATE TYPE sensor_status AS ENUM (
    'unspecified',
    'active',
    'inactive',
    'maintenance',
    'error'
);

-- Create sensors table with spatial indexing
CREATE TABLE IF NOT EXISTS sensors (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(100) NOT NULL,
    description TEXT,
    type sensor_type NOT NULL DEFAULT 'unspecified',
    status sensor_status NOT NULL DEFAULT 'active',
    
    -- Spatial data using PostGIS geometry type (SRID 4326 = WGS84)
    location GEOMETRY(POINT, 4326) NOT NULL,
    
    -- Separate columns for easy access (automatically updated via triggers)
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    altitude DOUBLE PRECISION DEFAULT 0.0,
    
    -- Timestamps
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    last_seen TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP WITH TIME ZONE NULL,
    
    -- Additional metadata
    metadata JSONB DEFAULT '{}',
    battery_level DOUBLE PRECISION DEFAULT 100.0 CHECK (battery_level >= 0.0 AND battery_level <= 100.0),
    firmware_version VARCHAR(50),
    owner_id VARCHAR(255) NOT NULL,
    
    -- Constraints
    CONSTRAINT valid_coordinates CHECK (
        latitude >= -90.0 AND latitude <= 90.0 AND
        longitude >= -180.0 AND longitude <= 180.0
    )
);

-- Create spatial index on location for fast spatial queries
CREATE INDEX IF NOT EXISTS idx_sensors_location ON sensors USING GIST (location);

-- Create regular indexes for common queries
CREATE INDEX IF NOT EXISTS idx_sensors_owner_id ON sensors (owner_id);
CREATE INDEX IF NOT EXISTS idx_sensors_type ON sensors (type);
CREATE INDEX IF NOT EXISTS idx_sensors_status ON sensors (status);
CREATE INDEX IF NOT EXISTS idx_sensors_created_at ON sensors (created_at);
CREATE INDEX IF NOT EXISTS idx_sensors_updated_at ON sensors (updated_at);
CREATE INDEX IF NOT EXISTS idx_sensors_deleted_at ON sensors (deleted_at);

-- Create partial index for active sensors (most common query)
CREATE INDEX IF NOT EXISTS idx_sensors_active ON sensors (created_at DESC) 
WHERE deleted_at IS NULL AND status = 'active';

-- Create spatial index for location queries
CREATE INDEX IF NOT EXISTS idx_sensors_spatial ON sensors USING GIST (location)
WHERE deleted_at IS NULL;

-- Create btree index for owner filtering
CREATE INDEX IF NOT EXISTS idx_sensors_owner ON sensors (owner_id)
WHERE deleted_at IS NULL;

-- Create GIN index on metadata for JSON queries
CREATE INDEX IF NOT EXISTS idx_sensors_metadata ON sensors USING GIN (metadata);

-- Function to update latitude/longitude columns from geometry
CREATE OR REPLACE FUNCTION update_sensor_coordinates()
RETURNS TRIGGER AS $$
BEGIN
    NEW.latitude = ST_Y(NEW.location);
    NEW.longitude = ST_X(NEW.location);
    NEW.altitude = COALESCE(ST_Z(NEW.location), NEW.altitude, 0.0);
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to automatically update coordinate columns
DROP TRIGGER IF EXISTS trigger_update_sensor_coordinates ON sensors;
CREATE TRIGGER trigger_update_sensor_coordinates
    BEFORE INSERT OR UPDATE OF location ON sensors
    FOR EACH ROW
    EXECUTE FUNCTION update_sensor_coordinates();

-- Function to create geometry from latitude/longitude
CREATE OR REPLACE FUNCTION create_sensor_location()
RETURNS TRIGGER AS $$
BEGIN
    -- Only update geometry if lat/lng changed but not geometry
    IF (TG_OP = 'UPDATE' AND (OLD.latitude != NEW.latitude OR OLD.longitude != NEW.longitude) AND ST_Equals(OLD.location, NEW.location)) 
       OR (TG_OP = 'INSERT' AND NEW.location IS NULL) THEN
        NEW.location = ST_SetSRID(ST_MakePoint(NEW.longitude, NEW.latitude), 4326);
        NEW.updated_at = CURRENT_TIMESTAMP;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to create geometry from coordinates
DROP TRIGGER IF EXISTS trigger_create_sensor_location ON sensors;
CREATE TRIGGER trigger_create_sensor_location
    BEFORE INSERT OR UPDATE OF latitude, longitude, altitude ON sensors
    FOR EACH ROW
    EXECUTE FUNCTION create_sensor_location();

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Trigger to automatically update updated_at
DROP TRIGGER IF EXISTS trigger_update_updated_at ON sensors;
CREATE TRIGGER trigger_update_updated_at
    BEFORE UPDATE ON sensors
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();

-- Database is initialized clean without any sample data
-- Sample data creation has been removed to support clean E2E testing
-- Use separate scripts for development data or simulation testing

-- Create views for common queries
CREATE OR REPLACE VIEW active_sensors AS
SELECT 
    id,
    name,
    description,
    type,
    status,
    latitude,
    longitude,
    altitude,
    created_at,
    updated_at,
    last_seen,
    metadata,
    battery_level,
    firmware_version,
    owner_id,
    ST_AsGeoJSON(location) as location_geojson
FROM sensors 
WHERE deleted_at IS NULL AND status = 'active';

-- Create view for sensor statistics
CREATE OR REPLACE VIEW sensor_statistics AS
SELECT 
    COUNT(*) as total_sensors,
    COUNT(*) FILTER (WHERE status = 'active') as active_sensors,
    COUNT(*) FILTER (WHERE status = 'inactive') as inactive_sensors,
    COUNT(*) FILTER (WHERE status = 'maintenance') as maintenance_sensors,
    COUNT(*) FILTER (WHERE status = 'error') as error_sensors,
    COUNT(DISTINCT owner_id) as unique_owners,
    AVG(battery_level) as average_battery_level,
    MIN(created_at) as oldest_sensor,
    MAX(created_at) as newest_sensor
FROM sensors
WHERE deleted_at IS NULL;

COMMIT;