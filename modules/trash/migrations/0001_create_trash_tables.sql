CREATE TABLE IF NOT EXISTS trash_items (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    display_name TEXT NOT NULL,
    payload_json TEXT,
    metadata_json TEXT,
    deleted_by TEXT NOT NULL,
    reason TEXT,
    deleted_at TIMESTAMP NOT NULL,
    purge_after TIMESTAMP NOT NULL,
    restored_at TIMESTAMP,
    restored_by TEXT
);

CREATE INDEX IF NOT EXISTS idx_trash_items_tenant_entity_deleted
    ON trash_items (tenant_id, entity_type, deleted_at DESC);

CREATE INDEX IF NOT EXISTS idx_trash_items_tenant_purge_after
    ON trash_items (tenant_id, purge_after);
