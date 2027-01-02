# Referência Completa de API — `github.com/promovaweb/go-sdk/core/authz`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 1 pacote(s), 21 tipo(s), 19 função(ões), 29 método(s), 0 constante(s), 6 variável(is)

## Pacote `authz`

```go
import "github.com/promovaweb/go-sdk/core/authz"
```

Package authz provides fail-closed authorization primitives including
wildcard permission matching, tenant-scoped RBAC role stores, policy and
ability gates, and net/http middlewares built on the Go standard library.

### Variáveis e Erros

- `ErrForbidden`: ErrForbidden indicates that the authenticated actor is not allowed to perform the action.
- `ErrInvalidPermission`: ErrInvalidPermission indicates an invalid or unregistered permission key.
- `ErrInvalidRole`: ErrInvalidRole indicates an invalid role name or definition.
- `ErrRoleCycle`: ErrRoleCycle indicates that a role inheritance graph contains a cycle.
- `ErrSystemRoleProtected`: ErrSystemRoleProtected indicates that a system-protected role cannot be modified or deleted.
- `ErrUnauthenticated`: ErrUnauthenticated indicates that no authenticated actor was found in context.

### Funções

```go
func MatchPermission(granted, required string) bool
```

- **Parâmetros:** `granted string`, `required string`
- **Retornos:** `bool`

MatchPermission reports whether granted satisfies required.

It is fail-closed: empty or whitespace-only inputs always return false.
Supported wildcards:
  - "*" grants any non-empty permission.
  - "<prefix>.*" grants any permission starting with "<prefix>." (for example,
    "invoices.*" matches "invoices.read" and "invoices.items.create").
  - "<prefix>:*" grants any permission starting with "<prefix>:" (for example,
    "invoices:*" matches "invoices:read").

```go
func RequireAbility(gate *Gate, ability string) func(http.Handler) http.Handler
```

- **Parâmetros:** `gate *Gate`, `ability string`
- **Retornos:** `func(http.Handler) http.Handler`

RequireAbility returns a net/http middleware that authorizes requests using gate
and ability. Unauthenticated callers receive 401 Unauthorized; denied callers
receive 403 Forbidden.

```go
func RequireFeatureAndAbility(gate *Gate, feature, ability string) func(http.Handler) http.Handler
```

- **Parâmetros:** `gate *Gate`, `feature string`, `ability string`
- **Retornos:** `func(http.Handler) http.Handler`

RequireFeatureAndAbility returns a net/http middleware that enforces both a
feature/entitlement check (via gate.HasFeature) and an ability authorization
check (via gate.Authorize). Unauthenticated callers receive 401 Unauthorized;
missing feature entitlement or denied ability receive 403 Forbidden.

```go
func RequirePermission(store RoleStore, perm string) func(http.Handler) http.Handler
```

- **Parâmetros:** `store RoleStore`, `perm string`
- **Retornos:** `func(http.Handler) http.Handler`

RequirePermission returns a net/http middleware that checks whether the
authenticated actor holds perm in store for the active tenant.
Unauthenticated callers receive 401 Unauthorized; missing tenant, errors,
or insufficient permissions receive 403 Forbidden.

```go
func RequireRole(roles ...string) func(http.Handler) http.Handler
```

- **Parâmetros:** `roles ...string`
- **Retornos:** `func(http.Handler) http.Handler`

RequireRole returns a net/http middleware that requires the authenticated actor
to hold at least one of the specified roles. Unauthenticated callers receive
401 Unauthorized; callers without a matching role receive 403 Forbidden.

```go
func WithScope(ctx context.Context, scope Scope) context.Context
```

- **Parâmetros:** `ctx context.Context`, `scope Scope`
- **Retornos:** `context.Context`

WithScope attaches scope to ctx. If ctx is nil, context.Background() is used.

```go
func WithScopeResolver(resolver func(*http.Request) (Scope, error)) func(http.Handler) http.Handler
```

- **Parâmetros:** `resolver func(*http.Request) (Scope, error)`
- **Retornos:** `func(http.Handler) http.Handler`

WithScopeResolver returns a net/http middleware that resolves a Scope from
the incoming request and injects it into r.Context() via WithScope.
If resolver returns ErrUnauthenticated, it responds 401; if ErrForbidden, 403;
for any other error, it responds 400 Bad Request.

### Tipos

#### `type AbilityFunc` (named)

```go
type AbilityFunc func(ctx context.Context, actor identity.Actor, resource any) bool
```

AbilityFunc evaluates a named ability for an actor and optional resource.

#### `type AfterFunc` (named)

```go
type AfterFunc func(ctx context.Context, actor identity.Actor, ability string, resource any, allowed bool) bool
```

AfterFunc runs after evaluation and can audit or override the final decision.

#### `type AuditHookFunc` (named)

```go
type AuditHookFunc func(ctx context.Context, d Decision)
```

AuditHookFunc receives every authorization Decision produced by Gate.

#### `type BeforeFunc` (named)

```go
type BeforeFunc func(ctx context.Context, actor identity.Actor, ability string, resource any) (allowed bool, decided bool)
```

BeforeFunc runs before ability handlers, policies, and role checks.
Returning decided=true short-circuits normal evaluation with allowed.

#### `type Decision` (struct)

```go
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
```

Decision is an explainable, auditable authorization outcome returned by Gate.Decide.

**Campos:**

- `Allowed` (`bool`)
- `MatchedBy` (`string`)
- `Scope` (`Scope`)
- `Ability` (`string`)
- `Reason` (`string`)
- `ActorID` (`string`)
- `TenantID` (`string`)
- `EvaluatedAt` (`time.Time`)

#### `type EffectiveSnapshot` (struct)

```go
type EffectiveSnapshot struct {
	Roles   []string
	Allowed []string
	Denied  []string
	Scope   Scope
}
```

EffectiveSnapshot captures the resolved roles, allowed permissions, and denied
permissions for an actor within a specific scope.

**Campos:**

- `Roles` (`[]string`)
- `Allowed` (`[]string`)
- `Denied` (`[]string`)
- `Scope` (`Scope`)

#### `type FeatureCheckerFunc` (named)

```go
type FeatureCheckerFunc func(ctx context.Context, feature string) (bool, error)
```

FeatureCheckerFunc reports whether a feature flag or plan entitlement is active
in ctx (for example, backed by modules/billing).

#### `type Gate` (struct)

```go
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
```

Gate coordinates before/after hooks, ability callbacks, resource policies,
dynamic role resolution, feature checks, and optional RBAC permission lookups
in a thread-safe, fail-closed manner.

**Construtores:**

```go
func NewGate(opts ...GateOption) *Gate
```

- **Parâmetros:** `opts ...GateOption`
- **Retornos:** `*Gate`

NewGate creates a new Gate configured with opts.

**Métodos:**

```go
func (g *Gate) After(fn func(ctx context.Context, actor identity.Actor, ability string, resource any, allowed bool) bool)
```

- **Parâmetros:** `fn func(ctx context.Context, actor identity.Actor, ability string, resource any, allowed bool) bool`

After registers a hook executed after the authorization decision is computed.

```go
func (g *Gate) Allows(ctx context.Context, ability string, resource any) bool
```

- **Parâmetros:** `ctx context.Context`, `ability string`, `resource any`
- **Retornos:** `bool`

Allows reports whether the actor in ctx is authorized to perform ability on resource.

```go
func (g *Gate) Authorize(ctx context.Context, ability string, resource any) error
```

- **Parâmetros:** `ctx context.Context`, `ability string`, `resource any`
- **Retornos:** `error`

Authorize checks whether the actor in ctx is authorized to perform ability on resource.
It returns ErrUnauthenticated when no authenticated actor is present in ctx,
and ErrForbidden when access is denied.

```go
func (g *Gate) Before(fn func(ctx context.Context, actor identity.Actor, ability string, resource any) (allowed bool, decided bool))
```

- **Parâmetros:** `fn func(ctx context.Context, actor identity.Actor, ability string, resource any) (allowed bool, decided bool)`

Before registers a hook executed before abilities, policies, and role checks.

```go
func (g *Gate) Decide(ctx context.Context, ability string, resource any) Decision
```

- **Parâmetros:** `ctx context.Context`, `ability string`, `resource any`
- **Retornos:** `Decision`

Decide evaluates whether the actor in ctx is authorized to perform ability on
resource and returns a structured, explainable Decision. If an audit hook is
configured via WithAuditHook, it is invoked before returning.

```go
func (g *Gate) Define(ability string, fn func(ctx context.Context, actor identity.Actor, resource any) bool)
```

- **Parâmetros:** `ability string`, `fn func(ctx context.Context, actor identity.Actor, resource any) bool`

Define registers an ability handler by name.

```go
func (g *Gate) Denies(ctx context.Context, ability string, resource any) bool
```

- **Parâmetros:** `ctx context.Context`, `ability string`, `resource any`
- **Retornos:** `bool`

Denies reports whether the actor in ctx is denied from performing ability on resource.

```go
func (g *Gate) HasFeature(ctx context.Context, feature string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `feature string`
- **Retornos:** `bool`, `error`

HasFeature reports whether feature is enabled in ctx using the configured
FeatureChecker. It is fail-closed when no checker is configured or feature is empty.

```go
func (g *Gate) RegisterPolicy(resourceType string, policy Policy)
```

- **Parâmetros:** `resourceType string`, `policy Policy`

RegisterPolicy registers a Policy for resourceType.

#### `type GateOption` (named)

```go
type GateOption func(*Gate)
```

GateOption configures a Gate created by NewGate.

**Construtores:**

```go
func WithAuditHook(fn func(ctx context.Context, d Decision)) GateOption
```

- **Parâmetros:** `fn func(ctx context.Context, d Decision)`
- **Retornos:** `GateOption`

WithAuditHook attaches an audit callback invoked on every Gate decision.

```go
func WithFeatureChecker(fn func(ctx context.Context, feature string) (bool, error)) GateOption
```

- **Parâmetros:** `fn func(ctx context.Context, feature string) (bool, error)`
- **Retornos:** `GateOption`

WithFeatureChecker attaches a feature/entitlement checker used by HasFeature
and RequireFeatureAndAbility.

```go
func WithRoleResolver(fn func(ctx context.Context, actor identity.Actor, scope Scope) ([]string, error)) GateOption
```

- **Parâmetros:** `fn func(ctx context.Context, actor identity.Actor, scope Scope) ([]string, error)`
- **Retornos:** `GateOption`

WithRoleResolver attaches a dynamic role resolver invoked during Gate evaluation.

```go
func WithRoleStore(store RoleStore) GateOption
```

- **Parâmetros:** `store RoleStore`
- **Retornos:** `GateOption`

WithRoleStore attaches a RoleStore to the Gate for fallback RBAC evaluation.

#### `type MemoryRoleStore` (struct)

```go
type MemoryRoleStore struct {
	mu          sync.RWMutex
	roles       map[string]map[string][]string
	roleDefs    map[string]map[string]RoleDefinition
	assignments map[string]map[string][]roleAssignment
	directPerms map[string]map[string][]directPermGrant
	now         func() time.Time
}
```

MemoryRoleStore is a thread-safe, in-memory RoleStore and ScopedStore partitioned by tenant ID.

**Construtores:**

```go
func NewMemoryRoleStore() *MemoryRoleStore
```

- **Retornos:** `*MemoryRoleStore`

NewMemoryRoleStore creates an empty MemoryRoleStore.

**Métodos:**

```go
func (s *MemoryRoleStore) AssignRole(tenantID, actorID, role string, scope Scope, expiresAt *time.Time) error
```

- **Parâmetros:** `tenantID string`, `actorID string`, `role string`, `scope Scope`, `expiresAt *time.Time`
- **Retornos:** `error`

AssignRole assigns role to actorID within tenantID and scope, with an optional expiration time.

```go
func (s *MemoryRoleStore) DefineRole(tenantID, role string, permissions ...string)
```

- **Parâmetros:** `tenantID string`, `role string`, `permissions ...string`

DefineRole registers or replaces the permissions assigned to role within tenantID.
Invalid tenant IDs or empty role names are ignored (fail-closed).

```go
func (s *MemoryRoleStore) DefineRoleDef(tenantID string, def RoleDefinition) error
```

- **Parâmetros:** `tenantID string`, `def RoleDefinition`
- **Retornos:** `error`

DefineRoleDef registers or updates a RoleDefinition within tenantID.
It rejects cycles in role inheritance and blocks modifications to existing SystemRole definitions.

```go
func (s *MemoryRoleStore) DeleteRole(tenantID, role string) error
```

- **Parâmetros:** `tenantID string`, `role string`
- **Retornos:** `error`

DeleteRole removes a role definition from tenantID.
SystemRole definitions cannot be deleted and return ErrSystemRoleProtected.

```go
func (s *MemoryRoleStore) DenyPermission(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error
```

- **Parâmetros:** `tenantID string`, `actorID string`, `perm string`, `scope Scope`, `expiresAt *time.Time`
- **Retornos:** `error`

DenyPermission explicitly denies perm to actorID within tenantID and scope.
Explicit denies always override any allow, including "*".

```go
func (s *MemoryRoleStore) EffectivePermissions(ctx context.Context, actor identity.Actor, scope Scope) (EffectiveSnapshot, error)
```

- **Parâmetros:** `ctx context.Context`, `actor identity.Actor`, `scope Scope`
- **Retornos:** `EffectiveSnapshot`, `error`

EffectivePermissions computes the effective roles, allowed permissions, and denied
permissions for actor in the active tenant and target scope.
Expired assignments and grants are ignored, inherited roles are expanded, and
permissions explicitly denied are removed from Allowed.

```go
func (s *MemoryRoleStore) GrantPermission(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error
```

- **Parâmetros:** `tenantID string`, `actorID string`, `perm string`, `scope Scope`, `expiresAt *time.Time`
- **Retornos:** `error`

GrantPermission directly grants perm to actorID within tenantID and scope.

```go
func (s *MemoryRoleStore) HasPermission(ctx context.Context, actor identity.Actor, perm string) (bool, error)
```

- **Parâmetros:** `ctx context.Context`, `actor identity.Actor`, `perm string`
- **Retornos:** `bool`, `error`

HasPermission reports whether actor has a permission matching perm in the active tenant
and scope. Explicit denies always take precedence over any allow (including "*").

```go
func (s *MemoryRoleStore) PermissionsForActor(ctx context.Context, actor identity.Actor) ([]string, error)
```

- **Parâmetros:** `ctx context.Context`, `actor identity.Actor`
- **Retornos:** `[]string`, `error`

PermissionsForActor returns the effective permissions for actor in the active tenant
and scope (defaults to ScopeGlobal when no scope is attached to ctx).

It is fail-closed when the tenant is missing from ctx (returning tenant.ErrMissingTenant).
Effective permissions combine actor.Scopes with all permissions defined for actor.Roles
and scoped assignments under the active tenant, minus any explicitly denied permissions.
If actor.TenantID is set and differs from the active tenant, no permissions are returned.

```go
func (s *MemoryRoleStore) RevokeDirectPermission(tenantID, actorID, perm string, scope Scope) error
```

- **Parâmetros:** `tenantID string`, `actorID string`, `perm string`, `scope Scope`
- **Retornos:** `error`

RevokeDirectPermission removes both direct allow and deny grants for perm on actorID within tenantID and scope.

```go
func (s *MemoryRoleStore) RevokeRole(tenantID, actorID, role string, scope Scope) error
```

- **Parâmetros:** `tenantID string`, `actorID string`, `role string`, `scope Scope`
- **Retornos:** `error`

RevokeRole removes a previously assigned role from actorID within tenantID and scope.

#### `type PermissionCatalog` (struct)

```go
type PermissionCatalog struct {
	mu    sync.RWMutex
	perms map[string]PermissionMeta
}
```

PermissionCatalog is a thread-safe registry of known permissions.

**Construtores:**

```go
func NewPermissionCatalog() *PermissionCatalog
```

- **Retornos:** `*PermissionCatalog`

NewPermissionCatalog creates an empty PermissionCatalog.

**Métodos:**

```go
func (c *PermissionCatalog) GroupByCategory() map[string][]PermissionMeta
```

- **Retornos:** `map[string][]PermissionMeta`

GroupByCategory groups all registered permissions by their Group field.
Permissions without a group are placed under "general".

```go
func (c *PermissionCatalog) Has(key string) bool
```

- **Parâmetros:** `key string`
- **Retornos:** `bool`

Has reports whether key is registered in the catalog.

```go
func (c *PermissionCatalog) List() []PermissionMeta
```

- **Retornos:** `[]PermissionMeta`

List returns all registered permissions sorted by Key.

```go
func (c *PermissionCatalog) Register(metas ...PermissionMeta) error
```

- **Parâmetros:** `metas ...PermissionMeta`
- **Retornos:** `error`

Register adds or updates one or more permission metadata entries in the catalog.

```go
func (c *PermissionCatalog) Validate(perms ...string) error
```

- **Parâmetros:** `perms ...string`
- **Retornos:** `error`

Validate checks that every permission in perms is either registered in the catalog
or is a wildcard matching at least one registered permission.

#### `type PermissionMeta` (struct)

```go
type PermissionMeta struct {
	Key         string
	Group       string
	Label       string
	Description string
}
```

PermissionMeta describes a permission for cataloging, documentation, and UI grouping.

**Campos:**

- `Key` (`string`)
- `Group` (`string`)
- `Label` (`string`)
- `Description` (`string`)

#### `type Policy` (interface)

```go
type Policy interface {
	Can(ctx context.Context, actor identity.Actor, ability string, resource any) bool
}
```

Policy evaluates authorization decisions for a specific resource type.

**Métodos da interface:**

- `Can` (`func(ctx context.Context, actor identity.Actor, ability string, resource any) bool`)

#### `type PolicyFunc` (named)

```go
type PolicyFunc func(ctx context.Context, actor identity.Actor, ability string, resource any) bool
```

PolicyFunc is an adapter that allows using an ordinary function as a Policy.

**Métodos:**

```go
func (f PolicyFunc) Can(ctx context.Context, actor identity.Actor, ability string, resource any) bool
```

- **Parâmetros:** `ctx context.Context`, `actor identity.Actor`, `ability string`, `resource any`
- **Retornos:** `bool`

Can calls f(ctx, actor, ability, resource), or returns false if f is nil.

#### `type Resource` (interface)

```go
type Resource interface {
	ResourceType() string
}
```

Resource is an optional interface that domain resources may implement to
declare the policy resourceType name explicitly.

**Métodos da interface:**

- `ResourceType` (`func() string`)

#### `type RoleDefinition` (struct)

```go
type RoleDefinition struct {
	Name        string
	Description string
	Permissions []string
	Inherits    []string
	SystemRole  bool
}
```

RoleDefinition describes a role with optional inheritance and system protection.

**Campos:**

- `Name` (`string`)
- `Description` (`string`)
- `Permissions` (`[]string`)
- `Inherits` (`[]string`)
- `SystemRole` (`bool`)

#### `type RoleResolverFunc` (named)

```go
type RoleResolverFunc func(ctx context.Context, actor identity.Actor, scope Scope) ([]string, error)
```

RoleResolverFunc dynamically resolves additional roles for an actor in a scope
(for example, from modules/accounts membership records).

#### `type RoleStore` (interface)

```go
type RoleStore interface {
	PermissionsForActor(ctx context.Context, actor identity.Actor) ([]string, error)
	HasPermission(ctx context.Context, actor identity.Actor, perm string) (bool, error)
}
```

RoleStore resolves effective permissions for an actor within the current tenant.

**Métodos da interface:**

- `PermissionsForActor` (`func(ctx context.Context, actor identity.Actor) ([]string, error)`)
- `HasPermission` (`func(ctx context.Context, actor identity.Actor, perm string) (bool, error)`)

#### `type Scope` (struct)

```go
type Scope struct {
	Kind ScopeKind
	ID   string
}
```

Scope represents the polymorphic target context of an authorization decision.

**Campos:**

- `Kind` (`ScopeKind`)
- `ID` (`string`)

**Construtores:**

```go
func AccountScope(id string) Scope
```

- **Parâmetros:** `id string`
- **Retornos:** `Scope`

AccountScope returns an account-level scope for id.

```go
func CustomScope(id string) Scope
```

- **Parâmetros:** `id string`
- **Retornos:** `Scope`

CustomScope returns a custom scope for id.

```go
func GlobalScope() Scope
```

- **Retornos:** `Scope`

GlobalScope returns the canonical tenant-wide global scope.

```go
func ResourceScope(id string) Scope
```

- **Parâmetros:** `id string`
- **Retornos:** `Scope`

ResourceScope returns a resource-level scope for id.

```go
func ScopeFromContext(ctx context.Context) (Scope, bool)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `Scope`, `bool`

ScopeFromContext extracts the Scope from ctx. When no scope is present,
it returns GlobalScope() and false.

**Métodos:**

```go
func (s Scope) IsGlobal() bool
```

- **Retornos:** `bool`

IsGlobal reports whether s represents the global scope.

```go
func (s Scope) Normalized() Scope
```

- **Retornos:** `Scope`

Normalized returns a canonical copy of s. Empty kinds default to ScopeGlobal,
and global scopes clear any ID.

```go
func (s Scope) String() string
```

- **Retornos:** `string`

String returns a human-readable representation of the scope.

#### `type ScopeKind` (named)

```go
type ScopeKind string
```

ScopeKind identifies the granularity of an authorization scope.

#### `type ScopedStore` (interface)

```go
type ScopedStore interface {
	RoleStore
	DefineRoleDef(tenantID string, def RoleDefinition) error
	DeleteRole(tenantID, role string) error
	AssignRole(tenantID, actorID, role string, scope Scope, expiresAt *time.Time) error
	RevokeRole(tenantID, actorID, role string, scope Scope) error
	GrantPermission(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error
	DenyPermission(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error
	RevokeDirectPermission(tenantID, actorID, perm string, scope Scope) error
	EffectivePermissions(ctx context.Context, actor identity.Actor, scope Scope) (EffectiveSnapshot, error)
}
```

ScopedStore extends RoleStore with scoped role assignments, inheritance,
direct allow/deny grants, expiration, and effective permission snapshots.

**Métodos da interface:**

- `RoleStore` (`embedded`)
- `DefineRoleDef` (`func(tenantID string, def RoleDefinition) error`)
- `DeleteRole` (`func(tenantID, role string) error`)
- `AssignRole` (`func(tenantID, actorID, role string, scope Scope, expiresAt *time.Time) error`)
- `RevokeRole` (`func(tenantID, actorID, role string, scope Scope) error`)
- `GrantPermission` (`func(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error`)
- `DenyPermission` (`func(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error`)
- `RevokeDirectPermission` (`func(tenantID, actorID, perm string, scope Scope) error`)
- `EffectivePermissions` (`func(ctx context.Context, actor identity.Actor, scope Scope) (EffectiveSnapshot, error)`)

