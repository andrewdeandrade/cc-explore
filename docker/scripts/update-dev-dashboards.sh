#!/bin/bash

# Dashboard Management Script for GridTelemetry Development Environment
# Updates Grafana dashboards in the running Docker development environment

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
DOCKER_COMPOSE_FILE="$PROJECT_ROOT/docker/docker-compose.yaml"
SERVICE_DASHBOARDS_DIR="$PROJECT_ROOT/internal/services/gridtelemetry/dashboards"
GRAFANA_DASHBOARDS_DIR="$PROJECT_ROOT/docker/grafana/dashboards"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[DASHBOARD-MGR]${NC} $1"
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

# Function to check if Grafana is running
check_grafana_running() {
    if ! docker-compose -f "$DOCKER_COMPOSE_FILE" ps grafana | grep -q "Up"; then
        print_error "Grafana container is not running"
        print_status "Please start the development environment first:"
        print_status "  ./build.sh docker-up"
        exit 1
    fi
}

# Function to validate JSON dashboard files
validate_dashboard_json() {
    local file="$1"
    local filename="$(basename "$file")"
    
    print_status "Validating $filename..."
    
    if ! jq empty "$file" 2>/dev/null; then
        print_error "Invalid JSON in $filename"
        return 1
    fi
    
    # Check for required Grafana dashboard fields
    if ! jq -e '.title and .panels' "$file" >/dev/null 2>&1; then
        print_error "Missing required fields (title, panels) in $filename"
        return 1
    fi
    
    print_success "$filename is valid"
    return 0
}

# Function to copy dashboards from service directory to Grafana directory
sync_dashboards_to_grafana() {
    print_status "Syncing dashboards from service directory to Grafana..."
    
    # Ensure Grafana dashboards directory exists
    mkdir -p "$GRAFANA_DASHBOARDS_DIR"
    
    # Copy all dashboard files from service directory
    for dashboard in "$SERVICE_DASHBOARDS_DIR"/*.json; do
        if [ -f "$dashboard" ]; then
            local filename="$(basename "$dashboard")"
            local target="$GRAFANA_DASHBOARDS_DIR/gridtelemetry-$filename"
            
            # Validate before copying
            if validate_dashboard_json "$dashboard"; then
                cp "$dashboard" "$target"
                print_success "Synced $filename -> gridtelemetry-$filename"
            else
                print_error "Skipping $filename due to validation errors"
                return 1
            fi
        fi
    done
    
    print_success "Dashboard sync completed"
}

# Function to reload Grafana configuration
reload_grafana_config() {
    print_status "Reloading Grafana configuration..."
    
    # Grafana automatically picks up new dashboard files, but we can restart the container
    # to ensure everything is loaded properly
    if docker-compose -f "$DOCKER_COMPOSE_FILE" restart grafana; then
        print_success "Grafana configuration reloaded"
        
        # Wait for Grafana to be ready
        print_status "Waiting for Grafana to be ready..."
        sleep 5
        
        # Check if Grafana is accessible
        if curl -s http://localhost:3000/api/health >/dev/null 2>&1; then
            print_success "Grafana is ready at http://localhost:3000"
        else
            print_warning "Grafana may still be starting up. Please check http://localhost:3000"
        fi
    else
        print_error "Failed to reload Grafana configuration"
        return 1
    fi
}

# Function to list available dashboards
list_dashboards() {
    print_status "Available GridTelemetry dashboards:"
    echo ""
    
    local count=0
    for dashboard in "$SERVICE_DASHBOARDS_DIR"/*.json; do
        if [ -f "$dashboard" ]; then
            local filename="$(basename "$dashboard" .json)"
            local title="$(jq -r '.title' "$dashboard" 2>/dev/null || echo 'Unknown Title')"
            echo "  📊 $filename: $title"
            ((count++))
        fi
    done
    
    if [ $count -eq 0 ]; then
        print_warning "No dashboard files found in $SERVICE_DASHBOARDS_DIR"
    else
        echo ""
        print_success "Found $count dashboard(s)"
    fi
}

# Main script logic
main() {
    case "${1:-update}" in
        "update"|"")
            print_status "Updating GridTelemetry development dashboards..."
            check_grafana_running
            sync_dashboards_to_grafana
            reload_grafana_config
            print_success "Dashboard update completed!"
            print_status "View dashboards at: http://localhost:3000"
            ;;
        "list")
            list_dashboards
            ;;
        "validate")
            print_status "Validating all dashboard files..."
            local valid=true
            for dashboard in "$SERVICE_DASHBOARDS_DIR"/*.json; do
                if [ -f "$dashboard" ]; then
                    if ! validate_dashboard_json "$dashboard"; then
                        valid=false
                    fi
                fi
            done
            
            if [ "$valid" = true ]; then
                print_success "All dashboard files are valid"
            else
                print_error "Some dashboard files failed validation"
                exit 1
            fi
            ;;
        "help")
            echo "GridTelemetry Dashboard Management Script"
            echo ""
            echo "Usage: $0 [command]"
            echo ""
            echo "Commands:"
            echo "  update    Update dashboards in development Grafana (default)"
            echo "  list      List available dashboards"
            echo "  validate  Validate dashboard JSON files"
            echo "  help      Show this help message"
            echo ""
            echo "Examples:"
            echo "  $0                    # Update development dashboards"
            echo "  $0 update            # Update development dashboards"
            echo "  $0 list              # List available dashboards"
            echo "  $0 validate          # Validate all dashboard files"
            echo ""
            echo "Prerequisites:"
            echo "  - Development environment must be running (./build.sh docker-up)"
            echo "  - jq must be installed for JSON validation"
            ;;
        *)
            print_error "Unknown command: $1"
            print_status "Run '$0 help' for usage information"
            exit 1
            ;;
    esac
}

# Check dependencies
if ! command -v jq >/dev/null 2>&1; then
    print_error "jq is required but not installed. Please install jq first."
    print_status "On macOS: brew install jq"
    print_status "On Ubuntu/Debian: sudo apt-get install jq"
    exit 1
fi

# Run main function with all arguments
main "$@"