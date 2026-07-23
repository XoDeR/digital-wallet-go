# Wallet statements (PDF)

`GET /api/v1/wallets/:id/statement.pdf?from=YYYY-MM-DD&to=YYYY-MM-DD`

- Auth required; wallet must belong to the caller
- Opening balance = derived balance before `from`
- Line items = ledger entries in `[from, to)`
- Closing balance = opening ± period movements
- Response: `application/pdf` attachment

Rendered with a simple PDF library (no async job queue).
