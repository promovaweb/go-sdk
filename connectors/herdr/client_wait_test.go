package herdrcore

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// newWaitProbe creates an in-memory rpctest server and Client for wait-timeout tests.
func newWaitProbe(t *testing.T, opts ...Option) (*rpctest.Server, *Client) {
	t.Helper()
	srv := rpctest.NewMemoryServer(t, rpctest.AllowUnexpected())
	srv.HandleResult("hello", map[string]any{
		"generation": 1,
		"version":    "0.1.23",
		"core":       map[string]any{"id": "c1", "name": "test"},
		"framed":     false,
		"methods":    []string{},
		"features":   []string{},
	})
	allOpts := append([]Option{
		WithDialFunc(func(context.Context) (net.Conn, error) {
			return srv.ClientConn(), nil
		}),
	}, opts...)
	c, err := NewClient(allOpts...)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return srv, c
}

// TestWaitNotCutByDefaultTimeout verifies that terminal.wait, run/send with
// Wait, and interrupt are not cut short by DefaultTimeout when the caller
// context has no deadline, while an explicit caller context deadline still wins.
func TestWaitNotCutByDefaultTimeout(t *testing.T) {
	t.Parallel()

	t.Run("wait_with_explicit_timeout", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			srv, c := newWaitProbe(t, WithTimeout(80*time.Millisecond))
			srv.Handle("terminal.wait", func(_ context.Context, _ json.RawMessage) (any, error) {
				time.Sleep(200 * time.Millisecond)
				return map[string]any{"terminal": "t1", "ended": true, "reason": "exit", "turn": 1, "children": []any{}}, nil
			})
			d := 2 * time.Second
			n := "t1"
			res, err := c.Terminals.Wait(context.Background(), &WaitOptions{Terminal: &n, Timeout: &d})
			if err != nil {
				t.Fatalf("Wait(2s) with 80ms DefaultTimeout error = %v, want nil", err)
			}
			if res.Reason != WaitReasonExit {
				t.Fatalf("Wait() reason = %q, want exit", res.Reason)
			}
		})
	})

	t.Run("wait_with_core_default_timeout", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			srv, c := newWaitProbe(t, WithTimeout(80*time.Millisecond))
			srv.Handle("terminal.wait", func(_ context.Context, _ json.RawMessage) (any, error) {
				time.Sleep(200 * time.Millisecond)
				return map[string]any{"terminal": "t1", "ended": true, "reason": "status", "turn": 1, "children": []any{}}, nil
			})
			n := "t1"
			if _, err := c.Terminals.Wait(context.Background(), &WaitOptions{Terminal: &n}); err != nil {
				t.Fatalf("Wait(core default) with 80ms DefaultTimeout error = %v, want nil", err)
			}
		})
	})

	t.Run("run_and_send_with_wait_and_interrupt", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			srv, c := newWaitProbe(t, WithTimeout(80*time.Millisecond))
			srv.Handle("terminal.run", func(_ context.Context, _ json.RawMessage) (any, error) {
				time.Sleep(160 * time.Millisecond)
				return map[string]any{"address": "t1", "labels": map[string]string{}, "argv": []string{"sh"}, "cwd": "/", "state": "live", "created_ms": 1, "screen": "exact", "cols": 80, "rows": 24}, nil
			})
			srv.Handle("terminal.send", func(_ context.Context, _ json.RawMessage) (any, error) {
				time.Sleep(160 * time.Millisecond)
				return map[string]any{"turn": 1}, nil
			})
			srv.Handle("terminal.interrupt", func(_ context.Context, _ json.RawMessage) (any, error) {
				time.Sleep(160 * time.Millisecond)
				return map[string]any{"key": "esc", "outcome": "stopped"}, nil
			})

			waitTrue := true
			if _, err := c.Terminals.Run(context.Background(), &RunOptions{Argv: []string{"sh"}, Wait: &waitTrue}); err != nil {
				t.Fatalf("Run(wait=true) error = %v, want nil", err)
			}
			if _, err := c.Terminals.Send(context.Background(), "t1", "hi", &SendOptions{Wait: &waitTrue}); err != nil {
				t.Fatalf("Send(wait=true) error = %v, want nil", err)
			}
			if _, err := c.Terminals.Interrupt(context.Background(), "t1", nil); err != nil {
				t.Fatalf("Interrupt() error = %v, want nil", err)
			}
		})
	})

	t.Run("caller_context_deadline_still_wins", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			srv, c := newWaitProbe(t)
			rel := make(chan struct{})
			srv.HoldMethod("terminal.wait", rel)
			srv.HandleResult("terminal.wait", map[string]any{"terminal": "t1", "ended": true, "reason": "exit", "turn": 1, "children": []any{}})
			t.Cleanup(func() { close(rel) })

			ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
			defer cancel()
			d := 5 * time.Second
			n := "t1"
			_, err := c.Terminals.Wait(ctx, &WaitOptions{Terminal: &n, Timeout: &d})
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("Wait with tighter ctx deadline error = %v, want DeadlineExceeded", err)
			}
		})
	})
}
