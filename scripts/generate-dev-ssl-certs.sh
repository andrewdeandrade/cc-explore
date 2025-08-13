#!/bin/bash

# Generate SSL certificates for PostgreSQL development environment
# Creates self-signed certificates suitable for local development

set -euo pipefail

# Colors for output
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[SSL Generator]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
SSL_DIR="$REPO_ROOT/docker/postgres/ssl"

# Create SSL directory
mkdir -p "$SSL_DIR"

main() {
    print_status "Generating PostgreSQL SSL certificates for development..."
    
    # Generate CA private key
    print_status "Generating Certificate Authority (CA) private key..."
    openssl genrsa -out "$SSL_DIR/ca-key.pem" 4096
    
    # Generate CA certificate
    print_status "Generating CA certificate..."
    openssl req -new -x509 -key "$SSL_DIR/ca-key.pem" -days 365 -out "$SSL_DIR/ca-cert.pem" \
        -subj "/C=US/ST=Development/L=Local/O=GridTelemetry/OU=Development/CN=GridTelemetry-CA"
    
    # Generate server private key
    print_status "Generating PostgreSQL server private key..."
    openssl genrsa -out "$SSL_DIR/server-key.pem" 4096
    
    # Generate server certificate signing request
    print_status "Generating server certificate signing request..."
    openssl req -new -key "$SSL_DIR/server-key.pem" -out "$SSL_DIR/server-req.pem" \
        -subj "/C=US/ST=Development/L=Local/O=GridTelemetry/OU=Development/CN=postgres"
    
    # Generate server certificate signed by CA
    print_status "Generating server certificate signed by CA..."
    openssl x509 -req -in "$SSL_DIR/server-req.pem" -CA "$SSL_DIR/ca-cert.pem" \
        -CAkey "$SSL_DIR/ca-key.pem" -CAcreateserial -out "$SSL_DIR/server-cert.pem" \
        -days 365 -extensions v3_req
    
    # Generate client private key
    print_status "Generating client private key..."
    openssl genrsa -out "$SSL_DIR/client-key.pem" 4096
    
    # Generate client certificate signing request
    print_status "Generating client certificate signing request..."
    openssl req -new -key "$SSL_DIR/client-key.pem" -out "$SSL_DIR/client-req.pem" \
        -subj "/C=US/ST=Development/L=Local/O=GridTelemetry/OU=Development/CN=gridtelemetry"
    
    # Generate client certificate signed by CA
    print_status "Generating client certificate signed by CA..."
    openssl x509 -req -in "$SSL_DIR/client-req.pem" -CA "$SSL_DIR/ca-cert.pem" \
        -CAkey "$SSL_DIR/ca-key.pem" -CAcreateserial -out "$SSL_DIR/client-cert.pem" \
        -days 365 -extensions v3_req
    
    # Set appropriate permissions
    print_status "Setting appropriate file permissions..."
    chmod 600 "$SSL_DIR"/*-key.pem
    chmod 644 "$SSL_DIR"/*-cert.pem "$SSL_DIR"/ca-cert.pem
    
    # Clean up temporary files
    rm -f "$SSL_DIR"/*-req.pem "$SSL_DIR"/ca-cert.srl
    
    print_success "SSL certificates generated successfully!"
    print_status "Files created in $SSL_DIR:"
    ls -la "$SSL_DIR"
    
    print_warning "DEVELOPMENT CERTIFICATES - NOT FOR PRODUCTION USE"
    print_status "These self-signed certificates are suitable for development only."
    print_status "For production, use certificates from a trusted Certificate Authority."
}

# Show help
show_help() {
    cat << EOF
PostgreSQL SSL Certificate Generator for Development

USAGE:
    ./scripts/generate-dev-ssl-certs.sh

DESCRIPTION:
    Generates self-signed SSL certificates for PostgreSQL development environment.
    Creates CA certificate, server certificate, and client certificate suitable
    for local development with SSL-enabled PostgreSQL.

FILES CREATED:
    docker/postgres/ssl/ca-cert.pem      - Certificate Authority certificate
    docker/postgres/ssl/ca-key.pem       - Certificate Authority private key
    docker/postgres/ssl/server-cert.pem  - PostgreSQL server certificate
    docker/postgres/ssl/server-key.pem   - PostgreSQL server private key
    docker/postgres/ssl/client-cert.pem  - Client certificate
    docker/postgres/ssl/client-key.pem   - Client private key

SECURITY NOTES:
    - These are self-signed certificates for development only
    - Private keys are protected with 600 permissions
    - Certificates are valid for 365 days
    - NOT suitable for production environments

EOF
}

# Parse arguments
case "${1:-}" in
    -h|--help)
        show_help
        exit 0
        ;;
    "")
        main
        ;;
    *)
        echo "Unknown option: $1"
        show_help
        exit 1
        ;;
esac