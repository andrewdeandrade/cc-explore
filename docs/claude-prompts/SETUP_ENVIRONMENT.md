# Developer Environment Setup Prompt

This is a Claude Code prompt that new team members can use to set up their local development environment for the GridTelemetry project.

## Usage Instructions

1. Open Claude Code (claude.ai/code) 
2. Navigate to this repository
3. Copy and paste the prompt below into Claude Code
4. Follow the interactive setup process

## The Prompt

```
I'm setting up the GridTelemetry development environment. This is a Go microservice project with the following technology stack:

**Core Technologies:**
- Go 1.21+ with go-kratos framework
- Bazel build system (replacing Make)  
- PostgreSQL 15+ with PostGIS extension
- Docker and Docker Compose
- gRPC with Envoy proxy for HTTP translation

**Development Tools:**
- golangci-lint for Go linting
- gitleaks for secret detection
- shellcheck for shell script linting
- Protocol Buffers compiler (protoc)

**Infrastructure:**
- Kubernetes deployment (Google Cloud GKE)
- Prometheus and Grafana for observability
- Jaeger for tracing

**Project Structure:**
- Bazel WORKSPACE and BUILD files for hermetic builds
- Go modules with comprehensive dependencies
- Docker configurations for local development
- PostgreSQL schema with spatial indexing
- Comprehensive test suite with table-driven tests

Please help me:

1. **System Analysis**: Check my operating system and existing tools
2. **Dependency Installation**: Guide me through installing missing dependencies
3. **Tool Configuration**: Help configure tools for optimal development
4. **Project Setup**: Run initial setup commands and verify they work
5. **Environment Validation**: Test the complete development environment
6. **Troubleshooting**: Fix any issues that arise during setup

**Key Requirements:**
- Must work on both macOS and Linux
- Should use system package managers where possible
- Need to handle different versions and potential conflicts
- Should verify each tool is working correctly before proceeding
- Must set up the Bazel build environment properly

**Verification Steps:**
After setup, please help me verify:
- Bazel can build the project: `./build.sh build`
- Tests pass: `./build.sh test`
- Docker images build: `./build.sh docker-build`
- Local services start: `./build.sh docker-up`
- Linting works: `./build.sh lint`

Please start by checking what's already installed on my system and then guide me through the complete setup process step by step.
```

## What This Prompt Does

The Claude Code prompt will:

✅ **Detect your system** - OS, package manager, architecture  
✅ **Inventory existing tools** - Check versions and compatibility  
✅ **Install missing dependencies** - Using appropriate package managers  
✅ **Configure development environment** - Set up paths, configs, etc.  
✅ **Verify installation** - Test each tool and the complete project build  
✅ **Troubleshoot issues** - Solve problems that arise during setup  
✅ **Provide next steps** - Guide you through first project commands  

## Benefits Over Shell Scripts

- **Interactive problem solving** - Adapts to your specific system
- **Real-time troubleshooting** - Fixes issues as they occur
- **Educational approach** - Explains what each tool does
- **Cross-platform expertise** - Handles OS differences intelligently
- **Version flexibility** - Works with different tool versions
- **Error recovery** - Can diagnose and fix failed installations

## Alternative: Quick Check Script

If you just want to check what's missing, run this one-liner:

```bash
echo "=== GridTelemetry Development Environment Check ===" && \
echo "Required Tools:" && \
for tool in bazel go docker docker-compose psql golangci-lint gitleaks shellcheck protoc; do \
  if command -v $tool >/dev/null 2>&1; then \
    version=$(command -v $tool && $tool --version 2>/dev/null | head -1 || echo "version unknown"); \
    echo "✅ $tool: $version"; \
  else \
    echo "❌ $tool: NOT FOUND - needs installation"; \
  fi; \
done && \
echo "" && \
echo "Next step: Use the Claude Code prompt above for guided setup!"
```

## Getting Help

If you encounter issues:

1. **Use the Claude Code prompt** - It can diagnose and solve most problems
2. Check specific tool documentation:
   - Bazel: `INSTALL_BAZEL.md`
   - General development: `docs/DEVELOPER_SETUP.md`
   - Project workflow: `CLAUDE.md`
3. Ask team members for help with specific issues

---

**💡 The Claude Code prompt above is the recommended way to set up your development environment. It provides personalized, interactive assistance that adapts to your specific system and can solve problems in real-time.**