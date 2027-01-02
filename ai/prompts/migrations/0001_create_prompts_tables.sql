CREATE TABLE IF NOT EXISTS ai_prompt_templates (
    id             TEXT PRIMARY KEY,
    tenant_id      TEXT NOT NULL,
    slug           TEXT NOT NULL,
    name           TEXT NOT NULL,
    description    TEXT NOT NULL DEFAULT '',
    active_version INTEGER NOT NULL DEFAULT 0,
    tags_json      TEXT NOT NULL DEFAULT '[]',
    created_at     TEXT NOT NULL,
    updated_at     TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_prompt_templates_tenant_slug
    ON ai_prompt_templates (tenant_id, slug);

CREATE INDEX IF NOT EXISTS idx_ai_prompt_templates_tenant
    ON ai_prompt_templates (tenant_id);

CREATE TABLE IF NOT EXISTS ai_prompt_versions (
    id             TEXT PRIMARY KEY,
    tenant_id      TEXT NOT NULL,
    template_id    TEXT NOT NULL,
    version        INTEGER NOT NULL,
    status         TEXT NOT NULL,
    body           TEXT NOT NULL,
    variables_json TEXT NOT NULL DEFAULT '[]',
    changelog      TEXT NOT NULL DEFAULT '',
    created_by     TEXT NOT NULL DEFAULT '',
    created_at     TEXT NOT NULL,
    published_at   TEXT NOT NULL DEFAULT ''
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_prompt_versions_tenant_tpl_ver
    ON ai_prompt_versions (tenant_id, template_id, version);

CREATE INDEX IF NOT EXISTS idx_ai_prompt_versions_tenant_tpl_status
    ON ai_prompt_versions (tenant_id, template_id, status);

CREATE TABLE IF NOT EXISTS ai_prompt_experiments (
    id            TEXT PRIMARY KEY,
    tenant_id     TEXT NOT NULL,
    template_id   TEXT NOT NULL,
    name          TEXT NOT NULL,
    active        INTEGER NOT NULL DEFAULT 0,
    variants_json TEXT NOT NULL DEFAULT '[]',
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_ai_prompt_experiments_tenant_tpl
    ON ai_prompt_experiments (tenant_id, template_id, active);

CREATE TABLE IF NOT EXISTS ai_playbooks (
    id               TEXT PRIMARY KEY,
    tenant_id        TEXT NOT NULL,
    slug             TEXT NOT NULL,
    name             TEXT NOT NULL,
    description      TEXT NOT NULL DEFAULT '',
    triggers_json    TEXT NOT NULL DEFAULT '[]',
    tags_json        TEXT NOT NULL DEFAULT '[]',
    steps_json       TEXT NOT NULL DEFAULT '[]',
    escalation_json  TEXT NOT NULL DEFAULT '[]',
    active           INTEGER NOT NULL DEFAULT 1,
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_playbooks_tenant_slug
    ON ai_playbooks (tenant_id, slug);

CREATE INDEX IF NOT EXISTS idx_ai_playbooks_tenant_active
    ON ai_playbooks (tenant_id, active);

CREATE TABLE IF NOT EXISTS ai_personas (
    id                TEXT PRIMARY KEY,
    tenant_id         TEXT NOT NULL,
    slug              TEXT NOT NULL,
    name              TEXT NOT NULL,
    voice             TEXT NOT NULL DEFAULT '',
    language          TEXT NOT NULL DEFAULT '',
    tone              TEXT NOT NULL DEFAULT '',
    guidelines_json   TEXT NOT NULL DEFAULT '[]',
    forbidden_json    TEXT NOT NULL DEFAULT '[]',
    channel_rules_json TEXT NOT NULL DEFAULT '{}',
    created_at        TEXT NOT NULL,
    updated_at        TEXT NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_ai_personas_tenant_slug
    ON ai_personas (tenant_id, slug);

CREATE INDEX IF NOT EXISTS idx_ai_personas_tenant
    ON ai_personas (tenant_id);
