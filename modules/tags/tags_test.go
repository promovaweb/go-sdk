package tags_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/modules/tags"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func tenantCtx(t *testing.T, id string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), id)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q): %v", id, err)
	}
	return ctx
}

func TestSlugify(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"Go SDK", "go-sdk"},
		{"  Gestão & Finanças  ", "gestao-financas"},
		{"Ação Rápida 2027!", "acao-rapida-2027"},
		{"São Paulo / Brasil", "sao-paulo-brasil"},
		{"---múltiplos---hífens---", "multiplos-hifens"},
		{"Über Straße", "uber-strasse"},
		{"   ", ""},
		{"!!!", ""},
	}

	for _, tc := range cases {
		if got := tags.Slugify(tc.in); got != tc.want {
			t.Errorf("Slugify(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFindOrCreateIdempotent(t *testing.T) {
	fixed := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	svc := tags.NewService(
		tags.NewMemoryStore(),
		tags.WithClock(func() time.Time { return fixed }),
	)
	ctx := tenantCtx(t, "acme")

	first, err := svc.FindOrCreate(ctx, "Urgente!", "priority")
	if err != nil {
		t.Fatalf("FindOrCreate first: %v", err)
	}
	if first.ID == "" || first.TenantID != "acme" || first.Slug != "urgente" || first.Type != "priority" {
		t.Fatalf("unexpected tag: %+v", first)
	}
	if !first.CreatedAt.Equal(fixed) {
		t.Fatalf("CreatedAt = %v, want %v", first.CreatedAt, fixed)
	}

	// Same normalized slug + type must return the exact same tag.
	second, err := svc.FindOrCreate(ctx, "  urgente  ", "priority")
	if err != nil {
		t.Fatalf("FindOrCreate second: %v", err)
	}
	if second.ID != first.ID {
		t.Fatalf("expected idempotent ID %q, got %q", first.ID, second.ID)
	}

	// Different type with same slug creates a distinct tag.
	otherType, err := svc.FindOrCreate(ctx, "Urgente", "status")
	if err != nil {
		t.Fatalf("FindOrCreate otherType: %v", err)
	}
	if otherType.ID == first.ID {
		t.Fatalf("expected distinct tag for different type, got same ID %q", otherType.ID)
	}

	// Invalid name must fail.
	if _, err := svc.FindOrCreate(ctx, "   !!!   ", "priority"); !errors.Is(err, tags.ErrInvalidName) {
		t.Fatalf("expected ErrInvalidName, got %v", err)
	}
}

func TestAttachDetachSyncAndReverseLookup(t *testing.T) {
	svc := tags.NewService(tags.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	tGo, err := svc.FindOrCreate(ctx, "Go", "tech")
	if err != nil {
		t.Fatal(err)
	}
	tCloud, err := svc.FindOrCreate(ctx, "Cloud", "tech")
	if err != nil {
		t.Fatal(err)
	}
	tSec, err := svc.FindOrCreate(ctx, "Security", "tech")
	if err != nil {
		t.Fatal(err)
	}

	post1 := tags.Subject{Type: "post", ID: "p1"}
	post2 := tags.Subject{Type: "post", ID: "p2"}
	ticket1 := tags.Subject{Type: "ticket", ID: "t1"}

	if err := svc.Attach(ctx, post1, tGo.ID, tCloud.ID); err != nil {
		t.Fatalf("Attach post1: %v", err)
	}
	if err := svc.Attach(ctx, post2, tGo.ID); err != nil {
		t.Fatalf("Attach post2: %v", err)
	}
	if err := svc.Attach(ctx, ticket1, tGo.ID); err != nil {
		t.Fatalf("Attach ticket1: %v", err)
	}

	// TagsForSubject
	gotPost1, err := svc.TagsForSubject(ctx, post1)
	if err != nil {
		t.Fatalf("TagsForSubject post1: %v", err)
	}
	if len(gotPost1) != 2 {
		t.Fatalf("expected 2 tags on post1, got %d", len(gotPost1))
	}

	// SubjectsWithTag filtered by subjectType
	postsWithGo, err := svc.SubjectsWithTag(ctx, tGo.ID, "post")
	if err != nil {
		t.Fatalf("SubjectsWithTag post: %v", err)
	}
	if !slices.Equal(postsWithGo, []string{"p1", "p2"}) {
		t.Fatalf("SubjectsWithTag(post) = %v, want [p1 p2]", postsWithGo)
	}

	// Detach
	if err := svc.Detach(ctx, post1, tCloud.ID); err != nil {
		t.Fatalf("Detach: %v", err)
	}
	gotPost1, err = svc.TagsForSubject(ctx, post1)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotPost1) != 1 || gotPost1[0].ID != tGo.ID {
		t.Fatalf("after Detach got %+v, want only %q", gotPost1, tGo.ID)
	}

	// Sync replaces existing tags
	if err := svc.Sync(ctx, post1, tSec.ID); err != nil {
		t.Fatalf("Sync: %v", err)
	}
	gotPost1, err = svc.TagsForSubject(ctx, post1)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotPost1) != 1 || gotPost1[0].ID != tSec.ID {
		t.Fatalf("after Sync got %+v, want only %q", gotPost1, tSec.ID)
	}

	// post1 no longer appears under tGo
	postsWithGo, err = svc.SubjectsWithTag(ctx, tGo.ID, "post")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(postsWithGo, []string{"p2"}) {
		t.Fatalf("after Sync SubjectsWithTag(post) = %v, want [p2]", postsWithGo)
	}

	// Delete removes tag and its associations
	if err := svc.Delete(ctx, tSec.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	gotPost1, err = svc.TagsForSubject(ctx, post1)
	if err != nil {
		t.Fatal(err)
	}
	if len(gotPost1) != 0 {
		t.Fatalf("expected 0 tags after Delete, got %+v", gotPost1)
	}

	// Deleting unknown tag returns ErrNotFound
	if err := svc.Delete(ctx, tSec.ID); !errors.Is(err, tags.ErrNotFound) {
		t.Fatalf("expected ErrNotFound on second Delete, got %v", err)
	}

	// List returns remaining tags
	listed, err := svc.List(ctx, "tech")
	if err != nil {
		t.Fatal(err)
	}
	if len(listed) != 2 {
		t.Fatalf("expected 2 remaining tags, got %d", len(listed))
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := tags.NewService(tags.NewMemoryStore())
	ctxA := tenantCtx(t, "tenant-a")
	ctxB := tenantCtx(t, "tenant-b")

	tagA, err := svc.FindOrCreate(ctxA, "VIP", "customer")
	if err != nil {
		t.Fatal(err)
	}
	tagB, err := svc.FindOrCreate(ctxB, "VIP", "customer")
	if err != nil {
		t.Fatal(err)
	}
	if tagA.ID == tagB.ID {
		t.Fatalf("tenants must not share tag IDs: %q", tagA.ID)
	}

	subj := tags.Subject{Type: "customer", ID: "c1"}
	if err := svc.Attach(ctxA, subj, tagA.ID); err != nil {
		t.Fatal(err)
	}

	// Tenant B cannot attach Tenant A's tag.
	if err := svc.Attach(ctxB, subj, tagA.ID); !errors.Is(err, tags.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant Attach, got %v", err)
	}

	// Tenant B cannot delete Tenant A's tag.
	if err := svc.Delete(ctxB, tagA.ID); !errors.Is(err, tags.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-tenant Delete, got %v", err)
	}

	// Tenant B sees no tags on the same Subject ID.
	bTags, err := svc.TagsForSubject(ctxB, subj)
	if err != nil {
		t.Fatal(err)
	}
	if len(bTags) != 0 {
		t.Fatalf("expected 0 tags for tenant-b, got %+v", bTags)
	}

	// Tenant B sees no subjects for Tenant A's tag.
	bSubjs, err := svc.SubjectsWithTag(ctxB, tagA.ID, "customer")
	if err != nil {
		t.Fatal(err)
	}
	if len(bSubjs) != 0 {
		t.Fatalf("expected 0 subjects for tenant-b, got %v", bSubjs)
	}
}

func TestFailClosedWithoutTenant(t *testing.T) {
	svc := tags.NewService(tags.NewMemoryStore())
	ctx := context.Background()
	subj := tags.Subject{Type: "post", ID: "p1"}

	if _, err := svc.FindOrCreate(ctx, "Go", "tech"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("FindOrCreate: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.List(ctx, "tech"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("List: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.Delete(ctx, "tag_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Delete: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.Attach(ctx, subj, "tag_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Attach: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.Detach(ctx, subj, "tag_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Detach: expected ErrMissingTenant, got %v", err)
	}
	if err := svc.Sync(ctx, subj, "tag_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Sync: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.TagsForSubject(ctx, subj); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("TagsForSubject: expected ErrMissingTenant, got %v", err)
	}
	if _, err := svc.SubjectsWithTag(ctx, "tag_1", "post"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("SubjectsWithTag: expected ErrMissingTenant, got %v", err)
	}
}

func TestConcurrencyRace(t *testing.T) {
	svc := tags.NewService(tags.NewMemoryStore())
	ctx := tenantCtx(t, "acme")

	const workers = 16
	var wg sync.WaitGroup
	ids := make([]string, workers)
	errs := make([]error, workers)

	for i := range workers {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			tag, err := svc.FindOrCreate(ctx, "Concorrência", "load")
			if err != nil {
				errs[idx] = err
				return
			}
			ids[idx] = tag.ID

			subj := tags.Subject{Type: "item", ID: fmt.Sprintf("item-%d", idx)}
			if err := svc.Attach(ctx, subj, tag.ID); err != nil {
				errs[idx] = err
				return
			}
			if _, err := svc.TagsForSubject(ctx, subj); err != nil {
				errs[idx] = err
				return
			}
			if _, err := svc.SubjectsWithTag(ctx, tag.ID, "item"); err != nil {
				errs[idx] = err
				return
			}
			if _, err := svc.List(ctx, "load"); err != nil {
				errs[idx] = err
				return
			}
		}(i)
	}
	wg.Wait()

	for i, err := range errs {
		if err != nil {
			t.Fatalf("worker %d failed: %v", i, err)
		}
	}
	for i := 1; i < workers; i++ {
		if ids[i] != ids[0] {
			t.Fatalf("concurrent FindOrCreate diverged: worker %d got %q, worker 0 got %q", i, ids[i], ids[0])
		}
	}
}
