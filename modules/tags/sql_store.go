package tags

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
)

// ErrNilDB indicates that NewSQLStore was called with a nil *sql.DB.
var ErrNilDB = errors.New("tags: nil sql.DB")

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

// FindBySlug looks up a tag by (tenantID, tagType, slug).
func (s *SQLStore) FindBySlug(ctx context.Context, tenantID, tagType, slug string) (Tag, bool, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, slug, tag_type, color, sort_order, created_at
		FROM tags
		WHERE tenant_id = ? AND tag_type = ? AND slug = ?
	`), tenantID, tagType, slug)

	t, err := scanTag(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Tag{}, false, nil
		}
		return Tag{}, false, err
	}
	return t, true, nil
}

// Get retrieves a tag by ID within tenantID.
func (s *SQLStore) Get(ctx context.Context, tenantID, tagID string) (Tag, bool, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, slug, tag_type, color, sort_order, created_at
		FROM tags
		WHERE tenant_id = ? AND id = ?
	`), tenantID, tagID)

	t, err := scanTag(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Tag{}, false, nil
		}
		return Tag{}, false, err
	}
	return t, true, nil
}

// Create stores a new tag for tag.TenantID. If a tag with the same
// (TenantID, Type, Slug) already exists, it returns the existing tag.
func (s *SQLStore) Create(ctx context.Context, tag Tag) (Tag, error) {
	if existing, ok, err := s.FindBySlug(ctx, tag.TenantID, tag.Type, tag.Slug); err != nil {
		return Tag{}, err
	} else if ok {
		return existing, nil
	}

	_, err := s.db.ExecContext(ctx, s.q(`
		INSERT INTO tags (id, tenant_id, name, slug, tag_type, color, sort_order, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	`), tag.ID, tag.TenantID, tag.Name, tag.Slug, tag.Type, tag.Color, tag.Order, tag.CreatedAt)
	if err != nil {
		if existing, ok, findErr := s.FindBySlug(ctx, tag.TenantID, tag.Type, tag.Slug); findErr == nil && ok {
			return existing, nil
		}
		return Tag{}, err
	}
	return tag, nil
}

// List returns tags for tenantID, optionally filtered by tagType.
func (s *SQLStore) List(ctx context.Context, tenantID, tagType string) ([]Tag, error) {
	var query string
	var args []any

	if tagType != "" {
		query = `
			SELECT id, tenant_id, name, slug, tag_type, color, sort_order, created_at
			FROM tags
			WHERE tenant_id = ? AND tag_type = ?
			ORDER BY sort_order ASC, name ASC, id ASC`
		args = []any{tenantID, tagType}
	} else {
		query = `
			SELECT id, tenant_id, name, slug, tag_type, color, sort_order, created_at
			FROM tags
			WHERE tenant_id = ?
			ORDER BY sort_order ASC, name ASC, id ASC`
		args = []any{tenantID}
	}

	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Tag
	for rows.Next() {
		t, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// Delete removes a tag and all of its subject associations within tenantID.
func (s *SQLStore) Delete(ctx context.Context, tenantID, tagID string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, s.q(`
		DELETE FROM tag_subjects
		WHERE tenant_id = ? AND tag_id = ?
	`), tenantID, tagID); err != nil {
		return err
	}

	res, err := tx.ExecContext(ctx, s.q(`
		DELETE FROM tags
		WHERE tenant_id = ? AND id = ?
	`), tenantID, tagID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}

	return tx.Commit()
}

// Attach associates tagIDs with subject within tenantID.
func (s *SQLStore) Attach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error {
	if len(tagIDs) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, tagID := range tagIDs {
		var exists int
		err := tx.QueryRowContext(ctx, s.q(`
			SELECT 1 FROM tags WHERE tenant_id = ? AND id = ?
		`), tenantID, tagID).Scan(&exists)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
	}

	for _, tagID := range tagIDs {
		var exists int
		err := tx.QueryRowContext(ctx, s.q(`
			SELECT 1 FROM tag_subjects
			WHERE tenant_id = ? AND tag_id = ? AND subject_type = ? AND subject_id = ?
		`), tenantID, tagID, subject.Type, subject.ID).Scan(&exists)
		if err == nil {
			continue
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if _, err := tx.ExecContext(ctx, s.q(`
			INSERT INTO tag_subjects (tenant_id, tag_id, subject_type, subject_id)
			VALUES (?, ?, ?, ?)
		`), tenantID, tagID, subject.Type, subject.ID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Detach removes associations between subject and tagIDs within tenantID.
func (s *SQLStore) Detach(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error {
	if len(tagIDs) == 0 {
		return nil
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, tagID := range tagIDs {
		if _, err := tx.ExecContext(ctx, s.q(`
			DELETE FROM tag_subjects
			WHERE tenant_id = ? AND tag_id = ? AND subject_type = ? AND subject_id = ?
		`), tenantID, tagID, subject.Type, subject.ID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Sync replaces all tags associated with subject within tenantID by tagIDs.
func (s *SQLStore) Sync(ctx context.Context, tenantID string, subject Subject, tagIDs []string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	for _, tagID := range tagIDs {
		var exists int
		err := tx.QueryRowContext(ctx, s.q(`
			SELECT 1 FROM tags WHERE tenant_id = ? AND id = ?
		`), tenantID, tagID).Scan(&exists)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
	}

	if _, err := tx.ExecContext(ctx, s.q(`
		DELETE FROM tag_subjects
		WHERE tenant_id = ? AND subject_type = ? AND subject_id = ?
	`), tenantID, subject.Type, subject.ID); err != nil {
		return err
	}

	seen := make(map[string]struct{}, len(tagIDs))
	for _, tagID := range tagIDs {
		if _, dup := seen[tagID]; dup {
			continue
		}
		seen[tagID] = struct{}{}
		if _, err := tx.ExecContext(ctx, s.q(`
			INSERT INTO tag_subjects (tenant_id, tag_id, subject_type, subject_id)
			VALUES (?, ?, ?, ?)
		`), tenantID, tagID, subject.Type, subject.ID); err != nil {
			return err
		}
	}

	return tx.Commit()
}

// TagsForSubject returns all tags attached to subject within tenantID.
func (s *SQLStore) TagsForSubject(ctx context.Context, tenantID string, subject Subject) ([]Tag, error) {
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT t.id, t.tenant_id, t.name, t.slug, t.tag_type, t.color, t.sort_order, t.created_at
		FROM tags t
		INNER JOIN tag_subjects ts
			ON ts.tenant_id = t.tenant_id AND ts.tag_id = t.id
		WHERE ts.tenant_id = ? AND ts.subject_type = ? AND ts.subject_id = ?
		ORDER BY t.sort_order ASC, t.name ASC, t.id ASC
	`), tenantID, subject.Type, subject.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Tag
	for rows.Next() {
		t, err := scanTag(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// SubjectsWithTag returns the IDs of all subjects of subjectType that have
// tagID attached within tenantID.
func (s *SQLStore) SubjectsWithTag(ctx context.Context, tenantID, tagID, subjectType string) ([]string, error) {
	var query string
	var args []any

	if subjectType != "" {
		query = `
			SELECT subject_id
			FROM tag_subjects
			WHERE tenant_id = ? AND tag_id = ? AND subject_type = ?
			ORDER BY subject_id ASC`
		args = []any{tenantID, tagID, subjectType}
	} else {
		query = `
			SELECT subject_id
			FROM tag_subjects
			WHERE tenant_id = ? AND tag_id = ?
			ORDER BY subject_id ASC`
		args = []any{tenantID, tagID}
	}

	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

type scanner interface {
	Scan(dest ...any) error
}

func scanTag(s scanner) (Tag, error) {
	var t Tag
	err := s.Scan(&t.ID, &t.TenantID, &t.Name, &t.Slug, &t.Type, &t.Color, &t.Order, &t.CreatedAt)
	if err != nil {
		return Tag{}, err
	}
	return t, nil
}
