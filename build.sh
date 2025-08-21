#!/bin/bash

# GridTelemetry Build Script
#
# This script provides a developer-friendly interface to the Bazel build system.
# It wraps Bazel commands with intuitive names and handles workflow orchestration.
#
# Why use this script instead of direct Bazel commands?
# - User-friendly commands: `./build.sh test` vs `bazel test //... --test_output=all`
# - Workflow automation: `validate` runs deps + generate + lint + test + build
# - Cross-platform compatibility and consistent error handling
# - Integration with non-Bazel tools (Docker Compose, deployment scripts)
#
# For direct Bazel usage, see README.md "Advanced Bazel Usage" section.

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
cd "$SCRIPT_DIR"

# Set up local tool paths
TOOLS_DIR="$SCRIPT_DIR/tools"
TOOLS_BIN_DIR="$TOOLS_DIR/bin"

# Ensure tools are available (this will install if missing)
if [[ -f "$TOOLS_DIR/ensure-tools.sh" ]]; then
    source "$TOOLS_DIR/ensure-tools.sh"
fi

# Helper function to get tool path (local first, then global fallback)
get_tool_path() {
    local tool_name="$1"

    # First check local tools/bin directory
    if [[ -x "$TOOLS_BIN_DIR/$tool_name" ]]; then
        echo "$TOOLS_BIN_DIR/$tool_name"
        return 0
    fi

    # Then check if it's available globally
    if command -v "$tool_name" &> /dev/null; then
        command -v "$tool_name"
        return 0
    fi

    echo "$tool_name"  # Return tool name as fallback
    return 1
}

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper function to print colored output
print_status() {
    echo -e "${BLUE}[GridTelemetry]${NC} $1"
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

# Help function
show_help() {
    echo "GridTelemetry Bazel Build Script"
    echo ""
    echo "Usage: $0 [command]"
    echo ""
    echo "Available commands:"
    echo "  help              Display this help message"
    echo "  doctor            Complete dependency health check and project status"
    echo "  check-env         Check development environment setup"
    echo "  deps              Update dependencies from go.mod"
    echo "  generate          Generate protobuf files and BUILD files"
    echo "  build             Build the service binary"
    echo "  test              Run all tests"
    echo "  test-unit         Run unit tests only"
    echo "  test-unit-coverage Run unit tests with coverage report"
    echo "  test-integration  Run integration tests"
    echo "  test-e2e          Run end-to-end tests"
    echo "  test-e2e-clean    Run E2E tests with guaranteed clean state"
    echo "  lint              Run linting tools"
    echo "  format            Format code"
    echo "  clean             Clean build artifacts"
    echo "  clean-build       Clean build artifacts, rebuild service and Docker image"
    echo "  docker-build      Build Docker image"
    echo "  docker-up         Start services with Docker Compose"
    echo "  docker-down       Stop services with Docker Compose"
    echo "  production-up     Start production services only (secure deployment)"
    echo "  production-down   Stop production services"
    echo "  management-up     Start management/observability services"
    echo "  management-down   Stop management services"
    echo "  production-status Show status of production and management services"
    echo "  dashboard-update  Update development dashboards"
    echo "  dashboard-export  Export dashboards from running Grafana"
    echo "  dashboard-list    List available dashboards"
    echo "  dashboard-validate Validate dashboard JSON files"
    echo "  coverage          Generate test coverage report"
    echo "  view-coverage     Interactive coverage explorer (gocovsh)"
    echo "  view-coverage-term Terminal coverage visualization (go-carpet)"
    echo "  view-coverage-html HTML coverage report in browser"
    echo "  security          Run security checks"
    echo "  validate-api-docs Validate OpenAPI/Swagger documentation"
    echo "  docs-generate     Generate Go documentation to ./godocs/"
    echo "  docs-serve        Start local documentation server (pkgsite)"
    echo "  docs-serve-godoc  Start local documentation server (godoc)"
    echo "  docs-open         Generate docs and open in browser"
    echo "  docs-clean        Remove ./godocs/ directory"
    echo "  perf-smoke        Quick smoke test (10s, 2 VUs)"
    echo "  perf-load         Standard load test (1m, 10 VUs)"
    echo "  perf-stress       Stress test (3m, 50 VUs)"
    echo "  perf-spike        Spike test (2m, 100 VUs peak)"
    echo "  perf-endurance    Endurance test (10m, 20 VUs)"
    echo "  perf-custom       Custom performance test (use PERF_VUS, PERF_DURATION env vars)"
    echo "  perf-results      Show recent performance test results"
    echo "  validate          Validate entire project"
    echo "  build-all         Complete build validation with E2E tests"
    echo "  ci                Alias for build-all (CI/CD simulation)"
    echo "  quick-check       Fast validation (no E2E tests)"
    echo "  k8s-setup         Setup GKE cluster"
    echo "  k8s-deploy        Deploy to Kubernetes"
    echo "  k8s-status        Check Kubernetes deployment status"
    echo "  progress-report   Generate daily development progress report"
    echo "  generate-creds    Generate secure credentials for .env file"
    echo ""
}

# Check development environment
check_environment() {
    print_status "Checking development environment..."
    if [[ -f "scripts/check-environment.sh" ]]; then
        ./scripts/check-environment.sh
    else
        print_error "Environment check script not found"
        exit 1
    fi
}

# Complete dependency health check and project status
doctor() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}GridTelemetry Health Check${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo

    local errors=0
    local warnings=0

    print_status "Checking essential system dependencies..."

    # Check essential commands
    for cmd in git curl wget jq; do
        if command -v "$cmd" >/dev/null 2>&1; then
            echo "✅ $cmd: $(command -v "$cmd")"
        else
            echo "❌ $cmd: not found"
            ((errors++))
        fi
    done

    # Check Docker specifically
    if command -v docker >/dev/null 2>&1; then
        if docker info >/dev/null 2>&1; then
            echo "✅ docker: $(command -v docker) (daemon running)"
        else
            echo "⚠️  docker: $(command -v docker) (daemon not running)"
            ((warnings++))
        fi
    else
        echo "❌ docker: not found"
        ((errors++))
    fi

    # Check Docker Compose
    if docker compose version >/dev/null 2>&1; then
        echo "✅ docker-compose: plugin available"
    elif command -v docker-compose >/dev/null 2>&1; then
        echo "✅ docker-compose: $(command -v docker-compose)"
    else
        echo "❌ docker-compose: not found"
        ((errors++))
    fi

    # Check Go
    if command -v go >/dev/null 2>&1; then
        go_version=$(go version | grep -oE 'go[0-9]+\.[0-9]+(\.[0-9]+)?')
        echo "✅ go: $go_version at $(command -v go)"

        # Check Go module state
        if [[ -f "go.mod" ]]; then
            echo "✅ go.mod: present"
            if go mod verify >/dev/null 2>&1; then
                echo "✅ go modules: verified"
            else
                echo "⚠️  go modules: verification failed"
                ((warnings++))
            fi
        else
            echo "❌ go.mod: not found"
            ((errors++))
        fi
    else
        echo "❌ go: not found"
        ((errors++))
    fi

    # Check Bazel
    if command -v bazel >/dev/null 2>&1; then
        bazel_version=$(bazel version 2>/dev/null | grep "Build label" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        if [[ -n "$bazel_version" ]]; then
            echo "✅ bazel: $bazel_version at $(command -v bazel)"
        else
            echo "⚠️  bazel: $(command -v bazel) (version detection failed)"
            ((warnings++))
        fi

        # Check Bazel module configuration
        if [[ -f "MODULE.bazel" ]]; then
            echo "✅ MODULE.bazel: present (Bzlmod enabled)"
        else
            echo "⚠️  MODULE.bazel: not found"
            ((warnings++))
        fi
    else
        echo "❌ bazel: not found"
        ((errors++))
    fi

    echo
    print_status "Checking project-specific tools..."

    # Check tools directory
    if [[ -d "tools" ]]; then
        echo "✅ tools/: directory exists"

        # Check ensure-tools script
        if [[ -f "tools/ensure-tools.sh" ]]; then
            echo "✅ tools/ensure-tools.sh: present"
            # Run tool check
            if "$TOOLS_DIR/ensure-tools.sh" --check-only | grep -q "✗"; then
                echo "⚠️  Some project tools are missing (run: ./tools/install-tools.sh)"
                ((warnings++))
            else
                echo "✅ project tools: all available"
            fi
        else
            echo "⚠️  tools/ensure-tools.sh: not found"
            ((warnings++))
        fi
    else
        echo "❌ tools/: directory not found"
        ((errors++))
    fi

    echo
    print_status "Testing project build..."

    # Test basic build
    if bazel build //:build >/dev/null 2>&1; then
        echo "✅ project build: successful"
    else
        echo "❌ project build: failed"
        ((errors++))
    fi

    # Test unit tests
    print_status "Testing unit tests..."
    # Use same pattern as test-unit command to avoid Docker image build issues
    if bazel test //internal/... --test_tag_filters=-integration,-e2e --test_output=errors >/dev/null 2>&1; then
        echo "✅ unit tests: passing"
    else
        echo "❌ unit tests: failing"
        ((errors++))
    fi

    echo
    print_status "Checking Docker Compose services..."

    # Check if services are running
    if command -v docker-compose >/dev/null 2>&1 || docker compose version >/dev/null 2>&1; then
        if [[ -f "docker/docker-compose.yaml" ]]; then
            echo "✅ docker-compose.yaml: present"

            # Check if any services are running
            if docker compose -f docker/docker-compose.yaml ps --quiet 2>/dev/null | grep -q .; then
                running_services=$(docker compose -f docker/docker-compose.yaml ps --services --filter status=running 2>/dev/null | wc -l)
                echo "ℹ️  docker services: $running_services running"
            else
                echo "ℹ️  docker services: none running (use: ./build.sh docker-up)"
            fi
        else
            echo "⚠️  docker-compose.yaml: not found"
            ((warnings++))
        fi
    fi

    echo
    print_status "Setup recommendations..."

    if [[ $errors -gt 0 ]] || [[ $warnings -gt 0 ]]; then
        if [[ $errors -gt 0 ]]; then
            print_error "Found $errors critical issues"
            echo
            echo "🚀 Quick fix: Run the automated setup script:"
            echo "   ./scripts/setup-dev-environment.sh"
            echo
        fi

        if [[ $warnings -gt 0 ]]; then
            print_warning "Found $warnings warnings"
            echo
        fi

        echo "📋 Manual setup options:"
        echo "   • Install tools: ./tools/install-tools.sh"
        echo "   • Start services: ./build.sh docker-up"
        echo "   • Run tests: ./build.sh test"
        echo
        return 1
    else
        echo
        print_success "🎉 All dependencies are healthy!"
        echo
        echo "🚀 Ready for development:"
        echo "   • Build: ./build.sh build"
        echo "   • Test: ./build.sh test"
        echo "   • Start services: ./build.sh docker-up"
        echo "   • Full validation: ./build.sh build-all"
        echo
        return 0
    fi
}

# Update dependencies from go.mod
update_deps() {
    print_status "Updating dependencies from go.mod..."
    # With Bzlmod, dependencies are managed automatically through MODULE.bazel
    # The go_deps extension reads from go.mod automatically
    print_status "Dependencies are managed automatically via MODULE.bazel go_deps extension"
    print_success "Dependencies updated"
}

# Generate protobuf files and BUILD files
generate() {
    print_status "Running Kratos code generation first..."

    # Run Kratos generation for its protobuf files
    if [[ -x "./scripts/generate-kratos.sh" ]]; then
        if command -v kratos &> /dev/null; then
            ./scripts/generate-kratos.sh
        else
            print_warning "Kratos CLI not installed, skipping Kratos code generation"
            print_status "Service code already exists and is functional"
        fi
    else
        print_warning "Kratos generation script not found or not executable"
    fi

    print_status "Generating protobuf files and BUILD files with Gazelle..."
    bazel run //:gazelle
    print_success "Code generation completed"
}

# Build the service
build_service() {
    print_status "Building GridTelemetry service..."
    bazel build //cmd/gridtelemetry-service:gridtelemetry-service
    print_success "Service built successfully"

    # Copy binary to bin/ directory for compatibility
    mkdir -p bin/
    # Remove existing binary if it exists (Bazel creates read-only binaries)
    if [[ -f "bin/gridtelemetry-service" ]]; then
        chmod u+w bin/gridtelemetry-service
        rm -f bin/gridtelemetry-service
    fi
    cp bazel-bin/cmd/gridtelemetry-service/gridtelemetry-service_/gridtelemetry-service bin/
    print_status "Binary copied to bin/gridtelemetry-service"
}

# Run all tests
run_tests() {
    print_status "Running all tests..."
    bazel test //... --test_output=all
    print_success "All tests passed"
}

# Run unit tests only
run_unit_tests() {
    print_status "Running unit tests..."
    # Run tests that are specifically unit tests (exclude integration and e2e)
    bazel test //internal/... --test_tag_filters=-integration,-e2e --test_output=summary
    print_success "Unit tests passed"
}

# Run unit tests with coverage
run_unit_tests_with_coverage() {
    print_status "Running unit tests with coverage..."

    # Run tests with coverage for specific packages (excluding generated code)
    bazel coverage //internal/... --test_tag_filters=-integration,-e2e --test_output=summary

    # Check if coverage data was generated
    if [[ -f "bazel-out/_coverage/_coverage_report.dat" ]]; then
        print_status "Coverage report generated"

        # Display coverage summary using built-in go cover tool if available
        if command -v go &> /dev/null; then
            # Convert bazel coverage to go format and display summary
            print_status "Coverage Summary:"
            go tool cover -func=bazel-out/_coverage/_coverage_report.dat 2>/dev/null || \
                print_status "Coverage data available in bazel-out/_coverage/_coverage_report.dat"
        fi

        # Generate HTML coverage report if genhtml is available
        if command -v genhtml &> /dev/null; then
            genhtml bazel-out/_coverage/_coverage_report.dat -o coverage_html --quiet
            print_status "HTML coverage report generated in coverage_html/"
            print_status "View with: open coverage_html/index.html"
        fi
    fi

    print_success "Unit tests with coverage completed"
}

# Run integration tests
run_integration_tests() {
    print_status "Running integration tests..."
    bazel test //... --test_tag_filters=integration --test_output=all
    print_success "Integration tests passed"
}

# Run E2E tests with Docker lifecycle management
run_e2e_tests() {
    print_status "Running end-to-end tests with Docker services..."

    local docker_started=false

    # Function to cleanup Docker services
    cleanup_e2e() {
        if [[ "${docker_started:-false}" == "true" ]]; then
            print_status "Cleaning up Docker services..."
            docker_down
            print_status "Docker services stopped"
        fi
    }

    # Set trap to cleanup on exit
    trap cleanup_e2e EXIT

    # Start Docker services
    print_status "Starting Docker services for e2e tests..."
    docker_up
    docker_started=true

    # Setup clean database state for E2E tests
    print_status "Setting up clean database state for E2E tests..."
    if [[ -x "./scripts/setup-e2e-database.sh" ]]; then
        ./scripts/setup-e2e-database.sh
    else
        print_error "E2E database setup script not found or not executable"
        return 1
    fi

    # Wait for services to be ready
    print_status "Waiting for services to be ready..."
    sleep 5

    # Check if services are reachable
    print_status "Verifying service connectivity..."
    if ! curl -f http://localhost:8000/health >/dev/null 2>&1; then
        print_warning "HTTP service (port 8000) not responding, checking if it's bound to different interface..."
        # Try different interfaces
        for host in "127.0.0.1" "0.0.0.0"; do
            if curl -f http://$host:8000/health >/dev/null 2>&1; then
                print_status "Found HTTP service on $host:8000"
                break
            fi
        done
    fi

    # Run the e2e tests
    print_status "Running e2e tests..."
    bazel test //e2e/tests:all_tests --test_output=all

    print_success "E2E tests completed"
}

# Run E2E tests with clean database setup (the definitive E2E test command)
run_e2e_tests_clean() {
    print_status "Running E2E tests with guaranteed clean state..."

    local docker_started=false

    # Function to cleanup Docker services
    cleanup_e2e_clean() {
        if [[ "${docker_started:-false}" == "true" ]]; then
            print_status "Cleaning up Docker services..."
            docker_down
            print_status "Docker services stopped"
        fi
    }

    # Set trap to cleanup on exit
    trap cleanup_e2e_clean EXIT

    # Stop any existing services and clean volumes
    print_status "Ensuring clean Docker state..."
    source ./scripts/source-credentials.sh >/dev/null 2>&1 || true
    docker-compose -f docker/docker-compose.yaml down -v >/dev/null 2>&1 || true

    # Start fresh Docker services
    print_status "Starting fresh Docker services..."
    docker_up
    docker_started=true

    # Wait for database to be ready
    print_status "Waiting for database to initialize..."
    sleep 15

    # Setup completely clean database state
    print_status "Setting up clean database state for E2E tests..."
    if [[ -x "./scripts/setup-e2e-database.sh" ]]; then
        ./scripts/setup-e2e-database.sh
    else
        print_error "E2E database setup script not found or not executable"
        return 1
    fi

    # Wait a bit more for service to fully initialize
    print_status "Waiting for service to be ready..."
    sleep 5

    # Verify service connectivity
    print_status "Verifying service connectivity..."
    local max_attempts=10
    local attempt=1

    while ! curl -f http://localhost:8000/health >/dev/null 2>&1; do
        if [ $attempt -ge $max_attempts ]; then
            print_error "Service not ready after $max_attempts attempts"
            docker-compose -f docker/docker-compose.yaml logs gridtelemetry-service --tail=20
            return 1
        fi
        print_status "Attempt $attempt/$max_attempts - waiting for service..."
        sleep 3
        ((attempt++))
    done

    print_success "Service is ready for E2E tests"

    # Run the e2e tests
    print_status "Running E2E tests with clean state..."
    bazel test //e2e/tests:all_tests --test_output=all

    print_success "E2E tests completed successfully with clean state!"
}

# Run linting
run_lint() {
    print_status "Running linting tools..."

    # Get tool paths
    local golangci_lint_path
    local gitleaks_path
    local shellcheck_path

    golangci_lint_path="$(get_tool_path "golangci-lint")"
    gitleaks_path="$(get_tool_path "gitleaks")"
    shellcheck_path="$(get_tool_path "shellcheck")"

    # Run golangci-lint with module support
    print_status "Running Go linting with golangci-lint..."
    if "$golangci_lint_path" run ./...; then
        print_success "Go linting completed"
    else
        print_error "Go linting failed"
        return 1
    fi

    # Secret detection with gitleaks
    if [[ -x "$gitleaks_path" ]] || command -v "$gitleaks_path" &> /dev/null; then
        "$gitleaks_path" detect --source . -v
        print_success "Secret detection completed"
    else
        print_warning "gitleaks not found, skipping secret detection"
    fi

    # BUILD file linting with buildifier
    print_status "Running BUILD file linting with buildifier..."
    if [[ -x "./scripts/pre-commit/buildifier-check.sh" ]]; then
        if ./scripts/pre-commit/buildifier-check.sh --mode=check --lint=warn; then
            print_success "BUILD file linting completed"
        else
            print_error "BUILD file linting failed"
            return 1
        fi
    else
        local buildifier_path
        buildifier_path="$(get_tool_path "buildifier")"

        if [[ -x "$buildifier_path" ]] || command -v "$buildifier_path" &> /dev/null; then
            find . -name "BUILD.bazel" -o -name "BUILD" -o -name "*.bzl" -not -path "./bazel-*" -print0 | xargs -0 "$buildifier_path" -mode=diff -lint=warn
            print_success "BUILD file linting completed"
        else
            print_warning "buildifier not found, skipping BUILD file linting"
        fi
    fi

    # Shell script linting
    if [[ -x "$shellcheck_path" ]] || command -v "$shellcheck_path" &> /dev/null; then
        print_status "Running shell script linting with shellcheck..."
        if find . -name "*.sh" -type f -print0 | xargs -0 "$shellcheck_path"; then
            print_success "Shell script linting completed"
        else
            print_warning "Shell script linting found issues (warnings only, not blocking)"
        fi
    else
        print_warning "shellcheck not found, skipping shell script linting"
    fi
}

# Format code
format_code() {
    print_status "Formatting code..."

    # Format Go code
    bazel run @go_sdk//:bin/gofmt -- -w .

    # Format BUILD files with buildifier
    print_status "Formatting BUILD files with buildifier..."
    if [[ -x "./scripts/pre-commit/buildifier-check.sh" ]]; then
        ./scripts/pre-commit/buildifier-check.sh --mode=fix
    else
        local buildifier_path
        buildifier_path="$(get_tool_path "buildifier")"

        if [[ -x "$buildifier_path" ]] || command -v "$buildifier_path" &> /dev/null; then
            find . -name "BUILD.bazel" -o -name "BUILD" -o -name "*.bzl" -not -path "./bazel-*" -print0 | xargs -0 "$buildifier_path" -mode=fix
            print_success "BUILD files formatted"
        else
            print_warning "buildifier not found, skipping BUILD file formatting"
        fi
    fi

    print_success "Code formatting completed"
}

# Clean build artifacts
clean_artifacts() {
    print_status "Cleaning build artifacts..."
    bazel clean --expunge
    rm -rf bin/ coverage.* coverage_html/ go-carpet-coverage-out-*

    # Clean generated documentation directory
    print_status "Cleaning generated documentation..."
    rm -rf godocs/

    # Clean generated credential files
    print_status "Cleaning generated credential files..."
    ./scripts/generate-all-credentials.sh --clean || true

    print_success "Build artifacts cleaned"
}

# Clean build artifacts and rebuild service and Docker image
clean_build() {
    print_status "Performing clean build (artifacts + service + Docker image)..."

    # Clean everything first
    clean_artifacts

    # Remove any existing binary with proper permissions
    if [[ -f "bin/gridtelemetry-service" ]]; then
        print_status "Removing existing binary..."
        chmod u+w bin/gridtelemetry-service
        rm -f bin/gridtelemetry-service
    fi

    # Rebuild the service
    build_service

    # Rebuild Docker image
    build_docker

    print_success "Clean build completed successfully!"
    print_status "✅ Build artifacts cleaned"
    print_status "✅ Service rebuilt"
    print_status "✅ Docker image rebuilt and loaded"
}

# Build Docker image
build_docker() {
    print_status "Building Docker image..."
    bazel build //cmd/gridtelemetry-service:gridtelemetry-service-image --platforms=@rules_go//go/toolchain:linux_amd64_cgo

    # Load image into local Docker using the tarball target
    bazel run //cmd/gridtelemetry-service:gridtelemetry-service-tarball --platforms=@rules_go//go/toolchain:linux_amd64_cgo
    print_success "Docker image built and loaded"
}

# Start Docker Compose services
docker_up() {
    print_status "Starting services with Docker Compose..."

    # Check if we need to rebuild the Docker image
    if ! docker images | grep -q "^gridtelemetry-service.*latest"; then
        print_status "GridTelemetry service image not found, building with Bazel..."
        build_docker
    else
        print_status "Using existing GridTelemetry service image (use 'docker-build' to force rebuild)"
    fi

    # Generate SSL certificates if they don't exist
    if [[ ! -d "docker/postgres/ssl" ]] || [[ ! -f "docker/postgres/ssl/server-cert.pem" ]]; then
        print_status "Generating SSL certificates for PostgreSQL..."
        ./scripts/generate-dev-ssl-certs.sh
    fi

    # Check for required credential files
    local required_creds=(".env.postgres" ".env.grafana" ".env.gridtelemetry")
    local missing_creds=()

    for cred_file in "${required_creds[@]}"; do
        if [[ ! -f "$cred_file" ]]; then
            missing_creds+=("$cred_file")
        fi
    done

    if [[ ${#missing_creds[@]} -gt 0 ]]; then
        print_status "Missing credential files: ${missing_creds[*]}"
        print_status "Generating credentials automatically..."
        ./scripts/generate-all-credentials.sh --force
    else
        print_status "Using existing service credential files"
    fi

    # Source all credential environment variables for docker-compose interpolation
    print_status "Sourcing credential environment variables..."
    source ./scripts/source-credentials.sh

    docker-compose -f docker/docker-compose.yaml up -d
    print_success "Services started"

    # Display service information with credentials
    print_status ""
    print_status "🚀 GridTelemetry Services - Ready for Development"
    print_status ""

    # GridTelemetry API
    print_status "🔗 GridTelemetry API:"
    print_status "   HTTP: http://localhost:8000"
    print_status "   gRPC: localhost:9000"
    print_status "   Health: http://localhost:8000/health"
    print_status "   Metrics: http://localhost:8000/metrics"
    print_status ""

    # Load credentials for display
    local grafana_password=""
    local postgres_password=""
    local postgres_admin_password=""

    if [[ -f ".env.grafana" ]]; then
        grafana_password=$(grep "^GF_SECURITY_ADMIN_PASSWORD=" .env.grafana | cut -d'=' -f2)
    fi

    if [[ -f ".env.postgres" ]]; then
        postgres_password=$(grep "^POSTGRES_PASSWORD=" .env.postgres | cut -d'=' -f2)
        postgres_admin_password=$(grep "^POSTGRES_ADMIN_PASSWORD=" .env.postgres | cut -d'=' -f2)
    fi

    # Grafana with credentials and direct dashboard links
    print_status "📊 Grafana:"
    if [[ -n "$grafana_password" ]]; then
        print_status "   Login: http://localhost:3000 (admin / ${grafana_password})"

        # Test if login works, if not reset password automatically
        if ! curl -f -X POST http://localhost:3000/api/auth/login \
             -H "Content-Type: application/json" \
             -d "{\"user\":\"admin\",\"password\":\"${grafana_password}\"}" \
             >/dev/null 2>&1; then
            print_status "   🔧 Auto-fixing Grafana admin password..."
            docker exec gridtelemetry-grafana grafana cli admin reset-admin-password "${grafana_password}" >/dev/null 2>&1 || true
            print_status "   ✅ Password reset complete"
        fi

        print_status "   Dashboards:"
        print_status "     📈 Overview: http://localhost:3000/d/gridtelemetry-overview"
        print_status "     🔍 Comprehensive: http://localhost:3000/d/gridtelemetry-comprehensive"
    else
        print_status "   Login: http://localhost:3000 (admin / admin)"
        print_status "   Dashboards:"
        print_status "     📈 Overview: http://localhost:3000/d/gridtelemetry-overview"
        print_status "     🔍 Comprehensive: http://localhost:3000/d/gridtelemetry-comprehensive"
    fi
    print_status ""

    # PostgreSQL with credentials
    print_status "🗄️  PostgreSQL:"
    print_status "   Host: localhost:5432, Database: gridtelemetry"
    if [[ -n "$postgres_password" ]]; then
        print_status "   Superuser: postgres / ${postgres_password}"
        print_status "   Admin: gridtelemetry_admin / ${postgres_admin_password}"
        print_status "   Connection: postgresql://postgres:${postgres_password}@localhost:5432/gridtelemetry"
    else
        print_status "   Default credentials - check .env.postgres"
    fi
    print_status ""

    # Adminer with database credentials
    print_status "🗃️  Adminer (Database Web UI):"
    if [[ -n "$postgres_password" ]]; then
        local adminer_url="http://localhost:8080/?pgsql=postgres&username=postgres&db=gridtelemetry"
        print_status "   Web UI: ${adminer_url}"
        print_status "   Password: ${postgres_password}"
    else
        print_status "   Web UI: http://localhost:8080"
    fi
    print_status ""

    # Prometheus
    print_status "📈 Prometheus:"
    print_status "   Web UI: http://localhost:9090"
    print_status "   Targets: http://localhost:9090/targets"
    print_status "   Service Discovery: http://localhost:9090/service-discovery"
    print_status ""

    # Jaeger
    print_status "🔍 Jaeger (Distributed Tracing):"
    print_status "   Web UI: http://localhost:16686"
    print_status "   Search: http://localhost:16686/search"
    print_status ""

    # Additional services
    print_status "📡 Additional Services:"
    print_status "   📊 Node Exporter: http://localhost:9100/metrics (Host system metrics)"
    print_status "   🔄 Kafka UI: http://localhost:8082"
    print_status ""

    print_success "🎯 Quick Start: All services are ready!"
    print_status "💡 Tip: Click the URLs above to open directly in your browser"
}

# Stop Docker Compose services
docker_down() {
    print_status "Stopping Docker Compose services..."
    # Source credentials for consistency (though not strictly needed for down)
    source ./scripts/source-credentials.sh >/dev/null 2>&1 || true
    docker-compose -f docker/docker-compose.yaml down -v
    print_success "Services stopped"
}

# Production deployment functions
production_up() {
    print_status "🚀 Starting GridTelemetry Production Services..."
    print_status "   Services: gridtelemetry-service, postgres, kafka, zookeeper"
    print_status "   Network: gridtelemetry-production (isolated)"
    print_status ""

    # Ensure we have credentials
    if [[ ! -f ".env.postgres" ]] || [[ ! -f ".env.gridtelemetry" ]]; then
        print_status "Generating required credential files..."
        ./scripts/generate-all-credentials.sh development >/dev/null 2>&1
        print_success "Credentials generated"
    fi

    # Source credentials for docker-compose interpolation
    print_status "Sourcing credential environment variables..."
    source ./scripts/source-credentials.sh >/dev/null 2>&1 || true

    # Start production services
    docker-compose -f docker/docker-compose.production.yaml up -d

    # Wait for services to be healthy
    print_status "⏳ Waiting for services to become healthy..."
    local max_wait=120
    local wait_time=0

    while [[ $wait_time -lt $max_wait ]]; do
        if docker-compose -f docker/docker-compose.production.yaml ps | grep -q "healthy\|Up"; then
            if [[ $(docker-compose -f docker/docker-compose.production.yaml ps -q | wc -l) -eq $(docker-compose -f docker/docker-compose.production.yaml ps --filter "status=running" -q | wc -l) ]]; then
                break
            fi
        fi
        sleep 5
        wait_time=$((wait_time + 5))
        echo -n "."
    done
    echo ""

    if [[ $wait_time -ge $max_wait ]]; then
        print_warning "Services may not be fully healthy yet. Check with: ./build.sh production-status"
    else
        print_success "✅ Production services are running!"
    fi

    production_status
}

production_down() {
    print_status "🛑 Stopping GridTelemetry Production Services..."
    docker-compose -f docker/docker-compose.production.yaml down -v
    print_success "Production services stopped"
}

management_up() {
    print_status "📊 Starting GridTelemetry Management Services..."
    print_status "   Services: prometheus, grafana, jaeger, node-exporter"
    print_status "   Network: gridtelemetry-management (connects to production)"
    print_status ""

    # Ensure production network exists
    if ! docker network ls | grep -q "gridtelemetry-production"; then
        print_error "Production network not found. Start production services first with: ./build.sh production-up"
        exit 1
    fi

    # Ensure we have credentials
    if [[ ! -f ".env.grafana" ]]; then
        print_status "Generating Grafana credentials..."
        ./scripts/generate-all-credentials.sh development >/dev/null 2>&1
        print_success "Credentials generated"
    fi

    # Source credentials for docker-compose interpolation
    print_status "Sourcing credential environment variables..."
    source ./scripts/source-credentials.sh >/dev/null 2>&1 || true

    # Start management services
    docker-compose -f docker/docker-compose.management.yaml up -d

    print_success "✅ Management services are running!"

    # Display access information
    local grafana_password=""
    if [[ -f ".env.grafana" ]]; then
        grafana_password=$(grep "^GF_SECURITY_ADMIN_PASSWORD=" .env.grafana | cut -d'=' -f2 2>/dev/null || echo "admin")
    fi

    print_status ""
    print_status "🔗 Management Services Access:"
    print_status "   📈 Prometheus: http://localhost:9090"
    print_status "   📊 Grafana: http://localhost:3000 (admin / ${grafana_password})"
    print_status "   🔍 Jaeger: http://localhost:16686"
    print_status "   🖥️  Node Exporter: http://localhost:9100/metrics"
    print_status ""
}

management_down() {
    print_status "🛑 Stopping GridTelemetry Management Services..."
    docker-compose -f docker/docker-compose.management.yaml down -v
    print_success "Management services stopped"
}

production_status() {
    print_status "📋 GridTelemetry Service Status"
    print_status ""

    # Check production services
    print_status "🚀 Production Services:"
    if docker network ls | grep -q "gridtelemetry-production"; then
        local prod_containers
        prod_containers=$(docker ps --filter "network=gridtelemetry-production" --format "table {{.Names}}\t{{.Status}}" | tail -n +2)
        if [[ -n "$prod_containers" ]]; then
            echo "$prod_containers" | while read -r line; do
                local name
                local status
                name=$(echo "$line" | awk '{print $1}')
                status=$(echo "$line" | cut -d' ' -f2-)
                if echo "$status" | grep -q "Up"; then
                    print_success "   ✅ $name: $status"
                else
                    print_error "   ❌ $name: $status"
                fi
            done
        else
            print_warning "   ⚠️  No production services running"
        fi
    else
        print_warning "   ⚠️  Production network not found"
    fi

    print_status ""

    # Check management services
    print_status "📊 Management Services:"
    if docker network ls | grep -q "gridtelemetry-management"; then
        local mgmt_containers
        mgmt_containers=$(docker ps --filter "network=gridtelemetry-management" --format "table {{.Names}}\t{{.Status}}" | tail -n +2)
        if [[ -n "$mgmt_containers" ]]; then
            echo "$mgmt_containers" | while read -r line; do
                local name
                local status
                name=$(echo "$line" | awk '{print $1}')
                status=$(echo "$line" | cut -d' ' -f2-)
                if echo "$status" | grep -q "Up"; then
                    print_success "   ✅ $name: $status"
                else
                    print_error "   ❌ $name: $status"
                fi
            done
        else
            print_warning "   ⚠️  No management services running"
        fi
    else
        print_warning "   ⚠️  Management network not found"
    fi

    print_status ""

    # Show service endpoints if services are running
    if docker ps --filter "network=gridtelemetry-production" --quiet | grep -q .; then
        print_status "🔗 Production Service Endpoints:"
        print_status "   🌐 GridTelemetry API:"
        print_status "     HTTP: http://localhost:8000"
        print_status "     gRPC: localhost:9000"
        print_status "     Health: http://localhost:8000/health"
        print_status "     Metrics: http://localhost:8000/metrics"
        print_status "   🗄️  PostgreSQL: localhost:5432"
        print_status "   📨 Kafka: localhost:9092 (internal), localhost:29092 (external)"
        print_status ""
    fi

    if docker ps --filter "network=gridtelemetry-management" --quiet | grep -q .; then
        print_status "🔗 Management Service Endpoints:"
        print_status "   📈 Prometheus: http://localhost:9090"
        print_status "   📊 Grafana: http://localhost:3000"
        print_status "   🔍 Jaeger: http://localhost:16686"
        print_status "   🖥️  Node Exporter: http://localhost:9100"
        print_status ""
    fi
}

# Dashboard management functions
dashboard_update() {
    print_status "Updating development dashboards..."
    if [[ -x "docker/scripts/update-dev-dashboards.sh" ]]; then
        ./docker/scripts/update-dev-dashboards.sh "$@"
    else
        print_error "Dashboard update script not found or not executable"
        exit 1
    fi
}

dashboard_export() {
    print_status "Exporting dashboards from Grafana..."
    if [[ -x "docker/scripts/export-dashboards.sh" ]]; then
        ./docker/scripts/export-dashboards.sh "$@"
    else
        print_error "Dashboard export script not found or not executable"
        exit 1
    fi
}

dashboard_list() {
    print_status "Listing dashboards..."
    if [[ -x "docker/scripts/update-dev-dashboards.sh" ]]; then
        ./docker/scripts/update-dev-dashboards.sh list
    else
        print_error "Dashboard script not found or not executable"
        exit 1
    fi
}

dashboard_validate() {
    print_status "Validating dashboard files..."
    if [[ -x "docker/scripts/update-dev-dashboards.sh" ]]; then
        ./docker/scripts/update-dev-dashboards.sh validate
    else
        print_error "Dashboard script not found or not executable"
        exit 1
    fi
}

# Generate test coverage
generate_coverage() {
    print_status "Generating test coverage report..."
    # Exclude generated code packages
    bazel coverage //internal/... //test/... //e2e/pkg:all --test_output=summary

    # Convert coverage to HTML
    if command -v genhtml &> /dev/null; then
        genhtml bazel-out/_coverage/_coverage_report.dat -o coverage_html
        print_success "Coverage report generated in coverage_html/"
    else
        print_success "Coverage data generated in bazel-out/_coverage/"
    fi
}

# View coverage with interactive terminal tools
view_coverage() {
    print_status "Generating coverage profile and launching interactive viewer..."

    # Generate Go coverage profile for viewing tools (excluding generated code)
    go test -coverprofile=coverage.out ./internal/... ./test/... ./e2e/pkg

    # Get gocovsh tool path
    local gocovsh_path
    gocovsh_path="$(get_tool_path "gocovsh")"

    # Try gocovsh first (most interactive)
    if [[ -x "$gocovsh_path" ]] || command -v "$gocovsh_path" &> /dev/null; then
        print_status "Launching interactive coverage explorer (gocovsh)..."
        print_status "Navigation: j/k to move, enter to select, esc to go back, q to quit"
        "$gocovsh_path"
    else
        print_error "gocovsh not found. Run './tools/install-tools.sh' to install all tools"
        exit 1
    fi
}

# View coverage in terminal with color visualization
view_coverage_terminal() {
    print_status "Displaying coverage visualization in terminal..."

    # Get go-carpet tool path
    local go_carpet_path
    go_carpet_path="$(get_tool_path "go-carpet")"

    # Try go-carpet for terminal visualization
    if [[ -x "$go_carpet_path" ]] || command -v "$go_carpet_path" &> /dev/null; then
        print_status "Generating colorized coverage view..."
        "$go_carpet_path" -256colors ./internal/... ./test/... | less -R
    else
        print_error "go-carpet not found. Run './tools/install-tools.sh' to install all tools"
        exit 1
    fi
}

# View coverage as HTML in browser
view_coverage_html() {
    print_status "Generating HTML coverage report..."

    # Generate Go coverage profile (excluding generated code)
    go test -coverprofile=coverage.out ./internal/... ./test/... ./e2e/pkg

    # Generate HTML and open in browser
    go tool cover -html=coverage.out -o coverage.html
    print_success "HTML coverage report generated: coverage.html"

    # Try to open in browser
    if command -v open &> /dev/null; then
        open coverage.html
        print_status "Opened coverage report in browser"
    elif command -v xdg-open &> /dev/null; then
        xdg-open coverage.html
        print_status "Opened coverage report in browser"
    else
        print_status "Open coverage.html in your browser to view the report"
    fi
}

# Run security checks
run_security() {
    print_status "Running security checks..."

    # Get tool paths
    local gosec_path
    local gitleaks_path

    gosec_path="$(get_tool_path "gosec")"
    gitleaks_path="$(get_tool_path "gitleaks")"

    # Go security scanning
    if [[ -x "$gosec_path" ]] || command -v "$gosec_path" &> /dev/null; then
        "$gosec_path" ./...
        print_success "Go security scan completed"
    else
        print_warning "gosec not found, skipping Go security scan"
    fi

    # Secret detection
    if [[ -x "$gitleaks_path" ]] || command -v "$gitleaks_path" &> /dev/null; then
        "$gitleaks_path" detect --source . -v
        print_success "Secret detection completed"
    else
        print_warning "gitleaks not found, skipping secret detection"
    fi
}

# Validate API documentation
validate_api_docs() {
    print_status "Validating API documentation..."

    # Check if OpenAPI spec exists
    if [[ ! -f "api/openapi.yaml" ]]; then
        print_error "OpenAPI specification not found at api/openapi.yaml"
        return 1
    fi

    # Basic YAML syntax validation (check for common issues)
    print_status "Validating OpenAPI YAML basic syntax..."

    # Check for basic YAML structure issues
    local yaml_errors=()

    # Check for tabs (YAML should use spaces only)
    if grep -q $'\t' api/openapi.yaml; then
        yaml_errors+=("YAML contains tab characters (should use spaces only)")
    fi

    # Check for basic structure
    if ! grep -q "^openapi:" api/openapi.yaml; then
        yaml_errors+=("Missing required 'openapi:' field")
    fi

    if ! grep -q "^info:" api/openapi.yaml; then
        yaml_errors+=("Missing required 'info:' field")
    fi

    if ! grep -q "^paths:" api/openapi.yaml; then
        yaml_errors+=("Missing required 'paths:' field")
    fi

    # Report errors if found
    if [[ ${#yaml_errors[@]} -gt 0 ]]; then
        for error in "${yaml_errors[@]}"; do
            print_error "$error"
        done
        return 1
    fi

    print_success "OpenAPI basic YAML syntax validation passed"

    # Run Bazel validation target if available
    if bazel query "//api:validate_openapi" &>/dev/null; then
        print_status "Running Bazel OpenAPI validation..."
        if ! bazel build //api:validate_openapi; then
            print_error "Bazel OpenAPI validation failed"
            return 1
        fi
        print_success "Bazel OpenAPI validation passed"
    fi

    print_success "API documentation validation completed"
}

# Validate entire project
validate_project() {
    print_status "Validating entire project..."

    update_deps
    generate
    validate_api_docs
    run_lint
    run_tests
    run_security
    build_service
    build_docker

    print_success "Project validation completed successfully!"
}

# Complete build validation including E2E tests
build_all() {
    print_status "Running complete build validation with E2E tests..."

    # Clean everything first for a fresh start
    clean_artifacts

    # Update dependencies and generate code
    update_deps
    generate

    # Generate credentials for all services
    print_status "Generating credentials for all services..."
    ./scripts/generate-all-credentials.sh --force

    # Build the service first
    build_service

    # Run linting
    run_lint

    # Run unit tests first (fastest feedback)
    run_unit_tests

    # Run all other tests except e2e
    print_status "Running non-E2E tests..."
    bazel test //... --test_tag_filters=-e2e --test_output=all

    # Run security checks
    run_security

    # Build Docker image
    build_docker

    # Generate documentation
    print_status "Generating Go documentation..."
    generate_docs

    # Run E2E tests with clean state (last since they take longest and require Docker)
    run_e2e_tests_clean

    print_success "🎉 Complete build validation passed! Project is in excellent state."
    print_status "✅ Clean build from scratch"
    print_status "✅ Code generation completed"
    print_status "✅ All linting passed"
    print_status "✅ All unit tests passed"
    print_status "✅ All integration tests passed"
    print_status "✅ Security checks passed"
    print_status "✅ Docker build successful"
    print_status "✅ Documentation generated"
    print_status "✅ All E2E tests passed"
    print_status ""
    print_success "Ready to commit! 🚀"
}

# Quick validation without E2E tests (faster feedback)
quick_check() {
    print_status "Running quick validation (no E2E tests)..."

    # Build the service first
    build_service

    # Run linting
    run_lint

    # Run unit tests first (fastest feedback)
    run_unit_tests

    # Run all other tests except e2e
    print_status "Running non-E2E tests..."
    bazel test //... --test_tag_filters=-e2e --test_output=all

    print_success "🎉 Quick validation passed!"
    print_status "✅ Service builds successfully"
    print_status "✅ All linting passed"
    print_status "✅ All unit tests passed"
    print_status "✅ All integration tests passed"
    print_status ""
    print_success "Ready for E2E tests or commit! Use './build.sh ci' for full validation."
}

# Setup GKE cluster
setup_gke_cluster() {
    print_status "Setting up GKE cluster..."
    if [[ -x "./scripts/gcp-setup.sh" && -x "./scripts/deploy.sh" ]]; then
        ./scripts/gcp-setup.sh
        ./scripts/deploy.sh setup
        print_success "GKE cluster setup completed"
    else
        print_error "Deployment scripts not found or not executable"
        exit 1
    fi
}

# Deploy to Kubernetes
deploy_to_k8s() {
    print_status "Deploying to Kubernetes..."
    if [[ -x "./scripts/deploy.sh" ]]; then
        ./scripts/deploy.sh deploy
        print_success "Kubernetes deployment completed"
    else
        print_error "Deployment script not found or not executable"
        exit 1
    fi
}

# Check Kubernetes deployment status
check_k8s_status() {
    print_status "Checking Kubernetes deployment status..."
    if [[ -x "./scripts/deploy.sh" ]]; then
        ./scripts/deploy.sh status
    else
        print_error "Deployment script not found or not executable"
        exit 1
    fi
}

# Prepare progress report prompt for Claude
generate_progress_report() {
    print_status "Preparing progress report prompt for Claude analysis..."
    if [[ -x "./scripts/prepare-progress-prompt.sh" ]]; then
        ./scripts/prepare-progress-prompt.sh "$@"
    else
        print_error "Progress prompt preparation script not found or not executable"
        exit 1
    fi
}

# Generate secure credentials
generate_credentials() {
    print_status "Generating secure credentials..."
    if [[ -x "./scripts/generate-all-credentials.sh" ]]; then
        ./scripts/generate-all-credentials.sh "$@"
    else
        print_error "Credential generation script not found or not executable"
        exit 1
    fi
}

# Documentation generation functions

# Generate Go documentation
generate_docs() {
    print_status "Generating Go documentation..."
    if [[ -x "./scripts/generate-docs.sh" ]]; then
        ./scripts/generate-docs.sh "$@"
    else
        print_error "Documentation generation script not found or not executable"
        exit 1
    fi
}

# Serve documentation with pkgsite (preferred)
serve_docs() {
    print_status "Starting documentation server with pkgsite..."
    if [[ -x "./scripts/serve-docs.sh" ]]; then
        ./scripts/serve-docs.sh "$@"
    else
        print_error "Documentation server script not found or not executable"
        exit 1
    fi
}

# Serve documentation with godoc (fallback)
serve_docs_godoc() {
    print_status "Starting documentation server with godoc..."
    if [[ -x "./scripts/serve-docs.sh" ]]; then
        ./scripts/serve-docs.sh --godoc "$@"
    else
        print_error "Documentation server script not found or not executable"
        exit 1
    fi
}

# Generate docs and open in browser
open_docs() {
    print_status "Generating documentation and opening in browser..."

    # Generate docs first
    generate_docs

    # Determine which browser opener to use
    local opener=""
    if command -v open &> /dev/null; then
        opener="open"
    elif command -v xdg-open &> /dev/null; then
        opener="xdg-open"
    elif command -v start &> /dev/null; then
        opener="start"
    fi

    # Start server in background and open browser
    print_status "Starting documentation server..."

    # Use pkgsite if available, fallback to godoc
    local port=8080
    local url="http://localhost:$port"

    if command -v pkgsite &> /dev/null || [[ -f "$(go env GOPATH)/bin/pkgsite" ]]; then
        print_status "Using pkgsite server on port $port"
        url="$url/github.com/andrewdeandrade/gridtelemetry"
    else
        port=6060
        url="http://localhost:$port/pkg/github.com/andrewdeandrade/gridtelemetry/"
        print_status "Using godoc server on port $port"
    fi

    # Check if port is already in use
    if lsof -Pi ":$port" -sTCP:LISTEN -t >/dev/null 2>&1; then
        print_status "Documentation server already running on port $port"
    else
        print_status "Starting documentation server in background..."
        if [[ "$port" == "6060" ]]; then
            ./scripts/serve-docs.sh --godoc --port "$port" > /dev/null 2>&1 &
        else
            ./scripts/serve-docs.sh --port "$port" > /dev/null 2>&1 &
        fi
        sleep 3  # Give server time to start
    fi

    if [[ -n "$opener" ]]; then
        print_success "Opening documentation in browser: $url"
        "$opener" "$url"
    else
        print_success "Documentation server started"
        print_status "Open your browser and visit: $url"
    fi
}

# Clean documentation directory
clean_docs() {
    print_status "Cleaning documentation directory..."
    if [[ -d "./godocs" ]]; then
        rm -rf "./godocs"
        print_success "Documentation directory cleaned"
    else
        print_status "No documentation directory to clean"
    fi
}

# Performance testing functions

run_performance_test() {
    local scenario="$1"
    shift

    print_status "Running $scenario performance test..."

    # Check if performance test script exists
    if [[ ! -f "./performance/run-performance-tests.sh" ]]; then
        print_error "Performance test script not found. Run './tools/install-tools.sh' to set up k6."
        return 1
    fi

    # Check if service is running
    if ! curl -s -f "http://localhost:8000/health" > /dev/null; then
        print_warning "GridTelemetry service is not running"
        print_status "Starting services with docker-compose..."
        docker_up

        # Wait for service to be ready
        print_status "Waiting for service to start..."
        for _ in {1..30}; do
            if curl -s -f "http://localhost:8000/health" > /dev/null; then
                print_success "Service is ready"
                break
            fi
            sleep 2
        done

        if ! curl -s -f "http://localhost:8000/health" > /dev/null; then
            print_error "Service failed to start"
            return 1
        fi
    fi

    # Run the performance test
    ./performance/run-performance-tests.sh --scenario "$scenario" --check-service "$@"
}

run_custom_performance_test() {
    local vus="${PERF_VUS:-10}"
    local duration="${PERF_DURATION:-1m}"

    print_status "Running custom performance test (VUs: $vus, Duration: $duration)..."

    if [[ ! -f "./performance/run-performance-tests.sh" ]]; then
        print_error "Performance test script not found. Run './tools/install-tools.sh' to set up k6."
        return 1
    fi

    # Check if service is running
    if ! curl -s -f "http://localhost:8000/health" > /dev/null; then
        print_warning "GridTelemetry service is not running"
        print_status "Starting services with docker-compose..."
        docker_up

        # Wait for service to be ready
        print_status "Waiting for service to start..."
        for _ in {1..30}; do
            if curl -s -f "http://localhost:8000/health" > /dev/null; then
                print_success "Service is ready"
                break
            fi
            sleep 2
        done
    fi

    # Run the custom performance test
    ./performance/run-performance-tests.sh --scenario load --vus "$vus" --duration "$duration" --check-service "$@"
}

show_performance_results() {
    local results_dir="./performance/results"

    print_status "Recent performance test results:"

    if [[ ! -d "$results_dir" ]]; then
        print_warning "No performance results directory found"
        print_status "Run a performance test first: ./build.sh perf-smoke"
        return 0
    fi

    # List recent result files
    local recent_results
    mapfile -t recent_results < <(find "$results_dir" -name "*_summary.json" -type f | sort -r | head -5)

    if [[ ${#recent_results[@]} -eq 0 ]]; then
        print_warning "No performance test results found"
        print_status "Run a performance test first: ./build.sh perf-smoke"
        return 0
    fi

    print_status "Found ${#recent_results[@]} recent result(s):"
    echo

    for result_file in "${recent_results[@]}"; do
        local basename
        basename=$(basename "$result_file" _summary.json)
        local timestamp="${basename%%_*}"
        local scenario="${basename##*_}"

        print_status "📊 $scenario test from $timestamp"

        if command -v jq &> /dev/null; then
            local total_reqs
            local success_rate
            local avg_time
            local p95_time
            total_reqs=$(jq -r '.metrics.http_reqs.total // 0' "$result_file")
            success_rate=$(jq -r '(.metrics.success_requests // 0) / ((.metrics.success_requests // 0) + (.metrics.error_requests // 0)) * 100' "$result_file")
            avg_time=$(jq -r '.metrics.http_req_duration.avg // 0' "$result_file")
            p95_time=$(jq -r '.metrics.http_req_duration.p95 // 0' "$result_file")

            printf "   Total Requests: %s\n" "$total_reqs"
            printf "   Success Rate: %.1f%%\n" "$success_rate"
            printf "   Avg Response: %.1fms\n" "$avg_time"
            printf "   95th Percentile: %.1fms\n" "$p95_time"
        else
            print_status "   File: $result_file"
        fi
        echo
    done

    print_status "To view detailed results, use: jq . $results_dir/[filename]"
}

# Main script logic
case "${1:-help}" in
    help)
        show_help
        ;;
    check-env)
        check_environment
        ;;
    doctor)
        doctor
        ;;
    deps)
        update_deps
        ;;
    generate)
        generate
        ;;
    build)
        build_service
        ;;
    test)
        run_tests
        ;;
    test-unit)
        run_unit_tests
        ;;
    test-unit-coverage)
        run_unit_tests_with_coverage
        ;;
    test-integration)
        run_integration_tests
        ;;
    test-e2e)
        run_e2e_tests
        ;;
    test-e2e-clean)
        run_e2e_tests_clean
        ;;
    lint)
        run_lint
        ;;
    format)
        format_code
        ;;
    clean)
        clean_artifacts
        ;;
    clean-build)
        clean_build
        ;;
    docker-build)
        build_docker
        ;;
    docker-up)
        docker_up
        ;;
    docker-down)
        docker_down
        ;;
    production-up)
        production_up
        ;;
    production-down)
        production_down
        ;;
    management-up)
        management_up
        ;;
    management-down)
        management_down
        ;;
    production-status)
        production_status
        ;;
    dashboard-update)
        dashboard_update "${@:2}"
        ;;
    dashboard-export)
        dashboard_export "${@:2}"
        ;;
    dashboard-list)
        dashboard_list
        ;;
    dashboard-validate)
        dashboard_validate
        ;;
    coverage)
        generate_coverage
        ;;
    view-coverage)
        view_coverage
        ;;
    view-coverage-term)
        view_coverage_terminal
        ;;
    view-coverage-html)
        view_coverage_html
        ;;
    security)
        run_security
        ;;
    validate-api-docs)
        validate_api_docs
        ;;
    validate)
        validate_project
        ;;
    build-all|ci)
        build_all
        ;;
    quick-check)
        quick_check
        ;;
    k8s-setup)
        setup_gke_cluster
        ;;
    k8s-deploy)
        deploy_to_k8s
        ;;
    k8s-status)
        check_k8s_status
        ;;
    progress-report)
        shift  # Remove 'progress-report' from arguments
        generate_progress_report "$@"
        ;;
    generate-creds)
        shift  # Remove 'generate-creds' from arguments
        generate_credentials "$@"
        ;;
    docs-generate)
        generate_docs "${@:2}"
        ;;
    docs-serve)
        serve_docs "${@:2}"
        ;;
    docs-serve-godoc)
        serve_docs_godoc "${@:2}"
        ;;
    docs-open)
        open_docs "${@:2}"
        ;;
    docs-clean)
        clean_docs "${@:2}"
        ;;
    perf-smoke)
        run_performance_test "smoke" "${@:2}"
        ;;
    perf-load)
        run_performance_test "load" "${@:2}"
        ;;
    perf-stress)
        run_performance_test "stress" "${@:2}"
        ;;
    perf-spike)
        run_performance_test "spike" "${@:2}"
        ;;
    perf-endurance)
        run_performance_test "endurance" "${@:2}"
        ;;
    perf-custom)
        run_custom_performance_test "${@:2}"
        ;;
    perf-results)
        show_performance_results "${@:2}"
        ;;
    *)
        print_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac
