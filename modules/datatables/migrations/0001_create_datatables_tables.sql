-- 0001_create_datatables_tables.sql
-- Portable schema for modules/datatables (PostgreSQL, SQLite, MySQL/MariaDB, Cloudflare D1)

CREATE TABLE IF NOT EXISTS dt_tables (
    id VARCHAR(64) NOT NULL,
    tenant_id VARCHAR(128) NOT NULL,
    slug VARCHAR(128) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    mode VARCHAR(32) NOT NULL,
    json_schema_json TEXT NOT NULL,
    created_by VARCHAR(128) NOT NULL,
    created_at VARCHAR(40) NOT NULL,
    updated_at VARCHAR(40) NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, slug)
);

CREATE INDEX IF NOT EXISTS idx_dt_tables_tenant_slug
    ON dt_tables (tenant_id, slug);

CREATE INDEX IF NOT EXISTS idx_dt_tables_tenant_created
    ON dt_tables (tenant_id, created_at);

CREATE TABLE IF NOT EXISTS dt_columns (
    id VARCHAR(64) NOT NULL,
    tenant_id VARCHAR(128) NOT NULL,
    table_id VARCHAR(64) NOT NULL,
    col_key VARCHAR(128) NOT NULL,
    name VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    col_type VARCHAR(32) NOT NULL,
    required INTEGER NOT NULL DEFAULT 0,
    is_unique INTEGER NOT NULL DEFAULT 0,
    options_json TEXT NOT NULL,
    default_value_json TEXT NOT NULL,
    relation_table_id VARCHAR(64) NOT NULL,
    position INTEGER NOT NULL DEFAULT 0,
    created_at VARCHAR(40) NOT NULL,
    updated_at VARCHAR(40) NOT NULL,
    PRIMARY KEY (tenant_id, id),
    UNIQUE (tenant_id, table_id, col_key)
);

CREATE INDEX IF NOT EXISTS idx_dt_columns_tenant_table_pos
    ON dt_columns (tenant_id, table_id, position);

CREATE TABLE IF NOT EXISTS dt_rows (
    id VARCHAR(64) NOT NULL,
    tenant_id VARCHAR(128) NOT NULL,
    table_id VARCHAR(64) NOT NULL,
    data_json TEXT NOT NULL,
    created_by VARCHAR(128) NOT NULL,
    updated_by VARCHAR(128) NOT NULL,
    created_at VARCHAR(40) NOT NULL,
    updated_at VARCHAR(40) NOT NULL,
    PRIMARY KEY (tenant_id, id)
);

CREATE INDEX IF NOT EXISTS idx_dt_rows_tenant_table_created
    ON dt_rows (tenant_id, table_id, created_at);

CREATE INDEX IF NOT EXISTS idx_dt_rows_tenant_table_updated
    ON dt_rows (tenant_id, table_id, updated_at);
