-- 0001_create_comments_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS comments (
    id            TEXT      PRIMARY KEY,
    tenant_id     TEXT      NOT NULL,
    target_type   TEXT      NOT NULL,
    target_id     TEXT      NOT NULL,
    parent_id     TEXT      NOT NULL DEFAULT '',
    root_id       TEXT      NOT NULL DEFAULT '',
    author_id     TEXT      NOT NULL,
    author_name   TEXT      NOT NULL DEFAULT '',
    body_markdown TEXT      NOT NULL,
    body_html     TEXT      NOT NULL,
    mentions_json TEXT      NOT NULL DEFAULT '[]',
    internal      BOOLEAN   NOT NULL DEFAULT FALSE,
    pinned        BOOLEAN   NOT NULL DEFAULT FALSE,
    resolved      BOOLEAN   NOT NULL DEFAULT FALSE,
    reply_count   INTEGER   NOT NULL DEFAULT 0,
    deleted_at    TIMESTAMP NULL,
    created_at    TIMESTAMP NOT NULL,
    updated_at    TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_comments_tenant_target
    ON comments (tenant_id, target_type, target_id, created_at);

CREATE INDEX IF NOT EXISTS idx_comments_tenant_parent
    ON comments (tenant_id, parent_id);

CREATE INDEX IF NOT EXISTS idx_comments_tenant_root
    ON comments (tenant_id, root_id);

CREATE INDEX IF NOT EXISTS idx_comments_tenant_author
    ON comments (tenant_id, author_id);

CREATE TABLE IF NOT EXISTS comment_attachments (
    id              TEXT    PRIMARY KEY,
    tenant_id       TEXT    NOT NULL,
    comment_id      TEXT    NOT NULL,
    filename        TEXT    NOT NULL,
    mime_type       TEXT    NOT NULL,
    kind            TEXT    NOT NULL,
    byte_size       BIGINT  NOT NULL DEFAULT 0,
    storage_key     TEXT    NOT NULL DEFAULT '',
    url             TEXT    NOT NULL DEFAULT '',
    width           INTEGER NOT NULL DEFAULT 0,
    height          INTEGER NOT NULL DEFAULT 0,
    duration_sec    INTEGER NOT NULL DEFAULT 0,
    checksum_sha256 TEXT    NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_comment_attachments_tenant_comment
    ON comment_attachments (tenant_id, comment_id);

CREATE TABLE IF NOT EXISTS comment_reactions (
    tenant_id  TEXT      NOT NULL,
    comment_id TEXT      NOT NULL,
    emoji      TEXT      NOT NULL,
    user_id    TEXT      NOT NULL,
    created_at TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, comment_id, emoji, user_id)
);

CREATE INDEX IF NOT EXISTS idx_comment_reactions_tenant_comment
    ON comment_reactions (tenant_id, comment_id);

CREATE TABLE IF NOT EXISTS comment_edits (
    tenant_id     TEXT      NOT NULL,
    comment_id    TEXT      NOT NULL,
    seq           INTEGER   NOT NULL,
    body_markdown TEXT      NOT NULL,
    body_html     TEXT      NOT NULL,
    edited_by     TEXT      NOT NULL DEFAULT '',
    edited_at     TIMESTAMP NOT NULL,
    PRIMARY KEY (tenant_id, comment_id, seq)
);

CREATE INDEX IF NOT EXISTS idx_comment_edits_tenant_comment
    ON comment_edits (tenant_id, comment_id, edited_at);
