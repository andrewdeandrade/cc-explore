-- Database cleanup script for E2E test runs
-- This script resets the database to a clean state before running tests

BEGIN;

-- Disable triggers to speed up cleanup
SET session_replication_role = replica;

-- Clear all sensor data
TRUNCATE TABLE sensors RESTART IDENTITY CASCADE;

-- Re-enable triggers
SET session_replication_role = DEFAULT;

-- Reset sequences if any
-- (RESTART IDENTITY above should handle this, but being explicit)
-- ALTER SEQUENCE IF EXISTS sensors_id_seq RESTART WITH 1;

-- Verify cleanup
DO $$
DECLARE
    sensor_count INTEGER;
BEGIN
    SELECT COUNT(*) INTO sensor_count FROM sensors;
    
    IF sensor_count = 0 THEN
        RAISE NOTICE 'E2E cleanup completed successfully - database is clean';
    ELSE
        RAISE EXCEPTION 'E2E cleanup failed - % sensors still exist', sensor_count;
    END IF;
END $$;

COMMIT;