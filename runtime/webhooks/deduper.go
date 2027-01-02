package webhooks

import (
	"context"
	"sync"
	"time"
)

// DefaultDedupeTTL is the default retention window for deduplication entries.
const DefaultDedupeTTL = 24 * time.Hour

// Deduper tracks processed webhook event IDs to guarantee idempotent handling.
type Deduper interface {
	// Seen reports whether id was already seen within its TTL. If not seen,
	// implementations must record id with the given ttl and return (false, nil).
	Seen(ctx context.Context, id string, ttl time.Duration) (bool, error)
}

// MemoryDeduper is a concurrency-safe in-memory Deduper with automatic
// expiration cleanup.
type MemoryDeduper struct {
	mu      sync.Mutex
	entries map[string]time.Time
	now     func() time.Time
}

// NewMemoryDeduper creates a new empty MemoryDeduper.
func NewMemoryDeduper() *MemoryDeduper {
	return &MemoryDeduper{
		entries: make(map[string]time.Time),
		now:     time.Now,
	}
}

// Seen checks whether id is already recorded and unexpired. If not, it stores
// id with an expiration of now + ttl and returns (false, nil).
func (d *MemoryDeduper) Seen(ctx context.Context, id string, ttl time.Duration) (bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
	if ttl <= 0 {
		ttl = DefaultDedupeTTL
	}

	now := d.now()

	d.mu.Lock()
	defer d.mu.Unlock()

	d.purgeLocked(now)

	if exp, ok := d.entries[id]; ok && now.Before(exp) {
		return true, nil
	}

	d.entries[id] = now.Add(ttl)
	return false, nil
}

// Cleanup removes all expired entries from the deduper.
func (d *MemoryDeduper) Cleanup() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.purgeLocked(d.now())
}

// Len returns the number of currently active (unexpired) entries.
func (d *MemoryDeduper) Len() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.purgeLocked(d.now())
	return len(d.entries)
}

func (d *MemoryDeduper) purgeLocked(now time.Time) {
	for k, exp := range d.entries {
		if !now.Before(exp) {
			delete(d.entries, k)
		}
	}
}
