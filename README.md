<div align="center">

# Distributed Job Scheduler & Orchestrator

**Self-hosted, replay-safe distributed workflow scheduler and containerized job orchestrator.**

[`Kevin-47/distributed-job-scheduler-and-orchestrator`](https://github.com/Kevin-47/distributed-job-scheduler-and-orchestrator)

<p>
  <img src="https://img.shields.io/badge/Architecture-Event--Driven%20Microservices-0EA5E9?style=for-the-badge" alt="Architecture" />
  <img src="https://img.shields.io/badge/Execution-Replay--Safe%20%26%20Leased-10B981?style=for-the-badge" alt="Replay-Safe" />
</p>

<p>
  <img src="https://img.shields.io/badge/Go-1.27.4-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go" />
  <img src="https://img.shields.io/badge/gRPC-Protobuf-244C5A?style=for-the-badge&logo=googlecloud&logoColor=white" alt="gRPC" />
  <img src="https://img.shields.io/badge/Next.js-16.4.6-000000?style=for-the-badge&logo=next.js&logoColor=white" alt="Next.js" />
  <img src="https://img.shields.io/badge/React-19.3.1-61DAFB?style=for-the-badge&logo=react&logoColor=black" alt="React" />
  <img src="https://img.shields.io/badge/TypeScript-6.0.3-3178C6?style=for-the-badge&logo=typescript&logoColor=white" alt="TypeScript" />
  <img src="https://img.shields.io/badge/Tailwind_CSS-4.3.5-06B6D4?style=for-the-badge&logo=tailwindcss&logoColor=white" alt="Tailwind CSS" />
</p>
<p>
  <img src="https://img.shields.io/badge/PostgreSQL-18.6-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL" />
  <img src="https://img.shields.io/badge/Apache_Kafka-Event_Bus-231F20?style=for-the-badge&logo=apachekafka&logoColor=white" alt="Kafka" />
  <img src="https://img.shields.io/badge/Redis-8.10-DC382D?style=for-the-badge&logo=redis&logoColor=white" alt="Redis" />
  <img src="https://img.shields.io/badge/ClickHouse-26.9-FFCC01?style=for-the-badge&logo=clickhouse&logoColor=black" alt="ClickHouse" />
  <img src="https://img.shields.io/badge/Meilisearch-Log_Search-FF5CAA?style=for-the-badge&logo=meilisearch&logoColor=white" alt="Meilisearch" />
</p>
<p>
  <img src="https://img.shields.io/badge/Docker-Runtime_Fleet-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker" />
  <img src="https://img.shields.io/badge/Kubernetes-Kustomize_%2B_KEDA-326CE5?style=for-the-badge&logo=kubernetes&logoColor=white" alt="Kubernetes" />
  <img src="https://img.shields.io/badge/OpenTelemetry-OTLP-000000?style=for-the-badge&logo=opentelemetry&logoColor=white" alt="OpenTelemetry" />
  <img src="https://img.shields.io/badge/Grafana_LGTM-Observability-F46800?style=for-the-badge&logo=grafana&logoColor=white" alt="Grafana" />
</p>

</div>

---

## Overview

**`distributed-job-scheduler-and-orchestrator`** is a production-grade, self-hosted distributed job scheduling and workflow orchestration platform. It runs scheduled and manual workloads across a Docker-backed execution fleet by combining a Next.js control-plane dashboard, an HTTP API gateway, five gRPC domain microservices, Kafka-backed asynchronous workers, transactional outbox delivery, durable job leases, retained/searchable logs, notifications, and full OpenTelemetry observability.

> [!NOTE]
> Designed around **at-least-once delivery** and **partial-failure resilience**: idempotency keys, workflow generations, transactional outbox relays, durable leases, runtime-node ownership, and partition-aware Kafka commits prevent duplicate side effects under restarts and retries.

---

## Core Capabilities

| Capability | Description |
| --- | --- |
| **Workflow Management** | Create, update, terminate, delete, search, and monitor workflows with generation-guarded state transitions. |
| **Scheduled & Manual Runs** | Trigger workflows automatically by interval or manually on demand with `Idempotency-Key` protection. |
| **Workflow Kinds** | **`HEARTBEAT`** for lightweight health checks without logs; **`CONTAINER`** for isolated Docker workloads with stdout/stderr capture. |
| **Replay-Safe Execution** | Idempotency keys, workflow generations, deterministic event IDs, transactional outbox relay, durable job leases, and Redis-coordinated image pull locks. |
| **Runtime-Aware Docker Fleet** | `runtime-agent` registers Docker-capable nodes; `jobs-service` assigns runtime ownership on claim; workers route execution, logs, and cleanup to the owning node. |
| **Job Lifecycle & Recovery** | `queued`, `running`, `completed`, `failed`, and `canceled` states with automatic system-failure retries, lease renewal, and expired-lease recovery. |
| **Retained & Live Logs** | Live Server-Sent Events (SSE) over Redis Pub/Sub, ClickHouse-backed log retention, Meilisearch full-text search, stream filtering, and raw log downloads. |
| **Security by Default** | Generated PKI/CA, TLS/mTLS across gRPC & data stores, `docker-proxy` certificate-role ACLs, `iptables`/`nftables` workload firewall, CSRF HMAC, and Ed25519 JWTs. |
| **Full Observability** | OpenTelemetry traces, metrics, and structured logs exported via OTLP gRPC to the bundled Grafana LGTM stack. |

---

## System Architecture

```mermaid
flowchart TB
  subgraph Edge["Edge & UI Plane"]
    Browser["Browser / API Client"]
    Nginx["Nginx Ingress (Prod)"]
    Dashboard["Next.js Dashboard (:3001 / :3000)"]
    HTTP["HTTP API Gateway (:8080)"]
  end

  subgraph Services["Domain gRPC Services (:50051–:50055)"]
    UsersSvc["users-service"]
    WorkflowsSvc["workflows-service"]
    JobsSvc["jobs-service"]
    NotifSvc["notifications-service"]
    AnalyticsSvc["analytics-service"]
  end

  subgraph Data["Data & Messaging Plane"]
    PgBouncer["PgBouncer"]
    PG[("PostgreSQL 18\n(State, Leases, Outbox)")]
    Redis[("Redis 8\n(Sessions, Pub/Sub, Locks)")]
    Kafka[("Apache Kafka\n(workflows, jobs, job_logs, analytics)")]
    CH[("ClickHouse 26\n(Retained Logs)")]
    Meili[("Meilisearch\n(Log Search Index)")]
  end

  subgraph Workers["Worker Plane"]
    Outbox["outbox-relay"]
    Sched["scheduling-worker"]
    WfWorker["workflow-worker"]
    ExecWorker["execution-worker"]
    LogsProc["joblogs-processor"]
    AnalyticsProc["analytics-processor"]
  end

  subgraph Runtime["Runtime Plane (Per Docker Node)"]
    Agent["runtime-agent"]
    Proxy["docker-proxy (mTLS :2376)"]
    Firewall["workload-firewall (iptables/nft)"]
    Docker["Docker Engine"]
  end

  subgraph Obs["Observability Plane"]
    LGTM["Grafana OTEL LGTM (:4317 / :3000)"]
  end

  Browser --> Nginx
  Nginx --> Dashboard
  Nginx --> HTTP
  Dashboard --> HTTP

  HTTP -->|mTLS + Ed25519 JWT| UsersSvc
  HTTP -->|mTLS + Ed25519 JWT| WorkflowsSvc
  HTTP -->|mTLS + Ed25519 JWT| JobsSvc
  HTTP -->|mTLS + Ed25519 JWT| NotifSvc
  HTTP -->|mTLS + Ed25519 JWT| AnalyticsSvc

  UsersSvc & WorkflowsSvc & JobsSvc & NotifSvc & AnalyticsSvc --> PgBouncer --> PG
  HTTP & JobsSvc & WfWorker & ExecWorker --> Redis

  Outbox -->|Polls & Leases| PG
  Outbox -->|Publishes| Kafka
  Sched -->|Scans Due Workflows| PG
  Sched -->|ScheduleJob| JobsSvc

  Kafka --> WfWorker & ExecWorker & LogsProc & AnalyticsProc
  WfWorker & ExecWorker -->|mTLS| Proxy --> Docker
  Agent -->|Health & Capacity| PG
  Agent -->|Health Check| Proxy
  Firewall -.->|Isolates Workload Bridge| Docker

  LogsProc --> CH & Meili
  AnalyticsProc --> PG

  HTTP & Services & Workers -.->|OTLP gRPC| LGTM
```

### Component Breakdown

| Plane | Component | Responsibility |
| --- | --- | --- |
| **Edge** | `server`, `dashboard`, `nginx` | Public REST API gateway, encrypted cookie sessions, CSRF validation, SSE streaming, and Next.js UI. |
| **Services** | `users-service`, `workflows-service`, `jobs-service`, `notifications-service`, `analytics-service` | Domain logic, authorization, workflow generations, job leases, runtime assignment, and analytics reads. |
| **Workers** | `scheduling-worker`, `workflow-worker`, `execution-worker` | Due-workflow scanning, image digest resolution, container lifecycle, lease renewal, and expired-lease recovery. |
| **Processors** | `outbox-relay`, `joblogs-processor`, `analytics-processor`, `database-migration` | Transactional outbox publishing, ClickHouse/Meilisearch log batching, deduplicated analytics, and schema migrations. |
| **Runtime** | `runtime-agent`, `docker-proxy`, `workload-firewall` | Node registration/heartbeats, mTLS + role-ACL Docker API proxy, and bridge network isolation. |

---

## Tech Stack Details

| Layer | Technologies |
| --- | --- |
| **Backend & Services** | Go `1.27.4`, gRPC (`google.golang.org/grpc`), Protocol Buffers (`buf`), `golang-jwt/jwt/v5` (Ed25519), `envconfig`, `uber/zap` |
| **Frontend Dashboard** | Next.js `16.4.6`, React `19.3.1`, TypeScript `6.0.3`, Tailwind CSS `4.3.5`, Radix UI, TanStack React Query, Recharts, React Virtuoso |
| **Documentation Site** | Next.js `16.4.6`, MDX (`@mdx-js/mdx`), Shiki, Fuse.js, OpenAPI `3.1.0` (`swagger-parser`) |
| **Databases & Search** | PostgreSQL `18.6` (`pgx/v5`, `golang-migrate`), PgBouncer, ClickHouse `26.9` (`clickhouse-go/v2`), Redis `8.10` (`go-redis/v9`), Meilisearch (`meilisearch-go`) |
| **Messaging & Streaming** | Apache Kafka (`twmb/franz-go`), Transactional Outbox Pattern, Server-Sent Events (SSE) |
| **Runtime & Security** | Docker Engine SDK (`moby/moby`), `docker-proxy` (mTLS + role ACLs), `iptables`/`ip6tables` workload firewall, CSRF HMAC, AES-GCM cookies |
| **Observability** | OpenTelemetry Go (`otelgrpc`, `otelhttp`, `otelpgx`, `redisotel`, `otelzap`), Grafana OTEL LGTM |
| **Deployment & Testing** | Docker Compose (`compose.dev.yaml`, `compose.prod.yaml`), Kubernetes + Kustomize, KEDA, Testcontainers, Vitest, `golangci-lint` |

---

## Getting Started

### Prerequisites

- **Docker** & **Docker Compose**
- **`kubectl`** and **OpenSSL** (for Kubernetes deployments; Java `keytool` for production Kafka TLS stores)
- **`kind`** (optional, for local Kubernetes cluster validation)

### Development Stack

```sh
git clone https://github.com/Kevin-47/distributed-job-scheduler-and-orchestrator.git
cd distributed-job-scheduler-and-orchestrator
scripts/compose/init-env.sh
scripts/compose/up.sh
```

<details>
<summary><strong>Development Ports & Local Endpoints</strong></summary>

| Service | Endpoint / Port | Notes |
| --- | --- | --- |
| **Dashboard** | `http://localhost:3001` | Next.js UI |
| **HTTP API** | `http://localhost:8080` | Direct gateway |
| **gRPC Services** | `50051` – `50055` | Internal domain services |
| **PostgreSQL** | `5432` | TLS-enabled |
| **ClickHouse** | `9440` | TLS native protocol |
| **Redis** | `6379` | TLS-enabled |
| **Meilisearch** | `7700` | HTTPS |
| **Kafka** | `9094` / `9093` | SSL / Controller |
| **Grafana LGTM** | `127.0.0.1:3000` | Opt-in via `docker compose -f compose.dev.yaml -f compose.grafana.yaml up -d lgtm` |

</details>

<details>
<summary><strong>Production Compose Stack</strong></summary>

```sh
export POSTGRES_PASSWORD="$(openssl rand -hex 24)"
export CLICKHOUSE_PASSWORD="$(openssl rand -hex 24)"
export MEILI_MASTER_KEY="$(openssl rand -hex 32)"
export CRYPTO_SECRET="$(openssl rand -hex 16)"
export SERVER_CSRF_HMAC_SECRET="$(openssl rand -hex 32)"
export GF_SECURITY_ADMIN_PASSWORD="$(openssl rand -hex 24)"
export KAFKA_SSL_KEYSTORE_PASSWORD="$(openssl rand -hex 32)"
export KAFKA_SSL_TRUSTSTORE_PASSWORD="$(openssl rand -hex 32)"
COMPOSE_FILE=compose.prod.yaml scripts/compose/up.sh
```

> [!IMPORTANT]
> `CRYPTO_SECRET` and `SERVER_CSRF_HMAC_SECRET` must be distinct; startup rejects empty values or reuse of one value for both purposes.

</details>

<details>
<summary><strong>Kubernetes Deployment (Kustomize + KEDA)</strong></summary>

```sh
# Local kind/minikube validation
scripts/k8s/setup.sh --mode local

# Production deployment
scripts/k8s/setup.sh --mode production --context <context>

# Rotate Docker proxy PKI with overlapping CA trust
scripts/k8s/setup.sh --mode production --context <context> --rotate-docker-proxy-certs
```

See [infra/k8s/README.md](./infra/k8s/README.md), [configuration](./docs/configuration.md), and [operations](./docs/operations.md).

</details>

---

## Development Commands

<details>
<summary><strong>Go, Dashboard & Documentation Site Commands</strong></summary>

```sh
# Root Go workspace
make tools
make dependencies
make generate
make mockgen
make test/short
make test/integration
make lint
make build/all

# Dashboard (dashboard/)
npm ci
npm run dev:port
npm test
npm run lint
npm run build

# Static docs site (static/)
npm ci
npm run check
```

</details>

---

## Milestones & Phased Roadmap

### Completed Phases

- **Phase 1 — Core Distributed Scheduling & Replay-Safe Execution**
  - [x] Built 5 gRPC domain services (`users`, `workflows`, `jobs`, `notifications`, `analytics`) and HTTP API gateway (`server`).
  - [x] Implemented transactional outbox relay (`outbox-relay`), durable job leases, idempotency keys, workflow generations, and deterministic event deduplication.
  - [x] Added `HEARTBEAT` and `CONTAINER` workflow kinds with live SSE log streaming, ClickHouse retention, and Meilisearch full-text search.
- **Phase 2 — Multi-Node Runtime Plane, Security & Production Topology**
  - [x] Added `runtime-agent`, mTLS `docker-proxy` with per-role certificate ACLs, and `workload-firewall` (`iptables`/`ip6tables`) bridge isolation.
  - [x] Hardened production secrets, Ed25519 service JWTs, CSRF HMAC verification, and OpenTelemetry instrumentation to Grafana LGTM.
  - [x] Delivered Docker Compose (dev/prod) and Kubernetes Kustomize overlays with PgBouncer transaction pooling and KEDA Kafka-lag autoscaling.

### Active & Planned Advancements

- **Phase 3 — Advanced Orchestration & Resource Governance**
  - [x] **Workload Container Resource Quotas**: Enforced CPU, memory (`512m` default), and PIDs limits on `CONTAINER` workloads via `execution-worker`.
  - [x] **Cron & Timezone Scheduling Engine**: Standard 5-field cron, `@every`/named presets, and IANA timezone-to-UTC normalization (`internal/pkg/cron`).
  - [x] **DAG Dependency & Branching Engine**: Cycle detection, deterministic topological sort, and `ON_SUCCESS`/`ON_FAILURE`/`ALWAYS` step readiness (`internal/pkg/dag`).
  - [x] **Dashboard Schedule & DAG Validation**: Client-side cron/timezone validation and acyclic DAG graph checks (`dashboard/src/features/workflows/`).
- **Phase 4 — Enterprise Multi-Tenancy & Integrations**
  - [x] **Workspaces & RBAC**: Workspace-scoped `ADMIN`/`OPERATOR`/`VIEWER` authorization and hashed API key lifecycle (`internal/pkg/rbac`).
  - [x] **Pluggable Alerting Channels**: Outbound channel routing and HMAC-SHA256 signed webhook delivery (`internal/pkg/alerting`).
  - [x] **Encrypted Runtime Secrets**: AES-256-GCM secret sealing/unsealing bound to workspace and workflow AAD (`internal/pkg/secrets`).
- **Phase 5 — High-Scale Resilience & Multi-Region Federation**
  - [x] **DLQ Inspection & Audited Replay**: Dead-letter queue inspection, topic filtering, and single-transition audited redrive (`internal/pkg/dlq`).
  - [x] **Node Pools & Affinity**: Label-based `runtime-agent` pools, regional affinity, least-loaded selection, and failover (`internal/pkg/nodepool`).
  - [x] **Automated Backup & Chaos Verification**: Verified snapshot retention pruning and chaos fault-injection drills (`internal/pkg/resilience`).

---

## Author

- **kevingeorge** — [Kevin-47/distributed-job-scheduler-and-orchestrator](https://github.com/Kevin-47/distributed-job-scheduler-and-orchestrator)
