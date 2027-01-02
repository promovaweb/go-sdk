package companycontext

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

// NewSQLStore cria um SQLStore a partir de um *sql.DB já aberto.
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

func boolToInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func (s *SQLStore) SaveProfile(ctx context.Context, p CompanyProfile) error {
	writingJSON, err := marshalStringSlice(p.WritingRules)
	if err != nil {
		return err
	}
	forbiddenJSON, err := marshalStringSlice(p.ForbiddenClaims)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO company_profiles (
		tenant_id, name, legal_name, segment, description, website,
		support_email, support_phone, business_hours_summary, tone_of_voice,
		writing_rules_json, forbidden_claims_json, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(tenant_id) DO UPDATE SET
		name = excluded.name,
		legal_name = excluded.legal_name,
		segment = excluded.segment,
		description = excluded.description,
		website = excluded.website,
		support_email = excluded.support_email,
		support_phone = excluded.support_phone,
		business_hours_summary = excluded.business_hours_summary,
		tone_of_voice = excluded.tone_of_voice,
		writing_rules_json = excluded.writing_rules_json,
		forbidden_claims_json = excluded.forbidden_claims_json,
		updated_at = excluded.updated_at`)

	_, err = s.db.ExecContext(ctx, q,
		p.TenantID, p.Name, p.LegalName, p.Segment, p.Description, p.Website,
		p.SupportEmail, p.SupportPhone, p.BusinessHoursSummary, p.ToneOfVoice,
		writingJSON, forbiddenJSON, formatTime(p.UpdatedAt),
	)
	return err
}

func (s *SQLStore) GetProfile(ctx context.Context, tenantID string) (CompanyProfile, error) {
	q := s.rebind(`SELECT tenant_id, name, legal_name, segment, description, website,
		support_email, support_phone, business_hours_summary, tone_of_voice,
		writing_rules_json, forbidden_claims_json, updated_at
		FROM company_profiles WHERE tenant_id = ?`)

	var p CompanyProfile
	var writingJSON, forbiddenJSON, updatedRaw string
	err := s.db.QueryRowContext(ctx, q, tenantID).Scan(
		&p.TenantID, &p.Name, &p.LegalName, &p.Segment, &p.Description, &p.Website,
		&p.SupportEmail, &p.SupportPhone, &p.BusinessHoursSummary, &p.ToneOfVoice,
		&writingJSON, &forbiddenJSON, &updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return CompanyProfile{}, ErrNotFound
	}
	if err != nil {
		return CompanyProfile{}, err
	}
	if p.WritingRules, err = unmarshalStringSlice(writingJSON); err != nil {
		return CompanyProfile{}, err
	}
	if p.ForbiddenClaims, err = unmarshalStringSlice(forbiddenJSON); err != nil {
		return CompanyProfile{}, err
	}
	p.UpdatedAt = parseTime(updatedRaw)
	return p, nil
}

func (s *SQLStore) SavePolicy(ctx context.Context, p BusinessPolicy) error {
	tagsJSON, err := marshalStringSlice(p.Tags)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO company_policies (
		id, tenant_id, category, title, content_markdown, priority, active, tags_json, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(tenant_id, id) DO UPDATE SET
		category = excluded.category,
		title = excluded.title,
		content_markdown = excluded.content_markdown,
		priority = excluded.priority,
		active = excluded.active,
		tags_json = excluded.tags_json,
		updated_at = excluded.updated_at`)

	_, err = s.db.ExecContext(ctx, q,
		p.ID, p.TenantID, string(p.Category), p.Title, p.ContentMarkdown,
		p.Priority, boolToInt(p.Active), tagsJSON, formatTime(p.CreatedAt), formatTime(p.UpdatedAt),
	)
	return err
}

func (s *SQLStore) GetPolicy(ctx context.Context, tenantID, id string) (BusinessPolicy, error) {
	q := s.rebind(`SELECT id, tenant_id, category, title, content_markdown, priority, active, tags_json, created_at, updated_at
		FROM company_policies WHERE tenant_id = ? AND id = ?`)

	var p BusinessPolicy
	var categoryRaw, tagsJSON, createdRaw, updatedRaw string
	var activeInt int
	err := s.db.QueryRowContext(ctx, q, tenantID, id).Scan(
		&p.ID, &p.TenantID, &categoryRaw, &p.Title, &p.ContentMarkdown,
		&p.Priority, &activeInt, &tagsJSON, &createdRaw, &updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return BusinessPolicy{}, ErrNotFound
	}
	if err != nil {
		return BusinessPolicy{}, err
	}
	p.Category = PolicyCategory(categoryRaw)
	p.Active = activeInt != 0
	if p.Tags, err = unmarshalStringSlice(tagsJSON); err != nil {
		return BusinessPolicy{}, err
	}
	p.CreatedAt = parseTime(createdRaw)
	p.UpdatedAt = parseTime(updatedRaw)
	return p, nil
}

func (s *SQLStore) ListPolicies(ctx context.Context, tenantID string, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error) {
	var where []string
	var args []any
	where = append(where, "tenant_id = ?")
	args = append(args, tenantID)
	if category != "" {
		where = append(where, "category = ?")
		args = append(args, string(category))
	}
	if activeOnly {
		where = append(where, "active = ?")
		args = append(args, 1)
	}
	q := s.rebind(`SELECT id, tenant_id, category, title, content_markdown, priority, active, tags_json, created_at, updated_at
		FROM company_policies WHERE ` + strings.Join(where, " AND ") + ` ORDER BY priority DESC, title ASC`)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []BusinessPolicy{}
	for rows.Next() {
		var p BusinessPolicy
		var categoryRaw, tagsJSON, createdRaw, updatedRaw string
		var activeInt int
		if err := rows.Scan(
			&p.ID, &p.TenantID, &categoryRaw, &p.Title, &p.ContentMarkdown,
			&p.Priority, &activeInt, &tagsJSON, &createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		p.Category = PolicyCategory(categoryRaw)
		p.Active = activeInt != 0
		if p.Tags, err = unmarshalStringSlice(tagsJSON); err != nil {
			return nil, err
		}
		p.CreatedAt = parseTime(createdRaw)
		p.UpdatedAt = parseTime(updatedRaw)
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeletePolicy(ctx context.Context, tenantID, id string) error {
	q := s.rebind(`DELETE FROM company_policies WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q, tenantID, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) SaveOwnershipRule(ctx context.Context, r OwnershipRule) error {
	keywordsJSON, err := marshalStringSlice(r.Keywords)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO company_ownership_rules (
		id, tenant_id, topic, keywords_json, owner_type, owner_id, owner_name, escalation_note, priority, active, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(tenant_id, id) DO UPDATE SET
		topic = excluded.topic,
		keywords_json = excluded.keywords_json,
		owner_type = excluded.owner_type,
		owner_id = excluded.owner_id,
		owner_name = excluded.owner_name,
		escalation_note = excluded.escalation_note,
		priority = excluded.priority,
		active = excluded.active,
		updated_at = excluded.updated_at`)

	_, err = s.db.ExecContext(ctx, q,
		r.ID, r.TenantID, r.Topic, keywordsJSON, string(r.OwnerType),
		r.OwnerID, r.OwnerName, r.EscalationNote, r.Priority,
		boolToInt(r.Active), formatTime(r.CreatedAt), formatTime(r.UpdatedAt),
	)
	return err
}

func (s *SQLStore) ListOwnershipRules(ctx context.Context, tenantID string, activeOnly bool) ([]OwnershipRule, error) {
	where := []string{"tenant_id = ?"}
	args := []any{tenantID}
	if activeOnly {
		where = append(where, "active = ?")
		args = append(args, 1)
	}
	q := s.rebind(`SELECT id, tenant_id, topic, keywords_json, owner_type, owner_id, owner_name, escalation_note, priority, active, created_at, updated_at
		FROM company_ownership_rules WHERE ` + strings.Join(where, " AND ") + ` ORDER BY priority DESC, topic ASC`)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []OwnershipRule{}
	for rows.Next() {
		var r OwnershipRule
		var keywordsJSON, ownerTypeRaw, createdRaw, updatedRaw string
		var activeInt int
		if err := rows.Scan(
			&r.ID, &r.TenantID, &r.Topic, &keywordsJSON, &ownerTypeRaw,
			&r.OwnerID, &r.OwnerName, &r.EscalationNote, &r.Priority,
			&activeInt, &createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		if r.Keywords, err = unmarshalStringSlice(keywordsJSON); err != nil {
			return nil, err
		}
		r.OwnerType = OwnerType(ownerTypeRaw)
		r.Active = activeInt != 0
		r.CreatedAt = parseTime(createdRaw)
		r.UpdatedAt = parseTime(updatedRaw)
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *SQLStore) DeleteOwnershipRule(ctx context.Context, tenantID, id string) error {
	q := s.rebind(`DELETE FROM company_ownership_rules WHERE tenant_id = ? AND id = ?`)
	res, err := s.db.ExecContext(ctx, q, tenantID, id)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err == nil && affected == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *SQLStore) SaveStandardReply(ctx context.Context, r StandardReply) error {
	tagsJSON, err := marshalStringSlice(r.Tags)
	if err != nil {
		return err
	}
	q := s.rebind(`INSERT INTO company_standard_replies (
		id, tenant_id, slug, category, title, template_body, channel, tags_json, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT(tenant_id, id) DO UPDATE SET
		slug = excluded.slug,
		category = excluded.category,
		title = excluded.title,
		template_body = excluded.template_body,
		channel = excluded.channel,
		tags_json = excluded.tags_json,
		updated_at = excluded.updated_at`)

	_, err = s.db.ExecContext(ctx, q,
		r.ID, r.TenantID, r.Slug, string(r.Category), r.Title,
		r.TemplateBody, r.Channel, tagsJSON, formatTime(r.CreatedAt), formatTime(r.UpdatedAt),
	)
	return err
}

func (s *SQLStore) GetStandardReplyBySlug(ctx context.Context, tenantID, slug string) (StandardReply, error) {
	q := s.rebind(`SELECT id, tenant_id, slug, category, title, template_body, channel, tags_json, created_at, updated_at
		FROM company_standard_replies WHERE tenant_id = ? AND slug = ?`)

	var r StandardReply
	var categoryRaw, tagsJSON, createdRaw, updatedRaw string
	err := s.db.QueryRowContext(ctx, q, tenantID, slug).Scan(
		&r.ID, &r.TenantID, &r.Slug, &categoryRaw, &r.Title,
		&r.TemplateBody, &r.Channel, &tagsJSON, &createdRaw, &updatedRaw,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return StandardReply{}, ErrNotFound
	}
	if err != nil {
		return StandardReply{}, err
	}
	r.Category = PolicyCategory(categoryRaw)
	if r.Tags, err = unmarshalStringSlice(tagsJSON); err != nil {
		return StandardReply{}, err
	}
	r.CreatedAt = parseTime(createdRaw)
	r.UpdatedAt = parseTime(updatedRaw)
	return r, nil
}

func (s *SQLStore) ListStandardReplies(ctx context.Context, tenantID, channel string, category PolicyCategory) ([]StandardReply, error) {
	where := []string{"tenant_id = ?"}
	args := []any{tenantID}
	if channel != "" && channel != ChannelAll {
		where = append(where, "(channel = ? OR channel = ?)")
		args = append(args, ChannelAll, channel)
	}
	if category != "" {
		where = append(where, "category = ?")
		args = append(args, string(category))
	}
	q := s.rebind(`SELECT id, tenant_id, slug, category, title, template_body, channel, tags_json, created_at, updated_at
		FROM company_standard_replies WHERE ` + strings.Join(where, " AND ") + ` ORDER BY slug ASC`)

	rows, err := s.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []StandardReply{}
	for rows.Next() {
		var r StandardReply
		var categoryRaw, tagsJSON, createdRaw, updatedRaw string
		if err := rows.Scan(
			&r.ID, &r.TenantID, &r.Slug, &categoryRaw, &r.Title,
			&r.TemplateBody, &r.Channel, &tagsJSON, &createdRaw, &updatedRaw,
		); err != nil {
			return nil, err
		}
		r.Category = PolicyCategory(categoryRaw)
		if r.Tags, err = unmarshalStringSlice(tagsJSON); err != nil {
			return nil, err
		}
		r.CreatedAt = parseTime(createdRaw)
		r.UpdatedAt = parseTime(updatedRaw)
		out = append(out, r)
	}
	return out, rows.Err()
}
