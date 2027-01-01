package herdrcore

import (
	"context"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// newOutcomeProbe creates an in-memory rpctest server and Client for write
// outcome and response validation tests.
func newOutcomeProbe(t *testing.T, opts ...Option) (*rpctest.Server, *Client) {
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

// TestUselessResponsesAndOversizedMessages verifies that unreadable, null,
// empty, or oversized responses to mutating calls return UnknownOutcomeError
// preserving the cause; reads return ErrInvalidResponse; oversized outgoing
// requests rejected before send are NOT UnknownOutcomeError.
func TestUselessResponsesAndOversizedMessages(t *testing.T) {
	t.Parallel()

	t.Run("mutating_unreadable_null_empty", func(t *testing.T) {
		t.Parallel()
		srv, c := newOutcomeProbe(t)

		srv.HandleResult("terminal.run", "texto")
		if _, err := c.Terminals.Run(context.Background(), &RunOptions{Argv: []string{"x"}}); !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("Run unreadable error = %v, want ErrUnknownOutcome + ErrInvalidResponse", err)
		}

		srv.HandleResult("terminal.run", nil)
		if _, err := c.Terminals.Run(context.Background(), &RunOptions{Argv: []string{"x"}}); !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("Run null error = %v, want ErrUnknownOutcome + ErrInvalidResponse", err)
		}

		srv.HandleResult("terminal.run", map[string]any{})
		if _, err := c.Terminals.Run(context.Background(), &RunOptions{Argv: []string{"x"}}); !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("Run empty {} error = %v, want ErrUnknownOutcome + ErrInvalidResponse", err)
		}
	})

	t.Run("read_unreadable_null_empty", func(t *testing.T) {
		t.Parallel()
		srv, c := newOutcomeProbe(t)

		srv.HandleResult("terminal.get", nil)
		if _, err := c.Terminals.Get(context.Background(), "t1", nil); !errors.Is(err, ErrInvalidResponse) || errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("Get null error = %v, want ErrInvalidResponse (not ErrUnknownOutcome)", err)
		}

		srv.HandleResult("terminal.get", map[string]any{})
		if _, err := c.Terminals.Get(context.Background(), "t1", nil); !errors.Is(err, ErrInvalidResponse) || errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("Get empty {} error = %v, want ErrInvalidResponse (not ErrUnknownOutcome)", err)
		}
	})

	t.Run("mutating_oversized_response_is_unknown_outcome", func(t *testing.T) {
		t.Parallel()
		srv, c := newOutcomeProbe(t, WithMaxMessageBytes(4096))
		srv.HandleResult("terminal.run", map[string]any{"address": strings.Repeat("a", 9000)})
		_, err := c.Terminals.Run(context.Background(), &RunOptions{Argv: []string{"x"}})
		if !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("Run oversized response error = %v, want ErrUnknownOutcome + ErrMessageTooLarge", err)
		}
	})

	t.Run("mutating_oversized_request_before_send_is_not_unknown_outcome", func(t *testing.T) {
		t.Parallel()
		_, c := newOutcomeProbe(t, WithMaxMessageBytes(1024))
		if err := c.Connect(context.Background()); err != nil {
			t.Fatalf("Connect() error = %v", err)
		}
		_, err := c.Terminals.Send(context.Background(), "t1", strings.Repeat("x", 4096), nil)
		if !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("Send oversized request error = %v, want ErrMessageTooLarge", err)
		}
		if errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("Send oversized request refused before send must NOT match ErrUnknownOutcome: %v", err)
		}
	})
}

// TestCloseDuringWriteAndCanceledBeforeSend verifies that Close during an
// in-flight mutating call returns ErrUnknownOutcome wrapping ErrClosed, while
// a context already canceled before send is NOT ErrUnknownOutcome.
func TestCloseDuringWriteAndCanceledBeforeSend(t *testing.T) {
	t.Parallel()

	t.Run("close_during_mutating_call", func(t *testing.T) {
		t.Parallel()
		srv, c := newOutcomeProbe(t)
		if err := c.Connect(context.Background()); err != nil {
			t.Fatalf("Connect() error = %v", err)
		}
		rel := make(chan struct{})
		srv.HoldMethod("terminal.run", rel)
		srv.HandleResult("terminal.run", map[string]any{"address": "t1"})

		done := make(chan error, 1)
		go func() {
			_, err := c.Terminals.Run(context.Background(), &RunOptions{Argv: []string{"x"}})
			done <- err
		}()
		time.Sleep(50 * time.Millisecond)
		_ = c.Close()
		err := <-done
		close(rel)

		if !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, ErrClosed) {
			t.Fatalf("Close mid-write error = %v, want ErrUnknownOutcome + ErrClosed", err)
		}
	})

	t.Run("ctx_canceled_before_send", func(t *testing.T) {
		t.Parallel()
		_, c := newOutcomeProbe(t)
		if err := c.Connect(context.Background()); err != nil {
			t.Fatalf("Connect() error = %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()

		_, err := c.Terminals.Run(ctx, &RunOptions{Argv: []string{"x"}})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Run with pre-canceled ctx error = %v, want context.Canceled", err)
		}
		if errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("Run with pre-canceled ctx must NOT match ErrUnknownOutcome: %v", err)
		}
	})
}

// TestHCConnectRefusesWithoutProbeAndAutoStart verifies that when the platform
// cannot probe a local socket, WithHCConnect without WithAutoStart(true)
// refuses to spawn `hc connect`.
func TestHCConnectRefusesWithoutProbeAndAutoStart(t *testing.T) {
	t.Parallel()

	err := checkHCConnectAutoStart(context.Background(), false, "", func(string) (string, error) {
		return "", ErrUnsupportedPlatform
	}, func(context.Context, string) bool {
		return false
	})
	if err == nil || !errors.Is(err, ErrUnsupportedPlatform) || !strings.Contains(err.Error(), "WithAutoStart(true)") {
		t.Fatalf("checkHCConnectAutoStart(unsupported platform) = %v, want ErrUnsupportedPlatform mentioning WithAutoStart(true)", err)
	}
}
