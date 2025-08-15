# GridTelemetry CI/CD Pipeline Documentation

This directory contains the complete GitHub Actions CI/CD pipeline for the GridTelemetry project. The pipeline is designed for production readiness with comprehensive testing gates, security scanning, and deployment automation.

## 🏗️ Pipeline Architecture

### Core Workflows

| Workflow | Triggers | Purpose | Duration |
|----------|----------|---------|----------|
| **[ci.yml](./ci.yml)** | Push to `main`, PRs to `main` | Main CI/CD pipeline with quality gates | ~15-25 min |
| **[pr-validation.yml](./pr-validation.yml)** | Pull requests | Fast feedback for developers | ~5-10 min |
| **[deploy.yml](./deploy.yml)** | CI completion, manual | Production deployment with rollback | ~10-30 min |
| **[security.yml](./security.yml)** | Daily/weekly schedule, manual | Security scanning & dependency updates | ~10-20 min |
| **[performance.yml](./performance.yml)** | Weekly schedule, main branch | Performance testing & profiling | ~15-30 min |

### Pipeline Flow

```mermaid
graph TD
    A[Code Push/PR] --> B[PR Validation]
    B --> C[Quick Feedback]
    C --> D[Main CI Pipeline]
    D --> E[Quality Gates]
    E --> F[Security Scans]
    F --> G[Deploy to Staging]
    G --> H[Production Deployment]
    H --> I[Post-Deploy Monitoring]
    
    J[Scheduled Tasks] --> K[Security Scans]
    J --> L[Performance Tests]
    J --> M[Dependency Updates]
```

## 🔄 Main CI/CD Pipeline (`ci.yml`)

### Testing Strategy

**Fast Feedback Loop** (5-10 minutes):
- Unit tests and linting
- Security scanning 
- Basic build validation

**Comprehensive Validation** (parallel, 10-15 minutes):
- Integration tests
- End-to-end tests with Docker services
- Docker image build and push

**Quality Gates** (all must pass):
- ✅ Unit tests pass
- ✅ Integration tests pass
- ✅ E2E tests pass (can be skipped via input)
- ✅ Security scan clean
- ✅ Docker image builds successfully
- ✅ Deployment manifests validate

### Environment Configuration

**Staging Environment:**
- Automatic deployment on main branch
- Full smoke testing
- Health check validation

**Production Environment:**
- Manual approval required
- Blue-green deployment capability
- Comprehensive health monitoring
- Automatic rollback on failure

## 🚀 Pull Request Validation (`pr-validation.yml`)

Provides **fast feedback** for developers with:

### Smart Change Detection
- Only runs relevant checks based on changed files
- Go files → Unit tests, linting, security
- Docker files → Container builds
- Documentation → Link checking, structure validation

### Quick Validation Checks
1. **Code Generation** - Ensures generated files are up to date
2. **Go Mod Tidy** - Validates dependency management
3. **Unit Tests** - Fast test suite execution
4. **Linting** - Code quality and style validation
5. **Security Scan** - High-severity vulnerability detection
6. **Docker Build** - Container build validation

### PR Status Comments
Automatically posts comprehensive status updates on pull requests with:
- ✅/❌ Status for each check
- Guidance for fixing issues
- Links to detailed logs

## 🔒 Security Pipeline (`security.yml`)

### Automated Security Management

**Daily Security Scans** (2 AM UTC):
- Go vulnerability scanning (`govulncheck`)
- Dependency vulnerability scanning (`nancy`)
- Container image security scanning (`trivy`)
- Static security analysis (`gosec`)

**Weekly Dependency Updates** (Monday 6 AM UTC):
- Automated dependency updates to latest patch versions
- Full test suite validation with new dependencies
- Automatic PR creation with test results
- License compliance checking

**Full Security Audit** (manual trigger):
- SBOM (Software Bill of Materials) generation
- Supply chain security validation
- SLSA provenance verification
- Comprehensive security reporting

### Security Issue Management
- Automatically creates GitHub issues for high-severity vulnerabilities
- Comments on PRs with security findings
- Maintains security reports and SBOM artifacts

## ⚡ Performance Testing (`performance.yml`)

### Performance Validation Strategy

**API Load Testing:**
- HTTP endpoint performance testing with k6
- Realistic user behavior simulation
- Multiple test scenarios (health checks, CRUD operations)
- Performance regression detection

**Database Performance Testing:**
- PostgreSQL benchmark testing with pgbench
- Query performance analysis
- Index usage statistics
- Database size and growth monitoring

**System Profiling:**
- CPU profiling with Go pprof
- Memory usage analysis
- Goroutine profiling
- Performance bottleneck identification

### Performance Baselines
- Weekly baseline establishment
- Performance regression alerts on PRs
- Historical performance tracking
- Automated performance reports

## 🚀 Deployment Pipeline (`deploy.yml`)

### Deployment Strategy

**Staging Deployment:**
- Automatic on CI completion
- Full health check validation
- Smoke test execution
- Performance baseline verification

**Production Deployment:**
- Manual approval gate
- Blue-green deployment support
- Rolling update capability
- Comprehensive health monitoring

### Rollback Capability
- Automatic rollback on failure
- Health check-based rollback triggers
- Previous version restoration
- Team notification system

### Deployment Validation
- Kubernetes manifest validation
- Helm chart linting
- Service endpoint verification
- Database migration validation

## 🛠️ Configuration & Customization

### Environment Variables

```yaml
env:
  GO_VERSION: '1.22'          # Go language version
  BAZEL_VERSION: '7.1.0'     # Bazel build system version
  REGISTRY: gcr.io            # Docker registry
  PROJECT_ID: gridtelemetry-prod  # GCP project ID
```

### Workflow Inputs

**Manual Triggers Support:**
- Skip E2E tests for faster testing
- Custom performance test parameters
- Deployment environment selection
- Security scan type selection

### Secrets Configuration

Required GitHub Secrets:
```
GOOGLE_CREDENTIALS    # GCP service account key
DOCKER_REGISTRY_TOKEN # Container registry access
DATABASE_URL          # Production database connection
MONITORING_WEBHOOK    # Slack/Teams notification webhook
```

## 📊 Monitoring & Observability

### Pipeline Metrics
- Build success/failure rates
- Test execution times
- Deployment frequency
- Mean time to recovery (MTTR)

### Artifact Management
- Test reports (30-day retention)
- Security scan results (30-day retention)
- Performance reports (90-day retention)
- Deployment artifacts (30-day retention)

### Notification System
- PR status comments
- Security issue creation
- Performance regression alerts
- Deployment status updates

## 🔧 Development Workflow

### Local Development
```bash
# Fast local validation (matches PR validation)
./build.sh quick-check

# Full CI simulation
./build.sh ci

# Performance testing locally
./build.sh test-e2e-clean
```

### PR Workflow
1. Create feature branch
2. Make changes and push
3. PR validation runs automatically (~5-10 min)
4. Address any failures
5. Request review when checks pass
6. Merge triggers full CI pipeline

### Production Deployment
1. Main branch CI must pass
2. Staging deployment succeeds
3. Manual approval for production
4. Automated blue-green deployment
5. Health checks and smoke tests
6. Automatic rollback on failure

## 🚨 Troubleshooting

### Common Issues

**Build Failures:**
- Check Bazel cache issues: Clear cache and retry
- Go module conflicts: Run `go mod tidy`
- Generated code out of sync: Run `./build.sh generate`

**Test Failures:**
- E2E test timeouts: Check Docker service health
- Database connection issues: Verify credentials
- Flaky tests: Review test isolation and cleanup

**Deployment Issues:**
- Kubernetes manifest validation: Run `kubeval` locally
- Image pull failures: Verify registry permissions
- Health check failures: Check service logs

### Getting Help

1. **Check workflow logs** in GitHub Actions tab
2. **Review build artifacts** for detailed reports
3. **Run locally** with `./build.sh ci` to reproduce issues
4. **Check service health** with monitoring dashboards

## 📈 Continuous Improvement

### Pipeline Optimization
- Regular performance baseline updates
- Dependency update automation
- Security scanning enhancements
- Test suite optimization

### Metrics-Driven Improvements
- Build time optimization
- Test reliability improvements
- Security posture enhancement
- Deployment success rate tracking

---

**Last Updated:** Generated by GridTelemetry CI/CD pipeline setup  
**Pipeline Version:** v1.0  
**Maintained By:** GridTelemetry Engineering Team