CREATE TABLE IF NOT EXISTS shortlinks (
    id VARCHAR(64) PRIMARY KEY,
    tenant_id VARCHAR(128) NOT NULL,
    domain VARCHAR(255) NOT NULL DEFAULT '',
    slug VARCHAR(128) NOT NULL,
    destination_url TEXT NOT NULL,
    status_code INTEGER NOT NULL DEFAULT 302,
    title VARCHAR(255) NOT NULL DEFAULT '',
    tags_json TEXT NOT NULL DEFAULT '[]',
    active BOOLEAN NOT NULL DEFAULT TRUE,
    utms_json TEXT NOT NULL DEFAULT '{}',
    preserve_query_params BOOLEAN NOT NULL DEFAULT FALSE,
    starts_at TIMESTAMP NULL,
    expires_at TIMESTAMP NULL,
    expired_url TEXT NOT NULL DEFAULT '',
    max_clicks BIGINT NOT NULL DEFAULT 0,
    click_count BIGINT NOT NULL DEFAULT 0,
    password_hash TEXT NOT NULL DEFAULT '',
    variants_json TEXT NOT NULL DEFAULT '[]',
    device_targets_json TEXT NOT NULL DEFAULT '{}',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_by VARCHAR(128) NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, domain, slug)
);

CREATE INDEX IF NOT EXISTS idx_shortlinks_tenant_domain_slug
    ON shortlinks (tenant_id, domain, slug);

CREATE INDEX IF NOT EXISTS idx_shortlinks_tenant_created
    ON shortlinks (tenant_id, created_at);

CREATE TABLE IF NOT EXISTS shortlink_contact_links (
    id VARCHAR(64) PRIMARY KEY,
    tenant_id VARCHAR(128) NOT NULL,
    short_link_id VARCHAR(64) NOT NULL,
    token VARCHAR(64) NOT NULL,
    contact_id VARCHAR(128) NOT NULL,
    channel VARCHAR(64) NOT NULL DEFAULT '',
    campaign_id VARCHAR(128) NOT NULL DEFAULT '',
    custom_metadata_json TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, token)
);

CREATE INDEX IF NOT EXISTS idx_shortlink_contact_links_tenant_link
    ON shortlink_contact_links (tenant_id, short_link_id, token);

CREATE INDEX IF NOT EXISTS idx_shortlink_contact_links_tenant_contact
    ON shortlink_contact_links (tenant_id, contact_id, created_at);

CREATE TABLE IF NOT EXISTS shortlink_clicks (
    id VARCHAR(64) PRIMARY KEY,
    tenant_id VARCHAR(128) NOT NULL,
    short_link_id VARCHAR(64) NOT NULL,
    contact_link_id VARCHAR(64) NOT NULL DEFAULT '',
    contact_id VARCHAR(128) NOT NULL DEFAULT '',
    visitor_id VARCHAR(128) NOT NULL DEFAULT '',
    channel VARCHAR(64) NOT NULL DEFAULT '',
    campaign_id VARCHAR(128) NOT NULL DEFAULT '',
    clicked_at TIMESTAMP NOT NULL,
    ip_hash VARCHAR(64) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    device VARCHAR(32) NOT NULL DEFAULT '',
    os VARCHAR(64) NOT NULL DEFAULT '',
    browser VARCHAR(64) NOT NULL DEFAULT '',
    referrer TEXT NOT NULL DEFAULT '',
    variant_key VARCHAR(64) NOT NULL DEFAULT '',
    utms_json TEXT NOT NULL DEFAULT '{}',
    custom_metadata_json TEXT NOT NULL DEFAULT '{}'
);

CREATE INDEX IF NOT EXISTS idx_shortlink_clicks_tenant_link_clicked
    ON shortlink_clicks (tenant_id, short_link_id, clicked_at);

CREATE INDEX IF NOT EXISTS idx_shortlink_clicks_tenant_contact_clicked
    ON shortlink_clicks (tenant_id, contact_id, clicked_at);
