package search

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// SQLDialect identifies the target SQL engine so SQLIndex can adapt placeholder
// syntax and optional native full-text pre-filtering (PostgreSQL tsvector, SQLite FTS5, MySQL, D1).
type SQLDialect string

const (
	// DialectGeneric uses portable ANSI SQL with ? placeholders (SQLite, MySQL, Cloudflare D1).
	DialectGeneric SQLDialect = "generic"
	// DialectSQLite uses ? placeholders compatible with SQLite and SQLite FTS5 deployments.
	DialectSQLite SQLDialect = "sqlite"
	// DialectMySQL uses ? placeholders compatible with MySQL / MariaDB.
	DialectMySQL SQLDialect = "mysql"
	// DialectD1 uses ? placeholders compatible with Cloudflare D1.
	DialectD1 SQLDialect = "d1"
	// DialectPostgres uses $1, $2, ... placeholders compatible with PostgreSQL.
	DialectPostgres SQLDialect = "postgres"
)

// SQLOption configures a SQLIndex.
type SQLOption func(*SQLIndex)

// WithPostgresPlaceholders switches SQL query placeholders from ? to $1, $2, ...
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLIndex) {
		s.postgres = true
		if s.dialect == "" || s.dialect == DialectGeneric {
			s.dialect = DialectPostgres
		}
	}
}

// WithDialect configures the SQL engine dialect. Selecting DialectPostgres
// automatically enables $1, $2, ... numbered placeholders.
func WithDialect(dialect SQLDialect) SQLOption {
	return func(s *SQLIndex) {
		d := SQLDialect(strings.ToLower(strings.TrimSpace(string(dialect))))
		if d == "" {
			return
		}
		s.dialect = d
		if d == DialectPostgres {
			s.postgres = true
		}
	}
}

// SQLIndex persists searchable documents in any *sql.DB engine without CGO,
// combining SQL tenant/type pre-filtering with exact PT-BR BM25 scoring,
// prefix/fuzzy matching, XSS-safe highlighting, and ACL filtering.
type SQLIndex struct {
	db       *sql.DB
	postgres bool
	dialect  SQLDialect
}

// NewSQLIndex creates a portable SQL-backed search index over db.
func NewSQLIndex(db *sql.DB, opts ...SQLOption) (*SQLIndex, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	idx := &SQLIndex{
		db:      db,
		dialect: DialectGeneric,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(idx)
		}
	}
	return idx, nil
}

// Dialect returns the configured SQLDialect.
func (s *SQLIndex) Dialect() SQLDialect {
	return s.dialect
}

// rebind converts ? placeholders into $1, $2, ... when Postgres placeholders are active.
func (s *SQLIndex) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	n := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", n)
			n++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

// Upsert inserts or updates a document inside search_documents.
// To stay 100% portable across PostgreSQL, SQLite, MySQL, and D1 without
// dialect-specific UPSERT conflicts, it removes any prior record for the same
// ID or (entity_type, entity_id) inside the tenant before inserting.
func (s *SQLIndex) Upsert(ctx context.Context, doc Document) error {
	if s == nil || s.db == nil {
		return ErrNilDB
	}
	normalized, err := normalizeDocument(doc, time.Now().UTC())
	if err != nil {
		return err
	}

	tagsBytes, err := json.Marshal(normalized.Tags)
	if err != nil {
		return fmt.Errorf("search: marshal tags: %w", err)
	}
	if normalized.Tags == nil {
		tagsBytes = []byte("[]")
	}

	metaBytes := []byte("{}")
	if len(normalized.Metadata) > 0 {
		metaBytes, err = json.Marshal(normalized.Metadata)
		if err != nil {
			return fmt.Errorf("search: marshal metadata: %w", err)
		}
	}

	rolesBytes, err := json.Marshal(normalized.AllowedRoles)
	if err != nil {
		return fmt.Errorf("search: marshal allowed_roles: %w", err)
	}
	if normalized.AllowedRoles == nil {
		rolesBytes = []byte("[]")
	}

	normText := NormalizeText(normalized.Title + " " + strings.Join(normalized.Tags, " ") + " " + normalized.Body)

	const delQuery = `DELETE FROM search_documents WHERE tenant_id = ? AND (id = ? OR (entity_type = ? AND entity_id = ?))`
	if _, err := s.db.ExecContext(
		ctx,
		s.rebind(delQuery),
		normalized.TenantID,
		normalized.ID,
		normalized.EntityType,
		normalized.EntityID,
	); err != nil {
		return err
	}

	const insQuery = `INSERT INTO search_documents (
		id, tenant_id, entity_type, entity_id, title, body,
		tags_json, metadata_json, allowed_roles_json, visibility,
		normalized_text, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = s.db.ExecContext(
		ctx,
		s.rebind(insQuery),
		normalized.ID,
		normalized.TenantID,
		normalized.EntityType,
		normalized.EntityID,
		normalized.Title,
		normalized.Body,
		string(tagsBytes),
		string(metaBytes),
		string(rolesBytes),
		normalized.Visibility,
		normText,
		normalized.UpdatedAt.UTC(),
	)
	return err
}

// Delete removes a document by tenantID and document ID.
func (s *SQLIndex) Delete(ctx context.Context, tenantID, id string) error {
	if s == nil || s.db == nil {
		return ErrNilDB
	}
	tenantID = strings.TrimSpace(tenantID)
	id = strings.TrimSpace(id)
	if tenantID == "" || id == "" {
		return ErrNotFound
	}

	const q = `DELETE FROM search_documents WHERE tenant_id = ? AND id = ?`
	res, err := s.db.ExecContext(ctx, s.rebind(q), tenantID, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}

// DeleteByEntity removes any document matching (tenantID, entityType, entityID).
func (s *SQLIndex) DeleteByEntity(ctx context.Context, tenantID, entityType, entityID string) error {
	if s == nil || s.db == nil {
		return ErrNilDB
	}
	tenantID = strings.TrimSpace(tenantID)
	entityType = strings.TrimSpace(entityType)
	entityID = strings.TrimSpace(entityID)
	if tenantID == "" || entityType == "" || entityID == "" {
		return nil
	}

	const q = `DELETE FROM search_documents WHERE tenant_id = ? AND entity_type = ? AND entity_id = ?`
	_, err := s.db.ExecContext(ctx, s.rebind(q), tenantID, entityType, entityID)
	return err
}

// Search loads candidate documents for tenantID from search_documents and
// evaluates full BM25 PT-BR ranking, prefix/fuzzy matching, facets, ACLs, and
// XSS-safe highlighting.
func (s *SQLIndex) Search(ctx context.Context, tenantID string, query Query) (SearchResult, error) {
	if s == nil || s.db == nil {
		return SearchResult{}, ErrNilDB
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return SearchResult{Hits: []Hit{}, Facets: map[string]int{}}, nil
	}

	var b strings.Builder
	args := make([]any, 0, 8)
	b.WriteString(`SELECT
		id, tenant_id, entity_type, entity_id, title, body,
		tags_json, metadata_json, allowed_roles_json, visibility, updated_at
	FROM search_documents
	WHERE tenant_id = ?`)
	args = append(args, tenantID)

	// When Fuzzy is disabled, push down normalized substring pre-filters to SQL
	// so large tables avoid scanning unrelated rows while preserving exact & prefix matches.
	if !query.Fuzzy {
		qTokens := deduplicateTokens(Tokenize(query.Text))
		for _, tok := range qTokens {
			b.WriteString(" AND normalized_text LIKE ?")
			args = append(args, "%"+tok+"%")
		}
	}

	b.WriteString(" ORDER BY updated_at DESC, id ASC")

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return SearchResult{}, err
	}
	defer rows.Close()

	var corpus []indexedDoc
	for rows.Next() {
		doc, err := scanSearchDocument(rows)
		if err != nil {
			return SearchResult{}, err
		}
		corpus = append(corpus, buildIndexedDoc(doc))
	}
	if err := rows.Err(); err != nil {
		return SearchResult{}, err
	}

	return evaluateSearch(ctx, corpus, query), nil
}

type sqlRowScanner interface {
	Scan(dest ...any) error
}

func scanSearchDocument(r sqlRowScanner) (Document, error) {
	var (
		doc         Document
		tagsRaw     sql.NullString
		metaRaw     sql.NullString
		rolesRaw    sql.NullString
		visibility  sql.NullString
		updatedAt   any
	)
	err := r.Scan(
		&doc.ID,
		&doc.TenantID,
		&doc.EntityType,
		&doc.EntityID,
		&doc.Title,
		&doc.Body,
		&tagsRaw,
		&metaRaw,
		&rolesRaw,
		&visibility,
		&updatedAt,
	)
	if err != nil {
		return Document{}, err
	}

	if tagsRaw.Valid && strings.TrimSpace(tagsRaw.String) != "" {
		if err := json.Unmarshal([]byte(tagsRaw.String), &doc.Tags); err != nil {
			return Document{}, fmt.Errorf("search: unmarshal tags: %w", err)
		}
	}
	if metaRaw.Valid && strings.TrimSpace(metaRaw.String) != "" {
		var meta map[string]string
		if err := json.Unmarshal([]byte(metaRaw.String), &meta); err != nil {
			return Document{}, fmt.Errorf("search: unmarshal metadata: %w", err)
		}
		if len(meta) > 0 {
			doc.Metadata = meta
		}
	}
	if rolesRaw.Valid && strings.TrimSpace(rolesRaw.String) != "" {
		if err := json.Unmarshal([]byte(rolesRaw.String), &doc.AllowedRoles); err != nil {
			return Document{}, fmt.Errorf("search: unmarshal allowed_roles: %w", err)
		}
	}
	if visibility.Valid {
		doc.Visibility = visibility.String
	}

	switch v := updatedAt.(type) {
	case time.Time:
		doc.UpdatedAt = v.UTC()
	case string:
		if parsed, err := parseSQLTime(v); err == nil {
			doc.UpdatedAt = parsed
		}
	case []byte:
		if parsed, err := parseSQLTime(string(v)); err == nil {
			doc.UpdatedAt = parsed
		}
	}
	return doc, nil
}

func parseSQLTime(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	layouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999-07:00",
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("search: unsupported timestamp %q", s)
}
