#!/bin/bash

# Extract service ports from docker-compose.yaml
# This script provides a single source of truth for service endpoints,
# eliminating the need for hardcoded port configurations in e2e tests

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TOOLS_BIN_DIR="$PROJECT_ROOT/tools/bin"
COMPOSE_FILE="${PROJECT_ROOT}/docker/docker-compose.yaml"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Helper functions
print_error() {
    echo -e "${RED}[ERROR]${NC} $1" >&2
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1" >&2
}

# Get the path to a tool (local first, then global)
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

    return 1
}

# Check dependencies
check_dependencies() {
    if ! command -v docker-compose >/dev/null 2>&1; then
        print_error "docker-compose not found. Please install Docker Compose."
        exit 1
    fi

    local jq_path
    if ! jq_path=$(get_tool_path "jq"); then
        print_error "jq not found. Please run: ./tools/install-tools.sh"
        exit 1
    fi

    # Export for use in the script
    export JQ_PATH="$jq_path"
}

# Validate docker-compose file exists
if [ ! -f "$COMPOSE_FILE" ]; then
    print_error "Docker Compose file not found: $COMPOSE_FILE"
    exit 1
fi

# Check dependencies
check_dependencies

# Change to docker directory for docker-compose context
cd "$(dirname "$COMPOSE_FILE")"

# Extract service ports and generate shell variables
# Suppress docker-compose warnings by redirecting stderr for config command only
COMPOSE_CONFIG=$(docker-compose config --format json 2>/dev/null)

if [ $? -ne 0 ]; then
    print_error "Failed to parse docker-compose configuration"
    exit 1
fi

# Extract GridTelemetry service ports
GRIDTELEMETRY_PORTS=$(echo "$COMPOSE_CONFIG" | "$JQ_PATH" -r '
.services."gridtelemetry-service".ports[]? |
select(.published != null) |
"\(.published):\(.target)"
' 2>/dev/null)

if [ -z "$GRIDTELEMETRY_PORTS" ]; then
    print_error "GridTelemetry service ports not found in docker-compose configuration"
    exit 1
fi

# Generate shell variables for E2E tests
HTTP_PORT=""
GRPC_PORT=""

while IFS= read -r port_mapping; do
    published_port=$(echo "$port_mapping" | cut -d':' -f1)
    target_port=$(echo "$port_mapping" | cut -d':' -f2)

    case "$target_port" in
        "8000")
            HTTP_PORT="$published_port"
            ;;
        "9000")
            GRPC_PORT="$published_port"
            ;;
    esac
done <<< "$GRIDTELEMETRY_PORTS"

# Validate we found the required ports
if [ -z "$HTTP_PORT" ]; then
    print_error "HTTP port (8000) not found in GridTelemetry service configuration"
    exit 1
fi

if [ -z "$GRPC_PORT" ]; then
    print_error "gRPC port (9000) not found in GridTelemetry service configuration"
    exit 1
fi

# Output shell variables (same format as old e2e-config)
echo "SERVICE_HTTP_URL=\"http://localhost:${HTTP_PORT}\""
echo "SERVICE_GRPC_URL=\"localhost:${GRPC_PORT}\""

# Extract additional service ports for completeness
POSTGRES_PORT=$(echo "$COMPOSE_CONFIG" | "$JQ_PATH" -r '
.services.postgres.ports[]? |
select(.target == 5432) | .published
' 2>/dev/null)

REDIS_PORT=$(echo "$COMPOSE_CONFIG" | "$JQ_PATH" -r '
.services.redis.ports[]? |
select(.target == 6379) | .published
' 2>/dev/null)

KAFKA_PORT=$(echo "$COMPOSE_CONFIG" | "$JQ_PATH" -r '
.services.kafka.ports[]? |
select(.target == 9092) | .published
' 2>/dev/null)

# Output additional service URLs if found
if [ -n "$POSTGRES_PORT" ]; then
    echo "POSTGRES_URL=\"localhost:${POSTGRES_PORT}\""
fi

if [ -n "$REDIS_PORT" ]; then
    echo "REDIS_URL=\"localhost:${REDIS_PORT}\""
fi

if [ -n "$KAFKA_PORT" ]; then
    echo "KAFKA_BROKERS=\"localhost:${KAFKA_PORT}\""
fi

# Generate health check URL
echo "HEALTH_URL=\"http://localhost:${HTTP_PORT}/health\""
