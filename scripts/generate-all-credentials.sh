#!/bin/bash

# GridTelemetry Unified Credential Generation Script
# Generates service-specific environment files and developer reference
# This script replaces all previous credential generation scripts

set -euo pipefail

# Color codes for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[Credentials]${NC} $1"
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

# Configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Credential file paths
POSTGRES_ENV="$PROJECT_ROOT/.env.postgres"
GRAFANA_ENV="$PROJECT_ROOT/.env.grafana"
GRIDTELEMETRY_ENV="$PROJECT_ROOT/.env.gridtelemetry"
DEVELOPER_CREDS="$PROJECT_ROOT/DEVELOPER-CREDENTIALS.yaml"

# Generate secure random password
generate_password() {
    local length=${1:-24}
    if command -v openssl &> /dev/null; then
        openssl rand -base64 32 | tr -d "=+/" | cut -c1-"$length"
    else
        # Fallback if openssl not available
        head -c 1000 /dev/urandom | tr -dc 'A-Za-z0-9' | head -c "$length"
    fi
}

# Global variables for credentials (will be set by generate_credentials)
POSTGRES_SUPERUSER_PASSWORD=""
POSTGRES_ADMIN_PASSWORD=""
POSTGRES_SERVICE_PASSWORD=""
GRAFANA_ADMIN_PASSWORD=""
POSTGRES_DB="gridtelemetry"
POSTGRES_ADMIN_USER="gridtelemetry_admin"
POSTGRES_SERVICE_USER="gridtelemetry_service"
DATABASE_SERVICE_URL=""
DATABASE_ADMIN_URL=""

# Generate all credentials
generate_credentials() {
    print_status "Generating secure credentials for all services..."
    
    # Generate unique passwords for each service/user
    POSTGRES_SUPERUSER_PASSWORD=$(generate_password 32)
    POSTGRES_ADMIN_PASSWORD=$(generate_password 24)
    POSTGRES_SERVICE_PASSWORD=$(generate_password 24)
    GRAFANA_ADMIN_PASSWORD=$(generate_password 20)
    
    # Construct service URLs (always use SSL for security)
    DATABASE_SERVICE_URL="postgres://$POSTGRES_SERVICE_USER:$POSTGRES_SERVICE_PASSWORD@postgres:5432/$POSTGRES_DB?sslmode=require"
    DATABASE_ADMIN_URL="postgres://$POSTGRES_ADMIN_USER:$POSTGRES_ADMIN_PASSWORD@postgres:5432/$POSTGRES_DB?sslmode=require"
    
    print_success "All credentials generated successfully!"
}

# Create PostgreSQL environment file
create_postgres_env() {
    print_status "Creating PostgreSQL environment file..."
    
    cat > "$POSTGRES_ENV" << EOF
# PostgreSQL Container Environment Variables
# Generated: $(date)
# Used by: postgres container only

# PostgreSQL superuser (postgres) credentials
POSTGRES_PASSWORD=$POSTGRES_SUPERUSER_PASSWORD
POSTGRES_DB=$POSTGRES_DB

# Administrative user (for schema management, migrations)
POSTGRES_ADMIN_USER=$POSTGRES_ADMIN_USER
POSTGRES_ADMIN_PASSWORD=$POSTGRES_ADMIN_PASSWORD

# Service user (for application connections)
POSTGRES_SERVICE_USER=$POSTGRES_SERVICE_USER
POSTGRES_SERVICE_PASSWORD=$POSTGRES_SERVICE_PASSWORD
EOF

    chmod 600 "$POSTGRES_ENV"
    print_success "PostgreSQL environment file created: $(basename "$POSTGRES_ENV")"
}

# Create Grafana environment file
create_grafana_env() {
    print_status "Creating Grafana environment file..."
    
    cat > "$GRAFANA_ENV" << EOF
# Grafana Container Environment Variables
# Generated: $(date)
# Used by: grafana container only

# Grafana admin credentials (using Grafana's expected environment variable name)
GF_SECURITY_ADMIN_PASSWORD=$GRAFANA_ADMIN_PASSWORD
GRAFANA_ADMIN_PASSWORD=$GRAFANA_ADMIN_PASSWORD
EOF

    chmod 600 "$GRAFANA_ENV"
    print_success "Grafana environment file created: $(basename "$GRAFANA_ENV")"
}

# Create GridTelemetry service environment file
create_gridtelemetry_env() {
    print_status "Creating GridTelemetry service environment file..."
    
    cat > "$GRIDTELEMETRY_ENV" << EOF
# GridTelemetry Service Container Environment Variables
# Generated: $(date)
# Used by: gridtelemetry-service container only

# Database connection (service user)
DATABASE_SERVICE_URL=$DATABASE_SERVICE_URL
DATA_DATABASE_SOURCE=$DATABASE_SERVICE_URL

# External service connections (no auth required in development)
REDIS_URL=redis:6379
DATA_REDIS_ADDR=redis:6379
KAFKA_BROKERS=kafka:9092

# Observability endpoints
JAEGER_ENDPOINT=http://jaeger:14268/api/traces
PROMETHEUS_ENDPOINT=http://prometheus:9090

# Service configuration
LOG_LEVEL=info
LOG_FORMAT=json
METRICS_ENABLED=true
METRICS_PORT=9000
EOF

    chmod 600 "$GRIDTELEMETRY_ENV"
    print_success "GridTelemetry service environment file created: $(basename "$GRIDTELEMETRY_ENV")"
}

# Create developer reference file
create_developer_reference() {
    print_status "Creating developer reference file..."
    
    cat > "$DEVELOPER_CREDS" << EOF
# GridTelemetry Development Credentials Reference
# Generated: $(date)
# 
# This file contains all development credentials in human-readable format
# Use these for manual connections when docker-compose is running
# 
# ⚠️  NEVER commit this file to version control
# ⚠️  These credentials are for DEVELOPMENT use only

database:
  host: localhost
  port: 5432
  name: $POSTGRES_DB
  
  # PostgreSQL superuser (full admin access)
  superuser:
    username: postgres
    password: "$POSTGRES_SUPERUSER_PASSWORD"
    connection_url: "postgres://postgres:$POSTGRES_SUPERUSER_PASSWORD@localhost:5432/$POSTGRES_DB?sslmode=require"
  
  # Administrative user (schema management, migrations)
  admin:
    username: $POSTGRES_ADMIN_USER
    password: "$POSTGRES_ADMIN_PASSWORD"
    connection_url: "$DATABASE_ADMIN_URL"
    psql_command: "PGPASSWORD='$POSTGRES_ADMIN_PASSWORD' psql -h localhost -p 5432 -U $POSTGRES_ADMIN_USER -d $POSTGRES_DB"
  
  # Service user (application connections)
  service:
    username: $POSTGRES_SERVICE_USER
    password: "$POSTGRES_SERVICE_PASSWORD"
    connection_url: "$DATABASE_SERVICE_URL"

grafana:
  url: "http://localhost:3000"
  username: admin
  password: "$GRAFANA_ADMIN_PASSWORD"

redis:
  url: "redis://localhost:6379"
  # No authentication required in development

services:
  gridtelemetry_api: "http://localhost:8000"
  gridtelemetry_grpc: "localhost:9000"
  prometheus: "http://localhost:9090"
  jaeger: "http://localhost:16686"
  kafka_ui: "http://localhost:8082"
  redis_commander: "http://localhost:8081"
  adminer: "http://localhost:8080"

connection_examples:
  # Connect to database with admin privileges
  database_admin: "PGPASSWORD='$POSTGRES_ADMIN_PASSWORD' psql -h localhost -p 5432 -U $POSTGRES_ADMIN_USER -d $POSTGRES_DB"
  
  # Connect to Redis CLI  
  redis: "redis-cli -h localhost -p 6379"
  
  # Test GridTelemetry health endpoint
  health_check: "curl http://localhost:8000/health"
EOF

    chmod 600 "$DEVELOPER_CREDS"
    print_success "Developer reference file created: $(basename "$DEVELOPER_CREDS")"
}

# Clean existing credential files
clean_existing_files() {
    local files_to_clean=(
        "$POSTGRES_ENV"
        "$GRAFANA_ENV" 
        "$GRIDTELEMETRY_ENV"
        "$DEVELOPER_CREDS"
        "$PROJECT_ROOT/.env.postgres"  # Legacy name (might be same)
    )
    
    for file in "${files_to_clean[@]}"; do
        if [[ -f "$file" ]]; then
            rm -f "$file"
        fi
    done
}

# Show help
show_help() {
    cat << EOF
GridTelemetry Unified Credential Generation Script

USAGE:
    $0 [OPTIONS]

OPTIONS:
    --force     Overwrite existing credential files without prompt
    --clean     Remove all generated credential files
    -h, --help  Show this help message

DESCRIPTION:
    Generates service-specific credential files for all GridTelemetry services:
    
    Files Created:
    - .env.postgres         (PostgreSQL container credentials)
    - .env.grafana          (Grafana admin credentials)  
    - .env.gridtelemetry    (GridTelemetry service credentials)
    - DEVELOPER-CREDENTIALS.yaml (Human-readable reference)

EXAMPLES:
    # Generate all credential files
    $0
    
    # Force overwrite existing files
    $0 --force
    
    # Clean all generated credential files
    $0 --clean

EOF
}

# Main execution
main() {
    local FORCE=false
    local CLEAN=false
    
    # Parse arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            --force)
                FORCE=true
                shift
                ;;
            --clean)
                CLEAN=true
                shift
                ;;
            -h|--help)
                show_help
                exit 0
                ;;
            *)
                print_error "Unknown option: $1"
                show_help
                exit 1
                ;;
        esac
    done
    
    # Handle clean option
    if [[ "$CLEAN" == "true" ]]; then
        print_status "Cleaning all generated credential files..."
        clean_existing_files
        print_success "All credential files removed"
        return 0
    fi
    
    # Check for existing files
    local existing_files=()
    if [[ -f "$POSTGRES_ENV" ]]; then existing_files+=("$(basename "$POSTGRES_ENV")"); fi
    if [[ -f "$GRAFANA_ENV" ]]; then existing_files+=("$(basename "$GRAFANA_ENV")"); fi
    if [[ -f "$GRIDTELEMETRY_ENV" ]]; then existing_files+=("$(basename "$GRIDTELEMETRY_ENV")"); fi
    if [[ -f "$DEVELOPER_CREDS" ]]; then existing_files+=("$(basename "$DEVELOPER_CREDS")"); fi
    
    if [[ ${#existing_files[@]} -gt 0 && "$FORCE" != "true" ]]; then
        print_warning "Existing credential files found: ${existing_files[*]}"
        read -p "Overwrite existing credential files? (y/N): " -r
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_status "Operation cancelled"
            exit 0
        fi
    fi
    
    # Generate and create all credential files
    print_status "Generating credentials for GridTelemetry development environment..."
    print_status ""
    
    generate_credentials
    create_postgres_env
    create_grafana_env
    create_gridtelemetry_env
    create_developer_reference
    
    print_status ""
    print_success "🎉 All credential files generated successfully!"
    print_status ""
    print_status "Files created:"
    print_status "  ✓ $(basename "$POSTGRES_ENV") - PostgreSQL container credentials"
    print_status "  ✓ $(basename "$GRAFANA_ENV") - Grafana admin credentials"
    print_status "  ✓ $(basename "$GRIDTELEMETRY_ENV") - GridTelemetry service credentials"
    print_status "  ✓ $(basename "$DEVELOPER_CREDS") - Developer reference (human-readable)"
    print_status ""
    print_warning "⚠️  These files contain sensitive credentials - never commit to version control!"
    print_status ""
    print_status "Next steps:"
    print_status "  1. Run: ./build.sh docker-up"
    print_status "  2. Access services using credentials from DEVELOPER-CREDENTIALS.yaml"
    print_status "  3. Run E2E tests: ./build.sh test-e2e-clean"
}

main "$@"