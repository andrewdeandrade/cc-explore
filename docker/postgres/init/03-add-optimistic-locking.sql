-- Add optimistic locking support for concurrent updates
-- This prevents concurrent update conflicts by adding a version column

-- Add version column for optimistic locking
ALTER TABLE sensors ADD COLUMN IF NOT EXISTS version BIGINT DEFAULT 1;

-- Create trigger to automatically increment version on updates
CREATE OR REPLACE FUNCTION increment_sensor_version()
RETURNS TRIGGER AS $$
BEGIN
    -- Only increment version if this is an update (not insert)
    IF TG_OP = 'UPDATE' THEN
        NEW.version = OLD.version + 1;
        NEW.updated_at = CURRENT_TIMESTAMP;
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Create trigger that runs before update
DROP TRIGGER IF EXISTS trigger_increment_sensor_version ON sensors;
CREATE TRIGGER trigger_increment_sensor_version
    BEFORE UPDATE ON sensors
    FOR EACH ROW
    EXECUTE FUNCTION increment_sensor_version();

-- Add index on version for efficient concurrent access
CREATE INDEX IF NOT EXISTS idx_sensors_version ON sensors (version);

-- Update existing sensors to have version 1 if they don't already
UPDATE sensors SET version = 1 WHERE version IS NULL;

-- Make version column NOT NULL now that all existing records have a value
ALTER TABLE sensors ALTER COLUMN version SET NOT NULL;
