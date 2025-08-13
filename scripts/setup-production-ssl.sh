#!/bin/bash

# Production SSL Setup Script
# This script sets environment variables for secure PostgreSQL connections in production

set -euo pipefail

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m' 
RED='\033[0;31m'
NC='\033[0m' # No Color

print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

main() {
    print_info "Setting up production-grade PostgreSQL SSL configuration..."
    
    # Export environment variables for production
    export ENVIRONMENT=production
    export SSL_MODE=require
    
    print_info "Environment variables set:"
    echo "  ENVIRONMENT=production"
    echo "  SSL_MODE=require"
    
    print_warning "IMPORTANT SECURITY NOTES:"
    echo "  • PostgreSQL connections will now require SSL/TLS encryption"
    echo "  • Ensure your PostgreSQL server is configured with SSL certificates"
    echo "  • For full security, consider using SSL_MODE=verify-full in production"
    echo "  • Never use sslmode=disable in production environments"
    
    print_info "To apply these settings:"
    echo "  1. Source this script: source ./scripts/setup-production-ssl.sh"
    echo "  2. Regenerate credentials: ./scripts/generate-all-credentials.sh"
    echo "  3. Deploy with SSL-enabled PostgreSQL server"
    
    print_info "Production SSL setup completed!"
}

# Only run main if script is executed directly (not sourced)
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main
fi