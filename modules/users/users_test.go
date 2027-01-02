package users_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/users"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func ctxWithTenant(t *testing.T, id string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), id)
	if err != nil {
		t.Fatalf("WithTenant(%q) failed: %v", id, err)
	}
	return ctx
}

func TestServiceFailClosedWithoutTenant(t *testing.T) {
	svc := users.NewService(users.NewMemoryStore())
	bg := context.Background()

	if _, err := svc.Create(bg, users.User{Email: "a@acme.com"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Create without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Get(bg, "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Get without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.GetByEmail(bg, "a@acme.com"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("GetByEmail without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Update(bg, users.User{ID: "usr_1", Email: "a@acme.com"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Update without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if err := svc.Delete(bg, "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Delete without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Suspend(bg, "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Suspend without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Activate(bg, "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Activate without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.AssignRole(bg, "usr_1", "admin"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("AssignRole without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.RevokeRole(bg, "usr_1", "admin"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("RevokeRole without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.List(bg, users.ListFilter{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("List without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := users.NewService(users.NewMemoryStore())
	ctxA := ctxWithTenant(t, "tenant-a")
	ctxB := ctxWithTenant(t, "tenant-b")

	// Even if caller passes another TenantID in the struct, Service enforces ctx tenant.
	createdA, err := svc.Create(ctxA, users.User{
		TenantID: "tenant-b",
		Email:    "Ana@Acme.COM",
		Name:     "Ana Silva",
		Roles:    []string{"admin"},
	})
	if err != nil {
		t.Fatalf("Create in tenant-a failed: %v", err)
	}
	if createdA.TenantID != "tenant-a" {
		t.Fatalf("TenantID = %q, want %q", createdA.TenantID, "tenant-a")
	}
	if createdA.Email != "ana@acme.com" {
		t.Fatalf("Email = %q, want %q", createdA.Email, "ana@acme.com")
	}

	// Tenant B cannot see, update, suspend, assign role, or delete Tenant A's user.
	if _, err := svc.Get(ctxB, createdA.ID); !errors.Is(err, users.ErrNotFound) {
		t.Fatalf("Get cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.GetByEmail(ctxB, "ana@acme.com"); !errors.Is(err, users.ErrNotFound) {
		t.Fatalf("GetByEmail cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.Update(ctxB, users.User{ID: createdA.ID, Name: "Hacked"}); !errors.Is(err, users.ErrNotFound) {
		t.Fatalf("Update cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.Suspend(ctxB, createdA.ID); !errors.Is(err, users.ErrNotFound) {
		t.Fatalf("Suspend cross-tenant: got %v, want ErrNotFound", err)
	}
	if _, err := svc.AssignRole(ctxB, createdA.ID, "superadmin"); !errors.Is(err, users.ErrNotFound) {
		t.Fatalf("AssignRole cross-tenant: got %v, want ErrNotFound", err)
	}
	if err := svc.Delete(ctxB, createdA.ID); !errors.Is(err, users.ErrNotFound) {
		t.Fatalf("Delete cross-tenant: got %v, want ErrNotFound", err)
	}

	// Same email in Tenant B is allowed because uniqueness is per tenant.
	createdB, err := svc.Create(ctxB, users.User{
		Email: "ANA@ACME.COM",
		Name:  "Ana B",
	})
	if err != nil {
		t.Fatalf("Create same email in tenant-b failed: %v", err)
	}
	if createdB.TenantID != "tenant-b" {
		t.Fatalf("TenantID = %q, want %q", createdB.TenantID, "tenant-b")
	}

	listA, err := svc.List(ctxA, users.ListFilter{})
	if err != nil {
		t.Fatalf("List tenant-a failed: %v", err)
	}
	if len(listA) != 1 || listA[0].ID != createdA.ID {
		t.Fatalf("List tenant-a = %+v, want only %s", listA, createdA.ID)
	}
}

func TestEmailUniquenessAndUpdate(t *testing.T) {
	now := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	svc := users.NewService(
		users.NewMemoryStore(),
		users.WithClock(func() time.Time { return now }),
	)
	ctx := ctxWithTenant(t, "acme")

	u1, err := svc.Create(ctx, users.User{Email: "Alice@Acme.com", Name: "Alice"})
	if err != nil {
		t.Fatalf("Create u1 failed: %v", err)
	}
	if _, err := svc.Create(ctx, users.User{Email: "  alice@acme.com ", Name: "Dup"}); !errors.Is(err, users.ErrDuplicateEmail) {
		t.Fatalf("Create duplicate email: got %v, want ErrDuplicateEmail", err)
	}

	u2, err := svc.Create(ctx, users.User{Email: "bob@acme.com", Name: "Bob"})
	if err != nil {
		t.Fatalf("Create u2 failed: %v", err)
	}

	// Updating u2 to u1's email must fail.
	if _, err := svc.Update(ctx, users.User{ID: u2.ID, Email: "ALICE@ACME.COM"}); !errors.Is(err, users.ErrDuplicateEmail) {
		t.Fatalf("Update to duplicate email: got %v, want ErrDuplicateEmail", err)
	}

	// Updating u1 to a new email releases the old email.
	now = now.Add(time.Minute)
	updated, err := svc.Update(ctx, users.User{
		ID:       u1.ID,
		Email:    "alice.new@acme.com",
		Name:     "Alice Updated",
		Status:   users.StatusActive,
		Roles:    []string{"editor"},
		Metadata: map[string]string{"team": "core"},
	})
	if err != nil {
		t.Fatalf("Update u1 failed: %v", err)
	}
	if !updated.CreatedAt.Equal(u1.CreatedAt) {
		t.Fatalf("CreatedAt changed: got %v, want %v", updated.CreatedAt, u1.CreatedAt)
	}
	if !updated.UpdatedAt.Equal(now) {
		t.Fatalf("UpdatedAt = %v, want %v", updated.UpdatedAt, now)
	}

	// Old email can now be reused by another user.
	if _, err := svc.Create(ctx, users.User{Email: "alice@acme.com", Name: "New Alice"}); err != nil {
		t.Fatalf("Reuse released email failed: %v", err)
	}
}

func TestLifecycleRolesAndToActor(t *testing.T) {
	seq := 0
	svc := users.NewService(
		users.NewMemoryStore(),
		users.WithDefaultStatus(users.StatusInvited),
		users.WithIDGenerator(func() string {
			seq++
			return fmt.Sprintf("usr_%03d", seq)
		}),
	)
	ctx := ctxWithTenant(t, "acme")

	u, err := svc.Create(ctx, users.User{
		Email:    "carol@acme.com",
		Name:     "Carol",
		Roles:    []string{"viewer", "viewer", " "},
		Metadata: map[string]string{"tier": "pro"},
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if u.ID != "usr_001" {
		t.Fatalf("ID = %q, want usr_001", u.ID)
	}
	if u.Status != users.StatusInvited {
		t.Fatalf("Status = %q, want %q", u.Status, users.StatusInvited)
	}
	if !slices.Equal(u.Roles, []string{"viewer"}) {
		t.Fatalf("Roles = %v, want [viewer]", u.Roles)
	}

	u, err = svc.Activate(ctx, u.ID)
	if err != nil || u.Status != users.StatusActive {
		t.Fatalf("Activate: user=%+v err=%v", u, err)
	}

	u, err = svc.Suspend(ctx, u.ID)
	if err != nil || u.Status != users.StatusSuspended {
		t.Fatalf("Suspend: user=%+v err=%v", u, err)
	}

	u, err = svc.AssignRole(ctx, u.ID, "admin")
	if err != nil || !slices.Equal(u.Roles, []string{"viewer", "admin"}) {
		t.Fatalf("AssignRole: roles=%v err=%v", u.Roles, err)
	}

	// Idempotent assign.
	u, err = svc.AssignRole(ctx, u.ID, "admin")
	if err != nil || !slices.Equal(u.Roles, []string{"viewer", "admin"}) {
		t.Fatalf("AssignRole idempotent: roles=%v err=%v", u.Roles, err)
	}

	u, err = svc.RevokeRole(ctx, u.ID, "viewer")
	if err != nil || !slices.Equal(u.Roles, []string{"admin"}) {
		t.Fatalf("RevokeRole: roles=%v err=%v", u.Roles, err)
	}

	if _, err := svc.AssignRole(ctx, u.ID, "   "); !errors.Is(err, users.ErrInvalidRole) {
		t.Fatalf("AssignRole empty: got %v, want ErrInvalidRole", err)
	}

	actor := u.ToActor()
	if actor.ID != u.ID || actor.Type != identity.TypeUser || actor.TenantID != "acme" || actor.Email != "carol@acme.com" {
		t.Fatalf("ToActor mismatch: %+v", actor)
	}
	if !actor.IsAuthenticated() || !actor.HasRole("admin") {
		t.Fatalf("ToActor auth/role check failed: %+v", actor)
	}

	// Defensive cloning: mutating actor must not mutate user.
	actor.Roles[0] = "mutated"
	actor.Metadata["tier"] = "free"
	if u.Roles[0] != "admin" || u.Metadata["tier"] != "pro" {
		t.Fatalf("ToActor did not defensively clone slices/maps")
	}
}

func TestListFiltersAndPagination(t *testing.T) {
	base := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	step := 0
	svc := users.NewService(
		users.NewMemoryStore(),
		users.WithClock(func() time.Time {
			step++
			return base.Add(time.Duration(step) * time.Second)
		}),
	)
	ctx := ctxWithTenant(t, "acme")

	fixtures := []users.User{
		{ID: "u1", Email: "ana@acme.com", Name: "Ana Admin", Status: users.StatusActive, Roles: []string{"admin"}},
		{ID: "u2", Email: "bruno@acme.com", Name: "Bruno Editor", Status: users.StatusActive, Roles: []string{"editor"}},
		{ID: "u3", Email: "carla@acme.com", Name: "Carla Invited", Status: users.StatusInvited, Roles: []string{"editor"}},
		{ID: "u4", Email: "diego@acme.com", Name: "Diego Suspended", Status: users.StatusSuspended, Roles: []string{"viewer"}},
	}
	for _, f := range fixtures {
		if _, err := svc.Create(ctx, f); err != nil {
			t.Fatalf("Create %s failed: %v", f.ID, err)
		}
	}

	byStatus, err := svc.List(ctx, users.ListFilter{Status: users.StatusActive})
	if err != nil || len(byStatus) != 2 {
		t.Fatalf("List StatusActive: len=%d err=%v", len(byStatus), err)
	}

	byRole, err := svc.List(ctx, users.ListFilter{Role: "editor"})
	if err != nil || len(byRole) != 2 {
		t.Fatalf("List Role=editor: len=%d err=%v", len(byRole), err)
	}

	byQuery, err := svc.List(ctx, users.ListFilter{Query: "CARLA"})
	if err != nil || len(byQuery) != 1 || byQuery[0].ID != "u3" {
		t.Fatalf("List Query=CARLA: got %+v err=%v", byQuery, err)
	}

	paged, err := svc.List(ctx, users.ListFilter{Offset: 1, Limit: 2})
	if err != nil || len(paged) != 2 || paged[0].ID != "u2" || paged[1].ID != "u3" {
		t.Fatalf("List Offset=1 Limit=2: got %+v err=%v", paged, err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := users.NewService(users.NewMemoryStore())
	const tenants = 4
	const perTenant = 15

	var wg sync.WaitGroup
	errCh := make(chan error, tenants*perTenant*2)

	for ti := 0; ti < tenants; ti++ {
		tenantID := fmt.Sprintf("tenant-%d", ti)
		ctx := ctxWithTenant(t, tenantID)
		for ui := 0; ui < perTenant; ui++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				u, err := svc.Create(ctx, users.User{
					Email: fmt.Sprintf("user-%d@example.com", idx),
					Name:  fmt.Sprintf("User %d", idx),
				})
				if err != nil {
					errCh <- err
					return
				}
				if _, err := svc.AssignRole(ctx, u.ID, "member"); err != nil {
					errCh <- err
					return
				}
				if _, err := svc.List(ctx, users.ListFilter{Role: "member"}); err != nil {
					errCh <- err
					return
				}
			}(ui)
		}
	}

	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent operation failed: %v", err)
	}
}
