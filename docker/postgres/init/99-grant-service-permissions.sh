#!/bin/bash
# Grant Service User Permissions
# This script grants minimal necessary permissions to the service user
# It runs after schema creation to grant permissions on existing objects

set -e

# Execute SQL with variable substitution
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    -- Grant connection to database
    GRANT CONNECT ON DATABASE ${POSTGRES_DB} TO ${POSTGRES_SERVICE_USER};
    
    -- Grant usage on public schema
    GRANT USAGE ON SCHEMA public TO ${POSTGRES_SERVICE_USER};
    
    -- Grant permissions on all existing tables
    GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO ${POSTGRES_SERVICE_USER};
    
    -- Grant permissions on all existing sequences (for auto-increment columns)
    GRANT USAGE, SELECT ON ALL SEQUENCES IN SCHEMA public TO ${POSTGRES_SERVICE_USER};
    
    -- Grant permissions on future tables and sequences
    ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO ${POSTGRES_SERVICE_USER};
    ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO ${POSTGRES_SERVICE_USER};
    
    -- Grant execute on functions that the service might need
    GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA public TO ${POSTGRES_SERVICE_USER};
    ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT EXECUTE ON FUNCTIONS TO ${POSTGRES_SERVICE_USER};
    
    -- Set search path for service user
    ALTER USER ${POSTGRES_SERVICE_USER} SET search_path TO public;
    
    -- Create a role for read-only access (for potential future monitoring/reporting users)
    CREATE ROLE gridtelemetry_readonly;
    GRANT CONNECT ON DATABASE ${POSTGRES_DB} TO gridtelemetry_readonly;
    GRANT USAGE ON SCHEMA public TO gridtelemetry_readonly;
    GRANT SELECT ON ALL TABLES IN SCHEMA public TO gridtelemetry_readonly;
    ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO gridtelemetry_readonly;
EOSQL