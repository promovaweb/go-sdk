package rpctest

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"sync"
	"testing"
	"time"
)

// stubFatalTB embeds testing.TB and intercepts Errorf/Fatalf for testing
// assertion and fatal paths without failing the enclosing test.
type stubFatalTB struct {
	// TB is the underlying testing.TB for helper and cleanup calls.
	testing.TB
	// mu protects errors and fatalMsg.
	mu sync.Mutex
	// errors records messages passed to Errorf.
	errors []string
	// fatalMsg records the message passed to Fatalf.
	fatalMsg string
}

// fatalSentinel is panicked by stubFatalTB.Fatalf to unwind without failing the parent test.
type fatalSentinel struct{}

// Helper is a no-op override of testing.TB.Helper.
func (s *stubFatalTB) Helper() {}

// Errorf records the formatted error message without failing the parent test.
func (s *stubFatalTB) Errorf(format string, args ...any) {
	s.mu.Lock()
	s.errors = append(s.errors, fmt.Sprintf(format, args...))
	s.mu.Unlock()
}

// Fatalf records the formatted message and panics with fatalSentinel.
func (s *stubFatalTB) Fatalf(format string, args ...any) {
	s.mu.Lock()
	s.fatalMsg = fmt.Sprintf(format, args...)
	s.mu.Unlock()
	panic(fatalSentinel{})
}

// errorCount returns the number of Errorf calls recorded so far.
func (s *stubFatalTB) errorCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.errors)
}

// TestRPCTestErrorAndEdgePaths covers parse errors, unexpected-method failure
// reporting, hold/delay cancellation on Close, notifications, non-RPCError
// handlers, nil/unmarshalable responses, closed-peer broadcast/drop errors,
// framing edge cases, and temp-dir/listen fatal paths.
func TestRPCTestErrorAndEdgePaths(t *testing.T) {
	t.Parallel()

	t.Run("parse_error_and_unexpected_errorf", func(t *testing.T) {
		t.Parallel()
		stub := &stubFatalTB{TB: t}
		srv := NewMemoryServer(stub)
		conn := srv.ClientConn()
		r := bufio.NewReader(conn)

		// Invalid JSON returns -32700 parse error.
		if err := writeFrame(conn, []byte(`{not-json`), FramingLine); err != nil {
			t.Fatalf("write invalid json: %v", err)
		}
		resp, err := readFrame(r, FramingLine)
		if err != nil {
			t.Fatalf("read parse error: %v", err)
		}
		if !strings.Contains(string(resp), "-32700") {
			t.Fatalf("parse error resp = %s, want -32700", string(resp))
		}

		// Unexpected call without AllowUnexpected triggers stub.Errorf.
		if wErr := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":1,"method":"nope"}`), FramingLine); wErr != nil {
			t.Fatalf("write unexpected: %v", wErr)
		}
		resp, err = readFrame(r, FramingLine)
		if err != nil {
			t.Fatalf("read unexpected resp: %v", err)
		}
		if !strings.Contains(string(resp), "-32601") {
			t.Fatalf("unexpected resp = %s, want -32601", string(resp))
		}
		if stub.errorCount() == 0 {
			t.Fatal("expected stub.Errorf to be called for unexpected method")
		}
	})

	t.Run("notification_nil_result_and_generic_error", func(t *testing.T) {
		t.Parallel()
		srv := NewMemoryServer(t)
		gotNote := make(chan struct{}, 1)
		srv.Handle("note.ping", func(context.Context, json.RawMessage) (any, error) {
			gotNote <- struct{}{}
			return nil, nil
		})
		srv.Handle("ret.nil", func(context.Context, json.RawMessage) (any, error) {
			return nil, nil
		})
		srv.Handle("ret.plainerr", func(context.Context, json.RawMessage) (any, error) {
			return nil, errors.New("boom plain")
		})
		srv.Handle("ret.badmarshal", func(context.Context, json.RawMessage) (any, error) {
			return func() {}, nil
		})

		conn := srv.ClientConn()
		r := bufio.NewReader(conn)

		// Notification handler runs and produces no response.
		if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","method":"note.ping"}`), FramingLine); err != nil {
			t.Fatalf("write note.ping: %v", err)
		}
		<-gotNote

		// Nil result marshals as null.
		if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":2,"method":"ret.nil"}`), FramingLine); err != nil {
			t.Fatalf("write ret.nil: %v", err)
		}
		resp, err := readFrame(r, FramingLine)
		if err != nil || !strings.Contains(string(resp), `"result":null`) {
			t.Fatalf("ret.nil resp = %s, err = %v", string(resp), err)
		}

		// Plain non-RPCError converts to -32603.
		if wErr := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":3,"method":"ret.plainerr"}`), FramingLine); wErr != nil {
			t.Fatalf("write ret.plainerr: %v", wErr)
		}
		resp, err = readFrame(r, FramingLine)
		if err != nil || !strings.Contains(string(resp), `-32603`) {
			t.Fatalf("ret.plainerr resp = %s, err = %v", string(resp), err)
		}

		// Unmarshalable result in sendResult and sendError returns silently.
		if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":4,"method":"ret.badmarshal"}`), FramingLine); err != nil {
			t.Fatalf("write ret.badmarshal: %v", err)
		}
		srv.sendError(&peerConn{conn: conn}, json.RawMessage(`{invalid`), &RPCError{Code: -32000, Message: "x"})
	})

	t.Run("hold_and_delay_canceled_by_close", func(t *testing.T) {
		t.Parallel()
		srv := NewMemoryServer(t)
		srv.HandleResult("held", map[string]bool{"ok": true})
		srv.HoldMethod("held", make(chan struct{}))
		srv.HandleResult("delayed", map[string]bool{"ok": true})
		srv.SetDelay("delayed", time.Hour)

		conn := srv.ClientConn()
		if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":1,"method":"held"}`), FramingLine); err != nil {
			t.Fatalf("write held: %v", err)
		}
		if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":2,"method":"delayed"}`), FramingLine); err != nil {
			t.Fatalf("write delayed: %v", err)
		}
		// Wait until both calls are recorded before closing the server.
		for len(srv.Calls()) < 2 {
			time.Sleep(time.Millisecond)
		}
		srv.Close()
	})

	t.Run("drop_and_broadcast_write_error", func(t *testing.T) {
		t.Parallel()
		srv := NewMemoryServer(t)
		_ = srv.ClientConn().Close()
		c1, c2 := net.Pipe()
		_ = c1.Close()
		_ = c2.Close()

		srv.mu.Lock()
		srv.peers = map[*peerConn]struct{}{{conn: c2}: {}}
		srv.mu.Unlock()

		if err := srv.broadcastFramed([]byte(`{"jsonrpc":"2.0","method":"x"}`)); err == nil {
			t.Fatal("broadcastFramed on closed peer returned nil, want error")
		}
		if err := srv.DropMidMessage([]byte("partial")); err == nil {
			t.Fatal("DropMidMessage on closed peer returned nil, want error")
		}
	})

	t.Run("readFrame_edge_cases", func(t *testing.T) {
		t.Parallel()
		// Leading blank line before Content-Length header.
		r := bufio.NewReader(strings.NewReader("\r\nContent-Length: 2\r\n\r\n{}"))
		msg, err := readFrame(r, FramingContentLength)
		if err != nil || string(msg) != "{}" {
			t.Fatalf("readFrame leading blank = %q, err = %v", string(msg), err)
		}

		// Invalid Content-Length header.
		r = bufio.NewReader(strings.NewReader("Content-Length: nope\r\n\r\n"))
		if _, rErr := readFrame(r, FramingContentLength); rErr == nil {
			t.Fatal("readFrame invalid Content-Length returned nil, want error")
		}

		// Truncated Content-Length body.
		r = bufio.NewReader(strings.NewReader("Content-Length: 10\r\n\r\nabc"))
		if _, rErr := readFrame(r, FramingContentLength); rErr == nil {
			t.Fatal("readFrame truncated body returned nil, want error")
		}

		// Blank NDJSON line skipped before valid line.
		r = bufio.NewReader(strings.NewReader("\n\r\n{\"ok\":true}\n"))
		msg, err = readFrame(r, FramingLine)
		if err != nil || string(msg) != `{"ok":true}` {
			t.Fatalf("readFrame NDJSON skip blank = %q, err = %v", string(msg), err)
		}
	})

	t.Run("rpc_error_dial_handle_error_and_notify_marshal_err", func(t *testing.T) {
		t.Parallel()
		rpcErr := &RPCError{Code: -32001, Message: "custom"}
		if got := rpcErr.Error(); !strings.Contains(got, "-32001") {
			t.Fatalf("RPCError.Error() = %q", got)
		}

		srv := NewMemoryServer(t)
		srv.HandleError("fail.rpc", -32002, "rpc boom", map[string]string{"k": "v"})

		// First Dial claims memClient; second Dial opens a new pipe.
		c1, err := srv.Dial()
		if err != nil {
			t.Fatalf("first Dial: %v", err)
		}
		c2, err := srv.Dial()
		if err != nil {
			t.Fatalf("second Dial: %v", err)
		}
		defer func() { _ = c2.Close() }()

		if wErr := writeFrame(c2, []byte(`{"jsonrpc":"2.0","id":1,"method":"fail.rpc"}`), FramingLine); wErr != nil {
			t.Fatalf("write fail.rpc: %v", wErr)
		}
		resp, err := readFrame(bufio.NewReader(c2), FramingLine)
		if err != nil || !strings.Contains(string(resp), "-32002") {
			t.Fatalf("fail.rpc resp = %s, err = %v", string(resp), err)
		}

		if err := srv.Notify("bad.params", func() {}); err == nil {
			t.Fatal("Notify with unmarshalable params returned nil, want error")
		}

		_ = c1.Close()
		srv.Close()
		if _, err := srv.Dial(); err == nil {
			t.Fatal("Dial after Close returned nil, want error")
		}
	})

	t.Run("shortTempSocketDirWith_and_newSocketServerWith_fatal", func(t *testing.T) {
		t.Parallel()
		// Primary MkdirTemp failure.
		stub1 := &stubFatalTB{TB: t}
		func() {
			defer func() { _ = recover() }()
			shortTempSocketDirWith(stub1, func(string, string) (string, error) {
				return "", errors.New("mkdir failed")
			})
		}()
		if !strings.Contains(stub1.fatalMsg, "create temp dir") {
			t.Fatalf("stub1.fatalMsg = %q, want create temp dir", stub1.fatalMsg)
		}

		// Fallback /tmp MkdirTemp failure when primary path is too long.
		stub2 := &stubFatalTB{TB: t}
		calls := 0
		func() {
			defer func() { _ = recover() }()
			shortTempSocketDirWith(stub2, func(dir, _ string) (string, error) {
				calls++
				if calls == 1 {
					return strings.Repeat("/a", 60), nil
				}
				return "", errors.New("fallback mkdir failed")
			})
		}()
		if !strings.Contains(stub2.fatalMsg, "create short temp dir") {
			t.Fatalf("stub2.fatalMsg = %q, want create short temp dir", stub2.fatalMsg)
		}

		// Fallback /tmp MkdirTemp success when primary path is too long.
		callsOK := 0
		shortDir := shortTempSocketDirWith(t, func(dir, _ string) (string, error) {
			callsOK++
			if callsOK == 1 {
				return strings.Repeat("/a", 60), nil
			}
			return t.TempDir(), nil
		})
		if shortDir == "" {
			t.Fatal("expected non-empty fallback dir")
		}

		// Listen failure in newSocketServerWith.
		stub3 := &stubFatalTB{TB: t}
		func() {
			defer func() { _ = recover() }()
			newSocketServerWith(
				stub3,
				func(testing.TB) string { return t.TempDir() },
				func(context.Context, string) (net.Listener, error) {
					return nil, errors.New("listen failed")
				},
			)
		}()
		if !strings.Contains(stub3.fatalMsg, "listen unix") {
			t.Fatalf("stub3.fatalMsg = %q, want listen unix", stub3.fatalMsg)
		}
	})
}
