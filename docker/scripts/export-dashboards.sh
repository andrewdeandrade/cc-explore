#!/bin/bash

# Dashboard Export Script for GridTelemetry
# Exports dashboards from running Grafana instance to service directory

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SERVICE_DASHBOARDS_DIR="$PROJECT_ROOT/internal/services/gridtelemetry/dashboards"
GRAFANA_URL="${GRAFANA_URL:-http://localhost:3000}"
GRAFANA_USER="${GRAFANA_USER:-admin}"
GRAFANA_PASS="${GRAFANA_PASS:-admin}"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[EXPORT]${NC} $1"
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

# Function to check if Grafana is accessible
check_grafana_accessible() {
    print_status "Checking Grafana accessibility at $GRAFANA_URL..."
    
    if ! curl -s -f "$GRAFANA_URL/api/health" >/dev/null; then
        print_error "Grafana is not accessible at $GRAFANA_URL"
        print_status "Please ensure:"
        print_status "  1. Grafana is running (./build.sh docker-up)"
        print_status "  2. Grafana URL is correct: $GRAFANA_URL"
        exit 1
    fi
    
    print_success "Grafana is accessible"
}

# Function to get dashboard list from Grafana
get_dashboard_list() {
    local dashboards_json
    
    print_status "Fetching dashboard list from Grafana..."
    
    dashboards_json=$(curl -s -u "$GRAFANA_USER:$GRAFANA_PASS" \
        "$GRAFANA_URL/api/search?type=dash-db&tag=gridtelemetry" || \
        curl -s -u "$GRAFANA_USER:$GRAFANA_PASS" \
        "$GRAFANA_URL/api/search?type=dash-db" | \
        jq '[.[] | select(.title | contains("GridTelemetry") or contains("gridtelemetry"))]')
    
    if [ -z "$dashboards_json" ] || [ "$dashboards_json" = "null" ]; then
        print_warning "No GridTelemetry dashboards found in Grafana"
        return 1
    fi
    
    echo "$dashboards_json"
}

# Function to export a single dashboard
export_dashboard() {
    local uid="$1"
    local title="$2"
    local suggested_filename="$3"
    
    print_status "Exporting dashboard: $title (UID: $uid)"
    
    # Get dashboard JSON from Grafana
    local dashboard_json
    dashboard_json=$(curl -s -u "$GRAFANA_USER:$GRAFANA_PASS" \
        "$GRAFANA_URL/api/dashboards/uid/$uid")
    
    if [ -z "$dashboard_json" ] || [ "$dashboard_json" = "null" ]; then
        print_error "Failed to export dashboard $title"
        return 1
    fi
    
    # Extract dashboard definition (remove meta fields)
    local dashboard_def
    dashboard_def=$(echo "$dashboard_json" | jq '.dashboard | del(.id, .version)')
    
    if [ -z "$dashboard_def" ] || [ "$dashboard_def" = "null" ]; then
        print_error "Invalid dashboard JSON for $title"
        return 1
    fi
    
    # Determine output filename
    local filename
    if [ -n "$suggested_filename" ]; then
        filename="$suggested_filename"
    else
        # Generate filename from title
        filename=$(echo "$title" | tr '[:upper:]' '[:lower:]' | sed 's/[^a-z0-9]/-/g' | sed 's/--*/-/g' | sed 's/^-\|-$//g')
        filename="${filename}.json"
    fi
    
    # Ensure service dashboards directory exists
    mkdir -p "$SERVICE_DASHBOARDS_DIR"
    
    # Write dashboard to file
    local output_file="$SERVICE_DASHBOARDS_DIR/$filename"
    echo "$dashboard_def" | jq '.' > "$output_file"
    
    print_success "Exported $title -> $filename"
}

# Function to export all GridTelemetry dashboards
export_all_dashboards() {
    local dashboards_json
    dashboards_json=$(get_dashboard_list)
    
    if [ $? -ne 0 ]; then
        return 1
    fi
    
    local count
    count=$(echo "$dashboards_json" | jq length)
    
    if [ "$count" -eq 0 ]; then
        print_warning "No dashboards to export"
        return 0
    fi
    
    print_status "Found $count dashboard(s) to export"
    
    # Export each dashboard
    local i=0
    while [ $i -lt "$count" ]; do
        local uid title slug
        uid=$(echo "$dashboards_json" | jq -r ".[$i].uid")
        title=$(echo "$dashboards_json" | jq -r ".[$i].title")
        slug=$(echo "$dashboards_json" | jq -r ".[$i].uri" | sed 's/^db\///')
        
        # Determine appropriate filename based on title
        local filename=""
        case "$title" in
            *"Overview"*)
                filename="overview.json"
                ;;
            *"Comprehensive"*)
                filename="comprehensive.json"
                ;;
            *"Kafka"*)
                filename="kafka-producer.json"
                ;;
            *)
                filename="${slug}.json"
                ;;
        esac
        
        export_dashboard "$uid" "$title" "$filename"
        
        ((i++))
    done
    
    print_success "Exported $count dashboard(s) to $SERVICE_DASHBOARDS_DIR"
}

# Function to list dashboards available for export
list_exportable_dashboards() {
    local dashboards_json
    dashboards_json=$(get_dashboard_list)
    
    if [ $? -ne 0 ]; then
        return 1
    fi
    
    local count
    count=$(echo "$dashboards_json" | jq length)
    
    print_status "Dashboards available for export:"
    echo ""
    
    if [ "$count" -eq 0 ]; then
        print_warning "No GridTelemetry dashboards found in Grafana"
        return 0
    fi
    
    local i=0
    while [ $i -lt "$count" ]; do
        local uid title
        uid=$(echo "$dashboards_json" | jq -r ".[$i].uid")
        title=$(echo "$dashboards_json" | jq -r ".[$i].title")
        
        echo "  📊 $title (UID: $uid)"
        
        ((i++))
    done
    
    echo ""
    print_success "Found $count dashboard(s)"
}

# Main script logic
main() {
    case "${1:-export}" in
        "export"|"")
            print_status "Exporting GridTelemetry dashboards from Grafana..."
            check_grafana_accessible
            export_all_dashboards
            print_success "Dashboard export completed!"
            print_status "Dashboards saved to: $SERVICE_DASHBOARDS_DIR"
            ;;
        "list")
            check_grafana_accessible
            list_exportable_dashboards
            ;;
        "help")
            echo "GridTelemetry Dashboard Export Script"
            echo ""
            echo "Usage: $0 [command]"
            echo ""
            echo "Commands:"
            echo "  export    Export all GridTelemetry dashboards from Grafana (default)"
            echo "  list      List dashboards available for export"
            echo "  help      Show this help message"
            echo ""
            echo "Environment Variables:"
            echo "  GRAFANA_URL   Grafana URL (default: http://localhost:3000)"
            echo "  GRAFANA_USER  Grafana username (default: admin)"
            echo "  GRAFANA_PASS  Grafana password (default: admin)"
            echo ""
            echo "Examples:"
            echo "  $0                           # Export all dashboards"
            echo "  $0 export                    # Export all dashboards"
            echo "  $0 list                      # List available dashboards"
            echo "  GRAFANA_PASS=mypass $0       # Export with custom password"
            echo ""
            echo "Prerequisites:"
            echo "  - Grafana must be running and accessible"
            echo "  - jq and curl must be installed"
            echo "  - Valid Grafana credentials"
            ;;
        *)
            print_error "Unknown command: $1"
            print_status "Run '$0 help' for usage information"
            exit 1
            ;;
    esac
}

# Check dependencies
for cmd in jq curl; do
    if ! command -v $cmd >/dev/null 2>&1; then
        print_error "$cmd is required but not installed"
        print_status "Please install required dependencies first"
        exit 1
    fi
done

# Run main function with all arguments
main "$@"