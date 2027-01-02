CREATE TABLE IF NOT EXISTS forms (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    slug TEXT NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'draft',
    steps_json TEXT NOT NULL DEFAULT '[]',
    fields_json TEXT NOT NULL DEFAULT '[]',
    max_submissions BIGINT NOT NULL DEFAULT 0,
    opens_at TIMESTAMP NULL,
    closes_at TIMESTAMP NULL,
    require_auth BOOLEAN NOT NULL DEFAULT FALSE,
    honeypot_field TEXT NOT NULL DEFAULT '',
    redirect_url TEXT NOT NULL DEFAULT '',
    thank_you_message TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_forms_tenant_status ON forms (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_forms_tenant_slug ON forms (tenant_id, slug);
CREATE INDEX IF NOT EXISTS idx_forms_tenant_created ON forms (tenant_id, created_at);

CREATE TABLE IF NOT EXISTS form_submissions (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL,
    form_id TEXT NOT NULL,
    submission_key TEXT NOT NULL DEFAULT '',
    status TEXT NOT NULL DEFAULT 'submitted',
    answers_json TEXT NOT NULL DEFAULT '{}',
    attachments_json TEXT NOT NULL DEFAULT '[]',
    total_score BIGINT NOT NULL DEFAULT 0,
    utm_source TEXT NOT NULL DEFAULT '',
    utm_medium TEXT NOT NULL DEFAULT '',
    utm_campaign TEXT NOT NULL DEFAULT '',
    referrer TEXT NOT NULL DEFAULT '',
    ip TEXT NOT NULL DEFAULT '',
    submitted_by TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_form_submissions_tenant_form_status ON form_submissions (tenant_id, form_id, status);
CREATE INDEX IF NOT EXISTS idx_form_submissions_tenant_form_key ON form_submissions (tenant_id, form_id, submission_key);
CREATE INDEX IF NOT EXISTS idx_form_submissions_tenant_created ON form_submissions (tenant_id, form_id, created_at);
