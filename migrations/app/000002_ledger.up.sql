-- Currencies, wallets, ledger accounts/transactions/entries, FX rates seed
CREATE TABLE currencies (
    code         CHAR(3) PRIMARY KEY,
    minor_unit   SMALLINT NOT NULL DEFAULT 2,
    active       BOOLEAN NOT NULL DEFAULT TRUE
);

INSERT INTO currencies (code, minor_unit, active) VALUES
    ('USD', 2, TRUE),
    ('EUR', 2, TRUE),
    ('GBP', 2, TRUE);

CREATE TABLE wallets (
    id              UUID PRIMARY KEY,
    owner_user_id   UUID NOT NULL REFERENCES users(id),
    currency        CHAR(3) NOT NULL REFERENCES currencies(code),
    status          TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'frozen')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_wallets_owner ON wallets (owner_user_id);

CREATE TABLE ledger_accounts (
    id              UUID PRIMARY KEY,
    code            TEXT NOT NULL UNIQUE,
    account_type    TEXT NOT NULL CHECK (account_type IN ('asset', 'liability', 'revenue', 'expense')),
    currency        CHAR(3) NOT NULL REFERENCES currencies(code),
    wallet_id       UUID REFERENCES wallets(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_accounts_wallet ON ledger_accounts (wallet_id);

CREATE TABLE ledger_transactions (
    id                      UUID PRIMARY KEY,
    txn_type                TEXT NOT NULL CHECK (txn_type IN ('deposit', 'transfer', 'fx_transfer', 'refund')),
    reference               TEXT,
    description             TEXT,
    reverses_transaction_id UUID REFERENCES ledger_transactions(id),
    fx_rate                 NUMERIC(18, 8),
    src_currency            CHAR(3) REFERENCES currencies(code),
    dst_currency            CHAR(3) REFERENCES currencies(code),
    src_amount_minor        BIGINT,
    dst_amount_minor        BIGINT,
    created_by              UUID REFERENCES users(id),
    created_at              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE ledger_entries (
    id                  UUID PRIMARY KEY,
    transaction_id      UUID NOT NULL REFERENCES ledger_transactions(id),
    account_id          UUID NOT NULL REFERENCES ledger_accounts(id),
    direction           TEXT NOT NULL CHECK (direction IN ('debit', 'credit')),
    amount_minor        BIGINT NOT NULL CHECK (amount_minor > 0),
    currency            CHAR(3) NOT NULL REFERENCES currencies(code),
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_ledger_entries_txn ON ledger_entries (transaction_id);
CREATE INDEX idx_ledger_entries_account ON ledger_entries (account_id);

CREATE TABLE fx_rates (
    from_ccy    CHAR(3) NOT NULL REFERENCES currencies(code),
    to_ccy      CHAR(3) NOT NULL REFERENCES currencies(code),
    rate        NUMERIC(18, 8) NOT NULL CHECK (rate > 0),
    as_of       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (from_ccy, to_ccy),
    CHECK (from_ccy <> to_ccy)
);

INSERT INTO fx_rates (from_ccy, to_ccy, rate) VALUES
    ('USD', 'EUR', 0.92000000),
    ('EUR', 'USD', 1.08700000),
    ('USD', 'GBP', 0.79000000),
    ('GBP', 'USD', 1.26600000),
    ('EUR', 'GBP', 0.86000000),
    ('GBP', 'EUR', 1.16300000);

INSERT INTO ledger_accounts (id, code, account_type, currency, wallet_id) VALUES
    ('019f9000-0001-7000-8000-000000000001', 'clearing:payments:USD', 'asset', 'USD', NULL),
    ('019f9000-0001-7000-8000-000000000002', 'clearing:payments:EUR', 'asset', 'EUR', NULL),
    ('019f9000-0001-7000-8000-000000000003', 'clearing:payments:GBP', 'asset', 'GBP', NULL),
    ('019f9000-0001-7000-8000-000000000010', 'clearing:fx', 'asset', 'USD', NULL),
    ('019f9000-0001-7000-8000-000000000021', 'system:fees:USD', 'revenue', 'USD', NULL),
    ('019f9000-0001-7000-8000-000000000022', 'system:fees:EUR', 'revenue', 'EUR', NULL),
    ('019f9000-0001-7000-8000-000000000023', 'system:fees:GBP', 'revenue', 'GBP', NULL);
