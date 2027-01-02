-- 0001_create_users_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS users (
    id            TEXT      PRIMARY KEY,
    tenant_id     TEXT      NOT NULL,
    email         TEXT      NOT NULL,
    name          TEXT      NOT NULL DEFAULT '',
    status        TEXT      NOT NULL DEFAULT 'active',
    roles_json    TEXT      NOT NULL DEFAULT '[]',
    metadata_json TEXT      NOT NULL DEFAULT '{}',
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, email)
);

CREATE INDEX IF NOT EXISTS idx_users_tenant_status
    ON users (tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_users_tenant_created
    ON users (tenant_id, created_at, id);
