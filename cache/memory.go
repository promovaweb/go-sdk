package cache

import (
	"bytes"
	"container/list"
	"context"
	"sync"
	"time"
)

// Stats holds runtime counters for a MemoryStore.
type Stats struct {
	Hits      int64
	Misses    int64
	Evictions int64
	Entries   int
}

// MemoryOption configures a MemoryStore created by NewMemoryStore.
type MemoryOption func(*MemoryStore)

// WithMaxEntries sets the maximum number of entries held by the MemoryStore.
// When the store is full, the least recently used entry is evicted.
// Non-positive values disable the entry limit.
func WithMaxEntries(max int) MemoryOption {
	return func(s *MemoryStore) {
		if max > 0 {
			s.maxEntries = max
		} else {
			s.maxEntries = 0
		}
	}
}

// WithClock overrides the time source used for TTL calculations.
// It is primarily intended for deterministic tests without time.Sleep.
func WithClock(clock func() time.Time) MemoryOption {
	return func(s *MemoryStore) {
		if clock != nil {
			s.now = clock
		}
	}
}

// WithDefaultTTL sets the fallback TTL used by Set when ttl <= 0.
// Non-positive values disable the default TTL (entries do not expire unless
// a positive ttl is passed to Set).
func WithDefaultTTL(ttl time.Duration) MemoryOption {
	return func(s *MemoryStore) {
		if ttl > 0 {
			s.defaultTTL = ttl
		} else {
			s.defaultTTL = 0
		}
	}
}

type memoryEntry struct {
	key       string
	value     []byte
	expiresAt time.Time
	hasExpiry bool
	element   *list.Element
}

func (e *memoryEntry) isExpired(now time.Time) bool {
	return e.hasExpiry && !now.Before(e.expiresAt)
}

// MemoryStore is a concurrency-safe, in-memory implementation of Store with
// TTL expiration, deterministic LRU eviction, and defensive byte copying.
type MemoryStore struct {
	mu         sync.RWMutex
	entries    map[string]*memoryEntry
	order      *list.List // front = most recently used, back = least recently used
	maxEntries int
	defaultTTL time.Duration
	now        func() time.Time

	hits      int64
	misses    int64
	evictions int64
}

// NewMemoryStore creates a new MemoryStore configured with the provided options.
func NewMemoryStore(opts ...MemoryOption) *MemoryStore {
	s := &MemoryStore{
		entries: make(map[string]*memoryEntry),
		order:   list.New(),
		now:     time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(s)
		}
	}
	return s
}

// Get retrieves a defensive copy of the value stored under key.
func (s *MemoryStore) Get(ctx context.Context, key string) ([]byte, error) {
	if err := checkContext(ctx); err != nil {
		return nil, err
	}
	if err := validateKey(key); err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	entry, ok := s.entries[key]
	if !ok {
		s.misses++
		return nil, ErrNotFound
	}

	if entry.isExpired(s.now()) {
		s.removeEntryLocked(entry)
		s.misses++
		return nil, ErrNotFound
	}

	s.order.MoveToFront(entry.element)
	s.hits++
	return bytes.Clone(entry.value), nil
}

// Set stores a defensive copy of value under key with the specified ttl.
// If ttl <= 0, the store's default TTL is applied when configured.
func (s *MemoryStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	if err := validateKey(key); err != nil {
		return err
	}

	effectiveTTL := ttl
	if effectiveTTL <= 0 {
		effectiveTTL = s.defaultTTL
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	var expiresAt time.Time
	hasExpiry := effectiveTTL > 0
	if hasExpiry {
		expiresAt = now.Add(effectiveTTL)
	}

	cloned := bytes.Clone(value)

	if existing, ok := s.entries[key]; ok {
		existing.value = cloned
		existing.expiresAt = expiresAt
		existing.hasExpiry = hasExpiry
		s.order.MoveToFront(existing.element)
		return nil
	}

	if s.maxEntries > 0 && len(s.entries) >= s.maxEntries {
		s.sweepLocked(now)
		for len(s.entries) >= s.maxEntries {
			back := s.order.Back()
			if back == nil {
				break
			}
			evicted := back.Value.(*memoryEntry)
			s.removeEntryLocked(evicted)
			s.evictions++
		}
	}

	entry := &memoryEntry{
		key:       key,
		value:     cloned,
		expiresAt: expiresAt,
		hasExpiry: hasExpiry,
	}
	entry.element = s.order.PushFront(entry)
	s.entries[key] = entry
	return nil
}

// Delete removes key from the store.
func (s *MemoryStore) Delete(ctx context.Context, key string) error {
	if err := checkContext(ctx); err != nil {
		return err
	}
	if err := validateKey(key); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if entry, ok := s.entries[key]; ok {
		s.removeEntryLocked(entry)
	}
	return nil
}

// Has reports whether key exists in the store and has not expired.
func (s *MemoryStore) Has(ctx context.Context, key string) (bool, error) {
	if err := checkContext(ctx); err != nil {
		return false, err
	}
	if err := validateKey(key); err != nil {
		return false, err
	}

	s.mu.RLock()
	entry, ok := s.entries[key]
	if !ok {
		s.mu.RUnlock()
		return false, nil
	}
	expired := entry.isExpired(s.now())
	s.mu.RUnlock()

	if expired {
		s.mu.Lock()
		if current, exists := s.entries[key]; exists && current.isExpired(s.now()) {
			s.removeEntryLocked(current)
		}
		s.mu.Unlock()
		return false, nil
	}

	return true, nil
}

// Clear removes all entries from the store.
func (s *MemoryStore) Clear(ctx context.Context) error {
	if err := checkContext(ctx); err != nil {
		return err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	clear(s.entries)
	s.order.Init()
	return nil
}

// Sweep removes all expired entries from the store and returns the number of
// entries removed.
func (s *MemoryStore) Sweep() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.sweepLocked(s.now())
}

// Stats returns a snapshot of the store's hit, miss, eviction, and entry counts.
func (s *MemoryStore) Stats() Stats {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return Stats{
		Hits:      s.hits,
		Misses:    s.misses,
		Evictions: s.evictions,
		Entries:   len(s.entries),
	}
}

func (s *MemoryStore) removeEntryLocked(entry *memoryEntry) {
	delete(s.entries, entry.key)
	if entry.element != nil {
		s.order.Remove(entry.element)
		entry.element = nil
	}
}

func (s *MemoryStore) sweepLocked(now time.Time) int {
	removed := 0
	for _, entry := range s.entries {
		if entry.isExpired(now) {
			s.removeEntryLocked(entry)
			removed++
		}
	}
	return removed
}
