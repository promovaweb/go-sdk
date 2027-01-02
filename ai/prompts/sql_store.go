package prompts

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

// SQLStoreOption configura o comportamento do SQLStore.
type SQLStoreOption func(*SQLStore)

// WithPostgresPlaceholders alterna os placeholders SQL de "?" para "$1, $2, ...".
func WithPostgresPlaceholders() SQLStoreOption {
	return func(s *SQLStore) {
		s.postgres = true
	}
}

// SQLStore implementa Store sobre *sql.DB (zero CGO), compatível com SQLite,
// MySQL (?) e PostgreSQL ($1).
type SQLStore struct {
	db       *sql.DB
	postgres bool
}

// NewSQLStore cria um SQLStore sobre um *sql.DB existente.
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

func (s *SQLStore) rebind(query string) string {
	if !s.postgres {
		return query
	}
	var b strings.Builder
	b.Grow(len(query) + 16)
	n := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			b.WriteByte('$')
			b.WriteString(strconv.Itoa(n))
			n++
			continue
		}
		b.WriteByte(query[i])
	}
	return b.String()
}

func (s *SQLStore) CreateTemplate(ctx context.Context, tpl PromptTemplate) error {
	tagsJSON, _ := json.Marshal(tpl.Tags)
	q := s.rebind(`INSERT INTO ai_prompt_templates
		(id, tenant_id, slug, name, description, active_version, tags_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err := s.db.ExecContext(ctx, q,
		tpl.ID, tpl.TenantID, tpl.Slug, tpl.Name, tpl.Description,
		tpl.ActiveVersion, string(tagsJSON),
		tpl.CreatedAt.UTC().Format(time.RFC3339Nano),
		tpl.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLStore) UpdateTemplate(ctx context.Context, tpl PromptTemplate) error {
	tagsJSON, _ := json.Marshal(tpl.Tags)
	q := s.rebind(`UPDATE ai_prompt_templates
		SET slug = ?, name = ?, description = ?, active_version = ?, tags_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q,
		tpl.Slug, tpl.Name, tpl.Description, tpl.ActiveVersion, string(tagsJSON),
		tpl.UpdatedAt.UTC().Format(time.RFC3339Nano),
		tpl.TenantID, tpl.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) GetTemplate(ctx context.Context, tenantID, id string) (PromptTemplate, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, active_version, tags_json, created_at, updated_at
		FROM ai_prompt_templates WHERE tenant_id = ? AND id = ?`)
	return scanTemplate(s.db.QueryRowContext(ctx, q, tenantID, id))
}

func (s *SQLStore) GetTemplateBySlug(ctx context.Context, tenantID, slug string) (PromptTemplate, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, active_version, tags_json, created_at, updated_at
		FROM ai_prompt_templates WHERE tenant_id = ? AND slug = ?`)
	return scanTemplate(s.db.QueryRowContext(ctx, q, tenantID, slug))
}

func (s *SQLStore) ListTemplates(ctx context.Context, tenantID string) ([]PromptTemplate, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, active_version, tags_json, created_at, updated_at
		FROM ai_prompt_templates WHERE tenant_id = ? ORDER BY slug ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PromptTemplate
	for rows.Next() {
		tpl, err := scanTemplate(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, tpl)
	}
	return out, rows.Err()
}

func (s *SQLStore) CreateVersion(ctx context.Context, ver PromptVersion) error {
	varsJSON, _ := json.Marshal(ver.Variables)
	pubAt := ""
	if ver.PublishedAt != nil {
		pubAt = ver.PublishedAt.UTC().Format(time.RFC3339Nano)
	}
	q := s.rebind(`INSERT INTO ai_prompt_versions
		(id, tenant_id, template_id, version, status, body, variables_json, changelog, created_by, created_at, published_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`)
	_, err := s.db.ExecContext(ctx, q,
		ver.ID, ver.TenantID, ver.TemplateID, ver.Version, string(ver.Status),
		ver.Body, string(varsJSON), ver.Changelog, ver.CreatedBy,
		ver.CreatedAt.UTC().Format(time.RFC3339Nano), pubAt,
	)
	return err
}

func (s *SQLStore) UpdateVersion(ctx context.Context, ver PromptVersion) error {
	varsJSON, _ := json.Marshal(ver.Variables)
	pubAt := ""
	if ver.PublishedAt != nil {
		pubAt = ver.PublishedAt.UTC().Format(time.RFC3339Nano)
	}
	q := s.rebind(`UPDATE ai_prompt_versions
		SET status = ?, body = ?, variables_json = ?, changelog = ?, published_at = ?
		WHERE tenant_id = ? AND template_id = ? AND version = ?`)
	res, err := s.db.ExecContext(ctx, q,
		string(ver.Status), ver.Body, string(varsJSON), ver.Changelog, pubAt,
		ver.TenantID, ver.TemplateID, ver.Version,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) GetVersion(ctx context.Context, tenantID, templateID string, version int) (PromptVersion, error) {
	q := s.rebind(`SELECT id, tenant_id, template_id, version, status, body, variables_json, changelog, created_by, created_at, published_at
		FROM ai_prompt_versions WHERE tenant_id = ? AND template_id = ? AND version = ?`)
	return scanVersion(s.db.QueryRowContext(ctx, q, tenantID, templateID, version))
}

func (s *SQLStore) ListVersions(ctx context.Context, tenantID, templateID string) ([]PromptVersion, error) {
	q := s.rebind(`SELECT id, tenant_id, template_id, version, status, body, variables_json, changelog, created_by, created_at, published_at
		FROM ai_prompt_versions WHERE tenant_id = ? AND template_id = ? ORDER BY version ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID, templateID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PromptVersion
	for rows.Next() {
		ver, err := scanVersion(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, ver)
	}
	return out, rows.Err()
}

func (s *SQLStore) SaveExperiment(ctx context.Context, exp Experiment) error {
	varsJSON, _ := json.Marshal(exp.Variants)
	active := 0
	if exp.Active {
		active = 1
	}
	q := s.rebind(`INSERT INTO ai_prompt_experiments
		(id, tenant_id, template_id, name, active, variants_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			name = excluded.name,
			active = excluded.active,
			variants_json = excluded.variants_json,
			updated_at = excluded.updated_at`)
	_, err := s.db.ExecContext(ctx, q,
		exp.ID, exp.TenantID, exp.TemplateID, exp.Name, active, string(varsJSON),
		exp.CreatedAt.UTC().Format(time.RFC3339Nano),
		exp.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLStore) GetExperiment(ctx context.Context, tenantID, id string) (Experiment, error) {
	q := s.rebind(`SELECT id, tenant_id, template_id, name, active, variants_json, created_at, updated_at
		FROM ai_prompt_experiments WHERE tenant_id = ? AND id = ?`)
	return scanExperiment(s.db.QueryRowContext(ctx, q, tenantID, id))
}

func (s *SQLStore) GetActiveExperiment(ctx context.Context, tenantID, templateID string) (Experiment, error) {
	q := s.rebind(`SELECT id, tenant_id, template_id, name, active, variants_json, created_at, updated_at
		FROM ai_prompt_experiments WHERE tenant_id = ? AND template_id = ? AND active = 1
		ORDER BY updated_at DESC LIMIT 1`)
	return scanExperiment(s.db.QueryRowContext(ctx, q, tenantID, templateID))
}

func (s *SQLStore) DeleteExperiment(ctx context.Context, tenantID, id string) error {
	q := s.rebind(`DELETE FROM ai_prompt_experiments WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q, tenantID, id)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) SavePlaybook(ctx context.Context, pb Playbook) error {
	triggersJSON, _ := json.Marshal(pb.Triggers)
	tagsJSON, _ := json.Marshal(pb.Tags)
	stepsJSON, _ := json.Marshal(pb.Steps)
	escJSON, _ := json.Marshal(pb.EscalationRules)
	active := 0
	if pb.Active {
		active = 1
	}
	q := s.rebind(`INSERT INTO ai_playbooks
		(id, tenant_id, slug, name, description, triggers_json, tags_json, steps_json, escalation_json, active, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			slug = excluded.slug,
			name = excluded.name,
			description = excluded.description,
			triggers_json = excluded.triggers_json,
			tags_json = excluded.tags_json,
			steps_json = excluded.steps_json,
			escalation_json = excluded.escalation_json,
			active = excluded.active,
			updated_at = excluded.updated_at`)
	_, err := s.db.ExecContext(ctx, q,
		pb.ID, pb.TenantID, pb.Slug, pb.Name, pb.Description,
		string(triggersJSON), string(tagsJSON), string(stepsJSON), string(escJSON),
		active,
		pb.CreatedAt.UTC().Format(time.RFC3339Nano),
		pb.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLStore) GetPlaybook(ctx context.Context, tenantID, id string) (Playbook, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, triggers_json, tags_json, steps_json, escalation_json, active, created_at, updated_at
		FROM ai_playbooks WHERE tenant_id = ? AND id = ?`)
	return scanPlaybook(s.db.QueryRowContext(ctx, q, tenantID, id))
}

func (s *SQLStore) ListPlaybooks(ctx context.Context, tenantID string) ([]Playbook, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, description, triggers_json, tags_json, steps_json, escalation_json, active, created_at, updated_at
		FROM ai_playbooks WHERE tenant_id = ? ORDER BY slug ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Playbook
	for rows.Next() {
		pb, err := scanPlaybook(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, pb)
	}
	return out, rows.Err()
}

func (s *SQLStore) SavePersona(ctx context.Context, p Persona) error {
	guideJSON, _ := json.Marshal(p.Guidelines)
	forbJSON, _ := json.Marshal(p.ForbiddenPhrases)
	chanJSON, _ := json.Marshal(p.ChannelRules)
	q := s.rebind(`INSERT INTO ai_personas
		(id, tenant_id, slug, name, voice, language, tone, guidelines_json, forbidden_json, channel_rules_json, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT (id) DO UPDATE SET
			slug = excluded.slug,
			name = excluded.name,
			voice = excluded.voice,
			language = excluded.language,
			tone = excluded.tone,
			guidelines_json = excluded.guidelines_json,
			forbidden_json = excluded.forbidden_json,
			channel_rules_json = excluded.channel_rules_json,
			updated_at = excluded.updated_at`)
	_, err := s.db.ExecContext(ctx, q,
		p.ID, p.TenantID, p.Slug, p.Name, p.Voice, p.Language, p.Tone,
		string(guideJSON), string(forbJSON), string(chanJSON),
		p.CreatedAt.UTC().Format(time.RFC3339Nano),
		p.UpdatedAt.UTC().Format(time.RFC3339Nano),
	)
	return err
}

func (s *SQLStore) GetPersona(ctx context.Context, tenantID, id string) (Persona, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, voice, language, tone, guidelines_json, forbidden_json, channel_rules_json, created_at, updated_at
		FROM ai_personas WHERE tenant_id = ? AND id = ?`)
	return scanPersona(s.db.QueryRowContext(ctx, q, tenantID, id))
}

func (s *SQLStore) ListPersonas(ctx context.Context, tenantID string) ([]Persona, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, name, voice, language, tone, guidelines_json, forbidden_json, channel_rules_json, created_at, updated_at
		FROM ai_personas WHERE tenant_id = ? ORDER BY slug ASC`)
	rows, err := s.db.QueryContext(ctx, q, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Persona
	for rows.Next() {
		p, err := scanPersona(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTemplate(r rowScanner) (PromptTemplate, error) {
	var tpl PromptTemplate
	var tagsJSON, createdStr, updatedStr string
	err := r.Scan(
		&tpl.ID, &tpl.TenantID, &tpl.Slug, &tpl.Name, &tpl.Description,
		&tpl.ActiveVersion, &tagsJSON, &createdStr, &updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return PromptTemplate{}, ErrNotFound
	}
	if err != nil {
		return PromptTemplate{}, err
	}
	if tagsJSON != "" {
		if err := json.Unmarshal([]byte(tagsJSON), &tpl.Tags); err != nil {
			return PromptTemplate{}, fmt.Errorf("prompts: tags_json inválido: %w", err)
		}
	}
	tpl.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	tpl.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return tpl, nil
}

func scanVersion(r rowScanner) (PromptVersion, error) {
	var ver PromptVersion
	var status, varsJSON, createdStr, pubStr string
	err := r.Scan(
		&ver.ID, &ver.TenantID, &ver.TemplateID, &ver.Version, &status,
		&ver.Body, &varsJSON, &ver.Changelog, &ver.CreatedBy, &createdStr, &pubStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return PromptVersion{}, ErrNotFound
	}
	if err != nil {
		return PromptVersion{}, err
	}
	ver.Status = VersionStatus(status)
	if varsJSON != "" {
		if err := json.Unmarshal([]byte(varsJSON), &ver.Variables); err != nil {
			return PromptVersion{}, fmt.Errorf("prompts: variables_json inválido: %w", err)
		}
	}
	ver.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	if pubStr != "" {
		if t, err := time.Parse(time.RFC3339Nano, pubStr); err == nil {
			ver.PublishedAt = &t
		}
	}
	return ver, nil
}

func scanExperiment(r rowScanner) (Experiment, error) {
	var exp Experiment
	var active int
	var varsJSON, createdStr, updatedStr string
	err := r.Scan(
		&exp.ID, &exp.TenantID, &exp.TemplateID, &exp.Name,
		&active, &varsJSON, &createdStr, &updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Experiment{}, ErrNotFound
	}
	if err != nil {
		return Experiment{}, err
	}
	exp.Active = active != 0
	if varsJSON != "" {
		if err := json.Unmarshal([]byte(varsJSON), &exp.Variants); err != nil {
			return Experiment{}, fmt.Errorf("prompts: variants_json inválido: %w", err)
		}
	}
	exp.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	exp.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return exp, nil
}

func scanPlaybook(r rowScanner) (Playbook, error) {
	var pb Playbook
	var active int
	var triggersJSON, tagsJSON, stepsJSON, escJSON, createdStr, updatedStr string
	err := r.Scan(
		&pb.ID, &pb.TenantID, &pb.Slug, &pb.Name, &pb.Description,
		&triggersJSON, &tagsJSON, &stepsJSON, &escJSON, &active, &createdStr, &updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Playbook{}, ErrNotFound
	}
	if err != nil {
		return Playbook{}, err
	}
	pb.Active = active != 0
	_ = json.Unmarshal([]byte(triggersJSON), &pb.Triggers)
	_ = json.Unmarshal([]byte(tagsJSON), &pb.Tags)
	_ = json.Unmarshal([]byte(stepsJSON), &pb.Steps)
	_ = json.Unmarshal([]byte(escJSON), &pb.EscalationRules)
	pb.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	pb.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return pb, nil
}

func scanPersona(r rowScanner) (Persona, error) {
	var p Persona
	var guideJSON, forbJSON, chanJSON, createdStr, updatedStr string
	err := r.Scan(
		&p.ID, &p.TenantID, &p.Slug, &p.Name, &p.Voice, &p.Language, &p.Tone,
		&guideJSON, &forbJSON, &chanJSON, &createdStr, &updatedStr,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Persona{}, ErrNotFound
	}
	if err != nil {
		return Persona{}, err
	}
	_ = json.Unmarshal([]byte(guideJSON), &p.Guidelines)
	_ = json.Unmarshal([]byte(forbJSON), &p.ForbiddenPhrases)
	_ = json.Unmarshal([]byte(chanJSON), &p.ChannelRules)
	p.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdStr)
	p.UpdatedAt, _ = time.Parse(time.RFC3339Nano, updatedStr)
	return p, nil
}
