package medialibrary

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLOption configures a SQLStore created with NewSQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configures SQLStore to use PostgreSQL-style ($1, $2, ...)
// query placeholders instead of the default ? placeholders.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store on top of *sql.DB using only database/sql (zero CGO).
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore creates a new SQLStore backed by db.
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

func (s *SQLStore) SaveItem(ctx context.Context, item MediaItem) error {
	tagsJSON, err := json.Marshal(item.Tags)
	if err != nil {
		return err
	}
	variantsJSON, err := json.Marshal(item.Variants)
	if err != nil {
		return err
	}
	metaJSON, err := json.Marshal(item.Metadata)
	if err != nil {
		return err
	}

	updateQ := s.rebind(`
		UPDATE medialibrary_items
		SET owner_kind = ?, owner_id = ?, collection = ?, filename = ?, original_name = ?,
		    storage_key = ?, mime_type = ?, kind = ?, byte_size = ?, sha256 = ?,
		    width = ?, height = ?, duration_sec = ?, tags_json = ?, variants_json = ?,
		    metadata_json = ?, uploaded_by = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`)
	res, err := s.db.ExecContext(ctx, updateQ,
		string(item.Owner.Kind), item.Owner.ID, item.Collection, item.Filename, item.OriginalName,
		item.StorageKey, item.MIMEType, string(item.Kind), item.ByteSize, item.SHA256,
		item.Width, item.Height, item.DurationSec, string(tagsJSON), string(variantsJSON),
		string(metaJSON), item.UploadedBy, item.UpdatedAt.UTC(),
		item.TenantID, item.ID,
	)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err == nil && rows > 0 {
		return nil
	}

	insertQ := s.rebind(`
		INSERT INTO medialibrary_items (
			id, tenant_id, owner_kind, owner_id, collection, filename, original_name,
			storage_key, mime_type, kind, byte_size, sha256, width, height, duration_sec,
			tags_json, variants_json, metadata_json, uploaded_by, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = s.db.ExecContext(ctx, insertQ,
		item.ID, item.TenantID, string(item.Owner.Kind), item.Owner.ID, item.Collection,
		item.Filename, item.OriginalName, item.StorageKey, item.MIMEType, string(item.Kind),
		item.ByteSize, item.SHA256, item.Width, item.Height, item.DurationSec,
		string(tagsJSON), string(variantsJSON), string(metaJSON), item.UploadedBy,
		item.CreatedAt.UTC(), item.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetItem(ctx context.Context, tenantID, id string) (MediaItem, error) {
	q := s.rebind(`
		SELECT id, tenant_id, owner_kind, owner_id, collection, filename, original_name,
		       storage_key, mime_type, kind, byte_size, sha256, width, height, duration_sec,
		       tags_json, variants_json, metadata_json, uploaded_by, created_at, updated_at
		FROM medialibrary_items
		WHERE tenant_id = ? AND id = ?
	`)
	row := s.db.QueryRowContext(ctx, q, tenantID, id)
	item, err := scanMediaItem(row)
	if errors.Is(err, sql.ErrNoRows) {
		return MediaItem{}, ErrNotFound
	}
	return item, err
}

func (s *SQLStore) ListItems(ctx context.Context, tenantID string, filter Filter) ([]MediaItem, error) {
	var (
		q    strings.Builder
		args []any
	)

	if !filter.Target.IsZero() {
		q.WriteString(`
			SELECT i.id, i.tenant_id, i.owner_kind, i.owner_id, i.collection, i.filename, i.original_name,
			       i.storage_key, i.mime_type, i.kind, i.byte_size, i.sha256, i.width, i.height, i.duration_sec,
			       i.tags_json, i.variants_json, i.metadata_json, i.uploaded_by, i.created_at, i.updated_at
			FROM medialibrary_items i
			INNER JOIN medialibrary_targets t
			  ON t.tenant_id = i.tenant_id AND t.media_id = i.id
			WHERE i.tenant_id = ? AND t.target_type = ? AND t.target_id = ?
		`)
		args = append(args, tenantID, filter.Target.Type, filter.Target.ID)
	} else {
		q.WriteString(`
			SELECT i.id, i.tenant_id, i.owner_kind, i.owner_id, i.collection, i.filename, i.original_name,
			       i.storage_key, i.mime_type, i.kind, i.byte_size, i.sha256, i.width, i.height, i.duration_sec,
			       i.tags_json, i.variants_json, i.metadata_json, i.uploaded_by, i.created_at, i.updated_at
			FROM medialibrary_items i
			WHERE i.tenant_id = ?
		`)
		args = append(args, tenantID)
	}

	if !filter.Owner.IsZero() {
		q.WriteString(` AND i.owner_kind = ? AND i.owner_id = ?`)
		args = append(args, string(filter.Owner.Kind), filter.Owner.ID)
	}
	if filter.Collection != "" {
		q.WriteString(` AND i.collection = ?`)
		args = append(args, filter.Collection)
	}
	if filter.Kind != "" {
		q.WriteString(` AND i.kind = ?`)
		args = append(args, string(filter.Kind))
	}
	q.WriteString(` ORDER BY i.created_at DESC, i.id ASC`)

	rows, err := s.db.QueryContext(ctx, s.rebind(q.String()), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tag := strings.TrimSpace(filter.Tag)
	search := strings.ToLower(strings.TrimSpace(filter.Search))

	out := make([]MediaItem, 0)
	for rows.Next() {
		item, err := scanMediaItem(rows)
		if err != nil {
			return nil, err
		}
		if !matchesFilter(item, filter, tag, search) {
			continue
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return paginateMediaItems(out, filter.Offset, filter.Limit), nil
}

func (s *SQLStore) DeleteItem(ctx context.Context, tenantID, id string) error {
	delTargetsQ := s.rebind(`DELETE FROM medialibrary_targets WHERE tenant_id = ? AND media_id = ?`)
	if _, err := s.db.ExecContext(ctx, delTargetsQ, tenantID, id); err != nil {
		return err
	}
	delItemQ := s.rebind(`DELETE FROM medialibrary_items WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, delItemQ, tenantID, id)
	if err != nil {
		return err
	}
	if rows, err := res.RowsAffected(); err == nil && rows == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) AttachTarget(ctx context.Context, tenantID, mediaID string, target Target) error {
	if _, err := s.GetItem(ctx, tenantID, mediaID); err != nil {
		return err
	}
	checkQ := s.rebind(`
		SELECT COUNT(1) FROM medialibrary_targets
		WHERE tenant_id = ? AND media_id = ? AND target_type = ? AND target_id = ?
	`)
	var exists int
	if err := s.db.QueryRowContext(ctx, checkQ, tenantID, mediaID, target.Type, target.ID).Scan(&exists); err != nil {
		return err
	}
	if exists > 0 {
		return nil
	}
	insertQ := s.rebind(`
		INSERT INTO medialibrary_targets (tenant_id, media_id, target_type, target_id, created_at)
		VALUES (?, ?, ?, ?, ?)
	`)
	_, err := s.db.ExecContext(ctx, insertQ, tenantID, mediaID, target.Type, target.ID, time.Now().UTC())
	return err
}

func (s *SQLStore) DetachTarget(ctx context.Context, tenantID, mediaID string, target Target) error {
	q := s.rebind(`
		DELETE FROM medialibrary_targets
		WHERE tenant_id = ? AND media_id = ? AND target_type = ? AND target_id = ?
	`)
	_, err := s.db.ExecContext(ctx, q, tenantID, mediaID, target.Type, target.ID)
	return err
}

func (s *SQLStore) ListByTarget(ctx context.Context, tenantID string, target Target) ([]MediaItem, error) {
	return s.ListItems(ctx, tenantID, Filter{Target: target})
}

func (s *SQLStore) CountTargets(ctx context.Context, tenantID, mediaID string) (int, error) {
	q := s.rebind(`SELECT COUNT(1) FROM medialibrary_targets WHERE tenant_id = ? AND media_id = ?`)
	var count int
	if err := s.db.QueryRowContext(ctx, q, tenantID, mediaID).Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (s *SQLStore) GetUsage(ctx context.Context, tenantID string, owner Owner) (UsageSummary, error) {
	items, err := s.ListItems(ctx, tenantID, Filter{Owner: owner})
	if err != nil {
		return UsageSummary{}, err
	}
	summary := UsageSummary{
		Owner:        owner,
		ByKind:       make(map[MediaKind]int64),
		ByCollection: make(map[string]int64),
	}
	for _, item := range items {
		bytes := item.TotalBytes()
		summary.TotalBytes += bytes
		summary.FileCount++
		summary.ByKind[item.Kind] += bytes
		summary.ByCollection[item.Collection] += bytes
	}
	return summary, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanMediaItem(scanner rowScanner) (MediaItem, error) {
	var (
		item         MediaItem
		ownerKind    string
		kind         string
		tagsJSON     string
		variantsJSON string
		metaJSON     string
	)
	err := scanner.Scan(
		&item.ID, &item.TenantID, &ownerKind, &item.Owner.ID, &item.Collection,
		&item.Filename, &item.OriginalName, &item.StorageKey, &item.MIMEType, &kind,
		&item.ByteSize, &item.SHA256, &item.Width, &item.Height, &item.DurationSec,
		&tagsJSON, &variantsJSON, &metaJSON, &item.UploadedBy, &item.CreatedAt, &item.UpdatedAt,
	)
	if err != nil {
		return MediaItem{}, err
	}
	item.Owner.Kind = OwnerKind(ownerKind)
	item.Kind = MediaKind(kind)
	if tagsJSON != "" && tagsJSON != "null" {
		_ = json.Unmarshal([]byte(tagsJSON), &item.Tags)
	}
	if variantsJSON != "" && variantsJSON != "null" {
		_ = json.Unmarshal([]byte(variantsJSON), &item.Variants)
	}
	if metaJSON != "" && metaJSON != "null" {
		_ = json.Unmarshal([]byte(metaJSON), &item.Metadata)
	}
	return item, nil
}
