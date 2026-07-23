CREATE TABLE reconciliation_runs (
    id              UUID PRIMARY KEY,
    status          TEXT NOT NULL CHECK (status IN ('ok', 'imbalance')),
    debit_total     BIGINT NOT NULL DEFAULT 0,
    credit_total    BIGINT NOT NULL DEFAULT 0,
    imbalance       BIGINT NOT NULL DEFAULT 0,
    details         JSONB NOT NULL DEFAULT '{}'::jsonb,
    notes           TEXT,
    started_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reconciliation_runs_started ON reconciliation_runs (started_at DESC);

CREATE TABLE rate_limit_buckets (
    bucket_key      TEXT NOT NULL,
    window_start    TIMESTAMPTZ NOT NULL,
    count           INT NOT NULL DEFAULT 0,
    amount_minor    BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (bucket_key, window_start)
);

CREATE TABLE suspicious_events (
    id              UUID PRIMARY KEY,
    actor_key       TEXT NOT NULL,
    action          TEXT NOT NULL,
    reason          TEXT NOT NULL,
    metadata        JSONB NOT NULL DEFAULT '{}'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_suspicious_events_created ON suspicious_events (created_at DESC);
CREATE INDEX idx_suspicious_events_actor ON suspicious_events (actor_key);
