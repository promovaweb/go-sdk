package memory

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLStoreOption configura o comportamento do SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders habilita placeholders posicionais ($1, $2, ...)
// para PostgreSQL. Por padrao o SQLStore usa placeholders '?'.
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgresPlaceholders = true
	}
}

// SQLStore implementa Store sobre *sql.DB (database/sql puro, zero CGO)
// com isolamento estrito por tenant_id e suporte a '?' ou '$1'.
type SQLStore struct {
	db                   *sql.DB
	postgresPlaceholders bool
}

// NewSQLStore cria um SQLStore sobre a conexao *sql.DB informada.
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) *SQLStore {
	s := &SQLStore{db: db}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *SQLStore) ph(index int) string {
	if s.postgresPlaceholders {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

// Save persiste um MemoryItem. Quando Key nao e vazia, verifica existencia por
// (tenant_id, subject_kind, subject_id, kind, mem_key) e realiza upsert.
func (s *SQLStore) Save(ctx context.Context, item MemoryItem) (MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return MemoryItem{}, err
	}
	if s.db == nil {
		return MemoryItem{}, ErrNilDB
	}

	if item.Key != "" {
		existingID, createdAt, found, err := s.findByKey(ctx, item)
		if err != nil {
			return MemoryItem{}, err
		}
		if found {
			updated := item.Clone()
			updated.ID = existingID
			updated.CreatedAt = createdAt
			return s.Update(ctx, updated)
		}
	}

	tagsJSON, metadataJSON, expiresAt, createdAt, updatedAt, err := marshalItemFields(item)
	if err != nil {
		return MemoryItem{}, err
	}

	query := fmt.Sprintf(
		"INSERT INTO ai_memory_items "+
			"(id, tenant_id, subject_kind, subject_id, kind, mem_key, content, confidence, source_session_id, tags_json, metadata_json, expires_at, created_at, updated_at) "+
			"VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7),
		s.ph(8), s.ph(9), s.ph(10), s.ph(11), s.ph(12), s.ph(13), s.ph(14),
	)
	_, err = s.db.ExecContext(ctx, query,
		item.ID, item.TenantID, string(item.SubjectKind), item.SubjectID,
		string(item.Kind), item.Key, item.Content, item.Confidence,
		item.SourceSessionID, tagsJSON, metadataJSON, expiresAt, createdAt, updatedAt,
	)
	if err != nil {
		return MemoryItem{}, fmt.Errorf("memory: sql save item: %w", err)
	}
	return item.Clone(), nil
}

func (s *SQLStore) findByKey(ctx context.Context, item MemoryItem) (string, time.Time, bool, error) {
	query := fmt.Sprintf(
		"SELECT id, created_at FROM ai_memory_items "+
			"WHERE tenant_id = %s AND subject_kind = %s AND subject_id = %s AND kind = %s AND mem_key = %s",
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5),
	)
	var id, createdRaw string
	err := s.db.QueryRowContext(ctx, query,
		item.TenantID, string(item.SubjectKind), item.SubjectID, string(item.Kind), item.Key,
	).Scan(&id, &createdRaw)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", time.Time{}, false, nil
		}
		return "", time.Time{}, false, fmt.Errorf("memory: sql find by key: %w", err)
	}
	createdAt, _ := time.Parse(time.RFC3339Nano, createdRaw)
	return id, createdAt, true, nil
}

// Get busca um item por tenantID e id.
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return MemoryItem{}, err
	}
	if s.db == nil {
		return MemoryItem{}, ErrNilDB
	}

	query := fmt.Sprintf(
		"SELECT id, tenant_id, subject_kind, subject_id, kind, mem_key, content, confidence, source_session_id, tags_json, metadata_json, expires_at, created_at, updated_at "+
			"FROM ai_memory_items WHERE tenant_id = %s AND id = %s",
		s.ph(1), s.ph(2),
	)
	row := s.db.QueryRowContext(ctx, query, tenantID, id)
	item, err := scanMemoryItem(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MemoryItem{}, ErrNotFound
		}
		return MemoryItem{}, fmt.Errorf("memory: sql get item: %w", err)
	}
	return item, nil
}

// Update atualiza um item existente no tenant.
func (s *SQLStore) Update(ctx context.Context, item MemoryItem) (MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return MemoryItem{}, err
	}
	if s.db == nil {
		return MemoryItem{}, ErrNilDB
	}

	tagsJSON, metadataJSON, expiresAt, _, updatedAt, err := marshalItemFields(item)
	if err != nil {
		return MemoryItem{}, err
	}

	query := fmt.Sprintf(
		"UPDATE ai_memory_items SET "+
			"subject_kind = %s, subject_id = %s, kind = %s, mem_key = %s, content = %s, "+
			"confidence = %s, source_session_id = %s, tags_json = %s, metadata_json = %s, "+
			"expires_at = %s, updated_at = %s "+
			"WHERE tenant_id = %s AND id = %s",
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5),
		s.ph(6), s.ph(7), s.ph(8), s.ph(9),
		s.ph(10), s.ph(11),
		s.ph(12), s.ph(13),
	)
	res, err := s.db.ExecContext(ctx, query,
		string(item.SubjectKind), item.SubjectID, string(item.Kind), item.Key, item.Content,
		item.Confidence, item.SourceSessionID, tagsJSON, metadataJSON,
		expiresAt, updatedAt,
		item.TenantID, item.ID,
	)
	if err != nil {
		return MemoryItem{}, fmt.Errorf("memory: sql update item: %w", err)
	}
	if res != nil {
		if affected, _ := res.RowsAffected(); affected == 0 {
			return MemoryItem{}, ErrNotFound
		}
	}
	return item.Clone(), nil
}

// Delete remove um item individual no tenant.
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.db == nil {
		return ErrNilDB
	}

	query := fmt.Sprintf(
		"DELETE FROM ai_memory_items WHERE tenant_id = %s AND id = %s",
		s.ph(1), s.ph(2),
	)
	res, err := s.db.ExecContext(ctx, query, tenantID, id)
	if err != nil {
		return fmt.Errorf("memory: sql delete item: %w", err)
	}
	if res != nil {
		if affected, _ := res.RowsAffected(); affected == 0 {
			return ErrNotFound
		}
	}
	return nil
}

// DeleteBySubject remove todos os itens de um sujeito dentro do tenant (LGPD).
func (s *SQLStore) DeleteBySubject(ctx context.Context, tenantID string, subject Subject) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if s.db == nil {
		return 0, ErrNilDB
	}

	query := fmt.Sprintf(
		"DELETE FROM ai_memory_items WHERE tenant_id = %s AND subject_kind = %s AND subject_id = %s",
		s.ph(1), s.ph(2), s.ph(3),
	)
	res, err := s.db.ExecContext(ctx, query, tenantID, string(subject.Kind), subject.ID)
	if err != nil {
		return 0, fmt.Errorf("memory: sql delete by subject: %w", err)
	}
	if res == nil {
		return 0, nil
	}
	affected, _ := res.RowsAffected()
	return affected, nil
}

// List consulta itens do tenant com filtros SQL basicos e ordenacao em memoria
// consistente com o MemoryStore.
func (s *SQLStore) List(ctx context.Context, tenantID string, filter RecallFilter, now time.Time) ([]MemoryItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.db == nil {
		return nil, ErrNilDB
	}

	clauses := []string{fmt.Sprintf("tenant_id = %s", s.ph(1))}
	args := []any{tenantID}
	idx := 2

	if filter.Subject != nil {
		clauses = append(clauses, fmt.Sprintf("subject_kind = %s", s.ph(idx)))
		args = append(args, string(filter.Subject.Kind))
		idx++
		clauses = append(clauses, fmt.Sprintf("subject_id = %s", s.ph(idx)))
		args = append(args, filter.Subject.ID)
		idx++
	}
	if !filter.IncludeExpired {
		clauses = append(clauses, fmt.Sprintf("(expires_at IS NULL OR expires_at > %s)", s.ph(idx)))
		args = append(args, now.UTC().Format(time.RFC3339Nano))
	}

	query := "SELECT id, tenant_id, subject_kind, subject_id, kind, mem_key, content, confidence, source_session_id, tags_json, metadata_json, expires_at, created_at, updated_at " +
		"FROM ai_memory_items WHERE " + strings.Join(clauses, " AND ")

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("memory: sql list items: %w", err)
	}
	defer rows.Close()

	var items []MemoryItem
	for rows.Next() {
		item, err := scanMemoryItem(rows)
		if err != nil {
			return nil, fmt.Errorf("memory: sql scan item: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("memory: sql rows err: %w", err)
	}

	return filterAndSortItems(items, filter, now), nil
}

// PruneExpired remove itens expirados do tenant no instante now.
func (s *SQLStore) PruneExpired(ctx context.Context, tenantID string, now time.Time) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if s.db == nil {
		return 0, ErrNilDB
	}

	query := fmt.Sprintf(
		"DELETE FROM ai_memory_items WHERE tenant_id = %s AND expires_at IS NOT NULL AND expires_at <= %s",
		s.ph(1), s.ph(2),
	)
	res, err := s.db.ExecContext(ctx, query, tenantID, now.UTC().Format(time.RFC3339Nano))
	if err != nil {
		return 0, fmt.Errorf("memory: sql prune expired: %w", err)
	}
	if res == nil {
		return 0, nil
	}
	affected, _ := res.RowsAffected()
	return affected, nil
}

// SaveCorrection persiste um registro de correcao na tabela ai_memory_corrections.
func (s *SQLStore) SaveCorrection(ctx context.Context, rec CorrectionRecord) (CorrectionRecord, error) {
	if err := ctx.Err(); err != nil {
		return CorrectionRecord{}, err
	}
	if s.db == nil {
		return CorrectionRecord{}, ErrNilDB
	}

	query := fmt.Sprintf(
		"INSERT INTO ai_memory_corrections "+
			"(id, tenant_id, agent_id, input_text, wrong_output, corrected_output, rule_text, created_at) "+
			"VALUES (%s, %s, %s, %s, %s, %s, %s, %s)",
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7), s.ph(8),
	)
	_, err := s.db.ExecContext(ctx, query,
		rec.ID, rec.TenantID, rec.AgentID, rec.Input,
		rec.WrongOutput, rec.CorrectedOutput, rec.Rule,
		rec.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return CorrectionRecord{}, fmt.Errorf("memory: sql save correction: %w", err)
	}
	return rec, nil
}

// ListCorrections lista correcoes do tenant (opcionalmente filtradas por agentID).
func (s *SQLStore) ListCorrections(ctx context.Context, tenantID, agentID string, limit int) ([]CorrectionRecord, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.db == nil {
		return nil, ErrNilDB
	}

	clauses := []string{fmt.Sprintf("tenant_id = %s", s.ph(1))}
	args := []any{tenantID}
	idx := 2
	if agentID != "" {
		clauses = append(clauses, fmt.Sprintf("agent_id = %s", s.ph(idx)))
		args = append(args, agentID)
		idx++
	}

	query := "SELECT id, tenant_id, agent_id, input_text, wrong_output, corrected_output, rule_text, created_at " +
		"FROM ai_memory_corrections WHERE " + strings.Join(clauses, " AND ") + " ORDER BY created_at DESC"
	if limit > 0 {
		query += fmt.Sprintf(" LIMIT %s", s.ph(idx))
		args = append(args, limit)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("memory: sql list corrections: %w", err)
	}
	defer rows.Close()

	var out []CorrectionRecord
	for rows.Next() {
		var rec CorrectionRecord
		var createdRaw string
		if err := rows.Scan(&rec.ID, &rec.TenantID, &rec.AgentID, &rec.Input, &rec.WrongOutput, &rec.CorrectedOutput, &rec.Rule, &createdRaw); err != nil {
			return nil, fmt.Errorf("memory: sql scan correction: %w", err)
		}
		rec.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdRaw)
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("memory: sql corrections rows err: %w", err)
	}
	return out, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMemoryItem(scanner rowScanner) (MemoryItem, error) {
	var item MemoryItem
	var subjectKind, kind, tagsJSON, metadataJSON, createdRaw, updatedRaw string
	var expiresRaw sql.NullString

	err := scanner.Scan(
		&item.ID, &item.TenantID, &subjectKind, &item.SubjectID,
		&kind, &item.Key, &item.Content, &item.Confidence,
		&item.SourceSessionID, &tagsJSON, &metadataJSON, &expiresRaw,
		&createdRaw, &updatedRaw,
	)
	if err != nil {
		return MemoryItem{}, err
	}

	item.SubjectKind = SubjectKind(subjectKind)
	item.Kind = MemoryKind(kind)
	if tagsJSON != "" {
		_ = json.Unmarshal([]byte(tagsJSON), &item.Tags)
	}
	if metadataJSON != "" {
		_ = json.Unmarshal([]byte(metadataJSON), &item.Metadata)
	}
	if expiresRaw.Valid && expiresRaw.String != "" {
		if t, parseErr := time.Parse(time.RFC3339Nano, expiresRaw.String); parseErr == nil {
			u := t.UTC()
			item.ExpiresAt = &u
		}
	}
	item.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdRaw)
	item.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedRaw)
	return item, nil
}

func marshalItemFields(item MemoryItem) (tagsJSON, metadataJSON string, expiresAt any, createdAt, updatedAt string, err error) {
	tags := item.Tags
	if tags == nil {
		tags = []string{}
	}
	tb, err := json.Marshal(tags)
	if err != nil {
		return "", "", nil, "", "", fmt.Errorf("memory: marshal tags: %w", err)
	}
	meta := item.Metadata
	if meta == nil {
		meta = map[string]string{}
	}
	mb, err := json.Marshal(meta)
	if err != nil {
		return "", "", nil, "", "", fmt.Errorf("memory: marshal metadata: %w", err)
	}
	if item.ExpiresAt != nil {
		expiresAt = item.ExpiresAt.UTC().Format(time.RFC3339Nano)
	}
	return string(tb), string(mb), expiresAt, item.CreatedAt.UTC().Format(time.RFC3339Nano), item.UpdatedAt.UTC().Format(time.RFC3339Nano), nil
}
