-- 0001_create_activitylog_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS activity_logs (
    id              TEXT      PRIMARY KEY,
    tenant_id       TEXT      NOT NULL,
    log_name        TEXT      NOT NULL DEFAULT 'default',
    event           TEXT      NOT NULL DEFAULT '',
    description     TEXT      NOT NULL,
    subject_type    TEXT      NOT NULL DEFAULT '',
    subject_id      TEXT      NOT NULL DEFAULT '',
    causer_id       TEXT      NOT NULL DEFAULT '',
    causer_type     TEXT      NOT NULL DEFAULT '',
    properties_json TEXT      NOT NULL DEFAULT '{}',
    old_json        TEXT      NOT NULL DEFAULT '{}',
    new_json        TEXT      NOT NULL DEFAULT '{}',
    created_at      TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_activity_logs_tenant_created
    ON activity_logs (tenant_id, created_at);

CREATE INDEX IF NOT EXISTS idx_activity_logs_tenant_log_event
    ON activity_logs (tenant_id, log_name, event);

CREATE INDEX IF NOT EXISTS idx_activity_logs_tenant_subject
    ON activity_logs (tenant_id, subject_type, subject_id);

CREATE INDEX IF NOT EXISTS idx_activity_logs_tenant_causer
    ON activity_logs (tenant_id, causer_id);
