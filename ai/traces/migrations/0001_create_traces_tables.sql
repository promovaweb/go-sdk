CREATE TABLE IF NOT EXISTS ai_traces (
    id                  TEXT PRIMARY KEY,
    tenant_id           TEXT NOT NULL,
    actor_id            TEXT NOT NULL DEFAULT '',
    agent_id            TEXT NOT NULL DEFAULT '',
    session_id          TEXT NOT NULL DEFAULT '',
    provider            TEXT NOT NULL,
    model               TEXT NOT NULL,
    status              TEXT NOT NULL,
    input_tokens        BIGINT NOT NULL DEFAULT 0,
    output_tokens       BIGINT NOT NULL DEFAULT 0,
    cached_input_tokens BIGINT NOT NULL DEFAULT 0,
    total_tokens        BIGINT NOT NULL DEFAULT 0,
    cost_micro_cents    BIGINT NOT NULL DEFAULT 0,
    ttft_ns             BIGINT NOT NULL DEFAULT 0,
    latency_ns          BIGINT NOT NULL DEFAULT 0,
    tool_calls          INTEGER NOT NULL DEFAULT 0,
    prompt_preview      TEXT NOT NULL DEFAULT '',
    response_preview    TEXT NOT NULL DEFAULT '',
    error_message       TEXT NOT NULL DEFAULT '',
    metadata_json       TEXT NOT NULL DEFAULT '{}',
    created_at          TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_traces_tenant_created
    ON ai_traces (tenant_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ai_traces_tenant_agent
    ON ai_traces (tenant_id, agent_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ai_traces_tenant_actor
    ON ai_traces (tenant_id, actor_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ai_traces_tenant_model
    ON ai_traces (tenant_id, provider, model, created_at DESC);

CREATE TABLE IF NOT EXISTS ai_tool_call_logs (
    id               TEXT PRIMARY KEY,
    tenant_id        TEXT NOT NULL,
    trace_id         TEXT NOT NULL DEFAULT '',
    actor_id         TEXT NOT NULL DEFAULT '',
    agent_id         TEXT NOT NULL DEFAULT '',
    connector        TEXT NOT NULL,
    tool_name        TEXT NOT NULL,
    status           TEXT NOT NULL,
    duration_ns      BIGINT NOT NULL DEFAULT 0,
    request_redacted TEXT NOT NULL DEFAULT '',
    response_preview TEXT NOT NULL DEFAULT '',
    error_message    TEXT NOT NULL DEFAULT '',
    created_at       TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_tool_call_logs_tenant_created
    ON ai_tool_call_logs (tenant_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ai_tool_call_logs_tenant_agent
    ON ai_tool_call_logs (tenant_id, agent_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_ai_tool_call_logs_tenant_trace
    ON ai_tool_call_logs (tenant_id, trace_id);
