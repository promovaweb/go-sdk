-- 0001_create_memory_tables.sql
-- Tabelas multi-tenant para ai/memory (compativel com PostgreSQL e SQLite).

CREATE TABLE IF NOT EXISTS ai_memory_items (
    id                TEXT    NOT NULL,
    tenant_id         TEXT    NOT NULL,
    subject_kind      TEXT    NOT NULL,
    subject_id        TEXT    NOT NULL,
    kind              TEXT    NOT NULL,
    mem_key           TEXT    NOT NULL DEFAULT '',
    content           TEXT    NOT NULL,
    confidence        REAL    NOT NULL DEFAULT 1.0,
    source_session_id TEXT    NOT NULL DEFAULT '',
    tags_json         TEXT    NOT NULL DEFAULT '[]',
    metadata_json     TEXT    NOT NULL DEFAULT '{}',
    expires_at        TEXT,
    created_at        TEXT    NOT NULL,
    updated_at        TEXT    NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_ai_memory_items_tenant_subject
    ON ai_memory_items (tenant_id, subject_kind, subject_id, kind);

CREATE INDEX IF NOT EXISTS idx_ai_memory_items_tenant_key
    ON ai_memory_items (tenant_id, subject_kind, subject_id, kind, mem_key);

CREATE INDEX IF NOT EXISTS idx_ai_memory_items_tenant_expires
    ON ai_memory_items (tenant_id, expires_at);

CREATE TABLE IF NOT EXISTS ai_memory_corrections (
    id               TEXT NOT NULL,
    tenant_id        TEXT NOT NULL,
    agent_id         TEXT NOT NULL,
    input_text       TEXT NOT NULL,
    wrong_output     TEXT NOT NULL,
    corrected_output TEXT NOT NULL,
    rule_text        TEXT NOT NULL,
    created_at       TEXT NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_ai_memory_corrections_tenant_agent
    ON ai_memory_corrections (tenant_id, agent_id, created_at);
