package authz_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func TestScope_ContextAndMiddleware(t *testing.T) {
	t.Run("default scope is global", func(t *testing.T) {
		s, ok := authz.ScopeFromContext(context.Background())
		if ok {
			t.Fatal("expected ok=false when no scope in context")
		}
		if s.Kind != authz.ScopeGlobal || !s.IsGlobal() {
			t.Fatalf("got %+v, want global scope", s)
		}
	})

	t.Run("WithScope stores normalized scope", func(t *testing.T) {
		ctx := authz.WithScope(context.Background(), authz.AccountScope(" acc_42 "))
		s, ok := authz.ScopeFromContext(ctx)
		if !ok {
			t.Fatal("expected ok=true")
		}
		if s.Kind != authz.ScopeAccount || s.ID != "acc_42" || s.String() != "account:acc_42" {
			t.Fatalf("unexpected scope: %+v", s)
		}
	})

	t.Run("WithScopeResolver injects scope and handles errors", func(t *testing.T) {
		var gotScope authz.Scope
		next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotScope, _ = authz.ScopeFromContext(r.Context())
			w.WriteHeader(http.StatusOK)
		})

		mw := authz.WithScopeResolver(func(r *http.Request) (authz.Scope, error) {
			accID := r.Header.Get("X-Account-ID")
			if accID == "" {
				return authz.Scope{}, errors.New("missing account header")
			}
			if accID == "forbidden" {
				return authz.Scope{}, authz.ErrForbidden
			}
			return authz.AccountScope(accID), nil
		})

		h := mw(next)

		// 400 on generic error
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", rec.Code)
		}

		// 403 on ErrForbidden
		req403 := httptest.NewRequest(http.MethodGet, "/", nil)
		req403.Header.Set("X-Account-ID", "forbidden")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req403)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", rec.Code)
		}

		// 200 with resolved scope
		req200 := httptest.NewRequest(http.MethodGet, "/", nil)
		req200.Header.Set("X-Account-ID", "acc_99")
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req200)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200", rec.Code)
		}
		if gotScope != authz.AccountScope("acc_99") {
			t.Fatalf("gotScope = %+v, want account:acc_99", gotScope)
		}
	})
}

func TestScopedStore_ScopesDenyExpirationInheritanceAndSystemRole(t *testing.T) {
	store := authz.NewMemoryRoleStore()
	ctxBase := tenant.MustWithTenant(context.Background(), "acme")

	// Define roles with inheritance and SystemRole protection.
	if err := store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "viewer",
		Description: "Read-only access",
		Permissions: []string{"invoices.read", "reports.read"},
	}); err != nil {
		t.Fatalf("DefineRoleDef viewer: %v", err)
	}

	if err := store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "editor",
		Description: "Can edit invoices and inherits viewer",
		Permissions: []string{"invoices.write"},
		Inherits:    []string{"viewer"},
	}); err != nil {
		t.Fatalf("DefineRoleDef editor: %v", err)
	}

	if err := store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "superadmin",
		Description: "System protected superadmin",
		Permissions: []string{"*"},
		SystemRole:  true,
	}); err != nil {
		t.Fatalf("DefineRoleDef superadmin: %v", err)
	}

	t.Run("system role cannot be modified or deleted", func(t *testing.T) {
		err := store.DefineRoleDef("acme", authz.RoleDefinition{
			Name:        "superadmin",
			Permissions: []string{"invoices.read"},
		})
		if !errors.Is(err, authz.ErrSystemRoleProtected) {
			t.Fatalf("expected ErrSystemRoleProtected on modify, got %v", err)
		}

		err = store.DeleteRole("acme", "superadmin")
		if !errors.Is(err, authz.ErrSystemRoleProtected) {
			t.Fatalf("expected ErrSystemRoleProtected on delete, got %v", err)
		}
	})

	t.Run("cycle detection rejects direct and indirect cycles", func(t *testing.T) {
		// Direct self-cycle: loop -> loop
		err := store.DefineRoleDef("acme", authz.RoleDefinition{
			Name:     "loop",
			Inherits: []string{"loop"},
		})
		if !errors.Is(err, authz.ErrRoleCycle) {
			t.Fatalf("expected ErrRoleCycle for self-cycle, got %v", err)
		}

		// Indirect cycle: viewer -> editor -> viewer
		err = store.DefineRoleDef("acme", authz.RoleDefinition{
			Name:     "viewer",
			Inherits: []string{"editor"},
		})
		if !errors.Is(err, authz.ErrRoleCycle) {
			t.Fatalf("expected ErrRoleCycle for indirect cycle, got %v", err)
		}
	})

	t.Run("role inheritance and scope isolation (global vs account vs resource)", func(t *testing.T) {
		actor := identity.Actor{ID: "u_scoped", Type: identity.TypeUser}

		// Assign editor only on account:acc_1
		if err := store.AssignRole("acme", actor.ID, "editor", authz.AccountScope("acc_1"), nil); err != nil {
			t.Fatalf("AssignRole: %v", err)
		}
		// Direct grant only on resource:inv_7
		if err := store.GrantPermission("acme", actor.ID, "invoices.approve", authz.ResourceScope("inv_7"), nil); err != nil {
			t.Fatalf("GrantPermission: %v", err)
		}

		// In account:acc_1 -> has invoices.write AND inherited invoices.read
		ctxAcc1 := authz.WithScope(ctxBase, authz.AccountScope("acc_1"))
		okWrite, err := store.HasPermission(ctxAcc1, actor, "invoices.write")
		if err != nil || !okWrite {
			t.Fatalf("expected invoices.write in acc_1, got (%v, %v)", okWrite, err)
		}
		okRead, err := store.HasPermission(ctxAcc1, actor, "invoices.read")
		if err != nil || !okRead {
			t.Fatalf("expected inherited invoices.read in acc_1, got (%v, %v)", okRead, err)
		}

		// In account:acc_2 -> NOT allowed
		ctxAcc2 := authz.WithScope(ctxBase, authz.AccountScope("acc_2"))
		okAcc2, err := store.HasPermission(ctxAcc2, actor, "invoices.read")
		if err != nil || okAcc2 {
			t.Fatalf("expected no access in acc_2, got (%v, %v)", okAcc2, err)
		}

		// In resource:inv_7 -> has invoices.approve, not in inv_8
		ctxInv7 := authz.WithScope(ctxBase, authz.ResourceScope("inv_7"))
		okInv7, err := store.HasPermission(ctxInv7, actor, "invoices.approve")
		if err != nil || !okInv7 {
			t.Fatalf("expected invoices.approve in inv_7, got (%v, %v)", okInv7, err)
		}
		ctxInv8 := authz.WithScope(ctxBase, authz.ResourceScope("inv_8"))
		okInv8, err := store.HasPermission(ctxInv8, actor, "invoices.approve")
		if err != nil || okInv8 {
			t.Fatalf("expected no invoices.approve in inv_8, got (%v, %v)", okInv8, err)
		}
	})

	t.Run("explicit deny ALWAYS beats wildcard *", func(t *testing.T) {
		actor := identity.Actor{ID: "u_root_restricted", Type: identity.TypeUser}
		if err := store.AssignRole("acme", actor.ID, "superadmin", authz.GlobalScope(), nil); err != nil {
			t.Fatalf("AssignRole superadmin: %v", err)
		}
		if err := store.DenyPermission("acme", actor.ID, "invoices.delete", authz.GlobalScope(), nil); err != nil {
			t.Fatalf("DenyPermission: %v", err)
		}

		// Allowed for other actions via "*"
		okRead, err := store.HasPermission(ctxBase, actor, "invoices.read")
		if err != nil || !okRead {
			t.Fatalf("expected invoices.read allowed via *, got (%v, %v)", okRead, err)
		}
		// Explicitly denied beats "*"
		okDelete, err := store.HasPermission(ctxBase, actor, "invoices.delete")
		if err != nil || okDelete {
			t.Fatalf("expected invoices.delete denied despite *, got (%v, %v)", okDelete, err)
		}

		// EffectivePermissions snapshot reflects denied
		snap, err := store.EffectivePermissions(ctxBase, actor, authz.GlobalScope())
		if err != nil {
			t.Fatalf("EffectivePermissions: %v", err)
		}
		if !slices.Contains(snap.Denied, "invoices.delete") {
			t.Fatalf("expected invoices.delete in snap.Denied, got %v", snap.Denied)
		}
		if !slices.Contains(snap.Roles, "superadmin") {
			t.Fatalf("expected superadmin in snap.Roles, got %v", snap.Roles)
		}

		// Revoking direct deny restores "*" access
		if err := store.RevokeDirectPermission("acme", actor.ID, "invoices.delete", authz.GlobalScope()); err != nil {
			t.Fatalf("RevokeDirectPermission: %v", err)
		}
		okDeleteAfter, err := store.HasPermission(ctxBase, actor, "invoices.delete")
		if err != nil || !okDeleteAfter {
			t.Fatalf("expected invoices.delete allowed after revoking deny, got (%v, %v)", okDeleteAfter, err)
		}
	})

	t.Run("expiration is respected for roles and direct permissions", func(t *testing.T) {
		actor := identity.Actor{ID: "u_temp", Type: identity.TypeUser}
		past := time.Now().Add(-1 * time.Minute)
		future := time.Now().Add(1 * time.Hour)

		if err := store.AssignRole("acme", actor.ID, "editor", authz.GlobalScope(), &past); err != nil {
			t.Fatalf("AssignRole expired: %v", err)
		}
		if err := store.GrantPermission("acme", actor.ID, "billing.view", authz.GlobalScope(), &future); err != nil {
			t.Fatalf("GrantPermission future: %v", err)
		}
		if err := store.GrantPermission("acme", actor.ID, "billing.export", authz.GlobalScope(), &past); err != nil {
			t.Fatalf("GrantPermission expired: %v", err)
		}

		okEditor, _ := store.HasPermission(ctxBase, actor, "invoices.write")
		if okEditor {
			t.Fatal("expected expired role assignment to be ignored")
		}
		okView, _ := store.HasPermission(ctxBase, actor, "billing.view")
		if !okView {
			t.Fatal("expected non-expired direct grant to be active")
		}
		okExport, _ := store.HasPermission(ctxBase, actor, "billing.export")
		if okExport {
			t.Fatal("expected expired direct grant to be ignored")
		}
	})
}

func TestPermissionCatalog(t *testing.T) {
	cat := authz.NewPermissionCatalog()
	err := cat.Register(
		authz.PermissionMeta{Key: "invoices.read", Group: "billing", Label: "Read Invoices", Description: "View invoices"},
		authz.PermissionMeta{Key: "invoices.create", Group: "billing", Label: "Create Invoices", Description: "Issue invoices"},
		authz.PermissionMeta{Key: "users.manage", Group: "iam", Label: "Manage Users", Description: "Create and edit users"},
	)
	if err != nil {
		t.Fatalf("Register: %v", err)
	}

	if !cat.Has("invoices.read") || cat.Has("unknown.perm") {
		t.Fatal("unexpected Has results")
	}

	list := cat.List()
	if len(list) != 3 || list[0].Key != "invoices.create" {
		t.Fatalf("unexpected sorted List: %+v", list)
	}

	grouped := cat.GroupByCategory()
	if len(grouped["billing"]) != 2 || len(grouped["iam"]) != 1 {
		t.Fatalf("unexpected GroupByCategory: %+v", grouped)
	}

	if err := cat.Validate("invoices.read", "invoices.*", "*"); err != nil {
		t.Fatalf("expected valid permissions, got %v", err)
	}
	if err := cat.Validate("nonexistent.perm"); !errors.Is(err, authz.ErrInvalidPermission) {
		t.Fatalf("expected ErrInvalidPermission, got %v", err)
	}
}

func TestGate_DecideAuditRoleResolverAndFeatureChecker(t *testing.T) {
	store := authz.NewMemoryRoleStore()
	_ = store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "account_admin",
		Permissions: []string{"invoices.*"},
	})

	var (
		auditMu   sync.Mutex
		decisions []authz.Decision
	)

	// Simulate modules/accounts membership lookup per scope.
	accountRoles := map[string][]string{
		"u_member@account:acc_1": {"account_admin"},
	}

	// Simulate modules/billing feature flags.
	enabledFeatures := map[string]bool{
		"invoicing": true,
		"ai_audit":  false,
	}

	gate := authz.NewGate(
		authz.WithRoleStore(store),
		authz.WithAuditHook(func(_ context.Context, d authz.Decision) {
			auditMu.Lock()
			decisions = append(decisions, d)
			auditMu.Unlock()
		}),
		authz.WithRoleResolver(func(_ context.Context, actor identity.Actor, scope authz.Scope) ([]string, error) {
			return accountRoles[actor.ID+"@"+scope.String()], nil
		}),
		authz.WithFeatureChecker(func(_ context.Context, feature string) (bool, error) {
			return enabledFeatures[feature], nil
		}),
	)

	ctxBase := tenant.MustWithTenant(context.Background(), "acme")
	actor := identity.Actor{ID: "u_member", Type: identity.TypeUser}

	// Allowed in acc_1 via RoleResolver
	ctxAcc1 := authz.WithScope(identity.WithActor(ctxBase, actor), authz.AccountScope("acc_1"))
	dec := gate.Decide(ctxAcc1, "invoices.create", nil)
	if !dec.Allowed || dec.MatchedBy != "role_store" || dec.Scope != authz.AccountScope("acc_1") || dec.TenantID != "acme" || dec.ActorID != "u_member" {
		t.Fatalf("unexpected Decision: %+v", dec)
	}
	if dec.EvaluatedAt.IsZero() || dec.Reason == "" {
		t.Fatalf("expected EvaluatedAt and Reason to be populated: %+v", dec)
	}

	// Explicit deny beats RoleResolver + wildcard
	_ = store.DenyPermission("acme", actor.ID, "invoices.delete", authz.AccountScope("acc_1"), nil)
	decDeny := gate.Decide(ctxAcc1, "invoices.delete", nil)
	if decDeny.Allowed || decDeny.MatchedBy != "deny" {
		t.Fatalf("expected explicit deny decision, got %+v", decDeny)
	}

	// Verify audit hook captured both decisions
	auditMu.Lock()
	count := len(decisions)
	auditMu.Unlock()
	if count != 2 {
		t.Fatalf("expected 2 audited decisions, got %d", count)
	}

	// Middleware RequireFeatureAndAbility
	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Feature enabled + ability allowed -> 200
	hOK := authz.RequireFeatureAndAbility(gate, "invoicing", "invoices.create")(okHandler)
	req := httptest.NewRequest(http.MethodPost, "/invoices", nil).WithContext(ctxAcc1)
	rec := httptest.NewRecorder()
	hOK.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("RequireFeatureAndAbility allowed status = %d, want 200", rec.Code)
	}

	// Feature disabled + ability allowed -> 403
	hNoFeat := authz.RequireFeatureAndAbility(gate, "ai_audit", "invoices.create")(okHandler)
	rec = httptest.NewRecorder()
	hNoFeat.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("RequireFeatureAndAbility disabled feature status = %d, want 403", rec.Code)
	}

	// Feature enabled + ability denied -> 403
	hDeniedAbility := authz.RequireFeatureAndAbility(gate, "invoicing", "invoices.delete")(okHandler)
	rec = httptest.NewRecorder()
	hDeniedAbility.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("RequireFeatureAndAbility denied ability status = %d, want 403", rec.Code)
	}

	// Unauthenticated -> 401
	rec = httptest.NewRecorder()
	hOK.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/invoices", nil))
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("RequireFeatureAndAbility unauthenticated status = %d, want 401", rec.Code)
	}
}

func TestScopedStoreAndGate_ConcurrencyRace(t *testing.T) {
	store := authz.NewMemoryRoleStore()
	_ = store.DefineRoleDef("acme", authz.RoleDefinition{
		Name:        "base",
		Permissions: []string{"items.read"},
	})
	cat := authz.NewPermissionCatalog()
	_ = cat.Register(authz.PermissionMeta{Key: "items.read", Group: "items"})

	gate := authz.NewGate(
		authz.WithRoleStore(store),
		authz.WithAuditHook(func(_ context.Context, _ authz.Decision) {}),
		authz.WithRoleResolver(func(_ context.Context, _ identity.Actor, _ authz.Scope) ([]string, error) {
			return []string{"base"}, nil
		}),
	)

	ctxBase := tenant.MustWithTenant(context.Background(), "acme")

	var wg sync.WaitGroup
	for i := range 24 {
		wg.Add(2)
		go func(n int) {
			defer wg.Done()
			actorID := fmt.Sprintf("u_%d", n%6)
			sc := authz.AccountScope(fmt.Sprintf("acc_%d", n%4))
			_ = store.AssignRole("acme", actorID, "base", sc, nil)
			_ = store.GrantPermission("acme", actorID, fmt.Sprintf("items.op_%d", n), sc, nil)
			if n%3 == 0 {
				_ = store.DenyPermission("acme", actorID, "items.delete", sc, nil)
			}
			_ = cat.Register(authz.PermissionMeta{Key: fmt.Sprintf("items.op_%d", n), Group: "items"})
		}(i)

		go func(n int) {
			defer wg.Done()
			actor := identity.Actor{ID: fmt.Sprintf("u_%d", n%6), Type: identity.TypeUser}
			sc := authz.AccountScope(fmt.Sprintf("acc_%d", n%4))
			ctx := authz.WithScope(identity.WithActor(ctxBase, actor), sc)
			_, _ = store.EffectivePermissions(ctx, actor, sc)
			_ = gate.Decide(ctx, "items.read", nil)
			_ = cat.List()
			_ = cat.GroupByCategory()
		}(i)
	}
	wg.Wait()
}
