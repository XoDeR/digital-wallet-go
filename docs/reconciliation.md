# Reconciliation & refunds

## Refunds

`POST /api/v1/admin/refunds` (Admin, `Idempotency-Key`):

```json
{ "transaction_id": "...", "reason": "customer request" }
```

Creates a new `refund` ledger transaction with **opposite** debit/credit entries linked via `reverses_transaction_id`. Original history is never deleted or updated.

## Freeze

- `POST /api/v1/admin/wallets/:id/freeze`
- `POST /api/v1/admin/wallets/:id/unfreeze`

Frozen wallets cannot receive deposits or participate in transfers.

## Reconciliation job

Nightly (default `0 2 * * *` via `cmd/worker`) and on-demand:

- `POST /api/v1/admin/reconciliation/runs`
- `GET /api/v1/admin/reconciliation/runs`
- `GET /api/v1/support/reconciliation/runs` (read-only)

### What it checks

1. Per-currency sum of debits vs credits across all ledger entries
2. Count of transaction/currency groups where debits ≠ credits

Results are stored in `reconciliation_runs` with status `ok` or `imbalance`. The job **never mutates** the ledger to “fix” an imbalance.
