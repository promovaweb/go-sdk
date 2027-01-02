package auth

import (
	"sync"
	"time"
)

// DefaultMaxRateLimiterEntries caps the number of distinct keys tracked in memory.
const DefaultMaxRateLimiterEntries = 10000

// rateEntry tracks attempts within the current fixed window for one key.
type rateEntry struct {
	// count is the number of hits recorded in the active window.
	count int
	// resetAt is the instant when the active window expires.
	resetAt time.Time
}

// RateLimiter enforces a bounded in-memory fixed-window rate limit per key.
type RateLimiter struct {
	// mu guards hits.
	mu sync.Mutex
	// hits maps rate-limit keys to their active window state.
	hits map[string]rateEntry
	// limit is the maximum number of attempts allowed per window.
	limit int
	// window is the duration of each fixed window.
	window time.Duration
	// maxEntries caps the number of keys held in memory simultaneously.
	maxEntries int
}

// NewRateLimiter constructs a RateLimiter allowing limit hits per window.
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	return &RateLimiter{
		hits:       make(map[string]rateEntry),
		limit:      limit,
		window:     window,
		maxEntries: DefaultMaxRateLimiterEntries,
	}
}

// Hit records one attempt for key at now and returns the number of seconds the
// caller must wait when over the limit, or 0 when allowed.
func (l *RateLimiter) Hit(key string, now time.Time) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	if len(l.hits) >= l.maxEntries {
		l.pruneLocked(now)
	}
	entry, ok := l.hits[key]
	if !ok || !entry.resetAt.After(now) {
		if !ok && len(l.hits) >= l.maxEntries {
			l.evictOldestLocked()
		}
		l.hits[key] = rateEntry{count: 1, resetAt: now.Add(l.window)}
		return 0
	}
	entry.count++
	l.hits[key] = entry
	if entry.count > l.limit {
		rem := entry.resetAt.Sub(now)
		secs := int(rem / time.Second)
		if rem%time.Second != 0 {
			secs++
		}
		return secs
	}
	return 0
}

// Reset clears the recorded attempts for key (for example, after a valid login).
func (l *RateLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.hits, key)
}

// pruneLocked deletes expired entries while l.mu is held.
func (l *RateLimiter) pruneLocked(now time.Time) {
	for k, e := range l.hits {
		if !e.resetAt.After(now) {
			delete(l.hits, k)
		}
	}
}

// evictOldestLocked removes the entry with the earliest resetAt while l.mu is held.
func (l *RateLimiter) evictOldestLocked() {
	var oldestKey string
	var oldestTime time.Time
	first := true
	for k, e := range l.hits {
		if first || e.resetAt.Before(oldestTime) {
			oldestKey = k
			oldestTime = e.resetAt
			first = false
		}
	}
	delete(l.hits, oldestKey)
}
