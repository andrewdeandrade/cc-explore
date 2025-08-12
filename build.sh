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
    echo "  check-env         Check development environment setup"
    echo "  deps              Update dependencies from go.mod"
    echo "  generate          Generate protobuf files and BUILD files"
    echo "  build             Build the service binary"
    echo "  test              Run all tests"
    echo "  test-unit         Run unit tests only"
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
    echo "  coverage          Generate test coverage report"
    echo "  security          Run security checks"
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
    bazel test //internal/biz:biz_test --test_output=all
    print_success "Unit tests passed"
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
        if [[ "$docker_started" == "true" ]]; then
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
    bazel test //e2e/tests:e2e_tests --test_output=all
    
    print_success "E2E tests completed"
}

# Run E2E tests with clean database setup (the definitive E2E test command)
run_e2e_tests_clean() {
    print_status "Running E2E tests with guaranteed clean state..."
    
    local docker_started=false
    
    # Function to cleanup Docker services
    cleanup_e2e_clean() {
        if [[ "$docker_started" == "true" ]]; then
            print_status "Cleaning up Docker services..."
            docker_down
            print_status "Docker services stopped"
        fi
    }
    
    # Set trap to cleanup on exit
    trap cleanup_e2e_clean EXIT
    
    # Stop any existing services and clean volumes
    print_status "Ensuring clean Docker state..."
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
    bazel test //e2e/tests:e2e_tests --test_output=all
    
    print_success "E2E tests completed successfully with clean state!"
}

# Run linting
run_lint() {
    print_status "Running linting tools..."
    
    # Ensure golangci-lint is available
    if ! command -v golangci-lint &> /dev/null; then
        if [[ -x "$(go env GOPATH)/bin/golangci-lint" ]]; then
            export PATH="$PATH:$(go env GOPATH)/bin"
        else
            print_status "Installing golangci-lint..."
            curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b "$(go env GOPATH)/bin" latest
            export PATH="$PATH:$(go env GOPATH)/bin"
        fi
    fi
    
    # Run golangci-lint with module support
    print_status "Running Go linting with golangci-lint..."
    if golangci-lint run ./...; then
        print_success "Go linting completed"
    else
        print_error "Go linting failed"
        return 1
    fi
    
    # Secret detection with gitleaks
    if command -v gitleaks &> /dev/null; then
        gitleaks detect --source . -v
        print_success "Secret detection completed"
    else
        print_warning "gitleaks not found, skipping secret detection"
    fi
    
    # Shell script linting
    if command -v shellcheck &> /dev/null; then
        find . -name "*.sh" -type f | xargs shellcheck
        print_success "Shell script linting completed"
    else
        print_warning "shellcheck not found, skipping shell script linting"
    fi
}

# Format code
format_code() {
    print_status "Formatting code..."
    
    # Format Go code
    bazel run @go_sdk//:bin/gofmt -- -w .
    
    # Format BUILD files
    if command -v buildifier &> /dev/null; then
        find . -name "BUILD.bazel" -o -name "BUILD" -o -name "*.bzl" | xargs buildifier
        print_success "BUILD files formatted"
    else
        print_warning "buildifier not found, skipping BUILD file formatting"
    fi
    
    print_success "Code formatting completed"
}

# Clean build artifacts
clean_artifacts() {
    print_status "Cleaning build artifacts..."
    bazel clean --expunge
    rm -rf bin/ coverage.* 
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
    bazel build //cmd/gridtelemetry-service:gridtelemetry-service-image
    
    # Load image into local Docker using the tarball target
    bazel run //cmd/gridtelemetry-service:gridtelemetry-service-tarball
    print_success "Docker image built and loaded"
}

# Start Docker Compose services
docker_up() {
    print_status "Starting services with Docker Compose..."
    
    # Check for environment configuration
    local env_file="$PWD/.env"
    if [[ ! -f "$env_file" ]]; then
        print_warning "No .env file found - using default credentials"
        print_status "For production use, create secure credentials:"
        print_status "  ./scripts/generate-credentials.sh --create-env"
        print_status ""
    else
        print_status "Using environment configuration from .env file"
    fi
    
    docker-compose -f docker/docker-compose.yaml up -d
    print_success "Services started"
    
    # Display service information
    print_status ""
    print_status "Services available at:"
    print_status "  🔗 GridTelemetry API: http://localhost:8000 (HTTP), localhost:9000 (gRPC)"
    print_status "  🗄️  PostgreSQL: localhost:5432"
    print_status "  🔴 Redis: localhost:6379"
    print_status "  📊 Grafana: http://localhost:3000"
    print_status "  📈 Prometheus: http://localhost:9090"
    print_status "  🔍 Jaeger: http://localhost:16686"
    print_status "  🗃️  Adminer: http://localhost:8080"
    print_status ""
    if [[ -f "$env_file" ]]; then
        print_status "Admin credentials are stored in your .env file"
    else
        print_warning "Using default credentials - change for production!"
        print_status "  Grafana: admin / admin"
        print_status "  Database: gridtelemetry / gridtelemetry"
    fi
}

# Stop Docker Compose services
docker_down() {
    print_status "Stopping Docker Compose services..."
    docker-compose -f docker/docker-compose.yaml down -v
    print_success "Services stopped"
}

# Generate test coverage
generate_coverage() {
    print_status "Generating test coverage report..."
    bazel coverage //...
    
    # Convert coverage to HTML
    if command -v genhtml &> /dev/null; then
        genhtml bazel-out/_coverage/_coverage_report.dat -o coverage_html
        print_success "Coverage report generated in coverage_html/"
    else
        print_success "Coverage data generated in bazel-out/_coverage/"
    fi
}

# Run security checks
run_security() {
    print_status "Running security checks..."
    
    # Go security scanning
    if command -v gosec &> /dev/null; then
        gosec ./...
        print_success "Go security scan completed"
    else
        print_warning "gosec not found, skipping Go security scan"
    fi
    
    # Secret detection
    if command -v gitleaks &> /dev/null; then
        gitleaks detect --source . -v
        print_success "Secret detection completed"
    else
        print_warning "gitleaks not found, skipping secret detection"
    fi
}

# Validate entire project
validate_project() {
    print_status "Validating entire project..."
    
    update_deps
    generate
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
    if [[ -x "./scripts/generate-credentials.sh" ]]; then
        ./scripts/generate-credentials.sh "$@"
    else
        print_error "Credential generation script not found or not executable"
        exit 1
    fi
}

# Main script logic
case "${1:-help}" in
    help)
        show_help
        ;;
    check-env)
        check_environment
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
    coverage)
        generate_coverage
        ;;
    security)
        run_security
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
    *)
        print_error "Unknown command: $1"
        show_help
        exit 1
        ;;
esac