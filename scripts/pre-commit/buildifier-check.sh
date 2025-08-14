#!/bin/bash

# GridTelemetry Buildifier Pre-commit Hook
#
# This script runs buildifier to format and lint Bazel BUILD files.
# It integrates with the pre-commit framework and supports both formatting and linting modes.
#
# Usage:
#   ./buildifier-check.sh [--mode=check|fix] [--lint=warn|error|off]
#
# Examples:
#   ./buildifier-check.sh --mode=fix                    # Auto-format BUILD files
#   ./buildifier-check.sh --mode=check --lint=warn     # Check formatting and lint

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
cd "$PROJECT_ROOT"

# Default arguments
MODE="check"
LINT_MODE="warn"
SPECIFIC_FILES=()

# Parse arguments
for arg in "$@"; do
    case $arg in
        --mode=*)
            MODE="${arg#*=}"
            ;;
        --lint=*)
            LINT_MODE="${arg#*=}"
            ;;
        --*)
            echo "Unknown argument: $arg"
            echo "Usage: $0 [--mode=check|fix] [--lint=warn|error|off] [files...]"
            exit 1
            ;;
        *)
            # File argument - add to specific files list
            if [[ -f "$arg" ]]; then
                SPECIFIC_FILES+=("$arg")
            fi
            ;;
    esac
done

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper function to print colored output
print_status() {
    echo -e "${BLUE}[Buildifier]${NC} $1"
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

# Get buildifier path (local tools first, then global)
get_buildifier_path() {
    # Check local tools/bin directory first
    if [[ -x "tools/bin/buildifier" ]]; then
        echo "tools/bin/buildifier"
        return 0
    fi

    # Check if it's available globally
    if command -v buildifier &> /dev/null; then
        echo "buildifier"
        return 0
    fi

    print_error "buildifier not found. Please install it:"
    print_error "  - Run: ./tools/install-tools.sh"
    print_error "  - Or install globally: go install github.com/bazelbuild/buildtools/buildifier@latest"
    return 1
}

# Main execution
main() {
    print_status "Running buildifier in $MODE mode with lint=$LINT_MODE"

    # Get buildifier path
    local buildifier_path
    buildifier_path=$(get_buildifier_path) || exit 1

    # Use specific files if provided, otherwise find all BUILD files
    local files=()
    if [[ ${#SPECIFIC_FILES[@]} -gt 0 ]]; then
        # Filter specific files to only include BUILD/bzl files
        for file in "${SPECIFIC_FILES[@]}"; do
            if [[ "$file" =~ (BUILD|BUILD\.bazel|WORKSPACE|WORKSPACE\.bazel|.*\.bzl)$ ]]; then
                files+=("$file")
            fi
        done
    else
        # Find all BUILD files, WORKSPACE files, and .bzl files
        while IFS= read -r -d '' file; do
            files+=("$file")
        done < <(find . \
            -name "BUILD" -o \
            -name "BUILD.bazel" -o \
            -name "WORKSPACE" -o \
            -name "WORKSPACE.bazel" -o \
            -name "*.bzl" \
            -type f \
            -not -path "./bazel-*" \
            -print0)
    fi

    if [[ ${#files[@]} -eq 0 ]]; then
        print_warning "No BUILD files found to process"
        return 0
    fi

    print_status "Found ${#files[@]} BUILD/bzl files to process"

    # Build buildifier command
    local cmd=("$buildifier_path")

    # Add mode argument
    if [[ "$MODE" == "fix" ]]; then
        cmd+=("-mode=fix")
        print_status "Auto-formatting files..."
    elif [[ "$MODE" == "check" ]]; then
        cmd+=("-mode=diff")
        print_status "Checking formatting..."
    else
        print_error "Invalid mode: $MODE. Use 'check' or 'fix'"
        return 1
    fi

    # Add lint argument
    if [[ "$LINT_MODE" != "off" ]]; then
        cmd+=("-lint=$LINT_MODE")
    fi

    # Add files to command
    cmd+=("${files[@]}")

    # Execute buildifier
    local exit_code=0
    if ! "${cmd[@]}"; then
        exit_code=$?

        if [[ "$MODE" == "check" && $exit_code -eq 4 ]]; then
            print_error "BUILD files need formatting. Run: ./build.sh format"
            print_error "Or use buildifier directly: buildifier -mode=fix \$(find . -name 'BUILD*' -o -name '*.bzl' | grep -v bazel-)"
        elif [[ "$MODE" == "check" && $exit_code -eq 3 ]]; then
            print_error "BUILD files have linting issues that need to be fixed manually"
        elif [[ $exit_code -ne 0 ]]; then
            print_error "buildifier failed with exit code $exit_code"
        fi

        return $exit_code
    fi

    if [[ "$MODE" == "fix" ]]; then
        print_success "BUILD files formatted successfully"
    else
        print_success "All BUILD files are properly formatted and linted"
    fi

    return 0
}

# Run main function
main "$@"
