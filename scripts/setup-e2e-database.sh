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
    local max_attempts=60  # Increased from 30 to allow more time
    local attempt=1

    # First, wait for PostgreSQL to be accepting connections (use superuser)
    while ! PGPASSWORD="${POSTGRES_PASSWORD:-}" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U postgres -d "$DB_NAME" -c "SELECT 1;" >/dev/null 2>&1; do
        if [ $attempt -ge $max_attempts ]; then
            print_error "PostgreSQL not accepting connections after $max_attempts attempts"
            return 1
        fi
        print_status "Attempt $attempt/$max_attempts - waiting for PostgreSQL connectivity..."
        sleep 2
        ((attempt++))
    done

    print_status "PostgreSQL connected, waiting for initialization to complete..."

    # Now wait for complete schema initialization (tenancy functions, sensors table, and admin user)
    attempt=1
    while ! PGPASSWORD="${POSTGRES_PASSWORD:-}" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U postgres -d "$DB_NAME" -c "
        SELECT 1 FROM information_schema.tables WHERE table_name = 'sensors'
        AND EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'set_tenancy_context')
        AND EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'get_current_tenancy')
        AND EXISTS (SELECT 1 FROM pg_user WHERE usename = '$DB_USER');
    " >/dev/null 2>&1; do
        if [ $attempt -ge $max_attempts ]; then
            print_error "Database initialization not complete after $max_attempts attempts"
            print_status "Please check PostgreSQL logs: docker logs gridtelemetry-postgres"
            return 1
        fi
        print_status "Attempt $attempt/$max_attempts - waiting for initialization (schema and users)..."
        sleep 3  # Longer sleep for initialization
        ((attempt++))
    done

    # Final verification: can we connect as the admin user?
    print_status "Verifying admin user access..."
    if ! PGPASSWORD="$DB_PASSWORD" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" -c "SELECT 1;" >/dev/null 2>&1; then
        print_error "Cannot connect as admin user '$DB_USER' - password may be incorrect"
        print_status "This usually happens when credentials change but PostgreSQL volume persists"
        print_status "Solution: ./build.sh docker-down and remove volumes, then retry"
        return 1
    fi

    print_success "Database is ready with admin user access"
}

# Clean existing test data
setup_clean_database() {
    print_status "Cleaning existing test data..."

    # Clean existing test data, but preserve schema (which is created by init scripts)
    # Use production tenancy for E2E setup to access all test tenancy data
    if PGPASSWORD="$DB_PASSWORD" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << 'EOF'; then
-- Set production tenancy to access all test data for cleanup
SELECT set_tenancy_context('production');

-- Clean up any existing test data (including old E2E pattern and any test tenancies)
DELETE FROM sensors WHERE metadata->>'environment' = 'e2e';
DELETE FROM sensors WHERE tenancy LIKE 'testing/%';

-- Verify that schema exists and is accessible
SELECT COUNT(*) as table_count FROM information_schema.tables
WHERE table_schema = 'public' AND table_name = 'sensors';
EOF
        print_success "Database cleaned successfully"
    else
        print_error "Failed to clean database"
        return 1
    fi
}

# Insert test data for E2E tests
insert_test_data() {
    print_status "Inserting test data for E2E tests..."

    # Note: With the new tenancy system, test data will be created automatically by the tenancy-aware
    # test client during test execution. Each test run gets its own isolated tenancy context.
    # We no longer need to pre-populate test data in the database setup phase.
    print_status "Test data will be created automatically by tenancy-aware test client"
    print_success "Test data setup completed (delegated to test client)"
}

# Verify database setup
verify_setup() {
    print_status "Verifying database setup..."

    # Verify database schema and RLS are working
    if PGPASSWORD="$DB_PASSWORD" "$PSQL_CMD" -h "$DB_HOST" -p "$DB_PORT" -U "$DB_USER" -d "$DB_NAME" << 'EOF'; then
-- Set production tenancy to verify RLS is working
SELECT set_tenancy_context('production');

-- Verify tenancy functions exist and work
SELECT 'Tenancy functions verified' as status WHERE
    EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'set_tenancy_context') AND
    EXISTS (SELECT 1 FROM pg_proc WHERE proname = 'get_current_tenancy') AND
    get_current_tenancy() = 'production';

-- Verify sensors table has tenancy column and RLS is enabled
SELECT 'RLS enabled and tenancy column exists' as status
FROM pg_class c
JOIN pg_attribute a ON a.attrelid = c.oid
WHERE c.relname = 'sensors'
AND a.attname = 'tenancy'
AND c.relrowsecurity = true;

-- Test creating and reading a test sensor to verify RLS works
INSERT INTO sensors (id, name, description, type, location, owner_id, metadata, status, tenancy) VALUES
(gen_random_uuid(), 'RLS_Test_Sensor', 'Test sensor for RLS verification', 'gps_tracker',
 ST_SetSRID(ST_MakePoint(-122.4194, 37.7749), 4326), 'rls-test-owner',
 '{"test": true, "rls_verification": true}', 'active', 'production');

-- Verify we can read the sensor we just created
SELECT COUNT(*) as verification_sensors FROM sensors WHERE name = 'RLS_Test_Sensor';

-- Clean up the verification sensor
DELETE FROM sensors WHERE name = 'RLS_Test_Sensor';
EOF
        print_success "Database setup verified - tenancy system operational"
        return 0
    else
        print_error "Database setup verification failed - tenancy system not working"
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
