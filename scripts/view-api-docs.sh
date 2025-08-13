#!/bin/bash

# View API documentation using Swagger UI or Redoc
# Usage: ./scripts/view-api-docs.sh [swagger|redoc] [port]

set -euo pipefail

# Default values
VIEWER="${1:-swagger}"
PORT="${2:-8080}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[INFO]${NC} $1"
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

show_help() {
    echo "GridTelemetry API Documentation Viewer"
    echo ""
    echo "Usage: $0 [viewer] [port]"
    echo ""
    echo "Viewers:"
    echo "  swagger  - Swagger UI (interactive, default)"
    echo "  redoc    - Redoc (clean, printable)"
    echo ""
    echo "Port:"
    echo "  port     - Local port to serve on (default: 8080)"
    echo ""
    echo "Examples:"
    echo "  $0                  # Swagger UI on port 8080"
    echo "  $0 swagger 3000     # Swagger UI on port 3000"
    echo "  $0 redoc 8080       # Redoc on port 8080"
    echo ""
}

# Check if Docker is available
check_docker() {
    if ! command -v docker &> /dev/null; then
        print_error "Docker is required but not installed"
        print_error "Please install Docker: https://docs.docker.com/get-docker/"
        exit 1
    fi
    
    if ! docker info &> /dev/null; then
        print_error "Docker is not running"
        print_error "Please start Docker Desktop or the Docker daemon"
        exit 1
    fi
}

# Check if API spec exists
check_api_spec() {
    if [[ ! -f "api/openapi.yaml" ]]; then
        print_error "OpenAPI specification not found at api/openapi.yaml"
        print_error "Make sure you're running this from the project root directory"
        exit 1
    fi
}

# Start Swagger UI
start_swagger() {
    local port=$1
    
    print_status "Starting Swagger UI on port $port..."
    print_status "OpenAPI spec: $(pwd)/api/openapi.yaml"
    
    # Check if port is in use
    if lsof -i :$port &> /dev/null; then
        print_warning "Port $port is already in use"
        print_status "You can specify a different port: $0 swagger <port>"
    fi
    
    docker run --rm -p $port:8080 \
        -e SWAGGER_JSON=/api/openapi.yaml \
        -v "$(pwd)/api:/api" \
        swaggerapi/swagger-ui
}

# Start Redoc
start_redoc() {
    local port=$1
    
    print_status "Starting Redoc on port $port..."
    print_status "OpenAPI spec: $(pwd)/api/openapi.yaml"
    
    # Check if port is in use
    if lsof -i :$port &> /dev/null; then
        print_warning "Port $port is already in use"
        print_status "You can specify a different port: $0 redoc <port>"
    fi
    
    docker run --rm -p $port:80 \
        -e SPEC_URL=/api/openapi.yaml \
        -v "$(pwd)/api:/usr/share/nginx/html/api" \
        redocly/redoc
}

# Main execution
main() {
    case "${1:-}" in
        help|-h|--help)
            show_help
            exit 0
            ;;
        swagger|"")
            check_docker
            check_api_spec
            print_success "API documentation will be available at: http://localhost:$PORT"
            print_status "Press Ctrl+C to stop the server"
            echo ""
            start_swagger "$PORT"
            ;;
        redoc)
            check_docker
            check_api_spec  
            print_success "API documentation will be available at: http://localhost:$PORT"
            print_status "Press Ctrl+C to stop the server"
            echo ""
            start_redoc "$PORT"
            ;;
        *)
            print_error "Unknown viewer: $1"
            show_help
            exit 1
            ;;
    esac
}

# Handle script interruption
cleanup() {
    print_status ""
    print_status "Shutting down API documentation viewer..."
    exit 0
}

trap cleanup SIGINT SIGTERM

# Run main function
main "$@"