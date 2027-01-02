// Package tenant provides fail-closed multi-tenant validation, context
// propagation, and net/http middleware using only the Go standard library.
package tenant

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

const (
	// MaxIDLength is the maximum permitted length of a tenant identifier.
	MaxIDLength = 128
)

var (
	// ErrMissingTenant indicates that no tenant identifier was provided or found in context.
	ErrMissingTenant = errors.New("tenant: missing tenant id")
	// ErrInvalidTenant indicates that a tenant identifier failed validation.
	ErrInvalidTenant = errors.New("tenant: invalid tenant id")
)

// ID represents a validated tenant identifier.
type ID string

// String returns the string representation of the tenant ID.
func (id ID) String() string {
	return string(id)
}

// Validate validates the tenant ID.
func (id ID) Validate() error {
	return Validate(string(id))
}

type contextKey struct{}

// Validate checks that id is non-empty, at most 128 characters, contains only
// safe characters [a-zA-Z0-9._-], and does not contain path traversal segments.
func Validate(id string) error {
	if id == "" {
		return ErrMissingTenant
	}
	if len(id) > MaxIDLength {
		return fmt.Errorf("%w: exceeds maximum length of %d characters", ErrInvalidTenant, MaxIDLength)
	}
	if id == "." || id == ".." || strings.Contains(id, "..") {
		return fmt.Errorf("%w: path traversal sequence is not allowed", ErrInvalidTenant)
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		isAlphaNum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		isAllowedPunct := c == '.' || c == '_' || c == '-'
		if !isAlphaNum && !isAllowedPunct {
			return fmt.Errorf("%w: contains disallowed character %q", ErrInvalidTenant, c)
		}
	}
	return nil
}

// WithTenant validates id and returns a derived context carrying the tenant ID.
// It is fail-closed: an invalid or empty id returns a nil context and an error.
func WithTenant(ctx context.Context, id string) (context.Context, error) {
	if err := Validate(id); err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, contextKey{}, id), nil
}

// MustWithTenant attaches id to ctx or panics if id is empty or invalid.
func MustWithTenant(ctx context.Context, id string) context.Context {
	derived, err := WithTenant(ctx, id)
	if err != nil {
		panic(err)
	}
	return derived
}

// FromContext retrieves the tenant ID from ctx.
// It returns ("", false) when ctx is nil, contains no tenant, or contains an invalid tenant.
func FromContext(ctx context.Context) (string, bool) {
	if ctx == nil {
		return "", false
	}
	id, ok := ctx.Value(contextKey{}).(string)
	if !ok || Validate(id) != nil {
		return "", false
	}
	return id, true
}

// Require retrieves the tenant ID from ctx or returns ErrMissingTenant when absent.
func Require(ctx context.Context) (string, error) {
	id, ok := FromContext(ctx)
	if !ok {
		return "", ErrMissingTenant
	}
	return id, nil
}
