#!/bin/bash

# Tool Availability Check and Auto-Install Script
# This script checks if all required tools are available and installs them if missing
# Called automatically by build.sh to ensure tools are available before use

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOLS_BIN_DIR="$SCRIPT_DIR/bin"

# Colors for output
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[Tools]${NC} $1"
}

print_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# Check if a tool exists in our local tools/bin directory or globally
tool_exists() {
    local tool_name="$1"

    # First check local tools/bin directory
    if [[ -x "$TOOLS_BIN_DIR/$tool_name" ]]; then
        return 0
    fi

    # Then check if it's available globally
    if command -v "$tool_name" &> /dev/null; then
        return 0
    fi

    return 1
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

# Check all required tools
check_tools() {
    local missing_tools=()

    # Go-based tools
    local go_tools=("golangci-lint" "gosec" "gocovsh" "go-carpet" "buildifier" "kratos")

    for tool in "${go_tools[@]}"; do
        if ! tool_exists "$tool"; then
            missing_tools+=("$tool")
        fi
    done

    # Non-Go tools (optional - warn if missing)
    local optional_tools=("gitleaks" "shellcheck" "genhtml" "jq" "yq" "pre-commit")
    local missing_optional=()

    for tool in "${optional_tools[@]}"; do
        if ! tool_exists "$tool"; then
            missing_optional+=("$tool")
        fi
    done

    # Install missing Go tools automatically
    if [[ ${#missing_tools[@]} -gt 0 ]]; then
        print_status "Missing required tools: ${missing_tools[*]}"
        print_status "Installing missing tools..."
        "$SCRIPT_DIR/install-tools.sh"
    fi

    # Warn about missing optional tools
    if [[ ${#missing_optional[@]} -gt 0 ]]; then
        print_warning "Optional tools not found: ${missing_optional[*]}"
        print_warning "Run './tools/install-tools.sh' to install all tools"
    fi
}

# Export tool paths for use by build scripts
export_tool_paths() {
    local tools=("golangci-lint" "gosec" "gocovsh" "go-carpet" "buildifier" "kratos" "gitleaks" "shellcheck" "genhtml" "jq" "yq" "pre-commit")

    for tool in "${tools[@]}"; do
        if tool_path=$(get_tool_path "$tool"); then
            # Export for use by calling scripts
            export "$(echo "$tool" | tr '[:lower:]-' '[:upper:]_')_PATH=$tool_path"
        fi
    done
}

# Main execution
main() {
    if [[ "${1:-}" == "--check-only" ]]; then
        # Just check tools, don't install
        local go_tools=("golangci-lint" "gosec" "gocovsh" "go-carpet" "buildifier" "kratos")
        for tool in "${go_tools[@]}"; do
            if tool_exists "$tool"; then
                echo "✓ $tool"
            else
                echo "✗ $tool"
            fi
        done
    else
        # Check and install if needed
        check_tools
        export_tool_paths
    fi
}

main "$@"
