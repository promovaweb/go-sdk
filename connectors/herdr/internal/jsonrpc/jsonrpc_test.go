package jsonrpc

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// testEnvelope is a test-side JSON-RPC message parser for fake servers.
type testEnvelope struct {
	// ID holds the raw JSON id token.
	ID json.RawMessage `json:"id,omitempty"`
	// Method holds the JSON-RPC method name.
	Method string `json:"method,omitempty"`
	// Result holds the raw JSON result.
	Result json.RawMessage `json:"result,omitempty"`
	// Error holds the JSON-RPC error object.
	Error *RPCError `json:"error,omitempty"`
}

// testIntactErr simulates a pre-write transport rejection (like
// ErrMessageTooLarge) that leaves the underlying connection intact.
type testIntactErr struct {
	// err is the underlying sentinel error.
	err error
}

// Error implements the error interface.
func (e testIntactErr) Error() string { return e.err.Error() }

// Unwrap exposes the underlying sentinel error.
func (e testIntactErr) Unwrap() error { return e.err }

// ConnectionIntact reports that no bytes were written to the wire.
func (testIntactErr) ConnectionIntact() bool { return true }

// limitedPipeConn wraps pipeConn and rejects writes above maxBytes with a
// ConnectionIntact error before touching the underlying pipe.
type limitedPipeConn struct {
	// pipeConn is the underlying unbuffered net.Pipe connection.
	*pipeConn
	// maxBytes caps outbound message payloads.
	maxBytes int
	// errTooLarge is the sentinel returned when len(msg) > maxBytes.
	errTooLarge error
}

// WriteMessage enforces maxBytes before writing any bytes.
func (l *limitedPipeConn) WriteMessage(msg []byte) error {
	if len(msg) > l.maxBytes {
		return testIntactErr{err: l.errTooLarge}
	}
	return l.pipeConn.WriteMessage(msg)
}

// pipeConn adapts a net.Conn into a line-delimited Conn for unit tests.
type pipeConn struct {
	// nc is the underlying in-memory net.Conn.
	nc net.Conn
	// r buffers reads from nc.
	r *bufio.Reader
	// writeMu serializes writes.
	writeMu sync.Mutex
}

// newPipePair creates a pair of connected in-memory line-delimited Conns.
func newPipePair() (*pipeConn, *pipeConn) {
	a, b := net.Pipe()
	return &pipeConn{nc: a, r: bufio.NewReader(a)}, &pipeConn{nc: b, r: bufio.NewReader(b)}
}

// ReadMessage reads one newline-delimited message.
func (p *pipeConn) ReadMessage() ([]byte, error) {
	line, err := p.r.ReadBytes('\n')
	if err != nil {
		return nil, err
	}
	return line[:len(line)-1], nil
}

// WriteMessage writes one newline-delimited message.
func (p *pipeConn) WriteMessage(msg []byte) error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	buf := make([]byte, len(msg)+1)
	copy(buf, msg)
	buf[len(msg)] = '\n'
	_, err := p.nc.Write(buf)
	return err
}

// Close closes the underlying net.Conn.
func (p *pipeConn) Close() error {
	return p.nc.Close()
}

// blockingConn is a Conn whose ReadMessage and WriteMessage block until Close
// is invoked, used to prove Close never hangs and writes are never truncated.
type blockingConn struct {
	// closed signals that Close was called.
	closed chan struct{}
	// closeOnce ensures closed is closed once.
	closeOnce sync.Once
	// writeStarted signals when WriteMessage begins.
	writeStarted chan struct{}
	// writeRelease allows a test to let WriteMessage complete.
	writeRelease chan struct{}
	// written records complete messages written.
	mu sync.Mutex
	// messages stores every payload passed to WriteMessage.
	messages [][]byte
}

// newBlockingConn builds a blockingConn for shutdown and cancellation tests.
func newBlockingConn() *blockingConn {
	return &blockingConn{
		closed:       make(chan struct{}),
		writeStarted: make(chan struct{}),
		writeRelease: make(chan struct{}),
	}
}

// ReadMessage blocks until Close is called.
func (b *blockingConn) ReadMessage() ([]byte, error) {
	<-b.closed
	return nil, io.EOF
}

// WriteMessage signals writeStarted, then waits for writeRelease or Close.
func (b *blockingConn) WriteMessage(msg []byte) error {
	select {
	case <-b.writeStarted:
	default:
		close(b.writeStarted)
	}
	select {
	case <-b.writeRelease:
		b.mu.Lock()
		b.messages = append(b.messages, append([]byte(nil), msg...))
		b.mu.Unlock()
		return nil
	case <-b.closed:
		return io.ErrClosedPipe
	}
}

// Close unblocks ReadMessage and WriteMessage.
func (b *blockingConn) Close() error {
	b.closeOnce.Do(func() {
		close(b.closed)
	})
	return nil
}

// TestConcurrentOutOfOrderAndStringID proves that concurrent calls match by
// numeric and string id, tolerate out-of-order responses, and ignore unknown
// or duplicate ids without failing the client.
func TestConcurrentOutOfOrderAndStringID(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	c := NewClient(clientSide)
	t.Cleanup(func() { _ = c.Close() })

	// Server reads two requests, replies to the second first (with string id),
	// sends an unknown id and a duplicate id, then replies to the first.
	serverDone := make(chan struct{})
	go func() {
		defer close(serverDone)
		var reqs []testEnvelope
		for range 2 {
			raw, err := serverSide.ReadMessage()
			if err != nil {
				return
			}
			var env testEnvelope
			if err := json.Unmarshal(raw, &env); err != nil {
				return
			}
			reqs = append(reqs, env)
		}
		// Reply to second request first, echoing numeric id as string.
		secondID, _, _ := parseResponseID(reqs[1].ID)
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%q,"result":{"method":%q}}`, secondID, reqs[1].Method)))
		// Duplicate response for second request and unknown id 99999.
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"method":"duplicate"}}`, string(reqs[1].ID))))
		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":99999,"result":{"method":"unknown"}}`))
		// Now reply to first request with numeric id.
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"method":%q}}`, string(reqs[0].ID), reqs[0].Method)))
	}()

	type resp struct {
		Method string `json:"method"`
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, method := range []string{"first", "second"} {
		wg.Add(1)
		go func(m string) {
			defer wg.Done()
			var out resp
			if err := c.Call(t.Context(), m, nil, &out); err != nil {
				errs <- err
				return
			}
			if out.Method != m {
				errs <- fmt.Errorf("method %q got %q", m, out.Method)
			}
		}(method)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	_ = c.Close()
	<-serverDone
}

// TestCancelUnblocksCallWithoutCorruptingWrite proves that canceling a call's
// context releases Call immediately and removes its pending entry, while any
// in-progress write still completes its full message frame.
func TestCancelUnblocksCallWithoutCorruptingWrite(t *testing.T) {
	t.Parallel()
	bc := newBlockingConn()
	c := NewClient(bc)
	t.Cleanup(func() { _ = c.Close() })

	ctx, cancel := context.WithCancel(t.Context())
	errCh := make(chan error, 1)
	go func() {
		errCh <- c.Call(ctx, "slow.write", map[string]int{"n": 1}, nil)
	}()

	// Wait until writeLoop has picked up the frame and started writing.
	<-bc.writeStarted
	cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Call err = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Call did not unblock after context cancellation")
	}

	// Let the write finish; the full JSON frame must have been written intact.
	close(bc.writeRelease)
	_ = c.Close()

	bc.mu.Lock()
	defer bc.mu.Unlock()
	if len(bc.messages) != 1 {
		t.Fatalf("written messages = %d, want 1", len(bc.messages))
	}
	var env testEnvelope
	if err := json.Unmarshal(bc.messages[0], &env); err != nil {
		t.Fatalf("written frame is not valid JSON: %v", err)
	}
	if env.Method != "slow.write" {
		t.Fatalf("written method = %q, want slow.write", env.Method)
	}
}

// TestRPCErrorSentinelsAndDataField proves that server errors decode into
// *RPCError, match standard sentinels via errors.Is, and expose stable fields
// inside data.
func TestRPCErrorSentinelsAndDataField(t *testing.T) {
	t.Parallel()
	cases := []struct {
		code int
		want error
	}{
		{CodeParseError, ErrParseError},
		{CodeInvalidRequest, ErrInvalidRequest},
		{CodeMethodNotFound, ErrMethodNotFound},
		{CodeInvalidParams, ErrInvalidParams},
		{CodeInternalError, ErrInternalError},
		{-32050, ErrServerError},
	}
	for _, tc := range cases {
		rpcErr := &RPCError{
			Code:    tc.code,
			Message: "boom",
			Data:    json.RawMessage(`{"kind":"session_not_found","retryable":false}`),
		}
		if !errors.Is(rpcErr, tc.want) {
			t.Fatalf("code %d: errors.Is(%v) = false", tc.code, tc.want)
		}
		kind, ok := rpcErr.DataField("kind")
		if !ok || kind != "session_not_found" {
			t.Fatalf("DataField(kind) = (%q, %v), want (session_not_found, true)", kind, ok)
		}
		var parsed struct {
			Kind      string `json:"kind"`
			Retryable bool   `json:"retryable"`
		}
		if err := rpcErr.DecodeData(&parsed); err != nil || parsed.Kind != "session_not_found" {
			t.Fatalf("DecodeData = (%+v, %v)", parsed, err)
		}
	}
}

// TestNullIDResponseHandledWithoutCrash proves that a response with id: null
// invokes the protocol error handler without failing active calls.
func TestNullIDResponseHandledWithoutCrash(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	protoCh := make(chan *RPCError, 1)
	c := NewClient(clientSide, WithProtocolErrorHandler(func(err *RPCError) {
		protoCh <- err
	}))
	t.Cleanup(func() { _ = c.Close() })

	go func() {
		raw, err := serverSide.ReadMessage()
		if err != nil {
			return
		}
		var env testEnvelope
		_ = json.Unmarshal(raw, &env)
		// Send an id: null parse error first, then the valid response.
		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"parse error"}}`))
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":true}`, string(env.ID))))
	}()

	var ok bool
	if err := c.Call(t.Context(), "ping", nil, &ok); err != nil || !ok {
		t.Fatalf("Call(ping) = (%v, %v), want (true, nil)", ok, err)
	}
	select {
	case perr := <-protoCh:
		if !errors.Is(perr, ErrParseError) {
			t.Fatalf("protocol error = %v, want ErrParseError", perr)
		}
	case <-time.After(time.Second):
		t.Fatal("protocol error handler was not called for id: null")
	}
}

// TestConnectionLostFailsAllPendingCalls proves that when the connection drops,
// every pending call returns ErrConnectionLost with the same message and
// without automatic retries.
func TestConnectionLostFailsAllPendingCalls(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	c := NewClient(clientSide)
	t.Cleanup(func() { _ = c.Close() })

	received := make(chan struct{}, 3)
	go func() {
		for range 3 {
			if _, err := serverSide.ReadMessage(); err != nil {
				return
			}
			received <- struct{}{}
		}
		_ = serverSide.Close()
	}()

	errCh := make(chan error, 3)
	for range 3 {
		go func() {
			errCh <- c.Call(t.Context(), "work.run", nil, nil)
		}()
	}

	for range 3 {
		<-received
	}

	var firstErr error
	for i := range 3 {
		err := <-errCh
		if !errors.Is(err, ErrConnectionLost) {
			t.Fatalf("call %d err = %v, want ErrConnectionLost", i, err)
		}
		if firstErr == nil {
			firstErr = err
		} else if err.Error() != firstErr.Error() {
			t.Fatalf("call %d err = %q, want same %q", i, err.Error(), firstErr.Error())
		}
	}
}

// TestNotificationsBoundedQueueReportsLoss proves that a slow notification
// reader never blocks RPC responses, excess notifications are dropped, and the
// reader is notified via DroppedBefore and DroppedNotifications.
func TestNotificationsBoundedQueueReportsLoss(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	var droppedCallback atomic.Int32
	droppedCh := make(chan struct{}, 8)
	c := NewClient(clientSide,
		WithNotificationBuffer(2),
		WithOnNotificationDropped(func(string) {
			droppedCallback.Add(1)
			droppedCh <- struct{}{}
		}),
	)
	t.Cleanup(func() { _ = c.Close() })

	go func() {
		// Flood 5 notifications while nobody is reading c.Notifications().
		for i := range 5 {
			_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","method":"event","params":{"seq":%d}}`, i)))
		}
		// Immediately answer an RPC call to prove readLoop is not blocked.
		raw, err := serverSide.ReadMessage()
		if err != nil {
			return
		}
		var env testEnvelope
		_ = json.Unmarshal(raw, &env)
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":"ok"}`, string(env.ID))))
		// Send one more notification after the reader drains the first two.
		raw2, err := serverSide.ReadMessage()
		if err != nil {
			return
		}
		var env2 testEnvelope
		_ = json.Unmarshal(raw2, &env2)
		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","method":"event","params":{"seq":99}}`))
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":"ok2"}`, string(env2.ID))))
	}()

	var res string
	if err := c.Call(t.Context(), "ping", nil, &res); err != nil || res != "ok" {
		t.Fatalf("Call(ping) = (%q, %v), want (ok, nil)", res, err)
	}

	// Drain the 2 buffered notifications.
	<-c.Notifications()
	<-c.Notifications()

	if err := c.Call(t.Context(), "ping2", nil, &res); err != nil || res != "ok2" {
		t.Fatalf("Call(ping2) = (%q, %v), want (ok2, nil)", res, err)
	}

	next := <-c.Notifications()
	if next.DroppedBefore != 3 {
		t.Fatalf("next.DroppedBefore = %d, want 3", next.DroppedBefore)
	}
	for range 3 {
		select {
		case <-droppedCh:
		case <-time.After(2 * time.Second):
			t.Fatalf("timed out waiting for dropped callbacks, got %d", droppedCallback.Load())
		}
	}
	if c.DroppedNotifications() != 3 || droppedCallback.Load() != 3 {
		t.Fatalf("DroppedNotifications = %d (cb %d), want 3", c.DroppedNotifications(), droppedCallback.Load())
	}
}

// TestServerRequestsDefaultAndCustomHandler proves that server-to-client
// requests return CodeMethodNotFound by default and invoke the custom handler
// when configured.
func TestServerRequestsDefaultAndCustomHandler(t *testing.T) {
	t.Parallel()

	t.Run("default-method-not-found", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		c := NewClient(clientSide)
		t.Cleanup(func() { _ = c.Close() })

		if err := serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":7,"method":"client.ask"}`)); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
		raw, err := serverSide.ReadMessage()
		if err != nil {
			t.Fatalf("ReadMessage: %v", err)
		}
		var resp testEnvelope
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if resp.Error == nil || resp.Error.Code != CodeMethodNotFound {
			t.Fatalf("resp.Error = %+v, want CodeMethodNotFound", resp.Error)
		}
	})

	t.Run("custom-handler", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		c := NewClient(clientSide, WithServerRequestHandler(func(_ context.Context, method string, params json.RawMessage) (any, error) {
			if method == "client.confirm" {
				return map[string]bool{"accepted": true}, nil
			}
			return nil, &RPCError{Code: CodeInvalidParams, Message: "unexpected"}
		}))
		t.Cleanup(func() { _ = c.Close() })

		if err := serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":"srv-1","method":"client.confirm","params":{}}`)); err != nil {
			t.Fatalf("WriteMessage: %v", err)
		}
		raw, err := serverSide.ReadMessage()
		if err != nil {
			t.Fatalf("ReadMessage: %v", err)
		}
		var resp testEnvelope
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if resp.Error != nil || string(resp.ID) != `"srv-1"` {
			t.Fatalf("unexpected response: %s", string(raw))
		}
	})
}

// TestCloseIdempotentWithBlockedReadAndWrite proves that Close can be called
// concurrently from multiple goroutines while reads and writes are blocked,
// returns promptly, and leaves no goroutines behind.
func TestCloseIdempotentWithBlockedReadAndWrite(t *testing.T) {
	before := runtime.NumGoroutine()
	bc := newBlockingConn()
	c := NewClient(bc)

	// Start a call that blocks inside WriteMessage.
	callDone := make(chan error, 1)
	go func() {
		callDone <- c.Call(t.Context(), "blocked", nil, nil)
	}()
	<-bc.writeStarted

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = c.Close()
		}()
	}
	wg.Wait()

	if err := <-callDone; !errors.Is(err, ErrClosed) && !errors.Is(err, ErrConnectionLost) {
		t.Fatalf("blocked call err = %v, want ErrClosed or ErrConnectionLost", err)
	}
	if err := c.Notify(t.Context(), "after.close", nil); !errors.Is(err, ErrClosed) {
		t.Fatalf("Notify after Close err = %v, want ErrClosed", err)
	}

	// Give runtime scheduler a brief moment to reclaim exited goroutines.
	deadline := time.Now().Add(time.Second)
	for runtime.NumGoroutine() > before+1 {
		if time.Now().After(deadline) {
			t.Fatalf("goroutines leaked: before=%d after=%d", before, runtime.NumGoroutine())
		}
		runtime.Gosched()
		time.Sleep(5 * time.Millisecond)
	}
}

// TestNotifyDeliversWithoutID proves that Notify sends a JSON-RPC notification
// without an id field.
func TestNotifyDeliversWithoutID(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	c := NewClient(clientSide)
	t.Cleanup(func() { _ = c.Close() })

	gotCh := make(chan []byte, 1)
	go func() {
		msg, err := serverSide.ReadMessage()
		if err == nil {
			gotCh <- msg
		}
	}()

	if err := c.Notify(t.Context(), "client.ready", map[string]string{"v": "1"}); err != nil {
		t.Fatalf("Notify: %v", err)
	}
	raw := <-gotCh
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if _, hasID := m["id"]; hasID {
		t.Fatalf("notification unexpectedly contained id: %s", string(raw))
	}
	if m["method"] != "client.ready" {
		t.Fatalf("method = %v, want client.ready", m["method"])
	}
}

// --- Compiled & tested example: typed SDK over an invented daemon protocol ---

// errSessionNotFound is the domain sentinel mapped from server data.kind.
var errSessionNotFound = errors.New("taskd: session not found")

// IncompatibleDaemonError reports that the local daemon is too old or missing
// a required feature, telling the user what to install or upgrade.
type IncompatibleDaemonError struct {
	// DaemonVersion is the protocol version reported by the daemon.
	DaemonVersion int
	// MinVersion is the minimum protocol version required by the SDK.
	MinVersion int
	// MissingFeatures lists required features not advertised by the daemon.
	MissingFeatures []string
	// UpgradeHint tells the user how to install or upgrade the daemon.
	UpgradeHint string
}

// Error implements the error interface.
func (e *IncompatibleDaemonError) Error() string {
	if e.DaemonVersion < e.MinVersion {
		return fmt.Sprintf("taskd: daemon protocol v%d is older than required v%d (%s)", e.DaemonVersion, e.MinVersion, e.UpgradeHint)
	}
	return fmt.Sprintf("taskd: daemon is missing required features %v (%s)", e.MissingFeatures, e.UpgradeHint)
}

// taskdSession is a domain entity returned by the invented taskd protocol.
type taskdSession struct {
	// ID uniquely identifies the session.
	ID string `json:"id"`
	// Name is the human-readable session label.
	Name string `json:"name"`
}

// taskdSessionsService exposes typed session operations without exposing Call.
type taskdSessionsService struct {
	// rpc is the unexported JSON-RPC client.
	rpc *Client
}

// List returns all active sessions from the daemon.
func (s *taskdSessionsService) List(ctx context.Context) ([]taskdSession, error) {
	var out struct {
		Sessions []taskdSession `json:"sessions"`
	}
	if err := s.rpc.Call(ctx, "sessions.list", nil, &out); err != nil {
		return nil, mapTaskdError(err)
	}
	return out.Sessions, nil
}

// Get retrieves a single session by id, mapping data.kind=="not_found" to
// errSessionNotFound.
func (s *taskdSessionsService) Get(ctx context.Context, id string) (taskdSession, error) {
	var out taskdSession
	if err := s.rpc.Call(ctx, "sessions.get", map[string]string{"id": id}, &out); err != nil {
		return taskdSession{}, mapTaskdError(err)
	}
	return out, nil
}

// mapTaskdError translates stable server error kinds into domain sentinels.
func mapTaskdError(err error) error {
	var rpcErr *RPCError
	if errors.As(err, &rpcErr) {
		if kind, ok := rpcErr.DataField("kind"); ok && kind == "not_found" {
			return fmt.Errorf("%w: %w", errSessionNotFound, err)
		}
	}
	return err
}

// taskdClient is an example typed SDK built over jsonrpc.Client. Call is never
// exposed to SDK consumers.
type taskdClient struct {
	// rpc is kept unexported so consumers only use typed service methods.
	rpc *Client
	// Sessions groups session operations.
	Sessions *taskdSessionsService
}

// newTaskdClient performs the daemon.hello handshake, validates protocol
// version and required features, and returns a typed taskdClient.
func newTaskdClient(ctx context.Context, conn Conn, minVersion int, requiredFeatures []string) (*taskdClient, error) {
	rpc := NewClient(conn)
	var hello struct {
		ProtocolVersion int      `json:"protocol_version"`
		Features        []string `json:"features"`
	}
	if err := rpc.Call(ctx, "daemon.hello", nil, &hello); err != nil {
		_ = rpc.Close()
		return nil, err
	}
	var missing []string
	for _, feat := range requiredFeatures {
		if !slices.Contains(hello.Features, feat) {
			missing = append(missing, feat)
		}
	}
	if hello.ProtocolVersion < minVersion || len(missing) > 0 {
		_ = rpc.Close()
		return nil, &IncompatibleDaemonError{
			DaemonVersion:   hello.ProtocolVersion,
			MinVersion:      minVersion,
			MissingFeatures: missing,
			UpgradeHint:     "install or upgrade taskd >= 2.0 from https://taskd.example/install",
		}
	}
	return &taskdClient{
		rpc:      rpc,
		Sessions: &taskdSessionsService{rpc: rpc},
	}, nil
}

// Close closes the underlying RPC client.
func (c *taskdClient) Close() error {
	return c.rpc.Close()
}

// TestPreWriteErrorKeepsConnectionAlive proves that a pre-write error
// implementing ConnectionIntact() == true fails only the offending Call or
// Notify while keeping the connection alive for in-flight and subsequent calls.
func TestPreWriteErrorKeepsConnectionAlive(t *testing.T) {
	t.Parallel()
	errTooLarge := errors.New("too large")
	clientPipe, serverSide := newPipePair()
	lconn := &limitedPipeConn{pipeConn: clientPipe, maxBytes: 128, errTooLarge: errTooLarge}
	c := NewClient(lconn)
	t.Cleanup(func() { _ = c.Close() })

	releaseFirst := make(chan struct{})
	firstReceived := make(chan struct{})
	go func() {
		for {
			raw, err := serverSide.ReadMessage()
			if err != nil {
				return
			}
			var env testEnvelope
			_ = json.Unmarshal(raw, &env)
			switch env.Method {
			case "slow":
				idStr := string(env.ID)
				close(firstReceived)
				go func() {
					<-releaseFirst
					_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":"slow-ok"}`, idStr)))
				}()
			case "fast":
				_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":"fast-ok"}`, string(env.ID))))
			}
		}
	}()

	slowDone := make(chan error, 1)
	var slowRes string
	go func() {
		slowDone <- c.Call(t.Context(), "slow", nil, &slowRes)
	}()
	<-firstReceived

	// Oversized Call and Notify fail with errTooLarge without killing slow.
	big := strings.Repeat("x", 300)
	if err := c.Call(t.Context(), "big.call", big, nil); !errors.Is(err, errTooLarge) {
		t.Fatalf("oversized Call err = %v, want errTooLarge", err)
	}
	if err := c.Notify(t.Context(), "big.notify", big); !errors.Is(err, errTooLarge) {
		t.Fatalf("oversized Notify err = %v, want errTooLarge", err)
	}

	// Both the subsequent call and the in-flight call must succeed.
	var fastRes string
	if err := c.Call(t.Context(), "fast", nil, &fastRes); err != nil || fastRes != "fast-ok" {
		t.Fatalf("fast Call = (%q, %v), want (fast-ok, nil)", fastRes, err)
	}
	close(releaseFirst)
	if err := <-slowDone; err != nil || slowRes != "slow-ok" {
		t.Fatalf("slow Call = (%q, %v), want (slow-ok, nil)", slowRes, err)
	}
}

// TestMalformedResponsesBatchAndUnreadable proves that malformed error
// responses with a known id return ErrInvalidResponse with a snippet instead
// of hanging, batch array responses resolve each item, and unreadable messages
// without an id increment MalformedMessages and invoke the hook.
func TestMalformedResponsesBatchAndUnreadable(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	malformedCh := make(chan error, 2)
	c := NewClient(clientSide, WithMalformedMessageHandler(func(_ []byte, err error) {
		malformedCh <- err
	}))
	t.Cleanup(func() { _ = c.Close() })

	go func() {
		// Read 4 calls keyed by method so goroutine scheduling order does not matter.
		ids := make(map[string]string, 4)
		for range 4 {
			raw, err := serverSide.ReadMessage()
			if err != nil {
				return
			}
			var env testEnvelope
			_ = json.Unmarshal(raw, &env)
			ids[env.Method] = string(env.ID)
		}
		_ = serverSide.WriteMessage([]byte(`{not valid json`))
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"error":{"code":"bad","message":"x"}}`, ids["m1"])))
		_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"error":"plain text error"}`, ids["m2"])))
		batch := fmt.Sprintf(`[{"jsonrpc":"2.0","id":%s,"result":"b1"},{"jsonrpc":"2.0","id":%s,"result":"b2"}]`, ids["m3"], ids["m4"])
		_ = serverSide.WriteMessage([]byte(batch))
	}()

	err1Ch := make(chan error, 1)
	err2Ch := make(chan error, 1)
	res3Ch := make(chan string, 1)
	res4Ch := make(chan string, 1)
	go func() { err1Ch <- c.Call(t.Context(), "m1", nil, nil) }()
	go func() { err2Ch <- c.Call(t.Context(), "m2", nil, nil) }()
	go func() {
		var s string
		if err := c.Call(t.Context(), "m3", nil, &s); err == nil {
			res3Ch <- s
		}
	}()
	go func() {
		var s string
		if err := c.Call(t.Context(), "m4", nil, &s); err == nil {
			res4Ch <- s
		}
	}()

	if err := <-err1Ch; !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("string error.code err = %v, want ErrInvalidResponse", err)
	}
	if err := <-err2Ch; !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("string error err = %v, want ErrInvalidResponse", err)
	}
	got3, got4 := <-res3Ch, <-res4Ch
	if (got3 != "b1" && got3 != "b2") || (got4 != "b1" && got4 != "b2") || got3 == got4 {
		t.Fatalf("batch results = (%q, %q), want b1 and b2", got3, got4)
	}
	select {
	case merr := <-malformedCh:
		if merr == nil {
			t.Fatal("malformed message handler received nil error")
		}
	case <-time.After(time.Second):
		t.Fatal("malformed message handler was not called")
	}
	if c.MalformedMessages() != 1 {
		t.Fatalf("MalformedMessages() = %d, want 1", c.MalformedMessages())
	}
}

// TestResponseMissingResultAndErrorVsNullResult proves that a response lacking
// both result and error returns ErrInvalidResponse, while result: null
// succeeds.
func TestResponseMissingResultAndErrorVsNullResult(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	c := NewClient(clientSide)
	t.Cleanup(func() { _ = c.Close() })

	go func() {
		for range 2 {
			raw, err := serverSide.ReadMessage()
			if err != nil {
				return
			}
			var env testEnvelope
			_ = json.Unmarshal(raw, &env)
			if env.Method == "empty" {
				_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s}`, string(env.ID))))
			} else {
				_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":null}`, string(env.ID))))
			}
		}
	}()

	var out string
	if err := c.Call(t.Context(), "empty", nil, &out); !errors.Is(err, ErrInvalidResponse) {
		t.Fatalf("empty response err = %v, want ErrInvalidResponse", err)
	}
	if err := c.Call(t.Context(), "nullres", nil, &out); err != nil {
		t.Fatalf("result:null err = %v, want nil", err)
	}
}

// TestServerRequestLimitDoesNotBlockResponsesOrNestedCall proves over
// unbuffered net.Pipe that hitting the concurrent server-request limit returns
// CodeServerBusy without stalling RPC responses, and that a server-request
// handler can invoke c.Call on the same client without deadlocking.
func TestServerRequestLimitDoesNotBlockResponsesOrNestedCall(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	release := make(chan struct{})
	started := make(chan struct{}, 2)

	var c *Client
	c = NewClient(clientSide,
		WithMaxServerRequests(2),
		WithServerRequestHandler(func(ctx context.Context, method string, _ json.RawMessage) (any, error) {
			if method == "srv.nested" {
				var nested string
				if err := c.Call(ctx, "back.ping", nil, &nested); err != nil {
					return nil, err
				}
				return nested, nil
			}
			started <- struct{}{}
			select {
			case <-release:
				return "done", nil
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}),
	)
	t.Cleanup(func() { _ = c.Close() })

	// Server loop handles both client calls and reads server-request responses.
	busyCh := make(chan *RPCError, 1)
	heldDoneCh := make(chan struct{}, 2)
	nestedRespCh := make(chan string, 1)
	go func() {
		for {
			raw, err := serverSide.ReadMessage()
			if err != nil {
				return
			}
			var env testEnvelope
			_ = json.Unmarshal(raw, &env)
			switch env.Method {
			case "ping":
				_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":"pong"}`, string(env.ID))))
			case "back.ping":
				_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":"nested-ok"}`, string(env.ID))))
			case "":
				if env.Error != nil && env.Error.Code == CodeServerBusy {
					busyCh <- env.Error
				}
				if string(env.ID) == "10" || string(env.ID) == "11" {
					heldDoneCh <- struct{}{}
				}
				if string(env.ID) == `"n1"` {
					var s string
					_ = json.Unmarshal(env.Result, &s)
					nestedRespCh <- s
				}
			}
		}
	}()

	// Fill the 2 handler slots.
	_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":10,"method":"srv.hold"}`))
	_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":11,"method":"srv.hold"}`))
	<-started
	<-started

	// 3rd request exceeds limit -> must receive CodeServerBusy without blocking.
	_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":12,"method":"srv.hold"}`))
	select {
	case berr := <-busyCh:
		if berr.Code != CodeServerBusy {
			t.Fatalf("busy code = %d, want %d", berr.Code, CodeServerBusy)
		}
	case <-time.After(time.Second):
		t.Fatal("did not receive CodeServerBusy for excess server request")
	}

	// Client ping must still succeed while both server handlers are blocked.
	var pong string
	if err := c.Call(t.Context(), "ping", nil, &pong); err != nil || pong != "pong" {
		t.Fatalf("Call(ping) while server handlers full = (%q, %v), want (pong, nil)", pong, err)
	}

	// Release blocked handlers and wait for both slots to free, then verify nested c.Call.
	close(release)
	<-heldDoneCh
	<-heldDoneCh
	_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":"n1","method":"srv.nested"}`))
	select {
	case got := <-nestedRespCh:
		if got != "nested-ok" {
			t.Fatalf("nested handler result = %q, want nested-ok", got)
		}
	case <-time.After(time.Second):
		t.Fatal("nested Call inside server handler deadlocked")
	}
}

// TestServerHandlerUnmarshalableResultAndPanic proves that an unmarshalable
// handler result (math.NaN) and a panicking handler both return -32603 to the
// server without crashing the client.
func TestServerHandlerUnmarshalableResultAndPanic(t *testing.T) {
	t.Parallel()
	clientSide, serverSide := newPipePair()
	c := NewClient(clientSide, WithServerRequestHandler(func(_ context.Context, method string, _ json.RawMessage) (any, error) {
		switch method {
		case "bad.json":
			return math.NaN(), nil
		case "boom":
			panic("handler exploded")
		default:
			return "ok", nil
		}
	}))
	t.Cleanup(func() { _ = c.Close() })

	for _, tc := range []struct {
		id     string
		method string
	}{
		{id: `"u1"`, method: "bad.json"},
		{id: `"p1"`, method: "boom"},
	} {
		if err := serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"method":%q}`, tc.id, tc.method))); err != nil {
			t.Fatalf("WriteMessage(%s): %v", tc.method, err)
		}
		raw, err := serverSide.ReadMessage()
		if err != nil {
			t.Fatalf("ReadMessage(%s): %v", tc.method, err)
		}
		var resp testEnvelope
		if err := json.Unmarshal(raw, &resp); err != nil {
			t.Fatalf("Unmarshal(%s): %v", tc.method, err)
		}
		if resp.Error == nil || resp.Error.Code != CodeInternalError {
			t.Fatalf("%s response = %s, want CodeInternalError (-32603)", tc.method, string(raw))
		}
	}
}

// TestCloseWithStubbornHandlerAndSelfClose proves that Close returns within
// HandlerCloseTimeout even when a server-request handler ignores its context
// or calls Close from within itself.
func TestCloseWithStubbornHandlerAndSelfClose(t *testing.T) {
	t.Parallel()

	t.Run("stubborn-handler", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		entered := make(chan struct{})
		release := make(chan struct{})
		t.Cleanup(func() { close(release) })

		c := NewClient(clientSide,
			WithHandlerCloseTimeout(40*time.Millisecond),
			WithServerRequestHandler(func(context.Context, string, json.RawMessage) (any, error) {
				close(entered)
				<-release // Deliberately ignores ctx.
				return nil, nil
			}),
		)

		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":1,"method":"stubborn"}`))
		<-entered

		start := time.Now()
		_ = c.Close()
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("Close took %v with stubborn handler, want bounded timeout", elapsed)
		}
	})

	t.Run("self-close-from-handler", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		closedCh := make(chan struct{})

		var c *Client
		c = NewClient(clientSide,
			WithHandlerCloseTimeout(40*time.Millisecond),
			WithServerRequestHandler(func(context.Context, string, json.RawMessage) (any, error) {
				_ = c.Close()
				close(closedCh)
				return nil, nil
			}),
		)

		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":1,"method":"self.close"}`))
		select {
		case <-closedCh:
		case <-time.After(time.Second):
			t.Fatal("Close deadlocked when called from inside server request handler")
		}
	})
}

// TestCloseInsideReadLoopHooks proves that calling Close from inside
// WithProtocolErrorHandler, WithMalformedMessageHandler, or
// WithOnNotificationDropped never deadlocks ioWG.Wait.
func TestCloseInsideReadLoopHooks(t *testing.T) {
	t.Parallel()

	t.Run("protocol-error-handler", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		done := make(chan struct{})
		var c *Client
		c = NewClient(clientSide,
			WithHandlerCloseTimeout(40*time.Millisecond),
			WithProtocolErrorHandler(func(*RPCError) {
				_ = c.Close()
				close(done)
			}),
		)
		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"parse"}}`))
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Close deadlocked inside WithProtocolErrorHandler")
		}
	})

	t.Run("malformed-message-handler", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		done := make(chan struct{})
		var c *Client
		c = NewClient(clientSide,
			WithHandlerCloseTimeout(40*time.Millisecond),
			WithMalformedMessageHandler(func([]byte, error) {
				_ = c.Close()
				close(done)
			}),
		)
		_ = serverSide.WriteMessage([]byte(`{not-json`))
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Close deadlocked inside WithMalformedMessageHandler")
		}
	})

	t.Run("notification-dropped-handler", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		done := make(chan struct{})
		var c *Client
		c = NewClient(clientSide,
			WithNotificationBuffer(1),
			WithHandlerCloseTimeout(40*time.Millisecond),
			WithOnNotificationDropped(func(string) {
				_ = c.Close()
				close(done)
			}),
		)
		// First fills the buffer; second triggers drop hook.
		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","method":"evt","params":1}`))
		_ = serverSide.WriteMessage([]byte(`{"jsonrpc":"2.0","method":"evt","params":2}`))
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Close deadlocked inside WithOnNotificationDropped")
		}
	})
}

// TestTypedSDKExampleWithHandshake proves the invented-protocol SDK pattern:
// startup version/feature handshake with actionable upgrade error, typed
// Sessions.List and Sessions.Get without exposing Call, and data.kind mapping.
func TestTypedSDKExampleWithHandshake(t *testing.T) {
	t.Parallel()

	t.Run("compatible-daemon", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		go func() {
			for {
				raw, err := serverSide.ReadMessage()
				if err != nil {
					return
				}
				var env testEnvelope
				_ = json.Unmarshal(raw, &env)
				switch env.Method {
				case "daemon.hello":
					_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"protocol_version":2,"features":["sessions","watch"]}}`, string(env.ID))))
				case "sessions.list":
					_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"sessions":[{"id":"s1","name":"build"}]}}`, string(env.ID))))
				case "sessions.get":
					_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"error":{"code":-32004,"message":"session not found","data":{"kind":"not_found"}}}`, string(env.ID))))
				}
			}
		}()

		sdk, err := newTaskdClient(t.Context(), clientSide, 2, []string{"sessions"})
		if err != nil {
			t.Fatalf("newTaskdClient: %v", err)
		}
		defer func() { _ = sdk.Close() }()

		list, err := sdk.Sessions.List(t.Context())
		if err != nil || len(list) != 1 || list[0].ID != "s1" {
			t.Fatalf("Sessions.List = (%+v, %v), want [s1]", list, err)
		}
		if _, err := sdk.Sessions.Get(t.Context(), "missing"); !errors.Is(err, errSessionNotFound) {
			t.Fatalf("Sessions.Get(missing) err = %v, want errSessionNotFound", err)
		}
	})

	t.Run("incompatible-daemon", func(t *testing.T) {
		t.Parallel()
		clientSide, serverSide := newPipePair()
		go func() {
			raw, err := serverSide.ReadMessage()
			if err != nil {
				return
			}
			var env testEnvelope
			_ = json.Unmarshal(raw, &env)
			_ = serverSide.WriteMessage([]byte(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"protocol_version":1,"features":["sessions"]}}`, string(env.ID))))
		}()

		_, err := newTaskdClient(t.Context(), clientSide, 2, []string{"sessions", "watch"})
		var inc *IncompatibleDaemonError
		if !errors.As(err, &inc) {
			t.Fatalf("err = %v, want *IncompatibleDaemonError", err)
		}
		if inc.DaemonVersion != 1 || len(inc.MissingFeatures) != 1 || inc.MissingFeatures[0] != "watch" {
			t.Fatalf("unexpected IncompatibleDaemonError: %+v", inc)
		}
	})
}
