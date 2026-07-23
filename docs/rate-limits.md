# Suspicious-activity rate limits

DB-backed counters (no Redis). Breaches return `429` and may create rows in `suspicious_events` (visible to Support).

| Rule | Window | Limit | Flag |
|------|--------|-------|------|
| Failed logins per email+IP | 15m | 10 | yes |
| Transfers per user | 1m | 5 | yes |
| Transfers per user | 1h | 50 | yes |
| Transfer amount velocity | 1h | 100_000_000 minor (~$1M USD) | yes |
| Webhook calls per IP | 1m | 60 | no (avoid flood) |

Admin can freeze wallets as remediation.
