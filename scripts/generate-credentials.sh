#!/bin/bash

# GridTelemetry Credential Generation Script
# Generates secure random credentials for local development and production use

set -euo pipefail

# Color codes for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# Print status messages
print_status() {
    echo -e "${BLUE}[Credential Generator]${NC} $1"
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

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
ENV_FILE="$REPO_ROOT/.env"

# Check if openssl is available
if ! command -v openssl >/dev/null 2>&1; then
    print_error "openssl is required but not installed."
    print_status "Install openssl and try again."
    exit 1
fi

# Help function
show_help() {
    cat << EOF
GridTelemetry Credential Generation Script

USAGE:
    ./scripts/generate-credentials.sh [OPTIONS]

OPTIONS:
    --create-env        Create .env file with generated credentials
    --show-only         Display generated credentials without creating file
    --force             Overwrite existing .env file if it exists
    -h, --help          Show this help message

EXAMPLES:
    # Generate and display secure credentials
    ./scripts/generate-credentials.sh --show-only

    # Create .env file with secure credentials
    ./scripts/generate-credentials.sh --create-env

    # Force overwrite existing .env file
    ./scripts/generate-credentials.sh --create-env --force

SECURITY NOTES:
    - Generated passwords use cryptographically secure random data
    - Database passwords are 32 characters base64 encoded
    - Admin passwords are 24 characters base64 encoded
    - All credentials are unique per generation

EOF
}

# Generate secure random password
generate_password() {
    local length="${1:-32}"
    openssl rand -base64 "$length" | tr -d "=+/" | cut -c1-25
}

# Generate all credentials
generate_credentials() {
    local postgres_password
    local grafana_admin_password
    local postgres_user="gridtelemetry"
    local postgres_db="gridtelemetry"
    
    print_status "Generating secure random credentials..."
    
    postgres_password=$(generate_password 32)
    grafana_admin_password=$(generate_password 24)
    
    # Create the .env content
    local env_content="# GridTelemetry Environment Configuration
# Generated on: $(date)
# NEVER commit this file to version control

# ==============================================================================
# DATABASE CREDENTIALS
# ==============================================================================
POSTGRES_PASSWORD=$postgres_password
POSTGRES_USER=$postgres_user
POSTGRES_DB=$postgres_db

# ==============================================================================
# ADMIN INTERFACE CREDENTIALS
# ==============================================================================
GRAFANA_ADMIN_PASSWORD=$grafana_admin_password

# ==============================================================================
# APPLICATION CONFIGURATION
# ==============================================================================
# Database connection URL (uses POSTGRES_* variables above)  
# SSL mode depends on environment: disable for dev, require for production
DATABASE_URL=postgres://\${POSTGRES_USER}:\${POSTGRES_PASSWORD}@postgres:5432/\${POSTGRES_DB}?sslmode=\${SSL_MODE:-disable}

# Redis connection URL
REDIS_URL=redis://redis:6379/0

# ==============================================================================
# SERVICE CONFIGURATION
# ==============================================================================
# Log level (debug, info, warn, error)
LOG_LEVEL=info

# Log format (json, console)
LOG_FORMAT=json

# Enable metrics collection
METRICS_ENABLED=true

# Metrics server port
METRICS_PORT=9000

# ==============================================================================
# EXTERNAL SERVICES
# ==============================================================================
# Kafka brokers for logging
KAFKA_BROKERS=kafka:9092

# Jaeger tracing endpoint
JAEGER_ENDPOINT=http://jaeger:14268/api/traces

# Prometheus metrics endpoint
PROMETHEUS_ENDPOINT=http://prometheus:9090"

    echo "$env_content"
}

# Main script logic
CREATE_ENV=false
SHOW_ONLY=false
FORCE=false

# Parse command line arguments
while [[ $# -gt 0 ]]; do
    case $1 in
        --create-env)
            CREATE_ENV=true
            shift
            ;;
        --show-only)
            SHOW_ONLY=true
            shift
            ;;
        --force)
            FORCE=true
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

# Validate arguments
if [[ "$CREATE_ENV" == "true" && "$SHOW_ONLY" == "true" ]]; then
    print_error "Cannot use --create-env and --show-only together"
    exit 1
fi

if [[ "$CREATE_ENV" == "false" && "$SHOW_ONLY" == "false" ]]; then
    print_status "No action specified. Use --show-only to display credentials or --create-env to create .env file"
    show_help
    exit 0
fi

# Generate credentials
credentials=$(generate_credentials)

# Show credentials if requested
if [[ "$SHOW_ONLY" == "true" ]]; then
    print_success "Generated secure credentials:"
    echo ""
    echo "$credentials"
    echo ""
    print_status "To use these credentials, copy them to a .env file in your project root"
    exit 0
fi

# Create .env file if requested
if [[ "$CREATE_ENV" == "true" ]]; then
    # Check if file exists and handle accordingly
    if [[ -f "$ENV_FILE" && "$FORCE" != "true" ]]; then
        print_warning "File $ENV_FILE already exists"
        read -p "Overwrite existing .env file? (y/N): " -r
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_status "Operation cancelled"
            exit 0
        fi
    fi
    
    # Write credentials to file
    echo "$credentials" > "$ENV_FILE"
    chmod 600 "$ENV_FILE"  # Restrict file permissions
    
    print_success "Secure credentials written to $ENV_FILE"
    print_status "File permissions set to 600 (owner read/write only)"
    print_warning "NEVER commit .env files to version control"
    print_status ""
    print_status "To use these credentials:"
    print_status "1. Start your services: ./build.sh docker-up"
    print_status "2. Access Grafana with the generated admin password"
    print_status "3. The database will use the generated password automatically"
fi