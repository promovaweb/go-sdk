package agents

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/ai"
)

// SQLStoreOption configura o comportamento do SQLSessionStore.
type SQLStoreOption func(*SQLSessionStore)

// WithPostgresPlaceholders habilita placeholders posicionais ($1, $2, ...)
// para PostgreSQL. Por padrao o SQLSessionStore usa placeholders '?'.
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLSessionStore) {
		s.postgresPlaceholders = true
	}
}

// WithSQLClock sobrescreve o relogio usado pelo SQLSessionStore para timestamps.
func WithSQLClock(clock func() time.Time) SQLStoreOption {
	return func(s *SQLSessionStore) {
		if clock != nil {
			s.clock = clock
		}
	}
}

// SQLSessionStore implementa SessionStore sobre *sql.DB (database/sql puro,
// zero CGO) com isolamento estrito por TenantID e suporte a placeholders
// '?' (SQLite/MySQL/D1) ou '$1' (PostgreSQL).
type SQLSessionStore struct {
	db                   *sql.DB
	postgresPlaceholders bool
	clock                func() time.Time
	seqCounter           atomic.Int64
}

// NewSQLSessionStore cria um SQLSessionStore sobre a conexao *sql.DB informada.
func NewSQLSessionStore(db *sql.DB, opts ...SQLStoreOption) *SQLSessionStore {
	s := &SQLSessionStore{
		db:    db,
		clock: func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func (s *SQLSessionStore) ph(index int) string {
	if s.postgresPlaceholders {
		return fmt.Sprintf("$%d", index)
	}
	return "?"
}

// Append persiste mensagens no historico da sessao isolada por tenantID e sessionID.
func (s *SQLSessionStore) Append(ctx context.Context, tenantID, sessionID string, msgs ...ai.Message) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.db == nil {
		return errors.New("agents: sql db is nil")
	}
	if tenantID == "" || sessionID == "" {
		return errors.New("agents: tenantID and sessionID are required")
	}
	if len(msgs) == 0 {
		return nil
	}

	now := s.clock().UTC().Format(time.RFC3339Nano)

	// Garante registro da sessao (best-effort upsert compativel com todos os bancos).
	updateSessQuery := fmt.Sprintf(
		"UPDATE agent_sessions SET updated_at = %s WHERE tenant_id = %s AND session_id = %s",
		s.ph(1), s.ph(2), s.ph(3),
	)
	res, err := s.db.ExecContext(ctx, updateSessQuery, now, tenantID, sessionID)
	if err != nil {
		return fmt.Errorf("agents: sql update session: %w", err)
	}
	var affected int64
	if res != nil {
		affected, _ = res.RowsAffected()
	}
	if affected == 0 {
		insertSessQuery := fmt.Sprintf(
			"INSERT INTO agent_sessions (tenant_id, session_id, agent_id, created_at, updated_at) VALUES (%s, %s, %s, %s, %s)",
			s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5),
		)
		if _, err := s.db.ExecContext(ctx, insertSessQuery, tenantID, sessionID, "", now, now); err != nil {
			return fmt.Errorf("agents: sql insert session: %w", err)
		}
	}

	// Descobre o proximo seq atual para a sessao.
	var maxSeq sql.NullInt64
	maxSeqQuery := fmt.Sprintf(
		"SELECT COALESCE(MAX(seq), 0) FROM agent_messages WHERE tenant_id = %s AND session_id = %s",
		s.ph(1), s.ph(2),
	)
	if err := s.db.QueryRowContext(ctx, maxSeqQuery, tenantID, sessionID).Scan(&maxSeq); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return fmt.Errorf("agents: sql max seq: %w", err)
	}
	nextSeq := maxSeq.Int64

	insertMsgQuery := fmt.Sprintf(
		"INSERT INTO agent_messages (id, tenant_id, session_id, seq, role, content, parts_json, tool_call_id, tool_calls_json, created_at) VALUES (%s, %s, %s, %s, %s, %s, %s, %s, %s, %s)",
		s.ph(1), s.ph(2), s.ph(3), s.ph(4), s.ph(5), s.ph(6), s.ph(7), s.ph(8), s.ph(9), s.ph(10),
	)

	for _, msg := range msgs {
		nextSeq++
		partsJSON := "[]"
		if len(msg.Parts) > 0 {
			b, err := json.Marshal(msg.Parts)
			if err != nil {
				return fmt.Errorf("agents: marshal message parts: %w", err)
			}
			partsJSON = string(b)
		}
		toolCallsJSON := "[]"
		if len(msg.ToolCalls) > 0 {
			b, err := json.Marshal(msg.ToolCalls)
			if err != nil {
				return fmt.Errorf("agents: marshal message tool_calls: %w", err)
			}
			toolCallsJSON = string(b)
		}

		msgID := fmt.Sprintf("msg-%d-%d", nextSeq, s.seqCounter.Add(1))
		if _, err := s.db.ExecContext(
			ctx,
			insertMsgQuery,
			msgID,
			tenantID,
			sessionID,
			nextSeq,
			string(msg.Role),
			msg.Content,
			partsJSON,
			msg.ToolCallID,
			toolCallsJSON,
			now,
		); err != nil {
			return fmt.Errorf("agents: sql insert message: %w", err)
		}
	}

	return nil
}

// History retorna as mensagens da sessao em ordem cronologica, isoladas por tenantID.
func (s *SQLSessionStore) History(ctx context.Context, tenantID, sessionID string) ([]ai.Message, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.db == nil {
		return nil, errors.New("agents: sql db is nil")
	}
	if tenantID == "" || sessionID == "" {
		return nil, nil
	}

	query := fmt.Sprintf(
		"SELECT role, content, parts_json, tool_call_id, tool_calls_json FROM agent_messages WHERE tenant_id = %s AND session_id = %s ORDER BY seq ASC",
		s.ph(1), s.ph(2),
	)

	rows, err := s.db.QueryContext(ctx, query, tenantID, sessionID)
	if err != nil {
		return nil, fmt.Errorf("agents: sql query history: %w", err)
	}
	defer rows.Close()

	var out []ai.Message
	for rows.Next() {
		var (
			role          string
			content       string
			partsJSON     string
			toolCallID    string
			toolCallsJSON string
		)
		if err := rows.Scan(&role, &content, &partsJSON, &toolCallID, &toolCallsJSON); err != nil {
			return nil, fmt.Errorf("agents: sql scan history: %w", err)
		}

		msg := ai.Message{
			Role:       ai.Role(role),
			Content:    content,
			ToolCallID: toolCallID,
		}
		if partsJSON != "" && partsJSON != "[]" {
			if err := json.Unmarshal([]byte(partsJSON), &msg.Parts); err != nil {
				return nil, fmt.Errorf("agents: unmarshal message parts: %w", err)
			}
		}
		if toolCallsJSON != "" && toolCallsJSON != "[]" {
			if err := json.Unmarshal([]byte(toolCallsJSON), &msg.ToolCalls); err != nil {
				return nil, fmt.Errorf("agents: unmarshal message tool_calls: %w", err)
			}
		}
		out = append(out, msg)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("agents: sql rows history: %w", err)
	}
	return out, nil
}

// Clear remove todas as mensagens e o registro da sessao para o tenantID informado.
func (s *SQLSessionStore) Clear(ctx context.Context, tenantID, sessionID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.db == nil {
		return errors.New("agents: sql db is nil")
	}
	if tenantID == "" || sessionID == "" {
		return nil
	}

	delMsgs := fmt.Sprintf(
		"DELETE FROM agent_messages WHERE tenant_id = %s AND session_id = %s",
		s.ph(1), s.ph(2),
	)
	if _, err := s.db.ExecContext(ctx, delMsgs, tenantID, sessionID); err != nil {
		return fmt.Errorf("agents: sql clear messages: %w", err)
	}

	delSess := fmt.Sprintf(
		"DELETE FROM agent_sessions WHERE tenant_id = %s AND session_id = %s",
		s.ph(1), s.ph(2),
	)
	if _, err := s.db.ExecContext(ctx, delSess, tenantID, sessionID); err != nil {
		return fmt.Errorf("agents: sql clear session: %w", err)
	}
	return nil
}
