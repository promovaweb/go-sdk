package tickets

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// SQLOption configures a SQLStore.
type SQLOption func(*SQLStore)

// WithPostgresPlaceholders rewrites '?' placeholders to '$1, $2, ...' for PostgreSQL.
func WithPostgresPlaceholders(enabled bool) SQLOption {
	return func(s *SQLStore) {
		s.postgres = enabled
	}
}

// SQLStore persists tickets and messages in any SQL database accessible via *sql.DB
// (PostgreSQL, SQLite, etc.) with zero CGO dependencies.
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
		} else {
			b.WriteByte(query[i])
		}
	}
	return b.String()
}

// NextNumber atomically increments and returns the next sequential ticket number
// for tenantID (e.g., TKT-00001).
func (s *SQLStore) NextNumber(ctx context.Context, tenantID string) (string, error) {
	var next int
	err := s.db.QueryRowContext(
		ctx,
		s.rebind(`INSERT INTO tickets_sequences (tenant_id, last_number) VALUES (?, 1)
ON CONFLICT (tenant_id) DO UPDATE SET last_number = tickets_sequences.last_number + 1
RETURNING last_number`),
		tenantID,
	).Scan(&next)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("TKT-%05d", next), nil
}

// CreateTicket inserts a new ticket row.
func (s *SQLStore) CreateTicket(ctx context.Context, t Ticket) error {
	tagsJSON, err := json.Marshal(t.Tags)
	if err != nil {
		return err
	}
	attJSON, err := json.Marshal(t.Attachments)
	if err != nil {
		return err
	}
	metaJSON, err := json.Marshal(t.InternalMetadata)
	if err != nil {
		return err
	}

	_, err = s.db.ExecContext(ctx, s.rebind(`INSERT INTO tickets (
		id, tenant_id, number, subject, description, category, queue,
		priority, status, requester_id, account_id, assignee_id, assignee_kind,
		tags_json, attachments_json, internal_meta_json,
		first_response_due_at, resolution_due_at, first_responded_at, resolved_at,
		sla_paused_at, sla_paused_ns, sla_warning_threshold, sla_state,
		escalated, interaction_count, reopen_count, csat_rating, csat_comment,
		created_at, updated_at
	) VALUES (
		?, ?, ?, ?, ?, ?, ?,
		?, ?, ?, ?, ?, ?,
		?, ?, ?,
		?, ?, ?, ?,
		?, ?, ?, ?,
		?, ?, ?, ?, ?,
		?, ?
	)`),
		t.ID, t.TenantID, t.Number, t.Subject, t.Description, t.Category, t.Queue,
		string(t.Priority), string(t.Status), t.RequesterID, t.AccountID, t.AssigneeID, string(t.AssigneeKind),
		string(tagsJSON), string(attJSON), string(metaJSON),
		toNullTime(t.FirstResponseDueAt), toNullTime(t.ResolutionDueAt), toNullTime(t.FirstRespondedAt), toNullTime(t.ResolvedAt),
		toNullTime(t.SLAPausedAt), int64(t.SLAPausedDuration), t.SLAWarningThreshold, string(t.SLAState),
		t.Escalated, t.InteractionCount, t.ReopenCount, t.CSATRating, t.CSATComment,
		t.CreatedAt.UTC(), t.UpdatedAt.UTC(),
	)
	return err
}

// GetTicket loads a single ticket by tenantID and id.
func (s *SQLStore) GetTicket(ctx context.Context, tenantID, id string) (Ticket, error) {
	row := s.db.QueryRowContext(ctx, s.rebind(`SELECT
		id, tenant_id, number, subject, description, category, queue,
		priority, status, requester_id, account_id, assignee_id, assignee_kind,
		tags_json, attachments_json, internal_meta_json,
		first_response_due_at, resolution_due_at, first_responded_at, resolved_at,
		sla_paused_at, sla_paused_ns, sla_warning_threshold, sla_state,
		escalated, interaction_count, reopen_count, csat_rating, csat_comment,
		created_at, updated_at
	FROM tickets WHERE tenant_id = ? AND id = ?`), tenantID, id)

	t, err := scanTicket(row)
	if errors.Is(err, sql.ErrNoRows) {
		return Ticket{}, ErrNotFound
	}
	return t, err
}

// UpdateTicket updates an existing ticket row.
func (s *SQLStore) UpdateTicket(ctx context.Context, t Ticket) error {
	tagsJSON, err := json.Marshal(t.Tags)
	if err != nil {
		return err
	}
	attJSON, err := json.Marshal(t.Attachments)
	if err != nil {
		return err
	}
	metaJSON, err := json.Marshal(t.InternalMetadata)
	if err != nil {
		return err
	}

	res, err := s.db.ExecContext(ctx, s.rebind(`UPDATE tickets SET
		subject = ?, description = ?, category = ?, queue = ?,
		priority = ?, status = ?, requester_id = ?, account_id = ?,
		assignee_id = ?, assignee_kind = ?,
		tags_json = ?, attachments_json = ?, internal_meta_json = ?,
		first_response_due_at = ?, resolution_due_at = ?, first_responded_at = ?, resolved_at = ?,
		sla_paused_at = ?, sla_paused_ns = ?, sla_warning_threshold = ?, sla_state = ?,
		escalated = ?, interaction_count = ?, reopen_count = ?, csat_rating = ?, csat_comment = ?,
		updated_at = ?
	WHERE tenant_id = ? AND id = ?`),
		t.Subject, t.Description, t.Category, t.Queue,
		string(t.Priority), string(t.Status), t.RequesterID, t.AccountID,
		t.AssigneeID, string(t.AssigneeKind),
		string(tagsJSON), string(attJSON), string(metaJSON),
		toNullTime(t.FirstResponseDueAt), toNullTime(t.ResolutionDueAt), toNullTime(t.FirstRespondedAt), toNullTime(t.ResolvedAt),
		toNullTime(t.SLAPausedAt), int64(t.SLAPausedDuration), t.SLAWarningThreshold, string(t.SLAState),
		t.Escalated, t.InteractionCount, t.ReopenCount, t.CSATRating, t.CSATComment,
		t.UpdatedAt.UTC(),
		t.TenantID, t.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListTickets queries tickets scoped to tenantID applying filter.
func (s *SQLStore) ListTickets(ctx context.Context, tenantID string, filter Filter) ([]Ticket, error) {
	where := []string{"tenant_id = ?"}
	args := []any{tenantID}

	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, string(filter.Status))
	}
	if filter.Priority != "" {
		where = append(where, "priority = ?")
		args = append(args, string(filter.Priority))
	}
	if filter.AssigneeID != "" {
		where = append(where, "assignee_id = ?")
		args = append(args, filter.AssigneeID)
	}
	if filter.SLAState != "" {
		where = append(where, "sla_state = ?")
		args = append(args, string(filter.SLAState))
	}
	if filter.RequesterID != "" {
		where = append(where, "requester_id = ?")
		args = append(args, filter.RequesterID)
	}
	if filter.AccountID != "" {
		where = append(where, "account_id = ?")
		args = append(args, filter.AccountID)
	}
	if filter.Queue != "" {
		where = append(where, "queue = ?")
		args = append(args, filter.Queue)
	}
	if filter.Category != "" {
		where = append(where, "category = ?")
		args = append(args, filter.Category)
	}

	query := `SELECT
		id, tenant_id, number, subject, description, category, queue,
		priority, status, requester_id, account_id, assignee_id, assignee_kind,
		tags_json, attachments_json, internal_meta_json,
		first_response_due_at, resolution_due_at, first_responded_at, resolved_at,
		sla_paused_at, sla_paused_ns, sla_warning_threshold, sla_state,
		escalated, interaction_count, reopen_count, csat_rating, csat_comment,
		created_at, updated_at
	FROM tickets WHERE ` + strings.Join(where, " AND ") + ` ORDER BY created_at ASC, number ASC`

	rows, err := s.db.QueryContext(ctx, s.rebind(query), args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Ticket
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			return nil, err
		}
		if filter.Tag != "" && !slices.Contains(t.Tags, filter.Tag) {
			continue
		}
		out = append(out, t)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return nil, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(out) {
		out = out[:filter.Limit]
	}
	return out, nil
}

// AddMessage inserts a ticket message row.
func (s *SQLStore) AddMessage(ctx context.Context, msg TicketMessage) error {
	attJSON, err := json.Marshal(msg.Attachments)
	if err != nil {
		return err
	}
	_, err = s.db.ExecContext(ctx, s.rebind(`INSERT INTO ticket_messages (
		id, ticket_id, tenant_id, body, internal_note,
		attachments_json, author_id, author_kind, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`),
		msg.ID, msg.TicketID, msg.TenantID, msg.Body, msg.InternalNote,
		string(attJSON), msg.AuthorID, string(msg.AuthorKind), msg.CreatedAt.UTC(),
	)
	return err
}

// ListMessages returns all messages for a ticket ordered by created_at ascending.
func (s *SQLStore) ListMessages(ctx context.Context, tenantID, ticketID string) ([]TicketMessage, error) {
	rows, err := s.db.QueryContext(ctx, s.rebind(`SELECT
		id, ticket_id, tenant_id, body, internal_note,
		attachments_json, author_id, author_kind, created_at
	FROM ticket_messages
	WHERE tenant_id = ? AND ticket_id = ?
	ORDER BY created_at ASC, id ASC`), tenantID, ticketID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TicketMessage
	for rows.Next() {
		var (
			m          TicketMessage
			attJSON    string
			authorKind string
		)
		if err := rows.Scan(
			&m.ID, &m.TicketID, &m.TenantID, &m.Body, &m.InternalNote,
			&attJSON, &m.AuthorID, &authorKind, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		m.AuthorKind = AssigneeKind(authorKind)
		if attJSON != "" && attJSON != "null" {
			_ = json.Unmarshal([]byte(attJSON), &m.Attachments)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

type ticketScanner interface {
	Scan(dest ...any) error
}

func scanTicket(sc ticketScanner) (Ticket, error) {
	var (
		t              Ticket
		priority       string
		status         string
		assigneeKind   string
		tagsJSON       string
		attJSON        string
		metaJSON       string
		firstDue       sql.NullTime
		resDue         sql.NullTime
		firstResp      sql.NullTime
		resolvedAt     sql.NullTime
		slaPausedAt    sql.NullTime
		slaPausedNS    int64
		slaState       string
	)
	if err := sc.Scan(
		&t.ID, &t.TenantID, &t.Number, &t.Subject, &t.Description, &t.Category, &t.Queue,
		&priority, &status, &t.RequesterID, &t.AccountID, &t.AssigneeID, &assigneeKind,
		&tagsJSON, &attJSON, &metaJSON,
		&firstDue, &resDue, &firstResp, &resolvedAt,
		&slaPausedAt, &slaPausedNS, &t.SLAWarningThreshold, &slaState,
		&t.Escalated, &t.InteractionCount, &t.ReopenCount, &t.CSATRating, &t.CSATComment,
		&t.CreatedAt, &t.UpdatedAt,
	); err != nil {
		return Ticket{}, err
	}
	t.Priority = Priority(priority)
	t.Status = Status(status)
	t.AssigneeKind = AssigneeKind(assigneeKind)
	t.SLAState = SLAState(slaState)
	t.SLAPausedDuration = time.Duration(slaPausedNS)
	t.FirstResponseDueAt = fromNullTime(firstDue)
	t.ResolutionDueAt = fromNullTime(resDue)
	t.FirstRespondedAt = fromNullTime(firstResp)
	t.ResolvedAt = fromNullTime(resolvedAt)
	t.SLAPausedAt = fromNullTime(slaPausedAt)
	if tagsJSON != "" && tagsJSON != "null" {
		_ = json.Unmarshal([]byte(tagsJSON), &t.Tags)
	}
	if attJSON != "" && attJSON != "null" {
		_ = json.Unmarshal([]byte(attJSON), &t.Attachments)
	}
	if metaJSON != "" && metaJSON != "null" {
		_ = json.Unmarshal([]byte(metaJSON), &t.InternalMetadata)
	}
	return t, nil
}

func toNullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

func fromNullTime(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	tm := nt.Time.UTC()
	return &tm
}
