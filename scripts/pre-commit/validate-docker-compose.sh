#!/bin/bash

# GridTelemetry Docker Compose Validation Pre-commit Hook
#
# This script validates Docker Compose configuration files to ensure they are
# syntactically correct and can be used to start services without errors.
#
# Features:
# - Validates docker-compose.yaml syntax
# - Checks for required environment files
# - Validates service configurations
# - Fast validation (no container startup)

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
TOOLS_BIN_DIR="$PROJECT_ROOT/tools/bin"
cd "$PROJECT_ROOT"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper functions for colored output
print_status() {
    echo -e "${BLUE}[Docker Compose]${NC} $1"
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

# Check if docker-compose is available
check_docker_compose() {
    if command -v docker-compose &> /dev/null; then
        echo "docker-compose"
        return 0
    elif command -v docker &> /dev/null && docker compose version &> /dev/null; then
        echo "docker compose"
        return 0
    else
        print_error "Neither docker-compose nor 'docker compose' is available"
        print_error "Please install Docker Compose to validate configurations"
        return 1
    fi
}

# Validate Docker Compose file syntax
validate_compose_syntax() {
    local compose_file="$1"
    local compose_cmd="$2"

    print_status "Validating syntax of $compose_file"

    # Check if file exists
    if [[ ! -f "$compose_file" ]]; then
        print_error "Docker Compose file not found: $compose_file"
        return 1
    fi

    # Use config command to validate syntax (doesn't start services)
    if ! $compose_cmd -f "$compose_file" config >/dev/null 2>&1; then
        print_error "Docker Compose syntax validation failed for $compose_file"
        print_error "Run this command to see detailed errors:"
        print_error "  $compose_cmd -f $compose_file config"
        return 1
    fi

    print_success "Syntax validation passed for $compose_file"
    return 0
}

# Check required environment files
check_env_files() {
    local compose_file="$1"

    print_status "Checking for required environment files referenced in $compose_file"

    # Extract env_file references from compose file
    local env_files
    env_files=$(grep -E '^\s*env_file:' "$compose_file" -A 10 2>/dev/null | grep -E '^\s*-' | sed 's/^\s*-\s*//' | sed 's/^"//' | sed 's/"$//' || true)

    if [[ -z "$env_files" ]]; then
        print_status "No env_file references found in $compose_file"
        return 0
    fi

    local missing_files=()
    while IFS= read -r env_file; do
        if [[ -n "$env_file" ]]; then
            local full_path
            if [[ "$env_file" == /* ]]; then
                full_path="$env_file"
            else
                full_path="$(dirname "$compose_file")/$env_file"
            fi

            if [[ ! -f "$full_path" ]]; then
                missing_files+=("$env_file")
            else
                print_status "  Found: $env_file"
            fi
        fi
    done <<< "$env_files"

    if [[ ${#missing_files[@]} -gt 0 ]]; then
        print_warning "Missing environment files referenced in $compose_file:"
        for file in "${missing_files[@]}"; do
            print_warning "  - $file"
        done
        print_warning "Services may fail to start without these files"
    fi

    return 0
}

# Validate service network configurations
validate_service_config() {
    local compose_file="$1"
    local compose_cmd="$2"

    print_status "Validating service configurations in $compose_file"

    # Get the parsed configuration to check for issues
    local config_output
    if ! config_output=$($compose_cmd -f "$compose_file" config 2>&1); then
        print_error "Configuration parsing failed:"
        echo "$config_output"
        return 1
    fi

    # Check for common configuration issues
    local warnings=()

    # Check for services without build or image
    if echo "$config_output" | grep -q "services:" 2>/dev/null; then
        local services yq_path
        if yq_path=$(get_tool_path "yq"); then
            services=$(echo "$config_output" | "$yq_path" eval '.services | keys | .[]' - 2>/dev/null || true)

            while IFS= read -r service; do
                if [[ -n "$service" && "$service" != "null" ]]; then
                    local has_image has_build
                    has_image=$(echo "$config_output" | "$yq_path" eval ".services.\"$service\".image" - 2>/dev/null || echo "null")
                    has_build=$(echo "$config_output" | "$yq_path" eval ".services.\"$service\".build" - 2>/dev/null || echo "null")

                    if [[ "$has_image" == "null" && "$has_build" == "null" ]]; then
                        warnings+=("Service '$service' has neither 'image' nor 'build' specified")
                    fi
                fi
            done <<< "$services"
        fi
    fi

    # Report warnings
    if [[ ${#warnings[@]} -gt 0 ]]; then
        print_warning "Configuration warnings for $compose_file:"
        for warning in "${warnings[@]}"; do
            print_warning "  - $warning"
        done
    fi

    print_success "Service configuration validation passed for $compose_file"
    return 0
}

# Main validation function
validate_compose_file() {
    local compose_file="$1"
    local compose_cmd="$2"

    print_status "Validating Docker Compose file: $compose_file"

    # Validate syntax
    if ! validate_compose_syntax "$compose_file" "$compose_cmd"; then
        return 1
    fi

    # Check environment files
    check_env_files "$compose_file"

    # Validate service configurations
    if ! validate_service_config "$compose_file" "$compose_cmd"; then
        return 1
    fi

    return 0
}

# Main execution
main() {
    print_status "Validating Docker Compose configurations..."

    # Check if docker-compose is available
    local compose_cmd
    compose_cmd=$(check_docker_compose) || exit 1

    # Find all Docker Compose files
    local compose_files=()

    # Look for common Docker Compose file names
    local common_files=(
        "docker-compose.yaml"
        "docker-compose.yml"
        "docker/docker-compose.yaml"
        "docker/docker-compose.yml"
    )

    for file in "${common_files[@]}"; do
        if [[ -f "$file" ]]; then
            compose_files+=("$file")
        fi
    done

    # Also find any docker-compose files that might have been changed
    while IFS= read -r -d '' file; do
        compose_files+=("$file")
    done < <(find . -name "docker-compose*.y*ml" -type f -not -path "./bazel-*" -print0 2>/dev/null || true)

    # Remove duplicates
    local unique_files=($(printf '%s\n' "${compose_files[@]}" | sort -u))

    if [[ ${#unique_files[@]} -eq 0 ]]; then
        print_status "No Docker Compose files found to validate"
        return 0
    fi

    print_status "Found ${#unique_files[@]} Docker Compose file(s) to validate"

    local validation_failed=0

    # Validate each file
    for file in "${unique_files[@]}"; do
        if ! validate_compose_file "$file" "$compose_cmd"; then
            validation_failed=1
        fi
        echo  # Add spacing between files
    done

    if [[ $validation_failed -eq 0 ]]; then
        print_success "All Docker Compose files validated successfully"
        return 0
    else
        print_error "Docker Compose validation failed"
        print_error "Please fix the issues above before committing"
        return 1
    fi
}

# Run main function
main "$@"
