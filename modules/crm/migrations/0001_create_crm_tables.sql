-- 0001_create_crm_tables.sql
-- Compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS crm_companies (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    name TEXT NOT NULL,
    legal_name TEXT NOT NULL DEFAULT '',
    tax_id TEXT NOT NULL DEFAULT '',
    domain TEXT NOT NULL DEFAULT '',
    industry TEXT NOT NULL DEFAULT '',
    size TEXT NOT NULL DEFAULT '',
    owner_id TEXT NOT NULL DEFAULT '',
    contact_ids_json TEXT NOT NULL DEFAULT '[]',
    custom_fields_json TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_companies_tenant ON crm_companies (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_companies_tenant_owner ON crm_companies (tenant_id, owner_id);

CREATE TABLE IF NOT EXISTS crm_pipelines (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    currency TEXT NOT NULL DEFAULT 'BRL',
    is_default BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_pipelines_tenant ON crm_pipelines (tenant_id);

CREATE TABLE IF NOT EXISTS crm_stages (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    pipeline_id TEXT NOT NULL,
    name TEXT NOT NULL,
    probability INTEGER NOT NULL DEFAULT 0,
    kind TEXT NOT NULL DEFAULT 'open',
    rotten_days INTEGER NOT NULL DEFAULT 0,
    position INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_stages_tenant_pipeline ON crm_stages (tenant_id, pipeline_id, position);

CREATE TABLE IF NOT EXISTS crm_deals (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    pipeline_id TEXT NOT NULL,
    stage_id TEXT NOT NULL,
    title TEXT NOT NULL,
    company_id TEXT NOT NULL DEFAULT '',
    contact_id TEXT NOT NULL DEFAULT '',
    owner_id TEXT NOT NULL DEFAULT '',
    assignee_ids_json TEXT NOT NULL DEFAULT '[]',
    value_cents BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'BRL',
    expected_close_date TIMESTAMP,
    priority TEXT NOT NULL DEFAULT 'medium',
    source TEXT NOT NULL DEFAULT '',
    utm_source TEXT NOT NULL DEFAULT '',
    utm_medium TEXT NOT NULL DEFAULT '',
    utm_campaign TEXT NOT NULL DEFAULT '',
    conversation_ids_json TEXT NOT NULL DEFAULT '[]',
    tags_json TEXT NOT NULL DEFAULT '[]',
    lost_reason TEXT NOT NULL DEFAULT '',
    won_at TIMESTAMP,
    lost_at TIMESTAMP,
    stage_entered_at TIMESTAMP NOT NULL,
    custom_fields_json TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_deals_tenant ON crm_deals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_deals_tenant_pipeline ON crm_deals (tenant_id, pipeline_id, stage_id);
CREATE INDEX IF NOT EXISTS idx_crm_deals_tenant_company ON crm_deals (tenant_id, company_id);
CREATE INDEX IF NOT EXISTS idx_crm_deals_tenant_contact ON crm_deals (tenant_id, contact_id);

CREATE TABLE IF NOT EXISTS crm_stage_transitions (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    deal_id TEXT NOT NULL,
    from_pipeline_id TEXT NOT NULL,
    from_stage_id TEXT NOT NULL,
    to_pipeline_id TEXT NOT NULL,
    to_stage_id TEXT NOT NULL,
    actor_id TEXT NOT NULL DEFAULT '',
    duration_ns BIGINT NOT NULL DEFAULT 0,
    occurred_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_transitions_tenant_deal ON crm_stage_transitions (tenant_id, deal_id, occurred_at);

CREATE TABLE IF NOT EXISTS crm_proposals (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    number TEXT NOT NULL,
    deal_id TEXT NOT NULL,
    version INTEGER NOT NULL DEFAULT 1,
    status TEXT NOT NULL DEFAULT 'draft',
    items_json TEXT NOT NULL DEFAULT '[]',
    subtotal_cents BIGINT NOT NULL DEFAULT 0,
    discount_cents BIGINT NOT NULL DEFAULT 0,
    total_cents BIGINT NOT NULL DEFAULT 0,
    currency TEXT NOT NULL DEFAULT 'BRL',
    valid_until TIMESTAMP,
    notes TEXT NOT NULL DEFAULT '',
    public_token TEXT NOT NULL DEFAULT '',
    viewed_at TIMESTAMP,
    accepted_at TIMESTAMP,
    accepted_by TEXT NOT NULL DEFAULT '',
    rejected_reason TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_proposals_tenant ON crm_proposals (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_proposals_tenant_deal ON crm_proposals (tenant_id, deal_id);

CREATE TABLE IF NOT EXISTS crm_activities (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    kind TEXT NOT NULL,
    deal_id TEXT NOT NULL DEFAULT '',
    contact_id TEXT NOT NULL DEFAULT '',
    company_id TEXT NOT NULL DEFAULT '',
    subject TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    assignee_id TEXT NOT NULL DEFAULT '',
    due_at TIMESTAMP,
    completed_at TIMESTAMP,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_activities_tenant ON crm_activities (tenant_id);
CREATE INDEX IF NOT EXISTS idx_crm_activities_tenant_deal ON crm_activities (tenant_id, deal_id);

CREATE TABLE IF NOT EXISTS crm_timeline_events (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    subject_type TEXT NOT NULL,
    subject_id TEXT NOT NULL,
    conversation_id TEXT NOT NULL DEFAULT '',
    kind TEXT NOT NULL,
    channel TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL,
    body TEXT NOT NULL DEFAULT '',
    actor_id TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    occurred_at TIMESTAMP NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_crm_timeline_tenant_subject ON crm_timeline_events (tenant_id, subject_type, subject_id, occurred_at);
CREATE INDEX IF NOT EXISTS idx_crm_timeline_tenant_conv ON crm_timeline_events (tenant_id, conversation_id);
