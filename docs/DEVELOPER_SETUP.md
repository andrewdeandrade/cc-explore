# GridTelemetry Developer Environment Setup

Welcome to the GridTelemetry project! This document provides instructions for setting up your local development environment.

## Quick Start with Claude Code

The **easiest way** to set up your development environment is using the Claude Code setup prompt. Copy and paste the following prompt into Claude Code (claude.ai/code):

---

## 🤖 Claude Code Setup Prompt

```
I'm a new developer joining the GridTelemetry project and need to set up my local development environment. This is a Go microservice project that uses:

- Bazel build system
- Go 1.21+
- Docker and Docker Compose
- PostgreSQL with PostGIS
- Various development tools (golangci-lint, gitleaks, shellcheck)

Please:

1. Check what operating system I'm on
2. Verify which tools are already installed on my system
3. Guide me through installing any missing dependencies
4. Help me verify the setup is working correctly
5. Run the initial project setup commands

The project structure includes:
- Bazel WORKSPACE and BUILD files
- Go modules with go.mod
- Docker configuration for local development
- PostgreSQL schema with PostGIS spatial extensions

Please check my system and guide me through the complete setup process step by step.
```

---

## Why Use Claude Code for Setup?

✅ **Personalized to your system** - Detects your OS, package manager, and existing tools  
✅ **Real-time troubleshooting** - Solves issues as they come up  
✅ **Explains each step** - Educational for understanding the stack  
✅ **Handles edge cases** - Different versions, conflicting installations, etc.  
✅ **Always up-to-date** - Adapts to latest tool versions and best practices  

## Manual Setup (Alternative)

If you prefer to set up manually, see the detailed instructions below:

### Required Tools

1. **Bazel** - Build system (see `INSTALL_BAZEL.md`)
2. **Go 1.21+** - Programming language
3. **Docker & Docker Compose** - Containerization
4. **Git** - Version control
5. **PostgreSQL client tools** - Database interaction
6. **Development tools** - golangci-lint, gitleaks, shellcheck

### Verification Commands

After setup, verify with these commands:

```bash
# Check versions
bazel version
go version
docker --version
docker-compose --version
psql --version
golangci-lint version
gitleaks version
shellcheck --version

# Build and test project
./build.sh generate
./build.sh build
./build.sh test
./build.sh docker-build
```

### Quick Verification Script

You can also use this one-liner to check your setup:

```bash
echo "=== GridTelemetry Environment Check ===" && \
for cmd in bazel go docker docker-compose psql golangci-lint gitleaks shellcheck; do \
  if command -v $cmd >/dev/null 2>&1; then \
    echo "✅ $cmd: $(command -v $cmd)"; \
  else \
    echo "❌ $cmd: NOT FOUND"; \
  fi; \
done && \
echo "=== Project Build Test ===" && \
./build.sh build && echo "✅ Build successful"
```

## Troubleshooting

If you encounter issues:

1. **First try the Claude Code prompt above** - it can diagnose and fix most issues
2. Check the `INSTALL_BAZEL.md` file for Bazel-specific issues
3. Review Docker installation guides for your OS
4. Ensure Go version is 1.21 or higher

## Getting Help

- Use the Claude Code setup prompt for personalized assistance
- Check project documentation in the `docs/` directory
- Review the `CLAUDE.md` file for development workflows
- Ask team members for help with specific issues

## Next Steps

After successful setup:

1. Run `./build.sh validate` to ensure everything works
2. Start local services: `./build.sh docker-up`
3. Review the `CLAUDE.md` file for development guidelines
4. Check the architecture documentation in `docs/`

---

**💡 Pro Tip:** The Claude Code setup prompt above is the most reliable way to get your environment working. It can adapt to your specific system and solve problems in real-time!