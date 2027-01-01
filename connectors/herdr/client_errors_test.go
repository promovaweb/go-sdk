package herdrcore_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestErrorTypesFormattingAndUnwrap verifies CoreError JSON-RPC code fallback
// unwrapping and ProtocolVersionError formatting variants.
func TestErrorTypesFormattingAndUnwrap(t *testing.T) {
	t.Parallel()

	t.Run("CoreError Unwrap fallback by JSON-RPC code", func(t *testing.T) {
		cases := []struct {
			code int
			want error
		}{
			{code: -32601, want: herdrcore.ErrMethodNotSupported},
			{code: -32602, want: herdrcore.ErrInvalidParams},
			{code: -32603, want: herdrcore.ErrInternal},
			{code: -32099, want: nil},
		}
		for _, tc := range cases {
			ce := &herdrcore.CoreError{Method: "test", Code: tc.code, Message: "msg"}
			if tc.want == nil {
				if got := ce.Unwrap(); got != nil {
					t.Fatalf("code %d: Unwrap() = %v, want nil", tc.code, got)
				}
				continue
			}
			if !errors.Is(ce, tc.want) {
				t.Fatalf("code %d: errors.Is(%v, %v) = false", tc.code, ce, tc.want)
			}
		}
	})

	t.Run("ProtocolVersionError formatting variants", func(t *testing.T) {
		cases := []struct {
			err  *herdrcore.ProtocolVersionError
			want string
		}{
			{
				err:  &herdrcore.ProtocolVersionError{Method: "x.y", RequiredGeneration: 1},
				want: `method "x.y" is not supported by core (protocol generation 1 required)`,
			},
			{
				err:  &herdrcore.ProtocolVersionError{FoundGeneration: 2, RequiredGeneration: 1},
				want: "unsupported protocol generation 2; SDK requires generation 1",
			},
			{
				err:  &herdrcore.ProtocolVersionError{RequiredGeneration: 1, Message: "too old"},
				want: "too old",
			},
			{
				err:  &herdrcore.ProtocolVersionError{RequiredGeneration: 1},
				want: "SDK requires generation 1",
			},
		}
		for _, tc := range cases {
			if got := tc.err.Error(); !strings.Contains(got, tc.want) {
				t.Fatalf("Error() = %q, want substring %q", got, tc.want)
			}
		}
	})
}

// TestClientDialAndRPCCallTranslationErrors verifies dial errors, protocol
// error translation, and invalid mutating responses.
func TestClientDialAndRPCCallTranslationErrors(t *testing.T) {
	t.Parallel()

	t.Run("dialFunc error", func(t *testing.T) {
		dialErr := errors.New("dial failure")
		client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			return nil, dialErr
		}))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = client.Close() })

		if _, err := client.Server.Status(t.Context()); !errors.Is(err, dialErr) {
			t.Fatalf("Status() error = %v, want %v", err, dialErr)
		}
	})

	t.Run("command missing binary", func(t *testing.T) {
		client, err := herdrcore.NewClient(herdrcore.WithCommand("/nonexistent-herdr-core-bin"))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = client.Close() })

		if _, err := client.Server.Status(t.Context()); err == nil {
			t.Fatal("expected error for missing command binary")
		}
	})

	t.Run("unsupported generation and method not found errors", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			for sc.Scan() {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
					return
				}
				switch req.Method {
				case "hello":
					_ = eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"error": map[string]any{
							"code":    -32000,
							"message": "generation mismatch",
							"data":    map[string]any{"kind": "unsupported_generation"},
						},
					})
				case "server.status":
					_ = eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"error": map[string]any{
							"code":    -32601,
							"message": "method not found",
						},
					})
				}
			}
		}, herdrcore.WithAutoHello(false))

		if _, err := client.Hello(t.Context(), nil); !errors.Is(err, herdrcore.ErrUnsupportedGeneration) {
			t.Fatalf("Hello() error = %v, want ErrUnsupportedGeneration", err)
		}
		if _, err := client.Server.Status(t.Context()); !errors.Is(err, herdrcore.ErrMethodNotSupported) {
			t.Fatalf("Status() error = %v, want ErrMethodNotSupported", err)
		}
	})

	t.Run("mutating call returns UnknownOutcomeError on invalid response", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			for sc.Scan() {
				var req struct {
					ID     json.RawMessage `json:"id"`
					Method string          `json:"method"`
				}
				if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
					return
				}
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result":  map[string]any{},
				})
			}
		}, herdrcore.WithAutoHello(false))

		_, err := client.Server.Restart(t.Context(), &herdrcore.RestartOptions{
			Environment: map[string]string{"PATH": "/usr/bin"},
		})
		if !errors.Is(err, herdrcore.ErrInvalidResponse) {
			t.Fatalf("Restart() error = %v, want ErrInvalidResponse", err)
		}
	})
}

// TestServicesInvalidResponsesAndHelpers verifies response validation across
// Server, Templates, and Terminals services as well as input validation.
func TestServicesInvalidResponsesAndHelpers(t *testing.T) {
	t.Parallel()

	// Overflowing UptimeMS saturates to max time.Duration.
	if got := (herdrcore.ServerStatus{UptimeMS: ^uint64(0)}).Uptime(); got != time.Duration(1<<63-1) {
		t.Fatalf("Uptime(max) = %v, want max duration", got)
	}

	// Server returns an empty object `{}` for every call so response validators trigger.
	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		sc := bufio.NewScanner(conn)
		for sc.Scan() {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
				return
			}
			_ = eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"id":      req.ID,
				"result":  map[string]any{},
			})
		}
	}, herdrcore.WithAutoHello(false))

	ctx := t.Context()

	if _, err := client.Server.Status(ctx); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Server.Status() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Templates.List(ctx); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Templates.List() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.List(ctx, nil); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.List() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Kill(ctx, "t1", nil); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Kill() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Remove(ctx, "t1", nil); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Remove() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Keep(ctx, "t1", true); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Keep() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Label(ctx, "t1", map[string]string{"k": "v"}); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Label() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Read(ctx, "t1", nil); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Read() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Wait(ctx, nil); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Wait() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Keys(ctx, "t1", []string{"enter"}, nil); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Keys() = %v, want ErrInvalidResponse", err)
	}
	if _, err := client.Terminals.Interrupt(ctx, "t1", nil); !errors.Is(err, herdrcore.ErrInvalidResponse) {
		t.Fatalf("Terminals.Interrupt() = %v, want ErrInvalidResponse", err)
	}

	// Local validation errors on TerminalsService methods.
	neg := -time.Second
	if _, err := client.Terminals.Keep(ctx, "", true); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("Keep(empty) = %v, want ErrInvalidParams", err)
	}
	if _, err := client.Terminals.Send(ctx, "t1", "hi", &herdrcore.SendOptions{Timeout: &neg}); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("Send(neg timeout) = %v, want ErrInvalidParams", err)
	}
	if _, err := client.Terminals.Interrupt(ctx, "t1", &herdrcore.InterruptOptions{Timeout: &neg}); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("Interrupt(neg timeout) = %v, want ErrInvalidParams", err)
	}
}
