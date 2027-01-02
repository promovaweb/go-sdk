package accounts_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/modules/accounts"
)

func tenantCtx(id string) context.Context {
	return tenant.MustWithTenant(context.Background(), id)
}

func TestServiceFailClosedWithoutTenant(t *testing.T) {
	svc := accounts.NewService(accounts.NewMemoryStore())
	ctx := context.Background()

	if _, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{Name: "Acme"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("CreateAccount: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.GetAccount(ctx, "acc_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("GetAccount: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ListAccounts(ctx); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListAccounts: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.UpdateAccount(ctx, "acc_1", accounts.UpdateAccountInput{Name: "Acme 2"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpdateAccount: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.DeleteAccount(ctx, "acc_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("DeleteAccount: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.AddMember(ctx, "acc_1", "usr_1", accounts.RoleMember); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("AddMember: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.UpdateMemberRole(ctx, "acc_1", "usr_1", accounts.RoleAdmin); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpdateMemberRole: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.RemoveMember(ctx, "acc_1", "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("RemoveMember: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ListMembers(ctx, "acc_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListMembers: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ListUserAccounts(ctx, "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListUserAccounts: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.Invite(ctx, accounts.InviteInput{AccountID: "acc_1", Email: "a@b.com", Role: accounts.RoleMember}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Invite: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.AcceptInvitation(ctx, "inv_1", "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("AcceptInvitation: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.RevokeInvitation(ctx, "inv_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("RevokeInvitation: expected ErrMissingTenant, got %v", err)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := accounts.NewService(accounts.NewMemoryStore())
	ctxA := tenantCtx("acme")
	ctxB := tenantCtx("globex")

	accA, err := svc.CreateAccount(ctxA, accounts.CreateAccountInput{
		Name:        "Engineering",
		Slug:        "eng",
		OwnerUserID: "usr_1",
		Metadata:    map[string]string{"tier": "core"},
	})
	if err != nil {
		t.Fatalf("CreateAccount A failed: %v", err)
	}

	// Same slug allowed in another tenant.
	accB, err := svc.CreateAccount(ctxB, accounts.CreateAccountInput{
		Name:        "Engineering",
		Slug:        "eng",
		OwnerUserID: "usr_1",
	})
	if err != nil {
		t.Fatalf("CreateAccount B failed: %v", err)
	}

	// Duplicate slug in same tenant rejected.
	if _, err := svc.CreateAccount(ctxA, accounts.CreateAccountInput{Name: "Eng 2", Slug: "eng"}); !errors.Is(err, accounts.ErrAccountExists) {
		t.Fatalf("expected ErrAccountExists for duplicate slug in tenant A, got %v", err)
	}

	// Cross-tenant GetAccount, UpdateAccount, DeleteAccount must fail.
	if _, err := svc.GetAccount(ctxB, accA.ID); !errors.Is(err, accounts.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound across tenants, got %v", err)
	}
	if _, err := svc.UpdateAccount(ctxB, accA.ID, accounts.UpdateAccountInput{Name: "Hacked"}); !errors.Is(err, accounts.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound on cross-tenant UpdateAccount, got %v", err)
	}
	if err := svc.DeleteAccount(ctxB, accA.ID); !errors.Is(err, accounts.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound on cross-tenant DeleteAccount, got %v", err)
	}

	// Cross-tenant ListAccounts returns only own tenant's accounts.
	listA, err := svc.ListAccounts(ctxA)
	if err != nil || len(listA) != 1 || listA[0].ID != accA.ID {
		t.Fatalf("unexpected ListAccounts(A): %+v, err=%v", listA, err)
	}
	listB, err := svc.ListAccounts(ctxB)
	if err != nil || len(listB) != 1 || listB[0].ID != accB.ID {
		t.Fatalf("unexpected ListAccounts(B): %+v, err=%v", listB, err)
	}

	// Cross-tenant ListMembers and AddMember must fail.
	if _, err := svc.ListMembers(ctxB, accA.ID); !errors.Is(err, accounts.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound on cross-tenant ListMembers, got %v", err)
	}
	if _, err := svc.AddMember(ctxB, accA.ID, "usr_2", accounts.RoleMember); !errors.Is(err, accounts.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound on cross-tenant AddMember, got %v", err)
	}

	// Cross-tenant invitation cannot be accepted or revoked.
	inv, err := svc.Invite(ctxA, accounts.InviteInput{
		AccountID: accA.ID,
		Email:     "bob@acme.com",
		Role:      accounts.RoleMember,
		InvitedBy: "usr_1",
	})
	if err != nil {
		t.Fatalf("Invite failed: %v", err)
	}
	if _, err := svc.AcceptInvitation(ctxB, inv.ID, "usr_2"); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound on cross-tenant AcceptInvitation, got %v", err)
	}
	if err := svc.RevokeInvitation(ctxB, inv.ID); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound on cross-tenant RevokeInvitation, got %v", err)
	}
}

func TestUpdateAndDeleteAccount(t *testing.T) {
	svc := accounts.NewService(accounts.NewMemoryStore())
	ctx := tenantCtx("acme")

	acc1, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
		Name:        "Alpha",
		Slug:        "alpha",
		OwnerUserID: "usr_1",
	})
	if err != nil {
		t.Fatalf("CreateAccount 1 failed: %v", err)
	}
	acc2, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
		Name:        "Beta",
		Slug:        "beta",
		OwnerUserID: "usr_1",
	})
	if err != nil {
		t.Fatalf("CreateAccount 2 failed: %v", err)
	}

	// Updating slug to an existing slug in the same tenant must fail.
	if _, err := svc.UpdateAccount(ctx, acc1.ID, accounts.UpdateAccountInput{Slug: "beta"}); !errors.Is(err, accounts.ErrAccountExists) {
		t.Fatalf("expected ErrAccountExists on duplicate slug update, got %v", err)
	}

	// Valid update of name, slug, and metadata.
	updated, err := svc.UpdateAccount(ctx, acc1.ID, accounts.UpdateAccountInput{
		Name:     "Alpha Core",
		Slug:     "alpha-core",
		Metadata: map[string]string{"plan": "enterprise"},
	})
	if err != nil {
		t.Fatalf("UpdateAccount failed: %v", err)
	}
	if updated.Name != "Alpha Core" || updated.Slug != "alpha-core" || updated.Metadata["plan"] != "enterprise" {
		t.Fatalf("unexpected updated account: %+v", updated)
	}

	// Invite and then delete account -> invitation and account must be removed.
	inv, err := svc.Invite(ctx, accounts.InviteInput{
		AccountID: acc2.ID,
		Email:     "guest@acme.com",
		Role:      accounts.RoleViewer,
	})
	if err != nil {
		t.Fatalf("Invite failed: %v", err)
	}
	if err := svc.DeleteAccount(ctx, acc2.ID); err != nil {
		t.Fatalf("DeleteAccount failed: %v", err)
	}
	if _, err := svc.GetAccount(ctx, acc2.ID); !errors.Is(err, accounts.ErrAccountNotFound) {
		t.Fatalf("expected ErrAccountNotFound after delete, got %v", err)
	}
	if _, err := svc.AcceptInvitation(ctx, inv.ID, "usr_guest"); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound after account delete, got %v", err)
	}
}

func TestLastOwnerProtection(t *testing.T) {
	svc := accounts.NewService(accounts.NewMemoryStore())
	ctx := tenantCtx("acme")

	acc, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{
		Name:        "Platform",
		OwnerUserID: "owner_1",
	})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	// Cannot remove last owner.
	if err := svc.RemoveMember(ctx, acc.ID, "owner_1"); !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("expected ErrLastOwner on RemoveMember, got %v", err)
	}

	// Cannot demote last owner.
	if _, err := svc.UpdateMemberRole(ctx, acc.ID, "owner_1", accounts.RoleAdmin); !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("expected ErrLastOwner on UpdateMemberRole, got %v", err)
	}

	// Add a second owner.
	if _, err := svc.AddMember(ctx, acc.ID, "owner_2", accounts.RoleOwner); err != nil {
		t.Fatalf("AddMember owner_2 failed: %v", err)
	}

	// Now demoting owner_1 succeeds.
	updated, err := svc.UpdateMemberRole(ctx, acc.ID, "owner_1", accounts.RoleAdmin)
	if err != nil {
		t.Fatalf("UpdateMemberRole failed: %v", err)
	}
	if updated.Role != accounts.RoleAdmin {
		t.Fatalf("expected RoleAdmin, got %s", updated.Role)
	}

	// Removing owner_1 (now admin) succeeds.
	if err := svc.RemoveMember(ctx, acc.ID, "owner_1"); err != nil {
		t.Fatalf("RemoveMember admin failed: %v", err)
	}

	// owner_2 is now the last owner and cannot be removed.
	if err := svc.RemoveMember(ctx, acc.ID, "owner_2"); !errors.Is(err, accounts.ErrLastOwner) {
		t.Fatalf("expected ErrLastOwner for owner_2, got %v", err)
	}
}

func TestInvitationLifecycle(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	svc := accounts.NewService(
		accounts.NewMemoryStore(),
		accounts.WithClock(func() time.Time { return now }),
		accounts.WithInvitationTTL(24*time.Hour),
	)

	actor := identity.Actor{ID: "usr_owner", Type: identity.TypeUser, TenantID: "acme"}
	ctx := identity.WithActor(tenantCtx("acme"), actor)

	// Owner derived automatically from identity.FromContext(ctx).
	acc, err := svc.CreateAccount(ctx, accounts.CreateAccountInput{Name: "Growth"})
	if err != nil {
		t.Fatalf("CreateAccount failed: %v", err)
	}

	// 1. Valid invitation -> accept succeeds, second accept fails.
	inv1, err := svc.Invite(ctx, accounts.InviteInput{
		AccountID: acc.ID,
		Email:     "Ana@Acme.com",
		Role:      accounts.RoleMember,
	})
	if err != nil {
		t.Fatalf("Invite 1 failed: %v", err)
	}
	if inv1.InvitedBy != "usr_owner" {
		t.Fatalf("expected InvitedBy usr_owner from actor, got %q", inv1.InvitedBy)
	}
	if inv1.Email != "ana@acme.com" {
		t.Fatalf("expected normalized lowercase email, got %q", inv1.Email)
	}

	member, err := svc.AcceptInvitation(ctx, inv1.ID, "usr_ana")
	if err != nil {
		t.Fatalf("AcceptInvitation failed: %v", err)
	}
	if member.UserID != "usr_ana" || member.Role != accounts.RoleMember {
		t.Fatalf("unexpected member: %+v", member)
	}
	if _, err := svc.AcceptInvitation(ctx, inv1.ID, "usr_other"); !errors.Is(err, accounts.ErrInvitationAccepted) {
		t.Fatalf("expected ErrInvitationAccepted, got %v", err)
	}

	// 2. Revoked invitation -> accept fails with ErrInvitationNotFound.
	inv2, err := svc.Invite(ctx, accounts.InviteInput{
		AccountID: acc.ID,
		Email:     "carlos@acme.com",
		Role:      accounts.RoleViewer,
	})
	if err != nil {
		t.Fatalf("Invite 2 failed: %v", err)
	}
	if err := svc.RevokeInvitation(ctx, inv2.ID); err != nil {
		t.Fatalf("RevokeInvitation failed: %v", err)
	}
	if _, err := svc.AcceptInvitation(ctx, inv2.ID, "usr_carlos"); !errors.Is(err, accounts.ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound after revoke, got %v", err)
	}

	// 3. Expired invitation -> accept fails with ErrInvitationExpired.
	inv3, err := svc.Invite(ctx, accounts.InviteInput{
		AccountID: acc.ID,
		Email:     "diana@acme.com",
		Role:      accounts.RoleAdmin,
		TTL:       2 * time.Hour,
	})
	if err != nil {
		t.Fatalf("Invite 3 failed: %v", err)
	}
	now = now.Add(2*time.Hour + time.Second)
	if _, err := svc.AcceptInvitation(ctx, inv3.ID, "usr_diana"); !errors.Is(err, accounts.ErrInvitationExpired) {
		t.Fatalf("expected ErrInvitationExpired, got %v", err)
	}
}

func TestListUserAccounts(t *testing.T) {
	svc := accounts.NewService(accounts.NewMemoryStore())
	ctxA := tenantCtx("acme")
	ctxB := tenantCtx("globex")

	a1, err := svc.CreateAccount(ctxA, accounts.CreateAccountInput{Name: "Alpha", OwnerUserID: "usr_1"})
	if err != nil {
		t.Fatalf("CreateAccount a1: %v", err)
	}
	a2, err := svc.CreateAccount(ctxA, accounts.CreateAccountInput{Name: "Beta", OwnerUserID: "usr_2"})
	if err != nil {
		t.Fatalf("CreateAccount a2: %v", err)
	}
	if _, err := svc.AddMember(ctxA, a2.ID, "usr_1", accounts.RoleViewer); err != nil {
		t.Fatalf("AddMember a2: %v", err)
	}
	if _, err := svc.CreateAccount(ctxB, accounts.CreateAccountInput{Name: "Gamma", OwnerUserID: "usr_1"}); err != nil {
		t.Fatalf("CreateAccount a3: %v", err)
	}

	userAccountsA, err := svc.ListUserAccounts(ctxA, "usr_1")
	if err != nil {
		t.Fatalf("ListUserAccounts(A): %v", err)
	}
	if len(userAccountsA) != 2 {
		t.Fatalf("expected 2 accounts in tenant A, got %d", len(userAccountsA))
	}
	if userAccountsA[0].ID != a1.ID && userAccountsA[1].ID != a1.ID {
		t.Fatalf("expected account %s in result", a1.ID)
	}

	userAccountsB, err := svc.ListUserAccounts(ctxB, "usr_1")
	if err != nil {
		t.Fatalf("ListUserAccounts(B): %v", err)
	}
	if len(userAccountsB) != 1 || userAccountsB[0].Name != "Gamma" {
		t.Fatalf("expected only Gamma in tenant B, got %+v", userAccountsB)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := accounts.NewService(accounts.NewMemoryStore())
	ctxA := tenantCtx("acme")
	ctxB := tenantCtx("globex")

	accA, err := svc.CreateAccount(ctxA, accounts.CreateAccountInput{Name: "Core", OwnerUserID: "owner_a"})
	if err != nil {
		t.Fatalf("CreateAccount A: %v", err)
	}
	accB, err := svc.CreateAccount(ctxB, accounts.CreateAccountInput{Name: "Core", OwnerUserID: "owner_b"})
	if err != nil {
		t.Fatalf("CreateAccount B: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			uid := fmt.Sprintf("usr_a_%d", idx)
			_, _ = svc.AddMember(ctxA, accA.ID, uid, accounts.RoleMember)
			_, _ = svc.ListMembers(ctxA, accA.ID)
			_, _ = svc.ListUserAccounts(ctxA, uid)
			inv, err := svc.Invite(ctxA, accounts.InviteInput{
				AccountID: accA.ID,
				Email:     fmt.Sprintf("user%d@acme.com", idx),
				Role:      accounts.RoleViewer,
			})
			if err == nil {
				_, _ = svc.AcceptInvitation(ctxA, inv.ID, fmt.Sprintf("invited_a_%d", idx))
			}
		}(i)
		go func(idx int) {
			defer wg.Done()
			uid := fmt.Sprintf("usr_b_%d", idx)
			_, _ = svc.AddMember(ctxB, accB.ID, uid, accounts.RoleMember)
			_, _ = svc.ListAccounts(ctxB)
			_, _ = svc.GetAccount(ctxB, accB.ID)
		}(i)
	}
	wg.Wait()

	membersA, err := svc.ListMembers(ctxA, accA.ID)
	if err != nil {
		t.Fatalf("ListMembers A: %v", err)
	}
	if len(membersA) < 21 {
		t.Fatalf("expected at least 21 members in accA, got %d", len(membersA))
	}
}
