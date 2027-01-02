CREATE TABLE IF NOT EXISTS search_documents (
    id TEXT NOT NULL,
    tenant_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    tags_json TEXT NOT NULL DEFAULT '[]',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    allowed_roles_json TEXT NOT NULL DEFAULT '[]',
    visibility TEXT NOT NULL DEFAULT 'internal',
    normalized_text TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_search_documents_tenant_entity
    ON search_documents (tenant_id, entity_type, entity_id);

CREATE INDEX IF NOT EXISTS idx_search_documents_tenant_type_updated
    ON search_documents (tenant_id, entity_type, updated_at DESC);
