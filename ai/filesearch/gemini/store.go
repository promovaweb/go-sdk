package gemini

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// MetadataStore define a persistência local de metadados dos documentos
// enviados ao Gemini File Search, sempre isolada por TenantID via tenant.Require(ctx).
type MetadataStore interface {
	SaveDocument(ctx context.Context, doc Document) error
	GetDocument(ctx context.Context, id string) (Document, error)
	FindBySHA256(ctx context.Context, storeName, sha256Hex string) (Document, bool, error)
	ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error)
	DeleteDocument(ctx context.Context, id string) error
}

// MemoryMetadataStore implementa MetadataStore em memória de forma thread-safe,
// isolando estritamente os registros por TenantID.
type MemoryMetadataStore struct {
	mu   sync.RWMutex
	docs map[string]map[string]Document // tenantID -> docID -> Document
}

// NewMemoryMetadataStore cria um novo armazenamento de metadados em memória.
func NewMemoryMetadataStore() *MemoryMetadataStore {
	return &MemoryMetadataStore{
		docs: make(map[string]map[string]Document),
	}
}

// SaveDocument salva ou atualiza um documento no namespace do tenant atual.
func (s *MemoryMetadataStore) SaveDocument(ctx context.Context, doc Document) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(doc.ID) == "" {
		return fmt.Errorf("%w: document id is required", ErrInvalidRequest)
	}
	if doc.TenantID != "" && doc.TenantID != tenantID {
		return fmt.Errorf("%w: document tenant mismatch", ErrInvalidRequest)
	}

	cp := doc.Clone()
	cp.TenantID = tenantID

	s.mu.Lock()
	defer s.mu.Unlock()

	byTenant, ok := s.docs[tenantID]
	if !ok {
		byTenant = make(map[string]Document)
		s.docs[tenantID] = byTenant
	}
	byTenant[cp.ID] = cp
	return nil
}

// GetDocument retorna um documento pelo ID dentro do tenant atual.
func (s *MemoryMetadataStore) GetDocument(ctx context.Context, id string) (Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	byTenant, ok := s.docs[tenantID]
	if !ok {
		return Document{}, ErrNotFound
	}
	doc, ok := byTenant[id]
	if !ok {
		return Document{}, ErrNotFound
	}
	return doc.Clone(), nil
}

// FindBySHA256 procura um documento ativo/existente pelo par (storeName, sha256) no tenant atual.
func (s *MemoryMetadataStore) FindBySHA256(ctx context.Context, storeName, sha256Hex string) (Document, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, false, err
	}

	normStore := normalizeStoreName(storeName)

	s.mu.RLock()
	defer s.mu.RUnlock()

	byTenant, ok := s.docs[tenantID]
	if !ok {
		return Document{}, false, nil
	}
	for _, doc := range byTenant {
		if doc.Status == StatusDeleted {
			continue
		}
		if normalizeStoreName(doc.StoreName) == normStore && doc.SHA256 == sha256Hex {
			return doc.Clone(), true, nil
		}
	}
	return Document{}, false, nil
}

// ListDocuments lista documentos do tenant atual aplicando os filtros informados.
func (s *MemoryMetadataStore) ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}

	normStore := ""
	if strings.TrimSpace(filter.StoreName) != "" {
		normStore = normalizeStoreName(filter.StoreName)
	}

	s.mu.RLock()
	byTenant := s.docs[tenantID]
	out := make([]Document, 0, len(byTenant))
	for _, doc := range byTenant {
		if normStore != "" && normalizeStoreName(doc.StoreName) != normStore {
			continue
		}
		if filter.Status != "" && doc.Status != filter.Status {
			continue
		}
		if filter.SHA256 != "" && doc.SHA256 != filter.SHA256 {
			continue
		}
		out = append(out, doc.Clone())
	}
	s.mu.RUnlock()

	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []Document{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(out) {
		out = out[:filter.Limit]
	}
	return out, nil
}

// DeleteDocument remove um documento pelo ID dentro do tenant atual.
func (s *MemoryMetadataStore) DeleteDocument(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	byTenant, ok := s.docs[tenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := byTenant[id]; !exists {
		return ErrNotFound
	}
	delete(byTenant, id)
	return nil
}

const createTableSQL = `CREATE TABLE IF NOT EXISTS ai_filesearch_documents (
	id TEXT PRIMARY KEY,
	tenant_id TEXT NOT NULL,
	store_name TEXT NOT NULL,
	remote_file_name TEXT NOT NULL,
	display_name TEXT NOT NULL,
	mime_type TEXT NOT NULL,
	size_bytes BIGINT NOT NULL,
	sha256 TEXT NOT NULL,
	status TEXT NOT NULL,
	metadata_json TEXT NOT NULL,
	created_at TIMESTAMP NOT NULL,
	updated_at TIMESTAMP NOT NULL
)`

const createTenantStoreSHAIndexSQL = `CREATE INDEX IF NOT EXISTS idx_ai_filesearch_documents_tenant_store_sha
	ON ai_filesearch_documents (tenant_id, store_name, sha256)`

// SQLMetadataStore implementa MetadataStore sobre *sql.DB utilizando a tabela
// ai_filesearch_documents com isolamento estrito por tenant_id.
type SQLMetadataStore struct {
	db *sql.DB
}

// NewSQLMetadataStore cria um MetadataStore respaldado por *sql.DB.
func NewSQLMetadataStore(db *sql.DB) (*SQLMetadataStore, error) {
	if db == nil {
		return nil, fmt.Errorf("%w: sql.DB is required", ErrInvalidRequest)
	}
	return &SQLMetadataStore{db: db}, nil
}

// EnsureSchema cria a tabela ai_filesearch_documents e o índice de deduplicação caso não existam.
func (s *SQLMetadataStore) EnsureSchema(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, createTableSQL); err != nil {
		return fmt.Errorf("gemini filesearch: ensure schema table: %w", err)
	}
	if _, err := s.db.ExecContext(ctx, createTenantStoreSHAIndexSQL); err != nil {
		return fmt.Errorf("gemini filesearch: ensure schema index: %w", err)
	}
	return nil
}

// SaveDocument insere ou substitui o registro na tabela ai_filesearch_documents para o tenant atual.
func (s *SQLMetadataStore) SaveDocument(ctx context.Context, doc Document) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}
	if strings.TrimSpace(doc.ID) == "" {
		return fmt.Errorf("%w: document id is required", ErrInvalidRequest)
	}
	if doc.TenantID != "" && doc.TenantID != tenantID {
		return fmt.Errorf("%w: document tenant mismatch", ErrInvalidRequest)
	}

	metaJSON := "{}"
	if len(doc.Metadata) > 0 {
		raw, err := json.Marshal(doc.Metadata)
		if err != nil {
			return fmt.Errorf("gemini filesearch: marshal metadata: %w", err)
		}
		metaJSON = string(raw)
	}

	const q = `INSERT INTO ai_filesearch_documents
		(id, tenant_id, store_name, remote_file_name, display_name, mime_type, size_bytes, sha256, status, metadata_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			store_name = excluded.store_name,
			remote_file_name = excluded.remote_file_name,
			display_name = excluded.display_name,
			mime_type = excluded.mime_type,
			size_bytes = excluded.size_bytes,
			sha256 = excluded.sha256,
			status = excluded.status,
			metadata_json = excluded.metadata_json,
			updated_at = excluded.updated_at`

	_, err = s.db.ExecContext(ctx, q,
		doc.ID,
		tenantID,
		doc.StoreName,
		doc.RemoteFileName,
		doc.DisplayName,
		doc.MIMEType,
		doc.SizeBytes,
		doc.SHA256,
		string(doc.Status),
		metaJSON,
		doc.CreatedAt.UTC(),
		doc.UpdatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("gemini filesearch: save document: %w", err)
	}
	return nil
}

// GetDocument busca um documento pelo ID garantindo isolamento por tenant_id.
func (s *SQLMetadataStore) GetDocument(ctx context.Context, id string) (Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, err
	}

	const q = `SELECT id, tenant_id, store_name, remote_file_name, display_name, mime_type, size_bytes, sha256, status, metadata_json, created_at, updated_at
		FROM ai_filesearch_documents
		WHERE id = ? AND tenant_id = ?`

	row := s.db.QueryRowContext(ctx, q, id, tenantID)
	doc, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, ErrNotFound
	}
	if err != nil {
		return Document{}, fmt.Errorf("gemini filesearch: get document: %w", err)
	}
	return doc, nil
}

// FindBySHA256 procura um documento não deletado pelo par (storeName, sha256) no tenant atual.
func (s *SQLMetadataStore) FindBySHA256(ctx context.Context, storeName, sha256Hex string) (Document, bool, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Document{}, false, err
	}

	const q = `SELECT id, tenant_id, store_name, remote_file_name, display_name, mime_type, size_bytes, sha256, status, metadata_json, created_at, updated_at
		FROM ai_filesearch_documents
		WHERE tenant_id = ? AND store_name = ? AND sha256 = ? AND status != ?
		LIMIT 1`

	row := s.db.QueryRowContext(ctx, q, tenantID, normalizeStoreName(storeName), sha256Hex, string(StatusDeleted))
	doc, err := scanDocument(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Document{}, false, nil
	}
	if err != nil {
		return Document{}, false, fmt.Errorf("gemini filesearch: find by sha256: %w", err)
	}
	return doc, true, nil
}

// ListDocuments lista documentos do tenant atual com filtros opcionais.
func (s *SQLMetadataStore) ListDocuments(ctx context.Context, filter ListFilter) ([]Document, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}

	var b strings.Builder
	b.WriteString(`SELECT id, tenant_id, store_name, remote_file_name, display_name, mime_type, size_bytes, sha256, status, metadata_json, created_at, updated_at
		FROM ai_filesearch_documents
		WHERE tenant_id = ?`)

	args := []any{tenantID}
	if strings.TrimSpace(filter.StoreName) != "" {
		b.WriteString(" AND store_name = ?")
		args = append(args, normalizeStoreName(filter.StoreName))
	}
	if filter.Status != "" {
		b.WriteString(" AND status = ?")
		args = append(args, string(filter.Status))
	}
	if filter.SHA256 != "" {
		b.WriteString(" AND sha256 = ?")
		args = append(args, filter.SHA256)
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

	rows, err := s.db.QueryContext(ctx, b.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("gemini filesearch: list documents: %w", err)
	}
	defer rows.Close()

	out := make([]Document, 0)
	for rows.Next() {
		doc, err := scanDocument(rows)
		if err != nil {
			return nil, fmt.Errorf("gemini filesearch: scan document: %w", err)
		}
		out = append(out, doc)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("gemini filesearch: iterate documents: %w", err)
	}
	return out, nil
}

// DeleteDocument remove um documento pelo ID garantindo isolamento por tenant_id.
func (s *SQLMetadataStore) DeleteDocument(ctx context.Context, id string) error {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return err
	}

	const q = `DELETE FROM ai_filesearch_documents WHERE id = ? AND tenant_id = ?`
	res, err := s.db.ExecContext(ctx, q, id, tenantID)
	if err != nil {
		return fmt.Errorf("gemini filesearch: delete document: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDocument(r rowScanner) (Document, error) {
	var (
		doc      Document
		status   string
		metaJSON string
	)
	err := r.Scan(
		&doc.ID,
		&doc.TenantID,
		&doc.StoreName,
		&doc.RemoteFileName,
		&doc.DisplayName,
		&doc.MIMEType,
		&doc.SizeBytes,
		&doc.SHA256,
		&status,
		&metaJSON,
		&doc.CreatedAt,
		&doc.UpdatedAt,
	)
	if err != nil {
		return Document{}, err
	}
	doc.Status = DocumentStatus(status)
	if strings.TrimSpace(metaJSON) != "" && metaJSON != "{}" && metaJSON != "null" {
		var m map[string]string
		if err := json.Unmarshal([]byte(metaJSON), &m); err != nil {
			return Document{}, fmt.Errorf("unmarshal metadata_json: %w", err)
		}
		doc.Metadata = m
	}
	return doc, nil
}
