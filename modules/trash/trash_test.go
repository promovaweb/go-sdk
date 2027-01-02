package trash

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io/fs"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/tenant"
	"github.com/promovaweb/go-sdk/runtime/events"
)

func TestMoveListRestoreAndEvents(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	bus := events.NewBus()
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	sub, err := bus.Subscribe(ctx, "trash.item.*")
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	defer sub.Close()

	var (
		mu       sync.Mutex
		restored []string
		purged   []string
	)
	svc := NewService(
		NewMemoryStore(),
		WithEventBus(bus),
		WithClock(func() time.Time { return now }),
		WithDefaultRetention(15*24*time.Hour),
	)
	svc.RegisterRestorer("deal", func(_ context.Context, item TrashItem) error {
		mu.Lock()
		restored = append(restored, item.EntityID)
		mu.Unlock()
		return nil
	})
	svc.RegisterPurger("deal", func(_ context.Context, item TrashItem) error {
		mu.Lock()
		purged = append(purged, item.EntityID)
		mu.Unlock()
		return nil
	})

	item, err := svc.MoveToTrash(ctx, MoveInput{
		EntityType:  "deal",
		EntityID:    "deal_1",
		DisplayName: "Proposta Enterprise",
		PayloadJSON: json.RawMessage(`{"value":50000}`),
		Metadata:    map[string]string{"stage": "negotiation"},
		DeletedBy:   "user_1",
		Reason:      "duplicado",
	})
	if err != nil {
		t.Fatalf("MoveToTrash: %v", err)
	}
	if item.PurgeAfter.Sub(item.DeletedAt) != 15*24*time.Hour {
		t.Fatalf("expected 15d retention, got %v", item.PurgeAfter.Sub(item.DeletedAt))
	}

	_, err = svc.MoveToTrash(ctx, MoveInput{
		EntityType:  "contact",
		EntityID:    "cnt_1",
		DisplayName: "Maria Silva",
		DeletedBy:   "user_2",
	})
	if err != nil {
		t.Fatalf("MoveToTrash contact: %v", err)
	}

	list, err := svc.List(ctx, ListFilter{EntityType: "deal", Query: "enterprise"})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(list) != 1 || list[0].ID != item.ID {
		t.Fatalf("unexpected list: %+v", list)
	}

	restoredItem, err := svc.Restore(ctx, item.ID, "user_9")
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if !restoredItem.IsRestored() || restoredItem.RestoredBy != "user_9" {
		t.Fatalf("expected restored item, got %+v", restoredItem)
	}
	if _, err := svc.Restore(ctx, item.ID, "user_9"); !errors.Is(err, ErrAlreadyRestored) {
		t.Fatalf("expected ErrAlreadyRestored, got %v", err)
	}

	// Default list excludes restored items.
	active, err := svc.List(ctx, ListFilter{EntityType: "deal"})
	if err != nil {
		t.Fatalf("List active: %v", err)
	}
	if len(active) != 0 {
		t.Fatalf("expected 0 active deals, got %d", len(active))
	}
	all, err := svc.List(ctx, ListFilter{EntityType: "deal", IncludeRestored: true})
	if err != nil || len(all) != 1 {
		t.Fatalf("expected 1 deal with IncludeRestored, got %d (err=%v)", len(all), err)
	}

	if err := svc.Purge(ctx, item.ID); err != nil {
		t.Fatalf("Purge: %v", err)
	}
	if _, err := svc.Get(ctx, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after purge, got %v", err)
	}

	mu.Lock()
	if len(restored) != 1 || restored[0] != "deal_1" {
		t.Fatalf("unexpected restored callbacks: %v", restored)
	}
	if len(purged) != 1 || purged[0] != "deal_1" {
		t.Fatalf("unexpected purged callbacks: %v", purged)
	}
	mu.Unlock()
}

func TestRestoreRollbackWhenHandlerFails(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := NewService(NewMemoryStore())
	boom := errors.New("storage unavailable")
	svc.RegisterRestorer("document", func(_ context.Context, _ TrashItem) error {
		return boom
	})

	item, err := svc.MoveToTrash(ctx, MoveInput{
		EntityType:  "document",
		EntityID:    "doc_1",
		DisplayName: "Contrato.pdf",
	})
	if err != nil {
		t.Fatalf("MoveToTrash: %v", err)
	}

	if _, err := svc.Restore(ctx, item.ID, "admin"); !errors.Is(err, boom) {
		t.Fatalf("expected boom error, got %v", err)
	}
	got, err := svc.Get(ctx, item.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.IsRestored() {
		t.Fatalf("item must NOT be marked restored when handler fails")
	}
}

func TestPurgeExpired(t *testing.T) {
	now := time.Date(2027, 1, 2, 12, 0, 0, 0, time.UTC)
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	var purgedIDs []string
	svc := NewService(
		NewMemoryStore(),
		WithClock(func() time.Time { return now }),
		WithDefaultRetention(24*time.Hour),
	)
	svc.RegisterPurger("media", func(_ context.Context, item TrashItem) error {
		purgedIDs = append(purgedIDs, item.EntityID)
		return nil
	})

	_, err := svc.MoveToTrash(ctx, MoveInput{
		EntityType:  "media",
		EntityID:    "old_1",
		DisplayName: "banner-antigo.png",
		Retention:   time.Hour,
	})
	if err != nil {
		t.Fatalf("MoveToTrash old: %v", err)
	}
	_, err = svc.MoveToTrash(ctx, MoveInput{
		EntityType:  "media",
		EntityID:    "new_1",
		DisplayName: "banner-novo.png",
		Retention:   48 * time.Hour,
	})
	if err != nil {
		t.Fatalf("MoveToTrash new: %v", err)
	}

	now = now.Add(2 * time.Hour)
	count, err := svc.PurgeExpired(ctx)
	if err != nil {
		t.Fatalf("PurgeExpired: %v", err)
	}
	if count != 1 {
		t.Fatalf("expected 1 purged item, got %d", count)
	}
	if len(purgedIDs) != 1 || purgedIDs[0] != "old_1" {
		t.Fatalf("unexpected purgedIDs: %v", purgedIDs)
	}
}

func TestTenantIsolationFailClosed(t *testing.T) {
	svc := NewService(NewMemoryStore())
	if _, err := svc.MoveToTrash(context.Background(), MoveInput{
		EntityType:  "task",
		EntityID:    "t1",
		DisplayName: "Sem tenant",
	}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant, got %v", err)
	}

	ctxA := tenant.MustWithTenant(context.Background(), "tenant-a")
	ctxB := tenant.MustWithTenant(context.Background(), "tenant-b")
	item, err := svc.MoveToTrash(ctxA, MoveInput{
		EntityType:  "task",
		EntityID:    "t1",
		DisplayName: "Tarefa A",
	})
	if err != nil {
		t.Fatalf("MoveToTrash tenant-a: %v", err)
	}
	if _, err := svc.Get(ctxB, item.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected tenant-b Get to fail with ErrNotFound, got %v", err)
	}
}

func TestMigrationsAndSQLStoreRebind(t *testing.T) {
	entries, err := fs.ReadDir(Migrations(), ".")
	if err != nil {
		t.Fatalf("ReadDir migrations: %v", err)
	}
	if len(entries) == 0 || entries[0].Name() != "0001_create_trash_tables.sql" {
		t.Fatalf("unexpected migrations: %+v", entries)
	}
	sqlBytes, err := fs.ReadFile(Migrations(), "0001_create_trash_tables.sql")
	if err != nil {
		t.Fatalf("ReadFile migration: %v", err)
	}
	if !strings.Contains(string(sqlBytes), "CREATE TABLE IF NOT EXISTS trash_items") {
		t.Fatalf("migration missing CREATE TABLE trash_items")
	}

	if _, err := NewSQLStore(nil); !errors.Is(err, ErrNilDB) {
		t.Fatalf("expected ErrNilDB, got %v", err)
	}
	s := &SQLStore{db: &sql.DB{}}
	q := "SELECT id FROM trash_items WHERE tenant_id = ? AND id = ?"
	if got := s.rebind(q); got != q {
		t.Fatalf("default mode should keep ?, got %s", got)
	}
	sPG, err := NewSQLStore(&sql.DB{}, WithPostgresPlaceholders())
	if err != nil {
		t.Fatalf("NewSQLStore postgres: %v", err)
	}
	if got := sPG.rebind(q); got != "SELECT id FROM trash_items WHERE tenant_id = $1 AND id = $2" {
		t.Fatalf("postgres rebind mismatch: %s", got)
	}
}

func TestConcurrency(t *testing.T) {
	ctx := tenant.MustWithTenant(context.Background(), "acme")
	svc := NewService(NewMemoryStore())
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			item, err := svc.MoveToTrash(ctx, MoveInput{
				EntityType:  "note",
				EntityID:    "n",
				DisplayName: "Concurrent note",
			})
			if err != nil {
				t.Errorf("MoveToTrash: %v", err)
				return
			}
			if _, err := svc.List(ctx, ListFilter{EntityType: "note"}); err != nil {
				t.Errorf("List: %v", err)
			}
			if _, err := svc.Restore(ctx, item.ID, "u"); err != nil {
				t.Errorf("Restore: %v", err)
			}
		}()
	}
	wg.Wait()
}
