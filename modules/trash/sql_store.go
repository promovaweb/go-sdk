package trash

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLStoreOption configures a SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders switches query placeholders from ? (SQLite/MySQL)
// to $1, $2, ... (PostgreSQL).
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore persists trash items in any database/sql compatible engine without CGO.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore wrapping db.
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error) {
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

// rebind converts ? placeholders to $1, $2, ... when Postgres mode is enabled.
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

// Put inserts a trash item into trash_items.
func (s *SQLStore) Put(ctx context.Context, item TrashItem) error {
	if strings.TrimSpace(item.TenantID) == "" || strings.TrimSpace(item.ID) == "" {
		return ErrInvalidInput
	}
	var metaJSON sql.NullString
	if len(item.Metadata) > 0 {
		raw, err := json.Marshal(item.Metadata)
		if err != nil {
			return fmt.Errorf("trash: marshal metadata: %w", err)
		}
		metaJSON = sql.NullString{String: string(raw), Valid: true}
	}
	var payloadJSON sql.NullString
	if len(item.PayloadJSON) > 0 {
		payloadJSON = sql.NullString{String: string(item.PayloadJSON), Valid: true}
	}
	var restoredAt sql.NullTime
	if item.RestoredAt != nil {
		restoredAt = sql.NullTime{Time: item.RestoredAt.UTC(), Valid: true}
	}

	const q = `INSERT INTO trash_items (
		id, tenant_id, entity_type, entity_id, display_name,
		payload_json, metadata_json, deleted_by, reason,
		deleted_at, purge_after, restored_at, restored_by
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(
		ctx,
		s.rebind(q),
		item.ID,
		item.TenantID,
		item.EntityType,
		item.EntityID,
		item.DisplayName,
		payloadJSON,
		metaJSON,
		item.DeletedBy,
		item.Reason,
		item.DeletedAt.UTC(),
		item.PurgeAfter.UTC(),
		restoredAt,
		item.RestoredBy,
	)
	return err
}

// Get retrieves a trash item by tenantID and id.
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (TrashItem, error) {
	const q = `SELECT
		id, tenant_id, entity_type, entity_id, display_name,
		payload_json, metadata_json, deleted_by, reason,
		deleted_at, purge_after, restored_at, restored_by
	FROM trash_items
	WHERE tenant_id = ? AND id = ?`

	row := s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id)
	item, err := scanTrashItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return TrashItem{}, ErrNotFound
	}
	return item, err
}

// List queries trash items matching filter within tenantID.
func (s *SQLStore) List(ctx context.Context, tenantID string, filter ListFilter) ([]TrashItem, error) {
	var b strings.Builder
	args := make([]any, 0, 8)
	b.WriteString(`SELECT
		id, tenant_id, entity_type, entity_id, display_name,
		payload_json, metadata_json, deleted_by, reason,
		deleted_at, purge_after, restored_at, restored_by
	FROM trash_items WHERE tenant_id = ?`)
	args = append(args, tenantID)

	if !filter.IncludeRestored {
		b.WriteString(" AND restored_at IS NULL")
	}
	if et := strings.TrimSpace(filter.EntityType); et != "" {
		b.WriteString(" AND entity_type = ?")
		args = append(args, et)
	}
	if db := strings.TrimSpace(filter.DeletedBy); db != "" {
		b.WriteString(" AND deleted_by = ?")
		args = append(args, db)
	}
	if q := strings.TrimSpace(filter.Query); q != "" {
		b.WriteString(" AND LOWER(display_name) LIKE ?")
		args = append(args, "%"+strings.ToLower(q)+"%")
	}
	b.WriteString(" ORDER BY deleted_at DESC, id ASC")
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
		return nil, err
	}
	defer rows.Close()

	out := make([]TrashItem, 0)
	for rows.Next() {
		item, err := scanTrashItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

// MarkRestored updates restored_at and restored_by for an unrestored item.
func (s *SQLStore) MarkRestored(ctx context.Context, tenantID, id, restoredBy string, restoredAt time.Time) (TrashItem, error) {
	const q = `UPDATE trash_items
	SET restored_at = ?, restored_by = ?
	WHERE tenant_id = ? AND id = ? AND restored_at IS NULL`

	res, err := s.db.ExecContext(ctx, s.rebind(q), restoredAt.UTC(), restoredBy, tenantID, id)
	if err != nil {
		return TrashItem{}, err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return TrashItem{}, err
	}
	if affected == 0 {
		existing, getErr := s.Get(ctx, tenantID, id)
		if getErr != nil {
			return TrashItem{}, ErrNotFound
		}
		if existing.IsRestored() {
			return TrashItem{}, ErrAlreadyRestored
		}
		return TrashItem{}, ErrNotFound
	}
	return s.Get(ctx, tenantID, id)
}

// Delete permanently removes a trash item from trash_items.
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error {
	const q = `DELETE FROM trash_items WHERE tenant_id = ? AND id = ?`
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

// ListExpired returns all unrestored items whose purge_after is at or before now.
func (s *SQLStore) ListExpired(ctx context.Context, tenantID string, now time.Time) ([]TrashItem, error) {
	const q = `SELECT
		id, tenant_id, entity_type, entity_id, display_name,
		payload_json, metadata_json, deleted_by, reason,
		deleted_at, purge_after, restored_at, restored_by
	FROM trash_items
	WHERE tenant_id = ? AND restored_at IS NULL AND purge_after <= ?
	ORDER BY purge_after ASC, id ASC`

	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID, now.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]TrashItem, 0)
	for rows.Next() {
		item, err := scanTrashItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTrashItem(r rowScanner) (TrashItem, error) {
	var (
		item        TrashItem
		payloadJSON sql.NullString
		metaJSON    sql.NullString
		reason      sql.NullString
		restoredAt  sql.NullTime
		restoredBy  sql.NullString
	)
	err := r.Scan(
		&item.ID,
		&item.TenantID,
		&item.EntityType,
		&item.EntityID,
		&item.DisplayName,
		&payloadJSON,
		&metaJSON,
		&item.DeletedBy,
		&reason,
		&item.DeletedAt,
		&item.PurgeAfter,
		&restoredAt,
		&restoredBy,
	)
	if err != nil {
		return TrashItem{}, err
	}
	if payloadJSON.Valid && payloadJSON.String != "" {
		item.PayloadJSON = json.RawMessage(payloadJSON.String)
	}
	if metaJSON.Valid && metaJSON.String != "" {
		var meta map[string]string
		if err := json.Unmarshal([]byte(metaJSON.String), &meta); err != nil {
			return TrashItem{}, fmt.Errorf("trash: unmarshal metadata: %w", err)
		}
		item.Metadata = meta
	}
	if reason.Valid {
		item.Reason = reason.String
	}
	if restoredAt.Valid {
		t := restoredAt.Time.UTC()
		item.RestoredAt = &t
	}
	if restoredBy.Valid {
		item.RestoredBy = restoredBy.String
	}
	return item, nil
}
