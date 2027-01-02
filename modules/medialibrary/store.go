package medialibrary

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"
)

// Store defines the metadata and target-association persistence contract for medialibrary.
type Store interface {
	SaveItem(ctx context.Context, item MediaItem) error
	GetItem(ctx context.Context, tenantID, id string) (MediaItem, error)
	ListItems(ctx context.Context, tenantID string, filter Filter) ([]MediaItem, error)
	DeleteItem(ctx context.Context, tenantID, id string) error
	AttachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
	DetachTarget(ctx context.Context, tenantID, mediaID string, target Target) error
	ListByTarget(ctx context.Context, tenantID string, target Target) ([]MediaItem, error)
	CountTargets(ctx context.Context, tenantID, mediaID string) (int, error)
	GetUsage(ctx context.Context, tenantID string, owner Owner) (UsageSummary, error)
}

// MemoryStore is a thread-safe, tenant-isolated in-memory implementation of Store.
type MemoryStore struct {
	mu           sync.RWMutex
	items        map[string]map[string]MediaItem
	mediaTargets map[string]map[string]map[Target]struct{}
	targetMedia  map[string]map[Target]map[string]struct{}
}

// NewMemoryStore creates a new empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items:        make(map[string]map[string]MediaItem),
		mediaTargets: make(map[string]map[string]map[Target]struct{}),
		targetMedia:  make(map[string]map[Target]map[string]struct{}),
	}
}

func (m *MemoryStore) SaveItem(ctx context.Context, item MediaItem) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.items[item.TenantID] == nil {
		m.items[item.TenantID] = make(map[string]MediaItem)
	}
	m.items[item.TenantID][item.ID] = item.Clone()
	return nil
}

func (m *MemoryStore) GetItem(ctx context.Context, tenantID, id string) (MediaItem, error) {
	if err := ctx.Err(); err != nil {
		return MediaItem{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	tenantItems := m.items[tenantID]
	if tenantItems == nil {
		return MediaItem{}, ErrNotFound
	}
	item, ok := tenantItems[id]
	if !ok {
		return MediaItem{}, ErrNotFound
	}
	return item.Clone(), nil
}

func (m *MemoryStore) ListItems(ctx context.Context, tenantID string, filter Filter) ([]MediaItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	tenantItems := m.items[tenantID]
	if len(tenantItems) == 0 {
		return []MediaItem{}, nil
	}

	var targetSet map[string]struct{}
	if !filter.Target.IsZero() {
		if m.targetMedia[tenantID] != nil {
			targetSet = m.targetMedia[tenantID][filter.Target]
		}
		if len(targetSet) == 0 {
			return []MediaItem{}, nil
		}
	}

	search := strings.ToLower(strings.TrimSpace(filter.Search))
	tag := strings.TrimSpace(filter.Tag)

	out := make([]MediaItem, 0)
	for _, item := range tenantItems {
		if targetSet != nil {
			if _, ok := targetSet[item.ID]; !ok {
				continue
			}
		}
		if !matchesFilter(item, filter, tag, search) {
			continue
		}
		out = append(out, item.Clone())
	}

	sortMediaItems(out)
	return paginateMediaItems(out, filter.Offset, filter.Limit), nil
}

func (m *MemoryStore) DeleteItem(ctx context.Context, tenantID, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	tenantItems := m.items[tenantID]
	if tenantItems == nil {
		return ErrNotFound
	}
	if _, ok := tenantItems[id]; !ok {
		return ErrNotFound
	}
	delete(tenantItems, id)

	if m.mediaTargets[tenantID] != nil {
		for target := range m.mediaTargets[tenantID][id] {
			if m.targetMedia[tenantID] != nil && m.targetMedia[tenantID][target] != nil {
				delete(m.targetMedia[tenantID][target], id)
				if len(m.targetMedia[tenantID][target]) == 0 {
					delete(m.targetMedia[tenantID], target)
				}
			}
		}
		delete(m.mediaTargets[tenantID], id)
	}
	return nil
}

func (m *MemoryStore) AttachTarget(ctx context.Context, tenantID, mediaID string, target Target) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.items[tenantID] == nil {
		return ErrNotFound
	}
	if _, ok := m.items[tenantID][mediaID]; !ok {
		return ErrNotFound
	}

	if m.mediaTargets[tenantID] == nil {
		m.mediaTargets[tenantID] = make(map[string]map[Target]struct{})
	}
	if m.mediaTargets[tenantID][mediaID] == nil {
		m.mediaTargets[tenantID][mediaID] = make(map[Target]struct{})
	}
	m.mediaTargets[tenantID][mediaID][target] = struct{}{}

	if m.targetMedia[tenantID] == nil {
		m.targetMedia[tenantID] = make(map[Target]map[string]struct{})
	}
	if m.targetMedia[tenantID][target] == nil {
		m.targetMedia[tenantID][target] = make(map[string]struct{})
	}
	m.targetMedia[tenantID][target][mediaID] = struct{}{}
	return nil
}

func (m *MemoryStore) DetachTarget(ctx context.Context, tenantID, mediaID string, target Target) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.mediaTargets[tenantID] != nil && m.mediaTargets[tenantID][mediaID] != nil {
		delete(m.mediaTargets[tenantID][mediaID], target)
		if len(m.mediaTargets[tenantID][mediaID]) == 0 {
			delete(m.mediaTargets[tenantID], mediaID)
		}
	}
	if m.targetMedia[tenantID] != nil && m.targetMedia[tenantID][target] != nil {
		delete(m.targetMedia[tenantID][target], mediaID)
		if len(m.targetMedia[tenantID][target]) == 0 {
			delete(m.targetMedia[tenantID], target)
		}
	}
	return nil
}

func (m *MemoryStore) ListByTarget(ctx context.Context, tenantID string, target Target) ([]MediaItem, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.targetMedia[tenantID] == nil || len(m.targetMedia[tenantID][target]) == 0 {
		return []MediaItem{}, nil
	}
	tenantItems := m.items[tenantID]
	out := make([]MediaItem, 0, len(m.targetMedia[tenantID][target]))
	for mediaID := range m.targetMedia[tenantID][target] {
		if item, ok := tenantItems[mediaID]; ok {
			out = append(out, item.Clone())
		}
	}
	sortMediaItems(out)
	return out, nil
}

func (m *MemoryStore) CountTargets(ctx context.Context, tenantID, mediaID string) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.mediaTargets[tenantID] == nil {
		return 0, nil
	}
	return len(m.mediaTargets[tenantID][mediaID]), nil
}

func (m *MemoryStore) GetUsage(ctx context.Context, tenantID string, owner Owner) (UsageSummary, error) {
	if err := ctx.Err(); err != nil {
		return UsageSummary{}, err
	}
	m.mu.RLock()
	defer m.mu.RUnlock()

	summary := UsageSummary{
		Owner:        owner,
		ByKind:       make(map[MediaKind]int64),
		ByCollection: make(map[string]int64),
	}
	tenantItems := m.items[tenantID]
	for _, item := range tenantItems {
		if item.Owner.Kind != owner.Kind || item.Owner.ID != owner.ID {
			continue
		}
		bytes := item.TotalBytes()
		summary.TotalBytes += bytes
		summary.FileCount++
		summary.ByKind[item.Kind] += bytes
		summary.ByCollection[item.Collection] += bytes
	}
	return summary, nil
}

func matchesFilter(item MediaItem, filter Filter, tag, search string) bool {
	if !filter.Owner.IsZero() {
		if item.Owner.Kind != filter.Owner.Kind || item.Owner.ID != filter.Owner.ID {
			return false
		}
	}
	if filter.Collection != "" && item.Collection != filter.Collection {
		return false
	}
	if filter.Kind != "" && item.Kind != filter.Kind {
		return false
	}
	if tag != "" && !slices.Contains(item.Tags, tag) {
		return false
	}
	if search != "" {
		found := strings.Contains(strings.ToLower(item.Filename), search) ||
			strings.Contains(strings.ToLower(item.OriginalName), search) ||
			strings.Contains(strings.ToLower(item.Collection), search)
		if !found {
			for _, t := range item.Tags {
				if strings.Contains(strings.ToLower(t), search) {
					found = true
					break
				}
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func sortMediaItems(items []MediaItem) {
	slices.SortFunc(items, func(a, b MediaItem) int {
		if !a.CreatedAt.Equal(b.CreatedAt) {
			if a.CreatedAt.After(b.CreatedAt) {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.ID, b.ID)
	})
}

func paginateMediaItems(items []MediaItem, offset, limit int) []MediaItem {
	if offset < 0 {
		offset = 0
	}
	if offset >= len(items) {
		return []MediaItem{}
	}
	items = items[offset:]
	if limit > 0 && limit < len(items) {
		items = items[:limit]
	}
	return items
}
