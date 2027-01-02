package comments

import (
	"cmp"
	"context"
	"slices"
	"sync"
	"time"
)

// Store defines the persistence contract for comments, isolated by tenantID.
type Store interface {
	Create(ctx context.Context, c Comment) error
	Get(ctx context.Context, tenantID, id string) (Comment, error)
	Update(ctx context.Context, c Comment) error
	List(ctx context.Context, tenantID string, filter Filter) ([]Comment, error)
	IncrementReplyCount(ctx context.Context, tenantID, id string, delta int) error
	AddReaction(ctx context.Context, tenantID, commentID, emoji, userID string, now time.Time) (added bool, err error)
	RemoveReaction(ctx context.Context, tenantID, commentID, emoji, userID string) (removed bool, err error)
}

// MemoryStore is a thread-safe, in-memory Store isolated by TenantID.
type MemoryStore struct {
	mu      sync.RWMutex
	tenants map[string]map[string]Comment
}

// NewMemoryStore creates an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tenants: make(map[string]map[string]Comment),
	}
}

// Create stores a new comment in the tenant partition.
func (s *MemoryStore) Create(_ context.Context, c Comment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.tenants[c.TenantID]
	if bucket == nil {
		bucket = make(map[string]Comment)
		s.tenants[c.TenantID] = bucket
	}
	bucket[c.ID] = c.Clone()
	return nil
}

// Get retrieves a comment by tenantID and id.
func (s *MemoryStore) Get(_ context.Context, tenantID, id string) (Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bucket := s.tenants[tenantID]
	if bucket == nil {
		return Comment{}, ErrNotFound
	}
	c, ok := bucket[id]
	if !ok {
		return Comment{}, ErrNotFound
	}
	return c.Clone(), nil
}

// Update replaces an existing comment within its tenant partition.
func (s *MemoryStore) Update(_ context.Context, c Comment) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.tenants[c.TenantID]
	if bucket == nil {
		return ErrNotFound
	}
	if _, ok := bucket[c.ID]; !ok {
		return ErrNotFound
	}
	bucket[c.ID] = c.Clone()
	return nil
}

// List returns comments matching filter for tenantID, ordered with pinned
// comments first and then by CreatedAt ascending.
func (s *MemoryStore) List(_ context.Context, tenantID string, filter Filter) ([]Comment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	bucket := s.tenants[tenantID]
	if len(bucket) == 0 {
		return nil, nil
	}

	var out []Comment
	for _, c := range bucket {
		if !matchesFilter(c, filter) {
			continue
		}
		out = append(out, c.Clone())
	}

	slices.SortFunc(out, func(a, b Comment) int {
		if a.Pinned != b.Pinned {
			if a.Pinned {
				return -1
			}
			return 1
		}
		if !a.CreatedAt.Equal(b.CreatedAt) {
			if a.CreatedAt.Before(b.CreatedAt) {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.ID, b.ID)
	})

	if filter.Offset > 0 {
		if filter.Offset >= len(out) {
			return nil, nil
		}
		out = out[filter.Offset:]
	}
	if filter.Limit > 0 && len(out) > filter.Limit {
		out = out[:filter.Limit]
	}
	return out, nil
}

// IncrementReplyCount adjusts ReplyCount on a comment by delta.
func (s *MemoryStore) IncrementReplyCount(_ context.Context, tenantID, id string, delta int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.tenants[tenantID]
	if bucket == nil {
		return ErrNotFound
	}
	c, ok := bucket[id]
	if !ok {
		return ErrNotFound
	}
	c.ReplyCount += delta
	if c.ReplyCount < 0 {
		c.ReplyCount = 0
	}
	bucket[id] = c
	return nil
}

// AddReaction idempotently adds userID's emoji reaction to a comment.
func (s *MemoryStore) AddReaction(_ context.Context, tenantID, commentID, emoji, userID string, _ time.Time) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.tenants[tenantID]
	if bucket == nil {
		return false, ErrNotFound
	}
	c, ok := bucket[commentID]
	if !ok {
		return false, ErrNotFound
	}

	for i := range c.Reactions {
		if c.Reactions[i].Emoji == emoji {
			if slices.Contains(c.Reactions[i].Users, userID) {
				return false, nil
			}
			c.Reactions[i].Users = append(c.Reactions[i].Users, userID)
			c.Reactions[i].Count = len(c.Reactions[i].Users)
			bucket[commentID] = c
			return true, nil
		}
	}

	c.Reactions = append(c.Reactions, ReactionSummary{
		Emoji: emoji,
		Count: 1,
		Users: []string{userID},
	})
	bucket[commentID] = c
	return true, nil
}

// RemoveReaction idempotently removes userID's emoji reaction from a comment.
func (s *MemoryStore) RemoveReaction(_ context.Context, tenantID, commentID, emoji, userID string) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	bucket := s.tenants[tenantID]
	if bucket == nil {
		return false, ErrNotFound
	}
	c, ok := bucket[commentID]
	if !ok {
		return false, ErrNotFound
	}

	for i := range c.Reactions {
		if c.Reactions[i].Emoji != emoji {
			continue
		}
		idx := slices.Index(c.Reactions[i].Users, userID)
		if idx < 0 {
			return false, nil
		}
		c.Reactions[i].Users = slices.Delete(c.Reactions[i].Users, idx, idx+1)
		c.Reactions[i].Count = len(c.Reactions[i].Users)
		if c.Reactions[i].Count == 0 {
			c.Reactions = slices.Delete(c.Reactions, i, i+1)
		}
		bucket[commentID] = c
		return true, nil
	}
	return false, nil
}

func matchesFilter(c Comment, f Filter) bool {
	if f.Target != nil {
		if c.Target.Type != f.Target.Type || c.Target.ID != f.Target.ID {
			return false
		}
	}
	if f.ParentID != nil && c.ParentID != *f.ParentID {
		return false
	}
	if f.RootID != "" && c.RootID != f.RootID {
		return false
	}
	if f.AuthorID != "" && c.AuthorID != f.AuthorID {
		return false
	}
	if !f.IncludeInternal && c.Internal {
		return false
	}
	if !f.IncludeDeleted && c.DeletedAt != nil {
		return false
	}
	if f.OnlyPinned && !c.Pinned {
		return false
	}
	if f.Resolved != nil && c.Resolved != *f.Resolved {
		return false
	}
	return true
}
