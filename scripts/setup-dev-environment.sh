#!/bin/bash

# GridTelemetry Development Environment Setup Script
# Automatically installs all required dependencies for new developers
# Tested on: Debian 12, Ubuntu 22.04, macOS, RHEL-based systems

set -euo pipefail

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Script configuration
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
GO_VERSION="1.24.6"
BAZEL_VERSION="8.0.1"

print_header() {
    echo -e "${BLUE}========================================${NC}"
    echo -e "${BLUE}GridTelemetry Development Setup${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo
}

print_section() {
    echo -e "${BLUE}[SETUP]${NC} $1"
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

print_info() {
    echo -e "ℹ️  $1"
}

# Detect OS and package manager
detect_os() {
    if [[ "$OSTYPE" == "linux-gnu"* ]]; then
        if command -v apt-get >/dev/null 2>&1; then
            OS="debian"
            PKG_MANAGER="apt-get"
        elif command -v yum >/dev/null 2>&1; then
            OS="rhel"
            PKG_MANAGER="yum"
        elif command -v dnf >/dev/null 2>&1; then
            OS="rhel"
            PKG_MANAGER="dnf"
        else
            print_error "Unsupported Linux distribution"
            exit 1
        fi
    elif [[ "$OSTYPE" == "darwin"* ]]; then
        OS="macos"
        PKG_MANAGER="brew"
    else
        print_error "Unsupported operating system: $OSTYPE"
        exit 1
    fi

    print_info "Detected OS: $OS with package manager: $PKG_MANAGER"
}

# Check if running as root when needed
check_permissions() {
    if [[ "$OS" != "macos" ]] && [[ $EUID -eq 0 ]]; then
        print_warning "Running as root. This script will install system packages."
    elif [[ "$OS" != "macos" ]] && [[ $EUID -ne 0 ]] && [[ "$PKG_MANAGER" == "apt-get" || "$PKG_MANAGER" == "yum" || "$PKG_MANAGER" == "dnf" ]]; then
        print_info "This script requires sudo privileges for system package installation."
    fi
}

# Install system dependencies based on OS
install_system_deps() {
    print_section "Installing system dependencies..."

    case "$OS" in
        debian)
            sudo apt-get update -qq
            sudo apt-get install -y \
                curl \
                wget \
                gnupg \
                ca-certificates \
                build-essential \
                git \
                jq \
                unzip
            ;;
        rhel)
            if [[ "$PKG_MANAGER" == "dnf" ]]; then
                sudo dnf install -y \
                    curl \
                    wget \
                    gnupg2 \
                    ca-certificates \
                    gcc \
                    gcc-c++ \
                    make \
                    git \
                    jq \
                    unzip
            else
                sudo yum install -y \
                    curl \
                    wget \
                    gnupg2 \
                    ca-certificates \
                    gcc \
                    gcc-c++ \
                    make \
                    git \
                    jq \
                    unzip
            fi
            ;;
        macos)
            if ! command -v brew >/dev/null 2>&1; then
                print_section "Installing Homebrew..."
                /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
            fi
            brew install curl wget gnupg jq
            ;;
    esac

    print_success "System dependencies installed"
}

# Install Docker and Docker Compose
install_docker() {
    print_section "Installing Docker and Docker Compose..."

    if command -v docker >/dev/null 2>&1 && command -v docker-compose >/dev/null 2>&1; then
        print_success "Docker and Docker Compose already installed"
        return
    fi

    case "$OS" in
        debian)
            # Install Docker official repository
            curl -fsSL https://download.docker.com/linux/debian/gpg | sudo gpg --dearmor -o /usr/share/keyrings/docker-archive-keyring.gpg
            echo "deb [arch=$(dpkg --print-architecture) signed-by=/usr/share/keyrings/docker-archive-keyring.gpg] https://download.docker.com/linux/debian $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null
            sudo apt-get update -qq
            sudo apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin

            # Add current user to docker group
            sudo usermod -aG docker "$USER" || true
            ;;
        rhel)
            if [[ "$PKG_MANAGER" == "dnf" ]]; then
                sudo dnf install -y docker docker-compose
            else
                sudo yum install -y docker docker-compose
            fi
            sudo systemctl enable docker
            sudo systemctl start docker
            sudo usermod -aG docker "$USER" || true
            ;;
        macos)
            print_info "Please install Docker Desktop for Mac from: https://docs.docker.com/desktop/install/mac-install/"
            print_info "After installation, start Docker Desktop and continue with this script."
            read -rp "Press Enter when Docker Desktop is running..."
            ;;
    esac

    print_success "Docker installation completed"

    if [[ "$OS" != "macos" ]]; then
        print_warning "You may need to log out and back in for Docker group membership to take effect"
    fi
}

# Install Go
install_go() {
    print_section "Installing Go $GO_VERSION..."

    if command -v go >/dev/null 2>&1; then
        current_version=$(go version | grep -oE 'go[0-9]+\.[0-9]+(\.[0-9]+)?' | head -1)
        if [[ "$current_version" == "go$GO_VERSION" ]]; then
            print_success "Go $GO_VERSION already installed"
            return
        else
            print_info "Current Go version: $current_version, upgrading to $GO_VERSION"
        fi
    fi

    case "$OS" in
        debian|rhel)
            # Download and install Go
            cd /tmp
            wget -q "https://golang.org/dl/go${GO_VERSION}.linux-amd64.tar.gz"
            sudo rm -rf /usr/local/go
            sudo tar -C /usr/local -xzf "go${GO_VERSION}.linux-amd64.tar.gz"

            # Add to PATH if not already there
            if ! grep -q "/usr/local/go/bin" ~/.bashrc 2>/dev/null; then
                echo 'export PATH="$PATH:/usr/local/go/bin"' >> ~/.bashrc
            fi

            # Export for current session
            export PATH=$PATH:/usr/local/go/bin
            ;;
        macos)
            # Use Homebrew to install Go
            brew install go@1.24 || brew upgrade go@1.24
            ;;
    esac

    print_success "Go $GO_VERSION installed"
}

# Install Bazel
install_bazel() {
    print_section "Installing Bazel $BAZEL_VERSION..."

    if command -v bazel >/dev/null 2>&1; then
        current_version=$(bazel version 2>/dev/null | grep "Build label" | grep -oE '[0-9]+\.[0-9]+\.[0-9]+' | head -1)
        if [[ "$current_version" == "$BAZEL_VERSION" ]]; then
            print_success "Bazel $BAZEL_VERSION already installed"
            return
        fi
    fi

    case "$OS" in
        debian)
            # Install Bazelisk (manages Bazel versions automatically)
            cd /tmp
            wget -q "https://github.com/bazelbuild/bazelisk/releases/latest/download/bazelisk-linux-amd64"
            chmod +x bazelisk-linux-amd64
            sudo mv bazelisk-linux-amd64 /usr/local/bin/bazel
            ;;
        rhel)
            cd /tmp
            wget -q "https://github.com/bazelbuild/bazelisk/releases/latest/download/bazelisk-linux-amd64"
            chmod +x bazelisk-linux-amd64
            sudo mv bazelisk-linux-amd64 /usr/local/bin/bazel
            ;;
        macos)
            brew install bazelisk
            ;;
    esac

    print_success "Bazel installed"
}

# Install project-specific Go tools
install_go_tools() {
    print_section "Installing project Go tools..."

    cd "$PROJECT_ROOT"

    # Ensure Go modules are ready
    go mod download

    # Install tools via our tools script
    if [[ -f "$PROJECT_ROOT/tools/install-tools.sh" ]]; then
        "$PROJECT_ROOT/tools/install-tools.sh"
        print_success "Project Go tools installed"
    else
        print_warning "tools/install-tools.sh not found, skipping Go tools installation"
    fi
}

# Run health check
run_health_check() {
    print_section "Running dependency health check..."

    local errors=0

    # Check essential commands
    for cmd in docker go bazel git jq; do
        if command -v "$cmd" >/dev/null 2>&1; then
            echo "✅ $cmd: $(command -v "$cmd")"
        else
            echo "❌ $cmd: not found"
            ((errors++))
        fi
    done

    # Check Docker Compose specifically
    if docker compose version >/dev/null 2>&1 || docker-compose version >/dev/null 2>&1; then
        echo "✅ docker-compose: available"
    else
        echo "❌ docker-compose: not found"
        ((errors++))
    fi

    # Check Go version
    if command -v go >/dev/null 2>&1; then
        go_version=$(go version | grep -oE 'go[0-9]+\.[0-9]+(\.[0-9]+)?')
        echo "ℹ️  Go version: $go_version"
    fi

    # Try building the project
    print_section "Testing project build..."
    cd "$PROJECT_ROOT"

    if ./build.sh build >/dev/null 2>&1; then
        print_success "Project builds successfully"
    else
        print_error "Project build failed"
        ((errors++))
    fi

    if [[ $errors -eq 0 ]]; then
        print_success "All dependencies are working correctly!"
        echo
        print_info "Next steps:"
        echo "  1. Run: ./build.sh test"
        echo "  2. Run: ./e2e/run_tests.sh"
        echo "  3. See README.md for development workflows"
    else
        print_error "$errors issues found. Please review the output above."
        return 1
    fi
}

# Main setup function
main() {
    print_header

    print_info "This script will install:"
    echo "  • System build tools and utilities"
    echo "  • Docker and Docker Compose"
    echo "  • Go $GO_VERSION"
    echo "  • Bazel (via Bazelisk)"
    echo "  • Project-specific Go tools"
    echo

    read -p "Continue with installation? [y/N] " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "Installation cancelled."
        exit 0
    fi

    detect_os
    check_permissions

    install_system_deps
    install_docker
    install_go
    install_bazel
    install_go_tools

    echo
    run_health_check

    echo
    print_success "Development environment setup complete!"

    if [[ "$OS" != "macos" ]]; then
        print_info "Note: If you installed Docker, you may need to log out and back in"
        print_info "for group membership changes to take effect."
    fi
}

# Allow script to be sourced for testing
if [[ "${BASH_SOURCE[0]}" == "${0}" ]]; then
    main "$@"
fi
