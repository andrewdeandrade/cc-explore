#!/bin/bash

# golangci-lint wrapper script for Bazel
# This script ensures golangci-lint is available and runs it with proper configuration

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
cd "$PROJECT_ROOT"

# Ensure golangci-lint is available
GOLANGCI_LINT=""
if command -v golangci-lint &> /dev/null; then
    GOLANGCI_LINT="golangci-lint"
elif [[ -x "$(go env GOPATH)/bin/golangci-lint" ]]; then
    GOLANGCI_LINT="$(go env GOPATH)/bin/golangci-lint"
else
    echo "Installing golangci-lint..."
    curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b "$(go env GOPATH)/bin" latest
    GOLANGCI_LINT="$(go env GOPATH)/bin/golangci-lint"
fi

echo "Running golangci-lint..."
exec "$GOLANGCI_LINT" run ./...
