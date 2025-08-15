# Google Secret Manager Integration

This document describes how GridTelemetry integrates with Google Cloud Secret Manager for secure credential management in production environments.

## Overview

The GridTelemetry application supports two modes for credential management:

1. **Environment Variables** (development/testing) - Credentials provided via environment variables or config files
2. **Google Secret Manager** (production) - Credentials retrieved securely from Google Cloud Secret Manager

## Configuration

### Environment Variable Mode (Default)
```yaml
data:
  database:
    driver: postgres
    source: "${DATA_DATABASE_SOURCE}"
    use_secrets_manager: false
```

### Secret Manager Mode (Production)
```yaml
data:
  database:
    driver: postgres
    use_secrets_manager: true
    host: "${DATABASE_HOST:postgres}"
    port: "${DATABASE_PORT:5432}"
    database: "${DATABASE_NAME:gridtelemetry}"
    user_secret: "gridtelemetry-db-user"
    password_secret: "gridtelemetry-db-password"

secrets_manager:
  project_id: "${GOOGLE_CLOUD_PROJECT}"
  environment: "production"
  # service_account_path: "/path/to/service-account.json"  # Optional
```

## Secret Names and Values

The following secrets should be created in Google Secret Manager:

| Secret Name | Description | Example Value |
|-------------|-------------|---------------|
| `gridtelemetry-db-user` | Database username | `gridtelemetry_service` |
| `gridtelemetry-db-password` | Database password | `generated-secure-password` |
| `gridtelemetry-admin-password` | Admin interface password | `generated-admin-password` |
| `gridtelemetry-jwt-secret` | JWT signing secret | `base64-encoded-secret` |
| `gridtelemetry-api-key` | API authentication key | `generated-api-key` |

## Setup Instructions

### 1. Install Google Cloud CLI
```bash
# Install gcloud CLI if not already installed
curl https://sdk.cloud.google.com | bash
gcloud auth login
gcloud config set project YOUR_PROJECT_ID
```

### 2. Create Secrets Using Our Script
```bash
# Set up environment
export GOOGLE_CLOUD_PROJECT=your-project-id
export ENVIRONMENT=production

# Create secrets in Google Secret Manager
./scripts/setup-secrets.sh create

# Update secrets with secure values
./scripts/setup-secrets.sh update

# Test secret access
./scripts/setup-secrets.sh test
```

### 3. Set up IAM Permissions

For GKE deployment, create a service account and grant appropriate permissions:

```bash
# Create service account for Secret Manager access
gcloud iam service-accounts create gridtelemetry-secrets \
    --description="Service account for GridTelemetry secret access" \
    --display-name="GridTelemetry Secrets"

# Grant Secret Manager access
gcloud projects add-iam-policy-binding YOUR_PROJECT_ID \
    --member="serviceAccount:gridtelemetry-secrets@YOUR_PROJECT_ID.iam.gserviceaccount.com" \
    --role="roles/secretmanager.secretAccessor"

# For GKE Workload Identity
gcloud iam service-accounts add-iam-policy-binding \
    --role roles/iam.workloadIdentityUser \
    --member "serviceAccount:YOUR_PROJECT_ID.svc.id.goog[gridtelemetry/external-secrets-sa]" \
    gridtelemetry-secrets@YOUR_PROJECT_ID.iam.gserviceaccount.com
```

## Kubernetes Deployment with External Secrets

For production Kubernetes deployments, use the External Secrets Operator to automatically sync secrets:

### 1. Install External Secrets Operator
```bash
helm repo add external-secrets https://charts.external-secrets.io
helm install external-secrets external-secrets/external-secrets -n external-secrets --create-namespace
```

### 2. Apply External Secrets Configuration
```bash
# Apply the external secrets configuration
kubectl apply -f k8s/external-secrets.yaml

# Verify secrets are synced
kubectl get externalsecrets -n gridtelemetry
kubectl get secrets -n gridtelemetry
```

## Security Best Practices

### 1. Least Privilege Access
- Grant only `roles/secretmanager.secretAccessor` role, not broader permissions
- Use separate service accounts for different environments
- Implement resource-level IAM conditions when possible

### 2. Secret Rotation
```bash
# Update a secret with new value
echo -n "new-password" | gcloud secrets versions add gridtelemetry-db-password --data-file=-

# Restart deployment to pick up new secret
kubectl rollout restart deployment/gridtelemetry-deployment -n gridtelemetry
```

### 3. Auditing
- Enable Cloud Audit Logs for Secret Manager
- Monitor secret access patterns
- Set up alerts for unusual access

## Development vs Production

### Development Environment
```bash
# Use environment variables for local development
export DATABASE_SERVICE_URL="postgres://user:password@localhost:5432/gridtelemetry"
export DATA_DATABASE_SOURCE="postgres://user:password@localhost:5432/gridtelemetry"
```

### Production Environment
```bash
# Set only configuration, secrets come from Secret Manager
export GOOGLE_CLOUD_PROJECT="your-production-project"
export DATABASE_HOST="your-db-host"
export DATABASE_PORT="5432"
export DATABASE_NAME="gridtelemetry"
```

## Troubleshooting

### Secret Access Issues
```bash
# Test if you can access secrets manually
gcloud secrets versions access latest --secret="gridtelemetry-db-user"

# Check IAM permissions
gcloud projects get-iam-policy YOUR_PROJECT_ID \
    --flatten="bindings[].members" \
    --format="table(bindings.role)" \
    --filter="bindings.members:serviceAccount:gridtelemetry-secrets@YOUR_PROJECT_ID.iam.gserviceaccount.com"
```

### Application Logs
```bash
# Check application logs for secret manager errors
kubectl logs deployment/gridtelemetry-deployment -n gridtelemetry | grep -i "secret"
```

### External Secrets Operator Issues
```bash
# Check external secrets status
kubectl describe externalsecret gridtelemetry-database-credentials -n gridtelemetry

# Check external secrets operator logs
kubectl logs -l app.kubernetes.io/name=external-secrets -n external-secrets
```

## Migration from Environment Variables

1. **Set up Secret Manager** with existing credential values
2. **Update configuration** to enable `use_secrets_manager: true`
3. **Test in staging** environment first
4. **Deploy to production** with gradual rollout
5. **Remove environment variables** from deployment once confirmed working

## Code Integration

The secrets manager is integrated at the database gateway level:

```go
// Example usage in gateway
if config.Database.UseSecretsManager {
    secretsManager, err := secrets.NewManager(ctx, secretsConfig)
    if err != nil {
        return nil, fmt.Errorf("failed to create secrets manager: %w", err)
    }

    connectionString, err := secretsManager.BuildDatabaseURL(
        ctx,
        config.Database.Host,
        config.Database.Port,
        config.Database.Database,
        config.Database.UserSecret,
        config.Database.PasswordSecret,
    )
}
```

## Future Enhancements

- [ ] Support for secret versioning and rollback
- [ ] Automatic secret rotation
- [ ] Integration with HashiCorp Vault
- [ ] Secret caching with TTL
- [ ] Encrypted secret storage for development
