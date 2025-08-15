#!/bin/bash

# GridTelemetry Documentation Server Script
#
# This script starts a local documentation server using pkgsite (preferred)
# or godoc (fallback) to browse Go documentation in a web browser.

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"

# Default server configuration
DEFAULT_PORT_PKGSITE=8080
DEFAULT_PORT_GODOC=6060
USE_PKGSITE=${USE_PKGSITE:-"true"}
PORT=${PORT:-""}

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[GridTelemetry Docs]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

show_help() {
    cat << EOF
GridTelemetry Documentation Server

Usage: $0 [options]

Options:
  -p, --port PORT     Specify port (default: 8080 for pkgsite, 6060 for godoc)
  -g, --godoc         Force use of godoc instead of pkgsite
  -h, --help          Show this help message

Environment Variables:
  USE_PKGSITE=false   Force use of godoc
  PORT=8080           Set custom port

Examples:
  $0                  # Start pkgsite on port 8080
  $0 --godoc          # Start godoc on port 6060
  $0 --port 8081      # Start pkgsite on port 8081
  PORT=9000 $0        # Start pkgsite on port 9000
EOF
}

start_pkgsite() {
    local port=${1:-$DEFAULT_PORT_PKGSITE}

    print_status "Starting pkgsite documentation server..."

    # Check if pkgsite is available
    local pkgsite_bin=""
    if command -v pkgsite &> /dev/null; then
        pkgsite_bin="pkgsite"
    elif [[ -f "$(go env GOPATH)/bin/pkgsite" ]]; then
        pkgsite_bin="$(go env GOPATH)/bin/pkgsite"
    else
        print_status "pkgsite not found, installing..."
        if ! go install golang.org/x/pkgsite/cmd/pkgsite@latest; then
            print_error "Failed to install pkgsite"
            return 1
        fi
        pkgsite_bin="$(go env GOPATH)/bin/pkgsite"
    fi

    print_success "pkgsite server starting..."
    print_status "📖 GridTelemetry Documentation Server"
    print_status "🔗 URL: http://localhost:$port"
    print_status "📦 Module: github.com/andrewdeandrade/gridtelemetry"
    print_status ""
    print_status "💡 Quick Links:"
    print_status "   📋 Main Package: http://localhost:$port/github.com/andrewdeandrade/gridtelemetry"
    print_status "   🔧 API Docs: http://localhost:$port/github.com/andrewdeandrade/gridtelemetry/api/v1/proto"
    print_status "   ⚙️  Service: http://localhost:$port/github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry"
    print_status "   🧪 E2E Tests: http://localhost:$port/github.com/andrewdeandrade/gridtelemetry/e2e/common"
    print_status ""
    print_status "Press Ctrl+C to stop the server"

    # Change to project root to ensure proper module context
    cd "$PROJECT_ROOT"
    exec "$pkgsite_bin" -http=":$port"
}

start_godoc() {
    local port=${1:-$DEFAULT_PORT_GODOC}

    print_status "Starting godoc documentation server..."

    # Check if godoc is available
    local godoc_bin=""
    if command -v godoc &> /dev/null; then
        godoc_bin="godoc"
    elif [[ -f "$(go env GOPATH)/bin/godoc" ]]; then
        godoc_bin="$(go env GOPATH)/bin/godoc"
    else
        print_status "godoc not found, installing..."
        if ! go install golang.org/x/tools/cmd/godoc@latest; then
            print_error "Failed to install godoc"
            return 1
        fi
        godoc_bin="$(go env GOPATH)/bin/godoc"
    fi

    print_success "godoc server starting..."
    print_status "📖 GridTelemetry Documentation Server (godoc)"
    print_status "🔗 URL: http://localhost:$port"
    print_status ""
    print_status "💡 Quick Links:"
    print_status "   📋 All Packages: http://localhost:$port/pkg/"
    print_status "   📦 GridTelemetry: http://localhost:$port/pkg/github.com/andrewdeandrade/gridtelemetry/"
    print_status "   🔧 API: http://localhost:$port/pkg/github.com/andrewdeandrade/gridtelemetry/api/v1/proto/"
    print_status "   ⚙️  Service: http://localhost:$port/pkg/github.com/andrewdeandrade/gridtelemetry/internal/services/gridtelemetry/"
    print_status ""
    print_status "Press Ctrl+C to stop the server"

    # Change to project root to ensure proper module context
    cd "$PROJECT_ROOT"
    exec "$godoc_bin" -http=":$port"
}

main() {
    local use_godoc_flag=false
    local custom_port=""

    # Parse command line arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            -g|--godoc)
                use_godoc_flag=true
                shift
                ;;
            -p|--port)
                custom_port="$2"
                shift 2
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

    # Determine which tool to use
    local use_godoc="false"
    if [[ "$use_godoc_flag" == "true" ]] || [[ "$USE_PKGSITE" == "false" ]]; then
        use_godoc="true"
    fi

    # Determine port
    local server_port=""
    if [[ -n "$custom_port" ]]; then
        server_port="$custom_port"
    elif [[ -n "$PORT" ]]; then
        server_port="$PORT"
    elif [[ "$use_godoc" == "true" ]]; then
        server_port="$DEFAULT_PORT_GODOC"
    else
        server_port="$DEFAULT_PORT_PKGSITE"
    fi

    # Check if port is in use
    if lsof -Pi ":$server_port" -sTCP:LISTEN -t >/dev/null 2>&1; then
        print_warning "Port $server_port is already in use"
        print_status "You may already have a documentation server running"
        print_status "Try visiting: http://localhost:$server_port"
        exit 1
    fi

    # Start appropriate server
    if [[ "$use_godoc" == "true" ]]; then
        start_godoc "$server_port"
    else
        start_pkgsite "$server_port"
    fi
}

main "$@"
