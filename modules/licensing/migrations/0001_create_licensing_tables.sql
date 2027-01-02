-- 0001_create_licensing_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS licenses (
    id                TEXT      PRIMARY KEY,
    tenant_id         TEXT      NOT NULL,
    license_key       TEXT      NOT NULL,
    product           TEXT      NOT NULL,
    plan              TEXT      NOT NULL,
    customer_id       TEXT      NOT NULL DEFAULT '',
    status            TEXT      NOT NULL,
    max_activations   INTEGER   NOT NULL DEFAULT 1,
    entitlements_json TEXT      NOT NULL DEFAULT '[]',
    expires_at        TIMESTAMP NULL,
    metadata_json     TEXT      NOT NULL DEFAULT '{}',
    created_at        TIMESTAMP NOT NULL,
    updated_at        TIMESTAMP NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_licenses_tenant_key
    ON licenses (tenant_id, license_key);

CREATE INDEX IF NOT EXISTS idx_licenses_tenant_customer
    ON licenses (tenant_id, customer_id);

CREATE INDEX IF NOT EXISTS idx_licenses_tenant_status
    ON licenses (tenant_id, status);

CREATE TABLE IF NOT EXISTS license_activations (
    tenant_id    TEXT      NOT NULL,
    license_id   TEXT      NOT NULL,
    fingerprint  TEXT      NOT NULL,
    label        TEXT      NOT NULL DEFAULT '',
    activated_at TIMESTAMP NOT NULL,
    last_seen_at TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, license_id, fingerprint)
);

CREATE INDEX IF NOT EXISTS idx_license_activations_tenant_license
    ON license_activations (tenant_id, license_id, activated_at);
