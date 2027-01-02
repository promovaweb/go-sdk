package flags

import (
	"context"
	"sync"
	"time"
)

// Store define o contrato de persistência multi-tenant para feature flags.
type Store interface {
	UpsertFlag(ctx context.Context, flag Flag) error
	GetFlag(ctx context.Context, tenantID, key string) (Flag, error)
	ListFlags(ctx context.Context, tenantID string) ([]Flag, error)
	DeleteFlag(ctx context.Context, tenantID, key string) error
}

// MemoryStore é uma implementação thread-safe em memória de Store,
// ideal para testes offline e protótipos.
type MemoryStore struct {
	mu    sync.RWMutex
	flags map[string]map[string]Flag // tenantID -> key -> Flag
}

// NewMemoryStore cria um MemoryStore vazio.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		flags: make(map[string]map[string]Flag),
	}
}

func (m *MemoryStore) UpsertFlag(_ context.Context, flag Flag) error {
	if err := flag.Validate(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	byTenant, ok := m.flags[flag.TenantID]
	if !ok {
		byTenant = make(map[string]Flag)
		m.flags[flag.TenantID] = byTenant
	}
	now := time.Now().UTC()
	if existing, exists := byTenant[flag.Key]; exists {
		flag.CreatedAt = existing.CreatedAt
		if flag.ID == "" {
			flag.ID = existing.ID
		}
	} else if flag.CreatedAt.IsZero() {
		flag.CreatedAt = now
	}
	flag.UpdatedAt = now
	byTenant[flag.Key] = cloneFlag(flag)
	return nil
}

func (m *MemoryStore) GetFlag(_ context.Context, tenantID, key string) (Flag, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	byTenant, ok := m.flags[tenantID]
	if !ok {
		return Flag{}, ErrNotFound
	}
	f, ok := byTenant[key]
	if !ok {
		return Flag{}, ErrNotFound
	}
	return cloneFlag(f), nil
}

func (m *MemoryStore) ListFlags(_ context.Context, tenantID string) ([]Flag, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	byTenant, ok := m.flags[tenantID]
	if !ok {
		return []Flag{}, nil
	}
	out := make([]Flag, 0, len(byTenant))
	for _, f := range byTenant {
		out = append(out, cloneFlag(f))
	}
	return out, nil
}

func (m *MemoryStore) DeleteFlag(_ context.Context, tenantID, key string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	byTenant, ok := m.flags[tenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := byTenant[key]; !exists {
		return ErrNotFound
	}
	delete(byTenant, key)
	return nil
}

func cloneFlag(f Flag) Flag {
	cp := f
	if f.Rules != nil {
		cp.Rules = make([]TargetingRule, len(f.Rules))
		for i, r := range f.Rules {
			rc := r
			if r.Conditions != nil {
				rc.Conditions = make([]Condition, len(r.Conditions))
				for j, c := range r.Conditions {
					cc := c
					if c.Values != nil {
						cc.Values = make([]string, len(c.Values))
						copy(cc.Values, c.Values)
					}
					rc.Conditions[j] = cc
				}
			}
			cp.Rules[i] = rc
		}
	}
	if f.TenantOverrides != nil {
		cp.TenantOverrides = make(map[string]any, len(f.TenantOverrides))
		for k, v := range f.TenantOverrides {
			cp.TenantOverrides[k] = v
		}
	}
	return cp
}
