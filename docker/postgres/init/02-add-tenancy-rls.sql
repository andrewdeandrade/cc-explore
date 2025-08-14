-- GridTelemetry Tenancy and Row Level Security (RLS) Setup
-- This script adds tenancy support to all existing tables and enables RLS for data isolation

-- Add tenancy column to sensors table
ALTER TABLE sensors ADD COLUMN IF NOT EXISTS tenancy VARCHAR(255) NOT NULL DEFAULT 'production';

-- Create index on tenancy for fast filtering
CREATE INDEX IF NOT EXISTS idx_sensors_tenancy ON sensors (tenancy);

-- Create composite index for common tenancy + owner queries
CREATE INDEX IF NOT EXISTS idx_sensors_tenancy_owner ON sensors (tenancy, owner_id);

-- Create composite index for tenancy + active sensors
CREATE INDEX IF NOT EXISTS idx_sensors_tenancy_active ON sensors (tenancy, created_at DESC) 
WHERE deleted_at IS NULL AND status = 'active';

-- Enable Row Level Security on sensors table
ALTER TABLE sensors ENABLE ROW LEVEL SECURITY;

-- Create RLS policy for production tenancy (full access)
CREATE POLICY production_sensors_policy ON sensors
    FOR ALL
    TO PUBLIC
    USING (tenancy = 'production')
    WITH CHECK (tenancy = 'production');

-- Create RLS policy for test tenancy isolation (each test tenant sees only its data)
CREATE POLICY test_sensors_policy ON sensors
    FOR ALL 
    TO PUBLIC
    USING (tenancy = current_setting('app.current_tenancy', true))
    WITH CHECK (tenancy = current_setting('app.current_tenancy', true));

-- Create function to set tenancy context for current session
CREATE OR REPLACE FUNCTION set_tenancy_context(tenancy_id text)
RETURNS void AS $$
BEGIN
    -- Validate tenancy format
    IF tenancy_id = 'production' THEN
        -- Production tenancy is always allowed
        PERFORM set_config('app.current_tenancy', tenancy_id, true);
    ELSIF tenancy_id LIKE 'testing/%' THEN
        -- Test tenancy must have proper format: testing/<hash>
        IF length(split_part(tenancy_id, '/', 2)) = 64 THEN
            -- Valid test tenancy with 64-character hash
            PERFORM set_config('app.current_tenancy', tenancy_id, true);
        ELSE
            RAISE EXCEPTION 'Invalid test tenancy format: %', tenancy_id;
        END IF;
    ELSE
        RAISE EXCEPTION 'Invalid tenancy format: %', tenancy_id;
    END IF;
END;
$$ LANGUAGE plpgsql;

-- Create function to get current tenancy context
CREATE OR REPLACE FUNCTION get_current_tenancy()
RETURNS text AS $$
BEGIN
    RETURN current_setting('app.current_tenancy', true);
EXCEPTION
    WHEN OTHERS THEN
        RETURN NULL;
END;
$$ LANGUAGE plpgsql;

-- Create function to validate tenancy before operations
CREATE OR REPLACE FUNCTION validate_tenancy_required()
RETURNS TRIGGER AS $$
DECLARE
    current_tenancy text;
BEGIN
    -- Get current tenancy from session
    current_tenancy := get_current_tenancy();
    
    IF current_tenancy IS NULL OR current_tenancy = '' THEN
        RAISE EXCEPTION 'Tenancy is required for all operations. Set tenancy using set_tenancy_context()';
    END IF;
    
    -- For INSERT/UPDATE, ensure the row has the correct tenancy
    IF TG_OP = 'INSERT' OR TG_OP = 'UPDATE' THEN
        NEW.tenancy = current_tenancy;
    END IF;
    
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Add trigger to enforce tenancy on all modifications
DROP TRIGGER IF EXISTS enforce_tenancy_sensors ON sensors;
CREATE TRIGGER enforce_tenancy_sensors
    BEFORE INSERT OR UPDATE ON sensors
    FOR EACH ROW
    EXECUTE FUNCTION validate_tenancy_required();

-- Update existing views to be tenancy-aware (drop first to avoid column order conflicts)
DROP VIEW IF EXISTS active_sensors;
CREATE VIEW active_sensors AS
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
    tenancy,
    ST_AsGeoJSON(location) as location_geojson
FROM sensors 
WHERE deleted_at IS NULL AND status = 'active';

-- Update sensor statistics view to be tenancy-aware
DROP VIEW IF EXISTS sensor_statistics;
CREATE VIEW sensor_statistics AS
SELECT 
    tenancy,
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
WHERE deleted_at IS NULL
GROUP BY tenancy;

-- Create helper function for test cleanup
CREATE OR REPLACE FUNCTION cleanup_test_tenancy(tenancy_pattern text)
RETURNS void AS $$
DECLARE
    deleted_count integer;
BEGIN
    -- Only allow cleanup of test tenancies
    IF tenancy_pattern NOT LIKE 'testing/%' THEN
        RAISE EXCEPTION 'Can only cleanup test tenancies matching pattern testing/%%';
    END IF;
    
    -- Delete all sensors for test tenancies matching pattern
    DELETE FROM sensors WHERE tenancy LIKE tenancy_pattern;
    GET DIAGNOSTICS deleted_count = ROW_COUNT;
    
    RAISE NOTICE 'Cleaned up % sensors for tenancy pattern %', deleted_count, tenancy_pattern;
END;
$$ LANGUAGE plpgsql;

-- Create function to list tenancies and their sensor counts
CREATE OR REPLACE FUNCTION list_tenancies()
RETURNS TABLE(tenancy text, sensor_count bigint, tenancy_type text) AS $$
BEGIN
    RETURN QUERY
    SELECT 
        s.tenancy,
        COUNT(*) as sensor_count,
        CASE 
            WHEN s.tenancy = 'production' THEN 'production'
            WHEN s.tenancy LIKE 'testing/%' THEN 'testing'
            ELSE 'unknown'
        END as tenancy_type
    FROM sensors s
    WHERE s.deleted_at IS NULL
    GROUP BY s.tenancy
    ORDER BY s.tenancy;
END;
$$ LANGUAGE plpgsql;

-- Grant necessary permissions (if using specific database users)
-- These can be uncommented and customized based on your user setup:

-- GRANT USAGE ON SCHEMA public TO gridtelemetry_app;
-- GRANT SELECT, INSERT, UPDATE, DELETE ON sensors TO gridtelemetry_app;
-- GRANT EXECUTE ON FUNCTION set_tenancy_context(text) TO gridtelemetry_app;
-- GRANT EXECUTE ON FUNCTION get_current_tenancy() TO gridtelemetry_app;
-- GRANT EXECUTE ON FUNCTION cleanup_test_tenancy(text) TO gridtelemetry_app;
-- GRANT EXECUTE ON FUNCTION list_tenancies() TO gridtelemetry_app;

COMMIT;