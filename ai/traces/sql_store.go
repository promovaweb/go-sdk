package traces

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

// SQLStoreOption configura o comportamento de SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders habilita placeholders numerados ($1, $2, ...)
// compativeis com PostgreSQL. O padrao usa placeholders "?".
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implementa Store sobre *sql.DB sem CGO.
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore cria um SQLStore sobre o *sql.DB informado.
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

func (s *SQLStore) ph(index int) string {
	if s.postgres {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

func (s *SQLStore) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var sb strings.Builder
	sb.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			fmt.Fprintf(&sb, "$%d", idx)
			idx++
			continue
		}
		sb.WriteByte(query[i])
	}
	return sb.String()
}

// SaveTrace insere um TraceRecord na tabela ai_traces.
func (s *SQLStore) SaveTrace(ctx context.Context, rec TraceRecord) error {
	if rec.TenantID == "" || rec.ID == "" {
		return ErrInvalidInput
	}
	metaJSON := "{}"
	if len(rec.Metadata) > 0 {
		b, err := json.Marshal(rec.Metadata)
		if err != nil {
			return fmt.Errorf("traces: marshal metadata: %w", err)
		}
		metaJSON = string(b)
	}
	const q = `INSERT INTO ai_traces (
		id, tenant_id, actor_id, agent_id, session_id, provider, model, status,
		input_tokens, output_tokens, cached_input_tokens, total_tokens,
		cost_micro_cents, ttft_ns, latency_ns, tool_calls,
		prompt_preview, response_preview, error_message, metadata_json, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, s.rebind(q),
		rec.ID, rec.TenantID, rec.ActorID, rec.AgentID, rec.SessionID,
		rec.Provider, rec.Model, string(rec.Status),
		rec.InputTokens, rec.OutputTokens, rec.CachedInputTokens, rec.TotalTokens,
		rec.CostMicroCents, int64(rec.TTFT), int64(rec.Latency), rec.ToolCalls,
		rec.PromptPreview, rec.ResponsePreview, rec.ErrorMessage, metaJSON, rec.CreatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("traces: insert trace: %w", err)
	}
	return nil
}

// GetTrace busca um TraceRecord por ID e TenantID na tabela ai_traces.
func (s *SQLStore) GetTrace(ctx context.Context, tenantID, id string) (TraceRecord, error) {
	if tenantID == "" || id == "" {
		return TraceRecord{}, ErrInvalidInput
	}
	const q = `SELECT
		id, tenant_id, actor_id, agent_id, session_id, provider, model, status,
		input_tokens, output_tokens, cached_input_tokens, total_tokens,
		cost_micro_cents, ttft_ns, latency_ns, tool_calls,
		prompt_preview, response_preview, error_message, metadata_json, created_at
	FROM ai_traces WHERE tenant_id = ? AND id = ?`

	row := s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id)
	rec, err := scanTraceRow(row)
	if errors.Is(err, sql.ErrNoRows) {
		return TraceRecord{}, ErrNotFound
	}
	if err != nil {
		return TraceRecord{}, fmt.Errorf("traces: get trace: %w", err)
	}
	return rec, nil
}

// ListTraces lista registros de ai_traces filtrados pelo tenant.
func (s *SQLStore) ListTraces(ctx context.Context, tenantID string, filter TraceFilter) ([]TraceRecord, error) {
	if tenantID == "" {
		return nil, ErrInvalidInput
	}
	var conds []string
	var args []any
	addCond := func(expr string, val any) {
		args = append(args, val)
		conds = append(conds, strings.ReplaceAll(expr, "?", s.ph(len(args))))
	}
	addCond("tenant_id = ?", tenantID)
	if filter.ActorID != "" {
		addCond("actor_id = ?", filter.ActorID)
	}
	if filter.AgentID != "" {
		addCond("agent_id = ?", filter.AgentID)
	}
	if filter.SessionID != "" {
		addCond("session_id = ?", filter.SessionID)
	}
	if filter.Provider != "" {
		addCond("provider = ?", filter.Provider)
	}
	if filter.Model != "" {
		addCond("model = ?", filter.Model)
	}
	if filter.Status != "" {
		addCond("status = ?", string(filter.Status))
	}
	if !filter.Since.IsZero() {
		addCond("created_at >= ?", filter.Since.UTC())
	}
	if !filter.Until.IsZero() {
		addCond("created_at <= ?", filter.Until.UTC())
	}

	var sb strings.Builder
	sb.WriteString(`SELECT
		id, tenant_id, actor_id, agent_id, session_id, provider, model, status,
		input_tokens, output_tokens, cached_input_tokens, total_tokens,
		cost_micro_cents, ttft_ns, latency_ns, tool_calls,
		prompt_preview, response_preview, error_message, metadata_json, created_at
	FROM ai_traces WHERE `)
	sb.WriteString(strings.Join(conds, " AND "))
	sb.WriteString(" ORDER BY created_at DESC, id DESC")
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		sb.WriteString(" LIMIT ")
		sb.WriteString(s.ph(len(args)))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		sb.WriteString(" OFFSET ")
		sb.WriteString(s.ph(len(args)))
	}

	rows, err := s.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("traces: list traces: %w", err)
	}
	defer rows.Close()

	var out []TraceRecord
	for rows.Next() {
		rec, err := scanTraceRow(rows)
		if err != nil {
			return nil, fmt.Errorf("traces: scan trace: %w", err)
		}
		out = append(out, rec)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("traces: list traces rows: %w", err)
	}
	return out, nil
}

// SaveToolCall insere um ToolCallLog na tabela ai_tool_call_logs.
func (s *SQLStore) SaveToolCall(ctx context.Context, log ToolCallLog) error {
	if log.TenantID == "" || log.ID == "" {
		return ErrInvalidInput
	}
	const q = `INSERT INTO ai_tool_call_logs (
		id, tenant_id, trace_id, actor_id, agent_id, connector, tool_name,
		status, duration_ns, request_redacted, response_preview, error_message, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	_, err := s.db.ExecContext(ctx, s.rebind(q),
		log.ID, log.TenantID, log.TraceID, log.ActorID, log.AgentID,
		log.Connector, log.ToolName, string(log.Status), int64(log.Duration),
		log.RequestRedacted, log.ResponsePreview, log.ErrorMessage, log.CreatedAt.UTC(),
	)
	if err != nil {
		return fmt.Errorf("traces: insert tool call: %w", err)
	}
	return nil
}

// ListToolCalls lista registros de ai_tool_call_logs filtrados pelo tenant.
func (s *SQLStore) ListToolCalls(ctx context.Context, tenantID string, filter ToolCallFilter) ([]ToolCallLog, error) {
	if tenantID == "" {
		return nil, ErrInvalidInput
	}
	var conds []string
	var args []any
	addCond := func(expr string, val any) {
		args = append(args, val)
		conds = append(conds, strings.ReplaceAll(expr, "?", s.ph(len(args))))
	}
	addCond("tenant_id = ?", tenantID)
	if filter.TraceID != "" {
		addCond("trace_id = ?", filter.TraceID)
	}
	if filter.ActorID != "" {
		addCond("actor_id = ?", filter.ActorID)
	}
	if filter.AgentID != "" {
		addCond("agent_id = ?", filter.AgentID)
	}
	if filter.Connector != "" {
		addCond("connector = ?", filter.Connector)
	}
	if filter.ToolName != "" {
		addCond("tool_name = ?", filter.ToolName)
	}
	if filter.Status != "" {
		addCond("status = ?", string(filter.Status))
	}
	if !filter.Since.IsZero() {
		addCond("created_at >= ?", filter.Since.UTC())
	}
	if !filter.Until.IsZero() {
		addCond("created_at <= ?", filter.Until.UTC())
	}

	var sb strings.Builder
	sb.WriteString(`SELECT
		id, tenant_id, trace_id, actor_id, agent_id, connector, tool_name,
		status, duration_ns, request_redacted, response_preview, error_message, created_at
	FROM ai_tool_call_logs WHERE `)
	sb.WriteString(strings.Join(conds, " AND "))
	sb.WriteString(" ORDER BY created_at DESC, id DESC")
	if filter.Limit > 0 {
		args = append(args, filter.Limit)
		sb.WriteString(" LIMIT ")
		sb.WriteString(s.ph(len(args)))
	}
	if filter.Offset > 0 {
		args = append(args, filter.Offset)
		sb.WriteString(" OFFSET ")
		sb.WriteString(s.ph(len(args)))
	}

	rows, err := s.db.QueryContext(ctx, sb.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("traces: list tool calls: %w", err)
	}
	defer rows.Close()

	var out []ToolCallLog
	for rows.Next() {
		item, err := scanToolCallRow(rows)
		if err != nil {
			return nil, fmt.Errorf("traces: scan tool call: %w", err)
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("traces: list tool calls rows: %w", err)
	}
	return out, nil
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTraceRow(row rowScanner) (TraceRecord, error) {
	var rec TraceRecord
	var status, metaJSON string
	var ttftNs, latencyNs int64
	var createdAt time.Time
	err := row.Scan(
		&rec.ID, &rec.TenantID, &rec.ActorID, &rec.AgentID, &rec.SessionID,
		&rec.Provider, &rec.Model, &status,
		&rec.InputTokens, &rec.OutputTokens, &rec.CachedInputTokens, &rec.TotalTokens,
		&rec.CostMicroCents, &ttftNs, &latencyNs, &rec.ToolCalls,
		&rec.PromptPreview, &rec.ResponsePreview, &rec.ErrorMessage, &metaJSON, &createdAt,
	)
	if err != nil {
		return TraceRecord{}, err
	}
	rec.Status = TraceStatus(status)
	rec.TTFT = time.Duration(ttftNs)
	rec.Latency = time.Duration(latencyNs)
	rec.CreatedAt = createdAt
	if metaJSON != "" && metaJSON != "{}" {
		var meta map[string]string
		if err := json.Unmarshal([]byte(metaJSON), &meta); err == nil {
			rec.Metadata = meta
		}
	}
	return rec, nil
}

func scanToolCallRow(row rowScanner) (ToolCallLog, error) {
	var log ToolCallLog
	var status string
	var durationNs int64
	var createdAt time.Time
	err := row.Scan(
		&log.ID, &log.TenantID, &log.TraceID, &log.ActorID, &log.AgentID,
		&log.Connector, &log.ToolName, &status, &durationNs,
		&log.RequestRedacted, &log.ResponsePreview, &log.ErrorMessage, &createdAt,
	)
	if err != nil {
		return ToolCallLog{}, err
	}
	log.Status = TraceStatus(status)
	log.Duration = time.Duration(durationNs)
	log.CreatedAt = createdAt
	return log, nil
}
