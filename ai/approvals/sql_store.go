package approvals

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// SQLOption configures a SQLStore.
type SQLOption func(*sqlStoreConfig)

type sqlStoreConfig struct {
	postgres bool
}

// WithPostgresPlaceholders configures SQLStore to rewrite '?' placeholders
// to PostgreSQL '$1', '$2', ... style.
func WithPostgresPlaceholders() SQLOption {
	return func(c *sqlStoreConfig) {
		c.postgres = true
	}
}

// SQLStore is a zero-CGO *sql.DB implementation of Store compatible with
// SQLite/libSQL/Turso ('?') and PostgreSQL ('$1').
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore constructs a SQLStore over db. Returns ErrNilDB if db is nil.
func NewSQLStore(db *sql.DB, opts ...SQLOption) (*SQLStore, error) {
	if db == nil {
		return nil, ErrNilDB
	}
	var cfg sqlStoreConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &SQLStore{db: db, postgres: cfg.postgres}, nil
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
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(idx))
			idx++
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}

func (s *SQLStore) UpsertPolicy(ctx context.Context, p ToolPolicy) (ToolPolicy, error) {
	updateQuery := s.rebind(`
		UPDATE ai_approval_policies
		SET decision = ?, expires_after = ?, description = ?, updated_at = ?
		WHERE tenant_id = ? AND agent_id = ? AND tool_pattern = ?
	`)
	res, err := s.db.ExecContext(ctx, updateQuery,
		string(p.Decision),
		int64(p.ExpiresAfter),
		p.Description,
		p.UpdatedAt.UTC(),
		p.TenantID,
		p.AgentID,
		p.ToolPattern,
	)
	if err != nil {
		return ToolPolicy{}, err
	}
	if n, err := res.RowsAffected(); err == nil && n > 0 {
		return p, nil
	}

	insertQuery := s.rebind(`
		INSERT INTO ai_approval_policies
			(id, tenant_id, agent_id, tool_pattern, decision, expires_after, description, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err = s.db.ExecContext(ctx, insertQuery,
		p.ID,
		p.TenantID,
		p.AgentID,
		p.ToolPattern,
		string(p.Decision),
		int64(p.ExpiresAfter),
		p.Description,
		p.CreatedAt.UTC(),
		p.UpdatedAt.UTC(),
	)
	if err != nil {
		return ToolPolicy{}, err
	}
	return p, nil
}

func (s *SQLStore) ListPolicies(ctx context.Context, tenantID, agentID string) ([]ToolPolicy, error) {
	var (
		query string
		args  []any
	)
	if agentID != "" {
		query = s.rebind(`
			SELECT id, tenant_id, agent_id, tool_pattern, decision, expires_after, description, created_at, updated_at
			FROM ai_approval_policies
			WHERE tenant_id = ? AND (agent_id = '' OR agent_id = ?)
			ORDER BY agent_id DESC, LENGTH(tool_pattern) DESC, tool_pattern ASC
		`)
		args = []any{tenantID, agentID}
	} else {
		query = s.rebind(`
			SELECT id, tenant_id, agent_id, tool_pattern, decision, expires_after, description, created_at, updated_at
			FROM ai_approval_policies
			WHERE tenant_id = ?
			ORDER BY agent_id DESC, LENGTH(tool_pattern) DESC, tool_pattern ASC
		`)
		args = []any{tenantID}
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]ToolPolicy, 0)
	for rows.Next() {
		var (
			p        ToolPolicy
			decision string
			expNanos int64
		)
		if err := rows.Scan(
			&p.ID, &p.TenantID, &p.AgentID, &p.ToolPattern,
			&decision, &expNanos, &p.Description, &p.CreatedAt, &p.UpdatedAt,
		); err != nil {
			return nil, err
		}
		p.Decision = PolicyDecision(decision)
		p.ExpiresAfter = time.Duration(expNanos)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error) {
	var expiresAt any
	if r.ExpiresAt != nil {
		expiresAt = r.ExpiresAt.UTC()
	}
	query := s.rebind(`
		INSERT INTO ai_approval_requests
			(id, tenant_id, agent_id, session_id, tool_name, server_name, summary,
			 arguments, edited_arguments, status, requested_by, decided_by, decision_note,
			 execution_result, execution_error, expires_at, created_at, decided_at, executed_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	_, err := s.db.ExecContext(ctx, query,
		r.ID, r.TenantID, r.AgentID, r.SessionID, r.ToolName, r.ServerName, r.Summary,
		string(r.Arguments), string(r.EditedArguments), string(r.Status),
		r.RequestedBy, r.DecidedBy, r.DecisionNote,
		string(r.ExecutionResult), r.ExecutionError,
		expiresAt, r.CreatedAt.UTC(), nullableTime(r.DecidedAt), nullableTime(r.ExecutedAt),
	)
	if err != nil {
		return ApprovalRequest{}, err
	}
	return cloneRequest(r), nil
}

func (s *SQLStore) GetRequest(ctx context.Context, tenantID, id string) (ApprovalRequest, error) {
	query := s.rebind(`
		SELECT id, tenant_id, agent_id, session_id, tool_name, server_name, summary,
		       arguments, edited_arguments, status, requested_by, decided_by, decision_note,
		       execution_result, execution_error, expires_at, created_at, decided_at, executed_at
		FROM ai_approval_requests
		WHERE tenant_id = ? AND id = ?
	`)
	row := s.db.QueryRowContext(ctx, query, tenantID, id)
	r, err := scanRequest(row)
	if errors.Is(err, sql.ErrNoRows) {
		return ApprovalRequest{}, ErrNotFound
	}
	if err != nil {
		return ApprovalRequest{}, err
	}
	return r, nil
}

func (s *SQLStore) UpdateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error) {
	query := s.rebind(`
		UPDATE ai_approval_requests
		SET edited_arguments = ?, status = ?, decided_by = ?, decision_note = ?,
		    execution_result = ?, execution_error = ?, decided_at = ?, executed_at = ?
		WHERE tenant_id = ? AND id = ?
	`)
	res, err := s.db.ExecContext(ctx, query,
		string(r.EditedArguments), string(r.Status), r.DecidedBy, r.DecisionNote,
		string(r.ExecutionResult), r.ExecutionError,
		nullableTime(r.DecidedAt), nullableTime(r.ExecutedAt),
		r.TenantID, r.ID,
	)
	if err != nil {
		return ApprovalRequest{}, err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ApprovalRequest{}, ErrNotFound
	}
	return cloneRequest(r), nil
}

func (s *SQLStore) ListRequests(ctx context.Context, tenantID string, filter ListFilter) ([]ApprovalRequest, error) {
	var (
		b    strings.Builder
		args []any
	)
	b.WriteString(`
		SELECT id, tenant_id, agent_id, session_id, tool_name, server_name, summary,
		       arguments, edited_arguments, status, requested_by, decided_by, decision_note,
		       execution_result, execution_error, expires_at, created_at, decided_at, executed_at
		FROM ai_approval_requests
		WHERE tenant_id = ?`)
	args = append(args, tenantID)

	if filter.AgentID != "" {
		b.WriteString(" AND agent_id = ?")
		args = append(args, filter.AgentID)
	}
	if filter.SessionID != "" {
		b.WriteString(" AND session_id = ?")
		args = append(args, filter.SessionID)
	}
	if filter.ToolName != "" {
		b.WriteString(" AND tool_name = ?")
		args = append(args, filter.ToolName)
	}
	if filter.Status != "" {
		b.WriteString(" AND status = ?")
		args = append(args, string(filter.Status))
	}
	b.WriteString(" ORDER BY created_at DESC, id ASC")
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

	out := make([]ApprovalRequest, 0)
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) ExpireOverdue(ctx context.Context, tenantID string, now time.Time) ([]ApprovalRequest, error) {
	selectQuery := s.rebind(`
		SELECT id, tenant_id, agent_id, session_id, tool_name, server_name, summary,
		       arguments, edited_arguments, status, requested_by, decided_by, decision_note,
		       execution_result, execution_error, expires_at, created_at, decided_at, executed_at
		FROM ai_approval_requests
		WHERE tenant_id = ? AND status = ? AND expires_at IS NOT NULL AND expires_at <= ?
		ORDER BY id ASC
	`)
	rows, err := s.db.QueryContext(ctx, selectQuery, tenantID, string(StatusPending), now.UTC())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	overdue := make([]ApprovalRequest, 0)
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		overdue = append(overdue, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	updateQuery := s.rebind(`
		UPDATE ai_approval_requests
		SET status = ?, decided_at = ?
		WHERE tenant_id = ? AND id = ? AND status = ?
	`)
	expired := make([]ApprovalRequest, 0, len(overdue))
	for _, r := range overdue {
		res, err := s.db.ExecContext(ctx, updateQuery, string(StatusExpired), now.UTC(), tenantID, r.ID, string(StatusPending))
		if err != nil {
			return nil, err
		}
		if n, err := res.RowsAffected(); err == nil && n > 0 {
			r.Status = StatusExpired
			decidedAt := now.UTC()
			r.DecidedAt = &decidedAt
			expired = append(expired, r)
		}
	}
	return expired, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanRequest(sc rowScanner) (ApprovalRequest, error) {
	var (
		r          ApprovalRequest
		argsStr    string
		editedStr  string
		statusStr  string
		resultStr  string
		expiresAt  sql.NullTime
		decidedAt  sql.NullTime
		executedAt sql.NullTime
	)
	if err := sc.Scan(
		&r.ID, &r.TenantID, &r.AgentID, &r.SessionID, &r.ToolName, &r.ServerName, &r.Summary,
		&argsStr, &editedStr, &statusStr, &r.RequestedBy, &r.DecidedBy, &r.DecisionNote,
		&resultStr, &r.ExecutionError, &expiresAt, &r.CreatedAt, &decidedAt, &executedAt,
	); err != nil {
		return ApprovalRequest{}, err
	}
	r.Status = ApprovalStatus(statusStr)
	if argsStr != "" {
		r.Arguments = json.RawMessage(argsStr)
	}
	if editedStr != "" {
		r.EditedArguments = json.RawMessage(editedStr)
	}
	if resultStr != "" {
		r.ExecutionResult = json.RawMessage(resultStr)
	}
	if expiresAt.Valid {
		t := expiresAt.Time
		r.ExpiresAt = &t
	}
	if decidedAt.Valid {
		t := decidedAt.Time
		r.DecidedAt = &t
	}
	if executedAt.Valid {
		t := executedAt.Time
		r.ExecutedAt = &t
	}
	return r, nil
}

func nullableTime(t *time.Time) any {
	if t == nil {
		return nil
	}
	return t.UTC()
}
