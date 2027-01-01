// Package identity provides an immutable actor model and context propagation
// helpers built exclusively on the Go standard library.
package identity

import (
	"context"
	"maps"
	"slices"
)

// ActorType identifies the category of an actor interacting with a system.
type ActorType string

const (
	// TypeUser represents an end user.
	TypeUser ActorType = "user"
	// TypeService represents a backend service or machine-to-machine client.
	TypeService ActorType = "service"
	// TypeAgent represents an autonomous or assisted AI agent.
	TypeAgent ActorType = "agent"
	// TypeSystem represents an internal system or scheduled background job.
	TypeSystem ActorType = "system"
	// TypeAnonymous represents an unauthenticated caller.
	TypeAnonymous ActorType = "anonymous"
)

// Actor describes the authenticated or anonymous principal executing an operation.
type Actor struct {
	ID       string            `json:"id"`
	Type     ActorType         `json:"type"`
	TenantID string            `json:"tenant_id,omitempty"`
	Email    string            `json:"email,omitempty"`
	Name     string            `json:"name,omitempty"`
	Roles    []string          `json:"roles,omitempty"`
	Scopes   []string          `json:"scopes,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

type contextKey struct{}

// Anonymous returns an unauthenticated anonymous actor.
func Anonymous() Actor {
	return Actor{
		Type: TypeAnonymous,
	}
}

// IsAuthenticated reports whether the actor represents an authenticated principal.
func (a Actor) IsAuthenticated() bool {
	return a.ID != "" && a.Type != "" && a.Type != TypeAnonymous
}

// HasRole reports whether the actor holds the given role.
func (a Actor) HasRole(role string) bool {
	if role == "" {
		return false
	}
	return slices.Contains(a.Roles, role)
}

// HasAnyRole reports whether the actor holds at least one of the given roles.
func (a Actor) HasAnyRole(roles ...string) bool {
	for _, role := range roles {
		if a.HasRole(role) {
			return true
		}
	}
	return false
}

// HasScope reports whether the actor holds the given scope.
func (a Actor) HasScope(scope string) bool {
	if scope == "" {
		return false
	}
	return slices.Contains(a.Scopes, scope)
}

// Clone returns a deep copy of the actor with defensively cloned slices and metadata.
func (a Actor) Clone() Actor {
	cloned := a
	cloned.Roles = slices.Clone(a.Roles)
	cloned.Scopes = slices.Clone(a.Scopes)
	cloned.Metadata = maps.Clone(a.Metadata)
	return cloned
}

// WithActor returns a derived context carrying a defensive copy of actor.
// If ctx is nil, context.Background() is used.
func WithActor(ctx context.Context, actor Actor) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, contextKey{}, actor.Clone())
}

// FromContext retrieves a defensive copy of the actor stored in ctx.
// If ctx is nil or contains no actor, it returns Anonymous() and false.
func FromContext(ctx context.Context) (Actor, bool) {
	if ctx == nil {
		return Anonymous(), false
	}
	actor, ok := ctx.Value(contextKey{}).(Actor)
	if !ok {
		return Anonymous(), false
	}
	return actor.Clone(), true
}

// MustFromContext retrieves the actor stored in ctx or panics if none is present.
func MustFromContext(ctx context.Context) Actor {
	actor, ok := FromContext(ctx)
	if !ok {
		panic("identity: actor not found in context")
	}
	return actor
}
