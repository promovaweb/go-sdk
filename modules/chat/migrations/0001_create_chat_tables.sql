-- 0001_create_chat_tables.sql
-- Compatible with PostgreSQL and SQLite (zero CGO).

CREATE TABLE IF NOT EXISTS chat_inboxes (
    id            TEXT PRIMARY KEY,
    tenant_id     TEXT NOT NULL,
    name          TEXT NOT NULL,
    channel       TEXT NOT NULL,
    provider_name TEXT NOT NULL DEFAULT '',
    external_id   TEXT NOT NULL DEFAULT '',
    metadata_json TEXT NOT NULL DEFAULT '{}',
    active        BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_chat_inboxes_tenant ON chat_inboxes (tenant_id);
CREATE INDEX IF NOT EXISTS idx_chat_inboxes_tenant_ext ON chat_inboxes (tenant_id, channel, external_id);

CREATE TABLE IF NOT EXISTS chat_conversations (
    id                   TEXT PRIMARY KEY,
    tenant_id            TEXT NOT NULL,
    inbox_id             TEXT NOT NULL,
    channel              TEXT NOT NULL,
    external_id          TEXT NOT NULL,
    contact_id           TEXT NOT NULL DEFAULT '',
    participant_json     TEXT NOT NULL DEFAULT '{}',
    status               TEXT NOT NULL,
    assignee_id          TEXT NOT NULL DEFAULT '',
    assignee_kind        TEXT NOT NULL DEFAULT '',
    watchers_json        TEXT NOT NULL DEFAULT '[]',
    unread_count         INTEGER NOT NULL DEFAULT 0,
    last_message_preview TEXT NOT NULL DEFAULT '',
    last_message_at      TIMESTAMP,
    first_response_at    TIMESTAMP,
    resolved_at          TIMESTAMP,
    sla_breached         BOOLEAN NOT NULL DEFAULT FALSE,
    sentiment_json       TEXT NOT NULL DEFAULT '',
    tags_json            TEXT NOT NULL DEFAULT '[]',
    metadata_json        TEXT NOT NULL DEFAULT '{}',
    created_at           TIMESTAMP NOT NULL,
    updated_at           TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_chat_conversations_tenant ON chat_conversations (tenant_id);
CREATE INDEX IF NOT EXISTS idx_chat_conversations_tenant_inbox_ext ON chat_conversations (tenant_id, inbox_id, external_id);
CREATE INDEX IF NOT EXISTS idx_chat_conversations_tenant_status ON chat_conversations (tenant_id, status);
CREATE INDEX IF NOT EXISTS idx_chat_conversations_tenant_assignee ON chat_conversations (tenant_id, assignee_id);

CREATE TABLE IF NOT EXISTS chat_messages (
    id                   TEXT PRIMARY KEY,
    tenant_id            TEXT NOT NULL,
    conversation_id      TEXT NOT NULL,
    inbox_id             TEXT NOT NULL,
    channel              TEXT NOT NULL,
    external_id          TEXT NOT NULL DEFAULT '',
    direction            TEXT NOT NULL,
    kind                 TEXT NOT NULL,
    status               TEXT NOT NULL,
    sender_id            TEXT NOT NULL DEFAULT '',
    sender_name          TEXT NOT NULL DEFAULT '',
    body                 TEXT NOT NULL DEFAULT '',
    media_json           TEXT NOT NULL DEFAULT '',
    reply_to_external_id TEXT NOT NULL DEFAULT '',
    internal             BOOLEAN NOT NULL DEFAULT FALSE,
    metadata_json        TEXT NOT NULL DEFAULT '{}',
    compacted            BOOLEAN NOT NULL DEFAULT FALSE,
    compacted_summary_id TEXT NOT NULL DEFAULT '',
    edited_at            TIMESTAMP,
    deleted_at           TIMESTAMP,
    sent_at              TIMESTAMP NOT NULL,
    created_at           TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_chat_messages_tenant ON chat_messages (tenant_id);
CREATE INDEX IF NOT EXISTS idx_chat_messages_tenant_conv ON chat_messages (tenant_id, conversation_id, created_at);
CREATE INDEX IF NOT EXISTS idx_chat_messages_tenant_ext ON chat_messages (tenant_id, conversation_id, external_id);

CREATE TABLE IF NOT EXISTS chat_reactions (
    id              TEXT PRIMARY KEY,
    tenant_id       TEXT NOT NULL,
    conversation_id TEXT NOT NULL,
    message_id      TEXT NOT NULL,
    emoji           TEXT NOT NULL,
    actor_id        TEXT NOT NULL,
    created_at      TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, message_id, emoji, actor_id)
);

CREATE INDEX IF NOT EXISTS idx_chat_reactions_tenant ON chat_reactions (tenant_id);
CREATE INDEX IF NOT EXISTS idx_chat_reactions_tenant_msg ON chat_reactions (tenant_id, message_id);

CREATE TABLE IF NOT EXISTS chat_assignments (
    id                 TEXT PRIMARY KEY,
    tenant_id          TEXT NOT NULL,
    conversation_id    TEXT NOT NULL,
    from_assignee_id   TEXT NOT NULL DEFAULT '',
    from_assignee_kind TEXT NOT NULL DEFAULT '',
    to_assignee_id     TEXT NOT NULL DEFAULT '',
    to_assignee_kind   TEXT NOT NULL DEFAULT '',
    actor_id           TEXT NOT NULL DEFAULT '',
    reason             TEXT NOT NULL DEFAULT '',
    created_at         TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_chat_assignments_tenant ON chat_assignments (tenant_id);
CREATE INDEX IF NOT EXISTS idx_chat_assignments_tenant_conv ON chat_assignments (tenant_id, conversation_id, created_at);

CREATE TABLE IF NOT EXISTS chat_summaries (
    id               TEXT PRIMARY KEY,
    tenant_id        TEXT NOT NULL,
    conversation_id  TEXT NOT NULL,
    summary          TEXT NOT NULL,
    key_points_json  TEXT NOT NULL DEFAULT '[]',
    action_items_json TEXT NOT NULL DEFAULT '[]',
    period_start     TIMESTAMP NOT NULL,
    period_end       TIMESTAMP NOT NULL,
    message_count    INTEGER NOT NULL DEFAULT 0,
    compacted        BOOLEAN NOT NULL DEFAULT FALSE,
    created_at       TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_chat_summaries_tenant ON chat_summaries (tenant_id);
CREATE INDEX IF NOT EXISTS idx_chat_summaries_tenant_conv ON chat_summaries (tenant_id, conversation_id, created_at);

CREATE TABLE IF NOT EXISTS chat_canned_responses (
    id         TEXT PRIMARY KEY,
    tenant_id  TEXT NOT NULL,
    shortcut   TEXT NOT NULL,
    title      TEXT NOT NULL DEFAULT '',
    body       TEXT NOT NULL,
    tags_json  TEXT NOT NULL DEFAULT '[]',
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, shortcut)
);

CREATE INDEX IF NOT EXISTS idx_chat_canned_responses_tenant ON chat_canned_responses (tenant_id);

CREATE TABLE IF NOT EXISTS chat_ratings (
    id              TEXT PRIMARY KEY,
    tenant_id       TEXT NOT NULL,
    conversation_id TEXT NOT NULL,
    score           INTEGER NOT NULL,
    comment         TEXT NOT NULL DEFAULT '',
    actor_id        TEXT NOT NULL DEFAULT '',
    created_at      TIMESTAMP NOT NULL,
    UNIQUE (tenant_id, conversation_id)
);

CREATE INDEX IF NOT EXISTS idx_chat_ratings_tenant ON chat_ratings (tenant_id);
CREATE INDEX IF NOT EXISTS idx_chat_ratings_tenant_conv ON chat_ratings (tenant_id, conversation_id);
