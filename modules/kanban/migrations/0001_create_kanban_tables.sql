-- 0001_create_kanban_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS kanban_boards (
    id          TEXT      PRIMARY KEY,
    tenant_id   TEXT      NOT NULL,
    name        TEXT      NOT NULL,
    description TEXT      NOT NULL DEFAULT '',
    currency    TEXT      NOT NULL DEFAULT 'BRL',
    kind        TEXT      NOT NULL DEFAULT '',
    created_at  TIMESTAMP NOT NULL,
    updated_at  TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_kanban_boards_tenant_created
    ON kanban_boards (tenant_id, created_at, id);

CREATE TABLE IF NOT EXISTS kanban_columns (
    id          TEXT    PRIMARY KEY,
    tenant_id   TEXT    NOT NULL,
    board_id    TEXT    NOT NULL,
    name        TEXT    NOT NULL,
    position    INTEGER NOT NULL DEFAULT 0,
    wip_limit   INTEGER NOT NULL DEFAULT 0,
    probability INTEGER NOT NULL DEFAULT 0,
    stage_kind  TEXT    NOT NULL DEFAULT 'open'
);

CREATE INDEX IF NOT EXISTS idx_kanban_columns_tenant_board
    ON kanban_columns (tenant_id, board_id, position, id);

CREATE TABLE IF NOT EXISTS kanban_cards (
    id               TEXT      PRIMARY KEY,
    tenant_id        TEXT      NOT NULL,
    board_id         TEXT      NOT NULL,
    column_id        TEXT      NOT NULL,
    title            TEXT      NOT NULL,
    description      TEXT      NOT NULL DEFAULT '',
    position         INTEGER   NOT NULL DEFAULT 0,
    owner_id         TEXT      NOT NULL DEFAULT '',
    assignee_id      TEXT      NOT NULL DEFAULT '',
    assignee_ids_json TEXT     NOT NULL DEFAULT '[]',
    value_cents      BIGINT    NOT NULL DEFAULT 0,
    currency         TEXT      NOT NULL DEFAULT 'BRL',
    contact_id       TEXT      NOT NULL DEFAULT '',
    labels_json      TEXT      NOT NULL DEFAULT '[]',
    tags_json        TEXT      NOT NULL DEFAULT '[]',
    priority         TEXT      NOT NULL DEFAULT '',
    due_at           TIMESTAMP NULL,
    lost_reason      TEXT      NOT NULL DEFAULT '',
    closed_at        TIMESTAMP NULL,
    metadata_json    TEXT      NOT NULL DEFAULT '{}',
    created_at       TIMESTAMP NOT NULL,
    updated_at       TIMESTAMP NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_kanban_cards_tenant_board
    ON kanban_cards (tenant_id, board_id, column_id, position, id);

CREATE INDEX IF NOT EXISTS idx_kanban_cards_tenant_column
    ON kanban_cards (tenant_id, column_id, position, id);

CREATE INDEX IF NOT EXISTS idx_kanban_cards_tenant_owner
    ON kanban_cards (tenant_id, owner_id);
