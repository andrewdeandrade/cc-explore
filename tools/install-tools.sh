#!/bin/bash

# Local Tool Installation Script
# This script installs all development tools locally to tools/bin/ directory
# to avoid dependency on globally installed tools and ensure reproducible builds.

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
TOOLS_BIN_DIR="$SCRIPT_DIR/bin"

# Colors for output
RED='\033[0;31m'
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

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

print_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

# Create tools/bin directory
mkdir -p "$TOOLS_BIN_DIR"
cd "$PROJECT_ROOT"

print_status "Installing development tools locally to tools/bin/"

# Set GOBIN to our local tools directory
export GOBIN="$TOOLS_BIN_DIR"

# Install Go-based tools from tools/tools.go
print_status "Installing Go tools..."

# Linting and code quality tools
print_status "Installing golangci-lint..."
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

print_status "Installing gosec..."
go install github.com/securego/gosec/v2/cmd/gosec@latest

# Testing and coverage tools
print_status "Installing gocovsh..."
go install github.com/orlangure/gocovsh@latest

print_status "Installing go-carpet..."
go install github.com/msoap/go-carpet@latest

# Build and formatting tools
print_status "Installing buildifier..."
go install github.com/bazelbuild/buildtools/buildifier@latest

# Framework CLI tools
print_status "Installing kratos (go-kratos framework CLI)..."
go install github.com/go-kratos/kratos/cmd/kratos/v2@latest

# Install non-Go tools (platform-specific)
print_status "Installing non-Go tools..."

# gitleaks (secret detection)
install_gitleaks() {
    if command -v gitleaks &> /dev/null; then
        print_success "gitleaks already available globally"
    else
        case "$(uname)" in
            "Darwin")
                if command -v brew &> /dev/null; then
                    print_status "Installing gitleaks via Homebrew..."
                    brew install gitleaks
                else
                    print_warning "Homebrew not found, downloading gitleaks binary..."
                    curl -sSfL "https://github.com/gitleaks/gitleaks/releases/latest/download/gitleaks_$(uname)_$(uname -m).tar.gz" | \
                        tar -xzf - -C "$TOOLS_BIN_DIR" gitleaks
                fi
                ;;
            "Linux")
                print_status "Downloading gitleaks binary for Linux..."
                curl -sSfL "https://github.com/gitleaks/gitleaks/releases/latest/download/gitleaks_$(uname)_$(uname -m).tar.gz" | \
                    tar -xzf - -C "$TOOLS_BIN_DIR" gitleaks
                ;;
            *)
                print_warning "Unsupported platform for gitleaks binary installation"
                print_warning "Please install gitleaks manually"
                ;;
        esac
    fi
}

# Install shellcheck (shell script linter)
install_shellcheck() {
    if command -v shellcheck &> /dev/null; then
        print_success "shellcheck already available globally"
    else
        case "$(uname)" in
            "Darwin")
                if command -v brew &> /dev/null; then
                    print_status "Installing shellcheck via Homebrew..."
                    brew install shellcheck
                else
                    print_warning "Homebrew not found, please install shellcheck manually"
                fi
                ;;
            "Linux")
                if command -v apt-get &> /dev/null; then
                    print_status "Installing shellcheck via apt..."
                    sudo apt-get update && sudo apt-get install -y shellcheck
                elif command -v yum &> /dev/null; then
                    print_status "Installing shellcheck via yum..."
                    sudo yum install -y ShellCheck
                else
                    print_warning "Package manager not found, please install shellcheck manually"
                fi
                ;;
            *)
                print_warning "Unsupported platform for shellcheck installation"
                ;;
        esac
    fi
}

# genhtml (LCOV HTML report generator)
install_genhtml() {
    if command -v genhtml &> /dev/null; then
        print_success "genhtml already available globally"
    else
        case "$(uname)" in
            "Darwin")
                if command -v brew &> /dev/null; then
                    print_status "Installing lcov (includes genhtml) via Homebrew..."
                    brew install lcov
                else
                    print_warning "Homebrew not found, please install lcov manually"
                fi
                ;;
            "Linux")
                if command -v apt-get &> /dev/null; then
                    print_status "Installing lcov via apt..."
                    sudo apt-get update && sudo apt-get install -y lcov
                elif command -v yum &> /dev/null; then
                    print_status "Installing lcov via yum..."
                    sudo yum install -y lcov
                else
                    print_warning "Package manager not found, please install lcov manually"
                fi
                ;;
            *)
                print_warning "Unsupported platform for lcov installation"
                ;;
        esac
    fi
}

# pre-commit (pre-commit framework)
install_precommit() {
    if command -v pre-commit &> /dev/null; then
        print_success "pre-commit already available globally"
    else
        case "$(uname)" in
            "Darwin")
                if command -v brew &> /dev/null; then
                    print_status "Installing pre-commit via Homebrew..."
                    brew install pre-commit
                elif command -v pip3 &> /dev/null; then
                    print_status "Installing pre-commit via pip3..."
                    pip3 install --user pre-commit
                else
                    print_warning "Neither Homebrew nor pip3 found, please install pre-commit manually"
                    print_warning "Visit: https://pre-commit.com/#install"
                fi
                ;;
            "Linux")
                if command -v pip3 &> /dev/null; then
                    print_status "Installing pre-commit via pip3..."
                    pip3 install --user pre-commit
                elif command -v apt-get &> /dev/null; then
                    print_status "Installing pre-commit via apt..."
                    sudo apt-get update && sudo apt-get install -y python3-pip
                    pip3 install --user pre-commit
                else
                    print_warning "pip3 not found, please install pre-commit manually"
                    print_warning "Visit: https://pre-commit.com/#install"
                fi
                ;;
            *)
                print_warning "Unsupported platform for pre-commit installation"
                print_warning "Visit: https://pre-commit.com/#install"
                ;;
        esac
    fi
}

# yq (YAML processor - used by Docker Compose validation)
install_yq() {
    if command -v yq &> /dev/null; then
        print_success "yq already available globally"
    else
        case "$(uname)" in
            "Darwin")
                if command -v brew &> /dev/null; then
                    print_status "Installing yq via Homebrew..."
                    brew install yq
                else
                    print_status "Downloading yq binary for macOS..."
                    curl -sSfL "https://github.com/mikefarah/yq/releases/latest/download/yq_darwin_$(uname -m)" \
                        -o "$TOOLS_BIN_DIR/yq"
                    chmod +x "$TOOLS_BIN_DIR/yq"
                fi
                ;;
            "Linux")
                print_status "Downloading yq binary for Linux..."
                curl -sSfL "https://github.com/mikefarah/yq/releases/latest/download/yq_linux_$(uname -m)" \
                    -o "$TOOLS_BIN_DIR/yq"
                chmod +x "$TOOLS_BIN_DIR/yq"
                ;;
            *)
                print_warning "Unsupported platform for yq installation"
                ;;
        esac
    fi
}

# jq (JSON processor - heavily used in scripts)
install_jq() {
    if command -v jq &> /dev/null; then
        print_success "jq already available globally"
    else
        case "$(uname)" in
            "Darwin")
                if command -v brew &> /dev/null; then
                    print_status "Installing jq via Homebrew..."
                    brew install jq
                else
                    print_status "Downloading jq binary for macOS..."
                    case "$(uname -m)" in
                        "x86_64")
                            curl -sSfL "https://github.com/jqlang/jq/releases/latest/download/jq-macos-amd64" \
                                -o "$TOOLS_BIN_DIR/jq"
                            ;;
                        "arm64")
                            curl -sSfL "https://github.com/jqlang/jq/releases/latest/download/jq-macos-arm64" \
                                -o "$TOOLS_BIN_DIR/jq"
                            ;;
                        *)
                            print_warning "Unsupported macOS architecture for jq: $(uname -m)"
                            return 1
                            ;;
                    esac
                    chmod +x "$TOOLS_BIN_DIR/jq"
                fi
                ;;
            "Linux")
                print_status "Downloading jq binary for Linux..."
                case "$(uname -m)" in
                    "x86_64")
                        curl -sSfL "https://github.com/jqlang/jq/releases/latest/download/jq-linux-amd64" \
                            -o "$TOOLS_BIN_DIR/jq"
                        ;;
                    "aarch64")
                        curl -sSfL "https://github.com/jqlang/jq/releases/latest/download/jq-linux-arm64" \
                            -o "$TOOLS_BIN_DIR/jq"
                        ;;
                    *)
                        print_warning "Unsupported Linux architecture for jq: $(uname -m)"
                        return 1
                        ;;
                esac
                chmod +x "$TOOLS_BIN_DIR/jq"
                ;;
            *)
                print_warning "Unsupported platform for jq installation"
                ;;
        esac
    fi
}

# k6 (load testing tool)
install_k6() {
    if command -v k6 &> /dev/null; then
        print_success "k6 already available globally"
    else
        K6_VERSION="v0.47.0"
        case "$(uname)" in
            "Darwin")
                if command -v brew &> /dev/null; then
                    print_status "Installing k6 via Homebrew..."
                    brew install k6
                else
                    print_status "Downloading k6 binary for macOS..."
                    curl -sSfL "https://github.com/grafana/k6/releases/download/${K6_VERSION}/k6-${K6_VERSION}-darwin-$(uname -m).zip" \
                        -o k6.zip
                    unzip -o k6.zip
                    mv k6-${K6_VERSION}-darwin-*/k6 "$TOOLS_BIN_DIR/"
                    rm -rf k6.zip k6-${K6_VERSION}-darwin-*
                    chmod +x "$TOOLS_BIN_DIR/k6"
                fi
                ;;
            "Linux")
                print_status "Downloading k6 binary for Linux..."
                curl -sSfL "https://github.com/grafana/k6/releases/download/${K6_VERSION}/k6-${K6_VERSION}-linux-$(uname -m).tar.gz" | \
                    tar -xzf - -C "$TOOLS_BIN_DIR" --strip-components=1 "k6-${K6_VERSION}-linux-$(uname -m)/k6"
                chmod +x "$TOOLS_BIN_DIR/k6"
                ;;
            *)
                print_warning "Unsupported platform for k6 installation"
                ;;
        esac
    fi
}

# Install non-Go tools
install_gitleaks
install_shellcheck
install_genhtml
install_precommit
install_yq
install_jq
install_k6

print_success "Tool installation completed!"
print_status "Installed Go tools in: $TOOLS_BIN_DIR"
ls -la "$TOOLS_BIN_DIR"

print_status "To use these tools, build.sh will automatically reference the local binaries"
print_status "To set up pre-commit hooks, run: pre-commit install"
