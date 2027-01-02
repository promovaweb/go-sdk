CREATE TABLE IF NOT EXISTS share_links (
    id VARCHAR(64) PRIMARY KEY,
    tenant_id VARCHAR(128) NOT NULL,
    token_hash VARCHAR(64) NOT NULL,
    resource_type VARCHAR(128) NOT NULL,
    resource_id VARCHAR(128) NOT NULL,
    scope VARCHAR(32) NOT NULL,
    password_hash TEXT NOT NULL DEFAULT '',
    max_views BIGINT NOT NULL DEFAULT 0,
    view_count BIGINT NOT NULL DEFAULT 0,
    expires_at TIMESTAMP NULL,
    revoked_at TIMESTAMP NULL,
    created_by VARCHAR(128) NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL,
    UNIQUE (token_hash)
);

CREATE INDEX IF NOT EXISTS idx_share_links_tenant_resource
    ON share_links (tenant_id, resource_type, resource_id, created_at);

CREATE INDEX IF NOT EXISTS idx_share_links_tenant_expires
    ON share_links (tenant_id, expires_at);

CREATE TABLE IF NOT EXISTS share_link_access_logs (
    id VARCHAR(64) PRIMARY KEY,
    tenant_id VARCHAR(128) NOT NULL,
    link_id VARCHAR(64) NOT NULL,
    ip VARCHAR(64) NOT NULL DEFAULT '',
    user_agent TEXT NOT NULL DEFAULT '',
    allowed BOOLEAN NOT NULL,
    reason VARCHAR(128) NOT NULL DEFAULT '',
    accessed_at TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_share_link_access_logs_tenant_link
    ON share_link_access_logs (tenant_id, link_id, accessed_at);
