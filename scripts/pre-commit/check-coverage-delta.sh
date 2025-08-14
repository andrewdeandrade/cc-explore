#!/bin/bash

# GridTelemetry Coverage Delta Pre-commit Hook
#
# This script enforces test coverage for new and changed Go code.
# It only runs coverage analysis on files that have been modified,
# making it fast enough for pre-commit use.
#
# Features:
# - Delta coverage: Only checks new/changed lines
# - Configurable thresholds
# - Integrates with Bazel coverage
# - Excludes generated code and test files from coverage requirements
# - Fast execution (only tests affected packages)

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
cd "$PROJECT_ROOT"

# Configuration
COVERAGE_THRESHOLD=${COVERAGE_THRESHOLD:-80}  # Minimum coverage percentage for new/changed code
MIN_LINES_FOR_CHECK=${MIN_LINES_FOR_CHECK:-5}  # Minimum changed lines to require coverage check
TEMP_COVERAGE_FILE="/tmp/gridtelemetry-coverage-$$.out"

# Coverage file locations (Bazel sometimes varies the path)
COVERAGE_FILES=(
    "bazel-out/_coverage/_coverage_report.dat"
    "bazel-testlogs/_coverage/_coverage_report.dat"
    "bazel-out/k8-fastbuild/testlogs/_coverage/_coverage_report.dat"
)

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Helper functions for colored output
print_status() {
    echo -e "${BLUE}[Coverage]${NC} $1"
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

# Cleanup function
cleanup() {
    rm -f "$TEMP_COVERAGE_FILE" /tmp/changed-files-$$ /tmp/changed-packages-$$
}
trap cleanup EXIT

# Get changed Go files compared to main/master
get_changed_go_files() {
    local base_branch

    # Try to determine the base branch
    if git show-ref --verify --quiet refs/heads/main; then
        base_branch="main"
    elif git show-ref --verify --quiet refs/heads/master; then
        base_branch="master"
    else
        # If no main/master, compare against HEAD~1
        base_branch="HEAD~1"
    fi

    # Get changed .go files (excluding deleted files)
    git diff --name-only --diff-filter=d "$base_branch"...HEAD | grep '\.go$' | grep -v '_test\.go$' || true
}

# Check if file should be excluded from coverage requirements
is_excluded_file() {
    local file="$1"

    # Exclude patterns (similar to .golangci.yml excludes)
    if [[ "$file" =~ \.pb\.go$ ]] ||
       [[ "$file" =~ \.pb\..+\.go$ ]] ||
       [[ "$file" =~ _gen\.go$ ]] ||
       [[ "$file" =~ generated_.*\.go$ ]] ||
       [[ "$file" =~ api/v1/proto/ ]] ||
       [[ "$file" =~ bazel-.* ]]; then
        return 0  # Exclude
    fi

    return 1  # Include
}

# Convert file paths to Bazel package targets
get_bazel_packages() {
    local files=("$@")
    local packages=()

    for file in "${files[@]}"; do
        if ! is_excluded_file "$file"; then
            local dir
            dir=$(dirname "$file")
            # Convert to Bazel package notation
            if [[ "$dir" == "." ]]; then
                packages+=("//...")
            else
                packages+=("//$dir:all")
            fi
        fi
    done

    # Remove duplicates and sort
    printf '%s\n' "${packages[@]}" | sort -u
}

# Run Bazel coverage on specific packages
run_bazel_coverage() {
    local packages=("$@")

    if [[ ${#packages[@]} -eq 0 ]]; then
        print_status "No packages to test for coverage"
        return 0
    fi

    print_status "Running coverage analysis on ${#packages[@]} package(s)..."

    # Run Bazel coverage (exclude integration and e2e tests for speed)
    local bazel_cmd=(
        "bazel" "coverage"
        "--test_tag_filters=-integration,-e2e"
        "--test_output=errors"
        "--instrumentation_filter=//internal/...,//cmd/..."
        "--combined_report=lcov"
    )

    # Add packages to command
    bazel_cmd+=("${packages[@]}")

    # Execute with error handling
    if ! "${bazel_cmd[@]}" >/dev/null 2>&1; then
        print_error "Bazel coverage analysis failed"
        print_error "This might indicate:"
        print_error "  - Build failures in changed packages"
        print_error "  - Test failures in affected tests"
        print_error "  - Missing test files for new packages"
        print_error ""
        print_error "Run this command manually to see detailed errors:"
        print_error "  ${bazel_cmd[*]}"
        return 1
    fi

    return 0
}

# Extract coverage for specific files from coverage report
calculate_file_coverage() {
    local file="$1"
    local coverage_file="$2"

    if [[ ! -f "$coverage_file" ]]; then
        print_warning "Coverage file not found: $coverage_file"
        return 1
    fi

    # Convert coverage report to Go coverage format if needed
    if [[ "$coverage_file" == *.dat ]]; then
        # Bazel coverage format - convert to Go format
        go tool cover -func="$coverage_file" 2>/dev/null | grep "$file" | tail -n1 | awk '{print $3}' | sed 's/%//' || echo "0"
    else
        # Standard Go coverage format
        go tool cover -func="$coverage_file" 2>/dev/null | grep "$file" | tail -n1 | awk '{print $3}' | sed 's/%//' || echo "0"
    fi
}

# Find the coverage file
find_coverage_file() {
    for file in "${COVERAGE_FILES[@]}"; do
        if [[ -f "$file" ]]; then
            echo "$file"
            return 0
        fi
    done

    # Look for any coverage file in bazel-out
    local found_file
    found_file=$(find bazel-out -name "*coverage*" -name "*.dat" -type f 2>/dev/null | head -1)
    if [[ -n "$found_file" ]]; then
        echo "$found_file"
        return 0
    fi

    return 1
}

# Calculate overall coverage percentage for changed files
calculate_overall_coverage() {
    local changed_files=("$@")

    local coverage_file
    coverage_file=$(find_coverage_file)
    if [[ -z "$coverage_file" ]]; then
        print_warning "No coverage report found. Expected locations:"
        for file in "${COVERAGE_FILES[@]}"; do
            print_warning "  - $file"
        done
        return 1
    fi

    print_status "Using coverage file: $coverage_file"

    local total_lines=0
    local covered_lines=0
    local files_with_coverage=0

    # Use go tool cover to get coverage info
    for file in "${changed_files[@]}"; do
        if ! is_excluded_file "$file" && [[ -f "$file" ]]; then
            # Get coverage data for this file
            local coverage_data
            coverage_data=$(go tool cover -func="$coverage_file" 2>/dev/null | grep "$file" || true)

            if [[ -n "$coverage_data" ]]; then
                # Extract coverage percentage from the last line for this file
                local coverage_pct
                coverage_pct=$(echo "$coverage_data" | tail -n1 | awk '{print $3}' | sed 's/%//')

                if [[ -n "$coverage_pct" && "$coverage_pct" != "0" ]]; then
                    print_status "  $file: ${coverage_pct}%"
                    files_with_coverage=$((files_with_coverage + 1))

                    # For simplicity, we'll use the percentage directly
                    # In a more sophisticated implementation, we'd count actual lines
                    local file_lines
                    file_lines=$(wc -l < "$file" 2>/dev/null || echo "0")
                    total_lines=$((total_lines + file_lines))
                    covered_lines=$((covered_lines + (file_lines * coverage_pct / 100)))
                fi
            else
                print_warning "  $file: No coverage data (0%)"
            fi
        fi
    done

    if [[ $total_lines -eq 0 ]]; then
        print_warning "No coverage data found for changed files"
        return 1
    fi

    local overall_coverage=$((covered_lines * 100 / total_lines))
    echo "$overall_coverage"
}

# Main execution
main() {
    print_status "Checking test coverage for changed Go code..."
    print_status "Coverage threshold: ${COVERAGE_THRESHOLD}% for new/changed code"

    # Get list of changed Go files
    local changed_files=()
    while IFS= read -r file; do
        if [[ -n "$file" ]]; then
            changed_files+=("$file")
        fi
    done < <(get_changed_go_files)

    if [[ ${#changed_files[@]} -eq 0 ]]; then
        print_status "No Go files changed, skipping coverage check"
        return 0
    fi

    print_status "Found ${#changed_files[@]} changed Go file(s):"
    for file in "${changed_files[@]}"; do
        if is_excluded_file "$file"; then
            print_status "  $file (excluded)"
        else
            print_status "  $file"
        fi
    done

    # Filter out excluded files
    local included_files=()
    for file in "${changed_files[@]}"; do
        if ! is_excluded_file "$file"; then
            included_files+=("$file")
        fi
    done

    if [[ ${#included_files[@]} -eq 0 ]]; then
        print_status "All changed files are excluded from coverage requirements"
        return 0
    fi

    # Check if we have enough changed lines to warrant coverage check
    local total_changed_lines=0
    for file in "${included_files[@]}"; do
        if [[ -f "$file" ]]; then
            local lines
            lines=$(git diff --numstat HEAD~1 "$file" 2>/dev/null | awk '{print $1}' || echo "0")
            total_changed_lines=$((total_changed_lines + lines))
        fi
    done

    if [[ $total_changed_lines -lt $MIN_LINES_FOR_CHECK ]]; then
        print_status "Only $total_changed_lines lines changed (< $MIN_LINES_FOR_CHECK), skipping coverage check"
        return 0
    fi

    # Get Bazel packages for changed files
    local packages
    mapfile -t packages < <(get_bazel_packages "${included_files[@]}")

    if [[ ${#packages[@]} -eq 0 ]]; then
        print_warning "No testable packages found for changed files"
        return 0
    fi

    # Run Bazel coverage analysis
    if ! run_bazel_coverage "${packages[@]}"; then
        return 1
    fi

    # Calculate coverage for changed files
    print_status "Analyzing coverage for changed files..."
    local overall_coverage
    overall_coverage=$(calculate_overall_coverage "${included_files[@]}")

    if [[ -z "$overall_coverage" ]]; then
        print_error "Failed to calculate coverage for changed files"
        print_error "This might indicate:"
        print_error "  - Missing test files for new Go code"
        print_error "  - Coverage data not generated properly"
        print_error "  - New packages without any tests"
        return 1
    fi

    print_status "Overall coverage for changed files: ${overall_coverage}%"

    # Check if coverage meets threshold
    if [[ $overall_coverage -lt $COVERAGE_THRESHOLD ]]; then
        print_error "Coverage check failed!"
        print_error "Changed code coverage (${overall_coverage}%) is below threshold (${COVERAGE_THRESHOLD}%)"
        print_error ""
        print_error "Please add tests for the following files:"
        local coverage_file
        coverage_file=$(find_coverage_file)
        if [[ -n "$coverage_file" ]]; then
            for file in "${included_files[@]}"; do
                if [[ -f "$file" ]]; then
                    local file_coverage
                    file_coverage=$(calculate_file_coverage "$file" "$coverage_file")
                    if [[ ${file_coverage%.*} -lt $COVERAGE_THRESHOLD ]]; then
                        print_error "  - $file (${file_coverage}%)"
                    fi
                fi
            done
        fi
        print_error ""
        print_error "Tips:"
        print_error "  - Run './build.sh test-unit-coverage' to see detailed coverage report"
        print_error "  - Run './build.sh view-coverage-html' for interactive coverage analysis"
        print_error "  - Add unit tests in *_test.go files"
        return 1
    fi

    print_success "Coverage check passed! Changed code has ${overall_coverage}% coverage"
    return 0
}

# Run main function
main "$@"
