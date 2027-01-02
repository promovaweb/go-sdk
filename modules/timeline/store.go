package timeline

import (
	"cmp"
	"context"
	"slices"
	"sync"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// Store defines the persistence contract for timeline items.
type Store interface {
	Append(ctx context.Context, item Item) error
	Get(ctx context.Context, tenantID, id string) (Item, error)
	List(ctx context.Context, tenantID string, opts ListOptions) ([]Item, error)
	Update(ctx context.Context, item Item) error
	Delete(ctx context.Context, tenantID, id string) error
}

// MemoryStore is a thread-safe in-memory Store isolated by TenantID.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]map[string]Item
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]map[string]Item),
	}
}

// Append stores a new timeline item under its TenantID.
func (s *MemoryStore) Append(_ context.Context, item Item) error {
	if err := tenant.Validate(item.TenantID); err != nil {
		return err
	}
	if item.ID == "" {
		return ErrEmptyID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	bucket, ok := s.tenants[item.TenantID]
	if !ok {
		bucket = make(map[string]Item)
		s.tenants[item.TenantID] = bucket
	}
	if _, exists := bucket[item.ID]; exists {
		return ErrDuplicateID
	}
	bucket[item.ID] = item.Clone()
	return nil
}

// Get retrieves a single timeline item by tenantID and id.
func (s *MemoryStore) Get(_ context.Context, tenantID, id string) (Item, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return Item{}, err
	}
	if id == "" {
		return Item{}, ErrEmptyID
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	bucket, ok := s.tenants[tenantID]
	if !ok {
		return Item{}, ErrNotFound
	}
	item, ok := bucket[id]
	if !ok {
		return Item{}, ErrNotFound
	}
	return item.Clone(), nil
}

// List returns timeline items for tenantID matching opts, ordered chronologically
// descending by OccurredAt (with optional PinnedFirst grouping).
func (s *MemoryStore) List(_ context.Context, tenantID string, opts ListOptions) ([]Item, error) {
	if err := tenant.Validate(tenantID); err != nil {
		return nil, err
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	bucket, ok := s.tenants[tenantID]
	if !ok {
		return []Item{}, nil
	}

	result := make([]Item, 0, len(bucket))
	for _, item := range bucket {
		if !matchesListOptions(item, opts) {
			continue
		}
		result = append(result, item.Clone())
	}

	slices.SortFunc(result, func(a, b Item) int {
		if opts.PinnedFirst && a.Pinned != b.Pinned {
			if a.Pinned {
				return -1
			}
			return 1
		}
		if !a.OccurredAt.Equal(b.OccurredAt) {
			if a.OccurredAt.After(b.OccurredAt) {
				return -1
			}
			return 1
		}
		if !a.CreatedAt.Equal(b.CreatedAt) {
			if a.CreatedAt.After(b.CreatedAt) {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.ID, b.ID)
	})

	if opts.Limit > 0 && len(result) > opts.Limit {
		result = result[:opts.Limit]
	}
	return result, nil
}

// Update replaces an existing timeline item within its TenantID.
func (s *MemoryStore) Update(_ context.Context, item Item) error {
	if err := tenant.Validate(item.TenantID); err != nil {
		return err
	}
	if item.ID == "" {
		return ErrEmptyID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	bucket, ok := s.tenants[item.TenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := bucket[item.ID]; !exists {
		return ErrNotFound
	}
	bucket[item.ID] = item.Clone()
	return nil
}

// Delete removes a timeline item by tenantID and id.
func (s *MemoryStore) Delete(_ context.Context, tenantID, id string) error {
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	if id == "" {
		return ErrEmptyID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	bucket, ok := s.tenants[tenantID]
	if !ok {
		return ErrNotFound
	}
	if _, exists := bucket[id]; !exists {
		return ErrNotFound
	}
	delete(bucket, id)
	return nil
}

func matchesListOptions(item Item, opts ListOptions) bool {
	if !opts.IncludeArchived && item.Archived {
		return false
	}
	if opts.SubjectType != "" && item.SubjectType != opts.SubjectType {
		return false
	}
	if opts.SubjectID != "" && item.SubjectID != opts.SubjectID {
		return false
	}
	if len(opts.Kinds) > 0 && !slices.Contains(opts.Kinds, item.Kind) {
		return false
	}
	if opts.Before != nil && !item.OccurredAt.Before(*opts.Before) {
		return false
	}
	if opts.After != nil && !item.OccurredAt.After(*opts.After) {
		return false
	}
	return true
}
