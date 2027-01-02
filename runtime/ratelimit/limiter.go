package ratelimit

import (
	"context"
	"time"
)

// LimiterOption configures a Limiter.
type LimiterOption func(*Limiter)

// WithClock overrides the clock used by Limiter (defaults to time.Now).
func WithClock(clock func() time.Time) LimiterOption {
	return func(l *Limiter) {
		if clock != nil {
			l.clock = clock
		}
	}
}

// Limiter evaluates rate limit requests against a backing Store.
type Limiter struct {
	store Store
	clock func() time.Time
}

// NewLimiter constructs a Limiter over store. If store is nil, NewMemoryStore() is used.
func NewLimiter(store Store, opts ...LimiterOption) *Limiter {
	if store == nil {
		store = NewMemoryStore()
	}
	l := &Limiter{
		store: store,
		clock: time.Now,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(l)
		}
	}
	return l
}

// Allow checks whether 1 request for key is permitted under policy.
func (l *Limiter) Allow(ctx context.Context, key string, policy Policy) (Decision, error) {
	return l.AllowN(ctx, key, policy, 1)
}

// AllowN checks whether n units (n >= 1) for key are permitted under policy.
func (l *Limiter) AllowN(ctx context.Context, key string, policy Policy, n int64) (Decision, error) {
	if l == nil || l.store == nil {
		return Decision{}, ErrNilLimiter
	}
	if n <= 0 {
		n = 1
	}
	return l.store.Allow(ctx, key, policy, n, l.clock().UTC())
}

// Reset clears stored quota state for key.
func (l *Limiter) Reset(ctx context.Context, key string) error {
	if l == nil || l.store == nil {
		return ErrNilLimiter
	}
	return l.store.Reset(ctx, key)
}

// Store returns the underlying Store backing the Limiter.
func (l *Limiter) Store() Store {
	if l == nil {
		return nil
	}
	return l.store
}
