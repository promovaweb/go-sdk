CREATE TABLE IF NOT EXISTS ai_approval_policies (
    id            TEXT PRIMARY KEY,
    tenant_id     TEXT NOT NULL,
    agent_id      TEXT NOT NULL DEFAULT '',
    tool_pattern  TEXT NOT NULL,
    decision      TEXT NOT NULL,
    expires_after BIGINT NOT NULL DEFAULT 0,
    description   TEXT NOT NULL DEFAULT '',
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_approval_policies_tenant_agent
    ON ai_approval_policies (tenant_id, agent_id, tool_pattern);

CREATE TABLE IF NOT EXISTS ai_approval_requests (
    id               TEXT PRIMARY KEY,
    tenant_id        TEXT NOT NULL,
    agent_id         TEXT NOT NULL,
    session_id       TEXT NOT NULL DEFAULT '',
    tool_name        TEXT NOT NULL,
    server_name      TEXT NOT NULL DEFAULT '',
    summary          TEXT NOT NULL,
    arguments        TEXT NOT NULL DEFAULT '',
    edited_arguments TEXT NOT NULL DEFAULT '',
    status           TEXT NOT NULL,
    requested_by     TEXT NOT NULL DEFAULT '',
    decided_by       TEXT NOT NULL DEFAULT '',
    decision_note    TEXT NOT NULL DEFAULT '',
    execution_result TEXT NOT NULL DEFAULT '',
    execution_error  TEXT NOT NULL DEFAULT '',
    expires_at       TIMESTAMP NULL,
    created_at       TIMESTAMP NOT NULL,
    decided_at       TIMESTAMP NULL,
    executed_at      TIMESTAMP NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_approval_requests_tenant_status
    ON ai_approval_requests (tenant_id, status, created_at);

CREATE INDEX IF NOT EXISTS idx_ai_approval_requests_tenant_agent
    ON ai_approval_requests (tenant_id, agent_id, status);
