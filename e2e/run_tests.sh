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
LOG_TOPIC="gridtelemetry-logs"
MAX_STARTUP_WAIT=120  # seconds
HEALTH_CHECK_INTERVAL=5  # seconds

# Load E2E configuration from docker-compose (single source of truth)
print_status "Loading E2E configuration from docker-compose..."
CONFIG_OUTPUT=$("$PROJECT_ROOT/scripts/extract-compose-ports.sh") || {
    print_error "Failed to extract service ports from docker-compose configuration"
    exit 1
}

# Export configuration variables
eval "$CONFIG_OUTPUT"

# Validate required configuration was loaded
if [ -z "$SERVICE_HTTP_URL" ] || [ -z "$SERVICE_GRPC_URL" ]; then
    print_error "Failed to load required E2E configuration variables"
    exit 1
fi

print_success "E2E configuration loaded: HTTP=$SERVICE_HTTP_URL, gRPC=$SERVICE_GRPC_URL"

# Function to show help
show_help() {
    echo "GridTelemetry E2E Test Runner"
    echo ""
    echo "Usage: $0 [command] [options]"
    echo ""
    echo "Commands:"
    echo "  run         Run all E2E tests (default)"
    echo "  test-only   Run all tests without setup/cleanup (assumes services running)"
    echo "  lifecycle   Run sensor lifecycle tests only"
    echo "  spatial     Run spatial query tests only"
    echo "  errors      Run error scenario tests only"
    echo "  setup       Setup test environment only"
    echo "  cleanup     Cleanup test environment only"
    echo "  status      Check service health status"
    echo "  logs        Show service logs (Docker Compose)"
    echo "  kafka-logs  Show structured logs from Kafka"
    echo "  logs-follow Follow logs in real-time from Kafka"
    echo "  help        Show this help message"
    echo ""
    echo "Options:"
    echo "  --no-setup     Skip environment setup"
    echo "  --no-cleanup   Skip environment cleanup"
    echo "  --verbose      Enable verbose output"
    echo "  --parallel     Run tests in parallel (when supported)"
    echo ""
    echo "Log Options (for kafka-logs and logs-follow):"
    echo "  --level=LEVEL  Filter by log level (debug,info,warn,error)"
    echo "  --service=SVC  Filter by service name"
    echo "  --since=TIME   Show logs since timestamp (e.g., 2024-01-01T10:00:00Z)"
    echo "  --lines=N      Show last N log messages (default: 100)"
    echo ""
    echo "Examples:"
    echo "  $0 run                    # Full E2E test suite with setup/cleanup"
    echo "  $0 test-only              # Run tests only (services already running)"
    echo "  $0 run --no-setup         # Run tests, skip setup (services running)"
    echo "  $0 run --no-cleanup       # Run tests, keep services running after"
    echo "  $0 lifecycle --verbose    # Lifecycle tests with verbose output"
    echo "  $0 setup                  # Just start services"
    echo "  $0 cleanup                # Just stop services"
    echo "  $0 kafka-logs --level=error --lines=50    # Show last 50 error logs"
    echo "  $0 logs-follow --service=gridtelemetry     # Follow logs for specific service"
    echo ""
    echo "Typical Development Workflow:"
    echo "  1. ./build.sh docker-up   # Start services with credentials"
    echo "  2. $0 test-only           # Run tests quickly (no setup/cleanup)"
    echo "  3. $0 test-only --verbose # Re-run with verbose output if needed"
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
    # Source all credential environment variables for docker-compose interpolation
    source ./scripts/source-credentials.sh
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
    source ./scripts/source-credentials.sh >/dev/null 2>&1 || true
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
    
    if [ ${#bazel_args[@]} -gt 0 ]; then
        bazel test "$bazel_target" "${bazel_args[@]}"
    else
        bazel test "$bazel_target"
    fi
    
    if [ $? -eq 0 ]; then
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
    
    # Run sensor lifecycle tests (both gRPC and HTTP)
    if ! run_test_suite "Sensor Lifecycle gRPC" "//e2e/tests:sensor_lifecycle_grpc_test" "$verbose"; then
        failed_tests+=("lifecycle-grpc")
    fi
    
    if ! run_test_suite "Sensor Lifecycle HTTP" "//e2e/tests:sensor_lifecycle_http_test" "$verbose"; then
        failed_tests+=("lifecycle-http")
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

# Function to check if Kafka is available
check_kafka_availability() {
    print_status "Checking Kafka availability..."
    
    # Check if Kafka container is running
    if ! docker-compose -f "$DOCKER_COMPOSE_FILE" ps kafka | grep -q "Up"; then
        print_error "Kafka service is not running. Start services first with: $0 setup"
        return 1
    fi
    
    # Check if Kafka is responding
    local kafka_check_cmd="docker exec gridtelemetry-kafka kafka-broker-api-versions --bootstrap-server localhost:9092"
    if ! $kafka_check_cmd >/dev/null 2>&1; then
        print_error "Kafka is not responding. Please wait for services to fully start."
        return 1
    fi
    
    return 0
}

# Function to format JSON log entry for readable output
format_log_entry() {
    local json_log="$1"
    
    # Extract key fields from JSON log using jq if available, otherwise use sed/grep
    if command -v jq >/dev/null 2>&1; then
        local timestamp=$(echo "$json_log" | jq -r '.timestamp // .ts // .time // "N/A"' 2>/dev/null)
        local level=$(echo "$json_log" | jq -r '.level // .lvl // "INFO"' 2>/dev/null | tr '[:lower:]' '[:upper:]')
        local service=$(echo "$json_log" | jq -r '.service // .component // "gridtelemetry"' 2>/dev/null)
        local message=$(echo "$json_log" | jq -r '.message // .msg // .log // .' 2>/dev/null)
        
        # Format with colors
        local level_color=""
        case "$level" in
            "ERROR") level_color="$RED" ;;
            "WARN"|"WARNING") level_color="$YELLOW" ;;
            "INFO") level_color="$GREEN" ;;
            "DEBUG") level_color="$BLUE" ;;
            *) level_color="$NC" ;;
        esac
        
        echo -e "${BLUE}[$timestamp]${NC} ${level_color}[$level]${NC} ${BOLD}[$service]${NC} $message"
    else
        # Fallback without jq - just print the raw JSON with basic formatting
        echo -e "${BLUE}[LOG]${NC} $json_log"
    fi
}

# Function to apply log filtering
should_include_log() {
    local log_entry="$1"
    
    # Filter by log level if specified
    if [ -n "$LOG_LEVEL" ]; then
        if command -v jq >/dev/null 2>&1; then
            local entry_level=$(echo "$log_entry" | jq -r '.level // .lvl // "info"' 2>/dev/null | tr '[:upper:]' '[:lower:]')
            local filter_level=$(echo "$LOG_LEVEL" | tr '[:upper:]' '[:lower:]')
            
            # Simple level filtering (debug < info < warn < error)
            case "$filter_level" in
                "debug") ;; # Include all levels
                "info") 
                    if [ "$entry_level" = "debug" ]; then return 1; fi ;;
                "warn"|"warning") 
                    if [ "$entry_level" = "debug" ] || [ "$entry_level" = "info" ]; then return 1; fi ;;
                "error") 
                    if [ "$entry_level" != "error" ]; then return 1; fi ;;
            esac
        fi
    fi
    
    # Filter by service if specified
    if [ -n "$LOG_SERVICE" ]; then
        if command -v jq >/dev/null 2>&1; then
            local entry_service=$(echo "$log_entry" | jq -r '.service // .component // "gridtelemetry"' 2>/dev/null)
            if ! echo "$entry_service" | grep -qi "$LOG_SERVICE"; then
                return 1
            fi
        fi
    fi
    
    return 0
}

# Function to show Kafka logs (batch mode)
show_kafka_logs() {
    if ! check_kafka_availability; then
        return 1
    fi
    
    print_status "Showing Kafka logs from topic: $LOG_TOPIC"
    if [ -n "$LOG_LEVEL" ]; then
        print_status "Filtering by level: $LOG_LEVEL"
    fi
    if [ -n "$LOG_SERVICE" ]; then
        print_status "Filtering by service: $LOG_SERVICE"
    fi
    
    local kafka_cmd="docker exec -i gridtelemetry-kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic $LOG_TOPIC --from-beginning --max-messages $LOG_LINES"
    
    # Add timestamp filtering if specified
    if [ -n "$LOG_SINCE" ]; then
        print_status "Filtering logs since: $LOG_SINCE"
        # Note: Kafka doesn't support native timestamp filtering in console consumer
        # This would require a more sophisticated consumer implementation
        print_warning "Timestamp filtering not yet implemented for batch mode"
    fi
    
    print_status "Consuming up to $LOG_LINES messages..."
    echo ""
    
    # Process each log line
    local line_count=0
    $kafka_cmd 2>/dev/null | while IFS= read -r log_line; do
        if should_include_log "$log_line"; then
            format_log_entry "$log_line"
            line_count=$((line_count + 1))
        fi
    done
    
    if [ $? -ne 0 ]; then
        print_error "Failed to consume logs from Kafka. Check if topic '$LOG_TOPIC' exists."
        return 1
    fi
}

# Function to follow Kafka logs (streaming mode)
follow_kafka_logs() {
    if ! check_kafka_availability; then
        return 1
    fi
    
    print_status "Following Kafka logs from topic: $LOG_TOPIC (Press Ctrl+C to stop)"
    if [ -n "$LOG_LEVEL" ]; then
        print_status "Filtering by level: $LOG_LEVEL"
    fi
    if [ -n "$LOG_SERVICE" ]; then
        print_status "Filtering by service: $LOG_SERVICE"
    fi
    echo ""
    
    local kafka_cmd="docker exec -i gridtelemetry-kafka kafka-console-consumer --bootstrap-server localhost:9092 --topic $LOG_TOPIC"
    
    # Start from latest messages for follow mode
    kafka_cmd="$kafka_cmd --offset latest"
    
    # Set up signal handling
    trap 'print_status "Stopping log follow..."; exit 0' INT TERM
    
    # Process each log line in real-time
    $kafka_cmd 2>/dev/null | while IFS= read -r log_line; do
        if should_include_log "$log_line"; then
            format_log_entry "$log_line"
        fi
    done
    
    if [ $? -ne 0 ]; then
        print_error "Failed to follow logs from Kafka. Check if topic '$LOG_TOPIC' exists."
        return 1
    fi
}

# Parse command line arguments
COMMAND="run"
NO_SETUP=false
NO_CLEANUP=false
VERBOSE=false
PARALLEL=false
LOG_LEVEL=""
LOG_SERVICE=""
LOG_SINCE=""
LOG_LINES="100"

while [[ $# -gt 0 ]]; do
    case $1 in
        run|test-only|lifecycle|spatial|errors|setup|cleanup|status|logs|kafka-logs|logs-follow|help)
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
        --level=*)
            LOG_LEVEL="${1#*=}"
            shift
            ;;
        --service=*)
            LOG_SERVICE="${1#*=}"
            shift
            ;;
        --since=*)
            LOG_SINCE="${1#*=}"
            shift
            ;;
        --lines=*)
            LOG_LINES="${1#*=}"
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
    kafka-logs)
        show_kafka_logs
        exit $?
        ;;
    logs-follow)
        follow_kafka_logs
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
    test-only)
        # Run tests without setup/cleanup (assumes services are already running)
        print_status "Running E2E tests without environment setup/cleanup..."
        print_status "Assuming services are already running from './build.sh docker-up'"
        
        # Quick health check
        print_status "Verifying service connectivity..."
        if ! curl -f http://localhost:8000/health >/dev/null 2>&1; then
            print_error "GridTelemetry service not responding at http://localhost:8000"
            print_status "Please run './build.sh docker-up' first to start services"
            exit 1
        fi
        
        # Run tests
        run_all_tests "$VERBOSE" "$PARALLEL"
        exit $?
        ;;
    lifecycle)
        # Setup environment unless skipped
        if [ "$NO_SETUP" = false ]; then
            if ! setup_environment; then
                exit 1
            fi
        fi
        
        # Run lifecycle tests (both gRPC and HTTP)
        run_test_suite "Sensor Lifecycle gRPC" "//e2e/tests:sensor_lifecycle_grpc_test" "$VERBOSE"
        run_test_suite "Sensor Lifecycle HTTP" "//e2e/tests:sensor_lifecycle_http_test" "$VERBOSE"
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