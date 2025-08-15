# GridTelemetry Performance Testing

This directory contains k6 load testing infrastructure for the GridTelemetry API.

## Quick Start

```bash
# Install k6 (if not already installed)
./tools/install-tools.sh

# Run a quick smoke test
./build.sh perf-smoke

# Run a standard load test
./build.sh perf-load

# Run stress test to find limits
./build.sh perf-stress

# View recent results
./build.sh perf-results
```

## Test Scenarios

### Smoke Test (`perf-smoke`)
- **Duration:** 10 seconds
- **Virtual Users:** 2
- **Purpose:** Quick functionality verification
- **Use When:** Validating basic API functionality after changes

### Load Test (`perf-load`)
- **Duration:** 1 minute
- **Virtual Users:** 10
- **Purpose:** Standard development performance validation
- **Use When:** Regular development workflow, CI/CD

### Stress Test (`perf-stress`)
- **Duration:** 3 minutes
- **Virtual Users:** 50 (ramped)
- **Purpose:** Find performance breaking points
- **Use When:** Capacity planning, before major releases

### Spike Test (`perf-spike`)
- **Duration:** 2 minutes
- **Virtual Users:** 100 (sudden spikes)
- **Purpose:** Test handling of sudden traffic increases
- **Use When:** Validating autoscaling, load balancer behavior

### Endurance Test (`perf-endurance`)
- **Duration:** 10 minutes
- **Virtual Users:** 20
- **Purpose:** Long-running stability and memory leak detection
- **Use When:** Before production deployments, investigating stability issues

## Custom Tests

Run custom tests with environment variables:

```bash
# Custom VUs and duration
PERF_VUS=25 PERF_DURATION=5m ./build.sh perf-custom

# Test against different environment
BASE_URL=https://staging.gridtelemetry.com ./performance/run-performance-tests.sh --scenario load
```

## Test Structure

The k6 script tests these API endpoints with realistic weight distribution:

- **Health Check (20%)** - `/health` - Basic service health
- **API Health (15%)** - `/api/v1/health` - API-specific health
- **Create Sensor (25%)** - `POST /api/v1/sensors` - Database writes
- **Get Sensor (30%)** - `GET /api/v1/sensors/{id}` - Database reads
- **List Sensors (10%)** - `GET /api/v1/sensors` - Database queries

## Performance Thresholds

Default performance expectations:

- **Response Time:** 95th percentile < 500ms, Average < 200ms
- **Error Rate:** < 1%
- **Success Rate:** > 99%
- **Health Endpoints:** < 100ms response time

## Results

Test results are saved in `performance/results/` with timestamps:

```
performance/results/
├── 20240815_143022_load_summary.json
├── 20240815_142033_smoke_summary.json
└── 20240815_141244_stress_results.json
```

Each result file contains:
- Request statistics (total, rate, success/failure)
- Response time metrics (avg, min, max, percentiles)
- Error details and rates
- Data transfer statistics

## CI/CD Integration

Performance tests are integrated into GitHub Actions:

- **Pull Requests:** Smoke tests for quick validation
- **Main Branch:** Load tests for comprehensive validation
- **Weekly:** Baseline establishment and trend analysis
- **Manual:** Full performance suite with custom parameters

## Configuration

Performance test behavior is configured in:

- `performance-config.yaml` - Test scenarios and thresholds
- `k6-load-test.js` - Test implementation and logic
- `run-performance-tests.sh` - Test runner with options

## Troubleshooting

### Service Not Running
```bash
# Start services automatically
./build.sh perf-load  # Automatically starts services if needed

# Or start manually first
./build.sh docker-up
./build.sh perf-load
```

### k6 Not Found
```bash
# Install k6 and other tools
./tools/install-tools.sh
```

### Poor Performance
1. Check if database is properly initialized
2. Verify adequate system resources
3. Check Docker container resource limits
4. Review database connection pool settings

### High Error Rates
1. Check service logs: `docker-compose logs gridtelemetry-service`
2. Verify database connectivity
3. Check for timeout issues in configuration
4. Review database RLS policies for tenancy setup

## Baseline Management

Performance baselines are tracked for regression detection:

- **Development:** Local baseline for comparison
- **CI/CD:** Automated baseline updates on schedule
- **Production:** Separate baseline for production environment

## Integration with Monitoring

Performance tests integrate with:

- **Prometheus:** Metrics export for long-term storage
- **Grafana:** Dashboard visualization of trends
- **GitHub:** PR comments with performance results
- **Alerts:** Notification on significant regressions

## Advanced Usage

### Load Testing Patterns

```bash
# Stress test with custom ramp-up
./performance/run-performance-tests.sh --scenario stress --vus 100 --duration 5m

# Endurance test for memory leak detection
./performance/run-performance-tests.sh --scenario endurance --duration 30m

# Production-like load test
BASE_URL=https://api.gridtelemetry.com ./performance/run-performance-tests.sh --scenario load
```

### Result Analysis

```bash
# View detailed results
jq . performance/results/latest_summary.json

# Extract key metrics
jq '.metrics.http_req_duration' performance/results/latest_summary.json

# Compare multiple results
./scripts/compare-performance-results.sh results1.json results2.json
```

## Best Practices

1. **Run Tests Consistently:** Use same environment and data state
2. **Monitor Resources:** Check CPU/memory during tests
3. **Clean State:** Start with fresh database state when possible
4. **Realistic Data:** Use production-like data volumes and patterns
5. **Gradual Increases:** Ramp up load gradually to find limits
6. **Multiple Runs:** Run tests multiple times for consistency
7. **Document Changes:** Note configuration changes affecting performance

## Contributing

When adding new performance tests:

1. Update scenario configurations in `performance-config.yaml`
2. Add new test functions to `k6-load-test.js`
3. Update help text and documentation
4. Ensure new tests have appropriate thresholds
5. Test locally before committing
