package herdrcore

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// TestSingleHelloOnConcurrentFirstCalls verifies that concurrent first calls
// on a fresh Client send exactly one hello, wait for it to finish, and do not
// block a caller whose context is canceled while waiting.
func TestSingleHelloOnConcurrentFirstCalls(t *testing.T) {
	t.Parallel()

	srv := rpctest.NewMemoryServer(t, rpctest.AllowUnexpected())
	var helloCount atomic.Int32
	helloStarted := make(chan struct{}, 4)
	releaseHello := make(chan struct{})

	srv.Handle("hello", func(_ context.Context, _ json.RawMessage) (any, error) {
		helloCount.Add(1)
		select {
		case helloStarted <- struct{}{}:
		default:
		}
		<-releaseHello
		return map[string]any{
			"generation": 1,
			"version":    "0.1.23",
			"core":       map[string]any{"id": "c1", "name": "test"},
			"framed":     false,
			"methods":    []string{"hello", "server.status", "templates.list"},
			"features":   []string{},
		}, nil
	})
	srv.HandleResult("server.status", map[string]any{
		"core": map[string]any{"id": "c1", "name": "test"}, "version": "0.1.23", "pid": 1, "uptime_ms": 10, "holders": []any{}, "live": 0, "finished": 0,
	})
	srv.HandleResult("templates.list", map[string]any{"templates": []any{}})

	c, err := NewClient(WithDialFunc(func(context.Context) (net.Conn, error) {
		return srv.ClientConn(), nil
	}))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })

	var wg sync.WaitGroup
	errs := make(chan error, 3)

	// Start caller 1 (triggers hello and holds).
	wg.Go(func() {
		_, callErr := c.Server.Status(context.Background())
		errs <- callErr
	})
	<-helloStarted

	// Start caller 2 (waits for the same hello).
	wg.Go(func() {
		_, callErr := c.Templates.List(context.Background())
		errs <- callErr
	})

	// Start caller 3 with a short context; it must unblock without waiting for hello.
	shortCtx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	if _, shortErr := c.Templates.List(shortCtx); !errors.Is(shortErr, context.DeadlineExceeded) {
		t.Fatalf("canceled waiter error = %v, want DeadlineExceeded", shortErr)
	}

	close(releaseHello)
	wg.Wait()
	close(errs)
	for callErr := range errs {
		if callErr != nil {
			t.Fatalf("concurrent first call error = %v", callErr)
		}
	}
	if got := helloCount.Load(); got != 1 {
		t.Fatalf("hello call count = %d, want 1", got)
	}
}
