# Payment webhooks

Mock payment provider deposits settle via:

`POST /api/v1/webhooks/payments`

## HMAC

- Header: `X-Signature`
- Algorithm: HMAC-SHA256 hex digest of the **raw body**
- Secret: `webhook.hmac_secret` / `WEBHOOK_HMAC_SECRET`

## Payload

```json
{
  "event_id": "evt_123",
  "type": "payment.settled",
  "wallet_id": "<uuid>",
  "amount_minor": 5000,
  "currency": "USD"
}
```

## Processing

1. Verify HMAC
2. Deduplicate on `event_id`
3. In one DB transaction: post deposit (debit `clearing:payments:{CCY}`, credit wallet) and record the webhook event

```mermaid
flowchart LR
  Provider --> HMAC[Verify X-Signature]
  HMAC --> Dedup[Unique event_id]
  Dedup --> Post[Deposit ledger pair]
  Post --> Done[200 OK]
```

Replay of the same `event_id` returns success without double-posting.
