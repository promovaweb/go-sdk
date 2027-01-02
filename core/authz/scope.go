package authz

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// ScopeKind identifies the granularity of an authorization scope.
type ScopeKind string

const (
	// ScopeGlobal applies across the entire tenant without narrowing to a specific account or resource.
	ScopeGlobal ScopeKind = "global"
	// ScopeAccount scopes authorization decisions to a specific account/workspace/organization.
	ScopeAccount ScopeKind = "account"
	// ScopeResource scopes authorization decisions to a specific domain resource instance.
	ScopeResource ScopeKind = "resource"
	// ScopeCustom allows applications to define custom authorization scopes.
	ScopeCustom ScopeKind = "custom"
)

// Scope represents the polymorphic target context of an authorization decision.
type Scope struct {
	Kind ScopeKind
	ID   string
}

// GlobalScope returns the canonical tenant-wide global scope.
func GlobalScope() Scope {
	return Scope{Kind: ScopeGlobal}
}

// AccountScope returns an account-level scope for id.
func AccountScope(id string) Scope {
	return Scope{Kind: ScopeAccount, ID: strings.TrimSpace(id)}
}

// ResourceScope returns a resource-level scope for id.
func ResourceScope(id string) Scope {
	return Scope{Kind: ScopeResource, ID: strings.TrimSpace(id)}
}

// CustomScope returns a custom scope for id.
func CustomScope(id string) Scope {
	return Scope{Kind: ScopeCustom, ID: strings.TrimSpace(id)}
}

// Normalized returns a canonical copy of s. Empty kinds default to ScopeGlobal,
// and global scopes clear any ID.
func (s Scope) Normalized() Scope {
	kind := ScopeKind(strings.TrimSpace(string(s.Kind)))
	if kind == "" || kind == ScopeGlobal {
		return Scope{Kind: ScopeGlobal}
	}
	return Scope{
		Kind: kind,
		ID:   strings.TrimSpace(s.ID),
	}
}

// IsGlobal reports whether s represents the global scope.
func (s Scope) IsGlobal() bool {
	n := s.Normalized()
	return n.Kind == ScopeGlobal
}

// String returns a human-readable representation of the scope.
func (s Scope) String() string {
	n := s.Normalized()
	if n.Kind == ScopeGlobal {
		return string(ScopeGlobal)
	}
	return string(n.Kind) + ":" + n.ID
}

type scopeContextKey struct{}

// WithScope attaches scope to ctx. If ctx is nil, context.Background() is used.
func WithScope(ctx context.Context, scope Scope) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, scopeContextKey{}, scope.Normalized())
}

// ScopeFromContext extracts the Scope from ctx. When no scope is present,
// it returns GlobalScope() and false.
func ScopeFromContext(ctx context.Context) (Scope, bool) {
	if ctx == nil {
		return GlobalScope(), false
	}
	s, ok := ctx.Value(scopeContextKey{}).(Scope)
	if !ok {
		return GlobalScope(), false
	}
	return s.Normalized(), true
}

// WithScopeResolver returns a net/http middleware that resolves a Scope from
// the incoming request and injects it into r.Context() via WithScope.
// If resolver returns ErrUnauthenticated, it responds 401; if ErrForbidden, 403;
// for any other error, it responds 400 Bad Request.
func WithScopeResolver(resolver func(*http.Request) (Scope, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if resolver == nil {
				next.ServeHTTP(w, r)
				return
			}
			scope, err := resolver(r)
			if err != nil {
				switch {
				case errors.Is(err, ErrUnauthenticated):
					http.Error(w, ErrUnauthenticated.Error(), http.StatusUnauthorized)
				case errors.Is(err, ErrForbidden):
					http.Error(w, ErrForbidden.Error(), http.StatusForbidden)
				default:
					http.Error(w, err.Error(), http.StatusBadRequest)
				}
				return
			}
			next.ServeHTTP(w, r.WithContext(WithScope(r.Context(), scope)))
		})
	}
}
