package activitylog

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
var ErrNilDB = errors.New("activitylog: nil sql.DB")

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

// Append inserts an immutable audit entry scoped to its validated TenantID.
func (s *SQLStore) Append(ctx context.Context, entry Entry) error {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := tenant.Validate(entry.TenantID); err != nil {
		return err
	}

	propsJSON, err := marshalJSONMap(entry.Properties)
	if err != nil {
		return fmt.Errorf("activitylog: marshal properties: %w", err)
	}
	oldJSON, err := marshalJSONMap(entry.Old)
	if err != nil {
		return fmt.Errorf("activitylog: marshal old: %w", err)
	}
	newJSON, err := marshalJSONMap(entry.New)
	if err != nil {
		return fmt.Errorf("activitylog: marshal new: %w", err)
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO activity_logs (
			id, tenant_id, log_name, event, description,
			subject_type, subject_id, causer_id, causer_type,
			properties_json, old_json, new_json, created_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		entry.ID, entry.TenantID, entry.LogName, entry.Event, entry.Description,
		entry.SubjectType, entry.SubjectID, entry.CauserID, string(entry.CauserType),
		propsJSON, oldJSON, newJSON, entry.CreatedAt,
	)
	return err
}

// List queries audit entries belonging to tenantID matching q.
func (s *SQLStore) List(ctx context.Context, tenantID string, q Query) ([]Entry, error) {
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

	if q.LogName != "" {
		where = append(where, "log_name = ?")
		args = append(args, q.LogName)
	}
	if q.Event != "" {
		where = append(where, "event = ?")
		args = append(args, q.Event)
	}
	if q.SubjectType != "" {
		where = append(where, "subject_type = ?")
		args = append(args, q.SubjectType)
	}
	if q.SubjectID != "" {
		where = append(where, "subject_id = ?")
		args = append(args, q.SubjectID)
	}
	if q.CauserID != "" {
		where = append(where, "causer_id = ?")
		args = append(args, q.CauserID)
	}
	if q.From != nil {
		where = append(where, "created_at >= ?")
		args = append(args, *q.From)
	}
	if q.To != nil {
		where = append(where, "created_at <= ?")
		args = append(args, *q.To)
	}

	query := `
		SELECT id, tenant_id, log_name, event, description,
		       subject_type, subject_id, causer_id, causer_type,
		       properties_json, old_json, new_json, created_at
		FROM activity_logs
		WHERE ` + strings.Join(where, " AND ") + `
		ORDER BY created_at ASC, id ASC`

	if q.Limit > 0 {
		query += " LIMIT ?"
		args = append(args, q.Limit)
	}
	if q.Offset > 0 {
		query += " OFFSET ?"
		args = append(args, q.Offset)
	}

	rows, err := s.db.QueryContext(ctx, s.q(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Entry
	for rows.Next() {
		var e Entry
		var causerType, propsJSON, oldJSON, newJSON string
		if err := rows.Scan(
			&e.ID, &e.TenantID, &e.LogName, &e.Event, &e.Description,
			&e.SubjectType, &e.SubjectID, &e.CauserID, &causerType,
			&propsJSON, &oldJSON, &newJSON, &e.CreatedAt,
		); err != nil {
			return nil, err
		}
		e.CauserType = identity.ActorType(causerType)
		e.Properties = unmarshalJSONMap(propsJSON)
		e.Old = unmarshalJSONMap(oldJSON)
		e.New = unmarshalJSONMap(newJSON)
		out = append(out, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if out == nil {
		return []Entry{}, nil
	}
	return out, nil
}

func marshalJSONMap(m map[string]any) (string, error) {
	if len(m) == 0 {
		return "{}", nil
	}
	b, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func unmarshalJSONMap(raw string) map[string]any {
	if raw == "" || raw == "null" || raw == "{}" {
		return nil
	}
	var m map[string]any
	if err := json.Unmarshal([]byte(raw), &m); err != nil || len(m) == 0 {
		return nil
	}
	return m
}
