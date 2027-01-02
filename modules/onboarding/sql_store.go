package onboarding

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

// SQLStoreOption configura o comportamento de SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders reescreve placeholders "?" para "$1, $2, ..."
// para compatibilidade com PostgreSQL e drivers compatíveis.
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

// NewSQLStore cria um SQLStore a partir de um *sql.DB aberto.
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

// rebind converte placeholders "?" em "$1, $2, ..." quando WithPostgresPlaceholders está ativo.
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

func marshalStringSlice(items []string) (string, error) {
	if items == nil {
		return "[]", nil
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalStringSlice(raw string) ([]string, error) {
	if strings.TrimSpace(raw) == "" {
		return []string{}, nil
	}
	var out []string
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	if out == nil {
		return []string{}, nil
	}
	return out, nil
}

func marshalMap(m map[string]any) (string, error) {
	if len(m) == 0 {
		return "{}", nil
	}
	raw, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

func unmarshalMap(raw string) (map[string]any, error) {
	if strings.TrimSpace(raw) == "" {
		return map[string]any{}, nil
	}
	var out map[string]any
	if err := json.Unmarshal([]byte(raw), &out); err != nil {
		return nil, err
	}
	if out == nil {
		return map[string]any{}, nil
	}
	return out, nil
}

func formatTime(t time.Time) string {
	return t.UTC().Format(time.RFC3339Nano)
}

func parseTime(raw string) time.Time {
	if t, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return t
	}
	t, _ := time.Parse(time.RFC3339, raw)
	return t
}

// SaveStepState persiste ou atualiza o estado de uma etapa na tabela onboarding_step_states.
func (s *SQLStore) SaveStepState(ctx context.Context, state StepState) error {
	metaJSON, err := marshalMap(state.Metadata)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO onboarding_step_states (
		tenant_id, flow_key, subject_kind, subject_id, step_key, status, actor_id, metadata_json, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(tenant_id, flow_key, subject_kind, subject_id, step_key) DO UPDATE SET
		status = excluded.status,
		actor_id = excluded.actor_id,
		metadata_json = excluded.metadata_json,
		updated_at = excluded.updated_at`)

	_, err = s.db.ExecContext(ctx, q,
		state.TenantID,
		state.FlowKey,
		string(state.Subject.Kind),
		state.Subject.ID,
		state.StepKey,
		string(state.Status),
		state.ActorID,
		metaJSON,
		formatTime(state.UpdatedAt),
	)
	return err
}

// GetStepState consulta o estado de uma etapa específica na tabela onboarding_step_states.
func (s *SQLStore) GetStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) (StepState, error) {
	q := s.rebind(`SELECT tenant_id, flow_key, subject_kind, subject_id, step_key, status, actor_id, metadata_json, updated_at
		FROM onboarding_step_states
		WHERE tenant_id = ? AND flow_key = ? AND subject_kind = ? AND subject_id = ? AND step_key = ?`)

	var st StepState
	var kindRaw, statusRaw, metaJSON, updatedRaw string
	err := s.db.QueryRowContext(ctx, q, tenantID, flowKey, string(subject.Kind), subject.ID, stepKey).Scan(
		&st.TenantID,
		&st.FlowKey,
		&kindRaw,
		&st.Subject.ID,
		&st.StepKey,
		&statusRaw,
		&st.ActorID,
		&metaJSON,
		&updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return StepState{}, ErrNotFound
	}
	if err != nil {
		return StepState{}, err
	}
	st.Subject.Kind = SubjectKind(kindRaw)
	st.Status = StepStatus(statusRaw)
	if st.Metadata, err = unmarshalMap(metaJSON); err != nil {
		return StepState{}, err
	}
	st.UpdatedAt = parseTime(updatedRaw)
	return st, nil
}

// ListStepStates lista os estados de etapas de um fluxo e sujeito na tabela onboarding_step_states.
func (s *SQLStore) ListStepStates(ctx context.Context, tenantID, flowKey string, subject Subject) ([]StepState, error) {
	q := s.rebind(`SELECT tenant_id, flow_key, subject_kind, subject_id, step_key, status, actor_id, metadata_json, updated_at
		FROM onboarding_step_states
		WHERE tenant_id = ? AND flow_key = ? AND subject_kind = ? AND subject_id = ?
		ORDER BY step_key ASC`)

	rows, err := s.db.QueryContext(ctx, q, tenantID, flowKey, string(subject.Kind), subject.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []StepState{}
	for rows.Next() {
		var st StepState
		var kindRaw, statusRaw, metaJSON, updatedRaw string
		if err := rows.Scan(
			&st.TenantID,
			&st.FlowKey,
			&kindRaw,
			&st.Subject.ID,
			&st.StepKey,
			&statusRaw,
			&st.ActorID,
			&metaJSON,
			&updatedRaw,
		); err != nil {
			return nil, err
		}
		st.Subject.Kind = SubjectKind(kindRaw)
		st.Status = StepStatus(statusRaw)
		if st.Metadata, err = unmarshalMap(metaJSON); err != nil {
			return nil, err
		}
		st.UpdatedAt = parseTime(updatedRaw)
		out = append(out, st)
	}
	return out, rows.Err()
}

// DeleteStepState remove o estado de uma etapa da tabela onboarding_step_states.
func (s *SQLStore) DeleteStepState(ctx context.Context, tenantID, flowKey string, subject Subject, stepKey string) error {
	q := s.rebind(`DELETE FROM onboarding_step_states
		WHERE tenant_id = ? AND flow_key = ? AND subject_kind = ? AND subject_id = ? AND step_key = ?`)
	res, err := s.db.ExecContext(ctx, q, tenantID, flowKey, string(subject.Kind), subject.ID, stepKey)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

// SaveFlowDismissal grava ou atualiza a dispensa do fluxo em onboarding_flow_dismissals.
func (s *SQLStore) SaveFlowDismissal(ctx context.Context, dismissal FlowDismissal) error {
	q := s.rebind(`INSERT INTO onboarding_flow_dismissals (
		tenant_id, flow_key, subject_kind, subject_id, actor_id, dismissed_at
	) VALUES (?, ?, ?, ?, ?, ?)
	ON CONFLICT(tenant_id, flow_key, subject_kind, subject_id) DO UPDATE SET
		actor_id = excluded.actor_id,
		dismissed_at = excluded.dismissed_at`)

	_, err := s.db.ExecContext(ctx, q,
		dismissal.TenantID,
		dismissal.FlowKey,
		string(dismissal.Subject.Kind),
		dismissal.Subject.ID,
		dismissal.ActorID,
		formatTime(dismissal.DismissedAt),
	)
	return err
}

// GetFlowDismissal consulta a dispensa de um fluxo em onboarding_flow_dismissals.
func (s *SQLStore) GetFlowDismissal(ctx context.Context, tenantID, flowKey string, subject Subject) (FlowDismissal, error) {
	q := s.rebind(`SELECT tenant_id, flow_key, subject_kind, subject_id, actor_id, dismissed_at
		FROM onboarding_flow_dismissals
		WHERE tenant_id = ? AND flow_key = ? AND subject_kind = ? AND subject_id = ?`)

	var d FlowDismissal
	var kindRaw, dismissedRaw string
	err := s.db.QueryRowContext(ctx, q, tenantID, flowKey, string(subject.Kind), subject.ID).Scan(
		&d.TenantID,
		&d.FlowKey,
		&kindRaw,
		&d.Subject.ID,
		&d.ActorID,
		&dismissedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return FlowDismissal{}, ErrNotFound
	}
	if err != nil {
		return FlowDismissal{}, err
	}
	d.Subject.Kind = SubjectKind(kindRaw)
	d.DismissedAt = parseTime(dismissedRaw)
	return d, nil
}

// SaveWizardSession grava ou atualiza uma sessão de Setup Wizard em onboarding_wizard_sessions.
func (s *SQLStore) SaveWizardSession(ctx context.Context, session WizardSession) error {
	completedJSON, err := marshalStringSlice(session.CompletedSteps)
	if err != nil {
		return err
	}
	skippedJSON, err := marshalStringSlice(session.SkippedSteps)
	if err != nil {
		return err
	}
	answersJSON, err := marshalMap(session.Answers)
	if err != nil {
		return err
	}
	var completedAtVal any
	if session.CompletedAt != nil {
		completedAtVal = formatTime(*session.CompletedAt)
	}

	q := s.rebind(`INSERT INTO onboarding_wizard_sessions (
		id, tenant_id, wizard_key, subject_kind, subject_id, current_step_key,
		completed_steps_json, skipped_steps_json, answers_json, status,
		started_at, updated_at, completed_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(tenant_id, id) DO UPDATE SET
		current_step_key = excluded.current_step_key,
		completed_steps_json = excluded.completed_steps_json,
		skipped_steps_json = excluded.skipped_steps_json,
		answers_json = excluded.answers_json,
		status = excluded.status,
		updated_at = excluded.updated_at,
		completed_at = excluded.completed_at`)

	_, err = s.db.ExecContext(ctx, q,
		session.ID,
		session.TenantID,
		session.WizardKey,
		string(session.Subject.Kind),
		session.Subject.ID,
		session.CurrentStepKey,
		completedJSON,
		skippedJSON,
		answersJSON,
		session.Status,
		formatTime(session.StartedAt),
		formatTime(session.UpdatedAt),
		completedAtVal,
	)
	return err
}

// GetWizardSession consulta uma WizardSession pelo ID dentro do tenant em onboarding_wizard_sessions.
func (s *SQLStore) GetWizardSession(ctx context.Context, tenantID, sessionID string) (WizardSession, error) {
	q := s.rebind(`SELECT id, tenant_id, wizard_key, subject_kind, subject_id, current_step_key,
		completed_steps_json, skipped_steps_json, answers_json, status,
		started_at, updated_at, completed_at
		FROM onboarding_wizard_sessions
		WHERE tenant_id = ? AND id = ?`)

	return s.scanWizardSession(s.db.QueryRowContext(ctx, q, tenantID, sessionID))
}

// FindActiveWizardSession localiza a sessão "in_progress" mais recente para o sujeito em onboarding_wizard_sessions.
func (s *SQLStore) FindActiveWizardSession(ctx context.Context, tenantID, wizardKey string, subject Subject) (WizardSession, error) {
	q := s.rebind(`SELECT id, tenant_id, wizard_key, subject_kind, subject_id, current_step_key,
		completed_steps_json, skipped_steps_json, answers_json, status,
		started_at, updated_at, completed_at
		FROM onboarding_wizard_sessions
		WHERE tenant_id = ? AND wizard_key = ? AND subject_kind = ? AND subject_id = ? AND status = ?
		ORDER BY updated_at DESC
		LIMIT 1`)

	return s.scanWizardSession(s.db.QueryRowContext(ctx, q, tenantID, wizardKey, string(subject.Kind), subject.ID, WizardStatusInProgress))
}

func (s *SQLStore) scanWizardSession(row *sql.Row) (WizardSession, error) {
	var sess WizardSession
	var kindRaw, completedJSON, skippedJSON, answersJSON, startedRaw, updatedRaw string
	var completedAtNull sql.NullString

	err := row.Scan(
		&sess.ID,
		&sess.TenantID,
		&sess.WizardKey,
		&kindRaw,
		&sess.Subject.ID,
		&sess.CurrentStepKey,
		&completedJSON,
		&skippedJSON,
		&answersJSON,
		&sess.Status,
		&startedRaw,
		&updatedRaw,
		&completedAtNull,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return WizardSession{}, ErrNotFound
	}
	if err != nil {
		return WizardSession{}, err
	}
	sess.Subject.Kind = SubjectKind(kindRaw)
	if sess.CompletedSteps, err = unmarshalStringSlice(completedJSON); err != nil {
		return WizardSession{}, err
	}
	if sess.SkippedSteps, err = unmarshalStringSlice(skippedJSON); err != nil {
		return WizardSession{}, err
	}
	if sess.Answers, err = unmarshalMap(answersJSON); err != nil {
		return WizardSession{}, err
	}
	sess.StartedAt = parseTime(startedRaw)
	sess.UpdatedAt = parseTime(updatedRaw)
	if completedAtNull.Valid && strings.TrimSpace(completedAtNull.String) != "" {
		ts := parseTime(completedAtNull.String)
		sess.CompletedAt = &ts
	}
	return sess, nil
}
