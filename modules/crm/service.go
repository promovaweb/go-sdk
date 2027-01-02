package crm

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

// Option configures a Service.
type Option func(*Service)

// WithEventBus attaches an event bus to publish CRM domain events.
func WithEventBus(bus *events.Bus) Option {
	return func(s *Service) {
		s.bus = bus
	}
}

// WithClock overrides the clock used by Service (useful for deterministic tests).
func WithClock(clock func() time.Time) Option {
	return func(s *Service) {
		if clock != nil {
			s.now = clock
		}
	}
}

// Service implements the fail-closed multi-tenant commercial CRM business logic.
type Service struct {
	store Store
	bus   *events.Bus
	now   func() time.Time
}

// NewService constructs a CRM Service backed by store.
// If store is nil, an in-memory store is created automatically.
func NewService(store Store, opts ...Option) *Service {
	if store == nil {
		store = NewMemoryStore()
	}
	s := &Service{
		store: store,
		now:   func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// --- Companies ---

// CreateCompany creates a new company for the active tenant.
func (s *Service) CreateCompany(ctx context.Context, c Company) (Company, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Company{}, err
	}
	c.Name = strings.TrimSpace(c.Name)
	if c.Name == "" {
		return Company{}, fmt.Errorf("%w: company name is required", ErrInvalidInput)
	}
	now := s.now()
	if c.ID == "" {
		c.ID = newID("cmp")
	}
	c.TenantID = tenantID
	if c.OwnerID == "" {
		c.OwnerID = actorID(ctx)
	}
	c.CreatedAt = now
	c.UpdatedAt = now

	if err := s.store.SaveCompany(ctx, c); err != nil {
		return Company{}, err
	}
	s.publish(ctx, TopicCompanyCreated, c)
	return c.Clone(), nil
}

// GetCompany retrieves a company by ID for the active tenant.
func (s *Service) GetCompany(ctx context.Context, id string) (Company, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Company{}, err
	}
	return s.store.GetCompany(ctx, tenantID, id)
}

// UpdateCompany updates an existing company for the active tenant.
func (s *Service) UpdateCompany(ctx context.Context, c Company) (Company, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Company{}, err
	}
	if strings.TrimSpace(c.ID) == "" {
		return Company{}, fmt.Errorf("%w: company id is required", ErrInvalidInput)
	}
	existing, err := s.store.GetCompany(ctx, tenantID, c.ID)
	if err != nil {
		return Company{}, err
	}
	if strings.TrimSpace(c.Name) == "" {
		c.Name = existing.Name
	}
	c.TenantID = tenantID
	c.CreatedAt = existing.CreatedAt
	c.UpdatedAt = s.now()

	if err := s.store.SaveCompany(ctx, c); err != nil {
		return Company{}, err
	}
	s.publish(ctx, TopicCompanyUpdated, c)
	return c.Clone(), nil
}

// ListCompanies lists companies for the active tenant matching filter.
func (s *Service) ListCompanies(ctx context.Context, filter CompanyFilter) ([]Company, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListCompanies(ctx, tenantID, filter)
}

// LinkContact associates a contactID with a company without duplicates.
func (s *Service) LinkContact(ctx context.Context, companyID, contactID string) (Company, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Company{}, err
	}
	contactID = strings.TrimSpace(contactID)
	if contactID == "" {
		return Company{}, fmt.Errorf("%w: contact id is required", ErrInvalidInput)
	}
	c, err := s.store.GetCompany(ctx, tenantID, companyID)
	if err != nil {
		return Company{}, err
	}
	if !slices.Contains(c.ContactIDs, contactID) {
		c.ContactIDs = append(c.ContactIDs, contactID)
		c.UpdatedAt = s.now()
		if err := s.store.SaveCompany(ctx, c); err != nil {
			return Company{}, err
		}
		s.publish(ctx, TopicCompanyUpdated, c)
	}
	return c.Clone(), nil
}

// --- Pipelines & Stages ---

// CreatePipeline creates a commercial pipeline for the active tenant.
func (s *Service) CreatePipeline(ctx context.Context, p Pipeline) (Pipeline, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Pipeline{}, err
	}
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" {
		return Pipeline{}, fmt.Errorf("%w: pipeline name is required", ErrInvalidInput)
	}
	now := s.now()
	if p.ID == "" {
		p.ID = newID("pip")
	}
	if strings.TrimSpace(p.Currency) == "" {
		p.Currency = "BRL"
	}
	p.TenantID = tenantID
	p.CreatedAt = now
	p.UpdatedAt = now

	if err := s.store.SavePipeline(ctx, p); err != nil {
		return Pipeline{}, err
	}
	s.publish(ctx, TopicPipelineCreated, p)
	return s.store.GetPipeline(ctx, tenantID, p.ID)
}

// AddStage adds a stage to an existing pipeline for the active tenant.
func (s *Service) AddStage(ctx context.Context, st Stage) (Stage, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Stage{}, err
	}
	st.Name = strings.TrimSpace(st.Name)
	if st.PipelineID == "" || st.Name == "" {
		return Stage{}, fmt.Errorf("%w: pipeline_id and stage name are required", ErrInvalidInput)
	}
	if st.Probability < 0 || st.Probability > 100 {
		return Stage{}, fmt.Errorf("%w: probability must be between 0 and 100", ErrInvalidInput)
	}
	if st.RottenDays < 0 {
		return Stage{}, fmt.Errorf("%w: rotten_days must be >= 0", ErrInvalidInput)
	}
	if _, err := s.store.GetPipeline(ctx, tenantID, st.PipelineID); err != nil {
		return Stage{}, err
	}
	if st.Kind == "" {
		st.Kind = StageOpen
	}
	if st.Kind != StageOpen && st.Kind != StageWon && st.Kind != StageLost {
		return Stage{}, fmt.Errorf("%w: invalid stage kind %q", ErrInvalidInput, st.Kind)
	}
	if st.ID == "" {
		st.ID = newID("stg")
	}
	st.TenantID = tenantID
	st.CreatedAt = s.now()

	if err := s.store.SaveStage(ctx, st); err != nil {
		return Stage{}, err
	}
	s.publish(ctx, TopicStageAdded, st)
	return st, nil
}

// ListPipelines lists all pipelines (with their ordered stages) for the active tenant.
func (s *Service) ListPipelines(ctx context.Context) ([]Pipeline, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListPipelines(ctx, tenantID)
}

// --- Deals ---

// CreateDeal creates a new commercial deal in a pipeline stage.
func (s *Service) CreateDeal(ctx context.Context, d Deal) (Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, err
	}
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" || d.PipelineID == "" || d.StageID == "" {
		return Deal{}, fmt.Errorf("%w: title, pipeline_id and stage_id are required", ErrInvalidInput)
	}
	if d.ValueCents < 0 {
		return Deal{}, fmt.Errorf("%w: value_cents must be >= 0", ErrInvalidInput)
	}
	pip, err := s.store.GetPipeline(ctx, tenantID, d.PipelineID)
	if err != nil {
		return Deal{}, err
	}
	st, err := s.store.GetStage(ctx, tenantID, d.StageID)
	if err != nil {
		return Deal{}, err
	}
	if st.PipelineID != pip.ID {
		return Deal{}, fmt.Errorf("%w: stage does not belong to pipeline", ErrInvalidInput)
	}

	now := s.now()
	if d.ID == "" {
		d.ID = newID("dl")
	}
	d.TenantID = tenantID
	if strings.TrimSpace(d.Currency) == "" {
		d.Currency = pip.Currency
	}
	if d.Priority == "" {
		d.Priority = PriorityMedium
	}
	if d.OwnerID == "" {
		d.OwnerID = actorID(ctx)
	}
	d.StageEnteredAt = now
	d.CreatedAt = now
	d.UpdatedAt = now

	if err := s.store.SaveDeal(ctx, d); err != nil {
		return Deal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   d.ID,
		Kind:        "deal.created",
		Title:       fmt.Sprintf("Deal criado: %s", d.Title),
		ActorID:     actorID(ctx),
		Metadata:    map[string]any{"pipeline_id": d.PipelineID, "stage_id": d.StageID, "value_cents": d.ValueCents},
		OccurredAt:  now,
	})
	s.publish(ctx, TopicDealCreated, d)
	return d.Clone(), nil
}

// GetDeal retrieves a deal by ID for the active tenant.
func (s *Service) GetDeal(ctx context.Context, id string) (Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, err
	}
	return s.store.GetDeal(ctx, tenantID, id)
}

// UpdateDeal updates mutable fields of an existing deal.
func (s *Service) UpdateDeal(ctx context.Context, d Deal) (Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, err
	}
	if strings.TrimSpace(d.ID) == "" {
		return Deal{}, fmt.Errorf("%w: deal id is required", ErrInvalidInput)
	}
	if d.ValueCents < 0 {
		return Deal{}, fmt.Errorf("%w: value_cents must be >= 0", ErrInvalidInput)
	}
	existing, err := s.store.GetDeal(ctx, tenantID, d.ID)
	if err != nil {
		return Deal{}, err
	}
	if strings.TrimSpace(d.Title) == "" {
		d.Title = existing.Title
	}
	if d.PipelineID == "" {
		d.PipelineID = existing.PipelineID
	}
	if d.StageID == "" {
		d.StageID = existing.StageID
	}
	if d.Currency == "" {
		d.Currency = existing.Currency
	}
	d.TenantID = tenantID
	d.StageEnteredAt = existing.StageEnteredAt
	d.CreatedAt = existing.CreatedAt
	d.UpdatedAt = s.now()

	if err := s.store.SaveDeal(ctx, d); err != nil {
		return Deal{}, err
	}
	s.publish(ctx, TopicDealUpdated, d)
	return d.Clone(), nil
}

// ListDeals lists deals for the active tenant matching filter.
func (s *Service) ListDeals(ctx context.Context, filter DealFilter) ([]Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListDeals(ctx, tenantID, filter)
}

// LinkConversation links a chat ConversationID to a deal without duplicates.
func (s *Service) LinkConversation(ctx context.Context, dealID, conversationID string) (Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, err
	}
	conversationID = strings.TrimSpace(conversationID)
	if conversationID == "" {
		return Deal{}, fmt.Errorf("%w: conversation_id is required", ErrInvalidInput)
	}
	d, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, err
	}
	if !slices.Contains(d.ConversationIDs, conversationID) {
		d.ConversationIDs = append(d.ConversationIDs, conversationID)
		d.UpdatedAt = s.now()
		if err := s.store.SaveDeal(ctx, d); err != nil {
			return Deal{}, err
		}
		_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
			SubjectType:    SubjectDeal,
			SubjectID:      d.ID,
			ConversationID: conversationID,
			Kind:           "deal.conversation_linked",
			Channel:        "chat",
			Title:          "Conversa vinculada ao deal",
			ActorID:        actorID(ctx),
			OccurredAt:     d.UpdatedAt,
		})
		s.publish(ctx, TopicDealUpdated, d)
	}
	return d.Clone(), nil
}

// MoveStage moves a deal to another stage within the same pipeline, recording a
// StageTransition with DurationInPreviousStage and a TimelineEvent.
func (s *Service) MoveStage(ctx context.Context, dealID, toStageID string) (Deal, StageTransition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, StageTransition{}, err
	}
	d, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, StageTransition{}, err
	}
	targetStage, err := s.store.GetStage(ctx, tenantID, toStageID)
	if err != nil {
		return Deal{}, StageTransition{}, err
	}
	if targetStage.PipelineID != d.PipelineID {
		return Deal{}, StageTransition{}, fmt.Errorf("%w: target stage belongs to another pipeline; use MoveToPipeline", ErrInvalidInput)
	}

	now := s.now()
	dur := now.Sub(d.StageEnteredAt)
	if dur < 0 {
		dur = 0
	}
	tr := StageTransition{
		ID:                      newID("trn"),
		TenantID:                tenantID,
		DealID:                  d.ID,
		FromPipelineID:          d.PipelineID,
		FromStageID:             d.StageID,
		ToPipelineID:            d.PipelineID,
		ToStageID:               targetStage.ID,
		ActorID:                 actorID(ctx),
		DurationInPreviousStage: dur,
		OccurredAt:              now,
	}

	d.StageID = targetStage.ID
	d.StageEnteredAt = now
	d.UpdatedAt = now
	if targetStage.Kind == StageWon && d.WonAt == nil {
		t := now
		d.WonAt = &t
		d.LostAt = nil
	} else if targetStage.Kind == StageLost && d.LostAt == nil {
		t := now
		d.LostAt = &t
		d.WonAt = nil
	}

	if err := s.store.SaveDeal(ctx, d); err != nil {
		return Deal{}, StageTransition{}, err
	}
	if err := s.store.SaveStageTransition(ctx, tr); err != nil {
		return Deal{}, StageTransition{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   d.ID,
		Kind:        "deal.stage_moved",
		Title:       fmt.Sprintf("Estágio alterado para %s", targetStage.Name),
		ActorID:     tr.ActorID,
		Metadata: map[string]any{
			"from_stage_id": tr.FromStageID,
			"to_stage_id":   tr.ToStageID,
			"duration_ms":   tr.DurationInPreviousStage.Milliseconds(),
		},
		OccurredAt: now,
	})
	s.publish(ctx, TopicDealStageMoved, tr)
	return d.Clone(), tr, nil
}

// MoveToPipeline moves an existing deal to a different pipeline and stage,
// recording a StageTransition and a TimelineEvent.
func (s *Service) MoveToPipeline(ctx context.Context, dealID, toPipelineID, toStageID string) (Deal, StageTransition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, StageTransition{}, err
	}
	d, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, StageTransition{}, err
	}
	pip, err := s.store.GetPipeline(ctx, tenantID, toPipelineID)
	if err != nil {
		return Deal{}, StageTransition{}, err
	}
	st, err := s.store.GetStage(ctx, tenantID, toStageID)
	if err != nil {
		return Deal{}, StageTransition{}, err
	}
	if st.PipelineID != pip.ID {
		return Deal{}, StageTransition{}, fmt.Errorf("%w: target stage does not belong to target pipeline", ErrInvalidInput)
	}

	now := s.now()
	dur := now.Sub(d.StageEnteredAt)
	if dur < 0 {
		dur = 0
	}
	tr := StageTransition{
		ID:                      newID("trn"),
		TenantID:                tenantID,
		DealID:                  d.ID,
		FromPipelineID:          d.PipelineID,
		FromStageID:             d.StageID,
		ToPipelineID:            pip.ID,
		ToStageID:               st.ID,
		ActorID:                 actorID(ctx),
		DurationInPreviousStage: dur,
		OccurredAt:              now,
	}

	d.PipelineID = pip.ID
	d.StageID = st.ID
	d.StageEnteredAt = now
	d.UpdatedAt = now

	if err := s.store.SaveDeal(ctx, d); err != nil {
		return Deal{}, StageTransition{}, err
	}
	if err := s.store.SaveStageTransition(ctx, tr); err != nil {
		return Deal{}, StageTransition{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   d.ID,
		Kind:        "deal.pipeline_moved",
		Title:       fmt.Sprintf("Deal movido para funil %s (%s)", pip.Name, st.Name),
		ActorID:     tr.ActorID,
		Metadata: map[string]any{
			"from_pipeline_id": tr.FromPipelineID,
			"to_pipeline_id":   tr.ToPipelineID,
			"to_stage_id":      tr.ToStageID,
		},
		OccurredAt: now,
	})
	s.publish(ctx, TopicDealPipelineMoved, tr)
	return d.Clone(), tr, nil
}

// CloneToPipeline clones an existing deal into another pipeline and stage
// (e.g., cloning a won Sales deal into an Onboarding pipeline).
func (s *Service) CloneToPipeline(ctx context.Context, dealID, toPipelineID, toStageID string) (Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, err
	}
	src, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, err
	}
	pip, err := s.store.GetPipeline(ctx, tenantID, toPipelineID)
	if err != nil {
		return Deal{}, err
	}
	st, err := s.store.GetStage(ctx, tenantID, toStageID)
	if err != nil {
		return Deal{}, err
	}
	if st.PipelineID != pip.ID {
		return Deal{}, fmt.Errorf("%w: target stage does not belong to target pipeline", ErrInvalidInput)
	}

	now := s.now()
	cloned := src.Clone()
	cloned.ID = newID("dl")
	cloned.PipelineID = pip.ID
	cloned.StageID = st.ID
	cloned.WonAt = nil
	cloned.LostAt = nil
	cloned.LostReason = ""
	cloned.StageEnteredAt = now
	cloned.CreatedAt = now
	cloned.UpdatedAt = now
	if cloned.CustomFields == nil {
		cloned.CustomFields = make(map[string]any)
	}
	cloned.CustomFields["cloned_from_deal_id"] = src.ID

	if err := s.store.SaveDeal(ctx, cloned); err != nil {
		return Deal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   cloned.ID,
		Kind:        "deal.cloned",
		Title:       fmt.Sprintf("Deal clonado para funil %s (%s)", pip.Name, st.Name),
		ActorID:     actorID(ctx),
		Metadata:    map[string]any{"source_deal_id": src.ID, "to_pipeline_id": pip.ID, "to_stage_id": st.ID},
		OccurredAt:  now,
	})
	s.publish(ctx, TopicDealCloned, cloned)
	return cloned.Clone(), nil
}

// MarkWon marks a deal as won. If the pipeline has a StageWon stage, the deal is
// moved into it automatically and a StageTransition is recorded.
func (s *Service) MarkWon(ctx context.Context, dealID string) (Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, err
	}
	d, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, err
	}
	now := s.now()
	stages, err := s.store.ListStages(ctx, tenantID, d.PipelineID)
	if err != nil {
		return Deal{}, err
	}
	for _, st := range stages {
		if st.Kind == StageWon && d.StageID != st.ID {
			dur := now.Sub(d.StageEnteredAt)
			if dur < 0 {
				dur = 0
			}
			_ = s.store.SaveStageTransition(ctx, StageTransition{
				ID:                      newID("trn"),
				TenantID:                tenantID,
				DealID:                  d.ID,
				FromPipelineID:          d.PipelineID,
				FromStageID:             d.StageID,
				ToPipelineID:            d.PipelineID,
				ToStageID:               st.ID,
				ActorID:                 actorID(ctx),
				DurationInPreviousStage: dur,
				OccurredAt:              now,
			})
			d.StageID = st.ID
			d.StageEnteredAt = now
			break
		}
	}
	t := now
	d.WonAt = &t
	d.LostAt = nil
	d.LostReason = ""
	d.UpdatedAt = now

	if err := s.store.SaveDeal(ctx, d); err != nil {
		return Deal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   d.ID,
		Kind:        "deal.won",
		Title:       fmt.Sprintf("Deal ganho: %s", d.Title),
		ActorID:     actorID(ctx),
		Metadata:    map[string]any{"value_cents": d.ValueCents},
		OccurredAt:  now,
	})
	s.publish(ctx, TopicDealWon, d)
	return d.Clone(), nil
}

// MarkLost marks a deal as lost with an optional reason. If the pipeline has a
// StageLost stage, the deal is moved into it automatically.
func (s *Service) MarkLost(ctx context.Context, dealID, reason string) (Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Deal{}, err
	}
	d, err := s.store.GetDeal(ctx, tenantID, dealID)
	if err != nil {
		return Deal{}, err
	}
	now := s.now()
	stages, err := s.store.ListStages(ctx, tenantID, d.PipelineID)
	if err != nil {
		return Deal{}, err
	}
	for _, st := range stages {
		if st.Kind == StageLost && d.StageID != st.ID {
			dur := now.Sub(d.StageEnteredAt)
			if dur < 0 {
				dur = 0
			}
			_ = s.store.SaveStageTransition(ctx, StageTransition{
				ID:                      newID("trn"),
				TenantID:                tenantID,
				DealID:                  d.ID,
				FromPipelineID:          d.PipelineID,
				FromStageID:             d.StageID,
				ToPipelineID:            d.PipelineID,
				ToStageID:               st.ID,
				ActorID:                 actorID(ctx),
				DurationInPreviousStage: dur,
				OccurredAt:              now,
			})
			d.StageID = st.ID
			d.StageEnteredAt = now
			break
		}
	}
	t := now
	d.LostAt = &t
	d.WonAt = nil
	d.LostReason = strings.TrimSpace(reason)
	d.UpdatedAt = now

	if err := s.store.SaveDeal(ctx, d); err != nil {
		return Deal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   d.ID,
		Kind:        "deal.lost",
		Title:       fmt.Sprintf("Deal perdido: %s", d.Title),
		Body:        d.LostReason,
		ActorID:     actorID(ctx),
		OccurredAt:  now,
	})
	s.publish(ctx, TopicDealLost, d)
	return d.Clone(), nil
}

// ListRottenDeals returns open deals in pipelineID that have remained in their
// current stage for at least stage.RottenDays days.
func (s *Service) ListRottenDeals(ctx context.Context, pipelineID string) ([]Deal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	stages, err := s.store.ListStages(ctx, tenantID, pipelineID)
	if err != nil {
		return nil, err
	}
	stageMap := make(map[string]Stage, len(stages))
	for _, st := range stages {
		stageMap[st.ID] = st
	}
	deals, err := s.store.ListDeals(ctx, tenantID, DealFilter{
		PipelineID: pipelineID,
		OnlyOpen:   true,
	})
	if err != nil {
		return nil, err
	}
	now := s.now()
	var rotten []Deal
	for _, d := range deals {
		st, ok := stageMap[d.StageID]
		if !ok || st.Kind != StageOpen || st.RottenDays <= 0 {
			continue
		}
		if now.Sub(d.StageEnteredAt) >= time.Duration(st.RottenDays)*24*time.Hour {
			rotten = append(rotten, d)
		}
	}
	return rotten, nil
}

// ListStageTransitions returns the transition history for a deal.
func (s *Service) ListStageTransitions(ctx context.Context, dealID string) ([]StageTransition, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListStageTransitions(ctx, tenantID, dealID)
}

// --- Proposals ---

// CreateProposal creates a new commercial proposal for a deal, assigning a
// sequential PROP-AAAA-00001 number and calculating all totals in int64 cents.
func (s *Service) CreateProposal(ctx context.Context, p Proposal) (Proposal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Proposal{}, err
	}
	if strings.TrimSpace(p.DealID) == "" {
		return Proposal{}, fmt.Errorf("%w: deal_id is required", ErrInvalidInput)
	}
	if len(p.Items) == 0 {
		return Proposal{}, fmt.Errorf("%w: proposal must contain at least one item", ErrInvalidInput)
	}
	deal, err := s.store.GetDeal(ctx, tenantID, p.DealID)
	if err != nil {
		return Proposal{}, err
	}

	existing, err := s.store.ListProposals(ctx, tenantID, deal.ID)
	if err != nil {
		return Proposal{}, err
	}

	now := s.now()
	num, err := s.store.NextProposalNumber(ctx, tenantID, now.Year())
	if err != nil {
		return Proposal{}, err
	}

	var subtotal int64
	items := make([]ProposalItem, len(p.Items))
	for i, it := range p.Items {
		if it.Quantity <= 0 || it.UnitPriceCents < 0 || it.DiscountCents < 0 {
			return Proposal{}, fmt.Errorf("%w: invalid proposal item at index %d", ErrInvalidInput, i)
		}
		lineTotal := it.Quantity*it.UnitPriceCents - it.DiscountCents
		if lineTotal < 0 {
			lineTotal = 0
		}
		it.TotalCents = lineTotal
		items[i] = it
		subtotal += lineTotal
	}
	if p.DiscountCents < 0 {
		return Proposal{}, fmt.Errorf("%w: proposal discount_cents must be >= 0", ErrInvalidInput)
	}
	total := subtotal - p.DiscountCents
	if total < 0 {
		total = 0
	}

	if p.ID == "" {
		p.ID = newID("prp")
	}
	p.TenantID = tenantID
	p.Number = num
	p.Version = len(existing) + 1
	p.Status = ProposalDraft
	p.Items = items
	p.SubtotalCents = subtotal
	p.TotalCents = total
	if strings.TrimSpace(p.Currency) == "" {
		p.Currency = deal.Currency
	}
	if p.PublicToken == "" {
		p.PublicToken = newToken()
	}
	p.CreatedAt = now
	p.UpdatedAt = now

	if err := s.store.SaveProposal(ctx, p); err != nil {
		return Proposal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   deal.ID,
		Kind:        "proposal.created",
		Title:       fmt.Sprintf("Proposta %s criada", p.Number),
		ActorID:     actorID(ctx),
		Metadata:    map[string]any{"proposal_id": p.ID, "total_cents": p.TotalCents},
		OccurredAt:  now,
	})
	s.publish(ctx, TopicProposalCreated, p)
	return p.Clone(), nil
}

// SendProposal marks a draft proposal as sent.
func (s *Service) SendProposal(ctx context.Context, proposalID string) (Proposal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Proposal{}, err
	}
	p, err := s.store.GetProposal(ctx, tenantID, proposalID)
	if err != nil {
		return Proposal{}, err
	}
	if p.Status != ProposalDraft && p.Status != ProposalSent {
		return Proposal{}, fmt.Errorf("%w: cannot send proposal in status %s", ErrInvalidState, p.Status)
	}
	now := s.now()
	p.Status = ProposalSent
	p.UpdatedAt = now
	if err := s.store.SaveProposal(ctx, p); err != nil {
		return Proposal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   p.DealID,
		Kind:        "proposal.sent",
		Title:       fmt.Sprintf("Proposta %s enviada", p.Number),
		ActorID:     actorID(ctx),
		OccurredAt:  now,
	})
	s.publish(ctx, TopicProposalSent, p)
	return p.Clone(), nil
}

// RecordProposalView records that a prospect viewed the proposal.
func (s *Service) RecordProposalView(ctx context.Context, proposalID string) (Proposal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Proposal{}, err
	}
	p, err := s.store.GetProposal(ctx, tenantID, proposalID)
	if err != nil {
		return Proposal{}, err
	}
	now := s.now()
	if p.Status == ProposalSent {
		p.Status = ProposalViewed
	}
	if p.ViewedAt == nil {
		t := now
		p.ViewedAt = &t
	}
	p.UpdatedAt = now
	if err := s.store.SaveProposal(ctx, p); err != nil {
		return Proposal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   p.DealID,
		Kind:        "proposal.viewed",
		Title:       fmt.Sprintf("Proposta %s visualizada", p.Number),
		OccurredAt:  now,
	})
	s.publish(ctx, TopicProposalViewed, p)
	return p.Clone(), nil
}

// AcceptProposal accepts a proposal, updates the associated Deal.ValueCents,
// and records a TimelineEvent.
func (s *Service) AcceptProposal(ctx context.Context, proposalID, acceptedBy string) (Proposal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Proposal{}, err
	}
	p, err := s.store.GetProposal(ctx, tenantID, proposalID)
	if err != nil {
		return Proposal{}, err
	}
	if p.Status == ProposalRejected || p.Status == ProposalExpired {
		return Proposal{}, fmt.Errorf("%w: cannot accept proposal in status %s", ErrInvalidState, p.Status)
	}
	now := s.now()
	t := now
	p.Status = ProposalAccepted
	p.AcceptedAt = &t
	p.AcceptedBy = strings.TrimSpace(acceptedBy)
	p.UpdatedAt = now

	if err := s.store.SaveProposal(ctx, p); err != nil {
		return Proposal{}, err
	}

	// Update deal value to match accepted proposal total.
	if deal, err := s.store.GetDeal(ctx, tenantID, p.DealID); err == nil {
		deal.ValueCents = p.TotalCents
		deal.UpdatedAt = now
		_ = s.store.SaveDeal(ctx, deal)
	}

	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   p.DealID,
		Kind:        "proposal.accepted",
		Title:       fmt.Sprintf("Proposta %s aceita", p.Number),
		Body:        p.AcceptedBy,
		ActorID:     actorID(ctx),
		Metadata:    map[string]any{"proposal_id": p.ID, "total_cents": p.TotalCents},
		OccurredAt:  now,
	})
	s.publish(ctx, TopicProposalAccepted, p)
	return p.Clone(), nil
}

// RejectProposal marks a proposal as rejected with an optional reason.
func (s *Service) RejectProposal(ctx context.Context, proposalID, reason string) (Proposal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Proposal{}, err
	}
	p, err := s.store.GetProposal(ctx, tenantID, proposalID)
	if err != nil {
		return Proposal{}, err
	}
	if p.Status == ProposalAccepted {
		return Proposal{}, fmt.Errorf("%w: cannot reject an accepted proposal", ErrInvalidState)
	}
	now := s.now()
	p.Status = ProposalRejected
	p.RejectedReason = strings.TrimSpace(reason)
	p.UpdatedAt = now

	if err := s.store.SaveProposal(ctx, p); err != nil {
		return Proposal{}, err
	}
	_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
		SubjectType: SubjectDeal,
		SubjectID:   p.DealID,
		Kind:        "proposal.rejected",
		Title:       fmt.Sprintf("Proposta %s rejeitada", p.Number),
		Body:        p.RejectedReason,
		ActorID:     actorID(ctx),
		OccurredAt:  now,
	})
	s.publish(ctx, TopicProposalRejected, p)
	return p.Clone(), nil
}

// ListProposals lists proposals for the active tenant (optionally filtered by dealID).
func (s *Service) ListProposals(ctx context.Context, dealID string) ([]Proposal, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListProposals(ctx, tenantID, dealID)
}

// --- Activities ---

// CreateActivity schedules a new commercial activity.
func (s *Service) CreateActivity(ctx context.Context, a Activity) (Activity, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Activity{}, err
	}
	a.Subject = strings.TrimSpace(a.Subject)
	if a.Subject == "" || a.Kind == "" {
		return Activity{}, fmt.Errorf("%w: activity kind and subject are required", ErrInvalidInput)
	}
	now := s.now()
	if a.ID == "" {
		a.ID = newID("act")
	}
	a.TenantID = tenantID
	if a.AssigneeID == "" {
		a.AssigneeID = actorID(ctx)
	}
	a.CreatedAt = now
	a.UpdatedAt = now

	if err := s.store.SaveActivity(ctx, a); err != nil {
		return Activity{}, err
	}
	s.publish(ctx, TopicActivityCreated, a)
	return a.Clone(), nil
}

// CompleteActivity marks a commercial activity as completed and records a TimelineEvent.
func (s *Service) CompleteActivity(ctx context.Context, activityID string) (Activity, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return Activity{}, err
	}
	a, err := s.store.GetActivity(ctx, tenantID, activityID)
	if err != nil {
		return Activity{}, err
	}
	now := s.now()
	t := now
	a.CompletedAt = &t
	a.UpdatedAt = now

	if err := s.store.SaveActivity(ctx, a); err != nil {
		return Activity{}, err
	}

	subjType, subjID := activityPrimarySubject(a)
	if subjID != "" {
		_ = s.recordInternalEvent(ctx, tenantID, TimelineEvent{
			SubjectType: subjType,
			SubjectID:   subjID,
			Kind:        "activity.completed",
			Channel:     string(a.Kind),
			Title:       fmt.Sprintf("Atividade concluída: %s", a.Subject),
			Body:        a.Notes,
			ActorID:     actorID(ctx),
			Metadata:    map[string]any{"activity_id": a.ID, "kind": string(a.Kind)},
			OccurredAt:  now,
		})
	}
	s.publish(ctx, TopicActivityCompleted, a)
	return a.Clone(), nil
}

// ListActivities lists commercial activities for the active tenant matching filter.
func (s *Service) ListActivities(ctx context.Context, filter ActivityFilter) ([]Activity, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	return s.store.ListActivities(ctx, tenantID, filter)
}

// --- Timeline 360 ---

// RecordEvent records any custom event into the 360-degree CRM timeline.
func (s *Service) RecordEvent(ctx context.Context, e TimelineEvent) (TimelineEvent, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return TimelineEvent{}, err
	}
	if e.SubjectType == "" || strings.TrimSpace(e.SubjectID) == "" || strings.TrimSpace(e.Kind) == "" {
		return TimelineEvent{}, fmt.Errorf("%w: subject_type, subject_id and kind are required", ErrInvalidInput)
	}
	if e.ID == "" {
		e.ID = newID("evt")
	}
	e.TenantID = tenantID
	if e.ActorID == "" {
		e.ActorID = actorID(ctx)
	}
	if e.OccurredAt.IsZero() {
		e.OccurredAt = s.now()
	}

	if err := s.store.SaveTimelineEvent(ctx, e); err != nil {
		return TimelineEvent{}, err
	}
	s.publish(ctx, TopicTimelineRecorded, e)
	return e.Clone(), nil
}

// GetTimeline returns timeline events for the active tenant.
// It supports unified 360-degree views by ContactID, CompanyID, or DealID
// (aggregating linked deals, contacts, and chat ConversationIDs), as well as
// filtering by SubjectType/SubjectID, Kind, Channel, ConversationID, and period.
func (s *Service) GetTimeline(ctx context.Context, filter TimelineFilter) ([]TimelineEvent, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}

	// If no unified 360 entity filter is set, delegate directly to store.
	if filter.CompanyID == "" && filter.ContactID == "" && filter.DealID == "" {
		return s.store.ListTimelineEvents(ctx, tenantID, filter)
	}

	dealIDs := make(map[string]struct{})
	contactIDs := make(map[string]struct{})
	companyIDs := make(map[string]struct{})
	convIDs := make(map[string]struct{})

	if filter.CompanyID != "" {
		companyIDs[filter.CompanyID] = struct{}{}
		if comp, err := s.store.GetCompany(ctx, tenantID, filter.CompanyID); err == nil {
			for _, cid := range comp.ContactIDs {
				contactIDs[cid] = struct{}{}
			}
		}
		if deals, err := s.store.ListDeals(ctx, tenantID, DealFilter{CompanyID: filter.CompanyID}); err == nil {
			for _, d := range deals {
				dealIDs[d.ID] = struct{}{}
				for _, cid := range d.ConversationIDs {
					convIDs[cid] = struct{}{}
				}
			}
		}
	}

	if filter.ContactID != "" {
		contactIDs[filter.ContactID] = struct{}{}
		if deals, err := s.store.ListDeals(ctx, tenantID, DealFilter{ContactID: filter.ContactID}); err == nil {
			for _, d := range deals {
				dealIDs[d.ID] = struct{}{}
				for _, cid := range d.ConversationIDs {
					convIDs[cid] = struct{}{}
				}
			}
		}
	}

	if filter.DealID != "" {
		dealIDs[filter.DealID] = struct{}{}
		if d, err := s.store.GetDeal(ctx, tenantID, filter.DealID); err == nil {
			for _, cid := range d.ConversationIDs {
				convIDs[cid] = struct{}{}
			}
		}
	}

	// Fetch candidate events matching non-subject filters (Kind, Channel, ConversationID, From, To).
	baseFilter := TimelineFilter{
		Kind:           filter.Kind,
		Channel:        filter.Channel,
		ConversationID: filter.ConversationID,
		From:           filter.From,
		To:             filter.To,
	}
	all, err := s.store.ListTimelineEvents(ctx, tenantID, baseFilter)
	if err != nil {
		return nil, err
	}

	var out []TimelineEvent
	for _, e := range all {
		matched := false
		switch e.SubjectType {
		case SubjectCompany:
			_, matched = companyIDs[e.SubjectID]
		case SubjectContact:
			_, matched = contactIDs[e.SubjectID]
		case SubjectDeal:
			_, matched = dealIDs[e.SubjectID]
		}
		if !matched && e.ConversationID != "" {
			_, matched = convIDs[e.ConversationID]
		}
		if matched {
			out = append(out, e)
			if filter.Limit > 0 && len(out) >= filter.Limit {
				break
			}
		}
	}
	return out, nil
}

// --- Forecast & Analytics ---

// GetForecast computes sales forecast metrics in int64 cents for a pipeline.
func (s *Service) GetForecast(ctx context.Context, pipelineID string) (ForecastSummary, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return ForecastSummary{}, err
	}
	stages, err := s.store.ListStages(ctx, tenantID, pipelineID)
	if err != nil {
		return ForecastSummary{}, err
	}
	stageMap := make(map[string]Stage, len(stages))
	for _, st := range stages {
		stageMap[st.ID] = st
	}
	deals, err := s.store.ListDeals(ctx, tenantID, DealFilter{PipelineID: pipelineID})
	if err != nil {
		return ForecastSummary{}, err
	}

	summary := ForecastSummary{PipelineID: pipelineID}
	var totalCycle time.Duration
	for _, d := range deals {
		if d.WonAt != nil {
			summary.WonCount++
			summary.WonCents += d.ValueCents
			if cycle := d.WonAt.Sub(d.CreatedAt); cycle > 0 {
				totalCycle += cycle
			}
			continue
		}
		if d.LostAt != nil {
			summary.LostCount++
			summary.LostCents += d.ValueCents
			continue
		}
		summary.TotalOpenCount++
		summary.TotalOpenCents += d.ValueCents
		if st, ok := stageMap[d.StageID]; ok {
			summary.WeightedCents += (d.ValueCents * int64(st.Probability)) / 100
		}
	}
	if summary.WonCount > 0 {
		summary.AvgDealCents = summary.WonCents / int64(summary.WonCount)
		summary.AvgSalesCycle = totalCycle / time.Duration(summary.WonCount)
	} else if summary.TotalOpenCount > 0 {
		summary.AvgDealCents = summary.TotalOpenCents / int64(summary.TotalOpenCount)
	}
	return summary, nil
}

// GetPipelineAnalytics computes stage-by-stage and owner-by-owner metrics for a pipeline.
func (s *Service) GetPipelineAnalytics(ctx context.Context, pipelineID string) (PipelineAnalytics, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return PipelineAnalytics{}, err
	}
	stages, err := s.store.ListStages(ctx, tenantID, pipelineID)
	if err != nil {
		return PipelineAnalytics{}, err
	}
	deals, err := s.store.ListDeals(ctx, tenantID, DealFilter{PipelineID: pipelineID})
	if err != nil {
		return PipelineAnalytics{}, err
	}

	now := s.now()
	stageIdx := make(map[string]int, len(stages))
	byStage := make([]StageAnalytics, len(stages))
	for i, st := range stages {
		stageIdx[st.ID] = i
		byStage[i] = StageAnalytics{
			StageID:   st.ID,
			StageName: st.Name,
		}
	}

	ownerMap := make(map[string]*OwnerAnalytics)
	rottenTotal := 0

	for _, d := range deals {
		if idx, ok := stageIdx[d.StageID]; ok {
			st := stages[idx]
			byStage[idx].DealCount++
			byStage[idx].TotalCents += d.ValueCents
			byStage[idx].WeightedCents += (d.ValueCents * int64(st.Probability)) / 100
			if d.WonAt == nil && d.LostAt == nil && st.Kind == StageOpen && st.RottenDays > 0 {
				if now.Sub(d.StageEnteredAt) >= time.Duration(st.RottenDays)*24*time.Hour {
					byStage[idx].RottenCount++
					rottenTotal++
				}
			}
		}

		ownerID := d.OwnerID
		if ownerID == "" {
			ownerID = "unassigned"
		}
		oa, ok := ownerMap[ownerID]
		if !ok {
			oa = &OwnerAnalytics{OwnerID: ownerID}
			ownerMap[ownerID] = oa
		}
		switch {
		case d.WonAt != nil:
			oa.WonCount++
			oa.WonCents += d.ValueCents
		case d.LostAt != nil:
			oa.LostCount++
			oa.LostCents += d.ValueCents
		default:
			oa.OpenCount++
			oa.OpenCents += d.ValueCents
		}
	}

	byOwner := make([]OwnerAnalytics, 0, len(ownerMap))
	for _, oa := range ownerMap {
		byOwner = append(byOwner, *oa)
	}
	slices.SortFunc(byOwner, func(a, b OwnerAnalytics) int {
		return strings.Compare(a.OwnerID, b.OwnerID)
	})

	return PipelineAnalytics{
		PipelineID:       pipelineID,
		ByStage:          byStage,
		ByOwner:          byOwner,
		RottenDealsCount: rottenTotal,
	}, nil
}

// --- Helpers ---

func (s *Service) recordInternalEvent(ctx context.Context, tenantID string, e TimelineEvent) error {
	e.ID = newID("evt")
	e.TenantID = tenantID
	if e.OccurredAt.IsZero() {
		e.OccurredAt = s.now()
	}
	return s.store.SaveTimelineEvent(ctx, e)
}

func (s *Service) publish(ctx context.Context, topic string, payload any) {
	if s.bus == nil {
		return
	}
	_, _ = s.bus.Publish(ctx, topic, payload)
}

func actorID(ctx context.Context) string {
	actor, ok := identity.FromContext(ctx)
	if !ok {
		return ""
	}
	return actor.ID
}

func activityPrimarySubject(a Activity) (SubjectType, string) {
	if a.DealID != "" {
		return SubjectDeal, a.DealID
	}
	if a.ContactID != "" {
		return SubjectContact, a.ContactID
	}
	if a.CompanyID != "" {
		return SubjectCompany, a.CompanyID
	}
	return "", ""
}

func newID(prefix string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return prefix + "_" + hex.EncodeToString(b[:])
}

func newToken() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}
