package authz

import (
	"context"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// RoleStore resolves effective permissions for an actor within the current tenant.
type RoleStore interface {
	PermissionsForActor(ctx context.Context, actor identity.Actor) ([]string, error)
	HasPermission(ctx context.Context, actor identity.Actor, perm string) (bool, error)
}

// MemoryRoleStore is a thread-safe, in-memory RoleStore and ScopedStore partitioned by tenant ID.
type MemoryRoleStore struct {
	mu          sync.RWMutex
	roles       map[string]map[string][]string
	roleDefs    map[string]map[string]RoleDefinition
	assignments map[string]map[string][]roleAssignment
	directPerms map[string]map[string][]directPermGrant
	now         func() time.Time
}

// NewMemoryRoleStore creates an empty MemoryRoleStore.
func NewMemoryRoleStore() *MemoryRoleStore {
	return &MemoryRoleStore{
		roles:       make(map[string]map[string][]string),
		roleDefs:    make(map[string]map[string]RoleDefinition),
		assignments: make(map[string]map[string][]roleAssignment),
		directPerms: make(map[string]map[string][]directPermGrant),
	}
}

// DefineRole registers or replaces the permissions assigned to role within tenantID.
// Invalid tenant IDs or empty role names are ignored (fail-closed).
func (s *MemoryRoleStore) DefineRole(tenantID, role string, permissions ...string) {
	if s == nil {
		return
	}
	if err := tenant.Validate(tenantID); err != nil {
		return
	}
	role = strings.TrimSpace(role)
	if role == "" {
		return
	}

	cleaned := make([]string, 0, len(permissions))
	seen := make(map[string]struct{}, len(permissions))
	for _, perm := range permissions {
		p := strings.TrimSpace(perm)
		if p == "" {
			continue
		}
		if _, exists := seen[p]; exists {
			continue
		}
		seen[p] = struct{}{}
		cleaned = append(cleaned, p)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.roles == nil {
		s.roles = make(map[string]map[string][]string)
	}
	tenantRoles, ok := s.roles[tenantID]
	if !ok {
		tenantRoles = make(map[string][]string)
		s.roles[tenantID] = tenantRoles
	}
	tenantRoles[role] = cleaned
}

// PermissionsForActor returns the effective permissions for actor in the active tenant
// and scope (defaults to ScopeGlobal when no scope is attached to ctx).
//
// It is fail-closed when the tenant is missing from ctx (returning tenant.ErrMissingTenant).
// Effective permissions combine actor.Scopes with all permissions defined for actor.Roles
// and scoped assignments under the active tenant, minus any explicitly denied permissions.
// If actor.TenantID is set and differs from the active tenant, no permissions are returned.
func (s *MemoryRoleStore) PermissionsForActor(ctx context.Context, actor identity.Actor) ([]string, error) {
	scope, _ := ScopeFromContext(ctx)
	snap, err := s.EffectivePermissions(ctx, actor, scope)
	if err != nil {
		return nil, err
	}
	return snap.Allowed, nil
}

// HasPermission reports whether actor has a permission matching perm in the active tenant
// and scope. Explicit denies always take precedence over any allow (including "*").
func (s *MemoryRoleStore) HasPermission(ctx context.Context, actor identity.Actor, perm string) (bool, error) {
	scope, _ := ScopeFromContext(ctx)
	snap, err := s.EffectivePermissions(ctx, actor, scope)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(perm) == "" {
		return false, nil
	}
	if matchesDenied(snap.Denied, perm) != "" {
		return false, nil
	}
	return matchesAllowed(snap.Allowed, perm) != "", nil
}
