package sqlstore

import (
	"fmt"
	"strings"
)

// Dialect identifies the SQL dialect used to format placeholders, DDL, and
// row-locking clauses.
type Dialect string

const (
	// DialectSQLite targets SQLite databases using `?` placeholders.
	DialectSQLite Dialect = "sqlite"

	// DialectPostgres targets PostgreSQL databases using `$1, $2, ...`
	// placeholders and `FOR UPDATE SKIP LOCKED`.
	DialectPostgres Dialect = "postgres"

	// DialectMySQL targets MySQL 8+ databases using `?` placeholders and
	// `FOR UPDATE SKIP LOCKED`.
	DialectMySQL Dialect = "mysql"
)

// Valid reports whether d is a supported SQL dialect.
func (d Dialect) Valid() bool {
	switch d {
	case DialectSQLite, DialectPostgres, DialectMySQL:
		return true
	default:
		return false
	}
}

// rebind replaces `?` placeholders with dialect-specific bind variables.
func (d Dialect) rebind(query string) string {
	if d != DialectPostgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := range len(query) {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", idx)
			idx++
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}

// schemaStatements returns the idempotent DDL statements required to initialize
// the jobs table and its (status, run_at) index for the dialect.
func (d Dialect) schemaStatements(table string) []string {
	indexName := "idx_" + table + "_status_run_at"
	if d == DialectMySQL {
		return []string{
			fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
	id VARCHAR(128) PRIMARY KEY,
	type VARCHAR(255) NOT NULL,
	tenant_id VARCHAR(128) NOT NULL DEFAULT '',
	payload TEXT NOT NULL,
	metadata TEXT NOT NULL,
	status VARCHAR(32) NOT NULL,
	attempts INTEGER NOT NULL DEFAULT 0,
	max_attempts INTEGER NOT NULL DEFAULT 3,
	run_at BIGINT NOT NULL,
	created_at BIGINT NOT NULL,
	locked_until BIGINT NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL,
	INDEX %s (status, run_at)
)`, table, indexName),
		}
	}

	return []string{
		fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (
	id VARCHAR(128) PRIMARY KEY,
	type VARCHAR(255) NOT NULL,
	tenant_id VARCHAR(128) NOT NULL DEFAULT '',
	payload TEXT NOT NULL,
	metadata TEXT NOT NULL,
	status VARCHAR(32) NOT NULL,
	attempts INTEGER NOT NULL DEFAULT 0,
	max_attempts INTEGER NOT NULL DEFAULT 3,
	run_at BIGINT NOT NULL,
	created_at BIGINT NOT NULL,
	locked_until BIGINT NOT NULL DEFAULT 0,
	last_error TEXT NOT NULL
)`, table),
		fmt.Sprintf(`CREATE INDEX IF NOT EXISTS %s ON %s (status, run_at)`, indexName, table),
	}
}

// lockClause returns the row-locking clause appended to Dequeue's SELECT.
func (d Dialect) lockClause() string {
	switch d {
	case DialectPostgres, DialectMySQL:
		return " FOR UPDATE SKIP LOCKED"
	default:
		return ""
	}
}
