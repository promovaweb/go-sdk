-- 0001_create_contacts_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS contacts (
    id                 TEXT      PRIMARY KEY,
    tenant_id          TEXT      NOT NULL,
    name               TEXT      NOT NULL DEFAULT '',
    email              TEXT      NOT NULL DEFAULT '',
    phone              TEXT      NOT NULL DEFAULT '',
    handle             TEXT      NOT NULL DEFAULT '',
    company            TEXT      NOT NULL DEFAULT '',
    role               TEXT      NOT NULL DEFAULT '',
    owner_id           TEXT      NOT NULL DEFAULT '',
    tags_json          TEXT      NOT NULL DEFAULT '[]',
    custom_fields_json TEXT      NOT NULL DEFAULT '{}',
    notes              TEXT      NOT NULL DEFAULT '',
    created_at         TIMESTAMP NOT NULL,
    updated_at         TIMESTAMP NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_contacts_tenant_email_unique
    ON contacts (tenant_id, email)
    WHERE email <> '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_contacts_tenant_phone_unique
    ON contacts (tenant_id, phone)
    WHERE phone <> '';

CREATE INDEX IF NOT EXISTS idx_contacts_tenant_handle
    ON contacts (tenant_id, handle);

CREATE INDEX IF NOT EXISTS idx_contacts_tenant_owner
    ON contacts (tenant_id, owner_id);

CREATE INDEX IF NOT EXISTS idx_contacts_tenant_created
    ON contacts (tenant_id, created_at, id);
