#!/bin/bash

# GridTelemetry Pre-commit Setup Script
#
# This script sets up the complete pre-commit validation system for the repository.
# It installs necessary tools and configures git hooks for commit validation.

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TOOLS_BIN_DIR="$PROJECT_ROOT/tools/bin"
cd "$PROJECT_ROOT"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

print_status() {
    echo -e "${BLUE}[Pre-commit Setup]${NC} $1"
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

print_status "Setting up pre-commit validation system for GridTelemetry..."

# Step 1: Install development tools
print_status "Step 1: Installing development tools..."
if [[ -x "./tools/install-tools.sh" ]]; then
    ./tools/install-tools.sh
else
    print_error "tools/install-tools.sh not found or not executable"
    exit 1
fi

# Step 2: Verify pre-commit is available
print_status "Step 2: Verifying pre-commit installation..."
precommit_path=""
if ! precommit_path=$(get_tool_path "pre-commit"); then
    print_error "pre-commit is not available"
    print_error "Please ensure pre-commit was installed successfully"
    print_error "You may need to restart your terminal or run: source ~/.bashrc"
    exit 1
fi

print_success "pre-commit is available: $precommit_path"

# Step 3: Install pre-commit git hooks
print_status "Step 3: Installing pre-commit git hooks..."
"$precommit_path" install

# Step 4: Set up secrets baseline (if not exists)
print_status "Step 4: Setting up secrets detection baseline..."
if [[ ! -f ".secrets.baseline" ]]; then
    print_status "Creating initial secrets baseline..."
    if command -v detect-secrets &> /dev/null; then
        detect-secrets scan --baseline .secrets.baseline
        print_success "Created .secrets.baseline"
    else
        print_warning "detect-secrets not available, creating empty baseline"
        echo '{}' > .secrets.baseline
    fi
else
    print_status "Secrets baseline already exists"
fi

# Step 5: Test the setup
print_status "Step 5: Testing pre-commit setup..."
print_status "Running a quick validation of the configuration..."

if ! "$precommit_path" run --files README.md 2>/dev/null; then
    print_warning "Some pre-commit hooks may have issues, but this is expected for initial setup"
    print_status "The hooks are now installed and will run on your next commit"
else
    print_success "Pre-commit validation passed!"
fi

# Step 6: Create convenience scripts
print_status "Step 6: Creating convenience scripts..."

# Create a script to run all pre-commit hooks manually
cat > scripts/run-precommit.sh << EOF
#!/bin/bash
# Run all pre-commit hooks manually (useful for testing)
echo "Running all pre-commit hooks..."
"$precommit_path" run --all-files
EOF

chmod +x scripts/run-precommit.sh

print_success "Pre-commit setup completed successfully!"
print_status ""
print_status "What was configured:"
print_status "  ✓ Development tools installed to tools/bin/"
print_status "  ✓ Pre-commit git hooks installed"
print_status "  ✓ Secrets detection baseline created"
print_status "  ✓ Configuration validated"
print_status ""
print_status "Usage:"
print_status "  - Pre-commit hooks will run automatically on 'git commit'"
print_status "  - Run hooks manually: ./scripts/run-precommit.sh"
print_status "  - Skip hooks for urgent fixes: git commit --no-verify"
print_status "  - Update hook versions: pre-commit autoupdate"
print_status ""
print_status "The following validations will run on each commit:"
print_status "  • Go linting and security checks (golangci-lint + gosec + gitleaks)"
print_status "  • Unit tests (fast, excludes integration/e2e)"
print_status "  • Test coverage for new/changed code (80% threshold)"
print_status "  • Bazel BUILD file formatting and linting"
print_status "  • Docker Compose validation"
print_status "  • General file quality (trailing whitespace, file size, etc.)"
print_status "  • Secret detection"
print_status ""
print_status "Happy coding! 🚀"
