package approvals

import (
	"context"
	"sort"
	"sync"
	"time"
)

// Store defines the persistence contract for approval policies and requests.
// Every method must enforce tenantID scoping strictly.
type Store interface {
	UpsertPolicy(ctx context.Context, p ToolPolicy) (ToolPolicy, error)
	ListPolicies(ctx context.Context, tenantID, agentID string) ([]ToolPolicy, error)

	CreateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)
	GetRequest(ctx context.Context, tenantID, id string) (ApprovalRequest, error)
	UpdateRequest(ctx context.Context, r ApprovalRequest) (ApprovalRequest, error)
	ListRequests(ctx context.Context, tenantID string, filter ListFilter) ([]ApprovalRequest, error)
	ExpireOverdue(ctx context.Context, tenantID string, now time.Time) ([]ApprovalRequest, error)
}

// MemoryStore is a thread-safe in-memory Store implementation.
type MemoryStore struct {
	mu       sync.RWMutex
	policies map[string]map[string]ToolPolicy      // tenantID -> policyID -> ToolPolicy
	requests map[string]map[string]ApprovalRequest // tenantID -> requestID -> ApprovalRequest
}

// NewMemoryStore returns an empty thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		policies: make(map[string]map[string]ToolPolicy),
		requests: make(map[string]map[string]ApprovalRequest),
	}
}

func (m *MemoryStore) UpsertPolicy(_ context.Context, p ToolPolicy) (ToolPolicy, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket, ok := m.policies[p.TenantID]
	if !ok {
		bucket = make(map[string]ToolPolicy)
		m.policies[p.TenantID] = bucket
	}
	// Upsert by (tenant, agent, tool_pattern) if another ID already exists.
	for id, existing := range bucket {
		if existing.AgentID == p.AgentID && existing.ToolPattern == p.ToolPattern {
			p.ID = id
			if !existing.CreatedAt.IsZero() {
				p.CreatedAt = existing.CreatedAt
			}
			break
		}
	}
	bucket[p.ID] = p
	return p, nil
}

func (m *MemoryStore) ListPolicies(_ context.Context, tenantID, agentID string) ([]ToolPolicy, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.policies[tenantID]
	if len(bucket) == 0 {
		return []ToolPolicy{}, nil
	}
	out := make([]ToolPolicy, 0, len(bucket))
	for _, p := range bucket {
		if agentID != "" && p.AgentID != "" && p.AgentID != agentID {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].AgentID != out[j].AgentID {
			return out[i].AgentID > out[j].AgentID
		}
		if len(out[i].ToolPattern) != len(out[j].ToolPattern) {
			return len(out[i].ToolPattern) > len(out[j].ToolPattern)
		}
		return out[i].ToolPattern < out[j].ToolPattern
	})
	return out, nil
}

func (m *MemoryStore) CreateRequest(_ context.Context, r ApprovalRequest) (ApprovalRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket, ok := m.requests[r.TenantID]
	if !ok {
		bucket = make(map[string]ApprovalRequest)
		m.requests[r.TenantID] = bucket
	}
	bucket[r.ID] = cloneRequest(r)
	return cloneRequest(r), nil
}

func (m *MemoryStore) GetRequest(_ context.Context, tenantID, id string) (ApprovalRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.requests[tenantID]
	if bucket == nil {
		return ApprovalRequest{}, ErrNotFound
	}
	r, ok := bucket[id]
	if !ok {
		return ApprovalRequest{}, ErrNotFound
	}
	return cloneRequest(r), nil
}

func (m *MemoryStore) UpdateRequest(_ context.Context, r ApprovalRequest) (ApprovalRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.requests[r.TenantID]
	if bucket == nil {
		return ApprovalRequest{}, ErrNotFound
	}
	if _, ok := bucket[r.ID]; !ok {
		return ApprovalRequest{}, ErrNotFound
	}
	bucket[r.ID] = cloneRequest(r)
	return cloneRequest(r), nil
}

func (m *MemoryStore) ListRequests(_ context.Context, tenantID string, filter ListFilter) ([]ApprovalRequest, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	bucket := m.requests[tenantID]
	if len(bucket) == 0 {
		return []ApprovalRequest{}, nil
	}
	out := make([]ApprovalRequest, 0, len(bucket))
	for _, r := range bucket {
		if filter.AgentID != "" && r.AgentID != filter.AgentID {
			continue
		}
		if filter.SessionID != "" && r.SessionID != filter.SessionID {
			continue
		}
		if filter.ToolName != "" && r.ToolName != filter.ToolName {
			continue
		}
		if filter.Status != "" && r.Status != filter.Status {
			continue
		}
		out = append(out, cloneRequest(r))
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []ApprovalRequest{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(out) {
		out = out[:filter.Limit]
	}
	return out, nil
}

func (m *MemoryStore) ExpireOverdue(_ context.Context, tenantID string, now time.Time) ([]ApprovalRequest, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	bucket := m.requests[tenantID]
	if len(bucket) == 0 {
		return []ApprovalRequest{}, nil
	}
	expired := make([]ApprovalRequest, 0)
	for id, r := range bucket {
		if r.Status != StatusPending || r.ExpiresAt == nil {
			continue
		}
		if !r.ExpiresAt.After(now) {
			r.Status = StatusExpired
			decidedAt := now
			r.DecidedAt = &decidedAt
			bucket[id] = cloneRequest(r)
			expired = append(expired, cloneRequest(r))
		}
	}
	sort.Slice(expired, func(i, j int) bool {
		return expired[i].ID < expired[j].ID
	})
	return expired, nil
}
