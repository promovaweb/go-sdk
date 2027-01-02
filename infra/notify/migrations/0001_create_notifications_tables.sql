CREATE TABLE IF NOT EXISTS notifications (
    id TEXT PRIMARY KEY,
    tenant_id TEXT NOT NULL DEFAULT '',
    recipient_id TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL DEFAULT '',
    title TEXT NOT NULL DEFAULT '',
    body TEXT NOT NULL DEFAULT '',
    severity TEXT NOT NULL DEFAULT 'info',
    channels_json TEXT NOT NULL DEFAULT '[]',
    deliveries_json TEXT NOT NULL DEFAULT '{}',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    read_at TEXT,
    created_at TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_notifications_tenant_recipient_created
    ON notifications (tenant_id, recipient_id, created_at DESC);

CREATE INDEX IF NOT EXISTS idx_notifications_tenant_recipient_unread
    ON notifications (tenant_id, recipient_id, read_at);
