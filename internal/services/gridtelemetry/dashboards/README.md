# GridTelemetry Service Dashboards

This directory contains Grafana dashboards specific to the GridTelemetry service. Dashboards are organized here to maintain clear separation of concerns and facilitate service-specific monitoring.

## Directory Structure

```
internal/services/gridtelemetry/dashboards/
├── README.md                    # This documentation
├── overview.json               # Main service overview dashboard
├── comprehensive.json          # Detailed service metrics dashboard  
└── kafka-producer.json         # Kafka producer metrics dashboard
```

## Dashboard Management Workflow

### Development Environment

Use the following `build.sh` commands to manage dashboards in your development environment:

```bash
# Update development Grafana with dashboards from this directory
./build.sh dashboard-update

# List all available dashboards
./build.sh dashboard-list

# Validate dashboard JSON files
./build.sh dashboard-validate
```

### Exporting Dashboards from Grafana

If you make changes to dashboards through the Grafana UI, export them back to this directory:

```bash
# Export all GridTelemetry dashboards from running Grafana
./build.sh dashboard-export

# List dashboards available for export
./build.sh dashboard-export list
```

### Manual Dashboard Management

You can also use the scripts directly:

```bash
# Update development dashboards
./docker/scripts/update-dev-dashboards.sh

# Export dashboards from Grafana
./docker/scripts/export-dashboards.sh

# Validate dashboard files
./docker/scripts/update-dev-dashboards.sh validate
```

## Dashboard Provisioning

Dashboards are automatically provisioned to Grafana through:

1. **Service Directory**: This directory contains the source-of-truth dashboard definitions
2. **Grafana Volume Mount**: Dashboards are copied to `/var/lib/grafana/dashboards` in the container
3. **Grafana Provisioning**: Configuration in `docker/grafana/provisioning/dashboards/dashboard-config.yml`

### Provisioning Configuration

```yaml
providers:
  - name: 'gridtelemetry-service'
    orgId: 1
    folder: 'GridTelemetry Service'
    folderUid: 'gridtelemetry-service'
    type: file
    disableDeletion: false
    editable: true
    updateIntervalSeconds: 10
    allowUiUpdates: true
    options:
      path: /var/lib/grafana/dashboards
```

## Dashboard Naming Convention

- **overview.json**: Main service overview with key metrics
- **comprehensive.json**: Detailed service metrics and diagnostics
- **kafka-producer.json**: Kafka producer-specific metrics
- Use lowercase with hyphens for additional dashboards (e.g., `database-metrics.json`)

## Development Workflow

1. **Make Dashboard Changes**: Edit dashboards through Grafana UI or modify JSON files directly
2. **Export Changes**: Use `./build.sh dashboard-export` to save UI changes back to files
3. **Validate**: Use `./build.sh dashboard-validate` to ensure JSON validity
4. **Update Development**: Use `./build.sh dashboard-update` to sync changes to Grafana
5. **Commit**: Add dashboard changes to version control

## Production Deployment

For production environments:

1. Dashboard files in this directory are the source of truth
2. Use CI/CD pipelines to deploy dashboards to production Grafana instances
3. Production Grafana should be configured to provision dashboards from these files
4. Consider using Grafana's folder structure for better organization

## Dashboard Standards

### Required Fields
- `title`: Descriptive dashboard title
- `panels`: Array of visualization panels
- `tags`: Include `["gridtelemetry", "service"]` for consistency
- `uid`: Unique identifier for the dashboard

### Recommended Practices
- Use consistent time ranges (default: last 1 hour)
- Include service health indicators on overview dashboards
- Use RED method metrics (Rate, Errors, Duration) for service panels
- Add helpful descriptions to panels and variables
- Use consistent color schemes and themes

### Metrics Labels
Ensure panels use consistent metric labels:
- `service="gridtelemetry"`
- `version` for service version
- `environment` for deployment environment
- `method` and `endpoint` for HTTP metrics
- `operation` and `table` for database metrics

## Troubleshooting

### Dashboard Not Loading
1. Check JSON validity: `./build.sh dashboard-validate`
2. Verify Grafana is running: `docker-compose ps grafana`
3. Check Grafana logs: `docker-compose logs grafana`
4. Restart Grafana: `docker-compose restart grafana`

### Export Not Working
1. Ensure Grafana is accessible: `curl http://localhost:3000/api/health`
2. Check credentials in export script (default: admin/admin)
3. Verify dashboard has `gridtelemetry` tag or title contains "GridTelemetry"

### Provisioning Issues
1. Check volume mounts in `docker-compose.yaml`
2. Verify provisioning config: `docker/grafana/provisioning/dashboards/dashboard-config.yml`
3. Check Grafana provisioning logs in container

## Resources

- [Grafana Dashboard Documentation](https://grafana.com/docs/grafana/latest/dashboards/)
- [Grafana Provisioning](https://grafana.com/docs/grafana/latest/administration/provisioning/)
- [Prometheus Metrics](https://prometheus.io/docs/concepts/metric_types/)
- [GridTelemetry Metrics Documentation](../../../docs/ARCHITECTURE.md#observability-and-monitoring)