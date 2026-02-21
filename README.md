# portfolio-api

Multi-tenant SaaS backend in Go with row-level tenant isolation, async job processing, and horizontally scalable APIs.

## Stack

- **Router**: chi v5
- **Database**: PostgreSQL (pgx v5 + pgxpool)
- **Migrations**: goose v3
- **Job Queue**: asynq (Redis-backed)
- **Auth**: JWT (HMAC-SHA256)
- **Logging**: zerolog
- **Config**: env vars (caarlos0/env)

## Prerequisites

- Go 1.23+
- PostgreSQL
- Redis

## Setup

```bash
# Install dependencies
go mod tidy

# Copy and edit environment variables
cp .env.example .env

# Create the database
createdb portfolio_api

# Run migrations
make migrate-up
```

## Running

```bash
# Start the API server
make run-api

# Start the job worker (separate terminal)
make run-worker
```

## API Endpoints

| Method | Path | Auth | Description |
|--------|------|------|-------------|
| GET | `/healthz` | No | Liveness probe |
| GET | `/readyz` | No | Readiness probe (checks DB) |
| POST | `/api/v1/auth/register` | No | Create tenant + admin user |
| POST | `/api/v1/auth/login` | No | Authenticate, get JWT |
| GET | `/api/v1/resources` | Yes | List resources (tenant-scoped) |
| POST | `/api/v1/resources` | Yes | Create resource |
| GET | `/api/v1/resources/{id}` | Yes | Get resource by ID |
| PUT | `/api/v1/resources/{id}` | Yes | Update resource |
| DELETE | `/api/v1/resources/{id}` | Yes | Delete resource |

## Architecture

- **Tenant isolation**: Row-level via `tenant_id` column on all tenant-owned tables. Middleware extracts tenant ID from JWT claims and injects it into request context. Repositories automatically scope queries.
- **Horizontal scaling**: API servers are stateless. Run multiple instances behind a load balancer. Workers are also stateless — asynq handles distributed task locking via Redis.
- **Async jobs**: Enqueue tasks from API handlers via `asynq.Client`. Workers dequeue and process them with tenant context preserved in the job payload.

## Building

```bash
make build
# Outputs: bin/api, bin/worker, bin/migrate
```

## Testing

```bash
make test
```
