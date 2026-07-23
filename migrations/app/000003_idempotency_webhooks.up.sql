CREATE TABLE idempotency_keys (
    id              UUID PRIMARY KEY,
    scope           TEXT NOT NULL,
    key             TEXT NOT NULL,
    user_id         UUID REFERENCES users(id),
    request_hash    TEXT NOT NULL,
    response_code   INT NOT NULL,
    response_body   JSONB NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (scope, key)
);

CREATE INDEX idx_idempotency_created ON idempotency_keys (created_at);

CREATE TABLE webhook_events (
    id              UUID PRIMARY KEY,
    event_id        TEXT NOT NULL UNIQUE,
    payload         JSONB NOT NULL,
    processed_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
