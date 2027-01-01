package rpctest

import (
	"bufio"
	"context"
	"encoding/json"
	"net"
	"runtime"
	"strings"
	"testing"
	"time"
)

// TestMemoryServerHandlersOutOfOrderAndNotify proves that NewMemoryServer
// handles methods, delivers out-of-order responses deterministically, sends
// notifications, and records calls.
func TestMemoryServerHandlersOutOfOrderAndNotify(t *testing.T) {
	t.Parallel()
	srv := NewMemoryServer(t)
	releaseSlow := make(chan struct{})
	srv.HandleResult("slow", map[string]string{"order": "first-sent"})
	srv.HoldMethod("slow", releaseSlow)
	srv.HandleResult("fast", map[string]string{"order": "second-sent"})

	conn := srv.ClientConn()
	r := bufio.NewReader(conn)

	// Send slow (id=1) then fast (id=2).
	if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":1,"method":"slow"}`), FramingLine); err != nil {
		t.Fatalf("write slow: %v", err)
	}
	if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":2,"method":"fast"}`), FramingLine); err != nil {
		t.Fatalf("write fast: %v", err)
	}

	// Fast (id=2) must arrive before slow (id=1).
	firstResp, err := readFrame(r, FramingLine)
	if err != nil {
		t.Fatalf("read firstResp: %v", err)
	}
	if !strings.Contains(string(firstResp), `"id":2`) {
		t.Fatalf("first response = %s, want id 2 before id 1", string(firstResp))
	}

	// Release slow and verify it arrives second.
	close(releaseSlow)
	secondResp, err := readFrame(r, FramingLine)
	if err != nil {
		t.Fatalf("read secondResp: %v", err)
	}
	if !strings.Contains(string(secondResp), `"id":1`) {
		t.Fatalf("second response = %s, want id 1", string(secondResp))
	}

	// Send server notification and read it.
	notifyDone := make(chan error, 1)
	go func() {
		notifyDone <- srv.Notify("session.updated", map[string]string{"id": "s1"})
	}()
	note, err := readFrame(r, FramingLine)
	if err != nil {
		t.Fatalf("read notification: %v", err)
	}
	if err := <-notifyDone; err != nil {
		t.Fatalf("Notify: %v", err)
	}
	if !strings.Contains(string(note), `"method":"session.updated"`) {
		t.Fatalf("notification = %s, want session.updated", string(note))
	}

	calls := srv.Calls()
	if len(calls) != 2 || calls[0].Method != "slow" || calls[1].Method != "fast" {
		t.Fatalf("Calls() = %+v, want [slow, fast]", calls)
	}
}

// TestMemoryServerDropMidMessage proves that DropOnMethod writes partial bytes
// and closes the connection immediately.
func TestMemoryServerDropMidMessage(t *testing.T) {
	t.Parallel()
	srv := NewMemoryServer(t)
	srv.DropOnMethod("crash.now", []byte(`{"jsonrpc":"2.0","id":1,"res`))

	conn := srv.ClientConn()
	if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":1,"method":"crash.now"}`), FramingLine); err != nil {
		t.Fatalf("write crash.now: %v", err)
	}

	r := bufio.NewReader(conn)
	if _, err := readFrame(r, FramingLine); err == nil {
		t.Fatal("readFrame succeeded after mid-message drop, want error")
	}
}

// TestMemoryServerUnexpectedCallRecorded proves that an unregistered method
// returns -32601 and is recorded in UnexpectedCalls.
func TestMemoryServerUnexpectedCallRecorded(t *testing.T) {
	t.Parallel()
	srv := NewMemoryServer(t, AllowUnexpected())
	conn := srv.ClientConn()
	r := bufio.NewReader(conn)

	if err := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":9,"method":"unknown.op"}`), FramingLine); err != nil {
		t.Fatalf("write unknown.op: %v", err)
	}
	resp, err := readFrame(r, FramingLine)
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if !strings.Contains(string(resp), `-32601`) {
		t.Fatalf("response = %s, want -32601", string(resp))
	}
	if got := srv.UnexpectedCalls(); len(got) != 1 || got[0].Method != "unknown.op" {
		t.Fatalf("UnexpectedCalls() = %+v, want [unknown.op]", got)
	}
}

// TestSocketServerShortPathAndDelay proves that NewSocketServer creates a
// socket path within the 103-byte macOS-safe limit and serves delayed methods
// with Content-Length framing.
func TestSocketServerShortPathAndDelay(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("unix socket test skipped on windows")
	}
	srv := NewSocketServer(t, WithFraming(FramingContentLength))
	if len(srv.SocketPath()) > maxPortableUnixSocketPath {
		t.Fatalf("SocketPath() length = %d, exceeds %d", len(srv.SocketPath()), maxPortableUnixSocketPath)
	}

	srv.Handle("echo", func(_ context.Context, params json.RawMessage) (any, error) {
		return params, nil
	})
	srv.SetDelay("echo", 15*time.Millisecond)

	var d net.Dialer
	conn, err := d.DialContext(t.Context(), "unix", srv.SocketPath())
	if err != nil {
		t.Fatalf("DialContext: %v", err)
	}
	defer func() { _ = conn.Close() }()

	if writeErr := writeFrame(conn, []byte(`{"jsonrpc":"2.0","id":1,"method":"echo","params":{"ok":true}}`), FramingContentLength); writeErr != nil {
		t.Fatalf("writeFrame: %v", writeErr)
	}
	r := bufio.NewReader(conn)
	resp, err := readFrame(r, FramingContentLength)
	if err != nil {
		t.Fatalf("readFrame: %v", err)
	}
	if !strings.Contains(string(resp), `"ok":true`) {
		t.Fatalf("resp = %s, want ok:true", string(resp))
	}
}
