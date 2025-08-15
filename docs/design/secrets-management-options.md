# Secrets Management Options: Development/Production Parity Analysis

**Date:** August 15, 2025
**Context:** Evaluating options for achieving dev/prod parity in secrets management
**Current State:** Development uses env vars, production uses Google Secret Manager

## Executive Summary

This document evaluates options for achieving development/production parity in secrets management. Currently, there's a mismatch between development (environment variables) and production (Google Secret Manager) that could lead to integration issues and different behaviors between environments.

## Current Architecture

**Development:**
- Secrets stored in `.env` files
- Environment variables loaded by containers
- No rotation, versioning, or advanced features
- Simple but lacks production patterns

**Production:**
- Google Secret Manager for secret storage
- IAM-based access control
- Automatic encryption and versioning
- Integrated audit logging

**Gap:** Different APIs, access patterns, and operational characteristics between environments.

## Option 1: HashiCorp Vault

### Overview
Full-featured secrets management platform that can run locally for development and provides enterprise-grade capabilities.

### Capabilities
- **Secret Types:** Static secrets, dynamic secrets (database credentials, API keys), encryption as a service
- **Auth Methods:** Multiple authentication backends (LDAP, Kubernetes, AWS IAM, GitHub)
- **Advanced Features:** PKI Certificate Authority, lease management, secret versioning with rollback
- **Architecture:** Self-hosted, pluggable storage backends, multi-cloud support

### Pros
- ✅ **Production-grade features** - Dynamic secrets, automatic rotation, comprehensive audit
- ✅ **Development simplicity** - Docker container with dev mode for local development
- ✅ **Multi-cloud portability** - Not vendor-locked to any cloud provider
- ✅ **Familiar patterns** - Token-based auth similar to many enterprise systems
- ✅ **Extensive ecosystem** - Integrations with Kubernetes, Terraform, CI/CD tools
- ✅ **Fine-grained access control** - Policy-based permissions with complex conditions

### Cons
- ❌ **High operational overhead** - Requires clustering, backup, monitoring, upgrades for production
- ❌ **Complexity** - Steep learning curve, many concepts (policies, tokens, engines, auth methods)
- ❌ **Infrastructure requirements** - Need 3+ node cluster for production HA
- ❌ **Different from production** - If using GCP Secret Manager in prod, introduces API differences
- ❌ **Resource intensive** - More compute and storage requirements than managed solutions

### Implementation Approach
```yaml
# docker-compose.yaml addition
vault:
  image: vault:1.15
  container_name: gridtelemetry-vault
  environment:
    VAULT_DEV_ROOT_TOKEN_ID: dev-root-token
    VAULT_DEV_LISTEN_ADDRESS: 0.0.0.0:8200
  ports:
    - "8200:8200"
  cap_add:
    - IPC_LOCK
```

## Option 2: Google Secret Manager (Full Parity)

### Overview
Use Google Secret Manager in both development and production environments for complete parity.

### Sub-option 2A: Secret Manager Emulator
- **Local emulator** - Google provides local Secret Manager emulator
- **Same API** - Identical client libraries and access patterns
- **Zero operational overhead** - Just another container in development

### Sub-option 2B: Shared GCP Project for Development
- **Real Secret Manager** - Use actual Secret Manager with development project
- **Perfect parity** - Identical to production in every way
- **IAM integration** - Same authentication patterns as production

### Pros
- ✅ **Perfect API parity** - Identical client libraries and access patterns
- ✅ **Zero learning curve** - Team already knows Secret Manager patterns
- ✅ **Simple mental model** - Only one secrets system to understand
- ✅ **Google-maintained** - Emulator kept in sync with production service
- ✅ **Minimal complexity** - Fewer moving parts in development setup
- ✅ **Natural GCP integration** - Works seamlessly with other GCP services

### Cons
- ❌ **GCP vendor lock-in** - Ties development environment to Google Cloud
- ❌ **Limited features** - No dynamic secrets, advanced auth methods, or encryption services
- ❌ **Network dependency** - Emulator or real service requires connectivity
- ❌ **Cost considerations** - Real Secret Manager usage has costs (minimal for dev)

### Implementation Approach
```yaml
# Using emulator
secret-manager-emulator:
  image: gcr.io/google.com/cloudsdktool/cloud-sdk:latest
  command: gcloud beta emulators secretmanager start --host-port=0.0.0.0:8080
  ports:
    - "8080:8080"
```

## Option 3: External Secrets Operator (ESO)

### Overview
Kubernetes-native secret management that supports multiple backends, allowing backend switching without code changes.

### Capabilities
- **Multiple backends** - Vault, AWS Secrets Manager, Azure Key Vault, local files
- **Kubernetes-native** - CRDs and operators for secret management
- **Backend abstraction** - Same API regardless of secret store backend
- **Automatic sync** - Keeps Kubernetes secrets in sync with external stores

### Pros
- ✅ **Backend flexibility** - Can switch from local files (dev) to Secret Manager (prod)
- ✅ **Kubernetes-native** - Matches your production Kubernetes direction
- ✅ **Same API patterns** - Consistent across environments despite different backends
- ✅ **Gradual migration** - Can start simple and add complexity over time
- ✅ **Industry standard** - CNCF project with broad adoption

### Cons
- ❌ **Kubernetes dependency** - Requires Kubernetes even in development
- ❌ **Additional complexity** - Another operator to manage and understand
- ❌ **Learning curve** - Need to understand ESO concepts and CRDs
- ❌ **Debugging complexity** - More layers between app and secrets

## Option 4: Unified Abstraction Layer

### Overview
Create a simple Go interface that abstracts secret retrieval, with different implementations for development and production.

### Implementation
```go
type SecretManager interface {
    GetSecret(ctx context.Context, name string) (string, error)
    GetSecretVersion(ctx context.Context, name, version string) (string, error)
}

// Development implementation using env vars
type EnvSecretManager struct{}

// Production implementation using GCP Secret Manager
type GCPSecretManager struct{}
```

### Pros
- ✅ **Minimal complexity** - Simple interface, easy to understand
- ✅ **Same application code** - Identical secret access patterns
- ✅ **No additional infrastructure** - Leverages existing systems
- ✅ **Easy testing** - Can mock the interface for unit tests
- ✅ **Gradual evolution** - Can enhance implementations independently

### Cons
- ❌ **Custom code** - Need to maintain abstraction layer
- ❌ **Limited features** - Only supports common denominator of features
- ❌ **Potential leaks** - Abstraction may not hide all implementation details

## Comparison Matrix

| Criteria | Vault | Secret Manager | ESO | Abstraction Layer |
|----------|--------|----------------|-----|------------------|
| **Dev/Prod Parity** | Medium | High | High | Medium |
| **Operational Overhead** | High | Low | Medium | Low |
| **Feature Richness** | High | Medium | Medium | Low |
| **Learning Curve** | High | Low | Medium | Low |
| **Vendor Lock-in** | None | High | Low | None |
| **Setup Complexity** | High | Low | Medium | Low |
| **Long-term Flexibility** | High | Low | High | Medium |

## Recommendations by Priority

### High Priority: Development Velocity
**Recommendation:** Option 4 (Abstraction Layer) or Option 2A (Secret Manager Emulator)
- Minimal disruption to current development workflow
- Quick to implement and validate
- Low risk of breaking existing development processes

### High Priority: Production Parity
**Recommendation:** Option 2A (Secret Manager Emulator)
- Perfect API compatibility with production
- Catches integration issues early
- Minimal operational complexity

### High Priority: Future Flexibility
**Recommendation:** Option 1 (Vault) or Option 3 (ESO)
- Not locked into any specific cloud provider
- Rich feature set for evolving requirements
- Industry-standard approach

## Decision Factors

### Favor Secret Manager if:
- Long-term commitment to GCP
- Team values simplicity and reliability over flexibility
- Secrets are mostly static (database passwords, API keys)
- Want minimal operational overhead

### Favor Vault if:
- Need advanced features (dynamic secrets, PKI, encryption services)
- Want multi-cloud portability
- Have DevOps expertise for infrastructure management
- Complex secret workflows and rotation requirements
- **Operating in airgapped/disconnected environments** (see Airgapped Environments section)

### Favor ESO if:
- Committed to Kubernetes-native approaches
- Want flexibility to change backends later
- Need to support multiple environments with different backends

### Favor Abstraction Layer if:
- Want to start simple and evolve over time
- Current approach works but just needs better parity
- Team prefers minimal external dependencies

## Airgapped/Disconnected Environments

### Overview
Airgapped environments are isolated networks with no external internet connectivity, commonly required for:
- **High-security deployments** (government, defense, financial institutions)
- **Regulatory compliance** (HIPAA, FedRAMP, SOC2 Type II)
- **Edge computing** (remote locations, ships, aircraft)
- **Hybrid cloud** scenarios with strict data residency requirements

### Why Vault Excels in Airgapped Environments

#### Self-Contained Operation
- **No external dependencies** - Vault runs entirely within your network perimeter
- **Local storage backends** - Can use local PostgreSQL, Consul, or integrated storage
- **Offline operation** - Once configured, operates without internet connectivity
- **Air-gapped updates** - Can be updated via offline package management

#### Enterprise Features for Isolated Networks
```yaml
# Airgapped Vault Configuration Example
vault:
  storage:
    postgresql:
      connection_url: "postgres://vault:password@postgres-primary:5432/vault"
      ha_enabled: true
      lock_table: "vault_ha_locks"

  cluster:
    # Internal cluster communication
    cluster_addr: "https://vault-1.internal:8201"
    api_addr: "https://vault-1.internal:8200"

  # PKI for internal certificate management
  pki:
    root_ca_ttl: "87600h"  # 10 years
    intermediate_ca_ttl: "8760h"  # 1 year

  # Dynamic secrets for internal databases
  database:
    postgresql:
      connection_url: "{{username}}:{{password}}@postgres:5432/app"
      username_template: "app_user_{{unix_time}}"
      password_policy: "airgapped_policy"
```

#### Security Benefits in Airgapped Networks
- **Internal PKI Certificate Authority** - Issue and manage certificates without external CAs
- **Dynamic credential generation** - Create database/service credentials on-demand
- **Zero-trust internal networking** - Every service authenticates through Vault
- **Comprehensive audit trails** - All secret access logged locally
- **Encryption-as-a-Service** - Encrypt application data using Vault's transit engine

#### Operational Advantages
```bash
# Vault operations in airgapped environment
# 1. Database credential rotation without external dependencies
vault write database/rotate-root/postgresql-prod

# 2. Internal certificate issuance
vault write pki/issue/internal-services common_name=gridtelemetry.internal ttl=8760h

# 3. Application secret encryption
vault write transit/encrypt/app-data plaintext=$(base64 <<< "sensitive data")

# 4. Policy-based secret access
vault policy write app-policy - <<EOF
path "secret/data/gridtelemetry/*" {
  capabilities = ["read"]
}
path "database/creds/app-user" {
  capabilities = ["read"]
}
EOF
```

### Why Other Solutions Struggle in Airgapped Environments

#### Google Secret Manager
- **Cloud dependency** - Requires internet connectivity to Google Cloud APIs
- **No local emulator for production** - Emulator not suitable for production workloads
- **External PKI dependency** - Cannot issue certificates without external CA connectivity
- **Limited offline capabilities** - Most advanced features require cloud connectivity

#### External Secrets Operator (ESO)
- **Image pull requirements** - Needs container registry access for updates
- **Backend limitations** - Many supported backends require external connectivity
- **Kubernetes complexity** - Additional operational burden in airgapped k8s clusters
- **Update complexity** - Requires coordinated updates across multiple components

#### Abstraction Layer
- **Limited functionality** - Cannot provide advanced features like dynamic secrets or PKI
- **Manual secret management** - Still requires manual processes for secret rotation
- **No central audit** - Difficult to track secret access across distributed systems

### Airgapped Deployment Architecture

```yaml
# Complete airgapped secrets infrastructure
version: '3.8'
services:
  # Vault cluster for secrets management
  vault-1:
    image: vault:1.15-enterprise  # Use enterprise for advanced features
    environment:
      VAULT_LOCAL_CONFIG: |
        storage "postgresql" {
          connection_url = "postgres://vault:vault@postgres:5432/vault_storage"
          ha_enabled = true
        }
        cluster_addr = "https://vault-1:8201"
        api_addr = "https://vault-1:8200"
        ui = true

  vault-2:
    image: vault:1.15-enterprise
    # ... similar config for HA

  vault-3:
    image: vault:1.15-enterprise
    # ... similar config for HA

  # Internal PostgreSQL for Vault storage and app data
  postgres:
    image: postgres:15-alpine
    environment:
      POSTGRES_MULTIPLE_DATABASES: vault_storage,gridtelemetry
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: secure_password
    volumes:
      - postgres_data:/var/lib/postgresql/data
      - ./scripts:/docker-entrypoint-initdb.d

  # GridTelemetry service with Vault integration
  gridtelemetry:
    image: gridtelemetry:latest
    environment:
      VAULT_ADDR: https://vault-1:8200
      VAULT_TOKEN_FILE: /vault/secrets/token
      DATABASE_VAULT_PATH: database/creds/gridtelemetry-rw
    volumes:
      - vault_secrets:/vault/secrets
    depends_on:
      - vault-1
      - postgres

volumes:
  postgres_data:
  vault_secrets:
```

### Migration Strategy for Airgapped Environments

#### Phase 1: Infrastructure Setup
1. **Deploy Vault cluster** in airgapped network
2. **Configure storage backend** (PostgreSQL recommended for reliability)
3. **Initialize and unseal** Vault cluster
4. **Set up internal PKI** for certificate management

#### Phase 2: Secret Migration
1. **Export existing secrets** from current systems
2. **Import into Vault** using secure transfer methods
3. **Configure dynamic secret engines** for databases and services
4. **Test secret rotation** and access patterns

#### Phase 3: Application Integration
1. **Update applications** to use Vault APIs
2. **Deploy Vault agents** on application nodes for caching
3. **Configure authentication methods** (Kubernetes, LDAP, etc.)
4. **Implement monitoring and alerting**

#### Phase 4: Advanced Features
1. **Enable encryption-as-a-service** for application data
2. **Set up automated secret rotation** workflows
3. **Configure comprehensive audit logging**
4. **Implement disaster recovery procedures**

### Cost-Benefit Analysis for Airgapped Vault

#### Initial Costs
- **Infrastructure setup** - 3-node cluster + storage
- **Learning curve** - Team training on Vault operations
- **Migration effort** - Moving from current secret management
- **Operational tooling** - Monitoring, backup, recovery systems

#### Long-term Benefits
- **Reduced security risk** - No external dependencies or attack vectors
- **Compliance advantages** - Meets strict regulatory requirements
- **Operational efficiency** - Automated secret rotation and management
- **Scalability** - Supports growing number of services and secrets
- **Feature richness** - Dynamic secrets, PKI, encryption services

#### ROI Factors
- **Security incident prevention** - High-value in regulated industries
- **Compliance audit efficiency** - Faster audits with comprehensive logging
- **Developer productivity** - Automated secret management reduces manual work
- **Infrastructure consolidation** - Single system for all secret management needs

### Recommendations for Airgapped Scenarios

#### Immediate (0-3 months)
1. **Proof of Concept** - Deploy Vault in test airgapped environment
2. **Team training** - Vault fundamentals and operational procedures
3. **Security review** - Validate Vault configuration meets security requirements
4. **Migration planning** - Detailed plan for secret and application migration

#### Medium-term (3-12 months)
1. **Production deployment** - Full Vault cluster in production airgapped network
2. **Application integration** - Migrate critical applications to use Vault
3. **Advanced features** - Enable dynamic secrets and internal PKI
4. **Operational procedures** - Backup, recovery, monitoring, and alerting

#### Long-term (12+ months)
1. **Feature expansion** - Encryption-as-a-Service, advanced auth methods
2. **Cross-environment** - Extend to multiple airgapped networks if needed
3. **Automation** - Full automated secret lifecycle management
4. **Integration** - Connect with other internal systems and workflows

## Implementation Considerations

### Security
- **Principle of least privilege** - Regardless of solution, limit secret access
- **Audit logging** - Ensure all secret access is logged and monitored
- **Encryption in transit/rest** - All solutions should encrypt secrets
- **Secret rotation** - Plan for regular secret rotation procedures

### Operational
- **Backup and recovery** - How to backup and restore secrets
- **High availability** - How to handle secret store outages
- **Monitoring** - Health checks and alerting for secret store
- **Documentation** - Clear runbooks for secret management operations

### Development Experience
- **Local setup time** - How long to get secrets working locally
- **Debugging** - How to troubleshoot secret access issues
- **Testing** - How to handle secrets in automated tests
- **Onboarding** - How quickly new developers can understand the system

## Next Steps

1. **Proof of Concept** - Implement Secret Manager emulator locally to test parity
2. **Team Discussion** - Review options with team to understand preferences
3. **Risk Assessment** - Evaluate what happens if chosen solution has issues
4. **Migration Planning** - How to transition from current env var approach
5. **Decision Timeline** - When decision needs to be made based on development schedule

## Related Documents

- `docs/SECRETS_MANAGER_INTEGRATION.md` - Current Secret Manager implementation
- `scripts/generate-all-credentials.sh` - Current credential generation system
- `internal/services/gridtelemetry/gateways/sensor_gateway.go` - Database credential usage

---

**Decision Status:** Under evaluation
**Next Review:** To be scheduled with team
**Document Maintainer:** GridTelemetry Engineering Team
