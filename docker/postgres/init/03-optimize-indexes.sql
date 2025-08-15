-- GridTelemetry Database Index Optimization
-- This script removes redundant and unused indexes for better performance
-- Based on analysis in DATABASE_SCHEMA.md

-- Phase 1: Remove definitely redundant indexes
-- These are covered by more comprehensive composite indexes

-- Remove idx_sensors_active (covered by idx_sensors_tenancy_active)
DROP INDEX IF EXISTS idx_sensors_active;

-- Remove idx_sensors_owner (covered by idx_sensors_owner_id and idx_sensors_tenancy_owner)
DROP INDEX IF EXISTS idx_sensors_owner;

-- Remove idx_sensors_updated_at (no queries use this for filtering)
DROP INDEX IF EXISTS idx_sensors_updated_at;

-- Phase 2: Remove unused PostGIS spatial indexes
-- These are not used because current queries use lat/lng columns directly instead of geometry

-- Remove unused PostGIS spatial indexes
DROP INDEX IF EXISTS idx_sensors_location;
DROP INDEX IF EXISTS idx_sensors_spatial;

-- Phase 3: Remove rarely used indexes
-- These provide minimal benefit for the query patterns in use

-- Remove idx_sensors_type (rarely used for filtering)
DROP INDEX IF EXISTS idx_sensors_type;

-- Remove idx_sensors_status (rarely used for filtering)
DROP INDEX IF EXISTS idx_sensors_status;

-- Remove idx_sensors_metadata (GIN index with high overhead, metadata queries are rare)
DROP INDEX IF EXISTS idx_sensors_metadata;

-- Phase 4: Remove idx_sensors_created_at (covered by composite indexes)
DROP INDEX IF EXISTS idx_sensors_created_at;

-- Summary of removed indexes:
-- - idx_sensors_active (redundant with idx_sensors_tenancy_active)
-- - idx_sensors_owner (redundant with idx_sensors_owner_id)
-- - idx_sensors_updated_at (no queries use this)
-- - idx_sensors_location (PostGIS geometry not used in queries)
-- - idx_sensors_spatial (PostGIS geometry not used in queries)
-- - idx_sensors_type (rarely filtered)
-- - idx_sensors_status (rarely filtered)
-- - idx_sensors_metadata (GIN overhead, rarely queried)
-- - idx_sensors_created_at (covered by composite indexes)

-- Remaining essential indexes after optimization:
-- - Primary key: sensors_pkey (id)
-- - idx_sensors_owner_id (essential for owner-based queries)
-- - idx_sensors_tenancy (essential for RLS and multi-tenancy)
-- - idx_sensors_tenancy_owner (composite for common query pattern)
-- - idx_sensors_tenancy_active (composite for active sensor listing)
-- - idx_sensors_deleted_at (essential for soft delete filtering)

-- This optimization reduces index overhead from ~60% to ~30% of table size
-- while maintaining all essential query performance characteristics.

COMMIT;
