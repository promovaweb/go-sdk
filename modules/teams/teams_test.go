package teams_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/teams"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func tenantCtx(id string) context.Context {
	return tenant.MustWithTenant(context.Background(), id)
}

func TestServiceFailClosedWithoutTenant(t *testing.T) {
	svc := teams.NewService(teams.NewMemoryStore())
	ctx := context.Background()

	if _, err := svc.CreateTeam(ctx, teams.CreateTeamInput{Name: "Eng"}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("CreateTeam: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.GetTeam(ctx, "tm_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("GetTeam: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ListTeams(ctx); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListTeams: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.AddMember(ctx, "tm_1", "usr_1", teams.RoleMember); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("AddMember: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.UpdateMemberRole(ctx, "tm_1", "usr_1", teams.RoleAdmin); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("UpdateMemberRole: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.RemoveMember(ctx, "tm_1", "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("RemoveMember: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ListMembers(ctx, "tm_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListMembers: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.ListUserTeams(ctx, "usr_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("ListUserTeams: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.Invite(ctx, teams.InviteInput{TeamID: "tm_1", Email: "a@b.com", Role: teams.RoleMember}); !errors.Is(err, tenant.ErrMissingTenant) {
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
	svc := teams.NewService(teams.NewMemoryStore())
	ctxA := tenantCtx("acme")
	ctxB := tenantCtx("globex")

	teamA, err := svc.CreateTeam(ctxA, teams.CreateTeamInput{
		Name:        "Engineering",
		Slug:        "eng",
		OwnerUserID: "usr_1",
		Metadata:    map[string]string{"tier": "core"},
	})
	if err != nil {
		t.Fatalf("CreateTeam A failed: %v", err)
	}

	// Same slug allowed in another tenant.
	teamB, err := svc.CreateTeam(ctxB, teams.CreateTeamInput{
		Name:        "Engineering",
		Slug:        "eng",
		OwnerUserID: "usr_1",
	})
	if err != nil {
		t.Fatalf("CreateTeam B failed: %v", err)
	}

	// Duplicate slug in same tenant rejected.
	if _, err := svc.CreateTeam(ctxA, teams.CreateTeamInput{Name: "Eng 2", Slug: "eng"}); !errors.Is(err, teams.ErrTeamExists) {
		t.Fatalf("expected ErrTeamExists for duplicate slug in tenant A, got %v", err)
	}

	// Cross-tenant GetTeam must fail.
	if _, err := svc.GetTeam(ctxB, teamA.ID); !errors.Is(err, teams.ErrTeamNotFound) {
		t.Fatalf("expected ErrTeamNotFound across tenants, got %v", err)
	}

	// Cross-tenant ListTeams returns only own tenant's teams.
	listA, err := svc.ListTeams(ctxA)
	if err != nil || len(listA) != 1 || listA[0].ID != teamA.ID {
		t.Fatalf("unexpected ListTeams(A): %+v, err=%v", listA, err)
	}
	listB, err := svc.ListTeams(ctxB)
	if err != nil || len(listB) != 1 || listB[0].ID != teamB.ID {
		t.Fatalf("unexpected ListTeams(B): %+v, err=%v", listB, err)
	}

	// Cross-tenant ListMembers and AddMember must fail.
	if _, err := svc.ListMembers(ctxB, teamA.ID); !errors.Is(err, teams.ErrTeamNotFound) {
		t.Fatalf("expected ErrTeamNotFound on cross-tenant ListMembers, got %v", err)
	}
	if _, err := svc.AddMember(ctxB, teamA.ID, "usr_2", teams.RoleMember); !errors.Is(err, teams.ErrTeamNotFound) {
		t.Fatalf("expected ErrTeamNotFound on cross-tenant AddMember, got %v", err)
	}

	// Cross-tenant invitation cannot be accepted or revoked.
	inv, err := svc.Invite(ctxA, teams.InviteInput{
		TeamID:    teamA.ID,
		Email:     "bob@acme.com",
		Role:      teams.RoleMember,
		InvitedBy: "usr_1",
	})
	if err != nil {
		t.Fatalf("Invite failed: %v", err)
	}
	if _, err := svc.AcceptInvitation(ctxB, inv.ID, "usr_2"); !errors.Is(err, teams.ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound on cross-tenant AcceptInvitation, got %v", err)
	}
	if err := svc.RevokeInvitation(ctxB, inv.ID); !errors.Is(err, teams.ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound on cross-tenant RevokeInvitation, got %v", err)
	}
}

func TestLastOwnerProtection(t *testing.T) {
	svc := teams.NewService(teams.NewMemoryStore())
	ctx := tenantCtx("acme")

	team, err := svc.CreateTeam(ctx, teams.CreateTeamInput{
		Name:        "Platform",
		OwnerUserID: "owner_1",
	})
	if err != nil {
		t.Fatalf("CreateTeam failed: %v", err)
	}

	// Cannot remove last owner.
	if err := svc.RemoveMember(ctx, team.ID, "owner_1"); !errors.Is(err, teams.ErrLastOwner) {
		t.Fatalf("expected ErrLastOwner on RemoveMember, got %v", err)
	}

	// Cannot demote last owner.
	if _, err := svc.UpdateMemberRole(ctx, team.ID, "owner_1", teams.RoleAdmin); !errors.Is(err, teams.ErrLastOwner) {
		t.Fatalf("expected ErrLastOwner on UpdateMemberRole, got %v", err)
	}

	// Add a second owner.
	if _, err := svc.AddMember(ctx, team.ID, "owner_2", teams.RoleOwner); err != nil {
		t.Fatalf("AddMember owner_2 failed: %v", err)
	}

	// Now demoting owner_1 succeeds.
	updated, err := svc.UpdateMemberRole(ctx, team.ID, "owner_1", teams.RoleAdmin)
	if err != nil {
		t.Fatalf("UpdateMemberRole failed: %v", err)
	}
	if updated.Role != teams.RoleAdmin {
		t.Fatalf("expected RoleAdmin, got %s", updated.Role)
	}

	// Removing owner_1 (now admin) succeeds.
	if err := svc.RemoveMember(ctx, team.ID, "owner_1"); err != nil {
		t.Fatalf("RemoveMember admin failed: %v", err)
	}

	// owner_2 is now the last owner and cannot be removed.
	if err := svc.RemoveMember(ctx, team.ID, "owner_2"); !errors.Is(err, teams.ErrLastOwner) {
		t.Fatalf("expected ErrLastOwner for owner_2, got %v", err)
	}
}

func TestInvitationLifecycle(t *testing.T) {
	now := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	svc := teams.NewService(
		teams.NewMemoryStore(),
		teams.WithClock(func() time.Time { return now }),
		teams.WithInvitationTTL(24*time.Hour),
	)

	actor := identity.Actor{ID: "usr_owner", Type: identity.TypeUser, TenantID: "acme"}
	ctx := identity.WithActor(tenantCtx("acme"), actor)

	// Owner derived automatically from identity.FromContext(ctx).
	team, err := svc.CreateTeam(ctx, teams.CreateTeamInput{Name: "Growth"})
	if err != nil {
		t.Fatalf("CreateTeam failed: %v", err)
	}

	// 1. Valid invitation -> accept succeeds, second accept fails.
	inv1, err := svc.Invite(ctx, teams.InviteInput{
		TeamID: team.ID,
		Email:  "Ana@Acme.com",
		Role:   teams.RoleMember,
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
	if member.UserID != "usr_ana" || member.Role != teams.RoleMember {
		t.Fatalf("unexpected member: %+v", member)
	}
	if _, err := svc.AcceptInvitation(ctx, inv1.ID, "usr_other"); !errors.Is(err, teams.ErrInvitationAccepted) {
		t.Fatalf("expected ErrInvitationAccepted, got %v", err)
	}

	// 2. Revoked invitation -> accept fails with ErrInvitationNotFound.
	inv2, err := svc.Invite(ctx, teams.InviteInput{
		TeamID: team.ID,
		Email:  "carlos@acme.com",
		Role:   teams.RoleViewer,
	})
	if err != nil {
		t.Fatalf("Invite 2 failed: %v", err)
	}
	if err := svc.RevokeInvitation(ctx, inv2.ID); err != nil {
		t.Fatalf("RevokeInvitation failed: %v", err)
	}
	if _, err := svc.AcceptInvitation(ctx, inv2.ID, "usr_carlos"); !errors.Is(err, teams.ErrInvitationNotFound) {
		t.Fatalf("expected ErrInvitationNotFound after revoke, got %v", err)
	}

	// 3. Expired invitation -> accept fails with ErrInvitationExpired.
	inv3, err := svc.Invite(ctx, teams.InviteInput{
		TeamID: team.ID,
		Email:  "diana@acme.com",
		Role:   teams.RoleAdmin,
		TTL:    2 * time.Hour,
	})
	if err != nil {
		t.Fatalf("Invite 3 failed: %v", err)
	}
	now = now.Add(2*time.Hour + time.Second)
	if _, err := svc.AcceptInvitation(ctx, inv3.ID, "usr_diana"); !errors.Is(err, teams.ErrInvitationExpired) {
		t.Fatalf("expected ErrInvitationExpired, got %v", err)
	}
}

func TestListUserTeams(t *testing.T) {
	svc := teams.NewService(teams.NewMemoryStore())
	ctxA := tenantCtx("acme")
	ctxB := tenantCtx("globex")

	t1, err := svc.CreateTeam(ctxA, teams.CreateTeamInput{Name: "Alpha", OwnerUserID: "usr_1"})
	if err != nil {
		t.Fatalf("CreateTeam t1: %v", err)
	}
	t2, err := svc.CreateTeam(ctxA, teams.CreateTeamInput{Name: "Beta", OwnerUserID: "usr_2"})
	if err != nil {
		t.Fatalf("CreateTeam t2: %v", err)
	}
	if _, err := svc.AddMember(ctxA, t2.ID, "usr_1", teams.RoleViewer); err != nil {
		t.Fatalf("AddMember t2: %v", err)
	}
	if _, err := svc.CreateTeam(ctxB, teams.CreateTeamInput{Name: "Gamma", OwnerUserID: "usr_1"}); err != nil {
		t.Fatalf("CreateTeam t3: %v", err)
	}

	userTeamsA, err := svc.ListUserTeams(ctxA, "usr_1")
	if err != nil {
		t.Fatalf("ListUserTeams(A): %v", err)
	}
	if len(userTeamsA) != 2 {
		t.Fatalf("expected 2 teams in tenant A, got %d", len(userTeamsA))
	}
	if userTeamsA[0].ID != t1.ID && userTeamsA[1].ID != t1.ID {
		t.Fatalf("expected team %s in result", t1.ID)
	}

	userTeamsB, err := svc.ListUserTeams(ctxB, "usr_1")
	if err != nil {
		t.Fatalf("ListUserTeams(B): %v", err)
	}
	if len(userTeamsB) != 1 || userTeamsB[0].Name != "Gamma" {
		t.Fatalf("expected only Gamma in tenant B, got %+v", userTeamsB)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := teams.NewService(teams.NewMemoryStore())
	ctxA := tenantCtx("acme")
	ctxB := tenantCtx("globex")

	teamA, err := svc.CreateTeam(ctxA, teams.CreateTeamInput{Name: "Core", OwnerUserID: "owner_a"})
	if err != nil {
		t.Fatalf("CreateTeam A: %v", err)
	}
	teamB, err := svc.CreateTeam(ctxB, teams.CreateTeamInput{Name: "Core", OwnerUserID: "owner_b"})
	if err != nil {
		t.Fatalf("CreateTeam B: %v", err)
	}

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(2)
		go func(idx int) {
			defer wg.Done()
			uid := fmt.Sprintf("usr_a_%d", idx)
			_, _ = svc.AddMember(ctxA, teamA.ID, uid, teams.RoleMember)
			_, _ = svc.ListMembers(ctxA, teamA.ID)
			_, _ = svc.ListUserTeams(ctxA, uid)
			inv, err := svc.Invite(ctxA, teams.InviteInput{
				TeamID: teamA.ID,
				Email:  fmt.Sprintf("user%d@acme.com", idx),
				Role:   teams.RoleViewer,
			})
			if err == nil {
				_, _ = svc.AcceptInvitation(ctxA, inv.ID, fmt.Sprintf("invited_a_%d", idx))
			}
		}(i)
		go func(idx int) {
			defer wg.Done()
			uid := fmt.Sprintf("usr_b_%d", idx)
			_, _ = svc.AddMember(ctxB, teamB.ID, uid, teams.RoleMember)
			_, _ = svc.ListTeams(ctxB)
			_, _ = svc.GetTeam(ctxB, teamB.ID)
		}(i)
	}
	wg.Wait()

	membersA, err := svc.ListMembers(ctxA, teamA.ID)
	if err != nil {
		t.Fatalf("ListMembers A: %v", err)
	}
	if len(membersA) < 21 {
		t.Fatalf("expected at least 21 members in teamA, got %d", len(membersA))
	}
}
