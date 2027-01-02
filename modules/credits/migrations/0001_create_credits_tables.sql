-- 0001_create_credits_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS credit_lots (
    id         TEXT      PRIMARY KEY,
    tenant_id  TEXT      NOT NULL,
    wallet_id  TEXT      NOT NULL,
    remaining  BIGINT    NOT NULL DEFAULT 0,
    expires_at TIMESTAMP NULL,
    created_at TIMESTAMP NOT NULL,
    seq        BIGINT    NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_credit_lots_tenant_wallet
    ON credit_lots (tenant_id, wallet_id, expires_at, seq);

CREATE TABLE IF NOT EXISTS credit_ledger_entries (
    id              TEXT      PRIMARY KEY,
    tenant_id       TEXT      NOT NULL,
    wallet_id       TEXT      NOT NULL,
    actor_id        TEXT      NOT NULL DEFAULT '',
    kind            TEXT      NOT NULL,
    amount          BIGINT    NOT NULL,
    balance_after   BIGINT    NOT NULL,
    idempotency_key TEXT      NOT NULL DEFAULT '',
    source          TEXT      NOT NULL DEFAULT '',
    meter           TEXT      NOT NULL DEFAULT '',
    expires_at      TIMESTAMP NULL,
    metadata_json   TEXT      NOT NULL DEFAULT '{}',
    created_at      TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_credit_ledger_tenant_wallet
    ON credit_ledger_entries (tenant_id, wallet_id, created_at, id);

CREATE INDEX IF NOT EXISTS idx_credit_ledger_tenant_idemp
    ON credit_ledger_entries (tenant_id, wallet_id, kind, idempotency_key);

CREATE TABLE IF NOT EXISTS credit_holds (
    id               TEXT      PRIMARY KEY,
    tenant_id        TEXT      NOT NULL,
    wallet_id        TEXT      NOT NULL,
    amount           BIGINT    NOT NULL,
    status           TEXT      NOT NULL,
    idempotency_key  TEXT      NOT NULL DEFAULT '',
    allocations_json TEXT      NOT NULL DEFAULT '[]',
    created_at       TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_credit_holds_tenant_wallet
    ON credit_holds (tenant_id, wallet_id, status);

CREATE INDEX IF NOT EXISTS idx_credit_holds_tenant_idemp
    ON credit_holds (tenant_id, wallet_id, idempotency_key);
