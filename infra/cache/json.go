package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// GetJSON retrieves the raw bytes stored under key and unmarshals them into T.
// It returns ErrNotFound if key does not exist or has expired.
func GetJSON[T any](ctx context.Context, store Store, key string) (T, error) {
	var zero T
	if store == nil {
		return zero, errors.New("cache: store must not be nil")
	}

	raw, err := store.Get(ctx, key)
	if err != nil {
		return zero, err
	}

	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return zero, fmt.Errorf("cache: unmarshal %q: %w", key, err)
	}
	return value, nil
}

// SetJSON marshals value as JSON and stores it under key with the given ttl.
func SetJSON[T any](ctx context.Context, store Store, key string, value T, ttl time.Duration) error {
	if store == nil {
		return errors.New("cache: store must not be nil")
	}

	raw, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache: marshal %q: %w", key, err)
	}
	return store.Set(ctx, key, raw, ttl)
}

// Remember returns the cached JSON value for key if present. On a cache miss
// (ErrNotFound), it invokes loader, stores the returned value with ttl, and
// returns it. If loader fails, the error is returned without populating the cache.
func Remember[T any](ctx context.Context, store Store, key string, ttl time.Duration, loader func(context.Context) (T, error)) (T, error) {
	var zero T
	if store == nil {
		return zero, errors.New("cache: store must not be nil")
	}
	if loader == nil {
		return zero, errors.New("cache: loader must not be nil")
	}

	cached, err := GetJSON[T](ctx, store, key)
	if err == nil {
		return cached, nil
	}
	if !errors.Is(err, ErrNotFound) {
		return zero, err
	}

	value, err := loader(ctx)
	if err != nil {
		return zero, err
	}

	if err := SetJSON(ctx, store, key, value, ttl); err != nil {
		return zero, err
	}
	return value, nil
}
