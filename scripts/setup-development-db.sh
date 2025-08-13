#!/bin/bash

# Development Database Setup Script
# Generates credentials and sets up PostgreSQL for development use

set -euo pipefail

# Get the script directory
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Color codes for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[Dev DB Setup]${NC} $1"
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

main() {
    print_status "Setting up development database environment..."
    
    # Change to project root
    cd "$PROJECT_ROOT"
    
    # Check if credentials already exist
    if [[ -f ".env.postgres" ]]; then
        print_warning "Database credentials already exist."
        read -p "Do you want to regenerate them? (y/N): " -n 1 -r
        echo
        if [[ ! $REPLY =~ ^[Yy]$ ]]; then
            print_status "Using existing credentials."
        else
            print_status "Regenerating credentials..."
            ./scripts/generate-all-credentials.sh --force
        fi
    else
        print_status "Generating new database credentials..."
        ./scripts/generate-all-credentials.sh
    fi
    
    # Source the generated environment variables
    if [[ -f ".env.postgres" ]]; then
        print_status "Loading database environment variables..."
        set -a  # Automatically export all variables
        source .env.postgres
        set +a
    else
        print_error "Failed to find .env.postgres file"
        exit 1
    fi
    
    print_success "Development database setup completed!"
    print_status ""
    print_status "Environment configured with:"
    print_status "  - Database: $POSTGRES_DB"
    print_status "  - Admin user: $POSTGRES_ADMIN_USER"
    print_status "  - Service user: $POSTGRES_SERVICE_USER"
    print_status ""
    print_status "Next steps:"
    print_status "  1. Run: ./build.sh docker-up"
    print_status "  2. Run E2E tests: ./build.sh test-e2e-clean"
    print_status ""
    print_warning "Credentials are stored in plaintext for development use only!"
}

main "$@"