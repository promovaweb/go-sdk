package ratelimit

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync"
	"time"
)

// Store evaluates rate limit consumption atomically for a given key and policy.
type Store interface {
	// Allow consumes n units (n >= 1) for key under policy at timestamp now.
	Allow(ctx context.Context, key string, policy Policy, n int64, now time.Time) (Decision, error)

	// Reset removes any stored rate limit state for key.
	Reset(ctx context.Context, key string) error
}

type tokenBucketEntry struct {
	tokens     float64
	lastRefill time.Time
	expiresAt  time.Time
}

type slidingWindowEntry struct {
	timestamps []time.Time
	expiresAt  time.Time
}

// MemoryStore is a thread-safe in-memory rate limit Store supporting both
// Token Bucket and Sliding Window policies with expired-key pruning.
type MemoryStore struct {
	mu      sync.Mutex
	buckets map[string]*tokenBucketEntry
	windows map[string]*slidingWindowEntry
}

// NewMemoryStore creates an initialized in-memory Store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		buckets: make(map[string]*tokenBucketEntry),
		windows: make(map[string]*slidingWindowEntry),
	}
}

// Allow evaluates and updates the quota state for key atomically in memory.
func (s *MemoryStore) Allow(ctx context.Context, key string, policy Policy, n int64, now time.Time) (Decision, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return Decision{}, err
		}
	}
	if strings.TrimSpace(key) == "" {
		return Decision{}, ErrInvalidKey
	}
	if err := policy.Validate(); err != nil {
		return Decision{}, err
	}
	if n <= 0 {
		n = 1
	}
	now = now.UTC()

	s.mu.Lock()
	defer s.mu.Unlock()

	switch policy.EffectiveAlgorithm() {
	case AlgorithmSlidingWindow:
		return s.allowSlidingWindowLocked(key, policy, n, now), nil
	default:
		return s.allowTokenBucketLocked(key, policy, n, now), nil
	}
}

func (s *MemoryStore) allowTokenBucketLocked(key string, policy Policy, n int64, now time.Time) Decision {
	burst := float64(policy.EffectiveBurst())
	ratePerSec := float64(policy.Limit) / policy.Window.Seconds()

	entry, ok := s.buckets[key]
	if !ok || !now.Before(entry.expiresAt) {
		entry = &tokenBucketEntry{
			tokens:     burst,
			lastRefill: now,
		}
		s.buckets[key] = entry
	} else if now.After(entry.lastRefill) {
		elapsed := now.Sub(entry.lastRefill).Seconds()
		entry.tokens = math.Min(burst, entry.tokens+elapsed*ratePerSec)
		entry.lastRefill = now
	}

	// Keep idle entries alive long enough to refill completely.
	fullRefillDuration := time.Duration(math.Ceil((burst / ratePerSec) * float64(time.Second)))
	if fullRefillDuration < policy.Window {
		fullRefillDuration = policy.Window
	}
	entry.expiresAt = now.Add(fullRefillDuration)

	cost := float64(n)
	const eps = 1e-9

	if entry.tokens+eps >= cost {
		entry.tokens -= cost
		if entry.tokens < 0 {
			entry.tokens = 0
		}
		remaining := int64(math.Floor(entry.tokens + eps))
		deficitToFull := burst - entry.tokens
		resetAfter := time.Duration(0)
		if deficitToFull > eps && ratePerSec > 0 {
			resetAfter = time.Duration(math.Ceil((deficitToFull / ratePerSec) * float64(time.Second)))
		}
		return Decision{
			Allowed:    true,
			Limit:      policy.EffectiveBurst(),
			Remaining:  remaining,
			ResetAt:    now.Add(resetAfter),
			RetryAfter: 0,
		}
	}

	needed := cost - entry.tokens
	retryAfter := policy.Window
	if ratePerSec > 0 {
		retryAfter = time.Duration(math.Ceil((needed / ratePerSec) * float64(time.Second)))
		if retryAfter <= 0 {
			retryAfter = time.Millisecond
		}
	}
	deficitToFull := burst - entry.tokens
	resetAfter := retryAfter
	if deficitToFull > eps && ratePerSec > 0 {
		resetAfter = time.Duration(math.Ceil((deficitToFull / ratePerSec) * float64(time.Second)))
	}

	return Decision{
		Allowed:    false,
		Limit:      policy.EffectiveBurst(),
		Remaining:  int64(math.Floor(entry.tokens + eps)),
		ResetAt:    now.Add(resetAfter),
		RetryAfter: retryAfter,
	}
}

func (s *MemoryStore) allowSlidingWindowLocked(key string, policy Policy, n int64, now time.Time) Decision {
	cutoff := now.Add(-policy.Window)
	entry, ok := s.windows[key]
	if !ok || !now.Before(entry.expiresAt) {
		entry = &slidingWindowEntry{}
		s.windows[key] = entry
	}

	// Compact timestamps strictly after cutoff.
	validIdx := 0
	for _, ts := range entry.timestamps {
		if ts.After(cutoff) {
			entry.timestamps[validIdx] = ts
			validIdx++
		}
	}
	for i := validIdx; i < len(entry.timestamps); i++ {
		entry.timestamps[i] = time.Time{}
	}
	entry.timestamps = entry.timestamps[:validIdx]

	currentCount := int64(len(entry.timestamps))
	if currentCount+n <= policy.Limit {
		for i := int64(0); i < n; i++ {
			entry.timestamps = append(entry.timestamps, now)
		}
		entry.expiresAt = now.Add(policy.Window)
		remaining := policy.Limit - int64(len(entry.timestamps))
		resetAt := now.Add(policy.Window)
		if len(entry.timestamps) > 0 {
			resetAt = entry.timestamps[0].Add(policy.Window)
		}
		return Decision{
			Allowed:    true,
			Limit:      policy.Limit,
			Remaining:  remaining,
			ResetAt:    resetAt,
			RetryAfter: 0,
		}
	}

	entry.expiresAt = now.Add(policy.Window)
	retryAfter := policy.Window
	resetAt := now.Add(policy.Window)
	if len(entry.timestamps) > 0 {
		// Find when enough slots expire so n units can fit.
		needToExpire := (currentCount + n) - policy.Limit
		idx := int(needToExpire - 1)
		if idx < 0 {
			idx = 0
		}
		if idx >= len(entry.timestamps) {
			idx = len(entry.timestamps) - 1
		}
		unlockAt := entry.timestamps[idx].Add(policy.Window)
		if unlockAt.After(now) {
			retryAfter = unlockAt.Sub(now)
		} else {
			retryAfter = time.Millisecond
		}
		resetAt = entry.timestamps[0].Add(policy.Window)
	}

	remaining := policy.Limit - currentCount
	if remaining < 0 {
		remaining = 0
	}

	return Decision{
		Allowed:    false,
		Limit:      policy.Limit,
		Remaining:  remaining,
		ResetAt:    resetAt,
		RetryAfter: retryAfter,
	}
}

// Reset deletes any state tracked for key across both algorithms.
func (s *MemoryStore) Reset(ctx context.Context, key string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if strings.TrimSpace(key) == "" {
		return ErrInvalidKey
	}
	s.mu.Lock()
	delete(s.buckets, key)
	delete(s.windows, key)
	s.mu.Unlock()
	return nil
}

// Prune removes all entries that have expired at or before now, returning the
// number of keys evicted. Calling Prune periodically bounds memory usage.
func (s *MemoryStore) Prune(now time.Time) int {
	now = now.UTC()
	removed := 0

	s.mu.Lock()
	for k, b := range s.buckets {
		if !now.Before(b.expiresAt) {
			delete(s.buckets, k)
			removed++
		}
	}
	for k, w := range s.windows {
		if !now.Before(w.expiresAt) {
			delete(s.windows, k)
			removed++
		}
	}
	s.mu.Unlock()

	return removed
}

// Len returns the current number of active keys stored in memory.
func (s *MemoryStore) Len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.buckets) + len(s.windows)
}

// KeyValueCache matches infra/cache.Store by structural typing so callers can
// plug any distributed cache backend (Redis, Cloudflare KV, memory) without
// forcing a module dependency on infra/cache.
type KeyValueCache interface {
	Get(ctx context.Context, key string) ([]byte, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

type serializedState struct {
	Tokens     float64     `json:"tokens,omitempty"`
	LastRefill time.Time   `json:"last_refill,omitempty"`
	Timestamps []time.Time `json:"timestamps,omitempty"`
}

// CacheStore adapts any KeyValueCache (such as infra/cache.Store) into a
// ratelimit.Store with local mutex serialization and automatic key prefixing.
type CacheStore struct {
	mu     sync.Mutex
	cache  KeyValueCache
	prefix string
}

// NewCacheStore wraps a KeyValueCache (e.g. infra/cache.Store) as a Store.
// If prefix is empty, "ratelimit" is used.
func NewCacheStore(kv KeyValueCache, prefix string) (*CacheStore, error) {
	if kv == nil {
		return nil, ErrNilStore
	}
	p := strings.TrimSpace(prefix)
	if p == "" {
		p = "ratelimit"
	}
	return &CacheStore{
		cache:  kv,
		prefix: p,
	}, nil
}

func (s *CacheStore) storageKey(alg Algorithm, key string) string {
	return fmt.Sprintf("%s:%s:%s", s.prefix, alg, key)
}

// Allow reads, evaluates, and persists rate limit state in the underlying KeyValueCache.
func (s *CacheStore) Allow(ctx context.Context, key string, policy Policy, n int64, now time.Time) (Decision, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return Decision{}, err
		}
	}
	if strings.TrimSpace(key) == "" {
		return Decision{}, ErrInvalidKey
	}
	if err := policy.Validate(); err != nil {
		return Decision{}, err
	}
	if n <= 0 {
		n = 1
	}
	now = now.UTC()
	alg := policy.EffectiveAlgorithm()
	sk := s.storageKey(alg, key)

	s.mu.Lock()
	defer s.mu.Unlock()

	var state serializedState
	hasState := false
	raw, err := s.cache.Get(ctx, sk)
	if err == nil && len(raw) > 0 {
		if uErr := json.Unmarshal(raw, &state); uErr == nil {
			hasState = true
		}
	} else if err != nil && !isCacheMissError(err) {
		return Decision{}, err
	}

	temp := NewMemoryStore()
	if hasState {
		if alg == AlgorithmSlidingWindow {
			temp.windows[key] = &slidingWindowEntry{
				timestamps: state.Timestamps,
				expiresAt:  now.Add(policy.Window),
			}
		} else {
			temp.buckets[key] = &tokenBucketEntry{
				tokens:     state.Tokens,
				lastRefill: state.LastRefill,
				expiresAt:  now.Add(policy.Window * 2),
			}
		}
	}

	decision, err := temp.Allow(ctx, key, policy, n, now)
	if err != nil {
		return Decision{}, err
	}

	var updated serializedState
	ttl := policy.Window
	if alg == AlgorithmSlidingWindow {
		if w := temp.windows[key]; w != nil {
			updated.Timestamps = w.timestamps
		}
	} else {
		if b := temp.buckets[key]; b != nil {
			updated.Tokens = b.tokens
			updated.LastRefill = b.lastRefill
			if exp := b.expiresAt.Sub(now); exp > ttl {
				ttl = exp
			}
		}
	}

	encoded, err := json.Marshal(updated)
	if err != nil {
		return Decision{}, err
	}
	if err := s.cache.Set(ctx, sk, encoded, ttl); err != nil {
		return Decision{}, err
	}
	return decision, nil
}

// Reset removes state for key from the underlying KeyValueCache.
func (s *CacheStore) Reset(ctx context.Context, key string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if strings.TrimSpace(key) == "" {
		return ErrInvalidKey
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	err1 := s.cache.Delete(ctx, s.storageKey(AlgorithmTokenBucket, key))
	err2 := s.cache.Delete(ctx, s.storageKey(AlgorithmSlidingWindow, key))
	return errors.Join(err1, err2)
}

func isCacheMissError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "not found") || strings.Contains(msg, "cache miss") || strings.Contains(msg, "key not found")
}
