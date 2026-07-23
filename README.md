# Digital Wallet & Double-Entry Ledger

Backend-only fintech-style wallet service built with **Go**, **PostgreSQL**, and **DDD / Clean Architecture**.

Every money movement is represented as matched **debit and credit** ledger entries. **Balances are derived from the ledger** — they are never manually edited on a balance column.

> Ledger posting for deposits/transfers/refunds continues in later phases. Auth, wallets, and derived balances are available now.

## Features (roadmap)

- JWT auth with refresh-token rotation (Argon2id passwords)
- RBAC: Customer, Support, Admin
- Multi-currency wallets + stubbed FX
- Double-entry ledger, idempotent mutations, row-level locking
- HMAC mock payment webhooks
- Admin refunds (reversing entries) + nightly reconciliation
- Support investigation API, statement PDF, suspicious-activity rate limits

## Architecture

See [docs/architecture.md](docs/architecture.md) and the full [implementation plan](docs/implementation-plan.md).

```
cmd/           API, worker, migrate entrypoints
internal/
  domain/      Entities, repository interfaces
  usecase/     Application services
  adapter/     HTTP, Postgres, PDF
  infrastructure/  Config, DB, transactions
pkg/           Shared libraries (jwt, logger, migration, money, …)
migrations/    SQL migrations (namespace: app)
bruno/         API collection
docs/          Feature docs (written with each phase)
```

## Quick start

### Prerequisites

- Go 1.24+
- Docker (PostgreSQL)

### Run Postgres

```bash
docker compose up -d
```

### Run API

```bash
go run ./cmd/api
```

Health check: `GET http://localhost:8080/api/v1/health`

Default admin (from `config/app.dev.yaml`): `admin@example.com` / `AdminPass123!`

### Migrate only

```bash
go run ./cmd/migrate
```

### Worker (reconciliation)

```bash
go run ./cmd/worker
```

### Tests

```bash
go test ./...
```

## Configuration

YAML under `config/` (`app.dev.yaml`, `app.test.yaml`) with env overrides:

| Variable | Purpose |
|----------|---------|
| `ENVIRONMENT` | `development` / `test` / `production` |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME` | Postgres |
| `JWT_SECRET` | Access-token signing key |
| `WEBHOOK_HMAC_SECRET` | Mock payment webhook HMAC |
| `ADMIN_EMAIL`, `ADMIN_PASSWORD` | Bootstrap admin user |

## Docs index

| Doc | Status |
|-----|--------|
| [Architecture](docs/architecture.md) | Done |
| [Implementation plan](docs/implementation-plan.md) | Done |
| [Auth](docs/auth.md) | Done |
| [Ledger model](docs/ledger-model.md) | Done |
| [Transfers](docs/transfers.md) | Done |
| [FX](docs/fx.md) | Done |
| [Webhooks](docs/webhooks.md) | Done |
| Refunds, recon, support, statements, rate limits | Upcoming |

## Bruno

Open the `bruno/` collection in [Bruno](https://www.usebruno.com/) against `http://localhost:8080`.
