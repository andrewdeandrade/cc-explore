-- GridTelemetry Database View Cleanup
-- This script removes unused database views that add overhead without benefit
-- Based on analysis in DATABASE_SCHEMA.md

-- Remove active_sensors view (no application queries use this)
-- Applications query the sensors table directly with WHERE clauses
DROP VIEW IF EXISTS active_sensors;

-- Remove sensor_statistics view (administrative only, computed on-demand when needed)
-- Statistics can be calculated with direct aggregation queries when required
DROP VIEW IF EXISTS sensor_statistics;

-- Summary of removed views:
-- - active_sensors: Not used by application code, adds maintenance overhead
-- - sensor_statistics: Administrative view that can be computed on-demand
--
-- Benefits of removal:
-- - Reduced schema complexity and maintenance overhead
-- - Eliminates view update costs when underlying tables change
-- - Cleaner database schema focused on core functionality
--
-- Note: If administrative statistics are needed in the future, they can be
-- computed with direct SQL queries or recreated as a view if usage patterns change.

COMMIT;
