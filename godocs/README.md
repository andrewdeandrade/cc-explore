# GridTelemetry Documentation

This directory contains generated Go documentation for the GridTelemetry project.

## Viewing Documentation

### Option 1: pkgsite (Recommended)
```bash
./build.sh docs-serve
```
Then visit: http://localhost:8080

### Option 2: Traditional godoc
```bash
./build.sh docs-serve-godoc
```
Then visit: http://localhost:6060/pkg/github.com/andrewdeandrade/gridtelemetry/

## Regenerating Documentation

```bash
./build.sh docs-generate
```

## Package Overview

- **api/v1/proto**: Protocol buffer definitions for gRPC and HTTP APIs
- **cmd/gridtelemetry-service**: Main service binary implementation
- **internal/services/gridtelemetry**: Core business logic and service implementation
- **internal/common**: Shared utilities, middleware, and common functionality
- **e2e/common**: End-to-end testing framework and utilities

For detailed package documentation, use the serve commands above to browse the full documentation with proper cross-references and examples.
