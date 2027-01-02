-- 0001_create_companycontext_tables.sql
-- Tabelas multi-tenant do módulo modules/companycontext.

CREATE TABLE IF NOT EXISTS company_profiles (
    tenant_id              TEXT PRIMARY KEY,
    name                   TEXT NOT NULL,
    legal_name             TEXT NOT NULL DEFAULT '',
    segment                TEXT NOT NULL DEFAULT '',
    description            TEXT NOT NULL DEFAULT '',
    website                TEXT NOT NULL DEFAULT '',
    support_email          TEXT NOT NULL DEFAULT '',
    support_phone          TEXT NOT NULL DEFAULT '',
    business_hours_summary TEXT NOT NULL DEFAULT '',
    tone_of_voice          TEXT NOT NULL DEFAULT '',
    writing_rules_json     TEXT NOT NULL DEFAULT '[]',
    forbidden_claims_json  TEXT NOT NULL DEFAULT '[]',
    updated_at             TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS company_policies (
    id               TEXT NOT NULL,
    tenant_id        TEXT NOT NULL,
    category         TEXT NOT NULL,
    title            TEXT NOT NULL,
    content_markdown TEXT NOT NULL,
    priority         INTEGER NOT NULL DEFAULT 0,
    active           INTEGER NOT NULL DEFAULT 1,
    tags_json        TEXT NOT NULL DEFAULT '[]',
    created_at       TEXT NOT NULL,
    updated_at       TEXT NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_company_policies_tenant_cat_active
    ON company_policies (tenant_id, category, active, priority DESC);

CREATE TABLE IF NOT EXISTS company_ownership_rules (
    id              TEXT NOT NULL,
    tenant_id       TEXT NOT NULL,
    topic           TEXT NOT NULL,
    keywords_json   TEXT NOT NULL DEFAULT '[]',
    owner_type      TEXT NOT NULL,
    owner_id        TEXT NOT NULL,
    owner_name      TEXT NOT NULL,
    escalation_note TEXT NOT NULL DEFAULT '',
    priority        INTEGER NOT NULL DEFAULT 0,
    active          INTEGER NOT NULL DEFAULT 1,
    created_at      TEXT NOT NULL,
    updated_at      TEXT NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_company_ownership_rules_tenant_active
    ON company_ownership_rules (tenant_id, active, priority DESC);

CREATE TABLE IF NOT EXISTS company_standard_replies (
    id            TEXT NOT NULL,
    tenant_id     TEXT NOT NULL,
    slug          TEXT NOT NULL,
    category      TEXT NOT NULL,
    title         TEXT NOT NULL,
    template_body TEXT NOT NULL,
    channel       TEXT NOT NULL DEFAULT 'all',
    tags_json     TEXT NOT NULL DEFAULT '[]',
    created_at    TEXT NOT NULL,
    updated_at    TEXT NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_company_standard_replies_tenant_channel
    ON company_standard_replies (tenant_id, channel, category);
