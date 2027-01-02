package crm

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// Store defines the persistence contract for the CRM module.
// All operations are strictly scoped by tenantID.
type Store interface {
	// Companies
	SaveCompany(ctx context.Context, c Company) error
	GetCompany(ctx context.Context, tenantID, id string) (Company, error)
	ListCompanies(ctx context.Context, tenantID string, filter CompanyFilter) ([]Company, error)

	// Pipelines & Stages
	SavePipeline(ctx context.Context, p Pipeline) error
	GetPipeline(ctx context.Context, tenantID, id string) (Pipeline, error)
	ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error)
	SaveStage(ctx context.Context, s Stage) error
	GetStage(ctx context.Context, tenantID, id string) (Stage, error)
	ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)

	// Deals & Transitions
	SaveDeal(ctx context.Context, d Deal) error
	GetDeal(ctx context.Context, tenantID, id string) (Deal, error)
	ListDeals(ctx context.Context, tenantID string, filter DealFilter) ([]Deal, error)
	SaveStageTransition(ctx context.Context, tr StageTransition) error
	ListStageTransitions(ctx context.Context, tenantID, dealID string) ([]StageTransition, error)

	// Proposals
	NextProposalNumber(ctx context.Context, tenantID string, year int) (string, error)
	SaveProposal(ctx context.Context, p Proposal) error
	GetProposal(ctx context.Context, tenantID, id string) (Proposal, error)
	ListProposals(ctx context.Context, tenantID, dealID string) ([]Proposal, error)

	// Activities
	SaveActivity(ctx context.Context, a Activity) error
	GetActivity(ctx context.Context, tenantID, id string) (Activity, error)
	ListActivities(ctx context.Context, tenantID string, filter ActivityFilter) ([]Activity, error)

	// Timeline
	SaveTimelineEvent(ctx context.Context, e TimelineEvent) error
	ListTimelineEvents(ctx context.Context, tenantID string, filter TimelineFilter) ([]TimelineEvent, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu          sync.RWMutex
	companies   map[string]map[string]Company
	pipelines   map[string]map[string]Pipeline
	stages      map[string]map[string]Stage
	deals       map[string]map[string]Deal
	transitions map[string][]StageTransition
	proposals   map[string]map[string]Proposal
	proposalSeq map[string]int64 // key: tenantID:year
	activities  map[string]map[string]Activity
	timeline    map[string][]TimelineEvent
}

// NewMemoryStore creates a new empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		companies:   make(map[string]map[string]Company),
		pipelines:   make(map[string]map[string]Pipeline),
		stages:      make(map[string]map[string]Stage),
		deals:       make(map[string]map[string]Deal),
		transitions: make(map[string][]StageTransition),
		proposals:   make(map[string]map[string]Proposal),
		proposalSeq: make(map[string]int64),
		activities:  make(map[string]map[string]Activity),
		timeline:    make(map[string][]TimelineEvent),
	}
}

func (m *MemoryStore) SaveCompany(_ context.Context, c Company) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.companies[c.TenantID] == nil {
		m.companies[c.TenantID] = make(map[string]Company)
	}
	m.companies[c.TenantID][c.ID] = c.Clone()
	return nil
}

func (m *MemoryStore) GetCompany(_ context.Context, tenantID, id string) (Company, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	c, ok := m.companies[tenantID][id]
	if !ok {
		return Company{}, ErrNotFound
	}
	return c.Clone(), nil
}

func (m *MemoryStore) ListCompanies(_ context.Context, tenantID string, filter CompanyFilter) ([]Company, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	q := strings.ToLower(strings.TrimSpace(filter.Query))
	var out []Company
	for _, c := range m.companies[tenantID] {
		if filter.OwnerID != "" && c.OwnerID != filter.OwnerID {
			continue
		}
		if filter.Industry != "" && !strings.EqualFold(c.Industry, filter.Industry) {
			continue
		}
		if q != "" {
			hay := strings.ToLower(c.Name + " " + c.LegalName + " " + c.Domain + " " + c.TaxID)
			if !strings.Contains(hay, q) {
				continue
			}
		}
		out = append(out, c.Clone())
	}
	slices.SortFunc(out, func(a, b Company) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (m *MemoryStore) SavePipeline(_ context.Context, p Pipeline) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.pipelines[p.TenantID] == nil {
		m.pipelines[p.TenantID] = make(map[string]Pipeline)
	}
	cp := p.Clone()
	cp.Stages = nil // stages are stored in m.stages and hydrated on read
	m.pipelines[p.TenantID][p.ID] = cp
	return nil
}

func (m *MemoryStore) GetPipeline(_ context.Context, tenantID, id string) (Pipeline, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.pipelines[tenantID][id]
	if !ok {
		return Pipeline{}, ErrNotFound
	}
	cp := p.Clone()
	cp.Stages = m.stagesForPipelineLocked(tenantID, id)
	return cp, nil
}

func (m *MemoryStore) ListPipelines(_ context.Context, tenantID string) ([]Pipeline, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Pipeline
	for _, p := range m.pipelines[tenantID] {
		cp := p.Clone()
		cp.Stages = m.stagesForPipelineLocked(tenantID, p.ID)
		out = append(out, cp)
	}
	slices.SortFunc(out, func(a, b Pipeline) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	return out, nil
}

func (m *MemoryStore) SaveStage(_ context.Context, s Stage) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.stages[s.TenantID] == nil {
		m.stages[s.TenantID] = make(map[string]Stage)
	}
	m.stages[s.TenantID][s.ID] = s
	return nil
}

func (m *MemoryStore) GetStage(_ context.Context, tenantID, id string) (Stage, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	s, ok := m.stages[tenantID][id]
	if !ok {
		return Stage{}, ErrNotFound
	}
	return s, nil
}

func (m *MemoryStore) ListStages(_ context.Context, tenantID, pipelineID string) ([]Stage, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.stagesForPipelineLocked(tenantID, pipelineID), nil
}

func (m *MemoryStore) stagesForPipelineLocked(tenantID, pipelineID string) []Stage {
	var out []Stage
	for _, s := range m.stages[tenantID] {
		if s.PipelineID == pipelineID {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Stage) int {
		if a.Position != b.Position {
			return a.Position - b.Position
		}
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	return out
}

func (m *MemoryStore) SaveDeal(_ context.Context, d Deal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.deals[d.TenantID] == nil {
		m.deals[d.TenantID] = make(map[string]Deal)
	}
	m.deals[d.TenantID][d.ID] = d.Clone()
	return nil
}

func (m *MemoryStore) GetDeal(_ context.Context, tenantID, id string) (Deal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	d, ok := m.deals[tenantID][id]
	if !ok {
		return Deal{}, ErrNotFound
	}
	return d.Clone(), nil
}

func (m *MemoryStore) ListDeals(_ context.Context, tenantID string, filter DealFilter) ([]Deal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Deal
	for _, d := range m.deals[tenantID] {
		if !matchDealFilter(d, filter) {
			continue
		}
		out = append(out, d.Clone())
	}
	slices.SortFunc(out, func(a, b Deal) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (m *MemoryStore) SaveStageTransition(_ context.Context, tr StageTransition) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.transitions[tr.TenantID] = append(m.transitions[tr.TenantID], tr)
	return nil
}

func (m *MemoryStore) ListStageTransitions(_ context.Context, tenantID, dealID string) ([]StageTransition, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []StageTransition
	for _, tr := range m.transitions[tenantID] {
		if dealID != "" && tr.DealID != dealID {
			continue
		}
		out = append(out, tr)
	}
	slices.SortFunc(out, func(a, b StageTransition) int {
		return a.OccurredAt.Compare(b.OccurredAt)
	})
	return out, nil
}

func (m *MemoryStore) NextProposalNumber(_ context.Context, tenantID string, year int) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	key := fmt.Sprintf("%s:%04d", tenantID, year)
	m.proposalSeq[key]++
	return fmt.Sprintf("PROP-%04d-%05d", year, m.proposalSeq[key]), nil
}

func (m *MemoryStore) SaveProposal(_ context.Context, p Proposal) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.proposals[p.TenantID] == nil {
		m.proposals[p.TenantID] = make(map[string]Proposal)
	}
	m.proposals[p.TenantID][p.ID] = p.Clone()
	return nil
}

func (m *MemoryStore) GetProposal(_ context.Context, tenantID, id string) (Proposal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.proposals[tenantID][id]
	if !ok {
		return Proposal{}, ErrNotFound
	}
	return p.Clone(), nil
}

func (m *MemoryStore) ListProposals(_ context.Context, tenantID, dealID string) ([]Proposal, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Proposal
	for _, p := range m.proposals[tenantID] {
		if dealID != "" && p.DealID != dealID {
			continue
		}
		out = append(out, p.Clone())
	}
	slices.SortFunc(out, func(a, b Proposal) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	return out, nil
}

func (m *MemoryStore) SaveActivity(_ context.Context, a Activity) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.activities[a.TenantID] == nil {
		m.activities[a.TenantID] = make(map[string]Activity)
	}
	m.activities[a.TenantID][a.ID] = a.Clone()
	return nil
}

func (m *MemoryStore) GetActivity(_ context.Context, tenantID, id string) (Activity, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	a, ok := m.activities[tenantID][id]
	if !ok {
		return Activity{}, ErrNotFound
	}
	return a.Clone(), nil
}

func (m *MemoryStore) ListActivities(_ context.Context, tenantID string, filter ActivityFilter) ([]Activity, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []Activity
	for _, a := range m.activities[tenantID] {
		if !matchActivityFilter(a, filter) {
			continue
		}
		out = append(out, a.Clone())
	}
	slices.SortFunc(out, func(a, b Activity) int {
		return a.CreatedAt.Compare(b.CreatedAt)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (m *MemoryStore) SaveTimelineEvent(_ context.Context, e TimelineEvent) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.timeline[e.TenantID] = append(m.timeline[e.TenantID], e.Clone())
	return nil
}

func (m *MemoryStore) ListTimelineEvents(_ context.Context, tenantID string, filter TimelineFilter) ([]TimelineEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []TimelineEvent
	for _, e := range m.timeline[tenantID] {
		if !matchTimelineEventBase(e, filter) {
			continue
		}
		out = append(out, e.Clone())
	}
	slices.SortFunc(out, func(a, b TimelineEvent) int {
		return b.OccurredAt.Compare(a.OccurredAt)
	})
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

func matchDealFilter(d Deal, filter DealFilter) bool {
	if filter.PipelineID != "" && d.PipelineID != filter.PipelineID {
		return false
	}
	if filter.StageID != "" && d.StageID != filter.StageID {
		return false
	}
	if filter.CompanyID != "" && d.CompanyID != filter.CompanyID {
		return false
	}
	if filter.ContactID != "" && d.ContactID != filter.ContactID {
		return false
	}
	if filter.OwnerID != "" && d.OwnerID != filter.OwnerID {
		return false
	}
	if filter.ConversationID != "" && !slices.Contains(d.ConversationIDs, filter.ConversationID) {
		return false
	}
	if filter.Tag != "" && !slices.Contains(d.Tags, filter.Tag) {
		return false
	}
	if filter.OnlyOpen && (d.WonAt != nil || d.LostAt != nil) {
		return false
	}
	return true
}

func matchActivityFilter(a Activity, filter ActivityFilter) bool {
	if filter.DealID != "" && a.DealID != filter.DealID {
		return false
	}
	if filter.ContactID != "" && a.ContactID != filter.ContactID {
		return false
	}
	if filter.CompanyID != "" && a.CompanyID != filter.CompanyID {
		return false
	}
	if filter.AssigneeID != "" && a.AssigneeID != filter.AssigneeID {
		return false
	}
	if filter.Kind != "" && a.Kind != filter.Kind {
		return false
	}
	if filter.OnlyPending && a.CompletedAt != nil {
		return false
	}
	return true
}

func matchTimelineEventBase(e TimelineEvent, filter TimelineFilter) bool {
	if filter.SubjectType != "" && e.SubjectType != filter.SubjectType {
		return false
	}
	if filter.SubjectID != "" && e.SubjectID != filter.SubjectID {
		return false
	}
	if filter.Kind != "" && e.Kind != filter.Kind {
		return false
	}
	if filter.Channel != "" && e.Channel != filter.Channel {
		return false
	}
	if filter.ConversationID != "" && e.ConversationID != filter.ConversationID {
		return false
	}
	if filter.From != nil && e.OccurredAt.Before(*filter.From) {
		return false
	}
	if filter.To != nil && e.OccurredAt.After(*filter.To) {
		return false
	}
	return true
}
