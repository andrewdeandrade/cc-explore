#!/bin/bash

# Database utility script for GridTelemetry development
# Provides common database operations for development and testing

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Source credential environment variables if available
if [[ -f "$PROJECT_ROOT/scripts/source-credentials.sh" ]]; then
    source "$PROJECT_ROOT/scripts/source-credentials.sh" >/dev/null 2>&1 || true
fi

# Database connection parameters - use environment variables with sensible defaults
DB_CONTAINER="${DB_CONTAINER:-gridtelemetry-postgres}"
DB_USER="${POSTGRES_SERVICE_USER:-gridtelemetry_service}"
DB_NAME="${POSTGRES_DB:-gridtelemetry}"
DB_PASSWORD="${POSTGRES_SERVICE_PASSWORD:-}"

# Color output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if database container is running
check_db_container() {
    if ! docker ps --format "table {{.Names}}" | grep -q "$DB_CONTAINER"; then
        log_error "Database container '$DB_CONTAINER' is not running"
        log_info "Start the environment with: ./build.sh docker-up"
        exit 1
    fi
}

# Execute SQL file in the database
exec_sql_file() {
    local sql_file="$1"
    local description="$2"
    
    if [ ! -f "$sql_file" ]; then
        log_error "SQL file not found: $sql_file"
        exit 1
    fi
    
    log_info "$description"
    if docker exec -i -e PGPASSWORD="$DB_PASSWORD" "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" < "$sql_file"; then
        log_success "Completed: $description"
    else
        log_error "Failed: $description"
        exit 1
    fi
}

# Execute SQL command directly
exec_sql_command() {
    local sql_command="$1"
    local description="$2"
    
    log_info "$description"
    if docker exec -i -e PGPASSWORD="$DB_PASSWORD" "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -c "$sql_command"; then
        log_success "Completed: $description"
    else
        log_error "Failed: $description"
        exit 1
    fi
}

# Get sensor count
get_sensor_count() {
    local count=$(docker exec -e PGPASSWORD="$DB_PASSWORD" "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME" -t -c "SELECT COUNT(*) FROM sensors;" | tr -d ' ')
    echo "$count"
}

# Main command handling
case "${1:-help}" in
    "cleanup-e2e")
        check_db_container
        exec_sql_file "$PROJECT_ROOT/docker/postgres/scripts/cleanup-e2e.sql" "Cleaning database for E2E tests"
        ;;
    
    "create-sample-data")
        check_db_container
        exec_sql_file "$PROJECT_ROOT/docker/postgres/scripts/sample-data.sql" "Creating sample development data"
        ;;
    
    "count-sensors")
        check_db_container
        count=$(get_sensor_count)
        log_info "Current sensor count: $count"
        ;;
    
    "status")
        check_db_container
        count=$(get_sensor_count)
        log_info "Database status:"
        echo "  - Container: $DB_CONTAINER (running)"
        echo "  - Sensors: $count"
        ;;
    
    "reset-dev")
        check_db_container
        log_warning "This will clean the database and add sample data"
        read -p "Continue? (y/N): " -n 1 -r
        echo
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            exec_sql_file "$PROJECT_ROOT/docker/postgres/scripts/cleanup-e2e.sql" "Cleaning database"
            exec_sql_file "$PROJECT_ROOT/docker/postgres/scripts/sample-data.sql" "Creating sample development data"
        else
            log_info "Operation cancelled"
        fi
        ;;
    
    "psql")
        check_db_container
        log_info "Connecting to database (exit with \\q)"
        docker exec -it -e PGPASSWORD="$DB_PASSWORD" "$DB_CONTAINER" psql -U "$DB_USER" -d "$DB_NAME"
        ;;
    
    "help"|*)
        echo "Database utilities for GridTelemetry development"
        echo ""
        echo "Usage: $0 <command>"
        echo ""
        echo "Commands:"
        echo "  cleanup-e2e        Clean database for E2E test runs"
        echo "  create-sample-data Create 50 sample sensors for development"
        echo "  count-sensors      Show current sensor count"
        echo "  status             Show database status"
        echo "  reset-dev          Clean database and add sample data"
        echo "  psql               Connect to database with psql"
        echo "  help               Show this help message"
        echo ""
        echo "Examples:"
        echo "  $0 cleanup-e2e     # Prepare for E2E tests"
        echo "  $0 reset-dev       # Reset to development state"
        echo "  $0 status          # Check current state"
        ;;
esac