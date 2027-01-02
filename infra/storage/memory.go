package storage

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

type memoryObject struct {
	data []byte
	info ObjectInfo
}

// MemoryStore is a thread-safe in-memory implementation of Store.
type MemoryStore struct {
	mu      sync.RWMutex
	objects map[string]memoryObject
}

// NewMemoryStore creates a new empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		objects: make(map[string]memoryObject),
	}
}

// Put stores an object in memory, computing its SHA-256 ETag and enforcing
// PutOptions.MaxBytes when greater than zero.
func (m *MemoryStore) Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}
	if r == nil {
		return ObjectInfo{}, errors.New("storage: nil reader")
	}

	var data []byte
	if opts.MaxBytes > 0 {
		limited := io.LimitReader(r, opts.MaxBytes+1)
		data, err = io.ReadAll(limited)
		if err != nil {
			return ObjectInfo{}, err
		}
		if int64(len(data)) > opts.MaxBytes {
			return ObjectInfo{}, ErrTooLarge
		}
	} else {
		data, err = io.ReadAll(r)
		if err != nil {
			return ObjectInfo{}, err
		}
	}

	sum := sha256.Sum256(data)
	contentType := opts.ContentType
	if contentType == "" {
		contentType = "application/octet-stream"
	}

	info := ObjectInfo{
		Key:         clean,
		Size:        int64(len(data)),
		ContentType: contentType,
		ETag:        hex.EncodeToString(sum[:]),
		Metadata:    maps.Clone(opts.Metadata),
		UpdatedAt:   time.Now().UTC(),
	}

	m.mu.Lock()
	m.objects[clean] = memoryObject{
		data: bytes.Clone(data),
		info: info.Clone(),
	}
	m.mu.Unlock()

	return info.Clone(), nil
}

// Get retrieves an object's content and metadata from memory.
func (m *MemoryStore) Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, ObjectInfo{}, err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return nil, ObjectInfo{}, err
	}

	m.mu.RLock()
	obj, ok := m.objects[clean]
	if !ok {
		m.mu.RUnlock()
		return nil, ObjectInfo{}, ErrNotFound
	}
	dataCopy := bytes.Clone(obj.data)
	infoCopy := obj.info.Clone()
	m.mu.RUnlock()

	return io.NopCloser(bytes.NewReader(dataCopy)), infoCopy, nil
}

// Stat retrieves an object's metadata without reading its payload.
func (m *MemoryStore) Stat(ctx context.Context, key string) (ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return ObjectInfo{}, err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return ObjectInfo{}, err
	}

	m.mu.RLock()
	obj, ok := m.objects[clean]
	if !ok {
		m.mu.RUnlock()
		return ObjectInfo{}, ErrNotFound
	}
	infoCopy := obj.info.Clone()
	m.mu.RUnlock()

	return infoCopy, nil
}

// Delete removes an object from memory.
func (m *MemoryStore) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	clean, err := CleanKey(key)
	if err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.objects[clean]; !ok {
		return ErrNotFound
	}
	delete(m.objects, clean)
	return nil
}

// List returns metadata for all objects whose key starts with prefix, sorted by key.
func (m *MemoryStore) List(ctx context.Context, prefix string) ([]ObjectInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	clean, err := cleanPrefix(prefix)
	if err != nil {
		return nil, err
	}

	m.mu.RLock()
	result := make([]ObjectInfo, 0)
	for k, obj := range m.objects {
		if clean == "" || strings.HasPrefix(k, clean) {
			result = append(result, obj.info.Clone())
		}
	}
	m.mu.RUnlock()

	slices.SortFunc(result, func(a, b ObjectInfo) int {
		return cmp.Compare(a.Key, b.Key)
	})
	return result, nil
}
