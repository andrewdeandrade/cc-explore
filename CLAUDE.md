# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Repository Overview

This repository implements a comprehensive secure multi-service GridTelemetry architecture for GPS sensor management using:

- **Go service** with go-kratos framework and gRPC interface
- **PostgreSQL with PostGIS** for spatial queries and R-tree indexing
- **Envoy proxy** for HTTP REST/gRPC translation
- **Bazel build system** for build automation and dependency management
- **Docker containerization** with comprehensive observability stack
- **Kubernetes deployment** ready for Google Cloud GKE

## Build System Design

The project uses **Bazel** with a developer-friendly wrapper script (`build.sh`).

**Design Decision:** Keep `build.sh` as the primary developer interface rather than requiring direct Bazel commands.

**Rationale:**
- **Developer Experience**: `./build.sh test` is more intuitive than `bazel test //... --test_output=all`
- **Workflow Orchestration**: Commands like `validate` combine multiple Bazel operations
- **Cross-platform Consistency**: Script handles OS differences and provides uniform output
- **Tool Integration**: Cleanly manages Docker Compose, deployment scripts, and other non-Bazel operations
- **Industry Practice**: Follows patterns used by major projects (Kubernetes, TensorFlow)

## Development Commands

- `./build.sh build` - Build the service binary
- `./build.sh test` - Run all tests (unit, integration)
- `./build.sh lint` - Run linting tools (golangci-lint, gitleaks, shellcheck)
- `./build.sh generate` - Generate protobuf files and BUILD files
- `./build.sh docker-build` - Build Docker image with Bazel
- `./build.sh validate` - Full project validation
- `./build.sh help` - Show all available commands

**Advanced users** can use direct Bazel commands (see README.md "Advanced Bazel Usage").
**Installation:** See `INSTALL_BAZEL.md` for Bazel installation instructions.

## Architecture

**Microservice Architecture:**
- Service layer: gRPC services with comprehensive error handling
- Business layer: Domain logic with validation and spatial query support
- Data layer: PostgreSQL with PostGIS spatial indexing
- API layer: Protobuf-first design with three-tier error system

**Key Components:**
- UUIDv7 sensor identification with animal-based naming
- Spatial queries (bounding box, radius, polygon)
- Comprehensive observability (Prometheus, Grafana, Jaeger)
- Table-driven tests with fuzzing and enum-based error types

## Plan & Review

### Before starting work
- Always in plan mode to make a plan
- After get the plan, make sure you write the plan to .claude/tasks/TASK_NAME.md
- The plan should be a detailed implementation plan and the reasoning behind them, as well as tasks broken down.
- If the task requires external knowledge or a certain package, also research to get the latest knowledge (Use Task tool for knowledge).
- Don't overplan it. Always think MVP.
- Once you write the plan, first ask me to review it. Do not continue until I approve the plan.

### While implementing
- You should update the plan as you work.
- After you complete the tasks in the plan, you should update and append detailed descriptions of the changes you made, so follow-up tasks can be easily handed over to other engineers.

## Commit Policy - CRITICAL RULE

**🚫 NEVER USE `git commit --no-verify` WITHOUT EXPLICIT USER PERMISSION**

### The Rule
- ALWAYS use `git commit -m "message"` (without --no-verify)
- Let pre-commit hooks run their quality checks (linting, tests, formatting)
- If hooks fail, FIX THE ISSUES rather than bypass them

### Emergency Exception Process
If you absolutely must use --no-verify (emergency only):
1. **ASK THE USER FIRST** - explain why you need to bypass hooks
2. Wait for explicit permission
3. If granted permission: `touch .allow-no-verify`
4. Make the commit with --no-verify
5. **IMMEDIATELY** remove permission: `rm .allow-no-verify`

### Why This Rule Exists
- Pre-commit hooks catch real issues (linting errors, test failures, security issues)
- Bypassing hooks leads to lower code quality
- --no-verify should be rare exceptions, not normal workflow
- This maintains professional development standards
