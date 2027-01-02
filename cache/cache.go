// Package cache provides a standard-library-only caching abstraction with an
// in-memory LRU/TTL store, tenant/service namespacing, and generic JSON helpers.
package cache

import (
	"context"
	"errors"
	"strings"
	"time"
)

var (
	// ErrNotFound is returned when a key does not exist in the store or has expired.
	ErrNotFound = errors.New("cache: key not found")

	// ErrInvalidKey is returned when a cache key is empty or contains only whitespace.
	ErrInvalidKey = errors.New("cache: invalid key")

	// ErrInvalidNamespace is returned when a namespace is empty, contains whitespace,
	// or contains the ':' separator.
	ErrInvalidNamespace = errors.New("cache: invalid namespace")
)

// Store defines a minimal, backend-agnostic key-value cache interface.
type Store interface {
	// Get retrieves the value stored under key.
	// It returns ErrNotFound when the key is missing or expired.
	Get(ctx context.Context, key string) ([]byte, error)

	// Set stores value under key with the given time-to-live duration.
	// A non-positive ttl uses the store's default TTL or stores without expiration.
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error

	// Delete removes key from the store. Deleting a missing key is a no-op.
	Delete(ctx context.Context, key string) error

	// Has reports whether key exists in the store and has not expired.
	Has(ctx context.Context, key string) (bool, error)

	// Clear removes all entries from the store.
	Clear(ctx context.Context) error
}

func validateKey(key string) error {
	if strings.TrimSpace(key) == "" {
		return ErrInvalidKey
	}
	return nil
}

func checkContext(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}
