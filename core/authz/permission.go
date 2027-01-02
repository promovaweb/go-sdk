// Package authz provides fail-closed authorization primitives including
// wildcard permission matching, tenant-scoped RBAC role stores, policy and
// ability gates, and net/http middlewares built on the Go standard library.
package authz

import (
	"errors"
	"strings"
)

var (
	// ErrUnauthenticated indicates that no authenticated actor was found in context.
	ErrUnauthenticated = errors.New("authz: unauthenticated")
	// ErrForbidden indicates that the authenticated actor is not allowed to perform the action.
	ErrForbidden = errors.New("authz: forbidden")
)

// MatchPermission reports whether granted satisfies required.
//
// It is fail-closed: empty or whitespace-only inputs always return false.
// Supported wildcards:
//   - "*" grants any non-empty permission.
//   - "<prefix>.*" grants any permission starting with "<prefix>." (for example,
//     "invoices.*" matches "invoices.read" and "invoices.items.create").
//   - "<prefix>:*" grants any permission starting with "<prefix>:" (for example,
//     "invoices:*" matches "invoices:read").
func MatchPermission(granted, required string) bool {
	g := strings.TrimSpace(granted)
	r := strings.TrimSpace(required)
	if g == "" || r == "" {
		return false
	}
	if g == "*" {
		return true
	}
	if g == r {
		return true
	}
	if strings.HasSuffix(g, ".*") || strings.HasSuffix(g, ":*") {
		prefix := g[:len(g)-1]
		return strings.HasPrefix(r, prefix) && len(r) > len(prefix)
	}
	return false
}
