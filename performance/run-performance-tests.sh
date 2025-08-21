#!/bin/bash

# GridTelemetry Performance Test Runner
# This script runs k6 performance tests with different scenarios and configurations

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[Performance]${NC} $1"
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
PERFORMANCE_DIR="$SCRIPT_DIR"
RESULTS_DIR="$PERFORMANCE_DIR/results"
K6_SCRIPT="$PERFORMANCE_DIR/k6-load-test.js"
CONFIG_FILE="$PERFORMANCE_DIR/performance-config.yaml"

# Ensure results directory exists
mkdir -p "$RESULTS_DIR"

# Default values
SCENARIO="load"
BASE_URL="http://localhost:8000"
OUTPUT_FORMAT="summary"
CLEANUP_DATA="true"

# Show help
show_help() {
    cat << EOF
GridTelemetry Performance Test Runner

USAGE:
    $0 [OPTIONS]

OPTIONS:
    --scenario SCENARIO     Test scenario (smoke|load|stress|spike|endurance) [default: load]
    --base-url URL         Base URL for testing [default: http://localhost:8000]
    --vus USERS            Number of virtual users [overrides scenario default]
    --duration DURATION    Test duration [overrides scenario default]
    --output FORMAT        Output format (summary|json|html|all) [default: summary]
    --no-cleanup          Don't cleanup test data after test
    --check-service       Check if service is running before test
    --quiet               Suppress verbose output
    -h, --help            Show this help message

SCENARIOS:
    smoke      Quick functionality check (10s, 2 VUs)
    load       Standard development test (1m, 10 VUs)
    stress     Find performance limits (3m, 50 VUs)
    spike      Test sudden load increases (2m, 100 VUs peak)
    endurance  Long stability test (10m, 20 VUs)

EXAMPLES:
    # Run quick smoke test
    $0 --scenario smoke

    # Run load test with custom parameters
    $0 --scenario load --vus 20 --duration 2m

    # Run stress test with full output
    $0 --scenario stress --output all

    # Test against remote service
    $0 --base-url https://api.gridtelemetry.com --scenario load

NOTES:
    - Ensure the GridTelemetry service is running before testing
    - Use 'docker-compose up' or './build.sh docker-up' to start services
    - Results are saved in performance/results/ directory
    - See performance-config.yaml for detailed configuration
EOF
}

# Check if service is running
check_service() {
    print_status "Checking if GridTelemetry service is running..."

    if curl -s -f "${BASE_URL}/health" > /dev/null; then
        print_success "Service is running at ${BASE_URL}"
        return 0
    else
        print_error "Service is not running at ${BASE_URL}"
        print_status "To start the service, run:"
        print_status "  ./build.sh docker-up"
        return 1
    fi
}

# Get k6 binary path
get_k6_path() {
    if [[ -x "$PROJECT_ROOT/tools/bin/k6" ]]; then
        echo "$PROJECT_ROOT/tools/bin/k6"
    elif command -v k6 &> /dev/null; then
        command -v k6
    else
        print_error "k6 not found. Install it with: ./tools/install-tools.sh"
        exit 1
    fi
}

# Load scenario configuration from YAML
get_scenario_config() {
    local scenario="$1"

    # Use yq to parse YAML if available, otherwise fall back to defaults
    if command -v yq &> /dev/null && [[ -f "$CONFIG_FILE" ]]; then
        local vus
        vus=$(yq eval ".scenarios.${scenario}.vus // 10" "$CONFIG_FILE")
        local duration
        duration=$(yq eval ".scenarios.${scenario}.duration // \"1m\"" "$CONFIG_FILE")
        echo "VUS=${vus} DURATION=${duration}"
    else
        # Fallback defaults
        case "$scenario" in
            smoke)
                echo "VUS=2 DURATION=10s"
                ;;
            load)
                echo "VUS=10 DURATION=1m"
                ;;
            stress)
                echo "VUS=50 DURATION=3m"
                ;;
            spike)
                echo "VUS=100 DURATION=2m"
                ;;
            endurance)
                echo "VUS=20 DURATION=10m"
                ;;
            *)
                echo "VUS=10 DURATION=1m"
                ;;
        esac
    fi
}

# Run the performance test
run_test() {
    local scenario="$1"
    local base_url="$2"
    local custom_vus="$3"
    local custom_duration="$4"
    local output_format="$5"
    local quiet="$6"

    print_status "Running $scenario performance test..."

    # Get k6 binary
    local k6_bin
    k6_bin=$(get_k6_path)

    # Get scenario configuration
    local scenario_config
    scenario_config=$(get_scenario_config "$scenario")
    eval "$scenario_config"

    # Override with custom values if provided
    if [[ -n "$custom_vus" ]]; then
        VUS="$custom_vus"
    fi

    if [[ -n "$custom_duration" ]]; then
        DURATION="$custom_duration"
    fi

    # Generate unique session ID
    local session_id
    session_id="perf_$(date +%Y%m%d_%H%M%S)_${scenario}"

    # Prepare output files
    local timestamp
    timestamp=$(date +%Y%m%d_%H%M%S)
    local result_prefix="$RESULTS_DIR/${timestamp}_${scenario}"

    # Environment variables for k6
    export BASE_URL="$base_url"
    export K6_VUS="$VUS"
    export K6_DURATION="$DURATION"
    export K6_SESSION="$session_id"

    # Additional k6 options
    local k6_options=""

    # Add output options based on format
    case "$output_format" in
        json)
            k6_options="--out json=${result_prefix}_results.json"
            ;;
        html)
            # HTML output requires k6 extension
            print_warning "HTML output requires k6-reporter extension"
            k6_options="--out json=${result_prefix}_results.json"
            ;;
        all)
            k6_options="--out json=${result_prefix}_results.json"
            ;;
        summary|*)
            # Default to summary output only
            k6_options=""
            ;;
    esac

    # Run the test
    print_status "Test configuration:"
    print_status "  Scenario: $scenario"
    print_status "  Virtual Users: $VUS"
    print_status "  Duration: $DURATION"
    print_status "  Base URL: $base_url"
    print_status "  Session: $session_id"
    print_status ""

    if [[ "$quiet" != "true" ]]; then
        "$k6_bin" run $k6_options "$K6_SCRIPT"
    else
        "$k6_bin" run $k6_options "$K6_SCRIPT" --quiet
    fi

    local exit_code=$?

    # Move performance results to results directory
    if [[ -f "performance-results.json" ]]; then
        mv "performance-results.json" "${result_prefix}_summary.json"
    fi

    # Generate final report
    if [[ $exit_code -eq 0 ]]; then
        print_success "Performance test completed successfully!"

        if [[ -f "${result_prefix}_summary.json" ]]; then
            print_status "Results saved to: ${result_prefix}_summary.json"

            # Show quick summary
            if command -v jq &> /dev/null; then
                print_status ""
                print_status "Quick Summary:"
                jq -r '
                    "  Total Requests: " + (.metrics.http_reqs.total | tostring) +
                    "\n  Success Rate: " + ((.metrics.success_requests / (.metrics.success_requests + .metrics.error_requests) * 100) | tostring | .[0:5]) + "%" +
                    "\n  Avg Response Time: " + (.metrics.http_req_duration.avg | tostring | .[0:6]) + "ms" +
                    "\n  95th Percentile: " + (.metrics.http_req_duration.p95 | tostring | .[0:6]) + "ms"
                ' "${result_prefix}_summary.json"
            fi
        fi
    else
        print_error "Performance test failed with exit code $exit_code"
        if [[ -f "${result_prefix}_summary.json" ]]; then
            print_status "Partial results saved to: ${result_prefix}_summary.json"
        fi
    fi

    return $exit_code
}

# Main execution
main() {
    local scenario="$SCENARIO"
    local base_url="$BASE_URL"
    local custom_vus=""
    local custom_duration=""
    local output_format="$OUTPUT_FORMAT"
    local check_service_flag="false"
    local quiet="false"

    # Parse arguments
    while [[ $# -gt 0 ]]; do
        case $1 in
            --scenario)
                scenario="$2"
                shift 2
                ;;
            --base-url)
                base_url="$2"
                shift 2
                ;;
            --vus)
                custom_vus="$2"
                shift 2
                ;;
            --duration)
                custom_duration="$2"
                shift 2
                ;;
            --output)
                output_format="$2"
                shift 2
                ;;
            --no-cleanup)
                CLEANUP_DATA="false"
                shift
                ;;
            --check-service)
                check_service_flag="true"
                shift
                ;;
            --quiet)
                quiet="true"
                shift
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

    # Validate scenario
    case "$scenario" in
        smoke|load|stress|spike|endurance)
            ;;
        *)
            print_error "Invalid scenario: $scenario"
            print_error "Valid scenarios: smoke, load, stress, spike, endurance"
            exit 1
            ;;
    esac

    # Check if k6 script exists
    if [[ ! -f "$K6_SCRIPT" ]]; then
        print_error "k6 script not found: $K6_SCRIPT"
        exit 1
    fi

    # Check service if requested
    if [[ "$check_service_flag" == "true" ]]; then
        if ! check_service; then
            exit 1
        fi
    fi

    # Run the test
    run_test "$scenario" "$base_url" "$custom_vus" "$custom_duration" "$output_format" "$quiet"
}

main "$@"
