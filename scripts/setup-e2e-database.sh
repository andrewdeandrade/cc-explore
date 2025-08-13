#!/bin/bash

# E2E Database Setup Script
# Ensures clean database state for E2E testing
# This script wipes and recreates the database schema and test data

set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Source credential environment variables if available
if [[ -f "$PROJECT_ROOT/scripts/source-credentials.sh" ]]; then
    source "$PROJECT_ROOT/scripts/source-credentials.sh" >/dev/null 2>&1 || true
fi

# Color codes for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Print status messages
print_status() {
    echo -e "${BLUE}[E2E Setup]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Configuration - Use admin user for schema operations
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-5432}"
DB_NAME="${POSTGRES_DB:-gridtelemetry}"
# Use administrative user for E2E database setup  
DB_USER="${POSTGRES_ADMIN_USER:-gridtelemetry_admin}"
DB_PASSWORD="${POSTGRES_ADMIN_PASSWORD:-}"

# Validate required credentials are available
if [[ -z "$DB_PASSWORD" ]]; then
    print_error "POSTGRES_ADMIN_PASSWORD environment variable is required for E2E database setup"
    print_status "Please run: ./scripts/generate-all-credentials.sh --force"
    exit 1
fi

# Wait for database to be ready
wait_for_database() {
    print_status "Waiting for PostgreSQL to be ready..."
    local max_attempts=30
    local attempt=1
    
    while ! PGPASSWORD="$DB_PASSWORD" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" >/dev/null 2>&1; do
        if [ $attempt -ge $max_attempts ]; then
            print_error "Database not ready after $max_attempts attempts"
            return 1
        fi
        print_status "Attempt $attempt/$max_attempts - waiting for database..."
        sleep 2
        ((attempt++))
    done
    
    print_success "Database is ready"
}

# Clean and recreate database schema
setup_clean_database() {
    print_status "Setting up clean database schema..."
    
    # Drop all tables if they exist
    PGPASSWORD="$DB_PASSWORD" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << 'EOF'
-- Enable PostGIS extension
CREATE EXTENSION IF NOT EXISTS postgis;

-- Drop all tables (cascade to handle foreign keys)
DROP TABLE IF EXISTS sensors CASCADE;
DROP TABLE IF EXISTS sensor_data CASCADE;
DROP TABLE IF EXISTS sensor_updates CASCADE;

-- Create sensors table with PostGIS support
CREATE TABLE sensors (
    id UUID PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    description TEXT,
    type VARCHAR(50) NOT NULL,
    location GEOMETRY(POINT, 4326) NOT NULL,
    owner_id VARCHAR(255) NOT NULL,
    metadata JSONB,
    battery_level FLOAT,
    firmware_version VARCHAR(50),
    status VARCHAR(50) DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    version INTEGER DEFAULT 1
);

-- Create spatial index for efficient location queries
CREATE INDEX idx_sensors_location ON sensors USING GIST (location);

-- Create other useful indexes
CREATE INDEX idx_sensors_owner_id ON sensors (owner_id);
CREATE INDEX idx_sensors_type ON sensors (type);
CREATE INDEX idx_sensors_status ON sensors (status);
CREATE INDEX idx_sensors_created_at ON sensors (created_at);

-- Create sensor_data table for telemetry data
CREATE TABLE sensor_data (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sensor_id UUID NOT NULL REFERENCES sensors(id) ON DELETE CASCADE,
    timestamp TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    data JSONB NOT NULL,
    location GEOMETRY(POINT, 4326),
    created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes for sensor_data
CREATE INDEX idx_sensor_data_sensor_id ON sensor_data (sensor_id);
CREATE INDEX idx_sensor_data_timestamp ON sensor_data (timestamp);
CREATE INDEX idx_sensor_data_location ON sensor_data USING GIST (location);

-- Create sensor_updates table for tracking changes
CREATE TABLE sensor_updates (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    sensor_id UUID NOT NULL REFERENCES sensors(id) ON DELETE CASCADE,
    field_name VARCHAR(255) NOT NULL,
    old_value JSONB,
    new_value JSONB,
    updated_by VARCHAR(255),
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
);

-- Create indexes for sensor_updates
CREATE INDEX idx_sensor_updates_sensor_id ON sensor_updates (sensor_id);
CREATE INDEX idx_sensor_updates_updated_at ON sensor_updates (updated_at);

-- Create trigger to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    NEW.version = OLD.version + 1;
    RETURN NEW;
END;
$$ language 'plpgsql';

CREATE TRIGGER update_sensors_updated_at 
    BEFORE UPDATE ON sensors 
    FOR EACH ROW 
    EXECUTE FUNCTION update_updated_at_column();

-- Grant permissions to service user for E2E tests
-- The service user needs full permissions for E2E test operations
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO gridtelemetry_service;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO gridtelemetry_service;
EOF

    if [ $? -eq 0 ]; then
        print_success "Database schema created successfully"
    else
        print_error "Failed to create database schema"
        return 1
    fi
}

# Insert test data for E2E tests
insert_test_data() {
    print_status "Inserting test data for E2E tests..."
    
    PGPASSWORD="$DB_PASSWORD" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << 'EOF'
-- Insert test sensors for E2E testing
INSERT INTO sensors (id, name, description, type, location, owner_id, metadata, status) VALUES
(gen_random_uuid(), 'TestSensor1', 'Test sensor in San Francisco', 'GPS_TRACKER', ST_SetSRID(ST_MakePoint(-122.4194, 37.7749), 4326), 'test-owner-1', '{"test": true, "environment": "e2e"}', 'active'),
(gen_random_uuid(), 'TestSensor2', 'Test sensor in New York', 'GPS_TRACKER', ST_SetSRID(ST_MakePoint(-74.0060, 40.7128), 4326), 'test-owner-1', '{"test": true, "environment": "e2e"}', 'active'),
(gen_random_uuid(), 'TestSensor3', 'Test sensor in Los Angeles', 'WEATHER_STATION', ST_SetSRID(ST_MakePoint(-118.2437, 34.0522), 4326), 'test-owner-2', '{"test": true, "environment": "e2e"}', 'active');
EOF

    if [ $? -eq 0 ]; then
        print_success "Test data inserted successfully"
    else
        print_error "Failed to insert test data"
        return 1
    fi
}

# Verify database setup
verify_setup() {
    print_status "Verifying database setup..."
    
    local sensor_count
    sensor_count=$(PGPASSWORD="$DB_PASSWORD" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM sensors;" | xargs)
    
    if [ "$sensor_count" -eq 3 ]; then
        print_success "Database setup verified - $sensor_count test sensors found"
        return 0
    else
        print_error "Database setup verification failed - expected 3 sensors, found $sensor_count"
        return 1
    fi
}

# Find and setup PostgreSQL client
setup_postgresql_client() {
    # Try to find psql in common locations
    local psql_paths=(
        "/opt/homebrew/opt/postgresql@14/bin/psql"
        "/opt/homebrew/opt/postgresql@15/bin/psql"
        "/opt/homebrew/opt/postgresql@16/bin/psql"
        "/opt/homebrew/opt/postgresql/bin/psql"
        "/usr/local/opt/postgresql@14/bin/psql"
        "/usr/local/opt/postgresql@15/bin/psql"
        "/usr/local/opt/postgresql@16/bin/psql"
        "/usr/local/opt/postgresql/bin/psql"
        "/usr/bin/psql"
        "/usr/local/bin/psql"
        "psql"
    )
    
    for psql_path in "${psql_paths[@]}"; do
        if command -v "$psql_path" >/dev/null 2>&1; then
            export PSQL_CMD="$psql_path"
            print_status "Found PostgreSQL client: $psql_path"
            return 0
        fi
    done
    
    print_error "PostgreSQL client (psql) not found in common locations"
    print_status "Please install PostgreSQL client:"
    print_status "  macOS: brew install postgresql"
    print_status "  Ubuntu/Debian: sudo apt-get install postgresql-client"
    print_status "  RHEL/CentOS: sudo yum install postgresql"
    exit 1
}

# Main execution
main() {
    print_status "Starting E2E database setup..."
    
    setup_postgresql_client
    
    wait_for_database
    setup_clean_database
    insert_test_data
    verify_setup
    
    print_success "E2E database setup completed successfully!"
    print_status "Database is ready for E2E testing with clean state"
}

# Execute main function
main "$@"