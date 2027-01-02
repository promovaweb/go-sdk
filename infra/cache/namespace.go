package cache

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode"
)

// NamespacedStore wraps a Store and prefixes every key with "<namespace>:"
// to isolate cache entries per tenant, service, or domain.
type NamespacedStore struct {
	store     Store
	namespace string
	prefix    string
}

// NewNamespace creates a NamespacedStore backed by store using the given namespace.
// It returns ErrInvalidNamespace if namespace is empty, contains whitespace, or
// contains the ':' separator.
func NewNamespace(store Store, namespace string) (*NamespacedStore, error) {
	if store == nil {
		return nil, errors.New("cache: store must not be nil")
	}
	if err := validateNamespace(namespace); err != nil {
		return nil, err
	}
	return &NamespacedStore{
		store:     store,
		namespace: namespace,
		prefix:    namespace + ":",
	}, nil
}

// Namespace returns the namespace name configured on this store.
func (n *NamespacedStore) Namespace() string {
	return n.namespace
}

// Get retrieves the value stored under "<namespace>:<key>".
func (n *NamespacedStore) Get(ctx context.Context, key string) ([]byte, error) {
	if err := validateKey(key); err != nil {
		return nil, err
	}
	return n.store.Get(ctx, n.prefix+key)
}

// Set stores value under "<namespace>:<key>" with the given ttl.
func (n *NamespacedStore) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if err := validateKey(key); err != nil {
		return err
	}
	return n.store.Set(ctx, n.prefix+key, value, ttl)
}

// Delete removes "<namespace>:<key>" from the underlying store.
func (n *NamespacedStore) Delete(ctx context.Context, key string) error {
	if err := validateKey(key); err != nil {
		return err
	}
	return n.store.Delete(ctx, n.prefix+key)
}

// Has reports whether "<namespace>:<key>" exists in the underlying store.
func (n *NamespacedStore) Has(ctx context.Context, key string) (bool, error) {
	if err := validateKey(key); err != nil {
		return false, err
	}
	return n.store.Has(ctx, n.prefix+key)
}

// Clear clears the underlying store.
func (n *NamespacedStore) Clear(ctx context.Context) error {
	return n.store.Clear(ctx)
}

func validateNamespace(ns string) error {
	if ns == "" || strings.ContainsRune(ns, ':') {
		return ErrInvalidNamespace
	}
	for _, r := range ns {
		if unicode.IsSpace(r) {
			return ErrInvalidNamespace
		}
	}
	return nil
}
