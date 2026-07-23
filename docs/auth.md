# Authentication & RBAC

## Password hashing

Passwords are hashed with **Argon2id** (`golang.org/x/crypto/argon2`). Encoded form:

```text
argon2id$v=19$m=65536,t=1,p=4$<salt>$<hash>
```

## Tokens

| Token | Storage | Lifetime (dev) |
|-------|---------|----------------|
| Access JWT | Client only | 15m |
| Refresh | SHA-256 hash in `refresh_tokens` | 7d |

Refresh **rotation**: on `/auth/refresh`, the old token is revoked and linked to the new one via `replaced_by`. Reuse of a revoked refresh token fails.

JWT claims: `user_id`, `email`, `role`, standard registered claims (`iss`, `exp`, …).

## Endpoints

| Method | Path | Auth | Notes |
|--------|------|------|-------|
| POST | `/api/v1/auth/register` | Public | Creates `customer` |
| POST | `/api/v1/auth/login` | Public | |
| POST | `/api/v1/auth/refresh` | Public | Body: `{ "refresh_token" }` |
| POST | `/api/v1/auth/logout` | Public | Revokes refresh token |

## Roles

| Role | Purpose |
|------|---------|
| `customer` | Own wallets and transfers |
| `support` | Read-only investigation (later) |
| `admin` | Refunds, FX rates, freeze, recon |

Bootstrap admin is created from config (`admin.email` / `admin.password`) if missing.

## Middleware

`RequireAuth` validates Bearer JWT and sets `user_id`, `email`, `role` on the Gin context. `RequireRoles` gates Support/Admin routes.
