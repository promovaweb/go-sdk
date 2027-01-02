package notify

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"
)

// PlaceholderStyle controls the SQL bind parameter syntax used by SQLStore.
type PlaceholderStyle int

const (
	// PlaceholderQuestion uses '?' placeholders (SQLite, MySQL).
	PlaceholderQuestion PlaceholderStyle = iota
	// PlaceholderDollar uses '$1, $2, ...' placeholders (PostgreSQL).
	PlaceholderDollar
)

var validSQLIdentifier = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// SQLStoreOption configures a SQLStore.
type SQLStoreOption func(*SQLStore)

// WithTableName sets a custom table name for SQLStore (default "notifications").
func WithTableName(table string) SQLStoreOption {
	return func(s *SQLStore) {
		s.table = strings.TrimSpace(table)
	}
}

// WithPlaceholderStyle configures the SQL placeholder style ('?' or '$1').
func WithPlaceholderStyle(style PlaceholderStyle) SQLStoreOption {
	return func(s *SQLStore) {
		s.placeholder = style
	}
}

// SQLStore is a pure-Go database/sql implementation of Store (zero CGO).
type SQLStore struct {
	db          *sql.DB
	table       string
	placeholder PlaceholderStyle
}

// NewSQLStore creates a new SQLStore backed by db.
func NewSQLStore(db *sql.DB, opts ...SQLStoreOption) (*SQLStore, error) {
	if db == nil {
		return nil, errors.New("notify: sql db is required")
	}
	s := &SQLStore{
		db:          db,
		table:       "notifications",
		placeholder: PlaceholderQuestion,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	if !validSQLIdentifier.MatchString(s.table) {
		return nil, fmt.Errorf("notify: invalid table name %q", s.table)
	}
	return s, nil
}

func (s *SQLStore) ph(index int) string {
	if s.placeholder == PlaceholderDollar {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

// Save inserts a NotificationRecord into the database.
func (s *SQLStore) Save(ctx context.Context, record NotificationRecord) error {
	if ctx == nil {
		ctx = context.Background()
	}
	rec := record.Clone()
	if rec.ID == "" {
		rec.ID = generateRecordID()
	}
	if rec.Severity == "" {
		rec.Severity = SeverityInfo
	}
	if rec.CreatedAt.IsZero() {
		rec.CreatedAt = time.Now().UTC()
	}

	channelsJSON, err := json.Marshal(rec.Channels)
	if err != nil {
		return fmt.Errorf("notify: marshal channels: %w", err)
	}
	if rec.Channels == nil {
		channelsJSON = []byte("[]")
	}

	deliveriesJSON, err := json.Marshal(rec.Deliveries)
	if err != nil {
		return fmt.Errorf("notify: marshal deliveries: %w", err)
	}
	if rec.Deliveries == nil {
		deliveriesJSON = []byte("{}")
	}

	metadataJSON, err := json.Marshal(rec.Metadata)
	if err != nil {
		return fmt.Errorf("notify: marshal metadata: %w", err)
	}
	if rec.Metadata == nil {
		metadataJSON = []byte("{}")
	}

	var readAt any
	if rec.ReadAt != nil {
		readAt = rec.ReadAt.UTC().Format(time.RFC3339Nano)
	}

	query := fmt.Sprintf(
		`INSERT INTO %s (id, tenant_id, recipient_id, category, title, body, severity, channels_json, deliveries_json, metadata_json, read_at, created_at) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s, %s)`,
		s.table,
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6),
		s.ph(7), s.ph(8), s.ph(9), s.ph(10), s.ph(11), s.ph(12),
	)

	_, err = s.db.ExecContext(
		ctx, query,
		rec.ID,
		rec.TenantID,
		rec.RecipientID,
		rec.Category,
		rec.Title,
		rec.Body,
		string(rec.Severity),
		string(channelsJSON),
		string(deliveriesJSON),
		string(metadataJSON),
		readAt,
		rec.CreatedAt.UTC().Format(time.RFC3339Nano),
	)
	if err != nil {
		return fmt.Errorf("notify: insert notification: %w", err)
	}
	return nil
}

// Get retrieves a single NotificationRecord scoped to tenantID and recipientID.
func (s *SQLStore) Get(ctx context.Context, tenantID, recipientID, id string) (NotificationRecord, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	query := fmt.Sprintf(
		`SELECT id, tenant_id, recipient_id, category, title, body, severity, channels_json, deliveries_json, metadata_json, read_at, created_at FROM %s WHERE tenant_id = %s AND recipient_id = %s AND id = %s`,
		s.table, s.ph(1), s.ph(2), s.ph(3),
	)

	row := s.db.QueryRowContext(ctx, query, tenantID, recipientID, id)
	rec, err := scanNotificationRow(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return NotificationRecord{}, ErrNotFound
		}
		return NotificationRecord{}, err
	}
	return rec, nil
}

// List returns persisted notifications matching filter, ordered by created_at descending.
func (s *SQLStore) List(ctx context.Context, filter Filter) ([]NotificationRecord, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	var conditions []string
	var args []any
	idx := 1

	if filter.TenantID != "" {
		conditions = append(conditions, fmt.Sprintf("tenant_id = %s", s.ph(idx)))
		args = append(args, filter.TenantID)
		idx++
	}
	if filter.RecipientID != "" {
		conditions = append(conditions, fmt.Sprintf("recipient_id = %s", s.ph(idx)))
		args = append(args, filter.RecipientID)
		idx++
	}
	if filter.Category != "" {
		conditions = append(conditions, fmt.Sprintf("category = %s", s.ph(idx)))
		args = append(args, filter.Category)
		idx++
	}
	if filter.Severity != "" {
		conditions = append(conditions, fmt.Sprintf("severity = %s", s.ph(idx)))
		args = append(args, string(filter.Severity))
		idx++
	}
	if filter.UnreadOnly {
		conditions = append(conditions, "read_at IS NULL")
	}

	var qb strings.Builder
	fmt.Fprintf(&qb,
		`SELECT id, tenant_id, recipient_id, category, title, body, severity, channels_json, deliveries_json, metadata_json, read_at, created_at FROM %s`,
		s.table,
	)
	if len(conditions) > 0 {
		qb.WriteString(" WHERE ")
		qb.WriteString(strings.Join(conditions, " AND "))
	}
	qb.WriteString(" ORDER BY created_at DESC, id DESC")

	if filter.Limit > 0 {
		fmt.Fprintf(&qb, " LIMIT %s", s.ph(idx))
		args = append(args, filter.Limit)
		idx++
	}
	if filter.Offset > 0 {
		fmt.Fprintf(&qb, " OFFSET %s", s.ph(idx))
		args = append(args, filter.Offset)
	}

	rows, err := s.db.QueryContext(ctx, qb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("notify: list notifications: %w", err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]NotificationRecord, 0)
	for rows.Next() {
		rec, scanErr := scanNotificationRow(rows)
		if scanErr != nil {
			return nil, scanErr
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("notify: iterate notifications: %w", err)
	}
	return out, nil
}

// MarkRead marks a single notification as read for the given tenant and recipient.
func (s *SQLStore) MarkRead(ctx context.Context, tenantID, recipientID, id string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	query := fmt.Sprintf(
		`UPDATE %s SET read_at = %s WHERE tenant_id = %s AND recipient_id = %s AND id = %s AND read_at IS NULL`,
		s.table, s.ph(1), s.ph(2), s.ph(3), s.ph(4),
	)

	res, err := s.db.ExecContext(ctx, query, now, tenantID, recipientID, id)
	if err != nil {
		return fmt.Errorf("notify: mark read: %w", err)
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		// Verify whether the record exists (already read is idempotent).
		if _, getErr := s.Get(ctx, tenantID, recipientID, id); getErr != nil {
			return getErr
		}
	}
	return nil
}

// MarkAllRead marks all unread notifications for the given tenant and recipient as read.
func (s *SQLStore) MarkAllRead(ctx context.Context, tenantID, recipientID string) error {
	if ctx == nil {
		ctx = context.Background()
	}

	now := time.Now().UTC().Format(time.RFC3339Nano)
	query := fmt.Sprintf(
		`UPDATE %s SET read_at = %s WHERE tenant_id = %s AND recipient_id = %s AND read_at IS NULL`,
		s.table, s.ph(1), s.ph(2), s.ph(3),
	)

	if _, err := s.db.ExecContext(ctx, query, now, tenantID, recipientID); err != nil {
		return fmt.Errorf("notify: mark all read: %w", err)
	}
	return nil
}

// UnreadCount returns the number of unread notifications for the given tenant and recipient.
func (s *SQLStore) UnreadCount(ctx context.Context, tenantID, recipientID string) (int, error) {
	if ctx == nil {
		ctx = context.Background()
	}

	query := fmt.Sprintf(
		`SELECT COUNT(*) FROM %s WHERE tenant_id = %s AND recipient_id = %s AND read_at IS NULL`,
		s.table, s.ph(1), s.ph(2),
	)

	var count int
	if err := s.db.QueryRowContext(ctx, query, tenantID, recipientID).Scan(&count); err != nil {
		return 0, fmt.Errorf("notify: unread count: %w", err)
	}
	return count, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanNotificationRow(scanner rowScanner) (NotificationRecord, error) {
	var (
		rec            NotificationRecord
		severityStr    string
		channelsJSON   string
		deliveriesJSON string
		metadataJSON   string
		readAtNull     sql.NullString
		createdAtStr   string
	)

	err := scanner.Scan(
		&rec.ID,
		&rec.TenantID,
		&rec.RecipientID,
		&rec.Category,
		&rec.Title,
		&rec.Body,
		&severityStr,
		&channelsJSON,
		&deliveriesJSON,
		&metadataJSON,
		&readAtNull,
		&createdAtStr,
	)
	if err != nil {
		return NotificationRecord{}, err
	}

	rec.Severity = Severity(severityStr)
	if channelsJSON != "" {
		if err := json.Unmarshal([]byte(channelsJSON), &rec.Channels); err != nil {
			return NotificationRecord{}, fmt.Errorf("notify: unmarshal channels: %w", err)
		}
	}
	if deliveriesJSON != "" {
		if err := json.Unmarshal([]byte(deliveriesJSON), &rec.Deliveries); err != nil {
			return NotificationRecord{}, fmt.Errorf("notify: unmarshal deliveries: %w", err)
		}
	}
	if metadataJSON != "" {
		if err := json.Unmarshal([]byte(metadataJSON), &rec.Metadata); err != nil {
			return NotificationRecord{}, fmt.Errorf("notify: unmarshal metadata: %w", err)
		}
	}
	if readAtNull.Valid && readAtNull.String != "" {
		t, parseErr := time.Parse(time.RFC3339Nano, readAtNull.String)
		if parseErr != nil {
			return NotificationRecord{}, fmt.Errorf("notify: parse read_at: %w", parseErr)
		}
		rec.ReadAt = &t
	}
	if createdAtStr != "" {
		t, parseErr := time.Parse(time.RFC3339Nano, createdAtStr)
		if parseErr != nil {
			return NotificationRecord{}, fmt.Errorf("notify: parse created_at: %w", parseErr)
		}
		rec.CreatedAt = t
	}
	return rec, nil
}
