package sdkmcp

import (
	"sync"
	"time"
)

// rateUnit records one weighted consumption timestamp inside a sliding window.
type rateUnit struct {
	// at is the UTC timestamp when the units were consumed.
	at time.Time
	// cost is the number of units consumed by the call.
	cost int
}

// toolLimiter enforces a weighted sliding-window rate limit per bucket key and
// prunes expired keys so memory never grows without bound.
type toolLimiter struct {
	// mu guards buckets.
	mu sync.Mutex
	// maxUnits is the maximum units permitted within window.
	maxUnits int
	// window is the sliding window duration.
	window time.Duration
	// buckets maps bucket keys to active rateUnit entries.
	buckets map[string][]rateUnit
}

// newToolLimiter constructs a sliding-window toolLimiter.
func newToolLimiter(maxUnits int, window time.Duration) *toolLimiter {
	return &toolLimiter{
		maxUnits: maxUnits,
		window:   window,
		buckets:  make(map[string][]rateUnit),
	}
}

// pruneExpiredLocked removes expired entries across all buckets and deletes
// buckets that have no remaining active entries while l.mu is held.
func (l *toolLimiter) pruneExpiredLocked(cutoff time.Time) {
	for k, entries := range l.buckets {
		kept := entries[:0]
		for _, e := range entries {
			if e.at.After(cutoff) {
				kept = append(kept, e)
			}
		}
		if len(kept) == 0 {
			delete(l.buckets, k)
		} else {
			l.buckets[k] = kept
		}
	}
}

// allow attempts to consume cost units for key at now. It returns true when
// allowed, or false when consuming cost would exceed maxUnits within window.
func (l *toolLimiter) allow(key string, cost int, now time.Time) bool {
	if cost <= 0 {
		cost = 1
	}
	cutoff := now.Add(-l.window)

	l.mu.Lock()
	defer l.mu.Unlock()

	l.pruneExpiredLocked(cutoff)

	entries := l.buckets[key]
	used := 0
	for _, e := range entries {
		used += e.cost
	}
	if used+cost > l.maxUnits {
		return false
	}
	l.buckets[key] = append(entries, rateUnit{at: now, cost: cost})
	return true
}
