package authz

import (
	"context"
	"reflect"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/core/identity"
)

// Policy evaluates authorization decisions for a specific resource type.
type Policy interface {
	Can(ctx context.Context, actor identity.Actor, ability string, resource any) bool
}

// PolicyFunc is an adapter that allows using an ordinary function as a Policy.
type PolicyFunc func(ctx context.Context, actor identity.Actor, ability string, resource any) bool

// Can calls f(ctx, actor, ability, resource), or returns false if f is nil.
func (f PolicyFunc) Can(ctx context.Context, actor identity.Actor, ability string, resource any) bool {
	if f == nil {
		return false
	}
	return f(ctx, actor, ability, resource)
}

// Resource is an optional interface that domain resources may implement to
// declare the policy resourceType name explicitly.
type Resource interface {
	ResourceType() string
}

// BeforeFunc runs before ability handlers, policies, and role checks.
// Returning decided=true short-circuits normal evaluation with allowed.
type BeforeFunc func(ctx context.Context, actor identity.Actor, ability string, resource any) (allowed bool, decided bool)

// AfterFunc runs after evaluation and can audit or override the final decision.
type AfterFunc func(ctx context.Context, actor identity.Actor, ability string, resource any, allowed bool) bool

// AbilityFunc evaluates a named ability for an actor and optional resource.
type AbilityFunc func(ctx context.Context, actor identity.Actor, resource any) bool

// GateOption configures a Gate created by NewGate.
type GateOption func(*Gate)

// WithRoleStore attaches a RoleStore to the Gate for fallback RBAC evaluation.
func WithRoleStore(store RoleStore) GateOption {
	return func(g *Gate) {
		g.roleStore = store
	}
}

// Gate coordinates before/after hooks, ability callbacks, resource policies,
// and optional RBAC permission lookups in a thread-safe, fail-closed manner.
type Gate struct {
	mu        sync.RWMutex
	before    []BeforeFunc
	after     []AfterFunc
	abilities map[string]AbilityFunc
	policies  map[string]Policy
	roleStore RoleStore
}

// NewGate creates a new Gate configured with opts.
func NewGate(opts ...GateOption) *Gate {
	g := &Gate{
		abilities: make(map[string]AbilityFunc),
		policies:  make(map[string]Policy),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(g)
		}
	}
	return g
}

// Before registers a hook executed before abilities, policies, and role checks.
func (g *Gate) Before(fn func(ctx context.Context, actor identity.Actor, ability string, resource any) (allowed bool, decided bool)) {
	if g == nil || fn == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.before = append(g.before, fn)
}

// After registers a hook executed after the authorization decision is computed.
func (g *Gate) After(fn func(ctx context.Context, actor identity.Actor, ability string, resource any, allowed bool) bool) {
	if g == nil || fn == nil {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.after = append(g.after, fn)
}

// Define registers an ability handler by name.
func (g *Gate) Define(ability string, fn func(ctx context.Context, actor identity.Actor, resource any) bool) {
	if g == nil || fn == nil {
		return
	}
	name := strings.TrimSpace(ability)
	if name == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.abilities == nil {
		g.abilities = make(map[string]AbilityFunc)
	}
	g.abilities[name] = fn
}

// RegisterPolicy registers a Policy for resourceType.
func (g *Gate) RegisterPolicy(resourceType string, policy Policy) {
	if g == nil || policy == nil {
		return
	}
	rt := strings.TrimSpace(resourceType)
	if rt == "" {
		return
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.policies == nil {
		g.policies = make(map[string]Policy)
	}
	g.policies[rt] = policy
}

// Allows reports whether the actor in ctx is authorized to perform ability on resource.
func (g *Gate) Allows(ctx context.Context, ability string, resource any) bool {
	return g.Authorize(ctx, ability, resource) == nil
}

// Denies reports whether the actor in ctx is denied from performing ability on resource.
func (g *Gate) Denies(ctx context.Context, ability string, resource any) bool {
	return !g.Allows(ctx, ability, resource)
}

// Authorize checks whether the actor in ctx is authorized to perform ability on resource.
// It returns ErrUnauthenticated when no authenticated actor is present in ctx,
// and ErrForbidden when access is denied.
func (g *Gate) Authorize(ctx context.Context, ability string, resource any) error {
	actor, ok := identity.FromContext(ctx)
	if !ok || !actor.IsAuthenticated() {
		return ErrUnauthenticated
	}
	if g == nil {
		return ErrForbidden
	}
	name := strings.TrimSpace(ability)
	if name == "" {
		return ErrForbidden
	}

	g.mu.RLock()
	beforeHooks := append([]BeforeFunc(nil), g.before...)
	afterHooks := append([]AfterFunc(nil), g.after...)
	abilityFn := g.abilities[name]
	policy := g.findPolicyLocked(name, resource)
	roleStore := g.roleStore
	g.mu.RUnlock()

	var (
		allowed bool
		decided bool
	)

	for _, fn := range beforeHooks {
		if ok, done := fn(ctx, actor, name, resource); done {
			allowed = ok
			decided = true
			break
		}
	}

	if !decided {
		switch {
		case abilityFn != nil:
			allowed = abilityFn(ctx, actor, resource)
		case policy != nil:
			allowed = policy.Can(ctx, actor, name, resource)
		case roleStore != nil:
			if ok, err := roleStore.HasPermission(ctx, actor, name); err == nil && ok {
				allowed = true
			}
		default:
			allowed = false
		}
	}

	for _, fn := range afterHooks {
		allowed = fn(ctx, actor, name, resource, allowed)
	}

	if !allowed {
		return ErrForbidden
	}
	return nil
}

func (g *Gate) findPolicyLocked(ability string, resource any) Policy {
	if len(g.policies) == 0 {
		return nil
	}

	if resource != nil {
		if r, ok := resource.(Resource); ok {
			if p, exists := g.policies[strings.TrimSpace(r.ResourceType())]; exists {
				return p
			}
		}
		if s, ok := resource.(string); ok {
			if p, exists := g.policies[strings.TrimSpace(s)]; exists {
				return p
			}
		}
		t := reflect.TypeOf(resource)
		for t != nil && t.Kind() == reflect.Pointer {
			t = t.Elem()
		}
		if t != nil {
			if p, exists := g.policies[t.String()]; exists {
				return p
			}
			if name := t.Name(); name != "" {
				if p, exists := g.policies[name]; exists {
					return p
				}
			}
		}
		return nil
	}

	if idx := strings.IndexAny(ability, ".:"); idx > 0 {
		prefix := ability[:idx]
		if p, exists := g.policies[prefix]; exists {
			return p
		}
	}

	return nil
}
