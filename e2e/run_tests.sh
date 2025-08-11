#!/bin/bash

# End-to-End Test Runner for GridTelemetry
# This script manages the complete E2E testing lifecycle

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m' # No Color

# Helper functions
print_status() {
    echo -e "${BLUE}[E2E-TEST]${NC} $1"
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

# Configuration
DOCKER_COMPOSE_FILE="${PROJECT_ROOT}/docker/docker-compose.yaml"
SERVICE_HTTP_URL="http://localhost:8000"
SERVICE_GRPC_URL="localhost:9000"
MAX_STARTUP_WAIT=120  # seconds
HEALTH_CHECK_INTERVAL=5  # seconds

# Function to show help
show_help() {
    echo "GridTelemetry E2E Test Runner"
    echo ""
    echo "Usage: $0 [command] [options]"
    echo ""
    echo "Commands:"
    echo "  run         Run all E2E tests (default)"
    echo "  lifecycle   Run sensor lifecycle tests only"
    echo "  spatial     Run spatial query tests only"
    echo "  errors      Run error scenario tests only"
    echo "  setup       Setup test environment only"
    echo "  cleanup     Cleanup test environment only"
    echo "  status      Check service health status"
    echo "  logs        Show service logs"
    echo "  help        Show this help message"
    echo ""
    echo "Options:"
    echo "  --no-setup     Skip environment setup"
    echo "  --no-cleanup   Skip environment cleanup"
    echo "  --verbose      Enable verbose output"
    echo "  --parallel     Run tests in parallel (when supported)"
    echo ""
    echo "Examples:"
    echo "  $0 run                    # Full E2E test suite"
    echo "  $0 lifecycle --verbose    # Lifecycle tests with verbose output"
    echo "  $0 setup                  # Just start services"
    echo "  $0 cleanup                # Just stop services"
    echo ""
}

# Function to check if a service is healthy
check_service_health() {
    local service_name=$1
    local health_url=$2
    
    print_status "Checking health of $service_name..."
    
    if curl -sf "$health_url" >/dev/null 2>&1; then
        print_success "$service_name is healthy"
        return 0
    else
        print_error "$service_name is not healthy"
        return 1
    fi
}

# Function to wait for services to be ready
wait_for_services() {
    print_status "Waiting for services to be ready..."
    
    local wait_time=0
    local services_ready=false
    
    while [ $wait_time -lt $MAX_STARTUP_WAIT ] && [ "$services_ready" = false ]; do
        print_status "Checking services... (${wait_time}s/${MAX_STARTUP_WAIT}s)"
        
        # Check if GridTelemetry service is responding
        if curl -sf "${SERVICE_HTTP_URL}/health" >/dev/null 2>&1; then
            print_success "GridTelemetry service is ready"
            services_ready=true
        else
            print_status "GridTelemetry service not ready yet, waiting..."
            sleep $HEALTH_CHECK_INTERVAL
            wait_time=$((wait_time + HEALTH_CHECK_INTERVAL))
        fi
    done
    
    if [ "$services_ready" = false ]; then
        print_error "Services did not become ready within $MAX_STARTUP_WAIT seconds"
        print_status "Showing service logs for debugging:"
        docker-compose -f "$DOCKER_COMPOSE_FILE" logs --tail=50
        return 1
    fi
    
    print_success "All services are ready for testing"
    return 0
}

# Function to setup test environment
setup_environment() {
    print_status "Setting up E2E test environment..."
    
    cd "$PROJECT_ROOT"
    
    # Build the service first
    print_status "Building GridTelemetry service..."
    ./build.sh build
    ./build.sh docker-build
    
    # Start services
    print_status "Starting services with Docker Compose..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" up -d
    
    # Wait for services to be ready
    if ! wait_for_services; then
        print_error "Failed to setup test environment"
        return 1
    fi
    
    print_success "E2E test environment setup completed"
    return 0
}

# Function to cleanup test environment
cleanup_environment() {
    print_status "Cleaning up E2E test environment..."
    
    cd "$PROJECT_ROOT"
    
    # Stop and remove containers
    docker-compose -f "$DOCKER_COMPOSE_FILE" down -v --remove-orphans
    
    print_success "E2E test environment cleanup completed"
}

# Function to check service status
check_status() {
    print_status "Checking service status..."
    
    # Check Docker containers
    print_status "Docker container status:"
    docker-compose -f "$DOCKER_COMPOSE_FILE" ps
    
    echo ""
    
    # Check service health endpoints
    check_service_health "GridTelemetry HTTP" "${SERVICE_HTTP_URL}/health" || true
    check_service_health "PostgreSQL" "http://localhost:5432" || true
    check_service_health "Prometheus" "http://localhost:9090/-/healthy" || true
    check_service_health "Grafana" "http://localhost:3000/api/health" || true
}

# Function to show service logs
show_logs() {
    print_status "Showing service logs..."
    docker-compose -f "$DOCKER_COMPOSE_FILE" logs --follow
}

# Function to run specific test suite
run_test_suite() {
    local test_name=$1
    local bazel_target=$2
    local verbose=${3:-false}
    
    print_status "Running $test_name E2E tests..."
    
    cd "$PROJECT_ROOT"
    
    local bazel_args=()
    if [ "$verbose" = true ]; then
        bazel_args+=("--test_output=all")
        bazel_args+=("--test_arg=-v")
    fi
    
    if bazel test "$bazel_target" "${bazel_args[@]}"; then
        print_success "$test_name tests passed"
        return 0
    else
        print_error "$test_name tests failed"
        return 1
    fi
}

# Function to run all E2E tests
run_all_tests() {
    local verbose=${1:-false}
    local parallel=${2:-false}
    
    print_status "Running complete E2E test suite..."
    
    local failed_tests=()
    
    # Run sensor lifecycle tests
    if ! run_test_suite "Sensor Lifecycle" "//e2e/tests:sensor_lifecycle_test" "$verbose"; then
        failed_tests+=("lifecycle")
    fi
    
    # Run spatial query tests
    if ! run_test_suite "Spatial Queries" "//e2e/tests:spatial_queries_test" "$verbose"; then
        failed_tests+=("spatial")
    fi
    
    # Run error scenario tests
    if ! run_test_suite "Error Scenarios" "//e2e/tests:error_scenarios_test" "$verbose"; then
        failed_tests+=("errors")
    fi
    
    # Report results
    if [ ${#failed_tests[@]} -eq 0 ]; then
        print_success "All E2E tests passed!"
        return 0
    else
        print_error "Some E2E tests failed: ${failed_tests[*]}"
        return 1
    fi
}

# Parse command line arguments
COMMAND="run"
NO_SETUP=false
NO_CLEANUP=false
VERBOSE=false
PARALLEL=false

while [[ $# -gt 0 ]]; do
    case $1 in
        run|lifecycle|spatial|errors|setup|cleanup|status|logs|help)
            COMMAND="$1"
            shift
            ;;
        --no-setup)
            NO_SETUP=true
            shift
            ;;
        --no-cleanup)
            NO_CLEANUP=true
            shift
            ;;
        --verbose)
            VERBOSE=true
            shift
            ;;
        --parallel)
            PARALLEL=true
            shift
            ;;
        *)
            print_error "Unknown argument: $1"
            show_help
            exit 1
            ;;
    esac
done

# Execute command
case "$COMMAND" in
    help)
        show_help
        exit 0
        ;;
    status)
        check_status
        exit $?
        ;;
    logs)
        show_logs
        exit $?
        ;;
    setup)
        setup_environment
        exit $?
        ;;
    cleanup)
        cleanup_environment
        exit $?
        ;;
    run)
        # Setup environment unless skipped
        if [ "$NO_SETUP" = false ]; then
            if ! setup_environment; then
                exit 1
            fi
        fi
        
        # Run tests
        run_all_tests "$VERBOSE" "$PARALLEL"
        TEST_RESULT=$?
        
        # Cleanup environment unless skipped
        if [ "$NO_CLEANUP" = false ]; then
            cleanup_environment
        fi
        
        exit $TEST_RESULT
        ;;
    lifecycle)
        # Setup environment unless skipped
        if [ "$NO_SETUP" = false ]; then
            if ! setup_environment; then
                exit 1
            fi
        fi
        
        # Run lifecycle tests
        run_test_suite "Sensor Lifecycle" "//e2e/tests:sensor_lifecycle_test" "$VERBOSE"
        TEST_RESULT=$?
        
        # Cleanup environment unless skipped
        if [ "$NO_CLEANUP" = false ]; then
            cleanup_environment
        fi
        
        exit $TEST_RESULT
        ;;
    spatial)
        # Setup environment unless skipped
        if [ "$NO_SETUP" = false ]; then
            if ! setup_environment; then
                exit 1
            fi
        fi
        
        # Run spatial tests
        run_test_suite "Spatial Queries" "//e2e/tests:spatial_queries_test" "$VERBOSE"
        TEST_RESULT=$?
        
        # Cleanup environment unless skipped
        if [ "$NO_CLEANUP" = false ]; then
            cleanup_environment
        fi
        
        exit $TEST_RESULT
        ;;
    errors)
        # Setup environment unless skipped
        if [ "$NO_SETUP" = false ]; then
            if ! setup_environment; then
                exit 1
            fi
        fi
        
        # Run error tests
        run_test_suite "Error Scenarios" "//e2e/tests:error_scenarios_test" "$VERBOSE"
        TEST_RESULT=$?
        
        # Cleanup environment unless skipped
        if [ "$NO_CLEANUP" = false ]; then
            cleanup_environment
        fi
        
        exit $TEST_RESULT
        ;;
    *)
        print_error "Unknown command: $COMMAND"
        show_help
        exit 1
        ;;
esac