package authz

import (
	"context"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

// RoleStore resolves effective permissions for an actor within the current tenant.
type RoleStore interface {
	PermissionsForActor(ctx context.Context, actor identity.Actor) ([]string, error)
	HasPermission(ctx context.Context, actor identity.Actor, perm string) (bool, error)
}

// MemoryRoleStore is a thread-safe, in-memory RoleStore partitioned by tenant ID.
type MemoryRoleStore struct {
	mu    sync.RWMutex
	roles map[string]map[string][]string
}

// NewMemoryRoleStore creates an empty MemoryRoleStore.
func NewMemoryRoleStore() *MemoryRoleStore {
	return &MemoryRoleStore{
		roles: make(map[string]map[string][]string),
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

// PermissionsForActor returns the effective permissions for actor in the active tenant.
//
// It is fail-closed when the tenant is missing from ctx (returning tenant.ErrMissingTenant).
// Effective permissions combine actor.Scopes with all permissions defined for actor.Roles
// under the active tenant. If actor.TenantID is set and differs from the active tenant,
// no permissions are returned.
func (s *MemoryRoleStore) PermissionsForActor(ctx context.Context, actor identity.Actor) ([]string, error) {
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return nil, err
	}
	if !actor.IsAuthenticated() {
		return nil, nil
	}
	if actor.TenantID != "" && actor.TenantID != tenantID {
		return nil, nil
	}

	seen := make(map[string]struct{})
	perms := make([]string, 0, len(actor.Scopes))
	addPerm := func(raw string) {
		p := strings.TrimSpace(raw)
		if p == "" {
			return
		}
		if _, exists := seen[p]; exists {
			return
		}
		seen[p] = struct{}{}
		perms = append(perms, p)
	}

	for _, scope := range actor.Scopes {
		addPerm(scope)
	}

	if s != nil {
		s.mu.RLock()
		tenantRoles := s.roles[tenantID]
		for _, role := range actor.Roles {
			r := strings.TrimSpace(role)
			if r == "" {
				continue
			}
			for _, perm := range tenantRoles[r] {
				addPerm(perm)
			}
		}
		s.mu.RUnlock()
	}

	return perms, nil
}

// HasPermission reports whether actor has a permission matching perm in the active tenant.
func (s *MemoryRoleStore) HasPermission(ctx context.Context, actor identity.Actor, perm string) (bool, error) {
	perms, err := s.PermissionsForActor(ctx, actor)
	if err != nil {
		return false, err
	}
	if strings.TrimSpace(perm) == "" {
		return false, nil
	}
	for _, granted := range perms {
		if MatchPermission(granted, perm) {
			return true, nil
		}
	}
	return false, nil
}
