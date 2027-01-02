package scheduler

import (
	"context"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
)

var (
	// ErrInvalidLockKey is returned when Acquire is called with an empty key.
	ErrInvalidLockKey = errors.New("scheduler: invalid lock key")

	// ErrNilStore is returned when CacheLocker is used with a nil cache.Store.
	ErrNilStore = errors.New("scheduler: nil cache store")
)

const cacheLockPrefix = "scheduler:lock:"

// Locker coordinates exclusive execution keys across scheduler ticks or replicas.
type Locker interface {
	// Acquire attempts to claim key for the given ttl.
	// It returns (true, nil) when the lock is acquired, or (false, nil) when
	// key is already held and has not expired.
	Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error)
}

// MemoryLockerOption configures a MemoryLocker.
type MemoryLockerOption func(*MemoryLocker)

// WithLockerClock overrides the time source used by MemoryLocker for TTL checks.
func WithLockerClock(fn func() time.Time) MemoryLockerOption {
	return func(l *MemoryLocker) {
		if fn != nil {
			l.now = fn
		}
	}
}

type lockEntry struct {
	expiresAt time.Time
	hasExpiry bool
}

func (e lockEntry) isExpired(now time.Time) bool {
	return e.hasExpiry && !now.Before(e.expiresAt)
}

// MemoryLocker is a thread-safe in-memory implementation of Locker.
type MemoryLocker struct {
	mu      sync.Mutex
	entries map[string]lockEntry
	now     func() time.Time
}

// NewMemoryLocker creates a new thread-safe in-memory Locker.
func NewMemoryLocker(opts ...MemoryLockerOption) *MemoryLocker {
	l := &MemoryLocker{
		entries: make(map[string]lockEntry),
		now:     time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// Acquire claims key in memory for ttl if it is not currently held.
func (l *MemoryLocker) Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return false, ErrInvalidLockKey
	}

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.entries == nil {
		l.entries = make(map[string]lockEntry)
	}
	clock := l.now
	if clock == nil {
		clock = time.Now
	}

	now := clock()
	for k, entry := range l.entries {
		if entry.isExpired(now) {
			delete(l.entries, k)
		}
	}

	if existing, ok := l.entries[key]; ok && !existing.isExpired(now) {
		return false, nil
	}

	var entry lockEntry
	if ttl > 0 {
		entry.hasExpiry = true
		entry.expiresAt = now.Add(ttl)
	}
	l.entries[key] = entry
	return true, nil
}

type cacheLocker struct {
	mu    sync.Mutex
	store cache.Store
}

// CacheLocker adapts a cache.Store to the Locker interface so multiple
// scheduler replicas sharing the same cache backend avoid duplicate runs.
func CacheLocker(store cache.Store) Locker {
	return &cacheLocker{store: store}
}

func (l *cacheLocker) Acquire(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
	if l.store == nil {
		return false, ErrNilStore
	}
	key = strings.TrimSpace(key)
	if key == "" {
		return false, ErrInvalidLockKey
	}

	lockKey := cacheLockPrefix + key

	l.mu.Lock()
	defer l.mu.Unlock()

	exists, err := l.store.Has(ctx, lockKey)
	if err != nil {
		return false, err
	}
	if exists {
		return false, nil
	}

	if err := l.store.Set(ctx, lockKey, []byte("1"), ttl); err != nil {
		return false, err
	}
	return true, nil
}
