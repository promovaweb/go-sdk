package webhooks

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMemoryDeduper(t *testing.T) {
	current := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	d := NewMemoryDeduper()
	d.now = func() time.Time { return current }

	ctx := context.Background()

	seen, err := d.Seen(ctx, "evt_1", time.Minute)
	if err != nil || seen {
		t.Fatalf("expected (false, nil) on first seen, got (%v, %v)", seen, err)
	}

	seen, err = d.Seen(ctx, "evt_1", time.Minute)
	if err != nil || !seen {
		t.Fatalf("expected (true, nil) on duplicate, got (%v, %v)", seen, err)
	}

	if d.Len() != 1 {
		t.Fatalf("expected Len() == 1, got %d", d.Len())
	}

	// Advance clock past TTL.
	current = current.Add(2 * time.Minute)
	d.Cleanup()
	if d.Len() != 0 {
		t.Fatalf("expected Len() == 0 after expiration, got %d", d.Len())
	}

	seen, err = d.Seen(ctx, "evt_1", time.Minute)
	if err != nil || seen {
		t.Fatalf("expected (false, nil) after TTL expiry, got (%v, %v)", seen, err)
	}
}

func TestMemoryDeduperConcurrent(t *testing.T) {
	d := NewMemoryDeduper()
	ctx := context.Background()

	const workers = 32
	var firstCount atomic.Int32
	var wg sync.WaitGroup
	wg.Add(workers)

	for range workers {
		go func() {
			defer wg.Done()
			seen, err := d.Seen(ctx, "evt_same", time.Minute)
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if !seen {
				firstCount.Add(1)
			}
		}()
	}
	wg.Wait()

	if got := firstCount.Load(); got != 1 {
		t.Fatalf("expected exactly 1 goroutine to observe first-seen, got %d", got)
	}
}

func TestMemoryDeduperCanceledContext(t *testing.T) {
	d := NewMemoryDeduper()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := d.Seen(ctx, "evt_cancel", time.Minute); err == nil {
		t.Fatal("expected error for canceled context")
	}
}
