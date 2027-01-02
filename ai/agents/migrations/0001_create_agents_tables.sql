-- 0001_create_agents_tables.sql
-- Tabelas multi-tenant para ai/agents (compativel com Postgres, SQLite, MySQL e Cloudflare D1).

CREATE TABLE IF NOT EXISTS agent_definitions (
    tenant_id            TEXT    NOT NULL,
    id                   TEXT    NOT NULL,
    name                 TEXT    NOT NULL,
    description          TEXT    NOT NULL DEFAULT '',
    system_prompt        TEXT    NOT NULL DEFAULT '',
    model                TEXT    NOT NULL DEFAULT '',
    provider_name        TEXT    NOT NULL DEFAULT '',
    temperature          REAL,
    max_steps            INTEGER NOT NULL DEFAULT 8,
    max_cost_micro_cents BIGINT  NOT NULL DEFAULT 0,
    max_tokens           BIGINT  NOT NULL DEFAULT 0,
    knowledge_base_ids   TEXT    NOT NULL DEFAULT '[]',
    allowed_tools        TEXT    NOT NULL DEFAULT '[]',
    fallback_to_human    INTEGER NOT NULL DEFAULT 0,
    metadata_json        TEXT    NOT NULL DEFAULT '{}',
    active               INTEGER NOT NULL DEFAULT 1,
    created_at           TEXT    NOT NULL,
    updated_at           TEXT    NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_agent_definitions_tenant_active
    ON agent_definitions (tenant_id, active);

CREATE TABLE IF NOT EXISTS agent_sessions (
    tenant_id   TEXT NOT NULL,
    session_id  TEXT NOT NULL,
    agent_id    TEXT NOT NULL DEFAULT '',
    created_at  TEXT NOT NULL,
    updated_at  TEXT NOT NULL,
    PRIMARY KEY (tenant_id, session_id)
);

CREATE INDEX IF NOT EXISTS idx_agent_sessions_tenant_updated
    ON agent_sessions (tenant_id, updated_at);

CREATE TABLE IF NOT EXISTS agent_messages (
    id              TEXT    NOT NULL,
    tenant_id       TEXT    NOT NULL,
    session_id      TEXT    NOT NULL,
    seq             BIGINT  NOT NULL,
    role            TEXT    NOT NULL,
    content         TEXT    NOT NULL DEFAULT '',
    parts_json      TEXT    NOT NULL DEFAULT '[]',
    tool_call_id    TEXT    NOT NULL DEFAULT '',
    tool_calls_json TEXT    NOT NULL DEFAULT '[]',
    created_at      TEXT    NOT NULL,
    PRIMARY KEY (tenant_id, session_id, seq)
);

CREATE INDEX IF NOT EXISTS idx_agent_messages_tenant_session_seq
    ON agent_messages (tenant_id, session_id, seq);
