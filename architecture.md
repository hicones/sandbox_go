# Sandbox Architecture

This document describes the high-level architecture and design decisions for the Secure Code Execution Sandbox.

## System Overview

The sandbox is designed as a distributed system to ensure scalability and isolation between the execution environment and the management layer.

```mermaid
graph TD
    API[API Gateway - Fiber] --> DB[(Postgres)]
    API --> Queue[Redis Job Queue]
    Queue --> Worker[Worker Processor]
    Worker --> Executor[Docker Executor]
    Worker --> DB
    Executor --> Containers[Isolated Docker Containers]
```

## Components

### 1. API Gateway (Go / Fiber)
- Handles incoming execution requests.
- Persists initial job state in Postgres.
- Pushes job IDs to Redis.
- Provides status and result polling.

### 2. Job Queue (Redis)
- Decouples API from execution logic.
- Enables horizontal scaling of Workers.

### 3. Worker (Go)
- Consumes jobs from Redis.
- Updates status in Postgres (Pending -> Running).
- Invokes the Docker Executor.
- Captures output and handles errors (Timeout, OOM).

### 4. Sandbox Executor (Docker)
- Uses the official Docker SDK for Go.
- Enforces strict multi-layered isolation.

## Design Decisions

### Synchronous vs Asynchronous
We chose an **asynchronous** approach (Queue/Worker) because:
- Code execution can take up to 10-15 seconds, exceeding typical HTTP timeout best practices.
- It prevents the API from becoming bottlenecks during heavy load.
- It allows for easy retries and better observability.

### Docker vs MicroVMs
We chose **Docker** for the initial implementation due to:
- Ease of development and deployment.
- Sufficient isolation for most scenarios when combined with cgroups, seccomp, and non-root users.
- Support for multiple runtimes (gVisor, Kata) without changing the core management logic.

### Tech Stack
- **Go**: High concurrency, type safety, and first-class Docker SDK support.
- **Postgres**: Reliable persistence for logs and results.
- **Redis**: Low-latency queueing and ephemeral state management.
