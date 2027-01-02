CREATE TABLE IF NOT EXISTS custom_field_definitions (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    field_key TEXT NOT NULL,
    label TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    field_group TEXT NOT NULL DEFAULT '',
    position INTEGER NOT NULL DEFAULT 0,
    field_type TEXT NOT NULL,
    validation_json TEXT NOT NULL DEFAULT '{}',
    default_value_json TEXT,
    searchable BOOLEAN NOT NULL DEFAULT FALSE,
    read_only BOOLEAN NOT NULL DEFAULT FALSE,
    internal_only BOOLEAN NOT NULL DEFAULT FALSE,
    active BOOLEAN NOT NULL DEFAULT TRUE,
    archived_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, entity_type, field_key)
);

CREATE INDEX IF NOT EXISTS idx_custom_field_defs_tenant_entity_pos
    ON custom_field_definitions (tenant_id, entity_type, active, position ASC, field_key ASC);

CREATE TABLE IF NOT EXISTS custom_field_values (
    tenant_id TEXT NOT NULL,
    entity_type TEXT NOT NULL,
    entity_id TEXT NOT NULL,
    field_key TEXT NOT NULL,
    field_type TEXT NOT NULL,
    value_json TEXT NOT NULL,
    value_text TEXT,
    value_number DOUBLE PRECISION,
    value_int BIGINT,
    value_bool BOOLEAN,
    updated_by TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, entity_type, entity_id, field_key)
);

CREATE INDEX IF NOT EXISTS idx_custom_field_values_tenant_entity
    ON custom_field_values (tenant_id, entity_type, entity_id);

CREATE INDEX IF NOT EXISTS idx_custom_field_values_tenant_key_text
    ON custom_field_values (tenant_id, entity_type, field_key, value_text);

CREATE INDEX IF NOT EXISTS idx_custom_field_values_tenant_key_number
    ON custom_field_values (tenant_id, entity_type, field_key, value_number);

CREATE INDEX IF NOT EXISTS idx_custom_field_values_tenant_key_int
    ON custom_field_values (tenant_id, entity_type, field_key, value_int);
