package herdrcore_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestEventsSubscribeValidationAndOptionErrors verifies Subscribe rejects nil
// contexts and invalid option values.
func TestEventsSubscribeValidationAndOptionErrors(t *testing.T) {
	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		_, _ = eventsTestHandleHelloAndSubscribe(conn, 1, nil)
	})

	t.Run("nil context", func(t *testing.T) {
		var nilCtx context.Context
		var gotErr error
		for _, err := range client.Events.Subscribe(nilCtx, herdrcore.SubscribeParams{}) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrInvalidParams) {
			t.Fatalf("Subscribe(nil) error = %v, want ErrInvalidParams", gotErr)
		}
	})

	t.Run("negative idle timeout", func(t *testing.T) {
		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}, herdrcore.WithEventIdleTimeout(-time.Second)) {
			gotErr = err
			break
		}
		if gotErr == nil {
			t.Fatal("expected error for negative idle timeout")
		}
	})
}

// TestEventsSubscribeHandshakeErrors verifies dial, hello, and
// events.subscribe handshake failure paths.
func TestEventsSubscribeHandshakeErrors(t *testing.T) {
	t.Run("dial open timeout", func(t *testing.T) {
		client, err := herdrcore.NewClient(
			herdrcore.WithTimeout(30*time.Millisecond),
			herdrcore.WithDialFunc(func(ctx context.Context) (net.Conn, error) {
				<-ctx.Done()
				return nil, ctx.Err()
			}),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = client.Close() })

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrConnectionLost) || !errors.Is(gotErr, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want ErrConnectionLost wrapping DeadlineExceeded", gotErr)
		}
	})

	t.Run("hello empty generation and version", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			if sc.Scan() {
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      1,
					"result":  map[string]any{},
				})
			}
		})

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
			t.Fatalf("error = %v, want ErrInvalidResponse", gotErr)
		}
	})

	t.Run("hello unsupported generation", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			if sc.Scan() {
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      1,
					"result": herdrcore.HelloResult{
						Generation: herdrcore.ProtocolGeneration + 1,
						Version:    "9.9.9",
					},
				})
			}
		})

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrUnsupportedGeneration) {
			t.Fatalf("error = %v, want ErrUnsupportedGeneration", gotErr)
		}
	})

	t.Run("hello missing events.subscribe method", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			if sc.Scan() {
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      1,
					"result": herdrcore.HelloResult{
						Generation: herdrcore.ProtocolGeneration,
						Version:    "0.1.23",
						Methods:    []string{"hello", "server.status"},
					},
				})
			}
		})

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrMethodNotSupported) {
			t.Fatalf("error = %v, want ErrMethodNotSupported", gotErr)
		}
	})

	t.Run("hello open timeout", func(t *testing.T) {
		unblock := make(chan struct{})
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			sc := bufio.NewScanner(conn)
			if sc.Scan() {
				<-unblock
			}
		}, herdrcore.WithTimeout(30*time.Millisecond))
		t.Cleanup(func() { close(unblock) })

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			gotErr = err
			break
		}
		if !errors.Is(gotErr, herdrcore.ErrConnectionLost) || !errors.Is(gotErr, context.DeadlineExceeded) {
			t.Fatalf("error = %v, want ErrConnectionLost wrapping DeadlineExceeded", gotErr)
		}
	})

	t.Run("subscribe missing seq or terminals", func(t *testing.T) {
		for _, payload := range []map[string]any{
			{"terminals": []any{}},
			{"seq": 1},
		} {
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
							"result": herdrcore.HelloResult{
								Generation: herdrcore.ProtocolGeneration,
								Version:    "0.1.23",
							},
						})
					case "events.subscribe":
						_ = eventsTestWriteJSON(conn, map[string]any{
							"jsonrpc": "2.0",
							"id":      req.ID,
							"result":  payload,
						})
						return
					}
				}
			})

			var gotErr error
			for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
				gotErr = err
				break
			}
			if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
				t.Fatalf("payload %v: error = %v, want ErrInvalidResponse", payload, gotErr)
			}
		}
	})
}

// TestEventsCallPlainSyncProtocolErrors verifies plain-mode JSON-RPC decode,
// size, and error translation paths during subscription setup.
func TestEventsCallPlainSyncProtocolErrors(t *testing.T) {
	cases := []struct {
		name      string
		maxBytes  int
		respond   func(conn net.Conn)
		wantError error
	}{
		{
			name: "invalid JSON response",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte("{not-json\n"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "null result",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":null}` + "\n"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "wrong result type",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"not-an-object"}` + "\n"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "rpc error translated",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"bad filter"}}` + "\n"))
			},
			wantError: herdrcore.ErrInvalidParams,
		},
		{
			name: "mismatched id ignored before real error",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":999,"result":{"generation":1,"version":"0.1.0"}}` + "\n"))
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32001,"message":"not found","data":{"kind":"not_found"}}}` + "\n"))
			},
			wantError: herdrcore.ErrNotFound,
		},
		{
			name:     "response exceeds max message bytes",
			maxBytes: 256,
			respond: func(conn net.Conn) {
				big := `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"` + strings.Repeat("x", 400) + `"}}` + "\n"
				_, _ = conn.Write([]byte(big))
			},
			wantError: herdrcore.ErrMessageTooLarge,
		},
		{
			name: "connection closed before response",
			respond: func(conn net.Conn) {
				_ = conn.Close()
			},
			wantError: herdrcore.ErrConnectionLost,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var opts []herdrcore.Option
			if tc.maxBytes > 0 {
				opts = append(opts, herdrcore.WithMaxMessageBytes(tc.maxBytes))
			}
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				sc := bufio.NewScanner(conn)
				if sc.Scan() {
					tc.respond(conn)
				}
			}, opts...)

			var gotErr error
			for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
				gotErr = err
				break
			}
			if !errors.Is(gotErr, tc.wantError) {
				t.Fatalf("error = %v, want %v", gotErr, tc.wantError)
			}
		})
	}
}

// TestEventsStreamDecodeAndFramingErrors verifies stream-side framing,
// notification decode, and typed event payload errors.
func TestEventsStreamDecodeAndFramingErrors(t *testing.T) {
	t.Run("oversized notification during stream", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
				return
			}
			big := `{"jsonrpc":"2.0","method":"event","params":{"seq":2,"type":"title","terminal":"t1","data":{"title":"` + strings.Repeat("a", 500) + `"}}}` + "\n"
			_, _ = conn.Write([]byte(big))
		}, herdrcore.WithMaxMessageBytes(300))

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			if err != nil {
				gotErr = err
				break
			}
		}
		if !errors.Is(gotErr, herdrcore.ErrMessageTooLarge) {
			t.Fatalf("error = %v, want ErrMessageTooLarge", gotErr)
		}
	})

	t.Run("blank line and non-notification ignored then malformed JSON fails", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
				return
			}
			_, _ = conn.Write([]byte("\n"))
			_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":42,"result":{}}` + "\n"))
			_, _ = conn.Write([]byte("{malformed\n"))
		})

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			if err != nil {
				gotErr = err
				break
			}
		}
		if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
			t.Fatalf("error = %v, want ErrInvalidResponse", gotErr)
		}
	})

	t.Run("malformed event heartbeat and missed notifications", func(t *testing.T) {
		for _, line := range []string{
			`{"jsonrpc":"2.0","method":"event","params":"bad"}`,
			`{"jsonrpc":"2.0","method":"heartbeat","params":"bad"}`,
			`{"jsonrpc":"2.0","method":"missed","params":"bad"}`,
		} {
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
					return
				}
				_, _ = conn.Write([]byte(line + "\n"))
			})

			var gotErr error
			for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
				if err != nil {
					gotErr = err
					break
				}
			}
			if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
				t.Fatalf("line %s: error = %v, want ErrInvalidResponse", line, gotErr)
			}
		}
	})

	t.Run("early notification decode error and stale early seq", func(t *testing.T) {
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
						"result": herdrcore.HelloResult{
							Generation: herdrcore.ProtocolGeneration,
							Version:    "0.1.23",
						},
					})
				case "events.subscribe":
					// Send a stale early notification (seq <= snapshot seq) and then an invalid one.
					_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","method":"event","params":{"seq":5,"type":"removed","terminal":"t1"}}` + "\n"))
					_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","method":"heartbeat","params":"bad"}` + "\n"))
					_ = eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"result":  map[string]any{"seq": 5, "terminals": []any{}},
					})
					return
				}
			}
		})

		var gotErr error
		for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
			if err != nil {
				gotErr = err
				break
			}
		}
		if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
			t.Fatalf("error = %v, want ErrInvalidResponse", gotErr)
		}
	})

	t.Run("invalid typed change event payloads", func(t *testing.T) {
		eventTypes := []herdrcore.EventType{
			herdrcore.EventTypeCreated,
			herdrcore.EventTypeLost,
			herdrcore.EventTypeRestarted,
			herdrcore.EventTypeKeep,
			herdrcore.EventTypeFinished,
			herdrcore.EventTypeStatus,
			herdrcore.EventTypeTurn,
			herdrcore.EventTypeTitle,
			herdrcore.EventTypeLabels,
			herdrcore.EventTypeSize,
			herdrcore.EventTypeForeground,
			herdrcore.EventTypeDoc,
		}
		for _, evType := range eventTypes {
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				if _, err := eventsTestHandleHelloAndSubscribe(conn, 1, nil); err != nil {
					return
				}
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"method":  "event",
					"params": map[string]any{
						"seq":      2,
						"type":     evType,
						"terminal": "t1",
						"data":     "not-an-object",
					},
				})
			})

			var gotErr error
			for _, err := range client.Events.Subscribe(t.Context(), herdrcore.SubscribeParams{}) {
				if err != nil {
					gotErr = err
					break
				}
			}
			if gotErr == nil {
				t.Fatalf("event type %q: expected decode error", evType)
			}
		}
	})
}

// TestEventsReconnectAfterCoreNotRunning verifies reconnect recovers from a
// transient ErrCoreNotRunning after an initial subscription succeeded.
func TestEventsReconnectAfterCoreNotRunning(t *testing.T) {
	var attempts atomic.Int32
	client, err := herdrcore.NewClient(
		herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			n := attempts.Add(1)
			if n == 2 {
				return nil, herdrcore.ErrCoreNotRunning
			}
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				if _, hErr := eventsTestHandleHelloAndSubscribe(sConn, uint64(n), nil); hErr != nil {
					return
				}
				if n == 1 {
					// Drop after snapshot to trigger reconnect.
					return
				}
				_ = eventsTestWriteJSON(sConn, map[string]any{
					"jsonrpc": "2.0",
					"method":  "heartbeat",
					"params":  map[string]any{"seq": uint64(n)},
				})
			}()
			return cConn, nil
		}),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	var snapshots int
	for ev, err := range client.Events.Subscribe(ctx, herdrcore.SubscribeParams{},
		herdrcore.WithReconnect(true),
		herdrcore.WithReconnectBackoff(5*time.Millisecond, 10*time.Millisecond),
	) {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if ev.Kind == herdrcore.EventKindSnapshot {
			snapshots++
			if snapshots == 2 {
				if !ev.Reconnected {
					t.Fatal("expected Reconnected=true on second snapshot")
				}
				break
			}
		}
	}
	if snapshots != 2 || attempts.Load() < 3 {
		t.Fatalf("snapshots=%d attempts=%d, want 2 snapshots and >=3 attempts", snapshots, attempts.Load())
	}
}
