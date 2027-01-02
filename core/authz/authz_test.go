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

	"github.com/promovaweb/go-sdk/core/authz"
	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

type invoice struct {
	ID      string
	OwnerID string
}

type document struct {
	ID      string
	OwnerID string
}

func (d document) ResourceType() string {
	return "document"
}

type invoicePolicy struct{}

func (invoicePolicy) Can(_ context.Context, actor identity.Actor, ability string, resource any) bool {
	inv, ok := resource.(invoice)
	if !ok {
		if ptr, okPtr := resource.(*invoice); okPtr && ptr != nil {
			inv = *ptr
		} else {
			return false
		}
	}
	switch ability {
	case "update", "delete":
		return inv.OwnerID == actor.ID
	case "read":
		return true
	default:
		return false
	}
}

func TestMatchPermission(t *testing.T) {
	tests := []struct {
		name     string
		granted  string
		required string
		want     bool
	}{
		{name: "super admin wildcard", granted: "*", required: "invoices.delete", want: true},
		{name: "exact match", granted: "invoices.read", required: "invoices.read", want: true},
		{name: "dot wildcard matches direct child", granted: "invoices.*", required: "invoices.read", want: true},
		{name: "dot wildcard matches nested child", granted: "invoices.*", required: "invoices.items.create", want: true},
		{name: "colon wildcard matches child", granted: "invoices:*", required: "invoices:write", want: true},
		{name: "dot wildcard rejects bare prefix", granted: "invoices.*", required: "invoices.", want: false},
		{name: "dot wildcard rejects similar prefix", granted: "invoices.*", required: "invoices_extra.read", want: false},
		{name: "different permission", granted: "invoices.read", required: "invoices.create", want: false},
		{name: "empty granted fail-closed", granted: "", required: "invoices.read", want: false},
		{name: "empty required fail-closed", granted: "*", required: "", want: false},
		{name: "whitespace only fail-closed", granted: "   ", required: "   ", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := authz.MatchPermission(tc.granted, tc.required)
			if got != tc.want {
				t.Fatalf("MatchPermission(%q, %q) = %v, want %v", tc.granted, tc.required, got, tc.want)
			}
		})
	}
}

func TestMemoryRoleStore_TenantIsolationAndFailClosed(t *testing.T) {
	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "billing", "invoices.*", "reports.read")
	store.DefineRole("beta", "billing", "invoices.read")

	actor := identity.Actor{
		ID:     "usr_1",
		Type:   identity.TypeUser,
		Roles:  []string{"billing"},
		Scopes: []string{"profile.read", "reports.read"},
	}

	t.Run("fail closed when tenant missing", func(t *testing.T) {
		perms, err := store.PermissionsForActor(context.Background(), actor)
		if !errors.Is(err, tenant.ErrMissingTenant) {
			t.Fatalf("PermissionsForActor err = %v, want %v", err, tenant.ErrMissingTenant)
		}
		if len(perms) != 0 {
			t.Fatalf("expected empty permissions, got %v", perms)
		}

		ok, err := store.HasPermission(context.Background(), actor, "invoices.read")
		if !errors.Is(err, tenant.ErrMissingTenant) || ok {
			t.Fatalf("HasPermission = (%v, %v), want (false, %v)", ok, err, tenant.ErrMissingTenant)
		}
	})

	t.Run("combines scopes and tenant roles without duplicates", func(t *testing.T) {
		ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
		perms, err := store.PermissionsForActor(ctxAcme, actor)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		want := []string{"profile.read", "reports.read", "invoices.*"}
		if !slices.Equal(perms, want) {
			t.Fatalf("PermissionsForActor = %v, want %v", perms, want)
		}

		allowed, err := store.HasPermission(ctxAcme, actor, "invoices.create")
		if err != nil || !allowed {
			t.Fatalf("HasPermission(acme, invoices.create) = (%v, %v), want (true, nil)", allowed, err)
		}
	})

	t.Run("tenant isolation separates same role name", func(t *testing.T) {
		ctxBeta := tenant.MustWithTenant(context.Background(), "beta")
		allowedCreate, err := store.HasPermission(ctxBeta, actor, "invoices.create")
		if err != nil || allowedCreate {
			t.Fatalf("HasPermission(beta, invoices.create) = (%v, %v), want (false, nil)", allowedCreate, err)
		}
		allowedRead, err := store.HasPermission(ctxBeta, actor, "invoices.read")
		if err != nil || !allowedRead {
			t.Fatalf("HasPermission(beta, invoices.read) = (%v, %v), want (true, nil)", allowedRead, err)
		}
	})

	t.Run("cross-tenant actor is fail-closed", func(t *testing.T) {
		crossActor := actor
		crossActor.TenantID = "acme"
		ctxBeta := tenant.MustWithTenant(context.Background(), "beta")

		allowed, err := store.HasPermission(ctxBeta, crossActor, "invoices.read")
		if err != nil || allowed {
			t.Fatalf("cross-tenant HasPermission = (%v, %v), want (false, nil)", allowed, err)
		}
	})

	t.Run("anonymous actor gets no permissions", func(t *testing.T) {
		ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
		allowed, err := store.HasPermission(ctxAcme, identity.Anonymous(), "invoices.read")
		if err != nil || allowed {
			t.Fatalf("anonymous HasPermission = (%v, %v), want (false, nil)", allowed, err)
		}
	})
}

func TestGate_BeforeAfterDefinePolicyAndRoleStore(t *testing.T) {
	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "viewer", "reports.*")

	gate := authz.NewGate(authz.WithRoleStore(store))

	// Super-admin bypass via Before hook.
	gate.Before(func(_ context.Context, actor identity.Actor, _ string, _ any) (bool, bool) {
		if actor.HasRole("superadmin") {
			return true, true
		}
		return false, false
	})

	// Explicit ability definition.
	gate.Define("publish", func(_ context.Context, actor identity.Actor, _ any) bool {
		return actor.HasRole("editor")
	})

	// Struct-based Policy and Resource-based PolicyFunc.
	gate.RegisterPolicy("invoice", invoicePolicy{})
	gate.RegisterPolicy("document", authz.PolicyFunc(func(_ context.Context, actor identity.Actor, ability string, resource any) bool {
		doc, ok := resource.(document)
		return ok && ability == "edit" && doc.OwnerID == actor.ID
	}))

	ctxTenant := tenant.MustWithTenant(context.Background(), "acme")

	t.Run("unauthenticated fails with ErrUnauthenticated", func(t *testing.T) {
		err := gate.Authorize(ctxTenant, "publish", nil)
		if !errors.Is(err, authz.ErrUnauthenticated) {
			t.Fatalf("Authorize err = %v, want %v", err, authz.ErrUnauthenticated)
		}
		if gate.Allows(ctxTenant, "publish", nil) || !gate.Denies(ctxTenant, "publish", nil) {
			t.Fatalf("expected Allows=false and Denies=true for unauthenticated caller")
		}
	})

	t.Run("before hook grants superadmin bypass", func(t *testing.T) {
		ctx := identity.WithActor(ctxTenant, identity.Actor{
			ID:    "root",
			Type:  identity.TypeUser,
			Roles: []string{"superadmin"},
		})
		if err := gate.Authorize(ctx, "anything.destructive", nil); err != nil {
			t.Fatalf("expected superadmin bypass, got err=%v", err)
		}
	})

	t.Run("define ability evaluates actor", func(t *testing.T) {
		ctxEditor := identity.WithActor(ctxTenant, identity.Actor{
			ID:    "u_ed",
			Type:  identity.TypeUser,
			Roles: []string{"editor"},
		})
		ctxGuest := identity.WithActor(ctxTenant, identity.Actor{
			ID:    "u_guest",
			Type:  identity.TypeUser,
			Roles: []string{"guest"},
		})

		if !gate.Allows(ctxEditor, "publish", nil) {
			t.Fatal("expected editor to be allowed to publish")
		}
		if err := gate.Authorize(ctxGuest, "publish", nil); !errors.Is(err, authz.ErrForbidden) {
			t.Fatalf("expected ErrForbidden for guest, got %v", err)
		}
	})

	t.Run("policy by struct type and Resource interface", func(t *testing.T) {
		ctxOwner := identity.WithActor(ctxTenant, identity.Actor{
			ID:   "u_42",
			Type: identity.TypeUser,
		})
		ctxOther := identity.WithActor(ctxTenant, identity.Actor{
			ID:   "u_99",
			Type: identity.TypeUser,
		})

		inv := &invoice{ID: "inv_1", OwnerID: "u_42"}
		if !gate.Allows(ctxOwner, "update", inv) {
			t.Fatal("expected owner to update invoice")
		}
		if gate.Allows(ctxOther, "update", inv) {
			t.Fatal("expected non-owner to be denied updating invoice")
		}

		doc := document{ID: "doc_1", OwnerID: "u_42"}
		if !gate.Allows(ctxOwner, "edit", doc) {
			t.Fatal("expected owner to edit document")
		}
		if !gate.Denies(ctxOther, "edit", doc) {
			t.Fatal("expected non-owner to be denied editing document")
		}
	})

	t.Run("fallback to RoleStore", func(t *testing.T) {
		ctxViewer := identity.WithActor(ctxTenant, identity.Actor{
			ID:    "u_view",
			Type:  identity.TypeUser,
			Roles: []string{"viewer"},
		})
		if !gate.Allows(ctxViewer, "reports.export", nil) {
			t.Fatal("expected RoleStore fallback to allow reports.export via reports.*")
		}
		if gate.Allows(ctxViewer, "invoices.delete", nil) {
			t.Fatal("expected RoleStore fallback to deny invoices.delete")
		}
	})

	t.Run("after hook audits and can override decision", func(t *testing.T) {
		auditGate := authz.NewGate()
		auditGate.Define("export", func(_ context.Context, _ identity.Actor, _ any) bool {
			return true
		})

		var audited bool
		auditGate.After(func(_ context.Context, actor identity.Actor, ability string, _ any, allowed bool) bool {
			audited = true
			if actor.ID == "blocked" && ability == "export" {
				return false
			}
			return allowed
		})

		ctxBlocked := identity.WithActor(context.Background(), identity.Actor{
			ID:   "blocked",
			Type: identity.TypeUser,
		})
		if err := auditGate.Authorize(ctxBlocked, "export", nil); !errors.Is(err, authz.ErrForbidden) {
			t.Fatalf("expected After hook to deny blocked actor, got %v", err)
		}
		if !audited {
			t.Fatal("expected After hook to be invoked")
		}
	})
}

func TestHTTPMiddlewares(t *testing.T) {
	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "billing", "invoices.*")

	gate := authz.NewGate(authz.WithRoleStore(store))
	gate.Define("deploy", func(_ context.Context, actor identity.Actor, _ any) bool {
		return actor.HasRole("devops")
	})

	okHandler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("RequireAbility 401 403 200", func(t *testing.T) {
		h := authz.RequireAbility(gate, "deploy")(okHandler)

		// 401 anonymous
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/deploy", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("anonymous status = %d, want 401", rec.Code)
		}

		// 403 authenticated without ability
		req403 := httptest.NewRequest(http.MethodPost, "/deploy", nil)
		req403 = req403.WithContext(identity.WithActor(req403.Context(), identity.Actor{
			ID:    "u1",
			Type:  identity.TypeUser,
			Roles: []string{"viewer"},
		}))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req403)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("denied status = %d, want 403", rec.Code)
		}

		// 200 authenticated with ability
		req200 := httptest.NewRequest(http.MethodPost, "/deploy", nil)
		req200 = req200.WithContext(identity.WithActor(req200.Context(), identity.Actor{
			ID:    "u2",
			Type:  identity.TypeUser,
			Roles: []string{"devops"},
		}))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req200)
		if rec.Code != http.StatusOK {
			t.Fatalf("allowed status = %d, want 200", rec.Code)
		}
	})

	t.Run("RequirePermission 401 403 200", func(t *testing.T) {
		h := authz.RequirePermission(store, "invoices.create")(okHandler)

		// 401 anonymous
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/invoices", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("anonymous status = %d, want 401", rec.Code)
		}

		// 403 missing tenant (fail-closed)
		reqNoTenant := httptest.NewRequest(http.MethodPost, "/invoices", nil)
		reqNoTenant = reqNoTenant.WithContext(identity.WithActor(reqNoTenant.Context(), identity.Actor{
			ID:    "u1",
			Type:  identity.TypeUser,
			Roles: []string{"billing"},
		}))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, reqNoTenant)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("missing tenant status = %d, want 403", rec.Code)
		}

		// 403 wrong permission
		ctxAcme := tenant.MustWithTenant(context.Background(), "acme")
		req403 := httptest.NewRequest(http.MethodPost, "/invoices", nil)
		req403 = req403.WithContext(identity.WithActor(ctxAcme, identity.Actor{
			ID:    "u2",
			Type:  identity.TypeUser,
			Roles: []string{"guest"},
		}))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req403)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("denied status = %d, want 403", rec.Code)
		}

		// 200 allowed via wildcard role
		req200 := httptest.NewRequest(http.MethodPost, "/invoices", nil)
		req200 = req200.WithContext(identity.WithActor(ctxAcme, identity.Actor{
			ID:    "u3",
			Type:  identity.TypeUser,
			Roles: []string{"billing"},
		}))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req200)
		if rec.Code != http.StatusOK {
			t.Fatalf("allowed status = %d, want 200", rec.Code)
		}
	})

	t.Run("RequireRole 401 403 200", func(t *testing.T) {
		roles := []string{"admin", "owner"}
		h := authz.RequireRole(roles...)(okHandler)
		// Mutate original slice to ensure defensive copy.
		roles[0] = "guest"

		// 401 anonymous
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/admin", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("anonymous status = %d, want 401", rec.Code)
		}

		// 403 non-matching role
		req403 := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req403 = req403.WithContext(identity.WithActor(req403.Context(), identity.Actor{
			ID:    "u1",
			Type:  identity.TypeUser,
			Roles: []string{"guest"},
		}))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req403)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("denied status = %d, want 403", rec.Code)
		}

		// 200 matching role
		req200 := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req200 = req200.WithContext(identity.WithActor(req200.Context(), identity.Actor{
			ID:    "u2",
			Type:  identity.TypeUser,
			Roles: []string{"admin"},
		}))
		rec = httptest.NewRecorder()
		h.ServeHTTP(rec, req200)
		if rec.Code != http.StatusOK {
			t.Fatalf("allowed status = %d, want 200", rec.Code)
		}
	})
}

func TestConcurrency_Race(t *testing.T) {
	store := authz.NewMemoryRoleStore()
	store.DefineRole("acme", "member", "items.read")

	gate := authz.NewGate(authz.WithRoleStore(store))
	gate.Define("ping", func(_ context.Context, _ identity.Actor, _ any) bool {
		return true
	})

	ctx := tenant.MustWithTenant(context.Background(), "acme")
	ctx = identity.WithActor(ctx, identity.Actor{
		ID:    "u_conc",
		Type:  identity.TypeUser,
		Roles: []string{"member"},
	})

	var wg sync.WaitGroup
	for i := range 24 {
		wg.Add(2)

		go func(n int) {
			defer wg.Done()
			roleName := fmt.Sprintf("role_%d", n%4)
			store.DefineRole("acme", roleName, "items.*", fmt.Sprintf("custom.%d", n))
			gate.Define(fmt.Sprintf("ab_%d", n%4), func(_ context.Context, _ identity.Actor, _ any) bool {
				return true
			})
			gate.RegisterPolicy(fmt.Sprintf("res_%d", n%4), authz.PolicyFunc(func(_ context.Context, _ identity.Actor, _ string, _ any) bool {
				return true
			}))
		}(i)

		go func(n int) {
			defer wg.Done()
			actor, _ := identity.FromContext(ctx)
			_, _ = store.PermissionsForActor(ctx, actor)
			_, _ = store.HasPermission(ctx, actor, "items.read")
			_ = gate.Allows(ctx, "ping", nil)
			_ = gate.Allows(ctx, "items.read", nil)
			_ = gate.Allows(ctx, fmt.Sprintf("ab_%d", n%4), nil)
		}(i)
	}
	wg.Wait()
}
