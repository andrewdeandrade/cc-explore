#!/bin/bash
set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"

echo "=== Kratos Framework Code Generation ==="
echo "Project root: $PROJECT_ROOT"

# Ensure kratos CLI is available
if ! command -v kratos &> /dev/null; then
    echo "Installing kratos CLI..."
    go install github.com/go-kratos/kratos/cmd/kratos/v2@latest
fi

cd "$PROJECT_ROOT"

echo "Generating Kratos service implementations..."

# Let Kratos generate its own server stub files
# These are framework-specific and Kratos owns this generation
kratos proto server api/v1/proto/service.proto --target-dir=internal/service

echo ""
echo "=== Kratos generation completed ==="
echo "Generated Kratos-specific server implementations in internal/service"
echo "Bazel will handle shared protobuf compilation separately"
echo ""
