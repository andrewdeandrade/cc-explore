#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TOOLS_BIN_DIR="$PROJECT_ROOT/tools/bin"

echo "=== Kratos Framework Code Generation ==="
echo "Project root: $PROJECT_ROOT"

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

# Ensure kratos CLI is available
kratos_path=""
if ! kratos_path=$(get_tool_path "kratos"); then
    echo "kratos CLI not found. Please run: ./tools/install-tools.sh"
    exit 1
fi

cd "$PROJECT_ROOT"

echo "Generating Kratos service implementations..."

# Let Kratos generate its own server stub files
# These are framework-specific and Kratos owns this generation
"$kratos_path" proto server api/v1/proto/service.proto --target-dir=internal/service

echo ""
echo "=== Kratos generation completed ==="
echo "Generated Kratos-specific server implementations in internal/service"
echo "Bazel will handle shared protobuf compilation separately"
echo ""
