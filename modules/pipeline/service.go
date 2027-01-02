package pipeline

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"maps"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

const defaultCurrency = "BRL"

// Option configures a Service.
type Option func(*Service)

// WithClock overrides the clock used for timestamps (defaults to time.Now().UTC()).
func WithClock(fn func() time.Time) Option {
	return func(s *Service) {
		if fn != nil {
			s.now = fn
		}
	}
}

// WithIDGenerator overrides the ID generator (receives a prefix such as "pip", "stg", or "dl").
func WithIDGenerator(fn func(prefix string) string) Option {
	return func(s *Service) {
		if fn != nil {
			s.newID = fn
		}
	}
}

// Service manages pipelines, stages, deals, transitions, and weighted summaries.
// All operations are fail-closed and require a valid tenant in ctx.
type Service struct {
	store Store
	now   func() time.Time
	newID func(prefix string) string
}

// NewService constructs a Service backed by store. If store is nil, NewMemoryStore() is used.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
		newID: defaultIDGenerator,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

func defaultIDGenerator(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func requireTenant(ctx context.Context) (string, error) {
	tenantID, ok := tenant.FromContext(ctx)
	if !ok {
		return "", tenant.ErrMissingTenant
	}
	return tenantID, nil
}

func actorIDFromContext(ctx context.Context) string {
	actor, ok := identity.FromContext(ctx)
	if !ok {
		return ""
	}
	return actor.ID
}

// CreatePipeline creates a new pipeline scoped to the tenant in ctx.
func (s *Service) CreatePipeline(ctx context.Context, in CreatePipelineInput) (Pipeline, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Pipeline{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Pipeline{}, ErrInvalidName
	}
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = defaultCurrency
	}
	p := Pipeline{
		ID:        s.newID("pip"),
		TenantID:  tenantID,
		Name:      name,
		Currency:  currency,
		CreatedAt: s.now().UTC(),
	}
	if err := s.store.SavePipeline(ctx, p); err != nil {
		return Pipeline{}, err
	}
	return p, nil
}

// AddStage adds a stage to an existing pipeline within the tenant in ctx.
func (s *Service) AddStage(ctx context.Context, in AddStageInput) (Stage, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Stage{}, err
	}
	if _, err := s.store.GetPipeline(ctx, tenantID, in.PipelineID); err != nil {
		return Stage{}, err
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return Stage{}, ErrInvalidName
	}
	if in.Position < 0 {
		return Stage{}, ErrInvalidPosition
	}
	if in.Probability < 0 || in.Probability > 100 {
		return Stage{}, ErrInvalidProbability
	}
	stg := Stage{
		ID:          s.newID("stg"),
		TenantID:    tenantID,
		PipelineID:  in.PipelineID,
		Name:        name,
		Position:    in.Position,
		Probability: in.Probability,
	}
	if err := s.store.SaveStage(ctx, stg); err != nil {
		return Stage{}, err
	}
	return stg, nil
}

// CreateDeal creates an open deal in the specified pipeline and stage within the tenant in ctx.
func (s *Service) CreateDeal(ctx context.Context, in CreateDealInput) (Deal, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Deal{}, err
	}
	pip, err := s.store.GetPipeline(ctx, tenantID, in.PipelineID)
	if err != nil {
		return Deal{}, err
	}
	stg, err := s.store.GetStage(ctx, tenantID, in.StageID)
	if err != nil {
		return Deal{}, err
	}
	if stg.PipelineID != pip.ID {
		return Deal{}, ErrStageMismatch
	}
	title := strings.TrimSpace(in.Title)
	if title == "" {
		return Deal{}, ErrInvalidTitle
	}
	if in.ValueCents < 0 {
		return Deal{}, ErrInvalidValue
	}
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if currency == "" {
		currency = pip.Currency
	}
	ownerID := strings.TrimSpace(in.OwnerID)
	if ownerID == "" {
		ownerID = actorIDFromContext(ctx)
	}
	now := s.now().UTC()
	deal := Deal{
		ID:         s.newID("dl"),
		TenantID:   tenantID,
		PipelineID: pip.ID,
		StageID:    stg.ID,
		Title:      title,
		ValueCents: in.ValueCents,
		Currency:   currency,
		Status:     StatusOpen,
		OwnerID:    ownerID,
		Metadata:   maps.Clone(in.Metadata),
		CreatedAt:  now,
		UpdatedAt:  now,
	}
	if err := s.store.SaveDeal(ctx, deal); err != nil {
		return Deal{}, err
	}
	return deal.Clone(), nil
}

// GetDeal retrieves a deal by ID within the tenant in ctx.
func (s *Service) GetDeal(ctx context.Context, dealID string) (Deal, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Deal{}, err
	}
	return s.store.GetDeal(ctx, tenantID, dealID)
}

// MoveStage moves an open deal to toStageID within the same pipeline and records a Transition.
// Returns ErrDealClosed if the deal is already won or lost.
func (s *Service) MoveStage(ctx context.Context, dealID, toStageID, note string) (Deal, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Deal{}, err
	}
	deal, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, err
	}
	if deal.Status != StatusOpen {
		return Deal{}, ErrDealClosed
	}
	toStage, err := s.store.GetStage(ctx, tenantID, toStageID)
	if err != nil {
		return Deal{}, err
	}
	if toStage.PipelineID != deal.PipelineID {
		return Deal{}, ErrStageMismatch
	}
	now := s.now().UTC()
	tr := Transition{
		FromStageID: deal.StageID,
		ToStageID:   toStage.ID,
		ActorID:     actorIDFromContext(ctx),
		Note:        strings.TrimSpace(note),
		MovedAt:     now,
	}
	deal.StageID = toStage.ID
	deal.History = append(deal.History, tr)
	deal.UpdatedAt = now
	if err := s.store.SaveDeal(ctx, deal); err != nil {
		return Deal{}, err
	}
	return deal.Clone(), nil
}

// Win marks an open deal as won and records a closing Transition.
// Returns ErrDealClosed if the deal is already closed.
func (s *Service) Win(ctx context.Context, dealID, note string) (Deal, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Deal{}, err
	}
	deal, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, err
	}
	if deal.Status != StatusOpen {
		return Deal{}, ErrDealClosed
	}
	now := s.now().UTC()
	closedAt := now
	tr := Transition{
		FromStageID: deal.StageID,
		ToStageID:   deal.StageID,
		ActorID:     actorIDFromContext(ctx),
		Note:        strings.TrimSpace(note),
		MovedAt:     now,
	}
	deal.Status = StatusWon
	deal.ClosedAt = &closedAt
	deal.History = append(deal.History, tr)
	deal.UpdatedAt = now
	if err := s.store.SaveDeal(ctx, deal); err != nil {
		return Deal{}, err
	}
	return deal.Clone(), nil
}

// Lose marks an open deal as lost with reason and records a closing Transition.
// Returns ErrDealClosed if the deal is already closed.
func (s *Service) Lose(ctx context.Context, dealID, reason string) (Deal, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Deal{}, err
	}
	deal, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, err
	}
	if deal.Status != StatusOpen {
		return Deal{}, ErrDealClosed
	}
	now := s.now().UTC()
	closedAt := now
	trimmedReason := strings.TrimSpace(reason)
	tr := Transition{
		FromStageID: deal.StageID,
		ToStageID:   deal.StageID,
		ActorID:     actorIDFromContext(ctx),
		Note:        trimmedReason,
		MovedAt:     now,
	}
	deal.Status = StatusLost
	deal.LostReason = trimmedReason
	deal.ClosedAt = &closedAt
	deal.History = append(deal.History, tr)
	deal.UpdatedAt = now
	if err := s.store.SaveDeal(ctx, deal); err != nil {
		return Deal{}, err
	}
	return deal.Clone(), nil
}

// Summary computes exact cent-based metrics for a pipeline using integer arithmetic only.
// WeightedValueCents for each open deal is (deal.ValueCents * int64(stage.Probability)) / 100.
func (s *Service) Summary(ctx context.Context, pipelineID string) (Summary, error) {
	tenantID, err := requireTenant(ctx)
	if err != nil {
		return Summary{}, err
	}
	if _, err := s.store.GetPipeline(ctx, tenantID, pipelineID); err != nil {
		return Summary{}, err
	}
	stages, err := s.store.ListStages(ctx, tenantID, pipelineID)
	if err != nil {
		return Summary{}, err
	}
	deals, err := s.store.ListDeals(ctx, tenantID, pipelineID)
	if err != nil {
		return Summary{}, err
	}

	stageIndex := make(map[string]int, len(stages))
	byStage := make([]StageSummary, len(stages))
	for i, stg := range stages {
		stageIndex[stg.ID] = i
		byStage[i] = StageSummary{
			StageID:     stg.ID,
			StageName:   stg.Name,
			Position:    stg.Position,
			Probability: stg.Probability,
		}
	}

	summary := Summary{
		PipelineID: pipelineID,
		ByStage:    byStage,
	}

	for _, d := range deals {
		switch d.Status {
		case StatusOpen:
			summary.OpenCount++
			summary.OpenValueCents += d.ValueCents
			if idx, ok := stageIndex[d.StageID]; ok {
				weighted := (d.ValueCents * int64(byStage[idx].Probability)) / 100
				byStage[idx].OpenCount++
				byStage[idx].OpenValueCents += d.ValueCents
				byStage[idx].WeightedValueCents += weighted
				summary.WeightedValueCents += weighted
			}
		case StatusWon:
			summary.WonCount++
			summary.WonValueCents += d.ValueCents
		case StatusLost:
			summary.LostCount++
		}
	}

	return summary, nil
}
