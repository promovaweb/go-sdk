package storage

import (
	"context"
	"errors"
	"io"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
)

// TenantStore wraps a Store with fail-closed multi-tenant key isolation.
// Every operation requires a valid tenant in ctx via tenant.FromContext and
// namespaces keys under "<tenantID>/", stripping the prefix from responses.
type TenantStore struct {
	store Store
}

// NewTenantStore creates a fail-closed multi-tenant wrapper around store.
func NewTenantStore(store Store) *TenantStore {
	return &TenantStore{store: store}
}

func (t *TenantStore) tenantPrefix(ctx context.Context) (string, error) {
	if t == nil || t.store == nil {
		return "", errors.New("storage: nil underlying store")
	}
	id, ok := tenant.FromContext(ctx)
	if !ok {
		return "", tenant.ErrMissingTenant
	}
	return id + "/", nil
}

// Put stores an object under the current tenant's namespace.
func (t *TenantStore) Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error) {
	prefix, err := t.tenantPrefix(ctx)
	if err != nil {
		return ObjectInfo{}, err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	info, err := t.store.Put(ctx, prefix+clean, r, opts)
	if err != nil {
		return ObjectInfo{}, err
	}
	info.Key = strings.TrimPrefix(info.Key, prefix)
	return info, nil
}

// Get retrieves an object from the current tenant's namespace.
func (t *TenantStore) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	prefix, err := t.tenantPrefix(ctx)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	rc, info, err := t.store.Get(ctx, prefix+clean)
	if err != nil {
		return nil, ObjectInfo{}, err
	}
	info.Key = strings.TrimPrefix(info.Key, prefix)
	return rc, info, nil
}

// Stat retrieves object metadata from the current tenant's namespace.
func (t *TenantStore) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	prefix, err := t.tenantPrefix(ctx)
	if err != nil {
		return ObjectInfo{}, err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	info, err := t.store.Stat(ctx, prefix+clean)
	if err != nil {
		return ObjectInfo{}, err
	}
	info.Key = strings.TrimPrefix(info.Key, prefix)
	return info, nil
}

// Delete removes an object from the current tenant's namespace.
func (t *TenantStore) Delete(ctx context.Context, key string) error {
	prefix, err := t.tenantPrefix(ctx)
	if err != nil {
		return err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return err
	}
	return t.store.Delete(ctx, prefix+clean)
}

// List returns metadata for objects within the current tenant's namespace,
// stripping the "<tenantID>/" prefix from each returned ObjectInfo.Key.
func (t *TenantStore) List(ctx context.Context, prefix string) ([]ObjectInfo, error) {
	tPrefix, err := t.tenantPrefix(ctx)
	if err != nil {
		return nil, err
	}
	clean, err := cleanPrefix(prefix)
	if err != nil {
		return nil, err
	}
	items, err := t.store.List(ctx, tPrefix+clean)
	if err != nil {
		return nil, err
	}
	for i := range items {
		items[i].Key = strings.TrimPrefix(items[i].Key, tPrefix)
	}
	return items, nil
}

// SignedURL delegates URL signing to the underlying store when it implements
// Signer, enforcing tenant isolation on the key.
func (t *TenantStore) SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error) {
	tPrefix, err := t.tenantPrefix(ctx)
	if err != nil {
		return "", err
	}
	signer, ok := t.store.(Signer)
	if !ok {
		return "", errors.New("storage: underlying store does not implement Signer")
	}
	clean, err := CleanKey(key)
	if err != nil {
		return "", err
	}
	return signer.SignedURL(ctx, tPrefix+clean, method, ttl)
}
