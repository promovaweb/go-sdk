package comments

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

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

// Create inserts a comment and its attachments into the database.
func (s *SQLStore) Create(ctx context.Context, c Comment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	mentionsJSON, err := json.Marshal(c.Mentions)
	if err != nil {
		return fmt.Errorf("comments: marshal mentions: %w", err)
	}

	_, err = tx.ExecContext(ctx, s.q(`
		INSERT INTO comments (
			id, tenant_id, target_type, target_id, parent_id, root_id,
			author_id, author_name, body_markdown, body_html, mentions_json,
			internal, pinned, resolved, reply_count, deleted_at, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		c.ID, c.TenantID, c.Target.Type, c.Target.ID, c.ParentID, c.RootID,
		c.AuthorID, c.AuthorName, c.BodyMarkdown, c.BodyHTML, string(mentionsJSON),
		c.Internal, c.Pinned, c.Resolved, c.ReplyCount, c.DeletedAt, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return err
	}

	for _, att := range c.Attachments {
		_, err = tx.ExecContext(ctx, s.q(`
			INSERT INTO comment_attachments (
				id, tenant_id, comment_id, filename, mime_type, kind,
				byte_size, storage_key, url, width, height, duration_sec, checksum_sha256
			) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`),
			att.ID, c.TenantID, c.ID, att.Filename, att.MIMEType, string(att.Kind),
			att.ByteSize, att.StorageKey, att.URL, att.Width, att.Height, att.DurationSec, att.ChecksumSHA256,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// Get fetches a comment along with its attachments, reactions, and edit history.
func (s *SQLStore) Get(ctx context.Context, tenantID, id string) (Comment, error) {
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, target_type, target_id, parent_id, root_id,
		       author_id, author_name, body_markdown, body_html, mentions_json,
		       internal, pinned, resolved, reply_count, deleted_at, created_at, updated_at
		FROM comments
		WHERE tenant_id = ? AND id = ?
	`), tenantID, id)

	c, err := scanComment(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Comment{}, ErrNotFound
		}
		return Comment{}, err
	}

	if err := s.hydrate(ctx, &c); err != nil {
		return Comment{}, err
	}
	return c, nil
}

// Update persists changes to a comment and appends any new edit history records.
func (s *SQLStore) Update(ctx context.Context, c Comment) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	mentionsJSON, err := json.Marshal(c.Mentions)
	if err != nil {
		return fmt.Errorf("comments: marshal mentions: %w", err)
	}

	res, err := tx.ExecContext(ctx, s.q(`
		UPDATE comments
		SET body_markdown = ?, body_html = ?, mentions_json = ?,
		    internal = ?, pinned = ?, resolved = ?, reply_count = ?,
		    deleted_at = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		c.BodyMarkdown, c.BodyHTML, string(mentionsJSON),
		c.Internal, c.Pinned, c.Resolved, c.ReplyCount,
		c.DeletedAt, c.UpdatedAt,
		c.TenantID, c.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}

	if len(c.EditHistory) > 0 {
		if _, err := tx.ExecContext(ctx, s.q(`DELETE FROM comment_edits WHERE tenant_id = ? AND comment_id = ?`), c.TenantID, c.ID); err != nil {
			return err
		}
		for i, rec := range c.EditHistory {
			_, err := tx.ExecContext(ctx, s.q(`
				INSERT INTO comment_edits (tenant_id, comment_id, seq, body_markdown, body_html, edited_by, edited_at)
				VALUES (?, ?, ?, ?, ?, ?, ?)
			`), c.TenantID, c.ID, i+1, rec.BodyMarkdown, rec.BodyHTML, rec.EditedBy, rec.EditedAt)
			if err != nil {
				return err
			}
		}
	}

	return tx.Commit()
}

// List queries comments for tenantID matching filter.
func (s *SQLStore) List(ctx context.Context, tenantID string, filter Filter) ([]Comment, error) {
	var where []string
	var args []any

	where = append(where, "tenant_id = ?")
	args = append(args, tenantID)

	if filter.Target != nil {
		where = append(where, "target_type = ? AND target_id = ?")
		args = append(args, filter.Target.Type, filter.Target.ID)
	}
	if filter.ParentID != nil {
		where = append(where, "parent_id = ?")
		args = append(args, *filter.ParentID)
	}
	if filter.RootID != "" {
		where = append(where, "root_id = ?")
		args = append(args, filter.RootID)
	}
	if filter.AuthorID != "" {
		where = append(where, "author_id = ?")
		args = append(args, filter.AuthorID)
	}
	if !filter.IncludeInternal {
		where = append(where, "internal = FALSE")
	}
	if !filter.IncludeDeleted {
		where = append(where, "deleted_at IS NULL")
	}
	if filter.OnlyPinned {
		where = append(where, "pinned = TRUE")
	}
	if filter.Resolved != nil {
		where = append(where, "resolved = ?")
		args = append(args, *filter.Resolved)
	}

	query := `
		SELECT id, tenant_id, target_type, target_id, parent_id, root_id,
		       author_id, author_name, body_markdown, body_html, mentions_json,
		       internal, pinned, resolved, reply_count, deleted_at, created_at, updated_at
		FROM comments
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY pinned DESC, created_at ASC, id ASC`

	if filter.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, filter.Limit)
	}
	if filter.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Comment
	for rows.Next() {
		c, err := scanComment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range out {
		if err := s.hydrate(ctx, &out[i]); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// IncrementReplyCount updates reply_count atomically for a comment.
func (s *SQLStore) IncrementReplyCount(ctx context.Context, tenantID, id string, delta int) error {
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE comments
		SET reply_count = reply_count + ?
		WHERE tenant_id = ? AND id = ?
	`), delta, tenantID, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// AddReaction idempotently inserts a reaction row.
func (s *SQLStore) AddReaction(ctx context.Context, tenantID, commentID, emoji, userID string, now time.Time) (bool, error) {
	var exists int
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT 1 FROM comment_reactions
		WHERE tenant_id = ? AND comment_id = ? AND emoji = ? AND user_id = ?
	`), tenantID, commentID, emoji, userID).Scan(&exists)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return false, err
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO comment_reactions (tenant_id, comment_id, emoji, user_id, created_at)
		VALUES (?, ?, ?, ?, ?)
	`), tenantID, commentID, emoji, userID, now)
	if err != nil {
		return false, err
	}
	return true, nil
}

// RemoveReaction idempotently deletes a reaction row.
func (s *SQLStore) RemoveReaction(ctx context.Context, tenantID, commentID, emoji, userID string) (bool, error) {
	res, err := s.db.ExecContext(ctx, s.q(`
		DELETE FROM comment_reactions
		WHERE tenant_id = ? AND comment_id = ? AND emoji = ? AND user_id = ?
	`), tenantID, commentID, emoji, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *SQLStore) hydrate(ctx context.Context, c *Comment) error {
	// Attachments.
	attRows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, filename, mime_type, kind, byte_size, storage_key, url,
		       width, height, duration_sec, checksum_sha256
		FROM comment_attachments
		WHERE tenant_id = ? AND comment_id = ?
	`), c.TenantID, c.ID)
	if err != nil {
		return err
	}
	defer attRows.Close()
	for attRows.Next() {
		var a Attachment
		var kind string
		if err := attRows.Scan(
			&a.ID, &a.Filename, &a.MIMEType, &kind, &a.ByteSize,
			&a.StorageKey, &a.URL, &a.Width, &a.Height, &a.DurationSec, &a.ChecksumSHA256,
		); err != nil {
			return err
		}
		a.Kind = AttachmentKind(kind)
		c.Attachments = append(c.Attachments, a)
	}
	if err := attRows.Err(); err != nil {
		return err
	}

	// Reactions.
	rxRows, err := s.db.QueryContext(ctx, s.q(`
		SELECT emoji, user_id
		FROM comment_reactions
		WHERE tenant_id = ? AND comment_id = ?
		ORDER BY created_at ASC, user_id ASC
	`), c.TenantID, c.ID)
	if err != nil {
		return err
	}
	defer rxRows.Close()
	rxIndex := make(map[string]int)
	for rxRows.Next() {
		var emoji, userID string
		if err := rxRows.Scan(&emoji, &userID); err != nil {
			return err
		}
		if idx, ok := rxIndex[emoji]; ok {
			c.Reactions[idx].Users = append(c.Reactions[idx].Users, userID)
			c.Reactions[idx].Count++
		} else {
			rxIndex[emoji] = len(c.Reactions)
			c.Reactions = append(c.Reactions, ReactionSummary{
				Emoji: emoji,
				Count: 1,
				Users: []string{userID},
			})
		}
	}
	if err := rxRows.Err(); err != nil {
		return err
	}

	// Edit history.
	edRows, err := s.db.QueryContext(ctx, s.q(`
		SELECT body_markdown, body_html, edited_by, edited_at
		FROM comment_edits
		WHERE tenant_id = ? AND comment_id = ?
		ORDER BY seq ASC
	`), c.TenantID, c.ID)
	if err != nil {
		return err
	}
	defer edRows.Close()
	for edRows.Next() {
		var rec EditRecord
		if err := edRows.Scan(&rec.BodyMarkdown, &rec.BodyHTML, &rec.EditedBy, &rec.EditedAt); err != nil {
			return err
		}
		c.EditHistory = append(c.EditHistory, rec)
	}
	return edRows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanComment(s scanner) (Comment, error) {
	var c Comment
	var mentionsJSON string
	var deletedAt sql.NullTime
	err := s.Scan(
		&c.ID, &c.TenantID, &c.Target.Type, &c.Target.ID, &c.ParentID, &c.RootID,
		&c.AuthorID, &c.AuthorName, &c.BodyMarkdown, &c.BodyHTML, &mentionsJSON,
		&c.Internal, &c.Pinned, &c.Resolved, &c.ReplyCount, &deletedAt, &c.CreatedAt, &c.UpdatedAt,
	)
	if err != nil {
		return Comment{}, err
	}
	if deletedAt.Valid {
		t := deletedAt.Time
		c.DeletedAt = &t
	}
	if mentionsJSON != "" && mentionsJSON != "null" && mentionsJSON != "[]" {
		_ = json.Unmarshal([]byte(mentionsJSON), &c.Mentions)
	}
	return c, nil
}
