-- 0001_create_tickets_tables.sql
-- Multi-tenant support tickets and thread messages schema (PostgreSQL and SQLite compatible).

CREATE TABLE IF NOT EXISTS tickets_sequences (
    tenant_id   TEXT    NOT NULL PRIMARY KEY,
    last_number INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS tickets (
    id                    TEXT      NOT NULL,
    tenant_id             TEXT      NOT NULL,
    number                TEXT      NOT NULL,
    subject               TEXT      NOT NULL,
    description           TEXT      NOT NULL DEFAULT '',
    category              TEXT      NOT NULL DEFAULT '',
    queue                 TEXT      NOT NULL DEFAULT '',
    priority              TEXT      NOT NULL DEFAULT 'normal',
    status                TEXT      NOT NULL DEFAULT 'open',
    requester_id          TEXT      NOT NULL,
    account_id            TEXT      NOT NULL DEFAULT '',
    assignee_id           TEXT      NOT NULL DEFAULT '',
    assignee_kind         TEXT      NOT NULL DEFAULT '',
    tags_json             TEXT      NOT NULL DEFAULT '[]',
    attachments_json      TEXT      NOT NULL DEFAULT '[]',
    internal_meta_json    TEXT      NOT NULL DEFAULT '{}',
    first_response_due_at TIMESTAMP NULL,
    resolution_due_at     TIMESTAMP NULL,
    first_responded_at    TIMESTAMP NULL,
    resolved_at           TIMESTAMP NULL,
    sla_paused_at         TIMESTAMP NULL,
    sla_paused_ns         BIGINT    NOT NULL DEFAULT 0,
    sla_warning_threshold INTEGER   NOT NULL DEFAULT 80,
    sla_state             TEXT      NOT NULL DEFAULT 'on_track',
    escalated             BOOLEAN   NOT NULL DEFAULT FALSE,
    interaction_count     INTEGER   NOT NULL DEFAULT 0,
    reopen_count          INTEGER   NOT NULL DEFAULT 0,
    csat_rating           INTEGER   NOT NULL DEFAULT 0,
    csat_comment          TEXT      NOT NULL DEFAULT '',
    created_at            TIMESTAMP NOT NULL,
    updated_at            TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, number)
);

CREATE INDEX IF NOT EXISTS idx_tickets_tenant_status ON tickets (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_tickets_tenant_priority ON tickets (tenant_id, priority);
CREATE INDEX IF NOT EXISTS idx_tickets_tenant_assignee ON tickets (tenant_id, assignee_id);
CREATE INDEX IF NOT EXISTS idx_tickets_tenant_sla ON tickets (tenant_id, sla_state);
CREATE INDEX IF NOT EXISTS idx_tickets_tenant_requester ON tickets (tenant_id, requester_id);
CREATE INDEX IF NOT EXISTS idx_tickets_tenant_account ON tickets (tenant_id, account_id);

CREATE TABLE IF NOT EXISTS ticket_messages (
    id               TEXT      NOT NULL,
    ticket_id        TEXT      NOT NULL,
    tenant_id        TEXT      NOT NULL,
    body             TEXT      NOT NULL,
    internal_note    BOOLEAN   NOT NULL DEFAULT FALSE,
    attachments_json TEXT      NOT NULL DEFAULT '[]',
    author_id        TEXT      NOT NULL DEFAULT '',
    author_kind      TEXT      NOT NULL DEFAULT '',
    created_at       TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_ticket_messages_ticket ON ticket_messages (tenant_id, ticket_id, created_at);
