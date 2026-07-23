# Support investigation API

Read-only endpoints for `support` and `admin` roles under `/api/v1/support`.

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/support/users` | Paginated users |
| GET | `/support/users/:id` | User detail |
| GET | `/support/users/:id/wallets` | Wallets + derived balances |
| GET | `/support/wallets/:id` | Wallet detail |
| GET | `/support/wallets/:id/transactions` | Ledger lines |
| GET | `/support/transactions/:id` | Full transaction + entries |
| GET | `/support/webhooks/events?event_id=` | Webhook ingest log |
| GET | `/support/suspicious-events` | Rate-limit / anomaly flags |
| GET | `/support/reconciliation/runs` | Recon history |

Customers cannot access these routes (`403`).
