# Syncora Flow

> Distributed task orchestration for failure-heavy systems.

Most teams trust generic queues until the first real incident: network partition, process crash after lease, duplicate consumers, and state divergence during retries.  
Syncora Flow is built for that exact moment.

It is an open-source, enterprise-grade orchestrator that combines:
- A Go gRPC control engine for fast worker coordination
- PostgreSQL as a durable state and leasing substrate
- Atomic leasing via `SELECT ... FOR UPDATE SKIP LOCKED`
- A Next.js 14 control plane that can inject jobs in real time

The result: at-least-once execution semantics for distributed workflows, with explicit locking behavior that resists double execution under worker contention.

## Why This Exists

Standard broker abstractions often hide lock/lease behavior behind opaque internals. During split-brain, restart storms, or partial outages, that opacity becomes risk.

Syncora Flow keeps orchestration semantics inspectable and deterministic:
- Lease ownership is persisted in Postgres (`worker_id`, `locked_until`)
- Task claim is atomic and contention-safe (`FOR UPDATE SKIP LOCKED`)
- Retries and terminal failure are explicit state transitions
- The full control plane is observable in SQL and in the dashboard

## Architecture

```mermaid
flowchart LR
    A[Next.js 14 Dashboard\nServer Actions Producer]
    B[(PostgreSQL Queue\nworkflows + tasks)]
    C[Go gRPC Engine\nLease + State Transition API]
    D[Go Workers\nPoll / Execute / Ack]

    A -->|INSERT task| B
    D -->|PollTask gRPC| C
    C -->|Atomic lease\nUPDATE ... FOR UPDATE SKIP LOCKED| B
    D -->|CompleteTask / FailTask gRPC| C
    C -->|Status + retry updates| B
```

### Data Flow (Text)

1. Dashboard creates a new task row in Postgres.
2. Worker polls the Engine over gRPC for a specific task type.
3. Engine atomically leases one pending task using `FOR UPDATE SKIP LOCKED`.
4. Worker executes the task and reports completion or failure.
5. Engine commits final state (`completed`) or retry logic (`pending` / `failed`).

## Core Features

- Atomic task leasing with Postgres row-level locks
- High-throughput, low-latency worker coordination over gRPC
- Idempotent-friendly execution model with explicit retries and failure states
- Deterministic ownership tracking (`worker_id`, `locked_until`)
- Real-time task injection from the Next.js control plane
- Clean separation of control path (dashboard), lease path (engine), and execution path (workers)

## 60-Second Quickstart

### 1) Start PostgreSQL

```bash
docker compose -f deployments/docker-compose.yml up -d
```

### 2) Initialize schema and seed data

```bash
cat deployments/schema.sql | docker compose -f deployments/docker-compose.yml exec -T postgres psql -U admin -d syncora_flow
cat deployments/seed.sql | docker compose -f deployments/docker-compose.yml exec -T postgres psql -U admin -d syncora_flow
```

PowerShell equivalent:

```powershell
Get-Content deployments\schema.sql | docker compose -f deployments/docker-compose.yml exec -T postgres psql -U admin -d syncora_flow
Get-Content deployments\seed.sql | docker compose -f deployments/docker-compose.yml exec -T postgres psql -U admin -d syncora_flow
```

### 3) Start Engine and Worker

Terminal A:

```bash
go run cmd/engine/main.go
```

Terminal B:

```bash
go run cmd/worker/main.go
```

### 4) Start Dashboard (optional but recommended)

```bash
cd dashboard
npm install
npm run dev
```

Then open `http://localhost:3000` and trigger tasks from the UI.

## Operational Semantics

- Delivery model: at-least-once
- Lease model: row-lock + timeout (`locked_until`)
- Concurrency control: `FOR UPDATE SKIP LOCKED`
- Failure handling: bounded retries (`retry_count` / `max_retries`)
- State transitions: `pending -> processing -> completed | failed`

## Repository Layout

```text
cmd/engine      # gRPC orchestration engine
cmd/worker      # distributed polling worker
deployments/    # postgres compose + sql bootstrap
internal/models # db connectivity and model-level logic
pkg/proto       # protobuf + generated gRPC stubs
dashboard/      # Next.js 14 control plane
```

## Production Readiness Focus

Before production rollout, prioritize:
- Context deadlines and cancellation on all DB + gRPC boundaries
- Structured logging + request/trace correlation
- Graceful shutdown with in-flight task draining
- Idempotency keys for external side effects (payments, webhooks, emails)

## License

MIT (or your preferred OSS license).
# Distributed-Systems-Orchestrator
