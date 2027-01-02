package cache_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/infra/cache"
)

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{now: start}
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

func TestMemoryStoreBasicCRUD(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemoryStore()

	// Missing key.
	if _, err := store.Get(ctx, "missing"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
	has, err := store.Has(ctx, "missing")
	if err != nil || has {
		t.Fatalf("expected Has=false, err=nil; got %v, %v", has, err)
	}

	// Set and Get.
	if err := store.Set(ctx, "greeting", []byte("hello"), 0); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	got, err := store.Get(ctx, "greeting")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if !bytes.Equal(got, []byte("hello")) {
		t.Fatalf("expected %q, got %q", "hello", got)
	}

	// Has.
	has, err = store.Has(ctx, "greeting")
	if err != nil || !has {
		t.Fatalf("expected Has=true, err=nil; got %v, %v", has, err)
	}

	// Delete.
	if err := store.Delete(ctx, "greeting"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if _, err := store.Get(ctx, "greeting"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after Delete, got %v", err)
	}

	// Clear.
	_ = store.Set(ctx, "a", []byte("1"), 0)
	_ = store.Set(ctx, "b", []byte("2"), 0)
	if err := store.Clear(ctx); err != nil {
		t.Fatalf("Clear failed: %v", err)
	}
	if stats := store.Stats(); stats.Entries != 0 {
		t.Fatalf("expected 0 entries after Clear, got %d", stats.Entries)
	}
}

func TestMemoryStoreInvalidKeysAndCanceledContext(t *testing.T) {
	store := cache.NewMemoryStore()
	ctx := context.Background()

	for _, badKey := range []string{"", "   ", "\t\n"} {
		if err := store.Set(ctx, badKey, []byte("x"), 0); !errors.Is(err, cache.ErrInvalidKey) {
			t.Fatalf("Set(%q): expected ErrInvalidKey, got %v", badKey, err)
		}
		if _, err := store.Get(ctx, badKey); !errors.Is(err, cache.ErrInvalidKey) {
			t.Fatalf("Get(%q): expected ErrInvalidKey, got %v", badKey, err)
		}
		if err := store.Delete(ctx, badKey); !errors.Is(err, cache.ErrInvalidKey) {
			t.Fatalf("Delete(%q): expected ErrInvalidKey, got %v", badKey, err)
		}
		if _, err := store.Has(ctx, badKey); !errors.Is(err, cache.ErrInvalidKey) {
			t.Fatalf("Has(%q): expected ErrInvalidKey, got %v", badKey, err)
		}
	}

	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()

	if err := store.Set(canceledCtx, "k", []byte("v"), 0); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
	if _, err := store.Get(canceledCtx, "k"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestMemoryStoreTTLExpirationAndSweep(t *testing.T) {
	ctx := context.Background()
	clk := newFakeClock(time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC))
	store := cache.NewMemoryStore(
		cache.WithClock(clk.Now),
		cache.WithDefaultTTL(10*time.Second),
	)

	if err := store.Set(ctx, "default-ttl", []byte("v1"), 0); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	if err := store.Set(ctx, "custom-ttl", []byte("v2"), 30*time.Second); err != nil {
		t.Fatalf("Set failed: %v", err)
	}

	clk.Advance(9 * time.Second)
	if ok, err := store.Has(ctx, "default-ttl"); err != nil || !ok {
		t.Fatalf("expected default-ttl to still exist before expiry")
	}

	clk.Advance(1 * time.Second)
	if _, err := store.Get(ctx, "default-ttl"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after TTL expiry, got %v", err)
	}
	if ok, err := store.Has(ctx, "custom-ttl"); err != nil || !ok {
		t.Fatalf("expected custom-ttl to still exist")
	}

	clk.Advance(25 * time.Second)
	removed := store.Sweep()
	if removed != 1 {
		t.Fatalf("expected Sweep to remove 1 entry, got %d", removed)
	}
	if stats := store.Stats(); stats.Entries != 0 {
		t.Fatalf("expected 0 entries after Sweep, got %d", stats.Entries)
	}
}

func TestMemoryStoreDefensiveCopy(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemoryStore()

	input := []byte("original")
	if err := store.Set(ctx, "k", input, 0); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	// Mutate input slice after Set.
	input[0] = 'X'

	got, err := store.Get(ctx, "k")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if string(got) != "original" {
		t.Fatalf("Set did not defensively copy bytes: got %q", got)
	}

	// Mutate returned slice after Get.
	got[0] = 'Y'

	gotAgain, err := store.Get(ctx, "k")
	if err != nil {
		t.Fatalf("second Get failed: %v", err)
	}
	if string(gotAgain) != "original" {
		t.Fatalf("Get did not defensively copy bytes: got %q", gotAgain)
	}
}

func TestMemoryStoreMaxEntriesLRUEvictionAndStats(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemoryStore(cache.WithMaxEntries(2))

	_ = store.Set(ctx, "k1", []byte("1"), 0)
	_ = store.Set(ctx, "k2", []byte("2"), 0)

	// Touch k1 so k2 becomes least recently used.
	if _, err := store.Get(ctx, "k1"); err != nil {
		t.Fatalf("Get(k1) failed: %v", err)
	}

	// Adding k3 must evict k2.
	_ = store.Set(ctx, "k3", []byte("3"), 0)

	if _, err := store.Get(ctx, "k2"); !errors.Is(err, cache.ErrNotFound) {
		t.Fatalf("expected k2 to be evicted, got %v", err)
	}
	if _, err := store.Get(ctx, "k1"); err != nil {
		t.Fatalf("expected k1 to remain, got %v", err)
	}
	if _, err := store.Get(ctx, "k3"); err != nil {
		t.Fatalf("expected k3 to remain, got %v", err)
	}

	stats := store.Stats()
	if stats.Hits != 3 || stats.Misses != 1 || stats.Evictions != 1 || stats.Entries != 2 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func TestMemoryStoreConcurrency(t *testing.T) {
	ctx := context.Background()
	store := cache.NewMemoryStore(cache.WithMaxEntries(64))

	var wg sync.WaitGroup
	for g := range 16 {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := range 100 {
				key := fmt.Sprintf("g%d-k%d", id, i%20)
				_ = store.Set(ctx, key, []byte("payload"), time.Minute)
				_, _ = store.Get(ctx, key)
				_, _ = store.Has(ctx, key)
				if i%10 == 0 {
					_ = store.Delete(ctx, key)
				}
			}
		}(g)
	}
	wg.Wait()
}

func TestNamespacedStoreIsolation(t *testing.T) {
	ctx := context.Background()
	base := cache.NewMemoryStore()

	if _, err := cache.NewNamespace(base, ""); !errors.Is(err, cache.ErrInvalidNamespace) {
		t.Fatalf("expected ErrInvalidNamespace for empty namespace, got %v", err)
	}
	if _, err := cache.NewNamespace(base, "acme:prod"); !errors.Is(err, cache.ErrInvalidNamespace) {
		t.Fatalf("expected ErrInvalidNamespace for ':' in namespace, got %v", err)
	}
	if _, err := cache.NewNamespace(base, "acme prod"); !errors.Is(err, cache.ErrInvalidNamespace) {
		t.Fatalf("expected ErrInvalidNamespace for whitespace in namespace, got %v", err)
	}

	nsA, err := cache.NewNamespace(base, "tenant-a")
	if err != nil {
		t.Fatalf("NewNamespace(tenant-a) failed: %v", err)
	}
	nsB, err := cache.NewNamespace(base, "tenant-b")
	if err != nil {
		t.Fatalf("NewNamespace(tenant-b) failed: %v", err)
	}

	if err := nsA.Set(ctx, "profile", []byte("alice"), 0); err != nil {
		t.Fatalf("nsA.Set failed: %v", err)
	}
	if err := nsB.Set(ctx, "profile", []byte("bob"), 0); err != nil {
		t.Fatalf("nsB.Set failed: %v", err)
	}

	gotA, err := nsA.Get(ctx, "profile")
	if err != nil || string(gotA) != "alice" {
		t.Fatalf("nsA.Get: expected alice, got %q, err=%v", gotA, err)
	}
	gotB, err := nsB.Get(ctx, "profile")
	if err != nil || string(gotB) != "bob" {
		t.Fatalf("nsB.Get: expected bob, got %q, err=%v", gotB, err)
	}

	// Verify underlying prefix format.
	raw, err := base.Get(ctx, "tenant-a:profile")
	if err != nil || string(raw) != "alice" {
		t.Fatalf("expected underlying key tenant-a:profile=alice, got %q, err=%v", raw, err)
	}

	if err := nsA.Delete(ctx, "profile"); err != nil {
		t.Fatalf("nsA.Delete failed: %v", err)
	}
	if has, _ := nsA.Has(ctx, "profile"); has {
		t.Fatalf("expected nsA profile to be deleted")
	}
	if has, _ := nsB.Has(ctx, "profile"); !has {
		t.Fatalf("expected nsB profile to remain intact")
	}
}

func TestJSONHelpersAndRemember(t *testing.T) {
	type user struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	ctx := context.Background()
	store := cache.NewMemoryStore()

	// SetJSON / GetJSON.
	want := user{ID: "u1", Name: "Ana"}
	if err := cache.SetJSON(ctx, store, "user:1", want, time.Minute); err != nil {
		t.Fatalf("SetJSON failed: %v", err)
	}
	got, err := cache.GetJSON[user](ctx, store, "user:1")
	if err != nil || got != want {
		t.Fatalf("GetJSON: expected %+v, got %+v, err=%v", want, got, err)
	}

	// Remember: miss -> calls loader -> caches -> hit skips loader.
	calls := 0
	loader := func(context.Context) (user, error) {
		calls++
		return user{ID: "u2", Name: "Bruno"}, nil
	}

	first, err := cache.Remember(ctx, store, "user:2", time.Minute, loader)
	if err != nil || first.Name != "Bruno" || calls != 1 {
		t.Fatalf("first Remember failed: val=%+v, calls=%d, err=%v", first, calls, err)
	}

	second, err := cache.Remember(ctx, store, "user:2", time.Minute, loader)
	if err != nil || second.Name != "Bruno" || calls != 1 {
		t.Fatalf("second Remember should hit cache without calling loader: val=%+v, calls=%d, err=%v", second, calls, err)
	}

	// Remember: loader error must not populate cache.
	boom := errors.New("db unavailable")
	_, err = cache.Remember(ctx, store, "user:3", time.Minute, func(context.Context) (user, error) {
		return user{}, boom
	})
	if !errors.Is(err, boom) {
		t.Fatalf("expected loader error, got %v", err)
	}
	if has, _ := store.Has(ctx, "user:3"); has {
		t.Fatalf("failed loader must not populate cache")
	}
}
