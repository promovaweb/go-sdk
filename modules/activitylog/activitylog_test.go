package activitylog_test

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/modules/activitylog"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func contextWithTenantAndActor(t *testing.T, tenantID string, actor identity.Actor) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q) failed: %v", tenantID, err)
	}
	return identity.WithActor(ctx, actor)
}

func TestLogger_CapturesActorAndTenantAutomatically(t *testing.T) {
	store := activitylog.NewMemoryStore()
	fixedTime := time.Date(2026, 5, 10, 14, 30, 0, 0, time.UTC)
	logger := activitylog.NewLogger(
		store,
		activitylog.WithClock(func() time.Time { return fixedTime }),
		activitylog.WithIDGenerator(func() string { return "act_fixed_1" }),
	)

	actor := identity.Actor{
		ID:       "usr_42",
		Type:     identity.TypeUser,
		TenantID: "acme",
		Name:     "Ana Silva",
	}
	ctx := contextWithTenantAndActor(t, "acme", actor)

	props := map[string]any{
		"amount": 19900,
		"meta":   map[string]any{"gateway": "stripe"},
	}
	oldMap := map[string]any{"status": "open"}
	newMap := map[string]any{"status": "paid"}

	entry, err := logger.Log(ctx).
		InLog("billing").
		PerformedOn("invoice", "inv_1").
		Event("paid").
		WithProperties(props).
		WithProperty("currency", "BRL").
		WithDiff(oldMap, newMap).
		Write("Fatura paga")
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	if entry.ID != "act_fixed_1" {
		t.Fatalf("expected ID act_fixed_1, got %q", entry.ID)
	}
	if entry.TenantID != "acme" {
		t.Fatalf("expected TenantID acme, got %q", entry.TenantID)
	}
	if entry.LogName != "billing" {
		t.Fatalf("expected LogName billing, got %q", entry.LogName)
	}
	if entry.Event != "paid" {
		t.Fatalf("expected Event paid, got %q", entry.Event)
	}
	if entry.Description != "Fatura paga" {
		t.Fatalf("expected Description 'Fatura paga', got %q", entry.Description)
	}
	if entry.SubjectType != "invoice" || entry.SubjectID != "inv_1" {
		t.Fatalf("unexpected subject: %s/%s", entry.SubjectType, entry.SubjectID)
	}
	if entry.CauserID != "usr_42" || entry.CauserType != identity.TypeUser {
		t.Fatalf("unexpected causer: %s (%s)", entry.CauserID, entry.CauserType)
	}
	if !entry.CreatedAt.Equal(fixedTime) {
		t.Fatalf("expected CreatedAt %v, got %v", fixedTime, entry.CreatedAt)
	}
	if entry.Old["status"] != "open" || entry.New["status"] != "paid" {
		t.Fatalf("unexpected diff: old=%v new=%v", entry.Old, entry.New)
	}
	if entry.Properties["currency"] != "BRL" {
		t.Fatalf("expected property currency=BRL, got %v", entry.Properties["currency"])
	}

	// Mutate caller maps and returned entry to verify immutability.
	props["amount"] = 0
	props["meta"].(map[string]any)["gateway"] = "mutated"
	oldMap["status"] = "mutated"
	newMap["status"] = "mutated"
	entry.Properties["currency"] = "USD"

	entries, err := logger.Query(ctx, activitylog.Query{})
	if err != nil {
		t.Fatalf("Query failed: %v", err)
	}
	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	stored := entries[0]
	if stored.Properties["amount"] != 19900 {
		t.Fatalf("stored Properties mutated: %v", stored.Properties)
	}
	if stored.Properties["meta"].(map[string]any)["gateway"] != "stripe" {
		t.Fatalf("stored nested Properties mutated: %v", stored.Properties["meta"])
	}
	if stored.Properties["currency"] != "BRL" {
		t.Fatalf("stored currency mutated: %v", stored.Properties["currency"])
	}
	if stored.Old["status"] != "open" || stored.New["status"] != "paid" {
		t.Fatalf("stored diff mutated: old=%v new=%v", stored.Old, stored.New)
	}
}

func TestLogger_FailClosedWithoutTenant(t *testing.T) {
	store := activitylog.NewMemoryStore()
	logger := activitylog.NewLogger(store)

	ctx := identity.WithActor(context.Background(), identity.Actor{
		ID:   "usr_1",
		Type: identity.TypeUser,
	})

	if _, err := logger.Log(ctx).Write("Tentativa sem tenant"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Write, got %v", err)
	}

	if _, err := logger.Query(ctx, activitylog.Query{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("expected ErrMissingTenant on Query, got %v", err)
	}
}

func TestLogger_AnonymousFallbackAndCausedByOverride(t *testing.T) {
	store := activitylog.NewMemoryStore()
	logger := activitylog.NewLogger(store, activitylog.WithDefaultLogName("audit"))

	ctx := tenant.MustWithTenant(context.Background(), "acme")

	anonEntry, err := logger.Log(ctx).Event("webhook").Write("Evento sem ator")
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if anonEntry.LogName != "audit" {
		t.Fatalf("expected default log name audit, got %q", anonEntry.LogName)
	}
	if anonEntry.CauserType != identity.TypeAnonymous || anonEntry.CauserID != "" {
		t.Fatalf("expected anonymous causer, got id=%q type=%q", anonEntry.CauserID, anonEntry.CauserType)
	}

	overrideEntry, err := logger.Log(ctx).
		CausedBy(identity.Actor{ID: "job_nightly", Type: identity.TypeSystem}).
		Write("Limpeza agendada")
	if err != nil {
		t.Fatalf("Write with CausedBy failed: %v", err)
	}
	if overrideEntry.CauserID != "job_nightly" || overrideEntry.CauserType != identity.TypeSystem {
		t.Fatalf("unexpected override causer: id=%q type=%q", overrideEntry.CauserID, overrideEntry.CauserType)
	}
}

func TestLogger_ValidationErrors(t *testing.T) {
	logger := activitylog.NewLogger(nil)
	ctx := tenant.MustWithTenant(context.Background(), "acme")

	if _, err := logger.Log(ctx).Write("desc"); !errors.Is(err, activitylog.ErrNilStore) {
		t.Fatalf("expected ErrNilStore on Write, got %v", err)
	}
	if _, err := logger.Query(ctx, activitylog.Query{}); !errors.Is(err, activitylog.ErrNilStore) {
		t.Fatalf("expected ErrNilStore on Query, got %v", err)
	}

	validLogger := activitylog.NewLogger(activitylog.NewMemoryStore())
	if _, err := validLogger.Log(ctx).Write(""); !errors.Is(err, activitylog.ErrEmptyDescription) {
		t.Fatalf("expected ErrEmptyDescription, got %v", err)
	}
}

func TestLogger_FiltersAndPagination(t *testing.T) {
	store := activitylog.NewMemoryStore()
	base := time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC)
	now := base
	logger := activitylog.NewLogger(store, activitylog.WithClock(func() time.Time { return now }))

	ctxUser1 := contextWithTenantAndActor(t, "acme", identity.Actor{ID: "usr_1", Type: identity.TypeUser})
	ctxUser2 := contextWithTenantAndActor(t, "acme", identity.Actor{ID: "usr_2", Type: identity.TypeUser})

	_, err := logger.Log(ctxUser1).InLog("billing").PerformedOn("invoice", "inv_1").Event("created").Write("Fatura criada")
	if err != nil {
		t.Fatalf("Write 1 failed: %v", err)
	}

	now = base.Add(10 * time.Minute)
	_, err = logger.Log(ctxUser2).InLog("billing").PerformedOn("invoice", "inv_1").Event("paid").Write("Fatura paga")
	if err != nil {
		t.Fatalf("Write 2 failed: %v", err)
	}

	now = base.Add(20 * time.Minute)
	_, err = logger.Log(ctxUser1).InLog("auth").PerformedOn("session", "ses_9").Event("login").Write("Login realizado")
	if err != nil {
		t.Fatalf("Write 3 failed: %v", err)
	}

	// Filter by LogName.
	billingEntries, err := logger.Query(ctxUser1, activitylog.Query{LogName: "billing"})
	if err != nil || len(billingEntries) != 2 {
		t.Fatalf("expected 2 billing entries, got %d (err=%v)", len(billingEntries), err)
	}

	// Filter by Event + Subject + Causer.
	paidEntries, err := logger.Query(ctxUser1, activitylog.Query{
		Event:       "paid",
		SubjectType: "invoice",
		SubjectID:   "inv_1",
		CauserID:    "usr_2",
	})
	if err != nil || len(paidEntries) != 1 || paidEntries[0].Description != "Fatura paga" {
		t.Fatalf("unexpected paid filter result: %+v (err=%v)", paidEntries, err)
	}

	// Filter by time window [base+5m, base+15m].
	from := base.Add(5 * time.Minute)
	to := base.Add(15 * time.Minute)
	windowEntries, err := logger.Query(ctxUser1, activitylog.Query{From: &from, To: &to})
	if err != nil || len(windowEntries) != 1 || windowEntries[0].Event != "paid" {
		t.Fatalf("unexpected time window result: %+v (err=%v)", windowEntries, err)
	}

	// Pagination: Offset=1, Limit=1.
	paged, err := logger.Query(ctxUser1, activitylog.Query{Offset: 1, Limit: 1})
	if err != nil || len(paged) != 1 || paged[0].Event != "paid" {
		t.Fatalf("unexpected pagination result: %+v (err=%v)", paged, err)
	}

	// Offset beyond length returns empty slice.
	empty, err := logger.Query(ctxUser1, activitylog.Query{Offset: 10})
	if err != nil || len(empty) != 0 {
		t.Fatalf("expected empty slice for large offset, got %+v (err=%v)", empty, err)
	}
}

func TestLogger_TenantIsolation(t *testing.T) {
	store := activitylog.NewMemoryStore()
	logger := activitylog.NewLogger(store)

	ctxAcme := contextWithTenantAndActor(t, "acme", identity.Actor{ID: "usr_a", Type: identity.TypeUser})
	ctxBeta := contextWithTenantAndActor(t, "beta", identity.Actor{ID: "usr_b", Type: identity.TypeUser})

	if _, err := logger.Log(ctxAcme).InLog("billing").Event("paid").Write("Acme invoice"); err != nil {
		t.Fatalf("acme write failed: %v", err)
	}
	if _, err := logger.Log(ctxBeta).InLog("billing").Event("paid").Write("Beta invoice"); err != nil {
		t.Fatalf("beta write failed: %v", err)
	}

	acmeEntries, err := logger.Query(ctxAcme, activitylog.Query{})
	if err != nil {
		t.Fatalf("acme query failed: %v", err)
	}
	if len(acmeEntries) != 1 || acmeEntries[0].TenantID != "acme" || acmeEntries[0].Description != "Acme invoice" {
		t.Fatalf("tenant isolation broken for acme: %+v", acmeEntries)
	}

	betaEntries, err := logger.Query(ctxBeta, activitylog.Query{})
	if err != nil {
		t.Fatalf("beta query failed: %v", err)
	}
	if len(betaEntries) != 1 || betaEntries[0].TenantID != "beta" || betaEntries[0].Description != "Beta invoice" {
		t.Fatalf("tenant isolation broken for beta: %+v", betaEntries)
	}
}

func TestLogger_ConcurrentAppendAndQuery(t *testing.T) {
	store := activitylog.NewMemoryStore()
	logger := activitylog.NewLogger(store)

	const workers = 16
	const perWorker = 25

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			tenantID := fmt.Sprintf("tenant-%d", workerID%4)
			ctx := contextWithTenantAndActor(t, tenantID, identity.Actor{
				ID:   fmt.Sprintf("usr_%d", workerID),
				Type: identity.TypeUser,
			})
			for i := 0; i < perWorker; i++ {
				if _, err := logger.Log(ctx).
					InLog("events").
					Event("tick").
					WithProperty("seq", i).
					Write("Concurrent event"); err != nil {
					t.Errorf("concurrent write failed: %v", err)
					return
				}
				if _, err := logger.Query(ctx, activitylog.Query{LogName: "events"}); err != nil {
					t.Errorf("concurrent query failed: %v", err)
					return
				}
			}
		}(w)
	}
	wg.Wait()

	for idx := 0; idx < 4; idx++ {
		ctx := tenant.MustWithTenant(context.Background(), fmt.Sprintf("tenant-%d", idx))
		entries, err := logger.Query(ctx, activitylog.Query{})
		if err != nil {
			t.Fatalf("final query failed: %v", err)
		}
		want := (workers / 4) * perWorker
		if len(entries) != want {
			t.Fatalf("tenant-%d: expected %d entries, got %d", idx, want, len(entries))
		}
	}
}
