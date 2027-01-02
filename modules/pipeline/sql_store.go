package pipeline

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// ErrNilDB is returned when NewSQLStore is called with a nil *sql.DB.
var ErrNilDB = errors.New("pipeline: sql db is nil")

var _ Store = (*SQLStore)(nil)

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

// SavePipeline stores or updates a pipeline inside its tenant partition.
func (s *SQLStore) SavePipeline(ctx context.Context, p Pipeline) error {
	if err := tenant.Validate(p.TenantID); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE pipelines
		SET name = ?, currency = ?, created_at = ?
		WHERE tenant_id = ? AND id = ?
	`), p.Name, p.Currency, p.CreatedAt, p.TenantID, p.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n > 0 {
		return nil
	}
	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO pipelines (id, tenant_id, name, currency, created_at)
		VALUES (?, ?, ?, ?, ?)
	`), p.ID, p.TenantID, p.Name, p.Currency, p.CreatedAt)
	return err
}

// GetPipeline retrieves a pipeline by ID within tenantID.
func (s *SQLStore) GetPipeline(ctx context.Context, tenantID, pipelineID string) (Pipeline, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return Pipeline{}, err
	}
	var p Pipeline
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, name, currency, created_at
		FROM pipelines
		WHERE tenant_id = ? AND id = ?
	`), tenantID, pipelineID).Scan(&p.ID, &p.TenantID, &p.Name, &p.Currency, &p.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Pipeline{}, ErrPipelineNotFound
		}
		return Pipeline{}, err
	}
	return p, nil
}

// ListPipelines returns all pipelines for tenantID sorted by CreatedAt then ID.
func (s *SQLStore) ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, name, currency, created_at
		FROM pipelines
		WHERE tenant_id = ?
		ORDER BY created_at ASC, id ASC
	`), tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Pipeline
	for rows.Next() {
		var p Pipeline
		if err := rows.Scan(&p.ID, &p.TenantID, &p.Name, &p.Currency, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SaveStage stores or updates a stage inside its tenant partition.
func (s *SQLStore) SaveStage(ctx context.Context, st Stage) error {
	if err := tenant.Validate(st.TenantID); err != nil {
		return err
	}
	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE pipeline_stages
		SET pipeline_id = ?, name = ?, position = ?, probability = ?
		WHERE tenant_id = ? AND id = ?
	`), st.PipelineID, st.Name, st.Position, st.Probability, st.TenantID, st.ID)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n > 0 {
		return nil
	}
	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO pipeline_stages (id, tenant_id, pipeline_id, name, position, probability)
		VALUES (?, ?, ?, ?, ?, ?)
	`), st.ID, st.TenantID, st.PipelineID, st.Name, st.Position, st.Probability)
	return err
}

// GetStage retrieves a stage by ID within tenantID.
func (s *SQLStore) GetStage(ctx context.Context, tenantID, stageID string) (Stage, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return Stage{}, err
	}
	var st Stage
	err := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, pipeline_id, name, position, probability
		FROM pipeline_stages
		WHERE tenant_id = ? AND id = ?
	`), tenantID, stageID).Scan(&st.ID, &st.TenantID, &st.PipelineID, &st.Name, &st.Position, &st.Probability)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Stage{}, ErrStageNotFound
		}
		return Stage{}, err
	}
	return st, nil
}

// ListStages returns all stages of pipelineID within tenantID sorted by Position then ID.
func (s *SQLStore) ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, pipeline_id, name, position, probability
		FROM pipeline_stages
		WHERE tenant_id = ? AND pipeline_id = ?
		ORDER BY position ASC, id ASC
	`), tenantID, pipelineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Stage
	for rows.Next() {
		var st Stage
		if err := rows.Scan(&st.ID, &st.TenantID, &st.PipelineID, &st.Name, &st.Position, &st.Probability); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

// SaveDeal stores or updates a deal inside its tenant partition.
func (s *SQLStore) SaveDeal(ctx context.Context, d Deal) error {
	if err := tenant.Validate(d.TenantID); err != nil {
		return err
	}
	historyJSON, err := json.Marshal(d.History)
	if err != nil {
		return fmt.Errorf("pipeline: marshal history: %w", err)
	}
	metadataJSON, err := json.Marshal(d.Metadata)
	if err != nil {
		return fmt.Errorf("pipeline: marshal metadata: %w", err)
	}

	res, err := s.db.ExecContext(ctx, s.q(`
		UPDATE pipeline_deals
		SET pipeline_id = ?, stage_id = ?, title = ?, value_cents = ?, currency = ?,
		    status = ?, owner_id = ?, lost_reason = ?, closed_at = ?,
		    history_json = ?, metadata_json = ?, updated_at = ?
		WHERE tenant_id = ? AND id = ?
	`),
		d.PipelineID, d.StageID, d.Title, d.ValueCents, d.Currency,
		string(d.Status), d.OwnerID, d.LostReason, d.ClosedAt,
		string(historyJSON), string(metadataJSON), d.UpdatedAt,
		d.TenantID, d.ID,
	)
	if err != nil {
		return err
	}
	if n, err := res.RowsAffected(); err == nil && n > 0 {
		return nil
	}

	_, err = s.db.ExecContext(ctx, s.q(`
		INSERT INTO pipeline_deals (
			id, tenant_id, pipeline_id, stage_id, title, value_cents, currency,
			status, owner_id, lost_reason, closed_at, history_json, metadata_json,
			created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`),
		d.ID, d.TenantID, d.PipelineID, d.StageID, d.Title, d.ValueCents, d.Currency,
		string(d.Status), d.OwnerID, d.LostReason, d.ClosedAt, string(historyJSON), string(metadataJSON),
		d.CreatedAt, d.UpdatedAt,
	)
	return err
}

// GetDeal retrieves a deal by ID within tenantID.
func (s *SQLStore) GetDeal(ctx context.Context, tenantID, dealID string) (Deal, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return Deal{}, err
	}
	row := s.db.QueryRowContext(ctx, s.q(`
		SELECT id, tenant_id, pipeline_id, stage_id, title, value_cents, currency,
		       status, owner_id, lost_reason, closed_at, history_json, metadata_json,
		       created_at, updated_at
		FROM pipeline_deals
		WHERE tenant_id = ? AND id = ?
	`), tenantID, dealID)
	d, err := scanDeal(row)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return Deal{}, ErrDealNotFound
		}
		return Deal{}, err
	}
	return d, nil
}

// ListDeals returns all deals for pipelineID within tenantID sorted by CreatedAt then ID.
func (s *SQLStore) ListDeals(ctx context.Context, tenantID, pipelineID string) ([]Deal, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx, s.q(`
		SELECT id, tenant_id, pipeline_id, stage_id, title, value_cents, currency,
		       status, owner_id, lost_reason, closed_at, history_json, metadata_json,
		       created_at, updated_at
		FROM pipeline_deals
		WHERE tenant_id = ? AND pipeline_id = ?
		ORDER BY created_at ASC, id ASC
	`), tenantID, pipelineID)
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
		out = append(out, d)
	}
	return out, rows.Err()
}

type sqlScanner interface {
	Scan(dest ...any) error
}

func scanDeal(sc sqlScanner) (Deal, error) {
	var d Deal
	var status string
	var closedAt sql.NullTime
	var historyJSON, metadataJSON string
	err := sc.Scan(
		&d.ID, &d.TenantID, &d.PipelineID, &d.StageID, &d.Title, &d.ValueCents, &d.Currency,
		&status, &d.OwnerID, &d.LostReason, &closedAt, &historyJSON, &metadataJSON,
		&d.CreatedAt, &d.UpdatedAt,
	)
	if err != nil {
		return Deal{}, err
	}
	d.Status = DealStatus(status)
	if closedAt.Valid {
		t := closedAt.Time
		d.ClosedAt = &t
	}
	if historyJSON != "" && historyJSON != "null" && historyJSON != "[]" {
		_ = json.Unmarshal([]byte(historyJSON), &d.History)
	}
	if metadataJSON != "" && metadataJSON != "null" && metadataJSON != "{}" {
		_ = json.Unmarshal([]byte(metadataJSON), &d.Metadata)
	}
	return d, nil
}
