#!/usr/bin/env bash

# GridTelemetry Development Environment Checker
# This script checks if all required development tools are installed
# For full interactive setup, use the Claude Code prompt in docs/DEVELOPER_SETUP.md

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
BOLD='\033[1m'
NC='\033[0m' # No Color

echo -e "${BOLD}=== GridTelemetry Development Environment Check ===${NC}\n"

# Function to check if a command exists and get version
check_tool() {
    local tool=$1
    local min_version=$2
    local is_required=$3
    
    if command -v "$tool" >/dev/null 2>&1; then
        local version_output
        case $tool in
            "bazel")
                version_output=$(bazel version 2>/dev/null | grep -E "(Build label|release)" | head -1 | awk '{print $NF}' || echo "unknown")
                ;;
            "go")
                version_output=$(go version 2>/dev/null | awk '{print $3}' | sed 's/go//' || echo "unknown")
                ;;
            "docker")
                version_output=$(docker --version 2>/dev/null | awk '{print $3}' | sed 's/,//' || echo "unknown")
                ;;
            "docker-compose")
                version_output=$(docker-compose --version 2>/dev/null | awk '{print $4}' | sed 's/,//' 2>/dev/null || docker compose version --short 2>/dev/null || echo "unknown")
                ;;
            "git")
                version_output=$(git --version 2>/dev/null | awk '{print $3}' || echo "unknown")
                ;;
            "psql")
                version_output=$(psql --version 2>/dev/null | awk '{print $3}' || echo "unknown")
                ;;
            "golangci-lint")
                version_output=$(golangci-lint version 2>/dev/null | awk '{print $4}' | head -1 || echo "unknown")
                ;;
            "gitleaks")
                version_output=$(gitleaks version 2>/dev/null | grep -o 'v[0-9\.]*' | sed 's/v//' | head -1 || echo "unknown")
                ;;
            "shellcheck")
                version_output=$(shellcheck --version 2>/dev/null | grep version | awk '{print $2}' || echo "unknown")
                ;;
            "protoc")
                version_output=$(protoc --version 2>/dev/null | awk '{print $2}' || echo "unknown")
                ;;
            *)
                version_output="unknown"
                ;;
        esac
        
        echo -e "✅ ${GREEN}$tool${NC}: $version_output ($(command -v "$tool"))"
        return 0
    else
        if [ "$is_required" = "true" ]; then
            echo -e "❌ ${RED}$tool${NC}: NOT FOUND - ${BOLD}REQUIRED${NC} (min version: $min_version)"
        else
            echo -e "⚠️  ${YELLOW}$tool${NC}: NOT FOUND - recommended (min version: $min_version)"
        fi
        return 1
    fi
}

# Check required tools
echo -e "${BOLD}Required Tools:${NC}"
missing_required=0

# Required tools list
if ! check_tool "bazel" "6.0" "true"; then ((missing_required++)); fi
if ! check_tool "go" "1.21" "true"; then ((missing_required++)); fi
if ! check_tool "docker" "20.0" "true"; then ((missing_required++)); fi
if ! check_tool "docker-compose" "2.0" "true"; then ((missing_required++)); fi
if ! check_tool "git" "2.0" "true"; then ((missing_required++)); fi
if ! check_tool "psql" "13.0" "true"; then ((missing_required++)); fi

echo ""

# Check development tools
echo -e "${BOLD}Development Tools:${NC}"
missing_dev=0

# Development tools list
if ! check_tool "golangci-lint" "1.50" "false"; then ((missing_dev++)); fi
if ! check_tool "gitleaks" "8.0" "false"; then ((missing_dev++)); fi
if ! check_tool "shellcheck" "0.8" "false"; then ((missing_dev++)); fi
if ! check_tool "protoc" "3.20" "false"; then ((missing_dev++)); fi

echo ""

# Check OS and provide installation hints
echo -e "${BOLD}System Information:${NC}"
if [[ "$OSTYPE" == "darwin"* ]]; then
    echo -e "📱 ${BLUE}Operating System${NC}: macOS"
    if command -v brew >/dev/null 2>&1; then
        echo -e "✅ ${GREEN}Package Manager${NC}: Homebrew ($(brew --version | head -1))"
    else
        echo -e "⚠️  ${YELLOW}Package Manager${NC}: Homebrew not found (recommended for macOS)"
    fi
elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    echo -e "🐧 ${BLUE}Operating System${NC}: Linux"
    if command -v apt >/dev/null 2>&1; then
        echo -e "✅ ${GREEN}Package Manager${NC}: APT (Ubuntu/Debian)"
    elif command -v yum >/dev/null 2>&1; then
        echo -e "✅ ${GREEN}Package Manager${NC}: YUM (RHEL/CentOS)"
    elif command -v dnf >/dev/null 2>&1; then
        echo -e "✅ ${GREEN}Package Manager${NC}: DNF (Fedora)"
    else
        echo -e "⚠️  ${YELLOW}Package Manager${NC}: Unknown Linux distribution"
    fi
else
    echo -e "❓ ${YELLOW}Operating System${NC}: Unknown ($OSTYPE)"
fi

echo ""

# Project-specific checks
echo -e "${BOLD}Project Environment:${NC}"

# Check if we're in the right directory
if [[ -f "WORKSPACE" && -f "BUILD.bazel" && -f "go.mod" ]]; then
    echo -e "✅ ${GREEN}Project Structure${NC}: GridTelemetry repository detected"
else
    echo -e "❌ ${RED}Project Structure${NC}: Not in GridTelemetry repository root"
    echo -e "   ${YELLOW}Hint${NC}: Run this script from the repository root directory"
fi

# Check if build script is executable
if [[ -x "build.sh" ]]; then
    echo -e "✅ ${GREEN}Build Script${NC}: ./build.sh is executable"
else
    echo -e "⚠️  ${YELLOW}Build Script${NC}: ./build.sh not executable (run: chmod +x build.sh)"
fi

# Check Docker daemon
if command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1; then
    echo -e "✅ ${GREEN}Docker Daemon${NC}: Running and accessible"
else
    echo -e "❌ ${RED}Docker Daemon${NC}: Not running or not accessible"
fi

echo ""

# Summary and recommendations
echo -e "${BOLD}Summary:${NC}"

if [ $missing_required -eq 0 ]; then
    echo -e "🎉 ${GREEN}All required tools are installed!${NC}"
    
    if [ $missing_dev -eq 0 ]; then
        echo -e "🚀 ${GREEN}All development tools are installed!${NC}"
        echo -e "\n${BOLD}Next steps:${NC}"
        echo -e "1. Run: ${BLUE}./build.sh generate${NC} (generate BUILD files)"
        echo -e "2. Run: ${BLUE}./build.sh build${NC} (build the project)"
        echo -e "3. Run: ${BLUE}./build.sh test${NC} (run tests)"
        echo -e "4. Run: ${BLUE}./build.sh validate${NC} (full validation)"
    else
        echo -e "⚠️  ${YELLOW}$missing_dev development tools missing${NC} (recommended for full development experience)"
        echo -e "\n${BOLD}Next steps:${NC}"
        echo -e "1. Install missing development tools (see docs/DEVELOPER_SETUP.md)"
        echo -e "2. Or use the Claude Code setup prompt for guided installation"
        echo -e "3. Run: ${BLUE}./build.sh validate${NC}"
    fi
else
    echo -e "❌ ${RED}$missing_required required tools missing${NC}"
    echo -e "\n${BOLD}Recommended action:${NC}"
    echo -e "Use the ${BLUE}Claude Code setup prompt${NC} in docs/DEVELOPER_SETUP.md"
    echo -e "It will guide you through installing all missing tools for your system."
fi

echo ""
echo -e "${BOLD}For complete setup assistance:${NC}"
echo -e "📖 See: ${BLUE}docs/DEVELOPER_SETUP.md${NC}"
echo -e "🤖 Use: ${BLUE}Claude Code setup prompt${NC} (recommended)"
echo -e "📋 Manual: ${BLUE}INSTALL_BAZEL.md${NC} for Bazel installation"

# Installation hints based on OS
if [ $missing_required -gt 0 ] || [ $missing_dev -gt 0 ]; then
    echo ""
    echo -e "${BOLD}Quick Installation Hints:${NC}"
    
    if [[ "$OSTYPE" == "darwin"* ]]; then
        echo -e "${BLUE}macOS:${NC}"
        echo -e "  brew install bazel go docker docker-compose postgresql"
        echo -e "  brew install golangci-lint gitleaks shellcheck protobuf"
    elif command -v apt >/dev/null 2>&1; then
        echo -e "${BLUE}Ubuntu/Debian:${NC}"
        echo -e "  # See INSTALL_BAZEL.md for Bazel installation"
        echo -e "  sudo apt update && sudo apt install golang-go docker.io docker-compose postgresql-client"
    fi
    
    echo -e "\n${YELLOW}Note:${NC} For detailed, system-specific instructions, use the Claude Code setup prompt!"
fi

# Exit with error code if required tools are missing
exit $missing_required