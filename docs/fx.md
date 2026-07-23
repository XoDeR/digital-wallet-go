# FX (stubbed)

Rates live in `fx_rates` (seeded for USD/EUR/GBP pairs). There is **no live market feed**.

## APIs

| Method | Path | Role |
|--------|------|------|
| GET | `/api/v1/fx/rates` | Authenticated |
| PUT | `/api/v1/admin/fx/rates` | Admin |

```json
{ "from_ccy": "USD", "to_ccy": "EUR", "rate": 0.92 }
```

## Cross-currency transfer posting

For amount `A` from currency S to T at rate `R`:

| Leg | Account | Direction | Amount | CCY |
|-----|---------|-----------|--------|-----|
| 1 | wallet:from | debit | A | S |
| 2 | clearing:fx | credit | A | S |
| 3 | clearing:fx | debit | round(A×R) | T |
| 4 | wallet:to | credit | round(A×R) | T |

Each currency's debits equal credits. Destination amount is computed with banker's-style `math.Round` on minor units.
