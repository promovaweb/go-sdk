-- 0001_create_medialibrary_tables.sql
-- Compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS medialibrary_items (
    id            TEXT PRIMARY KEY,
    tenant_id     TEXT NOT NULL,
    owner_kind    TEXT NOT NULL,
    owner_id      TEXT NOT NULL,
    collection    TEXT NOT NULL DEFAULT '',
    filename      TEXT NOT NULL,
    original_name TEXT NOT NULL,
    storage_key   TEXT NOT NULL,
    mime_type     TEXT NOT NULL,
    kind          TEXT NOT NULL,
    byte_size     BIGINT NOT NULL DEFAULT 0,
    sha256        TEXT NOT NULL DEFAULT '',
    width         INTEGER NOT NULL DEFAULT 0,
    height        INTEGER NOT NULL DEFAULT 0,
    duration_sec  INTEGER NOT NULL DEFAULT 0,
    tags_json     TEXT NOT NULL DEFAULT '[]',
    variants_json TEXT NOT NULL DEFAULT '[]',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    uploaded_by   TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_medialibrary_items_tenant
    ON medialibrary_items (tenant_id);

CREATE INDEX IF NOT EXISTS idx_medialibrary_items_tenant_owner
    ON medialibrary_items (tenant_id, owner_kind, owner_id);

CREATE INDEX IF NOT EXISTS idx_medialibrary_items_tenant_collection
    ON medialibrary_items (tenant_id, collection);

CREATE INDEX IF NOT EXISTS idx_medialibrary_items_tenant_kind
    ON medialibrary_items (tenant_id, kind);

CREATE TABLE IF NOT EXISTS medialibrary_targets (
    tenant_id   TEXT NOT NULL,
    media_id    TEXT NOT NULL,
    target_type TEXT NOT NULL,
    target_id   TEXT NOT NULL,
    created_at  TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, media_id, target_type, target_id)
);

CREATE INDEX IF NOT EXISTS idx_medialibrary_targets_tenant_target
    ON medialibrary_targets (tenant_id, target_type, target_id);

CREATE INDEX IF NOT EXISTS idx_medialibrary_targets_tenant_media
    ON medialibrary_targets (tenant_id, media_id);
