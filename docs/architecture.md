# Architecture

This service is a **DDD / Clean Architecture** modular monolith: one Go binary, one PostgreSQL database.

## Layers

| Layer | Location | Responsibility |
|-------|----------|----------------|
| Domain | `internal/domain` | Entities, invariants, repository interfaces, sentinel errors |
| Application | `internal/usecase` | Use cases; orchestrate transactions and domain rules |
| Adapters | `internal/adapter` | HTTP handlers/DTOs, Postgres repositories, PDF renderer |
| Infrastructure | `internal/infrastructure` | Config, DB connection, transaction manager, cron, HMAC |
| Shared | `pkg/` | Cross-cutting helpers (logger, JWT, UUID v7, migrations, money, response) |

**Dependency rule:** adapters and infrastructure depend inward on domain/use cases. Domain never imports adapters or infrastructure.

## Composition root

`cmd/api/main.go` wires repositories → use cases → handlers → router. There is no DI container.

## Transactions

`TransactionManager.WithTransaction` stores `*sqlx.Tx` in `context`. Repositories resolve the querier via `GetTx` / `BaseRepository.GetQuerier`, so multi-step ledger writes commit atomically.

## Identifiers

Primary keys are **UUID v7** (time-ordered) for better B-tree locality.

## API shape

- Base path: `/api/v1`
- JSON envelope: `{ success, message, data, error, timestamp }`
- Auth: `Authorization: Bearer <access_token>`
- Mutating money endpoints (later): require `Idempotency-Key`

## Processes

| Binary | Role |
|--------|------|
| `cmd/api` | HTTP API + auto-migrate on startup |
| `cmd/migrate` | Apply migrations only |
| `cmd/worker` | Cron jobs (reconciliation, later cleanup) |

## Non-goals

- Microservices / DB-per-service
- Redis as required infrastructure
- Mutable balance columns as source of truth
