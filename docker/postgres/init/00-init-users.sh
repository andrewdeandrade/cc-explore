#!/bin/bash
# PostgreSQL User Initialization Script
# This shell script creates the SQL for user setup with proper variable substitution

set -e

# Execute SQL with variable substitution
psql -v ON_ERROR_STOP=1 --username "$POSTGRES_USER" --dbname "$POSTGRES_DB" <<-EOSQL
    -- Create administrative user for schema management and migrations
    CREATE USER ${POSTGRES_ADMIN_USER} WITH PASSWORD '${POSTGRES_ADMIN_PASSWORD}';
    
    -- Create service user for application use
    CREATE USER ${POSTGRES_SERVICE_USER} WITH PASSWORD '${POSTGRES_SERVICE_PASSWORD}';
    
    -- Grant administrative privileges to admin user
    GRANT ALL PRIVILEGES ON DATABASE ${POSTGRES_DB} TO ${POSTGRES_ADMIN_USER};
    ALTER USER ${POSTGRES_ADMIN_USER} CREATEDB;
    ALTER USER ${POSTGRES_ADMIN_USER} CREATEROLE;
    
    -- Grant schema-level permissions to admin user
    GRANT ALL ON SCHEMA public TO ${POSTGRES_ADMIN_USER};
    GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO ${POSTGRES_ADMIN_USER};
    GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO ${POSTGRES_ADMIN_USER};
    ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO ${POSTGRES_ADMIN_USER};
    ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON SEQUENCES TO ${POSTGRES_ADMIN_USER};
    
    -- Set up search path for admin user
    ALTER USER ${POSTGRES_ADMIN_USER} SET search_path TO public;
    
    -- The service user will receive table-specific permissions after schema creation
    -- This is handled in 99-grant-service-permissions.sh
EOSQL