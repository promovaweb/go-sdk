package companycontext

import (
	"context"
	"sort"
	"sync"
)

// Store define o contrato de persistência multi-tenant do módulo companycontext.
type Store interface {
	SaveProfile(ctx context.Context, p CompanyProfile) error
	GetProfile(ctx context.Context, tenantID string) (CompanyProfile, error)

	SavePolicy(ctx context.Context, p BusinessPolicy) error
	GetPolicy(ctx context.Context, tenantID, id string) (BusinessPolicy, error)
	ListPolicies(ctx context.Context, tenantID string, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error)
	DeletePolicy(ctx context.Context, tenantID, id string) error

	SaveOwnershipRule(ctx context.Context, r OwnershipRule) error
	ListOwnershipRules(ctx context.Context, tenantID string, activeOnly bool) ([]OwnershipRule, error)
	DeleteOwnershipRule(ctx context.Context, tenantID, id string) error

	SaveStandardReply(ctx context.Context, r StandardReply) error
	GetStandardReplyBySlug(ctx context.Context, tenantID, slug string) (StandardReply, error)
	ListStandardReplies(ctx context.Context, tenantID, channel string, category PolicyCategory) ([]StandardReply, error)
}

// MemoryStore é uma implementação thread-safe em memória de Store.
type MemoryStore struct {
	mu       sync.RWMutex
	profiles map[string]CompanyProfile
	policies map[string]map[string]BusinessPolicy
	rules    map[string]map[string]OwnershipRule
	replies  map[string]map[string]StandardReply
}

// NewMemoryStore cria um MemoryStore vazio pronto para uso concorrente.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		profiles: make(map[string]CompanyProfile),
		policies: make(map[string]map[string]BusinessPolicy),
		rules:    make(map[string]map[string]OwnershipRule),
		replies:  make(map[string]map[string]StandardReply),
	}
}

func (m *MemoryStore) SaveProfile(_ context.Context, p CompanyProfile) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	p.WritingRules = cloneStrings(p.WritingRules)
	p.ForbiddenClaims = cloneStrings(p.ForbiddenClaims)
	m.profiles[p.TenantID] = p
	return nil
}

func (m *MemoryStore) GetProfile(_ context.Context, tenantID string) (CompanyProfile, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	p, ok := m.profiles[tenantID]
	if !ok {
		return CompanyProfile{}, ErrNotFound
	}
	p.WritingRules = cloneStrings(p.WritingRules)
	p.ForbiddenClaims = cloneStrings(p.ForbiddenClaims)
	return p, nil
}

func (m *MemoryStore) SavePolicy(_ context.Context, p BusinessPolicy) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.policies[p.TenantID] == nil {
		m.policies[p.TenantID] = make(map[string]BusinessPolicy)
	}
	p.Tags = cloneStrings(p.Tags)
	m.policies[p.TenantID][p.ID] = p
	return nil
}

func (m *MemoryStore) GetPolicy(_ context.Context, tenantID, id string) (BusinessPolicy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.policies[tenantID]
	if bucket == nil {
		return BusinessPolicy{}, ErrNotFound
	}
	p, ok := bucket[id]
	if !ok {
		return BusinessPolicy{}, ErrNotFound
	}
	p.Tags = cloneStrings(p.Tags)
	return p, nil
}

func (m *MemoryStore) ListPolicies(_ context.Context, tenantID string, category PolicyCategory, activeOnly bool) ([]BusinessPolicy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.policies[tenantID]
	if len(bucket) == 0 {
		return []BusinessPolicy{}, nil
	}
	out := make([]BusinessPolicy, 0, len(bucket))
	for _, p := range bucket {
		if activeOnly && !p.Active {
			continue
		}
		if category != "" && p.Category != category {
			continue
		}
		p.Tags = cloneStrings(p.Tags)
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].Title < out[j].Title
	})
	return out, nil
}

func (m *MemoryStore) DeletePolicy(_ context.Context, tenantID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bucket := m.policies[tenantID]
	if bucket == nil {
		return ErrNotFound
	}
	if _, ok := bucket[id]; !ok {
		return ErrNotFound
	}
	delete(bucket, id)
	return nil
}

func (m *MemoryStore) SaveOwnershipRule(_ context.Context, r OwnershipRule) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.rules[r.TenantID] == nil {
		m.rules[r.TenantID] = make(map[string]OwnershipRule)
	}
	r.Keywords = cloneStrings(r.Keywords)
	m.rules[r.TenantID][r.ID] = r
	return nil
}

func (m *MemoryStore) ListOwnershipRules(_ context.Context, tenantID string, activeOnly bool) ([]OwnershipRule, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.rules[tenantID]
	if len(bucket) == 0 {
		return []OwnershipRule{}, nil
	}
	out := make([]OwnershipRule, 0, len(bucket))
	for _, r := range bucket {
		if activeOnly && !r.Active {
			continue
		}
		r.Keywords = cloneStrings(r.Keywords)
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Priority != out[j].Priority {
			return out[i].Priority > out[j].Priority
		}
		return out[i].Topic < out[j].Topic
	})
	return out, nil
}

func (m *MemoryStore) DeleteOwnershipRule(_ context.Context, tenantID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bucket := m.rules[tenantID]
	if bucket == nil {
		return ErrNotFound
	}
	if _, ok := bucket[id]; !ok {
		return ErrNotFound
	}
	delete(bucket, id)
	return nil
}

func (m *MemoryStore) SaveStandardReply(_ context.Context, r StandardReply) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.replies[r.TenantID] == nil {
		m.replies[r.TenantID] = make(map[string]StandardReply)
	}
	r.Tags = cloneStrings(r.Tags)
	m.replies[r.TenantID][r.Slug] = r
	return nil
}

func (m *MemoryStore) GetStandardReplyBySlug(_ context.Context, tenantID, slug string) (StandardReply, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.replies[tenantID]
	if bucket == nil {
		return StandardReply{}, ErrNotFound
	}
	r, ok := bucket[slug]
	if !ok {
		return StandardReply{}, ErrNotFound
	}
	r.Tags = cloneStrings(r.Tags)
	return r, nil
}

func (m *MemoryStore) ListStandardReplies(_ context.Context, tenantID, channel string, category PolicyCategory) ([]StandardReply, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.replies[tenantID]
	if len(bucket) == 0 {
		return []StandardReply{}, nil
	}
	out := make([]StandardReply, 0, len(bucket))
	for _, r := range bucket {
		if channel != "" && channel != ChannelAll && r.Channel != ChannelAll && r.Channel != channel {
			continue
		}
		if category != "" && r.Category != category {
			continue
		}
		r.Tags = cloneStrings(r.Tags)
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Slug < out[j].Slug
	})
	return out, nil
}
