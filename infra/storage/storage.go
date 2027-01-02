// Package storage provides a standard-library-only abstraction for object and
// file storage with an in-memory implementation and a fail-closed multi-tenant
// wrapper.
package storage

import (
	"context"
	"errors"
	"io"
	"maps"
	"path"
	"strings"
	"time"
)

var (
	// ErrNotFound indicates that the requested object does not exist.
	ErrNotFound = errors.New("storage: object not found")
	// ErrInvalidKey indicates that an object key or prefix is empty or malformed.
	ErrInvalidKey = errors.New("storage: invalid key")
	// ErrPathTraversal indicates that a key attempts path traversal or uses a leading slash.
	ErrPathTraversal = errors.New("storage: path traversal not allowed")
	// ErrTooLarge indicates that the object payload exceeds PutOptions.MaxBytes.
	ErrTooLarge = errors.New("storage: object exceeds max bytes")
)

// ObjectInfo describes metadata about a stored object.
type ObjectInfo struct {
	Key         string            `json:"key"`
	Size        int64             `json:"size"`
	ContentType string            `json:"content_type,omitempty"`
	ETag        string            `json:"etag,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
	UpdatedAt   time.Time         `json:"updated_at"`
}

// Clone returns a defensive copy of ObjectInfo.
func (o ObjectInfo) Clone() ObjectInfo {
	cp := o
	cp.Metadata = maps.Clone(o.Metadata)
	return cp
}

// PutOptions configures optional attributes and limits when storing an object.
type PutOptions struct {
	ContentType string
	Metadata    map[string]string
	MaxBytes    int64
}

// Store defines the core contract for object and file storage backends.
type Store interface {
	Put(ctx context.Context, key string, r io.Reader, opts PutOptions) (ObjectInfo, error)
	Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
	Stat(ctx context.Context, key string) (ObjectInfo, error)
	Delete(ctx context.Context, key string) error
	List(ctx context.Context, prefix string) ([]ObjectInfo, error)
}

// Signer is an optional interface implemented by stores capable of issuing
// pre-signed URLs for direct object access.
type Signer interface {
	SignedURL(ctx context.Context, key string, method string, ttl time.Duration) (string, error)
}

// CleanKey validates and normalizes an object key.
// It rejects empty keys, null bytes, backslashes, leading slashes, and any
// path traversal segments ("..").
func CleanKey(key string) (string, error) {
	if key == "" || strings.TrimSpace(key) == "" {
		return "", ErrInvalidKey
	}
	if strings.ContainsRune(key, '\x00') {
		return "", ErrInvalidKey
	}
	if strings.HasPrefix(key, "/") || strings.HasPrefix(key, "\\") {
		return "", ErrPathTraversal
	}
	if strings.ContainsRune(key, '\\') {
		return "", ErrPathTraversal
	}

	for _, seg := range strings.Split(key, "/") {
		if seg == ".." {
			return "", ErrPathTraversal
		}
	}

	cleaned := path.Clean(key)
	if cleaned == "." || cleaned == "" || cleaned == "/" {
		return "", ErrInvalidKey
	}
	if cleaned == ".." || strings.HasPrefix(cleaned, "../") || strings.HasPrefix(cleaned, "/") {
		return "", ErrPathTraversal
	}
	return cleaned, nil
}

// cleanPrefix validates and normalizes a listing prefix.
// An empty prefix is allowed and matches all keys.
func cleanPrefix(prefix string) (string, error) {
	if prefix == "" {
		return "", nil
	}
	trailingSlash := strings.HasSuffix(prefix, "/")
	cleaned, err := CleanKey(prefix)
	if err != nil {
		return "", err
	}
	if trailingSlash {
		return cleaned + "/", nil
	}
	return cleaned, nil
}
