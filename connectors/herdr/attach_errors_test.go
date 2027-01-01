package herdrcore_test

import (
	"bufio"
	"context"
	"errors"
	"net"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestAttachParamAndOptionValidationErrors verifies Attach rejects invalid
// contexts, parameters, and option values before dialing.
func TestAttachParamAndOptionValidationErrors(t *testing.T) {
	t.Parallel()

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		_, _ = attachTestHandshake(conn, nil, map[string]any{
			"channel":  1,
			"terminal": attachTestSampleTerminal(),
		})
	})

	validParams := herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24}

	t.Run("nil context", func(t *testing.T) {
		var nilCtx context.Context
		if _, err := client.Terminals.Attach(nilCtx, validParams); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("Attach(nil) error = %v, want ErrInvalidParams", err)
		}
	})

	t.Run("canceled context", func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := client.Terminals.Attach(ctx, validParams); !errors.Is(err, context.Canceled) {
			t.Fatalf("Attach(canceled) error = %v, want context.Canceled", err)
		}
	})

	t.Run("invalid params and options", func(t *testing.T) {
		cases := []struct {
			name   string
			params herdrcore.AttachParams
			opts   []herdrcore.AttachOption
		}{
			{name: "empty terminal", params: herdrcore.AttachParams{Cols: 80, Rows: 24}},
			{name: "zero cols", params: herdrcore.AttachParams{Terminal: "t1", Rows: 24}},
			{name: "zero rows", params: herdrcore.AttachParams{Terminal: "t1", Cols: 80}},
			{name: "zero max frame bytes", params: validParams, opts: []herdrcore.AttachOption{herdrcore.WithAttachMaxFrameBytes(0)}},
			{name: "oversized max frame bytes", params: validParams, opts: []herdrcore.AttachOption{herdrcore.WithAttachMaxFrameBytes(herdrcore.MaxAttachFrameBytes + 1)}},
			{name: "zero frame buffer", params: validParams, opts: []herdrcore.AttachOption{herdrcore.WithAttachFrameBuffer(0)}},
			{name: "zero credit threshold", params: validParams, opts: []herdrcore.AttachOption{herdrcore.WithAttachCreditThreshold(0)}},
			{name: "zero detach timeout", params: validParams, opts: []herdrcore.AttachOption{herdrcore.WithAttachDetachTimeout(0)}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if _, err := client.Terminals.Attach(t.Context(), tc.params, tc.opts...); !errors.Is(err, herdrcore.ErrInvalidParams) {
					t.Fatalf("Attach() error = %v, want ErrInvalidParams", err)
				}
			})
		}
	})
}

// TestAttachHandshakeProtocolErrors verifies plain hello and framed
// terminal.attach handshake error paths.
func TestAttachHandshakeProtocolErrors(t *testing.T) {
	t.Parallel()

	params := herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24}

	t.Run("hello unsupported generation", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br := bufio.NewReader(conn)
			if _, err := br.ReadBytes('\n'); err != nil {
				return
			}
			_ = eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": herdrcore.HelloResult{
					Generation: herdrcore.ProtocolGeneration + 1,
					Version:    "9.9.9",
					Framed:     true,
				},
			})
		})
		if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, herdrcore.ErrUnsupportedGeneration) {
			t.Fatalf("error = %v, want ErrUnsupportedGeneration", err)
		}
	})

	t.Run("hello framed false", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br := bufio.NewReader(conn)
			if _, err := br.ReadBytes('\n'); err != nil {
				return
			}
			_ = eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": herdrcore.HelloResult{
					Generation: herdrcore.ProtocolGeneration,
					Version:    "0.1.23",
					Framed:     false,
				},
			})
		})
		if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, herdrcore.ErrNeedsFramed) {
			t.Fatalf("error = %v, want ErrNeedsFramed", err)
		}
	})

	t.Run("hello missing terminal.attach method", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br := bufio.NewReader(conn)
			if _, err := br.ReadBytes('\n'); err != nil {
				return
			}
			_ = eventsTestWriteJSON(conn, map[string]any{
				"jsonrpc": "2.0",
				"id":      1,
				"result": herdrcore.HelloResult{
					Generation: herdrcore.ProtocolGeneration,
					Version:    "0.1.23",
					Framed:     true,
					Methods:    []string{"hello", "server.status"},
				},
			})
		})
		if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, herdrcore.ErrMethodNotSupported) {
			t.Fatalf("error = %v, want ErrMethodNotSupported", err)
		}
	})

	helloCases := []struct {
		name      string
		maxBytes  int
		respond   func(conn net.Conn)
		wantError error
	}{
		{
			name: "hello blank line notification wrong id then rpc error",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte("\n"))
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","method":"event","params":{}}` + "\n"))
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":null,"result":{}}` + "\n"))
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":"abc","result":{}}` + "\n"))
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":99,"result":{}}` + "\n"))
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"error":{"code":-32602,"message":"bad hello"}}` + "\n"))
			},
			wantError: herdrcore.ErrInvalidParams,
		},
		{
			name: "hello malformed JSON",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte("{bad\n"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "hello null result",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":null}` + "\n"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "hello wrong result type",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":"oops"}` + "\n"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "hello missing generation and version",
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{}}` + "\n"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name:     "hello line exceeds max message bytes",
			maxBytes: 256,
			respond: func(conn net.Conn) {
				_, _ = conn.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"` + strings.Repeat("x", 400) + `"}}` + "\n"))
			},
			wantError: herdrcore.ErrMessageTooLarge,
		},
		{
			name: "hello EOF",
			respond: func(conn net.Conn) {
				_ = conn.Close()
			},
			wantError: herdrcore.ErrConnectionLost,
		},
	}

	for _, tc := range helloCases {
		t.Run(tc.name, func(t *testing.T) {
			var opts []herdrcore.Option
			if tc.maxBytes > 0 {
				opts = append(opts, herdrcore.WithMaxMessageBytes(tc.maxBytes))
			}
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				br := bufio.NewReader(conn)
				if _, err := br.ReadBytes('\n'); err != nil {
					return
				}
				tc.respond(conn)
			}, opts...)
			if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, tc.wantError) {
				t.Fatalf("error = %v, want %v", err, tc.wantError)
			}
		})
	}

	framedRPCCases := []struct {
		name      string
		maxBytes  int
		respond   func(conn net.Conn)
		wantError error
	}{
		{
			name: "framed non-ch0 ignored notification ignored wrong id ignored then rpc error",
			respond: func(conn net.Conn) {
				_ = attachTestWriteFrame(conn, 7, herdrcore.FrameData, []byte("ignored"))
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte(`{"jsonrpc":"2.0","method":"event","params":{}}`))
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte(`{"jsonrpc":"2.0","id":999,"result":{}}`))
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte(`{"jsonrpc":"2.0","id":2,"error":{"code":-32001,"message":"not found","data":{"kind":"not_found"}}}`))
			},
			wantError: herdrcore.ErrNotFound,
		},
		{
			name: "framed malformed JSON",
			respond: func(conn net.Conn) {
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte("{bad"))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "framed null result",
			respond: func(conn net.Conn) {
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte(`{"jsonrpc":"2.0","id":2,"result":null}`))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name: "framed wrong result type",
			respond: func(conn net.Conn) {
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte(`{"jsonrpc":"2.0","id":2,"result":"bad"}`))
			},
			wantError: herdrcore.ErrInvalidResponse,
		},
		{
			name:     "framed response too large",
			maxBytes: 256,
			respond: func(conn net.Conn) {
				_ = attachTestWriteFrame(conn, 0, herdrcore.FrameData, []byte(strings.Repeat("z", 400)))
			},
			wantError: herdrcore.ErrMessageTooLarge,
		},
		{
			name: "framed EOF",
			respond: func(conn net.Conn) {
				_ = conn.Close()
			},
			wantError: herdrcore.ErrConnectionLost,
		},
	}

	for _, tc := range framedRPCCases {
		t.Run(tc.name, func(t *testing.T) {
			var opts []herdrcore.Option
			if tc.maxBytes > 0 {
				opts = append(opts, herdrcore.WithMaxMessageBytes(tc.maxBytes))
			}
			client := newEventsTestClient(t, func(conn net.Conn, _ int) {
				br := bufio.NewReader(conn)
				if _, err := br.ReadBytes('\n'); err != nil {
					return
				}
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      1,
					"result": herdrcore.HelloResult{
						Generation: herdrcore.ProtocolGeneration,
						Version:    "0.1.23",
						Framed:     true,
					},
				})
				if _, err := attachTestReadFrame(br); err != nil {
					return
				}
				tc.respond(conn)
			}, opts...)
			if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, tc.wantError) {
				t.Fatalf("error = %v, want %v", err, tc.wantError)
			}
		})
	}
}

// TestAttachDialAndProcessErrors verifies Attach dial failures across custom
// dialer, command, Unix socket, and hc connect modes.
func TestAttachDialAndProcessErrors(t *testing.T) {
	params := herdrcore.AttachParams{Terminal: "t1", Cols: 80, Rows: 24}

	t.Run("custom dialer error", func(t *testing.T) {
		dialBoom := errors.New("dial boom")
		client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			return nil, dialBoom
		}))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = client.Close() })
		if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, dialBoom) {
			t.Fatalf("error = %v, want %v", err, dialBoom)
		}
	})

	t.Run("command missing binary", func(t *testing.T) {
		client, err := herdrcore.NewClient(herdrcore.WithCommand("/nonexistent-herdr-binary-for-test"))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = client.Close() })
		if _, err := client.Terminals.Attach(t.Context(), params); err == nil {
			t.Fatal("expected error for missing command binary")
		}
	})

	if runtime.GOOS != "windows" {
		t.Run("unix socket not running", func(t *testing.T) {
			sockPath := filepath.Join(shortSocketDir(t), "missing.sock")
			client, err := herdrcore.NewClient(herdrcore.WithSocketPath(sockPath))
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			t.Cleanup(func() { _ = client.Close() })
			if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, herdrcore.ErrCoreNotRunning) {
				t.Fatalf("error = %v, want ErrCoreNotRunning", err)
			}
		})

		t.Run("hc connect autoStart false refuses", func(t *testing.T) {
			sockPath := filepath.Join(shortSocketDir(t), "absent.sock")
			client, err := herdrcore.NewClient(
				herdrcore.WithHCConnect("/nonexistent-hc-for-test"),
				herdrcore.WithSocketPath(sockPath),
				herdrcore.WithAutoStart(false),
			)
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			t.Cleanup(func() { _ = client.Close() })
			if _, err := client.Terminals.Attach(t.Context(), params); !errors.Is(err, herdrcore.ErrCoreNotRunning) {
				t.Fatalf("error = %v, want ErrCoreNotRunning", err)
			}
		})
	}
}

// TestAttachSessionMethodsAndMalformedControlFrames verifies AttachSession
// validation, chunking, buffered reads, post-close errors, and invalid frames.
func TestAttachSessionMethodsAndMalformedControlFrames(t *testing.T) {
	t.Parallel()

	t.Run("method validation chunking buffered read and post-close errors", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			br, err := attachTestHandshake(conn, []string{"automatic_input"}, map[string]any{
				"channel":         1,
				"terminal":        attachTestSampleTerminal(),
				"automatic_input": true,
			})
			if err != nil {
				return
			}
			// Send frame on another channel (ignored), empty DATA (skipped), RESIZE (skipped by Read), then 6-byte DATA.
			_ = attachTestWriteFrame(conn, 99, herdrcore.FrameData, []byte("other"))
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameData, nil)
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameResize, []byte{80, 0, 24, 0})
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameData, []byte("abcdef"))
			// Drain client frames until EOF.
			for {
				f, rErr := attachTestReadFrame(br)
				if rErr != nil {
					return
				}
				if f.Kind == herdrcore.FrameClose {
					_ = attachTestWriteFrame(conn, 1, herdrcore.FrameClose, nil)
					return
				}
			}
		})

		sess, attachErr := client.Terminals.Attach(
			t.Context(),
			herdrcore.AttachParams{Terminal: "t7", Cols: 80, Rows: 24},
			herdrcore.WithAttachMaxFrameBytes(8),
		)
		if attachErr != nil {
			t.Fatalf("Attach() error = %v", attachErr)
		}

		// Read with empty buffer returns (0, nil).
		if n, rErr := sess.Read(nil); n != 0 || rErr != nil {
			t.Fatalf("Read(nil) = (%d, %v), want (0, nil)", n, rErr)
		}
		// Partial Read exercises readBuf buffering.
		small := make([]byte, 2)
		n, rErr := sess.Read(small)
		if rErr != nil || string(small[:n]) != "ab" {
			t.Fatalf("first Read = (%q, %v), want (ab, nil)", small[:n], rErr)
		}
		rest := make([]byte, 10)
		n, rErr = sess.Read(rest)
		if rErr != nil || string(rest[:n]) != "cdef" {
			t.Fatalf("second Read = (%q, %v), want (cdef, nil)", rest[:n], rErr)
		}

		// Method input validation checks.
		var nilCtx context.Context
		canceledCtx, cancel := context.WithCancel(t.Context())
		cancel()

		if _, err := sess.ReadFrame(nilCtx); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("ReadFrame(nil) = %v, want ErrInvalidParams", err)
		}
		if _, err := sess.ReadFrame(canceledCtx); !errors.Is(err, context.Canceled) {
			t.Fatalf("ReadFrame(canceled) = %v, want context.Canceled", err)
		}

		var framesNilErr error
		for _, err := range sess.Frames(nilCtx) {
			framesNilErr = err
			break
		}
		if !errors.Is(framesNilErr, herdrcore.ErrInvalidParams) {
			t.Fatalf("Frames(nil) = %v, want ErrInvalidParams", framesNilErr)
		}
		var framesReuseErr error
		for _, err := range sess.Frames(t.Context()) {
			framesReuseErr = err
			break
		}
		if !errors.Is(framesReuseErr, herdrcore.ErrIteratorReused) {
			t.Fatalf("Frames reuse = %v, want ErrIteratorReused", framesReuseErr)
		}

		if n, err := sess.Write(nil); n != 0 || err != nil {
			t.Fatalf("Write(nil) = (%d, %v), want (0, nil)", n, err)
		}
		// Write larger than maxFrameBytes (8) chunks into multiple frames.
		if n, err := sess.Write([]byte("0123456789ab")); err != nil || n != 12 {
			t.Fatalf("Write(12 bytes) = (%d, %v), want (12, nil)", n, err)
		}

		if err := sess.WriteAutomaticInput(nilCtx, []byte("x")); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("WriteAutomaticInput(nil) = %v, want ErrInvalidParams", err)
		}
		if err := sess.WriteAutomaticInput(canceledCtx, []byte("x")); !errors.Is(err, context.Canceled) {
			t.Fatalf("WriteAutomaticInput(canceled) = %v, want context.Canceled", err)
		}
		if err := sess.WriteAutomaticInput(t.Context(), nil); err != nil {
			t.Fatalf("WriteAutomaticInput(nil data) = %v, want nil", err)
		}
		if err := sess.WriteAutomaticInput(t.Context(), []byte("0123456789")); err != nil {
			t.Fatalf("WriteAutomaticInput(chunked) = %v, want nil", err)
		}

		if err := sess.Resize(nilCtx, 80, 24); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("Resize(nil) = %v, want ErrInvalidParams", err)
		}
		if err := sess.Resize(canceledCtx, 80, 24); !errors.Is(err, context.Canceled) {
			t.Fatalf("Resize(canceled) = %v, want context.Canceled", err)
		}
		if err := sess.Resize(t.Context(), 0, 24); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("Resize(0,24) = %v, want ErrInvalidParams", err)
		}

		if err := sess.Focus(nilCtx, true); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("Focus(nil) = %v, want ErrInvalidParams", err)
		}
		if err := sess.Focus(canceledCtx, true); !errors.Is(err, context.Canceled) {
			t.Fatalf("Focus(canceled) = %v, want context.Canceled", err)
		}

		if err := sess.SendFacts(nilCtx, herdrcore.AttachDisplayFacts{}); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("SendFacts(nil) = %v, want ErrInvalidParams", err)
		}
		if err := sess.SendFacts(canceledCtx, herdrcore.AttachDisplayFacts{}); !errors.Is(err, context.Canceled) {
			t.Fatalf("SendFacts(canceled) = %v, want context.Canceled", err)
		}
		// Exceeds maxFrameBytes=8.
		bg := "#112233"
		if err := sess.SendFacts(t.Context(), herdrcore.AttachDisplayFacts{BG: &bg}); !errors.Is(err, herdrcore.ErrMessageTooLarge) {
			t.Fatalf("SendFacts(oversized) = %v, want ErrMessageTooLarge", err)
		}

		if err := sess.SendCredit(nilCtx, 10); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("SendCredit(nil) = %v, want ErrInvalidParams", err)
		}
		if err := sess.SendCredit(canceledCtx, 10); !errors.Is(err, context.Canceled) {
			t.Fatalf("SendCredit(canceled) = %v, want context.Canceled", err)
		}
		if err := sess.SendCredit(t.Context(), 0); err != nil {
			t.Fatalf("SendCredit(0) = %v, want nil", err)
		}

		if err := sess.Detach(nilCtx); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("Detach(nil) = %v, want ErrInvalidParams", err)
		}

		if err := sess.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}

		// Operations after Close fail with ErrClosed.
		if _, err := sess.Write([]byte("a")); !errors.Is(err, herdrcore.ErrClosed) {
			t.Fatalf("Write after Close = %v, want ErrClosed", err)
		}
		if err := sess.Focus(t.Context(), false); !errors.Is(err, herdrcore.ErrClosed) {
			t.Fatalf("Focus after Close = %v, want ErrClosed", err)
		}
	})

	t.Run("invalid RESIZE frame length", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":  1,
				"terminal": attachTestSampleTerminal(),
			}); err != nil {
				return
			}
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameResize, []byte{1, 2})
		})
		sess, err := client.Terminals.Attach(t.Context(), herdrcore.AttachParams{Terminal: "t7", Cols: 80, Rows: 24})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		_, err = sess.ReadFrame(t.Context())
		if !errors.Is(err, herdrcore.ErrInvalidResponse) {
			t.Fatalf("ReadFrame() error = %v, want ErrInvalidResponse", err)
		}
	})

	t.Run("invalid SIZE_CONTROL frame length", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":  1,
				"terminal": attachTestSampleTerminal(),
			}); err != nil {
				return
			}
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameSizeControl, []byte{1, 2, 3})
		})
		sess, err := client.Terminals.Attach(t.Context(), herdrcore.AttachParams{Terminal: "t7", Cols: 80, Rows: 24})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		var buf [8]byte
		_, err = sess.Read(buf[:])
		if !errors.Is(err, herdrcore.ErrInvalidResponse) {
			t.Fatalf("Read() error = %v, want ErrInvalidResponse", err)
		}
	})

	t.Run("unknown future frame kind preserved and Frames yields error on drop", func(t *testing.T) {
		client := newEventsTestClient(t, func(conn net.Conn, _ int) {
			if _, err := attachTestHandshake(conn, nil, map[string]any{
				"channel":  1,
				"terminal": attachTestSampleTerminal(),
			}); err != nil {
				return
			}
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameKind(99), []byte("future"))
			_ = attachTestWriteFrame(conn, 1, herdrcore.FrameResize, []byte{1})
		})
		sess, err := client.Terminals.Attach(t.Context(), herdrcore.AttachParams{Terminal: "t7", Cols: 80, Rows: 24})
		if err != nil {
			t.Fatalf("Attach() error = %v", err)
		}
		defer func() { _ = sess.Close() }()

		ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
		defer cancel()

		var gotFuture bool
		var gotErr error
		for frame, err := range sess.Frames(ctx) {
			if err != nil {
				gotErr = err
				break
			}
			if frame.Kind == herdrcore.FrameKind(99) && string(frame.Data) == "future" {
				gotFuture = true
			}
		}
		if !gotFuture {
			t.Fatal("expected unknown future frame to be delivered")
		}
		if !errors.Is(gotErr, herdrcore.ErrInvalidResponse) {
			t.Fatalf("gotErr = %v, want ErrInvalidResponse", gotErr)
		}
	})
}
