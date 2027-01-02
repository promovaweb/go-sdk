package trash

import (
	"context"
	"sort"
	"strings"
	"sync"
	"time"
)

// Store defines the persistence contract for the universal trash bin.
// Every method is scoped by tenantID to enforce multi-tenant isolation.
type Store interface {
	Put(ctx context.Context, item TrashItem) error
	Get(ctx context.Context, tenantID, id string) (TrashItem, error)
	List(ctx context.Context, tenantID string, filter ListFilter) ([]TrashItem, error)
	MarkRestored(ctx context.Context, tenantID, id, restoredBy string, restoredAt time.Time) (TrashItem, error)
	Delete(ctx context.Context, tenantID, id string) error
	ListExpired(ctx context.Context, tenantID string, now time.Time) ([]TrashItem, error)
}

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu    sync.RWMutex
	items map[string]map[string]TrashItem // tenantID -> id -> item
}

// NewMemoryStore creates an empty thread-safe MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items: make(map[string]map[string]TrashItem),
	}
}

// Put inserts or replaces a trash item within its tenant partition.
func (m *MemoryStore) Put(_ context.Context, item TrashItem) error {
	if strings.TrimSpace(item.TenantID) == "" || strings.TrimSpace(item.ID) == "" {
		return ErrInvalidInput
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	bucket := m.items[item.TenantID]
	if bucket == nil {
		bucket = make(map[string]TrashItem)
		m.items[item.TenantID] = bucket
	}
	bucket[item.ID] = cloneItem(item)
	return nil
}

// Get retrieves a trash item by tenantID and id.
func (m *MemoryStore) Get(_ context.Context, tenantID, id string) (TrashItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.items[tenantID]
	if bucket == nil {
		return TrashItem{}, ErrNotFound
	}
	item, ok := bucket[id]
	if !ok {
		return TrashItem{}, ErrNotFound
	}
	return cloneItem(item), nil
}

// List returns trash items matching filter, ordered by DeletedAt descending.
func (m *MemoryStore) List(_ context.Context, tenantID string, filter ListFilter) ([]TrashItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.items[tenantID]
	if len(bucket) == 0 {
		return []TrashItem{}, nil
	}

	entityType := strings.TrimSpace(filter.EntityType)
	deletedBy := strings.TrimSpace(filter.DeletedBy)
	query := strings.ToLower(strings.TrimSpace(filter.Query))

	out := make([]TrashItem, 0, len(bucket))
	for _, item := range bucket {
		if !filter.IncludeRestored && item.IsRestored() {
			continue
		}
		if entityType != "" && item.EntityType != entityType {
			continue
		}
		if deletedBy != "" && item.DeletedBy != deletedBy {
			continue
		}
		if query != "" && !strings.Contains(strings.ToLower(item.DisplayName), query) {
			continue
		}
		out = append(out, cloneItem(item))
	}

	sort.Slice(out, func(i, j int) bool {
		if out[i].DeletedAt.Equal(out[j].DeletedAt) {
			return out[i].ID < out[j].ID
		}
		return out[i].DeletedAt.After(out[j].DeletedAt)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return []TrashItem{}, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && filter.Limit < len(out) {
		out = out[:filter.Limit]
	}
	return out, nil
}

// MarkRestored sets RestoredAt and RestoredBy on an unrestored item.
func (m *MemoryStore) MarkRestored(_ context.Context, tenantID, id, restoredBy string, restoredAt time.Time) (TrashItem, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	bucket := m.items[tenantID]
	if bucket == nil {
		return TrashItem{}, ErrNotFound
	}
	item, ok := bucket[id]
	if !ok {
		return TrashItem{}, ErrNotFound
	}
	if item.IsRestored() {
		return TrashItem{}, ErrAlreadyRestored
	}
	t := restoredAt.UTC()
	item.RestoredAt = &t
	item.RestoredBy = restoredBy
	bucket[id] = item
	return cloneItem(item), nil
}

// Delete permanently removes a trash item from the tenant partition.
func (m *MemoryStore) Delete(_ context.Context, tenantID, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	bucket := m.items[tenantID]
	if bucket == nil {
		return ErrNotFound
	}
	if _, ok := bucket[id]; !ok {
		return ErrNotFound
	}
	delete(bucket, id)
	return nil
}

// ListExpired returns all unrestored items whose PurgeAfter is at or before now.
func (m *MemoryStore) ListExpired(_ context.Context, tenantID string, now time.Time) ([]TrashItem, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	bucket := m.items[tenantID]
	if len(bucket) == 0 {
		return []TrashItem{}, nil
	}
	out := make([]TrashItem, 0)
	for _, item := range bucket {
		if item.IsExpired(now) {
			out = append(out, cloneItem(item))
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].PurgeAfter.Equal(out[j].PurgeAfter) {
			return out[i].ID < out[j].ID
		}
		return out[i].PurgeAfter.Before(out[j].PurgeAfter)
	})
	return out, nil
}
