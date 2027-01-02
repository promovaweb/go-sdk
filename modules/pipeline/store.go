package pipeline

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// Store defines the persistence contract for pipelines, stages, and deals.
// All operations are scoped to a validated tenantID.
type Store interface {
	SavePipeline(ctx context.Context, p Pipeline) error
	GetPipeline(ctx context.Context, tenantID, pipelineID string) (Pipeline, error)
	ListPipelines(ctx context.Context, tenantID string) ([]Pipeline, error)

	SaveStage(ctx context.Context, s Stage) error
	GetStage(ctx context.Context, tenantID, stageID string) (Stage, error)
	ListStages(ctx context.Context, tenantID, pipelineID string) ([]Stage, error)

	SaveDeal(ctx context.Context, d Deal) error
	GetDeal(ctx context.Context, tenantID, dealID string) (Deal, error)
	ListDeals(ctx context.Context, tenantID, pipelineID string) ([]Deal, error)
}

type tenantBucket struct {
	pipelines map[string]Pipeline
	stages    map[string]Stage
	deals     map[string]Deal
}

func newTenantBucket() *tenantBucket {
	return &tenantBucket{
		pipelines: make(map[string]Pipeline),
		stages:    make(map[string]Stage),
		deals:     make(map[string]Deal),
	}
}

// MemoryStore is a thread-safe, tenant-isolated in-memory Store implementation.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]*tenantBucket
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]*tenantBucket),
	}
}

func (m *MemoryStore) bucketLocked(tenantID string) *tenantBucket {
	b, ok := m.tenants[tenantID]
	if !ok {
		b = newTenantBucket()
		m.tenants[tenantID] = b
	}
	return b
}

// SavePipeline stores or updates a pipeline inside its tenant partition.
func (m *MemoryStore) SavePipeline(_ context.Context, p Pipeline) error {
	if err := tenant.Validate(p.TenantID); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bucketLocked(p.TenantID).pipelines[p.ID] = p
	return nil
}

// GetPipeline retrieves a pipeline by ID within tenantID.
func (m *MemoryStore) GetPipeline(_ context.Context, tenantID, pipelineID string) (Pipeline, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return Pipeline{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.tenants[tenantID]
	if !ok {
		return Pipeline{}, ErrPipelineNotFound
	}
	p, ok := b.pipelines[pipelineID]
	if !ok {
		return Pipeline{}, ErrPipelineNotFound
	}
	return p, nil
}

// ListPipelines returns all pipelines for tenantID sorted by CreatedAt then ID.
func (m *MemoryStore) ListPipelines(_ context.Context, tenantID string) ([]Pipeline, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	out := make([]Pipeline, 0, len(b.pipelines))
	for _, p := range b.pipelines {
		out = append(out, p)
	}
	slices.SortFunc(out, func(a, b Pipeline) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out, nil
}

// SaveStage stores or updates a stage inside its tenant partition.
func (m *MemoryStore) SaveStage(_ context.Context, s Stage) error {
	if err := tenant.Validate(s.TenantID); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bucketLocked(s.TenantID).stages[s.ID] = s
	return nil
}

// GetStage retrieves a stage by ID within tenantID.
func (m *MemoryStore) GetStage(_ context.Context, tenantID, stageID string) (Stage, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return Stage{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.tenants[tenantID]
	if !ok {
		return Stage{}, ErrStageNotFound
	}
	s, ok := b.stages[stageID]
	if !ok {
		return Stage{}, ErrStageNotFound
	}
	return s, nil
}

// ListStages returns all stages of pipelineID within tenantID sorted by Position then ID.
func (m *MemoryStore) ListStages(_ context.Context, tenantID, pipelineID string) ([]Stage, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	var out []Stage
	for _, s := range b.stages {
		if s.PipelineID == pipelineID {
			out = append(out, s)
		}
	}
	slices.SortFunc(out, func(a, b Stage) int {
		if c := cmp.Compare(a.Position, b.Position); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out, nil
}

// SaveDeal stores or updates a defensive clone of a deal inside its tenant partition.
func (m *MemoryStore) SaveDeal(_ context.Context, d Deal) error {
	if err := tenant.Validate(d.TenantID); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bucketLocked(d.TenantID).deals[d.ID] = d.Clone()
	return nil
}

// GetDeal retrieves a defensive clone of a deal by ID within tenantID.
func (m *MemoryStore) GetDeal(_ context.Context, tenantID, dealID string) (Deal, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return Deal{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.tenants[tenantID]
	if !ok {
		return Deal{}, ErrDealNotFound
	}
	d, ok := b.deals[dealID]
	if !ok {
		return Deal{}, ErrDealNotFound
	}
	return d.Clone(), nil
}

// ListDeals returns defensive clones of all deals for pipelineID within tenantID sorted by CreatedAt then ID.
func (m *MemoryStore) ListDeals(_ context.Context, tenantID, pipelineID string) ([]Deal, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	b, ok := m.tenants[tenantID]
	if !ok {
		return nil, nil
	}
	var out []Deal
	for _, d := range b.deals {
		if d.PipelineID == pipelineID {
			out = append(out, d.Clone())
		}
	}
	slices.SortFunc(out, func(a, b Deal) int {
		if c := a.CreatedAt.Compare(b.CreatedAt); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	return out, nil
}
