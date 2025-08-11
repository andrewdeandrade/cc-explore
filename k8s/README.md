# Kubernetes Deployment for GridTelemetry

This directory contains production-ready Kubernetes manifests for deploying GridTelemetry to Google Kubernetes Engine (GKE).

## 🚀 Quick Start

### Prerequisites

- Google Cloud SDK installed and configured
- kubectl installed
- Docker installed
- A Google Cloud project with billing enabled

### 1. Initial GCP Setup

```bash
# Set your project ID
export GOOGLE_CLOUD_PROJECT=your-project-id

# Run initial GCP setup (one-time only)
./scripts/gcp-setup.sh
```

### 2. Deploy to GKE

```bash
# Full deployment (creates cluster, builds image, deploys)
./scripts/deploy.sh deploy

# Or step by step:
./scripts/deploy.sh setup    # Create GKE cluster
./scripts/deploy.sh build    # Build and push Docker image
./scripts/deploy.sh deploy   # Deploy to Kubernetes
```

### 3. Verify Deployment

```bash
# Check status
./scripts/deploy.sh status

# View logs
./scripts/deploy.sh logs

# Run health checks
./scripts/deploy.sh health
```

## 📁 Manifest Files

### Core Components

- **`namespace.yaml`** - GridTelemetry namespace with labels
- **`secret.yaml`** - Secrets for database passwords and JWT keys
- **`configmap.yaml`** - Application and Envoy configuration
- **`rbac.yaml`** - Role-based access control configuration

### Application Services

- **`gridtelemetry-service.yaml`** - Main application deployment and service
  - 3 replicas with rolling update strategy
  - Health checks and resource limits
  - Security context with non-root user
  - Sidecar Envoy proxy container

- **`postgres.yaml`** - PostgreSQL with PostGIS deployment
  - Persistent storage with 20GB (100GB in production)
  - PostGIS spatial extensions enabled
  - Sample data initialization
  - Spatial indexes for performance

- **`redis.yaml`** - Redis cache deployment
  - Persistent storage with AOF enabled
  - Health checks and resource management

### Networking & Security

- **`ingress.yaml`** - Google Cloud Load Balancer configuration
  - Managed SSL certificates
  - Static IP address
  - Backend configuration with health checks
  - Separate domains for HTTP and gRPC

- **`network-policy.yaml`** - Network security policies
  - Restrict pod-to-pod communication
  - Allow only necessary traffic flows
  - Egress controls for external services

### Monitoring & Observability

- **`monitoring.yaml`** - Prometheus and Grafana deployment
  - Prometheus with Kubernetes service discovery
  - Grafana dashboards for visualization
  - Persistent storage for metrics
  - Auto-scraping of application metrics

### Scaling & Reliability

- **`hpa.yaml`** - Horizontal Pod Autoscaler
  - CPU-based scaling (70% threshold)
  - Memory-based scaling (80% threshold)
  - Min 3, max 10 replicas
  - Smart scaling policies

- **`pdb.yaml`** - Pod Disruption Budget
  - Ensures minimum availability during updates
  - Protects critical components during node maintenance

### Configuration Management

- **`kustomization.yaml`** - Kustomize configuration
  - Environment-specific patches
  - Secret generation
  - Common labels and image management

- **`patches/production-patches.yaml`** - Production overrides
  - Increased resource limits
  - Higher replica counts
  - Production-tuned database settings

## 🔧 Configuration

### Environment Variables

Set these before deployment:

```bash
# Required
export GOOGLE_CLOUD_PROJECT=your-project-id

# Optional (with defaults)
export GKE_CLUSTER_NAME=gridtelemetry-cluster
export GKE_REGION=us-central1
export GKE_ZONE=us-central1-c
export IMAGE_TAG=latest
export ENVIRONMENT=production
```

### Customizing for Your Environment

1. **Update Secrets** (required for production):
   ```bash
   # Generate secure passwords
   DB_PASSWORD=$(openssl rand -base64 32)
   JWT_SECRET=$(openssl rand -base64 64)
   
   # Update secret.yaml with base64 encoded values
   echo -n "$DB_PASSWORD" | base64
   echo -n "$JWT_SECRET" | base64
   ```

2. **Update Domain Names**:
   Edit `ingress.yaml` to use your domains:
   ```yaml
   - host: api.yourdomain.com
   - host: grpc.yourdomain.com
   ```

3. **Adjust Resource Limits**:
   Modify resource requests/limits in individual manifest files or `production-patches.yaml`

### DNS Configuration

After deployment, configure your DNS:

```bash
# Get the static IP
STATIC_IP=$(gcloud compute addresses describe gridtelemetry-ip --global --format="value(address)")

# Create DNS A records
api.yourdomain.com   -> $STATIC_IP
grpc.yourdomain.com  -> $STATIC_IP
```

## 🏗️ Architecture

### Service Mesh

```
Internet
    ↓
Google Cloud Load Balancer (Ingress)
    ↓
GridTelemetry Pods (3 replicas)
├── GridTelemetry Service (Go)
└── Envoy Proxy (HTTP/gRPC translation)
    ↓
┌─── PostgreSQL + PostGIS ──── Redis Cache
│
└─── Prometheus ──── Grafana
```

### Storage

- **PostgreSQL**: 20GB persistent disk (100GB in production)
- **Redis**: 5GB persistent disk for AOF persistence  
- **Prometheus**: 10GB persistent disk (50GB in production)
- **Grafana**: 5GB persistent disk for dashboards

### Security Features

- **Network Policies**: Restrict pod communication
- **RBAC**: Minimal permissions for service accounts
- **Security Context**: Non-root containers, read-only filesystems
- **Secrets Management**: Encrypted secrets in etcd
- **Pod Security Policy**: Enforce security standards

## 📊 Monitoring

### Metrics Collection

Prometheus automatically scrapes metrics from:
- GridTelemetry application (`/metrics` endpoint)
- PostgreSQL via postgres_exporter
- Redis via redis_exporter  
- Kubernetes API server
- Node metrics

### Grafana Dashboards

Access Grafana at the configured domain with default credentials:
- Username: `admin`
- Password: `admin` (change in production)

Pre-configured dashboards for:
- Application performance metrics
- Database performance and spatial query stats
- Infrastructure and node metrics
- Business metrics (sensor count, API usage)

### Alerting

Configure alerts in `monitoring.yaml`:
- High error rates
- Database connection issues
- Resource exhaustion
- Pod restart loops

## 🔄 Operations

### Deployment Commands

```bash
# Initial setup
./scripts/deploy.sh setup

# Deploy/update application
./scripts/deploy.sh deploy

# Update existing deployment
./scripts/deploy.sh update

# Rollback to previous version
./scripts/deploy.sh rollback

# Check status
./scripts/deploy.sh status

# View logs
./scripts/deploy.sh logs

# Cleanup (⚠️ deletes everything)
./scripts/deploy.sh cleanup
```

### Manual Operations

```bash
# Scale replicas
kubectl -n gridtelemetry scale deployment gridtelemetry-deployment --replicas=5

# Check HPA status
kubectl -n gridtelemetry get hpa

# Manual rollback
kubectl -n gridtelemetry rollout undo deployment/gridtelemetry-deployment

# Port forward for local testing
kubectl -n gridtelemetry port-forward svc/gridtelemetry-service 8000:8000

# Check logs for specific pod
kubectl -n gridtelemetry logs -f deployment/gridtelemetry-deployment -c gridtelemetry
```

### Database Operations

```bash
# Connect to PostgreSQL
kubectl -n gridtelemetry exec -it deployment/postgres-deployment -- psql -U gridtelemetry -d gridtelemetry

# Check PostGIS version
kubectl -n gridtelemetry exec deployment/postgres-deployment -- psql -U gridtelemetry -d gridtelemetry -c "SELECT PostGIS_Version();"

# View sensor data
kubectl -n gridtelemetry exec deployment/postgres-deployment -- psql -U gridtelemetry -d gridtelemetry -c "SELECT name, ST_AsText(location) FROM sensors LIMIT 5;"
```

## 🚨 Troubleshooting

### Common Issues

1. **Pods stuck in Pending**:
   ```bash
   kubectl -n gridtelemetry describe pod <pod-name>
   # Check for resource constraints or node capacity
   ```

2. **Database connection failures**:
   ```bash
   # Check PostgreSQL logs
   kubectl -n gridtelemetry logs deployment/postgres-deployment
   
   # Verify network policies
   kubectl -n gridtelemetry get networkpolicy
   ```

3. **Ingress not working**:
   ```bash
   # Check ingress status
   kubectl -n gridtelemetry describe ingress gridtelemetry-ingress
   
   # Verify static IP
   gcloud compute addresses describe gridtelemetry-ip --global
   ```

4. **SSL certificate issues**:
   ```bash
   # Check managed certificate status  
   kubectl -n gridtelemetry describe managedcertificate gridtelemetry-ssl-cert
   ```

### Health Checks

```bash
# Application health
kubectl -n gridtelemetry exec deployment/gridtelemetry-deployment -- curl -f http://localhost:8000/health

# Database connectivity
kubectl -n gridtelemetry exec deployment/gridtelemetry-deployment -- pg_isready -h postgres-service -p 5432

# Redis connectivity  
kubectl -n gridtelemetry exec deployment/redis-deployment -- redis-cli ping
```

### Log Analysis

```bash
# Application logs with JSON formatting
kubectl -n gridtelemetry logs deployment/gridtelemetry-deployment -c gridtelemetry | jq .

# Filter error logs
kubectl -n gridtelemetry logs deployment/gridtelemetry-deployment -c gridtelemetry | grep ERROR

# Envoy access logs
kubectl -n gridtelemetry logs deployment/gridtelemetry-deployment -c envoy
```

## 🔐 Security Best Practices

1. **Update default passwords** in `secret.yaml`
2. **Enable Pod Security Policy** in your GKE cluster
3. **Regularly update base images** and redeploy
4. **Monitor security advisories** for dependencies
5. **Use Google Cloud Security Command Center** for cluster security
6. **Enable audit logging** in GKE cluster settings
7. **Implement proper backup strategy** for persistent data

---

**📖 For complete deployment instructions, see the main [README.md](../README.md) and follow the [Developer Setup Guide](../docs/DEVELOPER_SETUP.md).**