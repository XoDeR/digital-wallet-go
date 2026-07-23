# Ledger model

Balances are **derived from ledger entries**. There is no mutable balance column that applications edit.

## Chart of accounts

| Account code | Type | Meaning |
|--------------|------|---------|
| `wallet:{wallet_id}` | liability | Customer wallet funds |
| `clearing:payments:{CCY}` | asset | Mock payment provider clearing |
| `clearing:fx` | asset | FX conversion clearing |
| `system:fees:{CCY}` | revenue | Reserved |

## Double-entry rule

Every money movement creates a `ledger_transactions` row plus two or more `ledger_entries` in **one DB transaction**.

For each currency involved, total debits must equal total credits (`ValidateBalanced`).

### Wallet balance (liability)

```text
balance = SUM(credits) - SUM(debits)  on the wallet ledger account
```

### Deposit (webhook / funding)

| Debit | Credit |
|-------|--------|
| `clearing:payments:{CCY}` | `wallet:{id}` |

### Same-currency transfer A → B

| Debit | Credit |
|-------|--------|
| `wallet:A` | `wallet:B` |

### Cross-currency transfer

Uses stub FX rates and `clearing:fx` so each currency subset balances (see `docs/fx.md` when shipped).

### Refund / reversal

Appends opposite entries linked via `reverses_transaction_id`. History is never deleted.

## Creating a wallet

`POST /api/v1/wallets` with `{ "currency": "USD" }` creates:

1. A `wallets` row
2. A matching `ledger_accounts` row (`wallet:{id}`)

Balance starts at `0` until deposits or transfers credit the account.
