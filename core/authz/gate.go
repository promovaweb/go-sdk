package authz

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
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

// Decision is an explainable, auditable authorization outcome returned by Gate.Decide.
type Decision struct {
	Allowed     bool
	MatchedBy   string
	Scope       Scope
	Ability     string
	Reason      string
	ActorID     string
	TenantID    string
	EvaluatedAt time.Time
}

// AuditHookFunc receives every authorization Decision produced by Gate.
type AuditHookFunc func(ctx context.Context, d Decision)

// RoleResolverFunc dynamically resolves additional roles for an actor in a scope
// (for example, from modules/accounts membership records).
type RoleResolverFunc func(ctx context.Context, actor identity.Actor, scope Scope) ([]string, error)

// FeatureCheckerFunc reports whether a feature flag or plan entitlement is active
// in ctx (for example, backed by modules/billing).
type FeatureCheckerFunc func(ctx context.Context, feature string) (bool, error)

// GateOption configures a Gate created by NewGate.
type GateOption func(*Gate)

// WithRoleStore attaches a RoleStore to the Gate for fallback RBAC evaluation.
func WithRoleStore(store RoleStore) GateOption {
	return func(g *Gate) {
		g.roleStore = store
	}
}

// WithAuditHook attaches an audit callback invoked on every Gate decision.
func WithAuditHook(fn func(ctx context.Context, d Decision)) GateOption {
	return func(g *Gate) {
		g.auditHook = fn
	}
}

// WithRoleResolver attaches a dynamic role resolver invoked during Gate evaluation.
func WithRoleResolver(fn func(ctx context.Context, actor identity.Actor, scope Scope) ([]string, error)) GateOption {
	return func(g *Gate) {
		g.roleResolver = fn
	}
}

// WithFeatureChecker attaches a feature/entitlement checker used by HasFeature
// and RequireFeatureAndAbility.
func WithFeatureChecker(fn func(ctx context.Context, feature string) (bool, error)) GateOption {
	return func(g *Gate) {
		g.featureChecker = fn
	}
}

// Gate coordinates before/after hooks, ability callbacks, resource policies,
// dynamic role resolution, feature checks, and optional RBAC permission lookups
// in a thread-safe, fail-closed manner.
type Gate struct {
	mu             sync.RWMutex
	before         []BeforeFunc
	after          []AfterFunc
	abilities      map[string]AbilityFunc
	policies       map[string]Policy
	roleStore      RoleStore
	auditHook      AuditHookFunc
	roleResolver   RoleResolverFunc
	featureChecker FeatureCheckerFunc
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

// HasFeature reports whether feature is enabled in ctx using the configured
// FeatureChecker. It is fail-closed when no checker is configured or feature is empty.
func (g *Gate) HasFeature(ctx context.Context, feature string) (bool, error) {
	if g == nil {
		return false, nil
	}
	name := strings.TrimSpace(feature)
	if name == "" {
		return false, nil
	}
	g.mu.RLock()
	checker := g.featureChecker
	g.mu.RUnlock()
	if checker == nil {
		return false, nil
	}
	return checker(ctx, name)
}

// Decide evaluates whether the actor in ctx is authorized to perform ability on
// resource and returns a structured, explainable Decision. If an audit hook is
// configured via WithAuditHook, it is invoked before returning.
func (g *Gate) Decide(ctx context.Context, ability string, resource any) Decision {
	scope, _ := ScopeFromContext(ctx)
	tenantID, _ := tenant.FromContext(ctx)
	name := strings.TrimSpace(ability)
	now := time.Now().UTC()

	var auditHook AuditHookFunc
	if g != nil {
		g.mu.RLock()
		auditHook = g.auditHook
		g.mu.RUnlock()
	}

	finalize := func(d Decision) Decision {
		if auditHook != nil {
			auditHook(ctx, d)
		}
		return d
	}

	actor, ok := identity.FromContext(ctx)
	if !ok || !actor.IsAuthenticated() {
		return finalize(Decision{
			Allowed:     false,
			MatchedBy:   "unauthenticated",
			Scope:       scope,
			Ability:     name,
			Reason:      ErrUnauthenticated.Error(),
			TenantID:    tenantID,
			EvaluatedAt: now,
		})
	}
	if g == nil {
		return finalize(Decision{
			Allowed:     false,
			MatchedBy:   "default",
			Scope:       scope,
			Ability:     name,
			Reason:      "nil gate",
			ActorID:     actor.ID,
			TenantID:    tenantID,
			EvaluatedAt: now,
		})
	}
	if name == "" {
		return finalize(Decision{
			Allowed:     false,
			MatchedBy:   "default",
			Scope:       scope,
			Ability:     name,
			Reason:      "empty ability",
			ActorID:     actor.ID,
			TenantID:    tenantID,
			EvaluatedAt: now,
		})
	}

	g.mu.RLock()
	beforeHooks := append([]BeforeFunc(nil), g.before...)
	afterHooks := append([]AfterFunc(nil), g.after...)
	abilityFn := g.abilities[name]
	policy := g.findPolicyLocked(name, resource)
	roleStore := g.roleStore
	roleResolver := g.roleResolver
	g.mu.RUnlock()

	evalActor := actor
	if roleResolver != nil {
		if resolvedRoles, err := roleResolver(ctx, actor, scope); err == nil && len(resolvedRoles) > 0 {
			merged := slices.Clone(actor.Roles)
			seen := make(map[string]struct{}, len(merged)+len(resolvedRoles))
			for _, r := range merged {
				seen[strings.TrimSpace(r)] = struct{}{}
			}
			for _, r := range resolvedRoles {
				tr := strings.TrimSpace(r)
				if tr == "" {
					continue
				}
				if _, exists := seen[tr]; !exists {
					seen[tr] = struct{}{}
					merged = append(merged, tr)
				}
			}
			evalActor.Roles = merged
		}
	}

	var (
		allowed   bool
		decided   bool
		matchedBy = "default"
		reason    = "no matching rule"
	)

	for _, fn := range beforeHooks {
		if ok, done := fn(ctx, evalActor, name, resource); done {
			allowed = ok
			decided = true
			matchedBy = "before"
			if ok {
				reason = "allowed by before hook"
			} else {
				reason = "denied by before hook"
			}
			break
		}
	}

	if !decided {
		switch {
		case abilityFn != nil:
			allowed = abilityFn(ctx, evalActor, resource)
			matchedBy = "ability"
			if allowed {
				reason = "allowed by ability " + name
			} else {
				reason = "denied by ability " + name
			}
		case policy != nil:
			allowed = policy.Can(ctx, evalActor, name, resource)
			matchedBy = "policy"
			if allowed {
				reason = "allowed by policy"
			} else {
				reason = "denied by policy"
			}
		case roleStore != nil:
			if scoped, ok := roleStore.(ScopedStore); ok {
				snap, err := scoped.EffectivePermissions(ctx, evalActor, scope)
				if err != nil {
					allowed = false
					matchedBy = "role_store"
					reason = err.Error()
				} else if deniedBy := matchesDenied(snap.Denied, name); deniedBy != "" {
					allowed = false
					matchedBy = "deny"
					reason = "explicitly denied by " + deniedBy
				} else if allowedBy := matchesAllowed(snap.Allowed, name); allowedBy != "" {
					allowed = true
					matchedBy = "role_store"
					reason = "allowed by permission " + allowedBy
				} else {
					allowed = false
					matchedBy = "role_store"
					reason = "no matching permission"
				}
			} else {
				if ok, err := roleStore.HasPermission(ctx, evalActor, name); err == nil && ok {
					allowed = true
					matchedBy = "role_store"
					reason = "allowed by role store"
				} else {
					allowed = false
					matchedBy = "role_store"
					if err != nil {
						reason = err.Error()
					} else {
						reason = "no matching permission"
					}
				}
			}
		default:
			allowed = false
			matchedBy = "default"
			reason = "no matching rule"
		}
	}

	for _, fn := range afterHooks {
		nextAllowed := fn(ctx, evalActor, name, resource, allowed)
		if nextAllowed != allowed {
			allowed = nextAllowed
			matchedBy = "after"
			if allowed {
				reason = "allowed by after hook"
			} else {
				reason = "denied by after hook"
			}
		}
	}

	return finalize(Decision{
		Allowed:     allowed,
		MatchedBy:   matchedBy,
		Scope:       scope,
		Ability:     name,
		Reason:      reason,
		ActorID:     actor.ID,
		TenantID:    tenantID,
		EvaluatedAt: now,
	})
}

// Authorize checks whether the actor in ctx is authorized to perform ability on resource.
// It returns ErrUnauthenticated when no authenticated actor is present in ctx,
// and ErrForbidden when access is denied.
func (g *Gate) Authorize(ctx context.Context, ability string, resource any) error {
	d := g.Decide(ctx, ability, resource)
	if d.MatchedBy == "unauthenticated" {
		return ErrUnauthenticated
	}
	if !d.Allowed {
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
