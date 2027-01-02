-- 0001_create_accounts_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS accounts (
    id            TEXT      PRIMARY KEY,
    tenant_id     TEXT      NOT NULL,
    name          TEXT      NOT NULL,
    slug          TEXT      NOT NULL,
    metadata_json TEXT      NOT NULL DEFAULT '{}',
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_accounts_tenant_created
    ON accounts (tenant_id, created_at, id);

CREATE TABLE IF NOT EXISTS account_members (
    tenant_id  TEXT      NOT NULL,
    account_id TEXT      NOT NULL,
    user_id    TEXT      NOT NULL,
    role       TEXT      NOT NULL,
    joined_at  TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, account_id, user_id)
);

CREATE INDEX IF NOT EXISTS idx_account_members_tenant_user
    ON account_members (tenant_id, user_id);

CREATE INDEX IF NOT EXISTS idx_account_members_tenant_account
    ON account_members (tenant_id, account_id, joined_at, user_id);

CREATE TABLE IF NOT EXISTS account_invitations (
    id          TEXT      PRIMARY KEY,
    tenant_id   TEXT      NOT NULL,
    account_id  TEXT      NOT NULL,
    email       TEXT      NOT NULL,
    role        TEXT      NOT NULL,
    invited_by  TEXT      NOT NULL DEFAULT '',
    expires_at  TIMESTAMP NOT NULL,
    accepted_at TIMESTAMP NULL,
    created_at  TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_account_invitations_tenant_account
    ON account_invitations (tenant_id, account_id);

CREATE INDEX IF NOT EXISTS idx_account_invitations_tenant_email
    ON account_invitations (tenant_id, email);
