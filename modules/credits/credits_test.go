package credits

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/core/identity"
	"github.com/promovaweb/go-sdk/core/tenant"
)

func testCtx(t *testing.T, tenantID, actorID string) context.Context {
	t.Helper()
	ctx, err := tenant.WithTenant(context.Background(), tenantID)
	if err != nil {
		t.Fatalf("tenant.WithTenant(%q): %v", tenantID, err)
	}
	if actorID != "" {
		ctx = identity.WithActor(ctx, identity.Actor{
			ID:       actorID,
			Type:     identity.TypeUser,
			TenantID: tenantID,
		})
	}
	return ctx
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{now: start.UTC()}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestFailClosedWithoutTenant(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := context.Background()

	if _, err := svc.Grant(ctx, "w1", 100, GrantOptions{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Grant without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Debit(ctx, "w1", 10, DebitOptions{}); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Debit without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Reserve(ctx, "w1", 10, "res-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Reserve without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Commit(ctx, "h1", 5); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Commit without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if err := svc.Release(ctx, "h1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Release without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Balance(ctx, "w1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Balance without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.Statement(ctx, "w1", 10, 0); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("Statement without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
	if _, err := svc.MeteredDebit(ctx, "w1", "llm.tokens", 5, "m-1"); !errors.Is(err, tenant.ErrMissingTenant) {
		t.Fatalf("MeteredDebit without tenant: got %v, want %v", err, tenant.ErrMissingTenant)
	}
}

func TestGrantFIFOAndExpiration(t *testing.T) {
	start := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	clk := newFakeClock(start)
	svc := NewService(NewMemoryStore(), WithClock(clk.Now))
	ctx := testCtx(t, "acme", "usr_billing")

	expSoon := start.Add(2 * time.Hour)
	expLater := start.Add(6 * time.Hour)

	// Grant non-expiring lot first, then later-expiring, then soonest-expiring.
	if _, err := svc.Grant(ctx, "main", 500, GrantOptions{Source: "topup"}); err != nil {
		t.Fatalf("grant permanent: %v", err)
	}
	if _, err := svc.Grant(ctx, "main", 200, GrantOptions{ExpiresAt: &expLater, Source: "promo_b"}); err != nil {
		t.Fatalf("grant later: %v", err)
	}
	gSoon, err := svc.Grant(ctx, "main", 100, GrantOptions{
		ExpiresAt:      &expSoon,
		IdempotencyKey: "grant-soon",
		Source:         "promo_a",
		Metadata:       map[string]string{"campaign": "welcome"},
	})
	if err != nil {
		t.Fatalf("grant soon: %v", err)
	}
	if gSoon.ActorID != "usr_billing" || gSoon.TenantID != "acme" || gSoon.Kind != KindGrant {
		t.Fatalf("unexpected grant entry: %+v", gSoon)
	}

	// Idempotent grant returns the same entry without adding credits again.
	gDup, err := svc.Grant(ctx, "main", 100, GrantOptions{
		ExpiresAt:      &expSoon,
		IdempotencyKey: "grant-soon",
	})
	if err != nil {
		t.Fatalf("duplicate grant: %v", err)
	}
	if gDup.ID != gSoon.ID || gDup.BalanceAfter != 800 {
		t.Fatalf("duplicate grant mismatch: got %+v, want ID=%s BalanceAfter=800", gDup, gSoon.ID)
	}

	// Consume 150 -> must take all 100 from expSoon and 50 from expLater (leaving 150 in expLater, 500 permanent).
	deb, err := svc.Debit(ctx, "main", 150, DebitOptions{Source: "api"})
	if err != nil {
		t.Fatalf("debit 150: %v", err)
	}
	if deb.BalanceAfter != 650 {
		t.Fatalf("balance after debit: got %d, want 650", deb.BalanceAfter)
	}

	// Advance 3 hours: expSoon is already 0 so nothing expires; balance remains 650.
	clk.Advance(3 * time.Hour)
	bal, err := svc.Balance(ctx, "main")
	if err != nil {
		t.Fatalf("balance at +3h: %v", err)
	}
	if bal.Available != 650 || bal.Reserved != 0 || bal.Total != 650 {
		t.Fatalf("balance at +3h: got %+v, want 650/0/650", bal)
	}

	// Advance another 4 hours (total +7h): remaining 150 from expLater expires!
	clk.Advance(4 * time.Hour)
	bal, err = svc.Balance(ctx, "main")
	if err != nil {
		t.Fatalf("balance at +7h: %v", err)
	}
	if bal.Available != 500 || bal.Total != 500 {
		t.Fatalf("balance after expiration: got %+v, want 500/0/500", bal)
	}

	stmt, err := svc.Statement(ctx, "main", 0, 0)
	if err != nil {
		t.Fatalf("statement: %v", err)
	}
	if len(stmt) != 5 {
		t.Fatalf("statement length: got %d, want 5", len(stmt))
	}
	last := stmt[len(stmt)-1]
	if last.Kind != KindExpire || last.Amount != 150 || last.BalanceAfter != 500 {
		t.Fatalf("expected expire entry of 150 with balance 500, got %+v", last)
	}
}

func TestDebitIdempotencyAndInsufficientCredits(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx(t, "acme", "usr_1")

	if _, err := svc.Grant(ctx, "w1", 100, GrantOptions{}); err != nil {
		t.Fatalf("grant: %v", err)
	}

	// Insufficient credits must fail and NOT lock the idempotency key.
	if _, err := svc.Debit(ctx, "w1", 150, DebitOptions{IdempotencyKey: "ord-1"}); !errors.Is(err, ErrInsufficientCredits) {
		t.Fatalf("expected ErrInsufficientCredits, got %v", err)
	}

	// After topping up, retrying with the same idempotency key succeeds.
	if _, err := svc.Grant(ctx, "w1", 100, GrantOptions{}); err != nil {
		t.Fatalf("second grant: %v", err)
	}
	first, err := svc.Debit(ctx, "w1", 150, DebitOptions{IdempotencyKey: "ord-1", Source: "checkout"})
	if err != nil {
		t.Fatalf("debit after topup: %v", err)
	}
	if first.BalanceAfter != 50 {
		t.Fatalf("balance after debit: got %d, want 50", first.BalanceAfter)
	}

	// Replaying with the same idempotency key returns the original entry without double-charging.
	second, err := svc.Debit(ctx, "w1", 150, DebitOptions{IdempotencyKey: "ord-1", Source: "checkout"})
	if err != nil {
		t.Fatalf("idempotent debit replay: %v", err)
	}
	if second.ID != first.ID || second.BalanceAfter != first.BalanceAfter {
		t.Fatalf("idempotent replay mismatch: got %+v, want %+v", second, first)
	}

	bal, err := svc.Balance(ctx, "w1")
	if err != nil {
		t.Fatalf("balance: %v", err)
	}
	if bal.Available != 50 || bal.Total != 50 {
		t.Fatalf("unexpected balance after replay: %+v", bal)
	}
}

func TestReservePartialCommitAndRelease(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx(t, "acme", "agent_1")

	if _, err := svc.Grant(ctx, "w1", 200, GrantOptions{}); err != nil {
		t.Fatalf("grant: %v", err)
	}

	// Reserve 120 with idempotency key.
	hold, err := svc.Reserve(ctx, "w1", 120, "job-1")
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if hold.Status != HoldOpen || hold.Amount != 120 || hold.WalletID != "w1" {
		t.Fatalf("unexpected hold: %+v", hold)
	}

	// Idempotent Reserve returns the same hold.
	holdDup, err := svc.Reserve(ctx, "w1", 120, "job-1")
	if err != nil {
		t.Fatalf("duplicate reserve: %v", err)
	}
	if holdDup.ID != hold.ID {
		t.Fatalf("duplicate reserve ID mismatch: got %s, want %s", holdDup.ID, hold.ID)
	}

	bal, err := svc.Balance(ctx, "w1")
	if err != nil {
		t.Fatalf("balance after reserve: %v", err)
	}
	if bal.Available != 80 || bal.Reserved != 120 || bal.Total != 200 {
		t.Fatalf("balance after reserve: got %+v, want 80/120/200", bal)
	}

	// Attempting to commit more than hold amount fails with ErrInvalidAmount.
	if _, err := svc.Commit(ctx, hold.ID, 121); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("commit > hold: got %v, want %v", err, ErrInvalidAmount)
	}

	// Partial commit of 75 returns 45 back to available (80 + 45 = 125).
	commitEntry, err := svc.Commit(ctx, hold.ID, 75)
	if err != nil {
		t.Fatalf("partial commit: %v", err)
	}
	if commitEntry.Kind != KindCommit || commitEntry.Amount != 75 || commitEntry.BalanceAfter != 125 {
		t.Fatalf("unexpected commit entry: %+v", commitEntry)
	}

	bal, err = svc.Balance(ctx, "w1")
	if err != nil {
		t.Fatalf("balance after commit: %v", err)
	}
	if bal.Available != 125 || bal.Reserved != 0 || bal.Total != 125 {
		t.Fatalf("balance after commit: got %+v, want 125/0/125", bal)
	}

	// Committing or releasing an already committed hold returns ErrHoldClosed.
	if _, err := svc.Commit(ctx, hold.ID, 10); !errors.Is(err, ErrHoldClosed) {
		t.Fatalf("double commit: got %v, want %v", err, ErrHoldClosed)
	}
	if err := svc.Release(ctx, hold.ID); !errors.Is(err, ErrHoldClosed) {
		t.Fatalf("release committed hold: got %v, want %v", err, ErrHoldClosed)
	}

	// Reserve 100 and then Release returns full 100 to available.
	hold2, err := svc.Reserve(ctx, "w1", 100, "job-2")
	if err != nil {
		t.Fatalf("second reserve: %v", err)
	}
	if err := svc.Release(ctx, hold2.ID); err != nil {
		t.Fatalf("release: %v", err)
	}
	if err := svc.Release(ctx, hold2.ID); !errors.Is(err, ErrHoldClosed) {
		t.Fatalf("double release: got %v, want %v", err, ErrHoldClosed)
	}

	bal, err = svc.Balance(ctx, "w1")
	if err != nil {
		t.Fatalf("balance after release: %v", err)
	}
	if bal.Available != 125 || bal.Reserved != 0 || bal.Total != 125 {
		t.Fatalf("balance after release: got %+v, want 125/0/125", bal)
	}

	// Unknown hold returns ErrHoldNotFound.
	if _, err := svc.Commit(ctx, "missing-hold", 10); !errors.Is(err, ErrHoldNotFound) {
		t.Fatalf("unknown hold commit: got %v, want %v", err, ErrHoldNotFound)
	}
	if err := svc.Release(ctx, "missing-hold"); !errors.Is(err, ErrHoldNotFound) {
		t.Fatalf("unknown hold release: got %v, want %v", err, ErrHoldNotFound)
	}
}

func TestMeteredDebit(t *testing.T) {
	rates := NewRateTable()
	rates.SetRate("llm.1k_tokens", 15)
	rates.SetRate("image.gen", 50)

	svc := NewService(NewMemoryStore(), WithRateTable(rates))
	ctx := testCtx(t, "acme", "svc_ai")

	if _, err := svc.Grant(ctx, "ai", 500, GrantOptions{}); err != nil {
		t.Fatalf("grant: %v", err)
	}

	entry, err := svc.MeteredDebit(ctx, "ai", "llm.1k_tokens", 10, "req-1")
	if err != nil {
		t.Fatalf("metered debit: %v", err)
	}
	if entry.Amount != 150 || entry.BalanceAfter != 350 || entry.Meter != "llm.1k_tokens" {
		t.Fatalf("unexpected metered entry: %+v", entry)
	}

	// Idempotent metered debit.
	dup, err := svc.MeteredDebit(ctx, "ai", "llm.1k_tokens", 10, "req-1")
	if err != nil {
		t.Fatalf("duplicate metered debit: %v", err)
	}
	if dup.ID != entry.ID || dup.BalanceAfter != 350 {
		t.Fatalf("duplicate metered debit mismatch: got %+v", dup)
	}

	// Unknown meter returns ErrUnknownMeter.
	if _, err := svc.MeteredDebit(ctx, "ai", "video.render", 1, "req-2"); !errors.Is(err, ErrUnknownMeter) {
		t.Fatalf("unknown meter: got %v, want %v", err, ErrUnknownMeter)
	}

	// Invalid units and overflow return ErrInvalidAmount.
	if _, err := svc.MeteredDebit(ctx, "ai", "image.gen", 0, "req-3"); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("zero units: got %v, want %v", err, ErrInvalidAmount)
	}
	if _, err := svc.MeteredDebit(ctx, "ai", "image.gen", math.MaxInt64/10, "req-4"); !errors.Is(err, ErrInvalidAmount) {
		t.Fatalf("overflow units: got %v, want %v", err, ErrInvalidAmount)
	}

	// Deleting rate makes meter unknown.
	rates.DeleteRate("image.gen")
	if _, err := svc.MeteredDebit(ctx, "ai", "image.gen", 1, "req-5"); !errors.Is(err, ErrUnknownMeter) {
		t.Fatalf("deleted meter: got %v, want %v", err, ErrUnknownMeter)
	}
}

func TestMultiTenantIsolation(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctxA := testCtx(t, "tenant_a", "usr_a")
	ctxB := testCtx(t, "tenant_b", "usr_b")

	if _, err := svc.Grant(ctxA, "shared_name", 1000, GrantOptions{}); err != nil {
		t.Fatalf("grant tenant_a: %v", err)
	}
	holdA, err := svc.Reserve(ctxA, "shared_name", 200, "hold-1")
	if err != nil {
		t.Fatalf("reserve tenant_a: %v", err)
	}

	// Tenant B sees zero balance and empty statement on the same walletID.
	balB, err := svc.Balance(ctxB, "shared_name")
	if err != nil {
		t.Fatalf("balance tenant_b: %v", err)
	}
	if balB.Available != 0 || balB.Reserved != 0 || balB.Total != 0 {
		t.Fatalf("tenant_b saw tenant_a balance: %+v", balB)
	}
	stmtB, err := svc.Statement(ctxB, "shared_name", 10, 0)
	if err != nil {
		t.Fatalf("statement tenant_b: %v", err)
	}
	if len(stmtB) != 0 {
		t.Fatalf("tenant_b saw tenant_a entries: %d", len(stmtB))
	}

	// Tenant B cannot debit tenant A's wallet or commit/release tenant A's hold.
	if _, err := svc.Debit(ctxB, "shared_name", 10, DebitOptions{}); !errors.Is(err, ErrInsufficientCredits) {
		t.Fatalf("tenant_b debit: got %v, want %v", err, ErrInsufficientCredits)
	}
	if _, err := svc.Commit(ctxB, holdA.ID, 50); !errors.Is(err, ErrHoldNotFound) {
		t.Fatalf("tenant_b commit tenant_a hold: got %v, want %v", err, ErrHoldNotFound)
	}
	if err := svc.Release(ctxB, holdA.ID); !errors.Is(err, ErrHoldNotFound) {
		t.Fatalf("tenant_b release tenant_a hold: got %v, want %v", err, ErrHoldNotFound)
	}
}

func TestStatementPaginationAndImmutability(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx(t, "acme", "usr_1")

	meta := map[string]string{"plan": "pro"}
	e1, err := svc.Grant(ctx, "w1", 100, GrantOptions{Metadata: meta})
	if err != nil {
		t.Fatalf("grant 1: %v", err)
	}
	// Mutating caller metadata after Grant must not affect stored entry.
	meta["plan"] = "mutated"

	if _, err := svc.Debit(ctx, "w1", 20, DebitOptions{}); err != nil {
		t.Fatalf("debit 1: %v", err)
	}
	if _, err := svc.Debit(ctx, "w1", 30, DebitOptions{}); err != nil {
		t.Fatalf("debit 2: %v", err)
	}

	page1, err := svc.Statement(ctx, "w1", 2, 0)
	if err != nil {
		t.Fatalf("statement page 1: %v", err)
	}
	if len(page1) != 2 || page1[0].ID != e1.ID || page1[0].Metadata["plan"] != "pro" {
		t.Fatalf("unexpected page 1: %+v", page1)
	}
	// Mutating returned metadata must not affect subsequent reads.
	page1[0].Metadata["plan"] = "hacked"

	page2, err := svc.Statement(ctx, "w1", 2, 2)
	if err != nil {
		t.Fatalf("statement page 2: %v", err)
	}
	if len(page2) != 1 || page2[0].BalanceAfter != 50 {
		t.Fatalf("unexpected page 2: %+v", page2)
	}

	empty, err := svc.Statement(ctx, "w1", 2, 10)
	if err != nil {
		t.Fatalf("statement past end: %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("expected empty slice past end, got %d", len(empty))
	}

	again, err := svc.Statement(ctx, "w1", 1, 0)
	if err != nil {
		t.Fatalf("statement reread: %v", err)
	}
	if again[0].Metadata["plan"] != "pro" {
		t.Fatalf("stored metadata was mutated: %+v", again[0].Metadata)
	}
}

func TestConcurrentDebitsAndHolds(t *testing.T) {
	svc := NewService(NewMemoryStore())
	ctx := testCtx(t, "acme", "worker")

	const initialCredits int64 = 1000
	if _, err := svc.Grant(ctx, "pool", initialCredits, GrantOptions{}); err != nil {
		t.Fatalf("grant: %v", err)
	}

	const workers = 40
	var wg sync.WaitGroup
	var debitedTotal atomic.Int64

	for i := range workers {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			switch id % 3 {
			case 0:
				// Direct debit of 30.
				if _, err := svc.Debit(ctx, "pool", 30, DebitOptions{IdempotencyKey: fmt.Sprintf("deb-%d", id)}); err == nil {
					debitedTotal.Add(30)
				}
			case 1:
				// Reserve 40, commit 25.
				if h, err := svc.Reserve(ctx, "pool", 40, fmt.Sprintf("res-%d", id)); err == nil {
					if _, err := svc.Commit(ctx, h.ID, 25); err == nil {
						debitedTotal.Add(25)
					}
				}
			case 2:
				// Reserve 40, then release.
				if h, err := svc.Reserve(ctx, "pool", 40, fmt.Sprintf("rel-%d", id)); err == nil {
					_ = svc.Release(ctx, h.ID)
				}
			}
			_, _ = svc.Balance(ctx, "pool")
		}(i)
	}
	wg.Wait()

	bal, err := svc.Balance(ctx, "pool")
	if err != nil {
		t.Fatalf("final balance: %v", err)
	}
	wantAvailable := initialCredits - debitedTotal.Load()
	if bal.Reserved != 0 {
		t.Fatalf("expected 0 reserved after all holds closed, got %d", bal.Reserved)
	}
	if bal.Available != wantAvailable || bal.Total != wantAvailable {
		t.Fatalf("accounting mismatch: got %+v, want available=%d (debited=%d)", bal, wantAvailable, debitedTotal.Load())
	}
	if bal.Available < 0 {
		t.Fatalf("overdraft detected: available=%d", bal.Available)
	}
}
