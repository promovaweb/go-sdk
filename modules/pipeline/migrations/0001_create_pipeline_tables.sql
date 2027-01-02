-- 0001_create_pipeline_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS pipelines (
    id         TEXT      PRIMARY KEY,
    tenant_id  TEXT      NOT NULL,
    name       TEXT      NOT NULL,
    currency   TEXT      NOT NULL DEFAULT 'BRL',
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_pipelines_tenant_created
    ON pipelines (tenant_id, created_at, id);

CREATE TABLE IF NOT EXISTS pipeline_stages (
    id          TEXT    PRIMARY KEY,
    tenant_id   TEXT    NOT NULL,
    pipeline_id TEXT    NOT NULL,
    name        TEXT    NOT NULL,
    position    INTEGER NOT NULL DEFAULT 0,
    probability INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_pipeline_stages_tenant_pipeline
    ON pipeline_stages (tenant_id, pipeline_id, position, id);

CREATE TABLE IF NOT EXISTS pipeline_deals (
    id            TEXT      PRIMARY KEY,
    tenant_id     TEXT      NOT NULL,
    pipeline_id   TEXT      NOT NULL,
    stage_id      TEXT      NOT NULL,
    title         TEXT      NOT NULL,
    value_cents   BIGINT    NOT NULL DEFAULT 0,
    currency      TEXT      NOT NULL DEFAULT 'BRL',
    status        TEXT      NOT NULL DEFAULT 'open',
    owner_id      TEXT      NOT NULL DEFAULT '',
    lost_reason   TEXT      NOT NULL DEFAULT '',
    closed_at     TIMESTAMP NULL,
    history_json  TEXT      NOT NULL DEFAULT '[]',
    metadata_json TEXT      NOT NULL DEFAULT '{}',
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_pipeline_deals_tenant_pipeline
    ON pipeline_deals (tenant_id, pipeline_id, created_at, id);

CREATE INDEX IF NOT EXISTS idx_pipeline_deals_tenant_stage
    ON pipeline_deals (tenant_id, stage_id);

CREATE INDEX IF NOT EXISTS idx_pipeline_deals_tenant_owner
    ON pipeline_deals (tenant_id, owner_id);
