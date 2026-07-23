# Transfers & idempotency

## Same-currency transfer

`POST /api/v1/transfers` (auth + `Idempotency-Key`):

```json
{
  "from_wallet_id": "...",
  "to_wallet_id": "...",
  "amount_minor": 1000,
  "description": "rent"
}
```

Flow:

1. Begin DB transaction
2. Lock both wallets `ORDER BY id FOR UPDATE` (deadlock-safe)
3. Derive source balance from ledger; reject if insufficient
4. Post debit source / credit destination
5. Commit

```mermaid
sequenceDiagram
  participant Client
  participant API
  participant DB
  Client->>API: POST /transfers + Idempotency-Key
  API->>DB: BEGIN + lock wallets
  API->>DB: derive balance + insert txn/entries
  API->>DB: COMMIT
  API-->>Client: 201 transaction
```

## Cross-currency

If currencies differ, the service looks up a stub FX rate and posts four legs through `clearing:fx` (see [fx.md](fx.md)).

## Idempotency

Mutating transfer requests require header `Idempotency-Key`.

| Scenario | Result |
|----------|--------|
| Same key + same body | Replay stored response |
| Same key + different body | `409 Conflict` |
| Missing header | `400` |

Keys are stored scoped as `transfers` with a SHA-256 of the request body.
