package activitylog

import (
	"context"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// Store defines the append-only persistence contract for audit entries.
type Store interface {
	Append(ctx context.Context, entry Entry) error
	List(ctx context.Context, tenantID string, q Query) ([]Entry, error)
}

// MemoryStore is a thread-safe, append-only in-memory Store isolated by TenantID.
type MemoryStore struct {
	mu      sync.RWMutex
	entries map[string][]Entry
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		entries: make(map[string][]Entry),
	}
}

// Append stores a defensive copy of entry under its validated TenantID.
func (s *MemoryStore) Append(ctx context.Context, entry Entry) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if err := tenant.Validate(entry.TenantID); err != nil {
		return err
	}

	cloned := entry.Clone()

	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[cloned.TenantID] = append(s.entries[cloned.TenantID], cloned)
	return nil
}

// List returns defensive copies of entries belonging to tenantID that match q.
func (s *MemoryStore) List(ctx context.Context, tenantID string, q Query) ([]Entry, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}

	s.mu.RLock()
	tenantEntries := s.entries[tenantID]
	matched := make([]Entry, 0, len(tenantEntries))
	for _, entry := range tenantEntries {
		if !matchesQuery(entry, q) {
			continue
		}
		matched = append(matched, entry.Clone())
	}
	s.mu.RUnlock()

	if q.Offset > 0 {
		if q.Offset >= len(matched) {
			return []Entry{}, nil
		}
		matched = matched[q.Offset:]
	}
	if q.Limit > 0 && q.Limit < len(matched) {
		matched = matched[:q.Limit]
	}

	return matched, nil
}

func matchesQuery(entry Entry, q Query) bool {
	if q.LogName != "" && entry.LogName != q.LogName {
		return false
	}
	if q.Event != "" && entry.Event != q.Event {
		return false
	}
	if q.SubjectType != "" && entry.SubjectType != q.SubjectType {
		return false
	}
	if q.SubjectID != "" && entry.SubjectID != q.SubjectID {
		return false
	}
	if q.CauserID != "" && entry.CauserID != q.CauserID {
		return false
	}
	if q.From != nil && entry.CreatedAt.Before(*q.From) {
		return false
	}
	if q.To != nil && entry.CreatedAt.After(*q.To) {
		return false
	}
	return true
}
