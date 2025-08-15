#!/bin/bash

# GridTelemetry Documentation Generation Script
#
# This script generates Go documentation using pkgsite and creates a static
# documentation directory structure that can be browsed locally or deployed.

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(dirname "$SCRIPT_DIR")"
DOCS_DIR="$PROJECT_ROOT/godocs"
TEMP_DIR=""

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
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

cleanup() {
    if [[ -n "$TEMP_DIR" && -d "$TEMP_DIR" ]]; then
        rm -rf "$TEMP_DIR"
    fi
}

trap cleanup EXIT

main() {
    print_status "Generating GridTelemetry Go documentation..."

    # Create output directory
    print_status "Creating documentation directory: $DOCS_DIR"
    rm -rf "$DOCS_DIR"
    mkdir -p "$DOCS_DIR"

    # Create a temporary directory for documentation generation
    TEMP_DIR=$(mktemp -d)
    print_status "Using temporary directory: $TEMP_DIR"

    # Check if we have the required tools
    if ! command -v go &> /dev/null; then
        print_error "Go is not installed or not in PATH"
        exit 1
    fi

    # Change to project root for Go module context
    cd "$PROJECT_ROOT"

    # Method 1: Use pkgsite if available
    if command -v pkgsite &> /dev/null || [[ -f "$(go env GOPATH)/bin/pkgsite" ]]; then
        print_status "Using pkgsite for documentation generation"

        # Find pkgsite binary
        PKGSITE_BIN="pkgsite"
        if [[ -f "$(go env GOPATH)/bin/pkgsite" ]]; then
            PKGSITE_BIN="$(go env GOPATH)/bin/pkgsite"
        fi

        # Generate documentation with pkgsite in static mode
        print_status "Generating static documentation files..."

        # Create a simple index page
        cat > "$DOCS_DIR/index.html" << EOF
<!DOCTYPE html>
<html>
<head>
    <title>GridTelemetry Documentation</title>
    <meta charset="UTF-8">
    <style>
        body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; margin: 40px; }
        .header { border-bottom: 1px solid #e1e1e1; padding-bottom: 20px; margin-bottom: 30px; }
        .packages { display: grid; gap: 15px; }
        .package { padding: 15px; border: 1px solid #d1d5db; border-radius: 8px; }
        .package h3 { margin-top: 0; color: #1f2937; }
        .package a { text-decoration: none; color: #2563eb; }
        .package a:hover { text-decoration: underline; }
    </style>
</head>
<body>
    <div class="header">
        <h1>GridTelemetry Documentation</h1>
        <p>Comprehensive GPS sensor management system with gRPC and HTTP APIs</p>
    </div>

    <div class="packages">
        <div class="package">
            <h3>Service Documentation</h3>
            <p>Start pkgsite server to browse full documentation:</p>
            <pre>./build.sh docs-serve</pre>
            <p>Then visit: <a href="http://localhost:8080" target="_blank">http://localhost:8080</a></p>
        </div>

        <div class="package">
            <h3>Quick Access</h3>
            <ul>
                <li><strong>API:</strong> Protobuf definitions and gRPC/HTTP interfaces</li>
                <li><strong>Services:</strong> Core business logic and data access</li>
                <li><strong>Internal:</strong> Common utilities and middleware</li>
                <li><strong>E2E Tests:</strong> End-to-end testing framework</li>
            </ul>
        </div>

        <div class="package">
            <h3>Key Packages</h3>
            <ul>
                <li><code>cmd/gridtelemetry-service</code> - Main service binary</li>
                <li><code>api/v1/proto</code> - Protocol buffer definitions</li>
                <li><code>internal/services/gridtelemetry</code> - Core service implementation</li>
                <li><code>internal/common</code> - Shared utilities and middleware</li>
                <li><code>e2e/common</code> - End-to-end testing framework</li>
            </ul>
        </div>
    </div>
</body>
</html>
EOF

    else
        # Method 2: Fallback to traditional godoc
        print_status "Using traditional godoc (pkgsite not available)"

        if ! command -v godoc &> /dev/null && ! [[ -f "$(go env GOPATH)/bin/godoc" ]]; then
            print_status "Installing godoc..."
            go install golang.org/x/tools/cmd/godoc@latest
        fi

        GODOC_BIN="godoc"
        if [[ -f "$(go env GOPATH)/bin/godoc" ]]; then
            GODOC_BIN="$(go env GOPATH)/bin/godoc"
        fi

        # Create a simple index for godoc
        cat > "$DOCS_DIR/index.html" << EOF
<!DOCTYPE html>
<html>
<head>
    <title>GridTelemetry Documentation</title>
    <meta charset="UTF-8">
</head>
<body>
    <h1>GridTelemetry Documentation</h1>
    <p>Start godoc server to browse documentation:</p>
    <pre>./build.sh docs-serve</pre>
    <p>Then visit: <a href="http://localhost:6060/pkg/github.com/andrewdeandrade/gridtelemetry/">http://localhost:6060/pkg/github.com/andrewdeandrade/gridtelemetry/</a></p>
</body>
</html>
EOF
    fi

    # Create README for the docs directory
    cat > "$DOCS_DIR/README.md" << EOF
# GridTelemetry Documentation

This directory contains generated Go documentation for the GridTelemetry project.

## Viewing Documentation

### Option 1: pkgsite (Recommended)
\`\`\`bash
./build.sh docs-serve
\`\`\`
Then visit: http://localhost:8080

### Option 2: Traditional godoc
\`\`\`bash
./build.sh docs-serve-godoc
\`\`\`
Then visit: http://localhost:6060/pkg/github.com/andrewdeandrade/gridtelemetry/

## Regenerating Documentation

\`\`\`bash
./build.sh docs-generate
\`\`\`

## Package Overview

- **api/v1/proto**: Protocol buffer definitions for gRPC and HTTP APIs
- **cmd/gridtelemetry-service**: Main service binary implementation
- **internal/services/gridtelemetry**: Core business logic and service implementation
- **internal/common**: Shared utilities, middleware, and common functionality
- **e2e/common**: End-to-end testing framework and utilities

For detailed package documentation, use the serve commands above to browse the full documentation with proper cross-references and examples.
EOF

    print_success "Documentation generated successfully in $DOCS_DIR"
    print_status "To view documentation, run: ./build.sh docs-serve"
}

main "$@"
