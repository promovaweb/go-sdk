package crm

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

// SQLStore persists CRM entities in any SQL database accessible via *sql.DB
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

func (s *SQLStore) SaveCompany(ctx context.Context, c Company) error {
	contactsJSON, err := json.Marshal(c.ContactIDs)
	if err != nil {
		return err
	}
	customJSON, err := json.Marshal(c.CustomFields)
	if err != nil {
		return err
	}
	const q = `INSERT INTO crm_companies (
		id, tenant_id, name, legal_name, tax_id, domain, industry, size, owner_id,
		contact_ids_json, custom_fields_json, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		name = EXCLUDED.name,
		legal_name = EXCLUDED.legal_name,
		tax_id = EXCLUDED.tax_id,
		domain = EXCLUDED.domain,
		industry = EXCLUDED.industry,
		size = EXCLUDED.size,
		owner_id = EXCLUDED.owner_id,
		contact_ids_json = EXCLUDED.contact_ids_json,
		custom_fields_json = EXCLUDED.custom_fields_json,
		updated_at = EXCLUDED.updated_at`
	_, err = s.db.ExecContext(ctx, s.rebind(q),
		c.ID, c.TenantID, c.Name, c.LegalName, c.TaxID, c.Domain, c.Industry, c.Size, c.OwnerID,
		string(contactsJSON), string(customJSON), c.CreatedAt.UTC(), c.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetCompany(ctx context.Context, tenantID, id string) (Company, error) {
	const q = `SELECT id, tenant_id, name, legal_name, tax_id, domain, industry, size, owner_id,
		contact_ids_json, custom_fields_json, created_at, updated_at
		FROM crm_companies WHERE tenant_id = ? AND id = ?`
	row := s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id)
	return scanCompany(row)
}

func (s *SQLStore) ListCompanies(ctx context.Context, tenantID string, filter CompanyFilter) ([]Company, error) {
	const q = `SELECT id, tenant_id, name, legal_name, tax_id, domain, industry, size, owner_id,
		contact_ids_json, custom_fields_json, created_at, updated_at
		FROM crm_companies WHERE tenant_id = ? ORDER BY created_at ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	qStr := strings.ToLower(strings.TrimSpace(filter.Query))
	var out []Company
	for rows.Next() {
		c, err := scanCompany(rows)
		if err != nil {
			return nil, err
		}
		if filter.OwnerID != "" && c.OwnerID != filter.OwnerID {
			continue
		}
		if filter.Industry != "" && !strings.EqualFold(c.Industry, filter.Industry) {
			continue
		}
		if qStr != "" {
			hay := strings.ToLower(c.Name + " " + c.LegalName + " " + c.Domain + " " + c.TaxID)
			if !strings.Contains(hay, qStr) {
				continue
			}
		}
		out = append(out, c)
		if filter.Limit > 0 && len(out) >= filter.Limit {
			break
		}
	}
	return out, rows.Err()
}

func (s *SQLStore) SavePipeline(ctx context.Context, p Pipeline) error {
	const q = `INSERT INTO crm_pipelines (
		id, tenant_id, name, description, currency, is_default, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		name = EXCLUDED.name,
		description = EXCLUDED.description,
		currency = EXCLUDED.currency,
		is_default = EXCLUDED.is_default,
		updated_at = EXCLUDED.updated_at`
	_, err := s.db.ExecContext(ctx, s.rebind(q),
		p.ID, p.TenantID, p.Name, p.Description, p.Currency, p.IsDefault, p.CreatedAt.UTC(), p.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetPipeline(ctx context.Context, tenantID, id string) (Pipeline, error) {
	const q = `SELECT id, tenant_id, name, description, currency, is_default, created_at, updated_at
		FROM crm_pipelines WHERE tenant_id = ? AND id = ?`
	var p Pipeline
	err := s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id).Scan(
		&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Currency, &p.IsDefault, &p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Pipeline{}, ErrNotFound
	}
	if err != nil {
		return Pipeline{}, err
	}
	stages, err := s.ListStages(ctx, tenantID, p.ID)
	if err != nil {
		return Pipeline{}, err
	}
	p.Stages = stages
	return p, nil
}

func (s *SQLStore) ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error) {
	const q = `SELECT id, tenant_id, name, description, currency, is_default, created_at, updated_at
		FROM crm_pipelines WHERE tenant_id = ? ORDER BY created_at ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Pipeline
	for rows.Next() {
		var p Pipeline
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Description, &p.Currency, &p.IsDefault, &p.CreatedAt, &p.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	for i := range out {
		stages, err := s.ListStages(ctx, tenantID, out[i].ID)
		if err != nil {
			return nil, err
		}
		out[i].Stages = stages
	}
	return out, nil
}

func (s *SQLStore) SaveStage(ctx context.Context, st Stage) error {
	const q = `INSERT INTO crm_stages (
		id, tenant_id, pipeline_id, name, probability, kind, rotten_days, position, created_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		name = EXCLUDED.name,
		probability = EXCLUDED.probability,
		kind = EXCLUDED.kind,
		rotten_days = EXCLUDED.rotten_days,
		position = EXCLUDED.position`
	_, err := s.db.ExecContext(ctx, s.rebind(q),
		st.ID, st.TenantID, st.PipelineID, st.Name, st.Probability, string(st.Kind), st.RottenDays, st.Position, st.CreatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetStage(ctx context.Context, tenantID, id string) (Stage, error) {
	const q = `SELECT id, tenant_id, pipeline_id, name, probability, kind, rotten_days, position, created_at
		FROM crm_stages WHERE tenant_id = ? AND id = ?`
	var st Stage
	var kind string
	err := s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id).Scan(
		&st.ID, &st.TenantID, &st.PipelineID, &st.Name, &st.Probability, &kind, &st.RottenDays, &st.Position, &st.CreatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Stage{}, ErrNotFound
	}
	if err != nil {
		return Stage{}, err
	}
	st.Kind = StageKind(kind)
	return st, nil
}

func (s *SQLStore) ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error) {
	const q = `SELECT id, tenant_id, pipeline_id, name, probability, kind, rotten_days, position, created_at
		FROM crm_stages WHERE tenant_id = ? AND pipeline_id = ? ORDER BY position ASC, created_at ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Stage
	for rows.Next() {
		var st Stage
		var kind string
		if err := rows.Scan(&st.ID, &st.TenantID, &st.PipelineID, &st.Name, &st.Probability, &kind, &st.RottenDays, &st.Position, &st.CreatedAt); err != nil {
			return nil, err
		}
		st.Kind = StageKind(kind)
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *SQLStore) SaveDeal(ctx context.Context, d Deal) error {
	assigneesJSON, err := json.Marshal(d.AssigneeIDs)
	if err != nil {
		return err
	}
	convsJSON, err := json.Marshal(d.ConversationIDs)
	if err != nil {
		return err
	}
	tagsJSON, err := json.Marshal(d.Tags)
	if err != nil {
		return err
	}
	customJSON, err := json.Marshal(d.CustomFields)
	if err != nil {
		return err
	}
	const q = `INSERT INTO crm_deals (
		id, tenant_id, pipeline_id, stage_id, title, company_id, contact_id, owner_id,
		assignee_ids_json, value_cents, currency, expected_close_date, priority, source,
		utm_source, utm_medium, utm_campaign, conversation_ids_json, tags_json,
		lost_reason, won_at, lost_at, stage_entered_at, custom_fields_json, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		pipeline_id = EXCLUDED.pipeline_id,
		stage_id = EXCLUDED.stage_id,
		title = EXCLUDED.title,
		company_id = EXCLUDED.company_id,
		contact_id = EXCLUDED.contact_id,
		owner_id = EXCLUDED.owner_id,
		assignee_ids_json = EXCLUDED.assignee_ids_json,
		value_cents = EXCLUDED.value_cents,
		currency = EXCLUDED.currency,
		expected_close_date = EXCLUDED.expected_close_date,
		priority = EXCLUDED.priority,
		source = EXCLUDED.source,
		utm_source = EXCLUDED.utm_source,
		utm_medium = EXCLUDED.utm_medium,
		utm_campaign = EXCLUDED.utm_campaign,
		conversation_ids_json = EXCLUDED.conversation_ids_json,
		tags_json = EXCLUDED.tags_json,
		lost_reason = EXCLUDED.lost_reason,
		won_at = EXCLUDED.won_at,
		lost_at = EXCLUDED.lost_at,
		stage_entered_at = EXCLUDED.stage_entered_at,
		custom_fields_json = EXCLUDED.custom_fields_json,
		updated_at = EXCLUDED.updated_at`
	_, err = s.db.ExecContext(ctx, s.rebind(q),
		d.ID, d.TenantID, d.PipelineID, d.StageID, d.Title, d.CompanyID, d.ContactID, d.OwnerID,
		string(assigneesJSON), d.ValueCents, d.Currency, nullTime(d.ExpectedCloseDate), string(d.Priority), d.Source,
		d.UTMSource, d.UTMMedium, d.UTMCampaign, string(convsJSON), string(tagsJSON),
		d.LostReason, nullTime(d.WonAt), nullTime(d.LostAt), d.StageEnteredAt.UTC(), string(customJSON),
		d.CreatedAt.UTC(), d.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetDeal(ctx context.Context, tenantID, id string) (Deal, error) {
	const q = `SELECT id, tenant_id, pipeline_id, stage_id, title, company_id, contact_id, owner_id,
		assignee_ids_json, value_cents, currency, expected_close_date, priority, source,
		utm_source, utm_medium, utm_campaign, conversation_ids_json, tags_json,
		lost_reason, won_at, lost_at, stage_entered_at, custom_fields_json, created_at, updated_at
		FROM crm_deals WHERE tenant_id = ? AND id = ?`
	return scanDeal(s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id))
}

func (s *SQLStore) ListDeals(ctx context.Context, tenantID string, filter DealFilter) ([]Deal, error) {
	const q = `SELECT id, tenant_id, pipeline_id, stage_id, title, company_id, contact_id, owner_id,
		assignee_ids_json, value_cents, currency, expected_close_date, priority, source,
		utm_source, utm_medium, utm_campaign, conversation_ids_json, tags_json,
		lost_reason, won_at, lost_at, stage_entered_at, custom_fields_json, created_at, updated_at
		FROM crm_deals WHERE tenant_id = ? ORDER BY created_at ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Deal
	for rows.Next() {
		d, err := scanDeal(rows)
		if err != nil {
			return nil, err
		}
		if !matchDealFilter(d, filter) {
			continue
		}
		out = append(out, d)
		if filter.Limit > 0 && len(out) >= filter.Limit {
			break
		}
	}
	return out, rows.Err()
}

func (s *SQLStore) SaveStageTransition(ctx context.Context, tr StageTransition) error {
	const q = `INSERT INTO crm_stage_transitions (
		id, tenant_id, deal_id, from_pipeline_id, from_stage_id, to_pipeline_id, to_stage_id,
		actor_id, duration_ns, occurred_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := s.db.ExecContext(ctx, s.rebind(q),
		tr.ID, tr.TenantID, tr.DealID, tr.FromPipelineID, tr.FromStageID, tr.ToPipelineID, tr.ToStageID,
		tr.ActorID, int64(tr.DurationInPreviousStage), tr.OccurredAt.UTC(),
	)
	return err
}

func (s *SQLStore) ListStageTransitions(ctx context.Context, tenantID, dealID string) ([]StageTransition, error) {
	const q = `SELECT id, tenant_id, deal_id, from_pipeline_id, from_stage_id, to_pipeline_id, to_stage_id,
		actor_id, duration_ns, occurred_at
		FROM crm_stage_transitions WHERE tenant_id = ? AND deal_id = ? ORDER BY occurred_at ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID, dealID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []StageTransition
	for rows.Next() {
		var tr StageTransition
		var durNs int64
		if err := rows.Scan(
			&tr.ID, &tr.TenantID, &tr.DealID, &tr.FromPipelineID, &tr.FromStageID,
			&tr.ToPipelineID, &tr.ToStageID, &tr.ActorID, &durNs, &tr.OccurredAt,
		); err != nil {
			return nil, err
		}
		tr.DurationInPreviousStage = time.Duration(durNs)
		out = append(out, tr)
	}
	return out, rows.Err()
}

func (s *SQLStore) NextProposalNumber(ctx context.Context, tenantID string, year int) (string, error) {
	prefix := fmt.Sprintf("PROP-%04d-", year)
	const q = `SELECT COUNT(*) FROM crm_proposals WHERE tenant_id = ? AND number LIKE ?`
	var count int64
	if err := s.db.QueryRowContext(ctx, s.rebind(q), tenantID, prefix+"%").Scan(&count); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%05d", prefix, count+1), nil
}

func (s *SQLStore) SaveProposal(ctx context.Context, p Proposal) error {
	itemsJSON, err := json.Marshal(p.Items)
	if err != nil {
		return err
	}
	const q = `INSERT INTO crm_proposals (
		id, tenant_id, number, deal_id, version, status, items_json,
		subtotal_cents, discount_cents, total_cents, currency, valid_until,
		notes, public_token, viewed_at, accepted_at, accepted_by, rejected_reason,
		created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		status = EXCLUDED.status,
		items_json = EXCLUDED.items_json,
		subtotal_cents = EXCLUDED.subtotal_cents,
		discount_cents = EXCLUDED.discount_cents,
		total_cents = EXCLUDED.total_cents,
		currency = EXCLUDED.currency,
		valid_until = EXCLUDED.valid_until,
		notes = EXCLUDED.notes,
		public_token = EXCLUDED.public_token,
		viewed_at = EXCLUDED.viewed_at,
		accepted_at = EXCLUDED.accepted_at,
		accepted_by = EXCLUDED.accepted_by,
		rejected_reason = EXCLUDED.rejected_reason,
		updated_at = EXCLUDED.updated_at`
	_, err = s.db.ExecContext(ctx, s.rebind(q),
		p.ID, p.TenantID, p.Number, p.DealID, p.Version, string(p.Status), string(itemsJSON),
		p.SubtotalCents, p.DiscountCents, p.TotalCents, p.Currency, nullTime(p.ValidUntil),
		p.Notes, p.PublicToken, nullTime(p.ViewedAt), nullTime(p.AcceptedAt), p.AcceptedBy, p.RejectedReason,
		p.CreatedAt.UTC(), p.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetProposal(ctx context.Context, tenantID, id string) (Proposal, error) {
	const q = `SELECT id, tenant_id, number, deal_id, version, status, items_json,
		subtotal_cents, discount_cents, total_cents, currency, valid_until,
		notes, public_token, viewed_at, accepted_at, accepted_by, rejected_reason,
		created_at, updated_at
		FROM crm_proposals WHERE tenant_id = ? AND id = ?`
	return scanProposal(s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id))
}

func (s *SQLStore) ListProposals(ctx context.Context, tenantID, dealID string) ([]Proposal, error) {
	const q = `SELECT id, tenant_id, number, deal_id, version, status, items_json,
		subtotal_cents, discount_cents, total_cents, currency, valid_until,
		notes, public_token, viewed_at, accepted_at, accepted_by, rejected_reason,
		created_at, updated_at
		FROM crm_proposals WHERE tenant_id = ? ORDER BY created_at ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Proposal
	for rows.Next() {
		p, err := scanProposal(rows)
		if err != nil {
			return nil, err
		}
		if dealID != "" && p.DealID != dealID {
			continue
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *SQLStore) SaveActivity(ctx context.Context, a Activity) error {
	const q = `INSERT INTO crm_activities (
		id, tenant_id, kind, deal_id, contact_id, company_id, subject, notes,
		assignee_id, due_at, completed_at, created_at, updated_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		subject = EXCLUDED.subject,
		notes = EXCLUDED.notes,
		assignee_id = EXCLUDED.assignee_id,
		due_at = EXCLUDED.due_at,
		completed_at = EXCLUDED.completed_at,
		updated_at = EXCLUDED.updated_at`
	_, err := s.db.ExecContext(ctx, s.rebind(q),
		a.ID, a.TenantID, string(a.Kind), a.DealID, a.ContactID, a.CompanyID, a.Subject, a.Notes,
		a.AssigneeID, nullTime(a.DueAt), nullTime(a.CompletedAt), a.CreatedAt.UTC(), a.UpdatedAt.UTC(),
	)
	return err
}

func (s *SQLStore) GetActivity(ctx context.Context, tenantID, id string) (Activity, error) {
	const q = `SELECT id, tenant_id, kind, deal_id, contact_id, company_id, subject, notes,
		assignee_id, due_at, completed_at, created_at, updated_at
		FROM crm_activities WHERE tenant_id = ? AND id = ?`
	return scanActivity(s.db.QueryRowContext(ctx, s.rebind(q), tenantID, id))
}

func (s *SQLStore) ListActivities(ctx context.Context, tenantID string, filter ActivityFilter) ([]Activity, error) {
	const q = `SELECT id, tenant_id, kind, deal_id, contact_id, company_id, subject, notes,
		assignee_id, due_at, completed_at, created_at, updated_at
		FROM crm_activities WHERE tenant_id = ? ORDER BY created_at ASC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Activity
	for rows.Next() {
		a, err := scanActivity(rows)
		if err != nil {
			return nil, err
		}
		if !matchActivityFilter(a, filter) {
			continue
		}
		out = append(out, a)
		if filter.Limit > 0 && len(out) >= filter.Limit {
			break
		}
	}
	return out, rows.Err()
}

func (s *SQLStore) SaveTimelineEvent(ctx context.Context, e TimelineEvent) error {
	metaJSON, err := json.Marshal(e.Metadata)
	if err != nil {
		return err
	}
	const q = `INSERT INTO crm_timeline_events (
		id, tenant_id, subject_type, subject_id, conversation_id, kind, channel,
		title, body, actor_id, metadata_json, occurred_at
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err = s.db.ExecContext(ctx, s.rebind(q),
		e.ID, e.TenantID, string(e.SubjectType), e.SubjectID, e.ConversationID, e.Kind, e.Channel,
		e.Title, e.Body, e.ActorID, string(metaJSON), e.OccurredAt.UTC(),
	)
	return err
}

func (s *SQLStore) ListTimelineEvents(ctx context.Context, tenantID string, filter TimelineFilter) ([]TimelineEvent, error) {
	const q = `SELECT id, tenant_id, subject_type, subject_id, conversation_id, kind, channel,
		title, body, actor_id, metadata_json, occurred_at
		FROM crm_timeline_events WHERE tenant_id = ? ORDER BY occurred_at DESC`
	rows, err := s.db.QueryContext(ctx, s.rebind(q), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TimelineEvent
	for rows.Next() {
		e, err := scanTimelineEvent(rows)
		if err != nil {
			return nil, err
		}
		if !matchTimelineEventBase(e, filter) {
			continue
		}
		out = append(out, e)
		if filter.Limit > 0 && len(out) >= filter.Limit {
			break
		}
	}
	slices.SortFunc(out, func(a, b TimelineEvent) int {
		return b.OccurredAt.Compare(a.OccurredAt)
	})
	return out, rows.Err()
}

type scanner interface {
	Scan(dest ...any) error
}

func scanCompany(row scanner) (Company, error) {
	var c Company
	var contactsJSON, customJSON string
	err := row.Scan(
		&c.ID, &c.TenantID, &c.Name, &c.LegalName, &c.TaxID, &c.Domain, &c.Industry, &c.Size, &c.OwnerID,
		&contactsJSON, &customJSON, &c.CreatedAt, &c.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Company{}, ErrNotFound
	}
	if err != nil {
		return Company{}, err
	}
	_ = json.Unmarshal([]byte(contactsJSON), &c.ContactIDs)
	_ = json.Unmarshal([]byte(customJSON), &c.CustomFields)
	return c, nil
}

func scanDeal(row scanner) (Deal, error) {
	var d Deal
	var assigneesJSON, convsJSON, tagsJSON, customJSON, priority string
	var expClose, wonAt, lostAt sql.NullTime
	err := row.Scan(
		&d.ID, &d.TenantID, &d.PipelineID, &d.StageID, &d.Title, &d.CompanyID, &d.ContactID, &d.OwnerID,
		&assigneesJSON, &d.ValueCents, &d.Currency, &expClose, &priority, &d.Source,
		&d.UTMSource, &d.UTMMedium, &d.UTMCampaign, &convsJSON, &tagsJSON,
		&d.LostReason, &wonAt, &lostAt, &d.StageEnteredAt, &customJSON, &d.CreatedAt, &d.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Deal{}, ErrNotFound
	}
	if err != nil {
		return Deal{}, err
	}
	d.Priority = DealPriority(priority)
	d.ExpectedCloseDate = ptrTime(expClose)
	d.WonAt = ptrTime(wonAt)
	d.LostAt = ptrTime(lostAt)
	_ = json.Unmarshal([]byte(assigneesJSON), &d.AssigneeIDs)
	_ = json.Unmarshal([]byte(convsJSON), &d.ConversationIDs)
	_ = json.Unmarshal([]byte(tagsJSON), &d.Tags)
	_ = json.Unmarshal([]byte(customJSON), &d.CustomFields)
	return d, nil
}

func scanProposal(row scanner) (Proposal, error) {
	var p Proposal
	var status, itemsJSON string
	var validUntil, viewedAt, acceptedAt sql.NullTime
	err := row.Scan(
		&p.ID, &p.TenantID, &p.Number, &p.DealID, &p.Version, &status, &itemsJSON,
		&p.SubtotalCents, &p.DiscountCents, &p.TotalCents, &p.Currency, &validUntil,
		&p.Notes, &p.PublicToken, &viewedAt, &acceptedAt, &p.AcceptedBy, &p.RejectedReason,
		&p.CreatedAt, &p.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Proposal{}, ErrNotFound
	}
	if err != nil {
		return Proposal{}, err
	}
	p.Status = ProposalStatus(status)
	p.ValidUntil = ptrTime(validUntil)
	p.ViewedAt = ptrTime(viewedAt)
	p.AcceptedAt = ptrTime(acceptedAt)
	_ = json.Unmarshal([]byte(itemsJSON), &p.Items)
	return p, nil
}

func scanActivity(row scanner) (Activity, error) {
	var a Activity
	var kind string
	var dueAt, completedAt sql.NullTime
	err := row.Scan(
		&a.ID, &a.TenantID, &kind, &a.DealID, &a.ContactID, &a.CompanyID, &a.Subject, &a.Notes,
		&a.AssigneeID, &dueAt, &completedAt, &a.CreatedAt, &a.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return Activity{}, ErrNotFound
	}
	if err != nil {
		return Activity{}, err
	}
	a.Kind = ActivityKind(kind)
	a.DueAt = ptrTime(dueAt)
	a.CompletedAt = ptrTime(completedAt)
	return a, nil
}

func scanTimelineEvent(row scanner) (TimelineEvent, error) {
	var e TimelineEvent
	var subjType, metaJSON string
	err := row.Scan(
		&e.ID, &e.TenantID, &subjType, &e.SubjectID, &e.ConversationID, &e.Kind, &e.Channel,
		&e.Title, &e.Body, &e.ActorID, &metaJSON, &e.OccurredAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return TimelineEvent{}, ErrNotFound
	}
	if err != nil {
		return TimelineEvent{}, err
	}
	e.SubjectType = SubjectType(subjType)
	_ = json.Unmarshal([]byte(metaJSON), &e.Metadata)
	return e, nil
}

func nullTime(t *time.Time) sql.NullTime {
	if t == nil {
		return sql.NullTime{}
	}
	return sql.NullTime{Time: t.UTC(), Valid: true}
}

func ptrTime(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
}
