# GridTelemetry Service Architecture

This document provides a comprehensive overview of all services in the GridTelemetry Docker stack, their purposes, security considerations, and deployment recommendations for different environments.

## Service Overview

| Service | Purpose | Production Required | Security Risk | Management Network |
|---------|---------|-------------------|---------------|-------------------|
| `gridtelemetry-service` | Core GPS sensor management API | ✅ **REQUIRED** | 🔒 **HIGH** | No |
| `postgres` | Primary database with PostGIS | ✅ **REQUIRED** | 🔒 **HIGH** | No |
| `kafka` | Event streaming and logging | ✅ **REQUIRED** | 🟡 **MEDIUM** | No |
| `zookeeper` | Kafka coordination service | ✅ **REQUIRED** | 🟡 **MEDIUM** | No |
| `prometheus` | Metrics collection and storage | 🟡 **RECOMMENDED** | 🟡 **MEDIUM** | Yes |
| `jaeger` | Distributed tracing | 🟡 **RECOMMENDED** | 🟡 **MEDIUM** | Yes |
| `node-exporter` | Host system metrics | 🟡 **OPTIONAL** | 🟢 **LOW** | Yes |
| `grafana` | Observability dashboards | ❌ **OPTIONAL** | 🔒 **HIGH** | **Yes** |
| `adminer` | Database management UI | ❌ **DEV ONLY** | 🔴 **CRITICAL** | **Yes** |
| `kafka-ui` | Kafka management interface | ❌ **DEV ONLY** | 🔒 **HIGH** | **Yes** |
| `kafka-init` | One-time Kafka topic setup | 🔧 **INIT ONLY** | 🟢 **LOW** | No |

---

## Core Production Services

These services are **essential** for the GridTelemetry system to function and must be deployed in production.

### 🚀 gridtelemetry-service
**Purpose**: Main GPS sensor management service providing gRPC and HTTP REST APIs

**Key Features**:
- GPS sensor CRUD operations with spatial queries
- Multi-tenant architecture with row-level security
- Prometheus metrics exposure on port 8000
- gRPC API on port 9000, HTTP API via Envoy

**Production Requirements**:
- ✅ **Required in production**
- 🔒 **High security risk** - primary attack surface
- 🌐 **Internet-facing** - main API endpoints
- 📊 **Exposes metrics** at `/metrics` endpoint

**Security Considerations**:
- Implements comprehensive input validation and authentication
- Uses secure multi-tenant data isolation
- Monitor for suspicious API usage patterns
- Regular security updates critical

---

### 🐘 postgres
**Purpose**: Primary database with PostGIS spatial extensions

**Key Features**:
- PostgreSQL 15 with PostGIS 3.3 for spatial queries
- Multi-tenant row-level security (RLS)
- SSL/TLS encryption for client connections
- Automated backups and point-in-time recovery

**Production Requirements**:
- ✅ **Required in production**
- 🔒 **High security risk** - contains all business data
- 🔐 **Internal network only** - never expose to internet
- 💾 **Persistent storage** via `postgres_data` volume

**Security Considerations**:
- Contains all sensor data and tenant information
- Implements row-level security for tenant isolation
- Regular security patches essential
- Database backups must be encrypted

---

### 📨 kafka
**Purpose**: Event streaming platform for logs, metrics, and sensor events

**Key Features**:
- Handles 4 topic types: logs, sensor-events, audit, metrics
- Asynchronous processing and event-driven architecture
- Data retention: 7-90 days depending on topic type
- Compression: snappy/lz4/gzip based on data type

**Production Requirements**:
- ✅ **Required in production**
- 🟡 **Medium security risk** - internal communication
- 🔐 **Internal network only** - Kafka brokers should not be internet-accessible
- 💾 **Persistent storage** via `kafka_data` volume

**Security Considerations**:
- Contains application logs and sensor telemetry
- Should use authentication and encryption in production
- Monitor for unusual topic activity
- Implement proper access controls

---

### 🦁 zookeeper
**Purpose**: Coordination service for Kafka cluster management

**Key Features**:
- Kafka cluster coordination and metadata management
- Leader election and configuration management
- Service discovery for Kafka brokers

**Production Requirements**:
- ✅ **Required in production** (required by Kafka)
- 🟡 **Medium security risk** - Kafka dependency
- 🔐 **Internal network only** - never expose ports externally
- 💾 **Persistent storage** via `zookeeper_data` and `zookeeper_log` volumes

**Security Considerations**:
- Critical for Kafka stability - monitor health closely
- Should use authentication in production environments
- Network-level access restrictions essential

---

## Observability Services

These services provide monitoring, metrics, and tracing capabilities. **Recommended** for production but can be deployed in separate management networks.

### 📊 prometheus
**Purpose**: Metrics collection and time-series database

**Key Features**:
- Scrapes metrics from gridtelemetry-service every 10s
- Scrapes node-exporter for host metrics every 15s
- 30-day data retention policy
- Alerting capabilities (currently disabled)

**Production Requirements**:
- 🟡 **Recommended in production**
- 🟡 **Medium security risk** - contains operational metrics
- ✅ **Can be deployed in management network**
- 💾 **Persistent storage** via `prometheus_data` volume

**Security Considerations**:
- Contains system performance and usage metrics
- Could reveal system architecture and load patterns
- Should implement authentication if exposed to network
- Consider deploying in isolated monitoring network

---

### 🔍 jaeger
**Purpose**: Distributed tracing for request flow analysis

**Key Features**:
- All-in-one Jaeger deployment
- OpenTelemetry-compatible trace collection
- Web UI on port 16686 for trace visualization
- **⚠️ In-memory storage** - traces lost on restart

**Production Requirements**:
- 🟡 **Recommended in production** (with persistent storage)
- 🟡 **Medium security risk** - exposes request patterns
- ✅ **Should be deployed in management network**
- ⚠️ **Requires external storage for production** (Elasticsearch/Cassandra)

**Security Considerations**:
- Traces may contain sensitive request data
- Current setup loses data on restart (development only)
- Production deployment needs persistent backend
- Web UI should be restricted to authorized personnel

---

### 🖥️ node-exporter
**Purpose**: Host system metrics collection for Prometheus

**Key Features**:
- Exports host CPU, memory, disk, and network metrics
- Read-only system metrics exposure
- No persistent storage required
- Prometheus scrapes metrics every 15s

**Production Requirements**:
- 🟡 **Optional in production**
- 🟢 **Low security risk** - read-only system metrics
- ✅ **Can be deployed in management network**
- 🚫 **No persistent storage required**

**Security Considerations**:
- Exposes system resource usage patterns
- Could reveal infrastructure details
- Generally safe as read-only metrics exporter
- Should not be internet-accessible

---

## Management & Development Services

These services provide administrative interfaces and should **never** be deployed in production or should be restricted to secure management networks.

### 📈 grafana
**Purpose**: Observability dashboards and data visualization

**Key Features**:
- Connects to Prometheus for metrics visualization
- Pre-configured dashboards for GridTelemetry monitoring
- User management and role-based access control
- Dashboard provisioning and configuration management

**Production Requirements**:
- ❌ **Optional in production**
- 🔒 **High security risk** - powerful admin interface
- ✅ **MUST be deployed in management network if used**
- 💾 **Persistent storage** via `grafana_data` volume

**Security Considerations**:
- **Critical**: Provides full system visibility and admin capabilities
- Web interface with user authentication (admin/password)
- Can execute queries and modify dashboard configurations
- **Never expose to internet** - management network only
- Consider using external Grafana Cloud for production

---

### 🗄️ adminer
**Purpose**: Database administration web interface

**Key Features**:
- Web-based PostgreSQL administration tool
- Direct database query execution
- Schema browsing and data management
- Flat UI design for database operations

**Production Requirements**:
- ❌ **NEVER deploy in production**
- 🔴 **Critical security risk** - full database access
- ✅ **Development and staging only**
- 🚫 **No persistent storage**

**Security Considerations**:
- **CRITICAL**: Provides complete database access with no authentication
- Can read, modify, and delete all data in PostgreSQL
- No audit logging of database operations
- **Extreme security risk** if exposed to network
- Use only in secure development environments

---

### 🎛️ kafka-ui
**Purpose**: Kafka cluster management and monitoring interface

**Key Features**:
- Visual Kafka cluster monitoring and management
- Topic browsing, message inspection
- Consumer group monitoring
- Configuration management capabilities

**Production Requirements**:
- ❌ **Development and staging only**
- 🔒 **High security risk** - full Kafka access
- ✅ **Management network only if used in production**
- 🚫 **No persistent storage**

**Security Considerations**:
- Provides full read/write access to all Kafka topics
- Can view sensitive log and telemetry data
- Can modify topic configurations and delete data
- Should be restricted to authorized personnel only
- Consider using external Kafka management tools for production

---

### ⚙️ kafka-init
**Purpose**: One-time Kafka topic initialization

**Key Features**:
- Creates required topics on first startup
- Configures topic partitions and retention policies
- Runs once and exits (restart: "no")
- Environment-aware topic configuration

**Production Requirements**:
- 🔧 **Initialization only** - runs once then stops
- 🟢 **Low security risk** - topic creation only
- ✅ **Required for initial setup**
- 🚫 **No persistent storage**

**Security Considerations**:
- Limited scope - only creates predefined topics
- Exits after completion - minimal attack surface
- Uses predefined configurations from topics.yaml
- Generally safe for production use

---

## Deployment Recommendations

### 🏗️ Production Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                    Production Network                        │
│  ┌─────────────────────┐    ┌─────────────────────────────┐ │
│  │  gridtelemetry-     │    │     Database Cluster        │ │
│  │     service         │◄──►│  - postgres (primary)       │ │
│  │                     │    │  - postgres (standby)       │ │
│  └─────────────────────┘    └─────────────────────────────┘ │
│           │                                                  │
│           ▼                                                  │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │              Kafka Cluster                              │ │
│  │  - kafka-1, kafka-2, kafka-3                          │ │
│  │  - zookeeper-1, zookeeper-2, zookeeper-3             │ │
│  └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                  Management Network                          │
│  ┌─────────────────┐  ┌─────────────────┐  ┌─────────────┐ │
│  │   prometheus    │  │     jaeger      │  │ node-exp... │ │
│  │                 │  │ (with external  │  │             │ │
│  │                 │  │     storage)    │  │             │ │
│  └─────────────────┘  └─────────────────┘  └─────────────┘ │
│                              │                              │
│                              ▼                              │
│  ┌─────────────────────────────────────────────────────────┐ │
│  │              Grafana (Optional)                         │ │
│  │          - Management network only                      │ │
│  │          - VPN access required                          │ │
│  └─────────────────────────────────────────────────────────┘ │
└─────────────────────────────────────────────────────────────┘
```

### 🔒 Security Best Practices

#### Network Segmentation
- **Production Network**: Core services only (gridtelemetry-service, postgres, kafka, zookeeper)
- **Management Network**: Observability and admin tools (prometheus, jaeger, grafana)
- **Developer Network**: Development tools (adminer, kafka-ui) - never in production

#### Service Hardening
- **Authentication**: Enable authentication for all services supporting it
- **Encryption**: Use TLS/SSL for all inter-service communication
- **Access Control**: Implement network-level access restrictions
- **Monitoring**: Deploy security monitoring and alerting

#### Production Exclusions
- **Never deploy**: adminer, kafka-ui (development only)
- **Management network only**: grafana (if deployed)
- **Consider external services**: Managed Grafana, Jaeger Cloud

### 📋 Minimal Production Deployment

For a **security-focused minimal production setup**:

```bash
# Required services only
docker-compose up -d \
  postgres \
  zookeeper \
  kafka \
  kafka-init \
  gridtelemetry-service
```

Add observability services in separate management network:
```bash
# Management network observability
docker-compose up -d \
  prometheus \
  jaeger \
  node-exporter
```

### 🚀 Development vs Production

| Environment | Services | Purpose |
|-------------|----------|---------|
| **Development** | All 11 services | Full development experience with admin tools |
| **Staging** | Production services + observability | Production-like testing without admin interfaces |
| **Production** | Core services (4) + optional observability | Security-hardened minimal deployment |
| **Management** | Observability tools only | Separate network for monitoring production |

This architecture provides comprehensive observability while maintaining strong security boundaries and minimizing the production attack surface.
