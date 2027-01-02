package knowledge

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// SQLOption configura o comportamento do SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configura o SQLStore para reescrever placeholders ? em $1, $2, ...
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implementa Store sobre *sql.DB (zero CGO, compatível com SQLite e PostgreSQL).
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore cria um SQLStore respaldado por *sql.DB.
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	s := &SQLStore{db: db}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s, nil
}

func (s *SQLStore) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&b, "$%d", idx)
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

func (s *SQLStore) SaveBase(ctx context.Context, base KnowledgeBase) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	rolesJSON, err := marshalJSONOrDefault(base.AllowedRoles, "[]")
	if err != nil {
		return fmt.Errorf("knowledge: marshal allowed_roles: %w", err)
	}

	const q = `INSERT INTO knowledge_bases
		(id, tenant_id, name, description, visibility, account_id, allowed_roles_json, external_store_id, document_count, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name = excluded.name,
			description = excluded.description,
			visibility = excluded.visibility,
			account_id = excluded.account_id,
			allowed_roles_json = excluded.allowed_roles_json,
			external_store_id = excluded.external_store_id,
			document_count = excluded.document_count,
			active = excluded.active,
			updated_at = excluded.updated_at`

	_, err = s.db.ExecContext(ctx, s.rebind(q),
		base.ID, tenantID, base.Name, base.Description, string(base.Visibility),
		base.AccountID, rolesJSON, base.ExternalStoreID, base.DocumentCount,
		base.Active, base.CreatedAt.UTC(), base.UpdatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("knowledge: save base: %w", err)
	}
	return nil
}

func (s *SQLStore) GetBase(ctx context.Context, id string) (KnowledgeBase, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return KnowledgeBase{}, err
	}
	const q = `SELECT id, tenant_id, name, description, visibility, account_id, allowed_roles_json, external_store_id, document_count, active, created_at, updated_at
		FROM knowledge_bases
		WHERE id = ? AND tenant_id = ?`

	base, err := scanBase(s.db.QueryRowContext(ctx, s.rebind(q), id, tenantID))
	if errors.Is(err, sql.ErrNoRows) {
		return KnowledgeBase{}, ErrNotFound
	}
	if err != nil {
		return KnowledgeBase{}, fmt.Errorf("knowledge: get base: %w", err)
	}
	return base, nil
}

func (s *SQLStore) ListBases(ctx context.Context, filter BaseFilter) ([]KnowledgeBase, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(`SELECT id, tenant_id, name, description, visibility, account_id, allowed_roles_json, external_store_id, document_count, active, created_at, updated_at
		FROM knowledge_bases
		WHERE tenant_id = ?`)
	args := []any{tenantID}
	if filter.Visibility != "" {
		b.WriteString(" AND visibility = ?")
		args = append(args, string(filter.Visibility))
	}
	if filter.AccountID != "" {
		b.WriteString(" AND account_id = ?")
		args = append(args, filter.AccountID)
	}
	if filter.ActiveOnly {
		b.WriteString(" AND active = ?")
		args = append(args, true)
	}
	b.WriteString(" ORDER BY created_at ASC, id ASC")
	if filter.Limit > 0 {
		b.WriteString(" LIMIT ?")
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		b.WriteString(" OFFSET ?")
		args = append(args, filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, fmt.Errorf("knowledge: list bases: %w", err)
	}
	defer rows.Close()

	out := make([]KnowledgeBase, 0)
	for rows.Next() {
		base, err := scanBase(rows)
		if err != nil {
			return nil, fmt.Errorf("knowledge: scan base: %w", err)
		}
		out = append(out, base)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("knowledge: iterate bases: %w", err)
	}
	return out, nil
}

func (s *SQLStore) DeleteBase(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.rebind(`DELETE FROM knowledge_bases WHERE id = ? AND tenant_id = ?`), id, tenantID)
	if err != nil {
		return fmt.Errorf("knowledge: delete base: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	_, _ = s.db.ExecContext(ctx, s.rebind(`DELETE FROM knowledge_documents WHERE base_id = ? AND tenant_id = ?`), id, tenantID)
	return nil
}

func (s *SQLStore) SaveDocument(ctx context.Context, doc Document) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	tagsJSON, err := marshalJSONOrDefault(doc.Tags, "[]")
	if err != nil {
		return fmt.Errorf("knowledge: marshal tags: %w", err)
	}
	metaJSON, err := marshalJSONOrDefault(doc.Metadata, "{}")
	if err != nil {
		return fmt.Errorf("knowledge: marshal metadata: %w", err)
	}

	const q = `INSERT INTO knowledge_documents
		(id, tenant_id, base_id, external_doc_id, title, filename, mime_type, sha256, byte_size, version, status, tags_json, metadata_json, uploaded_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			external_doc_id = excluded.external_doc_id,
			title = excluded.title,
			filename = excluded.filename,
			mime_type = excluded.mime_type,
			sha256 = excluded.sha256,
			byte_size = excluded.byte_size,
			version = excluded.version,
			status = excluded.status,
			tags_json = excluded.tags_json,
			metadata_json = excluded.metadata_json,
			updated_at = excluded.updated_at`

	_, err = s.db.ExecContext(ctx, s.rebind(q),
		doc.ID, tenantID, doc.BaseID, doc.ExternalDocID, doc.Title, doc.Filename,
		doc.MIMEType, doc.SHA256, doc.ByteSize, doc.Version, string(doc.Status),
		tagsJSON, metaJSON, doc.UploadedBy, doc.CreatedAt.UTC(), doc.UpdatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("knowledge: save document: %w", err)
	}
	return nil
}

func (s *SQLStore) GetDocument(ctx context.Context, baseID, docID string) (Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, err
	}
	const q = `SELECT id, tenant_id, base_id, external_doc_id, title, filename, mime_type, sha256, byte_size, version, status, tags_json, metadata_json, uploaded_by, created_at, updated_at
		FROM knowledge_documents
		WHERE id = ? AND base_id = ? AND tenant_id = ?`

	doc, err := scanDocument(s.db.QueryRowContext(ctx, s.rebind(q), docID, baseID, tenantID))
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrNotFound
	}
	if err != nil {
		return Document{}, fmt.Errorf("knowledge: get document: %w", err)
	}
	return doc, nil
}

func (s *SQLStore) FindDocumentBySHA256(ctx context.Context, baseID, sha256Hex string) (Document, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, false, err
	}
	const q = `SELECT id, tenant_id, base_id, external_doc_id, title, filename, mime_type, sha256, byte_size, version, status, tags_json, metadata_json, uploaded_by, created_at, updated_at
		FROM knowledge_documents
		WHERE tenant_id = ? AND base_id = ? AND sha256 = ? AND status = ?
		LIMIT 1`

	doc, err := scanDocument(s.db.QueryRowContext(ctx, s.rebind(q), tenantID, baseID, sha256Hex, string(StatusIndexed)))
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, false, nil
	}
	if err != nil {
		return Document{}, false, fmt.Errorf("knowledge: find document by sha256: %w", err)
	}
	return doc, true, nil
}

func (s *SQLStore) ListDocuments(ctx context.Context, baseID string, filter DocumentFilter) ([]Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(`SELECT id, tenant_id, base_id, external_doc_id, title, filename, mime_type, sha256, byte_size, version, status, tags_json, metadata_json, uploaded_by, created_at, updated_at
		FROM knowledge_documents
		WHERE tenant_id = ?`)
	args := []any{tenantID}
	if baseID != "" {
		b.WriteString(" AND base_id = ?")
		args = append(args, baseID)
	}
	if filter.Status != "" {
		b.WriteString(" AND status = ?")
		args = append(args, string(filter.Status))
	}
	b.WriteString(" ORDER BY created_at ASC, id ASC")

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, fmt.Errorf("knowledge: list documents: %w", err)
	}
	defer rows.Close()

	out := make([]Document, 0)
	for rows.Next() {
		doc, err := scanDocument(rows)
		if err != nil {
			return nil, fmt.Errorf("knowledge: scan document: %w", err)
		}
		if filter.Tag != "" && !slices.Contains(doc.Tags, filter.Tag) {
			continue
		}
		out = append(out, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("knowledge: iterate documents: %w", err)
	}
	return applyPage(out, filter.Offset, filter.Limit), nil
}

func (s *SQLStore) DeleteDocument(ctx context.Context, baseID, docID string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.rebind(`DELETE FROM knowledge_documents WHERE id = ? AND base_id = ? AND tenant_id = ?`), docID, baseID, tenantID)
	if err != nil {
		return fmt.Errorf("knowledge: delete document: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) SaveQueryLog(ctx context.Context, log QueryLog) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	citationsJSON, err := marshalJSONOrDefault(log.Citations, "[]")
	if err != nil {
		return fmt.Errorf("knowledge: marshal citations: %w", err)
	}
	var helpful sql.NullBool
	if log.Helpful != nil {
		helpful = sql.NullBool{Bool: *log.Helpful, Valid: true}
	}

	const q = `INSERT INTO knowledge_query_logs
		(id, tenant_id, base_id, actor_id, agent_id, question, answer, citations_json, tokens_used, latency_ms, cost_micro_cents, helpful, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err = s.db.ExecContext(ctx, s.rebind(q),
		log.ID, tenantID, log.BaseID, log.ActorID, log.AgentID, log.Question, log.Answer,
		citationsJSON, log.TokensUsed, log.LatencyMs, log.CostMicroCents, helpful, log.CreatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("knowledge: save query log: %w", err)
	}
	return nil
}

func (s *SQLStore) GetQueryLog(ctx context.Context, id string) (QueryLog, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return QueryLog{}, err
	}
	const q = `SELECT id, tenant_id, base_id, actor_id, agent_id, question, answer, citations_json, tokens_used, latency_ms, cost_micro_cents, helpful, created_at
		FROM knowledge_query_logs
		WHERE id = ? AND tenant_id = ?`

	log, err := scanQueryLog(s.db.QueryRowContext(ctx, s.rebind(q), id, tenantID))
	if errors.Is(err, sql.ErrNoRows) {
		return QueryLog{}, ErrNotFound
	}
	if err != nil {
		return QueryLog{}, fmt.Errorf("knowledge: get query log: %w", err)
	}
	return log, nil
}

func (s *SQLStore) UpdateQueryLogHelpful(ctx context.Context, id string, helpful bool) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.rebind(`UPDATE knowledge_query_logs SET helpful = ? WHERE id = ? AND tenant_id = ?`), helpful, id, tenantID)
	if err != nil {
		return fmt.Errorf("knowledge: update query log helpful: %w", err)
	}
	if affected, err := res.RowsAffected(); err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) ListQueryLogs(ctx context.Context, filter QueryLogFilter) ([]QueryLog, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString(`SELECT id, tenant_id, base_id, actor_id, agent_id, question, answer, citations_json, tokens_used, latency_ms, cost_micro_cents, helpful, created_at
		FROM knowledge_query_logs
		WHERE tenant_id = ?`)
	args := []any{tenantID}
	if filter.BaseID != "" {
		b.WriteString(" AND base_id = ?")
		args = append(args, filter.BaseID)
	}
	if filter.ActorID != "" {
		b.WriteString(" AND actor_id = ?")
		args = append(args, filter.ActorID)
	}
	if filter.AgentID != "" {
		b.WriteString(" AND agent_id = ?")
		args = append(args, filter.AgentID)
	}
	if !filter.Since.IsZero() {
		b.WriteString(" AND created_at >= ?")
		args = append(args, filter.Since.UTC())
	}
	if !filter.Until.IsZero() {
		b.WriteString(" AND created_at <= ?")
		args = append(args, filter.Until.UTC())
	}
	b.WriteString(" ORDER BY created_at ASC, id ASC")
	if filter.Limit > 0 {
		b.WriteString(" LIMIT ?")
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		b.WriteString(" OFFSET ?")
		args = append(args, filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, s.rebind(b.String()), args...)
	if err != nil {
		return nil, fmt.Errorf("knowledge: list query logs: %w", err)
	}
	defer rows.Close()

	out := make([]QueryLog, 0)
	for rows.Next() {
		log, err := scanQueryLog(rows)
		if err != nil {
			return nil, fmt.Errorf("knowledge: scan query log: %w", err)
		}
		out = append(out, log)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("knowledge: iterate query logs: %w", err)
	}
	return out, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanBase(r rowScanner) (KnowledgeBase, error) {
	var (
		base       KnowledgeBase
		visibility string
		rolesJSON  string
	)
	err := r.Scan(
		&base.ID, &base.TenantID, &base.Name, &base.Description,
		&visibility, &base.AccountID, &rolesJSON, &base.ExternalStoreID,
		&base.DocumentCount, &base.Active, &base.CreatedAt, &base.UpdatedAt,
	)
	if err != nil {
		return KnowledgeBase{}, err
	}
	base.Visibility = Visibility(visibility)
	if strings.TrimSpace(rolesJSON) != "" && rolesJSON != "[]" && rolesJSON != "null" {
		if err := json.Unmarshal([]byte(rolesJSON), &base.AllowedRoles); err != nil {
			return KnowledgeBase{}, err
		}
	}
	return base, nil
}

func scanDocument(r rowScanner) (Document, error) {
	var (
		doc      Document
		status   string
		tagsJSON string
		metaJSON string
	)
	err := r.Scan(
		&doc.ID, &doc.TenantID, &doc.BaseID, &doc.ExternalDocID,
		&doc.Title, &doc.Filename, &doc.MIMEType, &doc.SHA256,
		&doc.ByteSize, &doc.Version, &status, &tagsJSON, &metaJSON,
		&doc.UploadedBy, &doc.CreatedAt, &doc.UpdatedAt,
	)
	if err != nil {
		return Document{}, err
	}
	doc.Status = DocumentStatus(status)
	if strings.TrimSpace(tagsJSON) != "" && tagsJSON != "[]" && tagsJSON != "null" {
		if err := json.Unmarshal([]byte(tagsJSON), &doc.Tags); err != nil {
			return Document{}, err
		}
	}
	if strings.TrimSpace(metaJSON) != "" && metaJSON != "{}" && metaJSON != "null" {
		if err := json.Unmarshal([]byte(metaJSON), &doc.Metadata); err != nil {
			return Document{}, err
		}
	}
	return doc, nil
}

func scanQueryLog(r rowScanner) (QueryLog, error) {
	var (
		log           QueryLog
		citationsJSON string
		helpful       sql.NullBool
	)
	err := r.Scan(
		&log.ID, &log.TenantID, &log.BaseID, &log.ActorID, &log.AgentID,
		&log.Question, &log.Answer, &citationsJSON, &log.TokensUsed,
		&log.LatencyMs, &log.CostMicroCents, &helpful, &log.CreatedAt,
	)
	if err != nil {
		return QueryLog{}, err
	}
	if strings.TrimSpace(citationsJSON) != "" && citationsJSON != "[]" && citationsJSON != "null" {
		if err := json.Unmarshal([]byte(citationsJSON), &log.Citations); err != nil {
			return QueryLog{}, err
		}
	}
	if helpful.Valid {
		v := helpful.Bool
		log.Helpful = &v
	}
	return log, nil
}

func marshalJSONOrDefault(v any, fallback string) (string, error) {
	if v == nil {
		return fallback, nil
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	if string(raw) == "null" {
		return fallback, nil
	}
	return string(raw), nil
}
