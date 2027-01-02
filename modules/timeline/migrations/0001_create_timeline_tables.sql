-- 0001_create_timeline_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS timeline_items (
    id            TEXT      PRIMARY KEY,
    tenant_id     TEXT      NOT NULL,
    subject_type  TEXT      NOT NULL,
    subject_id    TEXT      NOT NULL,
    kind          TEXT      NOT NULL,
    title         TEXT      NOT NULL,
    body          TEXT      NOT NULL DEFAULT '',
    actor_id      TEXT      NOT NULL DEFAULT '',
    actor_type    TEXT      NOT NULL DEFAULT '',
    pinned        BOOLEAN   NOT NULL DEFAULT FALSE,
    archived      BOOLEAN   NOT NULL DEFAULT FALSE,
    metadata_json TEXT      NOT NULL DEFAULT '{}',
    occurred_at   TIMESTAMP NOT NULL,
    created_at    TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_timeline_items_tenant_subject_occurred
    ON timeline_items (tenant_id, subject_type, subject_id, occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_timeline_items_tenant_kind
    ON timeline_items (tenant_id, kind, occurred_at DESC);

CREATE INDEX IF NOT EXISTS idx_timeline_items_tenant_pinned_archived
    ON timeline_items (tenant_id, archived, pinned, occurred_at DESC);
