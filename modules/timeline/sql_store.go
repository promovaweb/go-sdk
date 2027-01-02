package timeline

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// ErrNilDB indicates that NewSQLStore was called with a nil *sql.DB.
var ErrNilDB = errors.New("timeline: nil sql.DB")

// SQLOption configures a SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders configures SQLStore to rewrite ? placeholders into
// PostgreSQL $1, $2, ... numbered parameters.
func WithPostgresPlaceholders() SQLOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implements Store over *sql.DB using standard SQL with zero CGO.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore backed by db.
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

func (s *SQLStore) q(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

// Append inserts a new timeline item scoped to its validated TenantID.
func (s *SQLStore) Append(ctx context.Context, item Item) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := tenant.Validate(item.TenantID); err != nil {
		return err
	}
	if item.ID == "" {
		return ErrEmptyID
	}

	var exists int
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT 1 FROM timeline_items WHERE tenant_id = ? AND id = ?
	`), item.TenantID, item.ID).Scan(&exists)
	if err == nil {
		return ErrDuplicateID
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	metaJSON, err := marshalMetadata(item.Metadata)
	if err != nil {
		return fmt.Errorf("timeline: marshal metadata: %w", err)
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO timeline_items (
			id, tenant_id, subject_type, subject_id, kind, title, body,
			actor_id, actor_type, pinned, archived, metadata_json,
			occurred_at, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		item.ID, item.TenantID, item.SubjectType, item.SubjectID, item.Kind, item.Title, item.Body,
		item.ActorID, string(item.ActorType), item.Pinned, item.Archived, metaJSON,
		item.OccurredAt, item.CreatedAt,
	)
	return err
}

// Get retrieves a single timeline item by tenantID and id.
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (Item, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := tenant.Validate(tenantID); err != nil {
		return Item{}, err
	}
	if id == "" {
		return Item{}, ErrEmptyID
	}

	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, subject_type, subject_id, kind, title, body,
		       actor_id, actor_type, pinned, archived, metadata_json,
		       occurred_at, created_at
		FROM timeline_items
		WHERE tenant_id = ? AND id = ?
	`), tenantID, id)

	item, err := scanItem(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Item{}, ErrNotFound
		}
		return Item{}, err
	}
	return item, nil
}

// List queries timeline items for tenantID matching opts.
func (s *SQLStore) List(ctx context.Context, tenantID string, opts ListOptions) ([]Item, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}

	var where []string
	var args []any

	where = append(where, "tenant_id = ?")
	args = append(args, tenantID)

	if !opts.IncludeArchived {
		where = append(where, "archived = FALSE")
	}
	if opts.SubjectType != "" {
		where = append(where, "subject_type = ?")
		args = append(args, opts.SubjectType)
	}
	if opts.SubjectID != "" {
		where = append(where, "subject_id = ?")
		args = append(args, opts.SubjectID)
	}
	if len(opts.Kinds) > 0 {
		placeholders := make([]string, len(opts.Kinds))
		for i, k := range opts.Kinds {
			placeholders[i] = "?"
			args = append(args, k)
		}
		where = append(where, "kind IN ("+strings.Join(placeholders, ", ")+")")
	}
	if opts.Before != nil {
		where = append(where, "occurred_at < ?")
		args = append(args, *opts.Before)
	}
	if opts.After != nil {
		where = append(where, "occurred_at > ?")
		args = append(args, *opts.After)
	}

	orderBy := "occurred_at DESC, created_at DESC, id ASC"
	if opts.PinnedFirst {
		orderBy = "pinned DESC, " + orderBy
	}

	query := `
		SELECT id, tenant_id, subject_type, subject_id, kind, title, body,
		       actor_id, actor_type, pinned, archived, metadata_json,
		       occurred_at, created_at
		FROM timeline_items
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY ` + orderBy

	if opts.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, opts.Limit)
	}

	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Item
	for rows.Next() {
		item, err := scanItem(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		return []Item{}, nil
	}
	return out, nil
}

// Update persists changes to an existing timeline item within its TenantID.
func (s *SQLStore) Update(ctx context.Context, item Item) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := tenant.Validate(item.TenantID); err != nil {
		return err
	}
	if item.ID == "" {
		return ErrEmptyID
	}

	metaJSON, err := marshalMetadata(item.Metadata)
	if err != nil {
		return fmt.Errorf("timeline: marshal metadata: %w", err)
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE timeline_items
		SET subject_type = ?, subject_id = ?, kind = ?, title = ?, body = ?,
		    actor_id = ?, actor_type = ?, pinned = ?, archived = ?,
		    metadata_json = ?, occurred_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		item.SubjectType, item.SubjectID, item.Kind, item.Title, item.Body,
		item.ActorID, string(item.ActorType), item.Pinned, item.Archived,
		metaJSON, item.OccurredAt,
		item.TenantID, item.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete removes a timeline item by tenantID and id.
func (s *SQLStore) Delete(ctx context.Context, tenantID, id string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if id == "" {
		return ErrEmptyID
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM timeline_items
		WHERE tenant_id = ? AND id = ?
	`), tenantID, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanItem(s scanner) (Item, error) {
	var item Item
	var actorType, metaJSON string
	err := s.Scan(
		&item.ID, &item.TenantID, &item.SubjectType, &item.SubjectID,
		&item.Kind, &item.Title, &item.Body,
		&item.ActorID, &actorType, &item.Pinned, &item.Archived,
		&metaJSON, &item.OccurredAt, &item.CreatedAt,
	)
	if err != nil {
		return Item{}, err
	}
	item.ActorType = identity.ActorType(actorType)
	item.Metadata = unmarshalMetadata(metaJSON)
	return item, nil
}

func marshalMetadata(m map[string]any) (string, error) {
	if len(m) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalMetadata(raw string) map[string]any {
	if raw == "" || raw == "null" || raw == "{}" {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil || len(m) == 0 {
		return nil
	}
	return m
}
