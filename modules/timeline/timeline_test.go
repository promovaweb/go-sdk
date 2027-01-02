package timeline_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/timeline"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func tenantCtx(t *testing.T, tenantID string, actor *identity.Actor) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("WithTenant(%q): %v", tenantID, err)
	}
	if actor != nil {
		ctx = identity.WithActor(ctx, *actor)
	}
	return ctx
}

func TestServiceFailClosedWithoutTenant(t *testing.T) {
	svc := timeline.NewService(timeline.NewMemoryStore())
	ctx := context.Background()

	if _, err := svc.Append(ctx, timeline.Item{
		SubjectType: "ticket",
		SubjectID:   "t_1",
		Kind:        "note",
		Title:       "Sem tenant",
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Append sem tenant: esperava %v, obteve %v", tenant.ErrMissingTenant, err)
	}

	if _, err := svc.Get(ctx, "tl_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Get sem tenant: esperava %v, obteve %v", tenant.ErrMissingTenant, err)
	}

	if _, err := svc.List(ctx, timeline.ListOptions{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("List sem tenant: esperava %v, obteve %v", tenant.ErrMissingTenant, err)
	}

	if _, err := svc.Pin(ctx, "tl_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Pin sem tenant: esperava %v, obteve %v", tenant.ErrMissingTenant, err)
	}

	if _, err := svc.Unpin(ctx, "tl_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Unpin sem tenant: esperava %v, obteve %v", tenant.ErrMissingTenant, err)
	}

	if _, err := svc.Archive(ctx, "tl_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Archive sem tenant: esperava %v, obteve %v", tenant.ErrMissingTenant, err)
	}

	if err := svc.Delete(ctx, "tl_1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Delete sem tenant: esperava %v, obteve %v", tenant.ErrMissingTenant, err)
	}
}

func TestServiceAppendActorAndValidation(t *testing.T) {
	base := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	seq := 0
	svc := timeline.NewService(
		timeline.NewMemoryStore(),
		timeline.WithClock(func() time.Time { return base }),
		timeline.WithIDGenerator(func() string {
			seq++
			return fmt.Sprintf("tl_%02d", seq)
		}),
	)

	actor := identity.Actor{ID: "usr_42", Type: identity.TypeUser}
	ctx := tenantCtx(t, "acme", &actor)

	meta := map[string]any{"channel": "email", "tags": []string{"vip"}}
	created, err := svc.Append(ctx, timeline.Item{
		SubjectType: "deal",
		SubjectID:   "deal_1",
		Kind:        "note",
		Title:       "Contato inicial",
		Body:        "Cliente solicitou proposta.",
		Metadata:    meta,
	})
	if err != nil {
		t.Fatalf("Append falhou: %v", err)
	}

	if created.ID != "tl_01" {
		t.Fatalf("ID inesperado: %s", created.ID)
	}
	if created.TenantID != "acme" {
		t.Fatalf("TenantID inesperado: %s", created.TenantID)
	}
	if created.ActorID != "usr_42" || created.ActorType != identity.TypeUser {
		t.Fatalf("ator inesperado: %s / %s", created.ActorID, created.ActorType)
	}
	if !created.OccurredAt.Equal(base) || !created.CreatedAt.Equal(base) {
		t.Fatalf("timestamps inesperados: occurred=%v created=%v", created.OccurredAt, created.CreatedAt)
	}

	// Mutação externa não deve afetar o item salvo.
	meta["channel"] = "mutated"
	got, err := svc.Get(ctx, created.ID)
	if err != nil {
		t.Fatalf("Get falhou: %v", err)
	}
	if got.Metadata["channel"] != "email" {
		t.Fatalf("Metadata foi mutado externamente: %v", got.Metadata["channel"])
	}

	// Sem ator no contexto -> anonymous.
	anonCtx := tenantCtx(t, "acme", nil)
	anonItem, err := svc.Append(anonCtx, timeline.Item{
		SubjectType: "deal",
		SubjectID:   "deal_1",
		Kind:        "system",
		Title:       "Evento automático",
	})
	if err != nil {
		t.Fatalf("Append anônimo falhou: %v", err)
	}
	if anonItem.ActorType != identity.TypeAnonymous || anonItem.ActorID != "" {
		t.Fatalf("esperava ator anônimo, obteve %q / %q", anonItem.ActorID, anonItem.ActorType)
	}

	// Validações de campos obrigatórios.
	if _, err := svc.Append(ctx, timeline.Item{SubjectID: "1", Kind: "note", Title: "x"}); !errors.Is(err, timeline.ErrEmptySubject) {
		t.Fatalf("esperava ErrEmptySubject, obteve %v", err)
	}
	if _, err := svc.Append(ctx, timeline.Item{SubjectType: "deal", SubjectID: "1", Title: "x"}); !errors.Is(err, timeline.ErrEmptyKind) {
		t.Fatalf("esperava ErrEmptyKind, obteve %v", err)
	}
	if _, err := svc.Append(ctx, timeline.Item{SubjectType: "deal", SubjectID: "1", Kind: "note"}); !errors.Is(err, timeline.ErrEmptyTitle) {
		t.Fatalf("esperava ErrEmptyTitle, obteve %v", err)
	}
}

func TestServiceOrderingFiltersPinArchiveDelete(t *testing.T) {
	t0 := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	svc := timeline.NewService(timeline.NewMemoryStore(), timeline.WithClock(func() time.Time { return t0 }))
	ctx := tenantCtx(t, "acme", &identity.Actor{ID: "usr_1", Type: identity.TypeUser})

	items := []timeline.Item{
		{ID: "i1", SubjectType: "ticket", SubjectID: "t1", Kind: "note", Title: "Primeiro", OccurredAt: t0.Add(-3 * time.Hour)},
		{ID: "i2", SubjectType: "ticket", SubjectID: "t1", Kind: "call", Title: "Segundo", OccurredAt: t0.Add(-2 * time.Hour)},
		{ID: "i3", SubjectType: "ticket", SubjectID: "t1", Kind: "email", Title: "Terceiro", OccurredAt: t0.Add(-1 * time.Hour)},
		{ID: "i4", SubjectType: "ticket", SubjectID: "t2", Kind: "note", Title: "Outro ticket", OccurredAt: t0},
	}
	for _, it := range items {
		if _, err := svc.Append(ctx, it); err != nil {
			t.Fatalf("Append(%s): %v", it.ID, err)
		}
	}

	// Ordenação cronológica decrescente padrão.
	list, err := svc.List(ctx, timeline.ListOptions{SubjectType: "ticket", SubjectID: "t1"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 3 || list[0].ID != "i3" || list[1].ID != "i2" || list[2].ID != "i1" {
		t.Fatalf("ordem inesperada: %+v", list)
	}

	// Pin + PinnedFirst.
	pinned, err := svc.Pin(ctx, "i1")
	if err != nil || !pinned.Pinned {
		t.Fatalf("Pin(i1) falhou: pinned=%v err=%v", pinned.Pinned, err)
	}
	listPinned, err := svc.List(ctx, timeline.ListOptions{
		SubjectType: "ticket",
		SubjectID:   "t1",
		PinnedFirst: true,
	})
	if err != nil {
		t.Fatalf("List PinnedFirst: %v", err)
	}
	if len(listPinned) != 3 || listPinned[0].ID != "i1" || listPinned[1].ID != "i3" || listPinned[2].ID != "i2" {
		t.Fatalf("ordem com PinnedFirst inesperada: %+v", listPinned)
	}

	// Unpin.
	unpinned, err := svc.Unpin(ctx, "i1")
	if err != nil || unpinned.Pinned {
		t.Fatalf("Unpin(i1) falhou: pinned=%v err=%v", unpinned.Pinned, err)
	}

	// Archive + IncludeArchived.
	archived, err := svc.Archive(ctx, "i2")
	if err != nil || !archived.Archived {
		t.Fatalf("Archive(i2) falhou: archived=%v err=%v", archived.Archived, err)
	}
	withoutArchived, err := svc.List(ctx, timeline.ListOptions{SubjectType: "ticket", SubjectID: "t1"})
	if err != nil {
		t.Fatalf("List sem arquivados: %v", err)
	}
	if len(withoutArchived) != 2 || withoutArchived[0].ID != "i3" || withoutArchived[1].ID != "i1" {
		t.Fatalf("esperava apenas i3 e i1, obteve %+v", withoutArchived)
	}
	withArchived, err := svc.List(ctx, timeline.ListOptions{
		SubjectType:     "ticket",
		SubjectID:       "t1",
		IncludeArchived: true,
	})
	if err != nil || len(withArchived) != 3 {
		t.Fatalf("esperava 3 itens com IncludeArchived=true, obteve %d (err=%v)", len(withArchived), err)
	}

	// Filtro por Kinds.
	onlyNotes, err := svc.List(ctx, timeline.ListOptions{
		SubjectType:     "ticket",
		SubjectID:       "t1",
		Kinds:           []string{"note", "email"},
		IncludeArchived: true,
	})
	if err != nil || len(onlyNotes) != 2 {
		t.Fatalf("filtro Kinds falhou: len=%d err=%v", len(onlyNotes), err)
	}

	// Filtros Before / After e Limit.
	after := t0.Add(-3 * time.Hour)
	before := t0.Add(-30 * time.Minute)
	window, err := svc.List(ctx, timeline.ListOptions{
		SubjectType:     "ticket",
		SubjectID:       "t1",
		IncludeArchived: true,
		After:           &after,
		Before:          &before,
		Limit:           1,
	})
	if err != nil || len(window) != 1 || window[0].ID != "i3" {
		t.Fatalf("filtro Before/After/Limit falhou: %+v (err=%v)", window, err)
	}

	// Delete.
	if err := svc.Delete(ctx, "i3"); err != nil {
		t.Fatalf("Delete(i3): %v", err)
	}
	if _, err := svc.Get(ctx, "i3"); !errors.Is(err, timeline.ErrNotFound) {
		t.Fatalf("esperava ErrNotFound após Delete, obteve %v", err)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := timeline.NewService(timeline.NewMemoryStore())
	ctxA := tenantCtx(t, "tenant-a", &identity.Actor{ID: "u_a", Type: identity.TypeUser})
	ctxB := tenantCtx(t, "tenant-b", &identity.Actor{ID: "u_b", Type: identity.TypeUser})

	itemA, err := svc.Append(ctxA, timeline.Item{
		ID:          "shared_id",
		SubjectType: "case",
		SubjectID:   "c1",
		Kind:        "note",
		Title:       "Nota do Tenant A",
	})
	if err != nil {
		t.Fatalf("Append tenant-a: %v", err)
	}

	if _, err := svc.Get(ctxB, itemA.ID); !errors.Is(err, timeline.ErrNotFound) {
		t.Fatalf("tenant-b não deveria ler item do tenant-a: %v", err)
	}
	if _, err := svc.Pin(ctxB, itemA.ID); !errors.Is(err, timeline.ErrNotFound) {
		t.Fatalf("tenant-b não deveria fixar item do tenant-a: %v", err)
	}
	if err := svc.Delete(ctxB, itemA.ID); !errors.Is(err, timeline.ErrNotFound) {
		t.Fatalf("tenant-b não deveria deletar item do tenant-a: %v", err)
	}

	listB, err := svc.List(ctxB, timeline.ListOptions{})
	if err != nil || len(listB) != 0 {
		t.Fatalf("tenant-b deveria ver lista vazia, obteve %d (err=%v)", len(listB), err)
	}
}

func TestConcurrentAccessRace(t *testing.T) {
	svc := timeline.NewService(timeline.NewMemoryStore())
	ctx := tenantCtx(t, "acme", &identity.Actor{ID: "usr_race", Type: identity.TypeUser})

	const workers = 16
	const perWorker = 20

	var wg sync.WaitGroup
	wg.Add(workers)
	for w := 0; w < workers; w++ {
		go func(workerID int) {
			defer wg.Done()
			for i := 0; i < perWorker; i++ {
				it, err := svc.Append(ctx, timeline.Item{
					SubjectType: "project",
					SubjectID:   "p1",
					Kind:        "event",
					Title:       fmt.Sprintf("Evento %d-%d", workerID, i),
					Metadata:    map[string]any{"worker": workerID, "seq": i},
				})
				if err != nil {
					t.Errorf("Append concorrente falhou: %v", err)
					return
				}
				if i%3 == 0 {
					_, _ = svc.Pin(ctx, it.ID)
				}
				if _, err := svc.List(ctx, timeline.ListOptions{
					SubjectType: "project",
					SubjectID:   "p1",
					PinnedFirst: true,
					Limit:       10,
				}); err != nil {
					t.Errorf("List concorrente falhou: %v", err)
					return
				}
			}
		}(w)
	}
	wg.Wait()

	all, err := svc.List(ctx, timeline.ListOptions{SubjectType: "project", SubjectID: "p1"})
	if err != nil {
		t.Fatalf("List final: %v", err)
	}
	if len(all) != workers*perWorker {
		t.Fatalf("esperava %d itens, obteve %d", workers*perWorker, len(all))
	}
}
