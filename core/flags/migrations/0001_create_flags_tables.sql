CREATE TABLE IF NOT EXISTS feature_flags (
    id                  TEXT PRIMARY KEY,
    tenant_id           TEXT NOT NULL,
    flag_key            TEXT NOT NULL,
    name                TEXT NOT NULL,
    description         TEXT NOT NULL DEFAULT '',
    kind                TEXT NOT NULL,
    enabled             BOOLEAN NOT NULL DEFAULT FALSE,
    default_value_json  TEXT NOT NULL,
    rollout_percent     INTEGER NOT NULL DEFAULT 0,
    entitlement_feature TEXT NOT NULL DEFAULT '',
    rules_json          TEXT NOT NULL DEFAULT '[]',
    tenant_overrides_json TEXT NOT NULL DEFAULT '{}',
    created_at          TIMESTAMP NOT NULL,
    updated_at          TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, flag_key)
);

CREATE INDEX IF NOT EXISTS idx_feature_flags_tenant ON feature_flags (tenant_id);
