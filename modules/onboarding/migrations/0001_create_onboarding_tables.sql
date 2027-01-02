-- 0001_create_onboarding_tables.sql
-- Tabelas multi-tenant fail-closed do módulo modules/onboarding.

CREATE TABLE IF NOT EXISTS onboarding_step_states (
    tenant_id TEXT NOT NULL,
    flow_key TEXT NOT NULL,
    subject_kind TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    step_key TEXT NOT NULL,
    status TEXT NOT NULL,
    actor_id TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    updated_at TEXT NOT NULL,
    PRIMARY KEY (tenant_id, flow_key, subject_kind, subject_id, step_key)
);

CREATE INDEX IF NOT EXISTS idx_onboarding_step_states_tenant_flow_subject
    ON onboarding_step_states (tenant_id, flow_key, subject_kind, subject_id);

CREATE INDEX IF NOT EXISTS idx_onboarding_step_states_tenant_status
    ON onboarding_step_states (tenant_id, flow_key, status);

CREATE TABLE IF NOT EXISTS onboarding_flow_dismissals (
    tenant_id TEXT NOT NULL,
    flow_key TEXT NOT NULL,
    subject_kind TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    actor_id TEXT NOT NULL DEFAULT '',
    dismissed_at TEXT NOT NULL,
    PRIMARY KEY (tenant_id, flow_key, subject_kind, subject_id)
);

CREATE INDEX IF NOT EXISTS idx_onboarding_flow_dismissals_tenant_subject
    ON onboarding_flow_dismissals (tenant_id, subject_kind, subject_id);

CREATE TABLE IF NOT EXISTS onboarding_wizard_sessions (
    id TEXT NOT NULL,
    tenant_id TEXT NOT NULL,
    wizard_key TEXT NOT NULL,
    subject_kind TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    current_step_key TEXT NOT NULL,
    completed_steps_json TEXT NOT NULL DEFAULT '[]',
    skipped_steps_json TEXT NOT NULL DEFAULT '[]',
    answers_json TEXT NOT NULL DEFAULT '{}',
    status TEXT NOT NULL,
    started_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    completed_at TEXT,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_onboarding_wizard_sessions_tenant_subject_status
    ON onboarding_wizard_sessions (tenant_id, wizard_key, subject_kind, subject_id, status, updated_at DESC);
