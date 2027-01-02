package authz

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

var (
	// ErrSystemRoleProtected indicates that a system-protected role cannot be modified or deleted.
	ErrSystemRoleProtected = errors.New("authz: system role is protected")
	// ErrRoleCycle indicates that a role inheritance graph contains a cycle.
	ErrRoleCycle = errors.New("authz: role inheritance cycle detected")
	// ErrInvalidRole indicates an invalid role name or definition.
	ErrInvalidRole = errors.New("authz: invalid role definition")
	// ErrInvalidPermission indicates an invalid or unregistered permission key.
	ErrInvalidPermission = errors.New("authz: invalid permission")
)

// RoleDefinition describes a role with optional inheritance and system protection.
type RoleDefinition struct {
	Name        string
	Description string
	Permissions []string
	Inherits    []string
	SystemRole  bool
}

// PermissionMeta describes a permission for cataloging, documentation, and UI grouping.
type PermissionMeta struct {
	Key         string
	Group       string
	Label       string
	Description string
}

// PermissionCatalog is a thread-safe registry of known permissions.
type PermissionCatalog struct {
	mu    sync.RWMutex
	perms map[string]PermissionMeta
}

// NewPermissionCatalog creates an empty PermissionCatalog.
func NewPermissionCatalog() *PermissionCatalog {
	return &PermissionCatalog{
		perms: make(map[string]PermissionMeta),
	}
}

// Register adds or updates one or more permission metadata entries in the catalog.
func (c *PermissionCatalog) Register(metas ...PermissionMeta) error {
	if c == nil {
		return ErrInvalidPermission
	}
	cleaned := make([]PermissionMeta, 0, len(metas))
	for _, m := range metas {
		key := strings.TrimSpace(m.Key)
		if key == "" {
			return fmt.Errorf("%w: empty permission key", ErrInvalidPermission)
		}
		cleaned = append(cleaned, PermissionMeta{
			Key:         key,
			Group:       strings.TrimSpace(m.Group),
			Label:       strings.TrimSpace(m.Label),
			Description: strings.TrimSpace(m.Description),
		})
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	if c.perms == nil {
		c.perms = make(map[string]PermissionMeta)
	}
	for _, m := range cleaned {
		c.perms[m.Key] = m
	}
	return nil
}

// List returns all registered permissions sorted by Key.
func (c *PermissionCatalog) List() []PermissionMeta {
	if c == nil {
		return nil
	}
	c.mu.RLock()
	defer c.mu.RUnlock()

	out := make([]PermissionMeta, 0, len(c.perms))
	for _, m := range c.perms {
		out = append(out, m)
	}
	slices.SortFunc(out, func(a, b PermissionMeta) int {
		return strings.Compare(a.Key, b.Key)
	})
	return out
}

// GroupByCategory groups all registered permissions by their Group field.
// Permissions without a group are placed under "general".
func (c *PermissionCatalog) GroupByCategory() map[string][]PermissionMeta {
	if c == nil {
		return nil
	}
	all := c.List()
	grouped := make(map[string][]PermissionMeta)
	for _, m := range all {
		group := m.Group
		if group == "" {
			group = "general"
		}
		grouped[group] = append(grouped[group], m)
	}
	return grouped
}

// Has reports whether key is registered in the catalog.
func (c *PermissionCatalog) Has(key string) bool {
	if c == nil {
		return false
	}
	k := strings.TrimSpace(key)
	if k == "" {
		return false
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	_, ok := c.perms[k]
	return ok
}

// Validate checks that every permission in perms is either registered in the catalog
// or is a wildcard matching at least one registered permission.
func (c *PermissionCatalog) Validate(perms ...string) error {
	if c == nil {
		return ErrInvalidPermission
	}
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, raw := range perms {
		p := strings.TrimSpace(raw)
		if p == "" {
			return fmt.Errorf("%w: empty permission", ErrInvalidPermission)
		}
		if _, ok := c.perms[p]; ok {
			continue
		}
		if p == "*" || strings.HasSuffix(p, ".*") || strings.HasSuffix(p, ":*") {
			matched := false
			for key := range c.perms {
				if MatchPermission(p, key) {
					matched = true
					break
				}
			}
			if matched {
				continue
			}
		}
		return fmt.Errorf("%w: %q is not registered", ErrInvalidPermission, p)
	}
	return nil
}

// EffectiveSnapshot captures the resolved roles, allowed permissions, and denied
// permissions for an actor within a specific scope.
type EffectiveSnapshot struct {
	Roles   []string
	Allowed []string
	Denied  []string
	Scope   Scope
}

// ScopedStore extends RoleStore with scoped role assignments, inheritance,
// direct allow/deny grants, expiration, and effective permission snapshots.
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

type roleAssignment struct {
	Role      string
	Scope     Scope
	ExpiresAt *time.Time
}

type directPermGrant struct {
	Perm      string
	Scope     Scope
	Deny      bool
	ExpiresAt *time.Time
}

func cloneTimePtr(t *time.Time) *time.Time {
	if t == nil {
		return nil
	}
	cp := *t
	return &cp
}

func isExpired(expiresAt *time.Time, now time.Time) bool {
	if expiresAt == nil || expiresAt.IsZero() {
		return false
	}
	return !now.Before(*expiresAt)
}

func scopeApplies(grantScope, targetScope Scope) bool {
	g := grantScope.Normalized()
	t := targetScope.Normalized()
	if g.IsGlobal() {
		return true
	}
	return g == t
}

func cleanUniqueStrings(items []string) []string {
	out := make([]string, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		v := strings.TrimSpace(item)
		if v == "" {
			continue
		}
		if _, ok := seen[v]; ok {
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
	}
	return out
}

// DefineRoleDef registers or updates a RoleDefinition within tenantID.
// It rejects cycles in role inheritance and blocks modifications to existing SystemRole definitions.
func (s *MemoryRoleStore) DefineRoleDef(tenantID string, def RoleDefinition) error {
	if s == nil {
		return ErrInvalidRole
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	name := strings.TrimSpace(def.Name)
	if name == "" {
		return fmt.Errorf("%w: empty role name", ErrInvalidRole)
	}

	cleaned := RoleDefinition{
		Name:        name,
		Description: strings.TrimSpace(def.Description),
		Permissions: cleanUniqueStrings(def.Permissions),
		Inherits:    cleanUniqueStrings(def.Inherits),
		SystemRole:  def.SystemRole,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.roleDefs == nil {
		s.roleDefs = make(map[string]map[string]RoleDefinition)
	}
	tenantDefs, ok := s.roleDefs[tenantID]
	if !ok {
		tenantDefs = make(map[string]RoleDefinition)
		s.roleDefs[tenantID] = tenantDefs
	}

	if existing, exists := tenantDefs[name]; exists && existing.SystemRole {
		return fmt.Errorf("%w: %s", ErrSystemRoleProtected, name)
	}

	// Check for inheritance cycles before committing.
	if hasInheritanceCycle(tenantDefs, name, cleaned.Inherits) {
		return fmt.Errorf("%w: %s", ErrRoleCycle, name)
	}

	tenantDefs[name] = cleaned

	if s.roles == nil {
		s.roles = make(map[string]map[string][]string)
	}
	tenantRoles, ok := s.roles[tenantID]
	if !ok {
		tenantRoles = make(map[string][]string)
		s.roles[tenantID] = tenantRoles
	}
	tenantRoles[name] = slices.Clone(cleaned.Permissions)

	return nil
}

func hasInheritanceCycle(defs map[string]RoleDefinition, start string, directParents []string) bool {
	visited := make(map[string]bool)
	var dfs func(curr string) bool
	dfs = func(curr string) bool {
		if curr == start {
			return true
		}
		if visited[curr] {
			return false
		}
		visited[curr] = true
		def, ok := defs[curr]
		if !ok {
			return false
		}
		for _, parent := range def.Inherits {
			if dfs(parent) {
				return true
			}
		}
		return false
	}

	for _, parent := range directParents {
		if dfs(parent) {
			return true
		}
	}
	return false
}

// DeleteRole removes a role definition from tenantID.
// SystemRole definitions cannot be deleted and return ErrSystemRoleProtected.
func (s *MemoryRoleStore) DeleteRole(tenantID, role string) error {
	if s == nil {
		return ErrInvalidRole
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	name := strings.TrimSpace(role)
	if name == "" {
		return fmt.Errorf("%w: empty role name", ErrInvalidRole)
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if tenantDefs, ok := s.roleDefs[tenantID]; ok {
		if existing, exists := tenantDefs[name]; exists && existing.SystemRole {
			return fmt.Errorf("%w: %s", ErrSystemRoleProtected, name)
		}
		delete(tenantDefs, name)
	}
	if tenantRoles, ok := s.roles[tenantID]; ok {
		delete(tenantRoles, name)
	}
	return nil
}

// AssignRole assigns role to actorID within tenantID and scope, with an optional expiration time.
func (s *MemoryRoleStore) AssignRole(tenantID, actorID, role string, scope Scope, expiresAt *time.Time) error {
	if s == nil {
		return ErrInvalidRole
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	aid := strings.TrimSpace(actorID)
	r := strings.TrimSpace(role)
	if aid == "" || r == "" {
		return fmt.Errorf("%w: actorID and role are required", ErrInvalidRole)
	}
	normScope := scope.Normalized()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.assignments == nil {
		s.assignments = make(map[string]map[string][]roleAssignment)
	}
	tenantAssigns, ok := s.assignments[tenantID]
	if !ok {
		tenantAssigns = make(map[string][]roleAssignment)
		s.assignments[tenantID] = tenantAssigns
	}

	list := tenantAssigns[aid]
	for i := range list {
		if list[i].Role == r && list[i].Scope == normScope {
			list[i].ExpiresAt = cloneTimePtr(expiresAt)
			tenantAssigns[aid] = list
			return nil
		}
	}
	tenantAssigns[aid] = append(list, roleAssignment{
		Role:      r,
		Scope:     normScope,
		ExpiresAt: cloneTimePtr(expiresAt),
	})
	return nil
}

// RevokeRole removes a previously assigned role from actorID within tenantID and scope.
func (s *MemoryRoleStore) RevokeRole(tenantID, actorID, role string, scope Scope) error {
	if s == nil {
		return ErrInvalidRole
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	aid := strings.TrimSpace(actorID)
	r := strings.TrimSpace(role)
	if aid == "" || r == "" {
		return fmt.Errorf("%w: actorID and role are required", ErrInvalidRole)
	}
	normScope := scope.Normalized()

	s.mu.Lock()
	defer s.mu.Unlock()

	tenantAssigns, ok := s.assignments[tenantID]
	if !ok {
		return nil
	}
	list := tenantAssigns[aid]
	filtered := list[:0]
	for _, a := range list {
		if a.Role == r && a.Scope == normScope {
			continue
		}
		filtered = append(filtered, a)
	}
	tenantAssigns[aid] = filtered
	return nil
}

// GrantPermission directly grants perm to actorID within tenantID and scope.
func (s *MemoryRoleStore) GrantPermission(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error {
	return s.setDirectPermission(tenantID, actorID, perm, scope, false, expiresAt)
}

// DenyPermission explicitly denies perm to actorID within tenantID and scope.
// Explicit denies always override any allow, including "*".
func (s *MemoryRoleStore) DenyPermission(tenantID, actorID, perm string, scope Scope, expiresAt *time.Time) error {
	return s.setDirectPermission(tenantID, actorID, perm, scope, true, expiresAt)
}

func (s *MemoryRoleStore) setDirectPermission(tenantID, actorID, perm string, scope Scope, deny bool, expiresAt *time.Time) error {
	if s == nil {
		return ErrInvalidPermission
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	aid := strings.TrimSpace(actorID)
	p := strings.TrimSpace(perm)
	if aid == "" || p == "" {
		return fmt.Errorf("%w: actorID and permission are required", ErrInvalidPermission)
	}
	normScope := scope.Normalized()

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.directPerms == nil {
		s.directPerms = make(map[string]map[string][]directPermGrant)
	}
	tenantGrants, ok := s.directPerms[tenantID]
	if !ok {
		tenantGrants = make(map[string][]directPermGrant)
		s.directPerms[tenantID] = tenantGrants
	}

	list := tenantGrants[aid]
	for i := range list {
		if list[i].Perm == p && list[i].Scope == normScope && list[i].Deny == deny {
			list[i].ExpiresAt = cloneTimePtr(expiresAt)
			tenantGrants[aid] = list
			return nil
		}
	}
	tenantGrants[aid] = append(list, directPermGrant{
		Perm:      p,
		Scope:     normScope,
		Deny:      deny,
		ExpiresAt: cloneTimePtr(expiresAt),
	})
	return nil
}

// RevokeDirectPermission removes both direct allow and deny grants for perm on actorID within tenantID and scope.
func (s *MemoryRoleStore) RevokeDirectPermission(tenantID, actorID, perm string, scope Scope) error {
	if s == nil {
		return ErrInvalidPermission
	}
	if err := tenant.Validate(tenantID); err != nil {
		return err
	}
	aid := strings.TrimSpace(actorID)
	p := strings.TrimSpace(perm)
	if aid == "" || p == "" {
		return fmt.Errorf("%w: actorID and permission are required", ErrInvalidPermission)
	}
	normScope := scope.Normalized()

	s.mu.Lock()
	defer s.mu.Unlock()

	tenantGrants, ok := s.directPerms[tenantID]
	if !ok {
		return nil
	}
	list := tenantGrants[aid]
	filtered := list[:0]
	for _, g := range list {
		if g.Perm == p && g.Scope == normScope {
			continue
		}
		filtered = append(filtered, g)
	}
	tenantGrants[aid] = filtered
	return nil
}

// EffectivePermissions computes the effective roles, allowed permissions, and denied
// permissions for actor in the active tenant and target scope.
// Expired assignments and grants are ignored, inherited roles are expanded, and
// permissions explicitly denied are removed from Allowed.
func (s *MemoryRoleStore) EffectivePermissions(ctx context.Context, actor identity.Actor, scope Scope) (EffectiveSnapshot, error) {
	normScope := scope.Normalized()
	tenantID, err := tenant.Require(ctx)
	if err != nil {
		return EffectiveSnapshot{Scope: normScope}, err
	}
	if !actor.IsAuthenticated() {
		return EffectiveSnapshot{Scope: normScope}, nil
	}
	if actor.TenantID != "" && actor.TenantID != tenantID {
		return EffectiveSnapshot{Scope: normScope}, nil
	}

	now := time.Now().UTC()
	if s != nil && s.now != nil {
		now = s.now()
	}

	var (
		allowed     []string
		allowedSeen = make(map[string]struct{})
		denied      []string
		deniedSeen  = make(map[string]struct{})
		roles       []string
		rolesSeen   = make(map[string]struct{})
	)

	addAllowed := func(raw string) {
		p := strings.TrimSpace(raw)
		if p == "" {
			return
		}
		if _, ok := allowedSeen[p]; ok {
			return
		}
		allowedSeen[p] = struct{}{}
		allowed = append(allowed, p)
	}

	addDenied := func(raw string) {
		p := strings.TrimSpace(raw)
		if p == "" {
			return
		}
		if _, ok := deniedSeen[p]; ok {
			return
		}
		deniedSeen[p] = struct{}{}
		denied = append(denied, p)
	}

	// 1. Actor scopes first (preserves legacy PermissionsForActor ordering).
	for _, sc := range actor.Scopes {
		addAllowed(sc)
	}

	if s != nil {
		s.mu.RLock()
		tenantRoles := s.roles[tenantID]
		tenantDefs := s.roleDefs[tenantID]

		// Collect initial roles: actor.Roles + non-expired scoped assignments.
		var seedRoles []string
		for _, r := range actor.Roles {
			if tr := strings.TrimSpace(r); tr != "" {
				seedRoles = append(seedRoles, tr)
			}
		}
		if tenantAssigns, ok := s.assignments[tenantID]; ok {
			for _, a := range tenantAssigns[actor.ID] {
				if isExpired(a.ExpiresAt, now) {
					continue
				}
				if scopeApplies(a.Scope, normScope) {
					seedRoles = append(seedRoles, a.Role)
				}
			}
		}

		// Expand roles recursively with cycle guard.
		var expandRole func(r string)
		expandRole = func(r string) {
			if _, ok := rolesSeen[r]; ok {
				return
			}
			rolesSeen[r] = struct{}{}
			roles = append(roles, r)

			if def, ok := tenantDefs[r]; ok {
				for _, p := range def.Permissions {
					addAllowed(p)
				}
				for _, parent := range def.Inherits {
					expandRole(parent)
				}
				return
			}
			for _, p := range tenantRoles[r] {
				addAllowed(p)
			}
		}

		for _, r := range seedRoles {
			expandRole(r)
		}

		// Direct permissions (allow and deny) applicable to scope and not expired.
		if tenantGrants, ok := s.directPerms[tenantID]; ok {
			for _, g := range tenantGrants[actor.ID] {
				if isExpired(g.ExpiresAt, now) {
					continue
				}
				if !scopeApplies(g.Scope, normScope) {
					continue
				}
				if g.Deny {
					addDenied(g.Perm)
				} else {
					addAllowed(g.Perm)
				}
			}
		}
		s.mu.RUnlock()
	}

	// Remove explicitly denied permissions from Allowed.
	if len(denied) > 0 && len(allowed) > 0 {
		filtered := make([]string, 0, len(allowed))
		for _, a := range allowed {
			blocked := false
			for _, d := range denied {
				if MatchPermission(d, a) {
					blocked = true
					break
				}
			}
			if !blocked {
				filtered = append(filtered, a)
			}
		}
		allowed = filtered
	}

	return EffectiveSnapshot{
		Roles:   roles,
		Allowed: allowed,
		Denied:  denied,
		Scope:   normScope,
	}, nil
}

// matchesDenied returns the first denied pattern that matches perm, or "".
func matchesDenied(denied []string, perm string) string {
	for _, d := range denied {
		if MatchPermission(d, perm) {
			return d
		}
	}
	return ""
}

// matchesAllowed returns the first allowed pattern that matches perm, or "".
func matchesAllowed(allowed []string, perm string) string {
	for _, a := range allowed {
		if MatchPermission(a, perm) {
			return a
		}
	}
	return ""
}

// Compile-time interface check.
var _ ScopedStore = (*MemoryRoleStore)(nil)
