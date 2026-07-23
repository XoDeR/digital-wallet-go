# Digital Wallet & Double-Entry Ledger — Implementation Plan

**Architecture style:** DDD / Clean Architecture modular monolith — domain, use cases, adapters, infrastructure — single binary, single PostgreSQL database.

**Scope:** Full brief — MVP checklist, delivery artifacts, **and** all optional features: multi-currency + stubbed FX, PDF statements, support investigation API, suspicious-activity rate limits, concurrent-transfer integration tests.

**Documentation rule:** Write and update project docs **in the same phase as the feature** (not only at the end). Each phase ships code + corresponding `docs/*.md` and/or Bruno requests. Final phase is polish and cross-linking only. Public docs describe DDD layering and domain concepts.

---

## Architecture (DDD modular monolith)

Single binary, single PostgreSQL database. No microservices, no separate databases per bounded context, no Redis requirement.

```
cmd/
  api/main.go              # HTTP composition root
  worker/main.go           # reconciliation + optional rate-limit cleanup cron
  migrate/main.go          # migration CLI
internal/
  domain/                  # entities, repo interfaces, sentinel errors
  usecase/                 # application services
  adapter/
    http/v1/{handler,dto,router,middleware}
    repository/postgres/
    pdf/                   # statement PDF renderer
  infrastructure/          # config, db, tx manager, scheduler, hmac, fx stub, ratelimit
pkg/                       # logger, response, jwt, uuidv7, validator, migration, money
migrations/                # numbered SQL up/down (single namespace)
bruno/                     # API collection (grown per phase)
docs/                      # grown per phase (see Documentation cadence)
```

**Layering:**

- **Domain** — entities with invariants (`Validate`, status transitions); repository interfaces; sentinel errors
- **Use cases** — application services; orchestrate `TransactionManager.WithTransaction` (tx in `context`, repos call `GetTx`)
- **Adapters** — HTTP handlers/DTOs/routers; Postgres repositories; PDF renderer
- **Infrastructure** — config, DB, scheduler, HMAC, FX stub, rate-limit store
- Manual constructor wiring in `cmd/*/main.go` (no DI framework)

**Stack choices (locked):**

| Concern | Choice |
|---------|--------|
| HTTP | Gin + go-playground validator |
| DB | sqlx + `lib/pq`, raw SQL |
| IDs | UUID v7 |
| Money | `BIGINT` minor units per currency; ISO 4217 codes (`USD`, `EUR`, `GBP` seeded) |
| FX | In-process stub rate table (config/DB); no live market feed |
| PDF | Server-generated statement PDF |
| Rate limits | DB-backed sliding counters (no Redis); middleware + use-case checks |
| Passwords | Argon2id (`golang.org/x/crypto/argon2`) |
| Auth | JWT access + hashed refresh tokens in DB with rotation |
| Jobs | `robfig/cron` in `cmd/worker` |
| Config | YAML + env overrides |
| Logging | `slog` wrapper |

---

## Documentation cadence

Docs live under `docs/` and a root `README.md`. Update them when the feature lands:

| Phase | Docs / demo artifacts to ship with the code |
|-------|-----------------------------------------------|
| 0 Scaffold | `README.md` (setup, stack, DDD layout overview); `docs/architecture.md` |
| 1 Auth | `docs/auth.md` (JWT, refresh rotation, RBAC); Bruno auth folder |
| 2 Ledger | `docs/ledger-model.md` (debit/credit, derived balances, chart of accounts) |
| 3 Transfers | `docs/transfers.md` + transfer flow diagram; Bruno transfers; note idempotency + locking |
| 4 FX | `docs/fx.md` (stub rates, cross-currency posting); Bruno FX |
| 5 Webhooks | `docs/webhooks.md` + webhook flow diagram; Bruno simulate-payment |
| 6 Refunds/recon | `docs/reconciliation.md` (job behavior, imbalance handling); Bruno admin refunds/recon |
| 7 Support | `docs/support.md` (investigation endpoints); Bruno support folder |
| 8 Statements | `docs/statements.md`; Bruno PDF download |
| 9 Rate limits | `docs/rate-limits.md` (rules table, 429 + suspicious events) |
| 10 Polish | README index/links, ensure diagrams match code, full Bruno happy-path pass |

README must always explain the ledger model (debit/credit, not balance edits) as required by the brief; flesh it out in Phase 2 and keep it accurate as FX/refunds land.

---

## Domain model & ledger design

### Chart of accounts (system + user)

Every money movement posts balanced debit/credit entries in one DB transaction. Wallet balances are **derived** from ledger entries (never manually edited).

**Account types:**

| Account | Type | Purpose |
|---------|------|---------|
| `wallet:{wallet_id}` | liability | User wallet funds (one account per wallet/currency) |
| `clearing:payments:{CCY}` | asset | Mock provider clearing per currency |
| `clearing:fx` | asset | FX conversion clearing (cross-currency transfers) |
| `system:fees:{CCY}` | revenue | Reserved for future fees |

**Posting rules:**

```mermaid
flowchart LR
  subgraph deposit [Deposit via webhook]
    Clearing1["clearing:payments:CCY Debit"]
    Wallet1["wallet:X Credit"]
  end
  subgraph transferSame [Same-currency transfer]
    WalletA["wallet:A Debit"]
    WalletB["wallet:B Credit"]
  end
  subgraph transferFx [Cross-currency transfer]
    WalletFrom["wallet:A Debit src"]
    FxClear["clearing:fx Credit/Debit pair"]
    WalletTo["wallet:B Credit dst"]
  end
  subgraph refund [Admin refund of deposit]
    Wallet2["wallet:X Debit"]
    Clearing2["clearing:payments:CCY Credit"]
  end
```

- **Deposit (webhook):** Debit `clearing:payments:{CCY}`, Credit `wallet:{id}` (wallet currency must match event)
- **Same-currency transfer A→B:** Debit `wallet:A`, Credit `wallet:B`; reject overdraft
- **Cross-currency transfer:** Debit source wallet (src amount); post through `clearing:fx` using stub rate to credit destination (dst amount); store rate + both amounts on `ledger_transactions`; balanced per currency books with FX clearing holding the conversion link
- **Refund/reversal:** Mirror original postings with opposite directions; link via `reverses_transaction_id`; never delete/update ledger rows

**FX stub:** Seeded rates e.g. `USD/EUR`, `USD/GBP`, `EUR/GBP` (+ inverses) in `fx_rates`. Admin upsert; no external API.

**Ledger balance invariant (recon):** Within each currency, total debits = total credits. Nightly recon checks per-currency totals and per-transaction pair balance.

### Core entities

- `User` — email, argon2id hash, role (`customer` \| `support` \| `admin`), status
- `RefreshToken` — hashed token, expires_at, revoked_at (rotation)
- `Wallet` — owner_user_id, currency (ISO 4217), status (`active` \| `frozen`)
- `Currency` — code, minor_unit, active
- `FxRate` — from_ccy, to_ccy, rate, as_of
- `LedgerAccount` — code, type, wallet_id (nullable), currency
- `LedgerTransaction` — id, type, reference, reverses_id, fx fields, created_at
- `LedgerEntry` — transaction_id, account_id, direction, amount_minor, currency
- `IdempotencyRecord` — key + scope + request hash + response snapshot
- `WebhookEvent` — provider event id (unique), payload, processed_at
- `ReconciliationRun` — per-currency totals, status, imbalance notes
- `RateLimitBucket` / `SuspiciousEvent` — actor key, action, window counters, flag reason

### Invariants

1. Per transaction: balanced entries **per currency**
2. `amount_minor > 0`; append-only ledger
3. Unique `(scope, idempotency_key)` for mutating APIs
4. Unique provider `event_id` for webhooks
5. Transfers: `SELECT … FOR UPDATE` on wallets ordered by `wallet_id`; derive balance under lock; fail overdraft
6. Same-currency transfer requires matching wallet currencies; otherwise FX path is required
7. Rate-limit breaches return `429` and may create a `SuspiciousEvent` for Support visibility

---

## RBAC matrix

| Action | Customer | Support | Admin |
|--------|----------|---------|-------|
| Register/login/refresh | yes | yes | yes |
| Own wallets CRUD/list/balance | yes | — | — |
| Transfer (own wallets) | yes | — | — |
| Download own statement PDF | yes | — | — |
| Support investigation reads | — | yes | yes |
| List any user/wallet/ledger/webhooks/flags | — | yes | yes |
| Process refund/reversal | — | — | yes |
| Upsert FX rates | — | — | yes |
| Trigger recon / view runs | — | — | yes |
| Freeze wallet / clear flags | — | — | yes |

---

## API surface (`/api/v1`)

All mutating routes require `Idempotency-Key`. Duplicate key + same body → replay; different body → `409`.

**Auth:** `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`

**Wallets:** `POST/GET /wallets`, `GET /wallets/:id`, `GET /wallets/:id/transactions`, `GET /wallets/:id/statement.pdf`

**Money:** `POST /transfers`, `POST /webhooks/payments` (HMAC)

**FX:** `GET /fx/rates`, `PUT /admin/fx/rates`

**Support:** `/support/users`, wallets, transactions, webhooks, suspicious-events, reconciliation/runs

**Admin:** refunds, freeze/unfreeze, reconciliation runs

**Health:** `GET /health`

Envelope: `{ success, message, data, error, timestamp }`.

---

## Suspicious-activity rate limits

| Rule | Window | Limit | On breach |
|------|--------|-------|-----------|
| Failed logins per email/IP | 15m | 10 | `429` + suspicious event |
| Transfers per user | 1m / 1h | 5 / 50 | `429` + flag |
| Transfer amount velocity | 1h | configurable | `429` + flag |
| Webhook calls per IP | 1m | 60 | `429` |
| Duplicate idempotency conflicts | 10m | 20 | flag for Support |

---

## Implementation phases

0. Scaffold — toolchain, config, DB, migrations, README + architecture.md  
1. Auth & RBAC  
2. Currencies, wallets & ledger core  
3. Same-currency transfers + idempotency + locking  
4. Stubbed FX + cross-currency transfers  
5. Mock payments webhook  
6. Admin refunds + reconciliation  
7. Support investigation API  
8. Statement PDF  
9. Suspicious-activity rate limits  
10. Delivery polish  

---

## Explicit non-goals

- Microservices, per-context databases, Redis-backed infrastructure
- Live market FX feeds / liquidity venues
- Stored mutable `balance` column as source of truth (derive only)
- Frontend UI (Bruno + PDF download only)
