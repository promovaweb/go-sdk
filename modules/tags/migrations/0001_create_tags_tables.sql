-- 0001_create_tags_tables.sql
-- Standard SQL compatible with PostgreSQL and SQLite.

CREATE TABLE IF NOT EXISTS tags (
    id         TEXT      PRIMARY KEY,
    tenant_id  TEXT      NOT NULL,
    name       TEXT      NOT NULL,
    slug       TEXT      NOT NULL,
    tag_type   TEXT      NOT NULL DEFAULT '',
    color      TEXT      NOT NULL DEFAULT '',
    sort_order INTEGER   NOT NULL DEFAULT 0,
    created_at TIMESTAMP NOT NULL
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_tenant_type_slug
    ON tags (tenant_id, tag_type, slug);

CREATE INDEX IF NOT EXISTS idx_tags_tenant_type_order
    ON tags (tenant_id, tag_type, sort_order, name, id);

CREATE TABLE IF NOT EXISTS tag_subjects (
    tenant_id    TEXT NOT NULL,
    tag_id       TEXT NOT NULL,
    subject_type TEXT NOT NULL,
    subject_id   TEXT NOT NULL,
    PRIMARY KEY (tenant_id, tag_id, subject_type, subject_id)
);

CREATE INDEX IF NOT EXISTS idx_tag_subjects_tenant_subject
    ON tag_subjects (tenant_id, subject_type, subject_id);

CREATE INDEX IF NOT EXISTS idx_tag_subjects_tenant_tag_type
    ON tag_subjects (tenant_id, tag_id, subject_type, subject_id);
