package herdrcore

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/jsonrpc"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/transport"
)

// fakeFramedUploadServer simulates herdr-core's strict framed-mode upload
// behavior over net.Pipe:
//   - rejects terminal.put_begin/put_chunk/put_finish/put_abort in plain mode
//     with data.kind = "needs_framed";
//   - switches to binary framed mode after hello{framed: true};
//   - tracks per-connection active transfers and discards them automatically
//     when the framed connection closes before put_finish.
type fakeFramedUploadServer struct {
	// t is the owning test.
	t testing.TB

	// mu guards transfers, finishedFiles, abortCount, discardedCount, and hooks.
	mu sync.Mutex
	// finishedFiles maps transfer ID to completed raw payload bytes.
	finishedFiles map[string][]byte
	// abortCount counts explicit terminal.put_abort calls.
	abortCount int
	// discardedCount counts unfinished transfers discarded on connection close.
	discardedCount int
	// refuseFramed causes hello to reply framed: false.
	refuseFramed bool
	// stallOnMethod freezes reading/writing when that method is received.
	stallOnMethod string
	// overrideBeginResult replaces the normal put_begin result when non-nil.
	overrideBeginResult func(transfer string) (any, *fakeRPCError)
	// failChunkErr injects an error on terminal.put_chunk when non-nil.
	failChunkErr *fakeRPCError
	// onChunk runs before answering terminal.put_chunk when non-nil.
	onChunk func()
	// activeTransfers tracks transfers currently open on live connections.
	activeTransfers map[string]*fakeTransferState
}

// fakeRPCError represents a JSON-RPC error returned by fakeFramedUploadServer.
type fakeRPCError struct {
	// Code is the JSON-RPC error code.
	Code int `json:"code"`
	// Message is the human-readable error message.
	Message string `json:"message"`
	// Data holds data.kind.
	Data map[string]string `json:"data,omitempty"`
}

// fakeTransferState holds an in-progress upload bound to one framed connection.
type fakeTransferState struct {
	// transfer is the transfer identifier.
	transfer string
	// name is the target file name.
	name string
	// totalBytes is the declared total byte count.
	totalBytes uint64
	// data accumulates uploaded bytes.
	data []byte
}

// newFakeFramedUploadServer creates a new strict framed upload fake server.
func newFakeFramedUploadServer(t testing.TB) *fakeFramedUploadServer {
	t.Helper()
	return &fakeFramedUploadServer{
		t:               t,
		finishedFiles:   make(map[string][]byte),
		activeTransfers: make(map[string]*fakeTransferState),
	}
}

// dial returns a net.Pipe client connection served by s.
func (s *fakeFramedUploadServer) dial(_ context.Context) (net.Conn, error) {
	clientConn, serverConn := net.Pipe()
	go s.serveConn(serverConn)
	return clientConn, nil
}

// serveConn serves one connection starting in plain mode and optionally
// upgrading to binary framed mode after hello{framed: true}.
func (s *fakeFramedUploadServer) serveConn(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	br := bufio.NewReader(conn)
	framed := false
	connTransfers := make(map[string]struct{})
	defer func() {
		// Per herdr-core protocol, any unfinished transfer is discarded when
		// its framed connection closes.
		s.mu.Lock()
		for tid := range connTransfers {
			if _, stillActive := s.activeTransfers[tid]; stillActive {
				delete(s.activeTransfers, tid)
				s.discardedCount++
			}
		}
		s.mu.Unlock()
	}()

	for {
		var payload []byte
		if !framed {
			line, err := readBoundedPlainLine(br, MaxAttachFrameBytes)
			if err != nil {
				return
			}
			payload = line
		} else {
			ch, kind, body, err := readBinaryFrame(br, MaxAttachFrameBytes)
			if err != nil {
				return
			}
			if ch != 0 || kind != FrameData {
				continue
			}
			payload = body
		}

		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal(payload, &req); err != nil {
			return
		}

		s.mu.Lock()
		stall := s.stallOnMethod == req.Method
		s.mu.Unlock()
		if stall {
			// Simulate a core that stops reading and responding until conn closes.
			buf := make([]byte, 1)
			for {
				if _, err := conn.Read(buf); err != nil {
					return
				}
			}
		}

		res, rpcErr, switchFramed := s.dispatch(req.Method, req.Params, framed, connTransfers)
		env := map[string]any{
			"jsonrpc": "2.0",
			"id":      req.ID,
		}
		if rpcErr != nil {
			env["error"] = rpcErr
		} else {
			env["result"] = res
		}
		replyBytes, _ := json.Marshal(env)
		if !framed {
			if err := writeFull(conn, append(replyBytes, '\n')); err != nil {
				return
			}
			if switchFramed {
				framed = true
			}
		} else {
			if err := writeBinaryFrame(conn, 0, FrameData, replyBytes); err != nil {
				return
			}
		}
	}
}

// dispatch handles one JSON-RPC request on fakeFramedUploadServer.
func (s *fakeFramedUploadServer) dispatch(method string, params json.RawMessage, framed bool, connTransfers map[string]struct{}) (any, *fakeRPCError, bool) {
	switch method {
	case "hello":
		var req struct {
			Framed bool `json:"framed"`
		}
		_ = json.Unmarshal(params, &req)
		s.mu.Lock()
		refuse := s.refuseFramed
		s.mu.Unlock()
		acceptFramed := req.Framed && !refuse
		return map[string]any{
			"generation": 1,
			"version":    "0.1.23",
			"core":       map[string]any{"id": "c1", "name": "box"},
			"framed":     acceptFramed,
			"methods":    []string{"hello", "terminal.put", "terminal.put_begin", "terminal.put_chunk", "terminal.put_finish", "terminal.put_abort"},
			"features":   []string{},
		}, nil, acceptFramed

	case "terminal.put_begin":
		if !framed {
			return nil, &fakeRPCError{Code: -32000, Message: "needs framed mode", Data: map[string]string{"kind": "needs_framed"}}, false
		}
		var req struct {
			Name     string `json:"name"`
			Transfer string `json:"transfer"`
			Bytes    uint64 `json:"bytes"`
		}
		_ = json.Unmarshal(params, &req)
		s.mu.Lock()
		override := s.overrideBeginResult
		s.activeTransfers[req.Transfer] = &fakeTransferState{
			transfer:   req.Transfer,
			name:       req.Name,
			totalBytes: req.Bytes,
		}
		connTransfers[req.Transfer] = struct{}{}
		s.mu.Unlock()
		if override != nil {
			res, err := override(req.Transfer)
			return res, err, false
		}
		return map[string]any{"transfer": req.Transfer}, nil, false

	case "terminal.put_chunk":
		if !framed {
			return nil, &fakeRPCError{Code: -32000, Message: "needs framed mode", Data: map[string]string{"kind": "needs_framed"}}, false
		}
		s.mu.Lock()
		onChunk := s.onChunk
		failErr := s.failChunkErr
		s.mu.Unlock()
		if onChunk != nil {
			onChunk()
		}
		if failErr != nil {
			return nil, failErr, false
		}
		var req struct {
			Transfer string `json:"transfer"`
			Offset   uint64 `json:"offset"`
			Data     string `json:"data"`
		}
		_ = json.Unmarshal(params, &req)
		raw, _ := base64.StdEncoding.DecodeString(req.Data)
		s.mu.Lock()
		defer s.mu.Unlock()
		st, ok := s.activeTransfers[req.Transfer]
		if !ok {
			return nil, &fakeRPCError{Code: -32000, Message: "transfer not found", Data: map[string]string{"kind": "not_found"}}, false
		}
		if req.Offset != uint64(len(st.data)) {
			return nil, &fakeRPCError{Code: -32602, Message: "offset mismatch", Data: map[string]string{"kind": "invalid_params"}}, false
		}
		st.data = append(st.data, raw...)
		return map[string]any{"bytes": len(st.data)}, nil, false

	case "terminal.put_finish":
		if !framed {
			return nil, &fakeRPCError{Code: -32000, Message: "needs framed mode", Data: map[string]string{"kind": "needs_framed"}}, false
		}
		var req struct {
			Transfer string `json:"transfer"`
		}
		_ = json.Unmarshal(params, &req)
		s.mu.Lock()
		defer s.mu.Unlock()
		st, ok := s.activeTransfers[req.Transfer]
		if !ok {
			return nil, &fakeRPCError{Code: -32000, Message: "transfer not found", Data: map[string]string{"kind": "not_found"}}, false
		}
		delete(s.activeTransfers, req.Transfer)
		delete(connTransfers, req.Transfer)
		s.finishedFiles[req.Transfer] = append([]byte(nil), st.data...)
		return map[string]any{"path": "/tmp/t1/" + st.name, "bytes": len(st.data)}, nil, false

	case "terminal.put_abort":
		if !framed {
			return nil, &fakeRPCError{Code: -32000, Message: "needs framed mode", Data: map[string]string{"kind": "needs_framed"}}, false
		}
		var req struct {
			Transfer string `json:"transfer"`
		}
		_ = json.Unmarshal(params, &req)
		s.mu.Lock()
		defer s.mu.Unlock()
		delete(s.activeTransfers, req.Transfer)
		delete(connTransfers, req.Transfer)
		s.abortCount++
		return map[string]any{}, nil, false

	default:
		return nil, &fakeRPCError{Code: -32601, Message: "method not found"}, false
	}
}

// TestFramedConnLifecycleAndUnblocking verifies framed upgrade, refused framed
// mode (ErrNeedsFramed), non-blocking Close when peer stalls, Client.Close
// cleanup, and immediate cancellation when ctx expires.
func TestFramedConnLifecycleAndUnblocking(t *testing.T) {
	t.Parallel()

	t.Run("refuses_plain_upload_methods_with_needs_framed", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		// Calling terminal.put_begin on the plain connection must fail with ErrNeedsFramed.
		var out PutBeginResult
		err = c.call(context.Background(), "terminal.put_begin", putBeginRequest{
			Terminal: "t1",
			Name:     "a.bin",
			Transfer: "0123456789abcdef",
			Bytes:    4,
		}, &out, true)
		if !errors.Is(err, ErrNeedsFramed) {
			t.Fatalf("plain terminal.put_begin error = %v, want ErrNeedsFramed", err)
		}
	})

	t.Run("refused_framed_upgrade_returns_needs_framed", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		srv.refuseFramed = true
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		if _, openErr := openFramedConn(context.Background(), c); !errors.Is(openErr, ErrNeedsFramed) {
			t.Fatalf("openFramedConn(refused) error = %v, want ErrNeedsFramed", openErr)
		}
	})

	t.Run("close_and_ctx_cancel_never_hang_when_peer_stalls", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		srv.stallOnMethod = "terminal.put_chunk"
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "stall.bin", 10, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Millisecond)
		defer cancel()
		_, err = up.WriteChunk(ctx, []byte("hello"))
		if !errors.Is(err, ErrUnknownOutcome) || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("stalled WriteChunk() error = %v, want ErrUnknownOutcome + DeadlineExceeded", err)
		}

		// Close must return immediately and server discards unfinished upload.
		done := make(chan struct{})
		go func() {
			_ = up.Close()
			close(done)
		}()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Upload.Close() blocked")
		}
	})

	t.Run("client_close_terminates_active_upload", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		srv.stallOnMethod = "terminal.put_chunk"
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "close.bin", 10, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}

		var gotErr atomic.Value
		done := make(chan struct{})
		go func() {
			_, callErr := up.WriteChunk(context.Background(), []byte("hello"))
			if callErr != nil {
				gotErr.Store(callErr)
			}
			close(done)
		}()
		time.Sleep(40 * time.Millisecond)
		_ = c.Close()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("Client.Close() did not unblock active Upload.WriteChunk")
		}
		callErr, _ := gotErr.Load().(error)
		if !errors.Is(callErr, ErrUnknownOutcome) || !errors.Is(callErr, ErrClosed) {
			t.Fatalf("WriteChunk after Client.Close error = %v, want ErrUnknownOutcome + ErrClosed", callErr)
		}
	})

	t.Run("oversized_outgoing_framed_request_is_not_unknown_outcome", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(
			WithDialFunc(srv.dial),
			WithMaxMessageBytes(256),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "small.bin", 512, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}
		t.Cleanup(func() { _ = up.Close() })

		_, err = up.WriteChunk(context.Background(), []byte(strings.Repeat("x", 300)))
		if !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("oversized WriteChunk() error = %v, want ErrMessageTooLarge", err)
		}
		if errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("oversized WriteChunk() refused before send must NOT be ErrUnknownOutcome: %v", err)
		}
	})
}

// TestFramedUploadNoContextLeak verifies that repeated framed RPC calls with
// context.Background() do not retain canceled linkCloseContext callbacks on
// Client.closeCtx.
func TestFramedUploadNoContextLeak(t *testing.T) {
	srv := newFakeFramedUploadServer(t)
	c, err := NewClient(WithDialFunc(srv.dial))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	t.Cleanup(func() { _ = c.Close() })

	up, err := c.Terminals.OpenUpload(context.Background(), "t1", "leak.bin", MaxPutBytes, nil)
	if err != nil {
		t.Fatalf("OpenUpload() error = %v", err)
	}
	t.Cleanup(func() { _ = up.Close() })

	for range 100 {
		if _, wErr := up.WriteChunk(context.Background(), []byte("x")); wErr != nil {
			t.Fatalf("warmup WriteChunk() error = %v", wErr)
		}
	}
	heapObjects := func() uint64 {
		runtime.GC()
		runtime.GC()
		var ms runtime.MemStats
		runtime.ReadMemStats(&ms)
		return ms.HeapObjects
	}
	before := heapObjects()
	const iterations = 2000
	for range iterations {
		if _, wErr := up.WriteChunk(context.Background(), []byte("x")); wErr != nil {
			t.Fatalf("WriteChunk() error = %v", wErr)
		}
	}
	after := heapObjects()
	runtime.KeepAlive(up)
	runtime.KeepAlive(c)

	// Before the fix, 2000 calls retained >10,000 objects on closeCtx.
	if after > before+1000 {
		t.Fatalf("retained heap objects grew from %d to %d (+%d) over %d calls; possible context leak",
			before, after, after-before, iterations)
	}
}

// TestFramedConnAndUploadEdgeCases covers framedConn.call validation, logging,
// error translation, and Upload/PutReader edge cases.
func TestFramedConnAndUploadEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("framed_call_validation_and_logging", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		var logBuf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
		c, err := NewClient(
			WithDialFunc(srv.dial),
			WithLogger(logger),
			WithMaxMessageBytes(4096),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		fc, err := openFramedConn(context.Background(), c)
		if err != nil {
			t.Fatalf("openFramedConn() error = %v", err)
		}
		defer func() { _ = fc.Close() }()

		// Nil context and canceled context fail before writing.
		//nolint:staticcheck // intentionally testing nil context rejection.
		if cErr := fc.call(nil, "terminal.put_abort", nil, nil, callOptions{}); !errors.Is(cErr, ErrInvalidParams) {
			t.Fatalf("fc.call(nil ctx) = %v, want ErrInvalidParams", cErr)
		}
		canceledCtx, cancel := context.WithCancel(context.Background())
		cancel()
		if cErr := fc.call(canceledCtx, "terminal.put_abort", nil, nil, callOptions{}); !errors.Is(cErr, context.Canceled) {
			t.Fatalf("fc.call(canceled) = %v, want context.Canceled", cErr)
		}

		// Oversized outgoing request fails locally without ErrUnknownOutcome.
		big := map[string]string{"data": strings.Repeat("a", 8192)}
		if cErr := fc.call(context.Background(), "terminal.put_chunk", big, nil, callOptions{mutating: true}); !errors.Is(cErr, ErrMessageTooLarge) || errors.Is(cErr, ErrUnknownOutcome) {
			t.Fatalf("fc.call(oversized) = %v, want ErrMessageTooLarge without ErrUnknownOutcome", cErr)
		}

		// Unknown transfer CoreError propagates cleanly and logs debug entry.
		if cErr := fc.call(context.Background(), "terminal.put_finish", putTransferRequest{Transfer: "0123456789abcdef"}, nil, callOptions{mutating: true}); !errors.Is(cErr, ErrNotFound) {
			t.Fatalf("fc.call(unknown transfer) = %v, want ErrNotFound", cErr)
		}
		if !strings.Contains(logBuf.String(), "herdrcore framed rpc") {
			t.Fatalf("expected debug log for framed rpc, got %q", logBuf.String())
		}

		// Closed framedConn returns ErrClosed.
		_ = fc.Close()
		if cErr := fc.call(context.Background(), "terminal.put_abort", nil, nil, callOptions{}); !errors.Is(cErr, ErrClosed) {
			t.Fatalf("fc.call(closed) = %v, want ErrClosed", cErr)
		}
	})

	t.Run("upload_method_edges_and_putreader_unknown_size", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		t.Cleanup(func() { _ = c.Close() })

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "edge.bin", 4, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}
		//nolint:staticcheck // intentionally testing nil context rejection.
		if _, wErr := up.WriteChunk(nil, []byte("a")); !errors.Is(wErr, ErrInvalidParams) {
			t.Fatalf("WriteChunk(nil ctx) = %v, want ErrInvalidParams", wErr)
		}
		if _, wErr := up.WriteChunk(context.Background(), make([]byte, MaxPutChunkBytes+1)); !errors.Is(wErr, ErrInvalidParams) {
			t.Fatalf("WriteChunk(>1MiB) = %v, want ErrInvalidParams", wErr)
		}
		//nolint:staticcheck // intentionally testing nil context rejection.
		if _, fErr := up.Finish(nil); !errors.Is(fErr, ErrInvalidParams) {
			t.Fatalf("Finish(nil ctx) = %v, want ErrInvalidParams", fErr)
		}
		//nolint:staticcheck // intentionally testing nil context rejection.
		if aErr := up.Abort(nil); !errors.Is(aErr, ErrInvalidParams) {
			t.Fatalf("Abort(nil ctx) = %v, want ErrInvalidParams", aErr)
		}
		if aErr := up.Abort(context.Background()); aErr != nil {
			t.Fatalf("Abort() error = %v", aErr)
		}
		if _, wErr := up.WriteChunk(context.Background(), []byte("a")); !errors.Is(wErr, ErrClosed) {
			t.Fatalf("WriteChunk(after Abort) = %v, want ErrClosed", wErr)
		}
		if _, fErr := up.Finish(context.Background()); !errors.Is(fErr, ErrClosed) {
			t.Fatalf("Finish(after Abort) = %v, want ErrClosed", fErr)
		}
		if aErr := up.Abort(context.Background()); aErr != nil {
			t.Fatalf("second Abort() = %v, want nil (idempotent)", aErr)
		}

		// PutReader with nil Size reads full reader and succeeds.
		res, err := c.Terminals.PutReader(context.Background(), "t1", "nosize.bin", bytes.NewReader([]byte("hello")), nil)
		if err != nil || res.Bytes != 5 {
			t.Fatalf("PutReader(nil Size) = %+v, %v", res, err)
		}

		// PutReader with nil Size exceeding MaxPutBytes fails locally.
		huge := io.LimitReader(bytes.NewReader(bytes.Repeat([]byte("z"), MaxPutBytes+10)), MaxPutBytes+10)
		if _, pErr := c.Terminals.PutReader(context.Background(), "t1", "too-big.bin", huge, nil); !errors.Is(pErr, ErrInvalidParams) {
			t.Fatalf("PutReader(nil Size > MaxPutBytes) = %v, want ErrInvalidParams", pErr)
		}

		// PutReader validation and error branches.
		//nolint:staticcheck // intentionally testing nil context rejection.
		if _, pErr := c.Terminals.PutReader(nil, "t1", "a.bin", bytes.NewReader(nil), nil); !errors.Is(pErr, ErrInvalidParams) {
			t.Fatalf("PutReader(nil ctx) = %v, want ErrInvalidParams", pErr)
		}
		if _, pErr := c.Terminals.PutReader(context.Background(), "", "a.bin", bytes.NewReader(nil), nil); !errors.Is(pErr, ErrInvalidParams) {
			t.Fatalf("PutReader(empty terminal) = %v, want ErrInvalidParams", pErr)
		}
		if _, pErr := c.Terminals.PutReader(context.Background(), "t1", "", bytes.NewReader(nil), nil); !errors.Is(pErr, ErrInvalidParams) {
			t.Fatalf("PutReader(empty name) = %v, want ErrInvalidParams", pErr)
		}
		tooLarge := uint64(MaxPutBytes + 1)
		if _, pErr := c.Terminals.PutReader(context.Background(), "t1", "a.bin", bytes.NewReader(nil), &PutReaderOptions{Size: &tooLarge}); !errors.Is(pErr, ErrInvalidParams) {
			t.Fatalf("PutReader(Size > MaxPutBytes) = %v, want ErrInvalidParams", pErr)
		}
		readFail := errors.New("disk read failed")
		if _, pErr := c.Terminals.PutReader(context.Background(), "t1", "a.bin", errReader{err: readFail}, nil); !errors.Is(pErr, readFail) {
			t.Fatalf("PutReader(nil Size read err) = %v, want readFail", pErr)
		}
		wantTen := uint64(10)
		if _, pErr := c.Terminals.PutReader(context.Background(), "t1", "a.bin", errReader{err: readFail}, &PutReaderOptions{Size: &wantTen}); !errors.Is(pErr, readFail) {
			t.Fatalf("PutReader(Size read err) = %v, want readFail", pErr)
		}
		if _, pErr := c.Terminals.PutReader(context.Background(), "t1", "a.bin", bytes.NewReader(nil), &PutReaderOptions{Size: &wantTen}); !errors.Is(pErr, ErrInvalidParams) {
			t.Fatalf("PutReader(EOF at 0) = %v, want ErrInvalidParams", pErr)
		}
		if _, pErr := c.Terminals.PutReader(context.Background(), "t1", "a.bin", bytes.NewReader([]byte("abc")), &PutReaderOptions{Size: &wantTen}); !errors.Is(pErr, ErrInvalidParams) {
			t.Fatalf("PutReader(short read) = %v, want ErrInvalidParams", pErr)
		}

		// Upload.WriteChunk with empty slice succeeds without advancing offset.
		up2, err := c.Terminals.OpenUpload(context.Background(), "t1", "empty-chunk.bin", 2, nil)
		if err != nil {
			t.Fatalf("OpenUpload(up2) error = %v", err)
		}
		if piece, wErr := up2.WriteChunk(context.Background(), nil); wErr != nil || piece.Bytes != 0 {
			t.Fatalf("WriteChunk(empty) = (%+v, %v)", piece, wErr)
		}
		if _, wErr := up2.WriteChunk(context.Background(), []byte("ok")); wErr != nil {
			t.Fatalf("WriteChunk('ok') error = %v", wErr)
		}
		if _, fErr := up2.Finish(context.Background()); fErr != nil {
			t.Fatalf("Finish(up2) error = %v", fErr)
		}
	})
}

// errReader is an io.Reader that always returns err.
type errReader struct {
	// err is returned by every Read call.
	err error
}

// Read always fails with r.err.
func (r errReader) Read([]byte) (int, error) {
	return 0, r.err
}

// TestSocketAndFramingHelpers verifies socket path helpers, framing helpers,
// and state directory resolution.
func TestSocketAndFramingHelpers(t *testing.T) {
	t.Run("state_dir_for_session", func(t *testing.T) {
		stateBase := t.TempDir()
		t.Setenv("XDG_STATE_HOME", stateBase)
		got, err := stateDirForSession("prod")
		want := filepath.Join(stateBase, "herdr-core", "prod")
		if err != nil || got != want {
			t.Fatalf("stateDirForSession(XDG_STATE_HOME) = (%q, %v), want %q", got, err, want)
		}
		t.Setenv("XDG_STATE_HOME", "")
		got2, err2 := stateDirForSession("default")
		wantSuffix := filepath.Join("herdr-core", "default")
		if err2 != nil || !strings.HasSuffix(got2, wantSuffix) {
			t.Fatalf("stateDirForSession(HOME fallback) = (%q, %v), want suffix %q", got2, err2, wantSuffix)
		}
	})

	t.Run("translate_dial_and_call_errors", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			in   error
			want error
		}{
			{transport.ErrSocketPathTooLong, ErrSocketPathTooLong},
			{transport.ErrSocketPermission, ErrSocketPermission},
			{transport.ErrSocketNotFound, ErrCoreNotRunning},
			{transport.ErrUnsupportedPlatform, ErrUnsupportedPlatform},
			{context.Canceled, context.Canceled},
		} {
			got := translateDialError(tc.in, "test")
			if !errors.Is(got, tc.want) {
				t.Errorf("translateDialError(%v) = %v, want %v", tc.in, got, tc.want)
			}
		}
		otherErr := errors.New("boom")
		if got := translateDialError(otherErr, "test"); !errors.Is(got, otherErr) {
			t.Errorf("translateDialError(other) = %v, want wrapped boom", got)
		}

		c, err := NewClient()
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = c.Close() }()

		for _, tc := range []struct {
			in       error
			mutating bool
			want     error
		}{
			{jsonrpc.ErrClosed, false, ErrClosed},
			{jsonrpc.ErrClosed, true, ErrUnknownOutcome},
			{jsonrpc.ErrConnectionLost, false, ErrConnectionLost},
			{jsonrpc.ErrConnectionLost, true, ErrUnknownOutcome},
			{transport.ErrMessageTooLarge, false, ErrMessageTooLarge},
			{context.DeadlineExceeded, true, ErrUnknownOutcome},
			{&jsonrpc.RPCError{Code: jsonrpc.CodeMethodNotFound, Message: "missing"}, false, ErrMethodNotSupported},
			{&jsonrpc.RPCError{Code: -32000, Message: "future", Data: json.RawMessage(`{"kind":"future_kind","hint":"try again"}`)}, false, &CoreError{}},
		} {
			got := c.translateCallError("terminal.run", tc.in, tc.mutating)
			if tc.want != nil {
				var ce *CoreError
				if errors.As(tc.want, &ce) {
					if !errors.As(got, &ce) || ce.Kind != "future_kind" {
						t.Errorf("translateCallError(future) = %v, want CoreError(future_kind)", got)
					}
					continue
				}
				if !errors.Is(got, tc.want) {
					t.Errorf("translateCallError(%v, mut=%v) = %v, want %v", tc.in, tc.mutating, got, tc.want)
				}
			}
		}

		// unixMilliToTime and validateSSHToken edge cases.
		if unixMilliToTime(0).Unix() != 0 {
			t.Fatal("unixMilliToTime(0) must be Unix epoch 0")
		}
		if unixMilliToTime(^uint64(0)).IsZero() {
			t.Fatal("unixMilliToTime(max) must not be zero")
		}
		for _, bad := range []string{"", "-host", "bad host", "bad\nhost"} {
			if err := validateSSHToken("target", bad); !errors.Is(err, ErrInvalidParams) {
				t.Errorf("validateSSHToken(%q) = %v, want ErrInvalidParams", bad, err)
			}
		}

		// checkHCConnectAutoStart branches.
		if err := checkHCConnectAutoStart(context.Background(), true, "", nil, nil); err != nil {
			t.Fatalf("checkHCConnectAutoStart(autoStart=true) = %v", err)
		}
		if err := checkHCConnectAutoStart(context.Background(), false, "/tmp/x.sock", nil, func(_ context.Context, _ string) bool {
			return true
		}); err != nil {
			t.Fatalf("checkHCConnectAutoStart(probe ok) = %v", err)
		}
		if err := checkHCConnectAutoStart(context.Background(), false, "", func(_ string) (string, error) {
			return "", ErrUnsupportedPlatform
		}, nil); !errors.Is(err, ErrCoreNotRunning) && !errors.Is(err, ErrUnsupportedPlatform) {
			t.Fatalf("checkHCConnectAutoStart(unsupported) = %v", err)
		}
		if err := checkHCConnectAutoStart(context.Background(), false, "/tmp/x.sock", nil, func(_ context.Context, _ string) bool {
			return false
		}); !errors.Is(err, ErrCoreNotRunning) {
			t.Fatalf("checkHCConnectAutoStart(not running) = %v", err)
		}

		// newEventQueue default size and drop policies.
		q := newEventQueue(0, OverflowDropNewest, nil)
		q.Close(nil)
		if _, _, ok := q.Pop(context.Background()); ok {
			t.Fatal("Pop on closed empty queue should return false")
		}

		// openFramedConn nil ctx, canceled ctx, dial error, and hello EOF.
		//nolint:staticcheck // intentionally testing nil context rejection.
		if _, fErr := openFramedConn(nil, c); !errors.Is(fErr, ErrInvalidParams) {
			t.Fatalf("openFramedConn(nil) = %v, want ErrInvalidParams", fErr)
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, fErr := openFramedConn(canceled, c); !errors.Is(fErr, context.Canceled) {
			t.Fatalf("openFramedConn(canceled) = %v, want context.Canceled", fErr)
		}
		badDialClient, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			return nil, ErrCoreNotRunning
		}))
		defer func() { _ = badDialClient.Close() }()
		if _, fErr := openFramedConn(context.Background(), badDialClient); !errors.Is(fErr, ErrCoreNotRunning) {
			t.Fatalf("openFramedConn(dial err) = %v, want ErrCoreNotRunning", fErr)
		}
		eofHelloClient, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				buf := make([]byte, 512)
				_, _ = sConn.Read(buf)
				_ = sConn.Close()
			}()
			return cConn, nil
		}))
		defer func() { _ = eofHelloClient.Close() }()
		if _, fErr := openFramedConn(context.Background(), eofHelloClient); !errors.Is(fErr, ErrConnectionLost) {
			t.Fatalf("openFramedConn(hello EOF) = %v, want ErrConnectionLost", fErr)
		}

		// validateTransferID length bounds and OpenUpload > MaxPutBytes.
		if vErr := validateTransferID("abcd"); !errors.Is(vErr, ErrInvalidParams) {
			t.Fatalf("validateTransferID(short) = %v, want ErrInvalidParams", vErr)
		}
		if _, oErr := c.Terminals.OpenUpload(context.Background(), "t1", "huge.bin", MaxPutBytes+1, nil); !errors.Is(oErr, ErrInvalidParams) {
			t.Fatalf("OpenUpload(>MaxPutBytes) = %v, want ErrInvalidParams", oErr)
		}

		// framedConn.call timeout via client timeout (callCtx.Err()) and connection drop.
		dropClient, _ := NewClient(
			WithTimeout(30*time.Millisecond),
			WithDialFunc(func(_ context.Context) (net.Conn, error) {
				cConn, sConn := net.Pipe()
				go func() {
					defer func() { _ = sConn.Close() }()
					br := bufio.NewReader(sConn)
					_, _ = br.ReadBytes('\n')
					_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":[],"features":[],"framed":true}}`+"\n")
					_, _, _, _ = readBinaryFrame(br, MaxAttachFrameBytes)
					// Drop immediately without replying.
				}()
				return cConn, nil
			}),
		)
		defer func() { _ = dropClient.Close() }()
		fcDrop, fErr := openFramedConn(context.Background(), dropClient)
		if fErr != nil {
			t.Fatalf("openFramedConn(dropClient) error = %v", fErr)
		}
		if cErr := fcDrop.call(context.Background(), "terminal.put_finish", nil, nil, callOptions{mutating: true}); !errors.Is(cErr, ErrUnknownOutcome) {
			t.Fatalf("fcDrop.call() = %v, want ErrUnknownOutcome", cErr)
		}

		// parsePlainNotification, jitteredBackoff, and readBoundedPlainLine edge cases.
		if _, ok, pErr := parsePlainNotification([]byte("   ")); pErr != nil || ok {
			t.Fatalf("parsePlainNotification(blank) = (%v, %v)", ok, pErr)
		}
		if _, ok, pErr := parsePlainNotification([]byte(`{"id":1,"result":{}}`)); pErr != nil || ok {
			t.Fatalf("parsePlainNotification(no method) = (%v, %v)", ok, pErr)
		}
		if _, _, pErr := parsePlainNotification([]byte(`{bad json`)); !errors.Is(pErr, ErrInvalidResponse) {
			t.Fatalf("parsePlainNotification(bad) = %v, want ErrInvalidResponse", pErr)
		}
		if n, ok, pErr := parsePlainNotification([]byte(`{"method":"heartbeat","params":{"seq":1}}`)); pErr != nil || !ok || n.Method != "heartbeat" {
			t.Fatalf("parsePlainNotification(ok) = (%+v, %v, %v)", n, ok, pErr)
		}
		if d := jitteredBackoff(10*time.Millisecond, time.Second); d <= 0 {
			t.Fatalf("jitteredBackoff(10ms, 1s) = %v", d)
		}
		if d := jitteredBackoff(0, time.Second); d != 0 {
			t.Fatalf("jitteredBackoff(0, 1s) = %v, want 0", d)
		}

		line, lErr := readBoundedPlainLine(bufio.NewReader(strings.NewReader("\n\r\n{\"ok\":1}\r\n")), 64)
		if lErr != nil || string(line) != `{"ok":1}` {
			t.Fatalf("readBoundedPlainLine() = (%q, %v)", string(line), lErr)
		}
		if _, lErr := readBoundedPlainLine(bufio.NewReader(strings.NewReader(strings.Repeat("a", 128)+"\n")), 32); !errors.Is(lErr, ErrMessageTooLarge) {
			t.Fatalf("readBoundedPlainLine(oversized) = %v, want ErrMessageTooLarge", lErr)
		}
	})

	t.Run("reconnectable_and_rpc_id_helpers", func(t *testing.T) {
		t.Parallel()
		if isReconnectableEventError(nil, true) {
			t.Fatal("nil must not be reconnectable")
		}
		if isReconnectableEventError(ErrClosed, true) || isReconnectableEventError(context.Canceled, true) {
			t.Fatal("ErrClosed and context.Canceled must not be reconnectable")
		}
		if isReconnectableEventError(ErrUnsupportedGeneration, true) || isReconnectableEventError(ErrMethodNotSupported, true) {
			t.Fatal("protocol version errors must not be reconnectable")
		}
		if !isReconnectableEventError(ErrConnectionLost, true) || !isReconnectableEventError(ErrCoreNotRunning, true) {
			t.Fatal("ErrConnectionLost and ErrCoreNotRunning must be reconnectable")
		}

		if !matchesRPCID(json.RawMessage("42"), 42) {
			t.Fatal("matchesRPCID(42, 42) = false")
		}
		if matchesRPCID(json.RawMessage(`"42"`), 42) || matchesRPCID(json.RawMessage("7"), 42) || matchesRPCID(nil, 42) {
			t.Fatal("matchesRPCID matched invalid/different ID")
		}
	})

	t.Run("framed_call_response_error_paths", func(t *testing.T) {
		t.Parallel()
		for _, tc := range []struct {
			name     string
			reply    string
			mutating bool
			validate func(json.RawMessage) error
			wantErr  error
		}{
			{
				name:    "null_result_read",
				reply:   `{"jsonrpc":"2.0","id":2,"result":null}`,
				wantErr: ErrInvalidResponse,
			},
			{
				name:     "null_result_mutating",
				reply:    `{"jsonrpc":"2.0","id":2,"result":null}`,
				mutating: true,
				wantErr:  ErrUnknownOutcome,
			},
			{
				name:     "bad_decode_mutating",
				reply:    `{"jsonrpc":"2.0","id":2,"result":"not-an-object"}`,
				mutating: true,
				wantErr:  ErrUnknownOutcome,
			},
			{
				name:     "validate_failed_mutating",
				reply:    `{"jsonrpc":"2.0","id":2,"result":{"ok":true}}`,
				mutating: true,
				validate: func(json.RawMessage) error { return errors.New("missing key") },
				wantErr:  ErrUnknownOutcome,
			},
			{
				name:     "oversized_response_mutating",
				reply:    `{"jsonrpc":"2.0","id":2,"result":{"big":"` + strings.Repeat("x", 5000) + `"}}`,
				mutating: true,
				wantErr:  ErrUnknownOutcome,
			},
		} {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()
				c, err := NewClient(
					WithMaxMessageBytes(1024),
					WithDialFunc(func(_ context.Context) (net.Conn, error) {
						cConn, sConn := net.Pipe()
						go func() {
							defer func() { _ = sConn.Close() }()
							br := bufio.NewReader(sConn)
							_, _ = br.ReadBytes('\n')
							_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":[],"features":[],"framed":true}}`+"\n")
							_, _, _, rErr := readBinaryFrame(br, MaxAttachFrameBytes)
							if rErr != nil {
								return
							}
							_ = writeBinaryFrame(sConn, 0, FrameData, []byte(tc.reply))
						}()
						return cConn, nil
					}),
				)
				if err != nil {
					t.Fatalf("NewClient() error = %v", err)
				}
				defer func() { _ = c.Close() }()

				fc, err := openFramedConn(context.Background(), c)
				if err != nil {
					t.Fatalf("openFramedConn() error = %v", err)
				}
				defer func() { _ = fc.Close() }()

				var out struct {
					OK bool `json:"ok"`
				}
				callErr := fc.call(context.Background(), "terminal.put_finish", nil, &out, callOptions{
					mutating:         tc.mutating,
					validateResponse: tc.validate,
				})
				if !errors.Is(callErr, tc.wantErr) {
					t.Fatalf("fc.call() = %v, want %v", callErr, tc.wantErr)
				}
			})
		}
	})

	t.Run("framed_acquire_turn_cancel_and_close", func(t *testing.T) {
		t.Parallel()
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = c.Close() }()

		fc, err := openFramedConn(context.Background(), c)
		if err != nil {
			t.Fatalf("openFramedConn() error = %v", err)
		}
		defer func() { _ = fc.Close() }()

		// Hold the turn token so acquireTurn must wait on ctx.Done() or closeCh.
		if err := fc.acquireTurn(context.Background()); err != nil {
			t.Fatalf("acquireTurn() error = %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if err := fc.acquireTurn(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("acquireTurn(canceled) = %v, want context.Canceled", err)
		}
		_ = fc.Close()
		if err := fc.acquireTurn(context.Background()); !errors.Is(err, ErrClosed) {
			t.Fatalf("acquireTurn(closed) = %v, want ErrClosed", err)
		}
		fc.releaseTurn()
	})
}

// TestFramedAndUploadEdgePaths verifies documents, exec, machines, terminals,
// socket, put, and framed connection edge behaviors.
func TestFramedAndUploadEdgePaths(t *testing.T) {
	t.Parallel()

	t.Run("validation_and_helpers", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient()
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = c.Close() }()

		ctx := context.Background()
		if _, dErr := c.Documents.Set(ctx, "d", make(chan int), 0, nil); !errors.Is(dErr, ErrInvalidParams) {
			t.Fatalf("Documents.Set(chan) = %v, want ErrInvalidParams", dErr)
		}
		neg := -time.Second
		if _, eErr := c.Machines.Exec(ctx, []string{"true"}, &ExecOptions{Timeout: &neg}); !errors.Is(eErr, ErrInvalidParams) {
			t.Fatalf("Machines.Exec(neg timeout) = %v, want ErrInvalidParams", eErr)
		}
		if _, mErr := c.Machines.Add(ctx, &MachineAddOptions{Target: new("box"), Session: new("../bad")}); !errors.Is(mErr, ErrInvalidParams) {
			t.Fatalf("Machines.Add(bad session) = %v, want ErrInvalidParams", mErr)
		}
		if _, rErr := c.Terminals.Run(ctx, &RunOptions{Timeout: &neg}); !errors.Is(rErr, ErrInvalidParams) {
			t.Fatalf("Terminals.Run(neg timeout) = %v, want ErrInvalidParams", rErr)
		}
		maxU64 := ^uint64(0)
		if d, ok := (Terminal{PasteGapMS: &maxU64}).PasteGap(); !ok || d != time.Duration(1<<63-1) {
			t.Fatalf("PasteGap(max) = (%v, %v)", d, ok)
		}
		if _, sErr := resolveSocketPathForSession("../bad"); !errors.Is(sErr, ErrInvalidParams) {
			t.Fatalf("resolveSocketPathForSession(bad) = %v, want ErrInvalidParams", sErr)
		}
		if vErr := validateTransferID(strings.Repeat("a", 65)); !errors.Is(vErr, ErrInvalidParams) {
			t.Fatalf("validateTransferID(65) = %v, want ErrInvalidParams", vErr)
		}
	})

	t.Run("exec_missing_stderr_and_put_empty_result", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				dec := json.NewDecoder(sConn)
				enc := json.NewEncoder(sConn)
				for {
					var req struct {
						ID     json.RawMessage `json:"id"`
						Method string          `json:"method"`
					}
					if dErr := dec.Decode(&req); dErr != nil {
						return
					}
					switch req.Method {
					case "hello":
						_ = enc.Encode(map[string]any{
							"jsonrpc": "2.0", "id": req.ID,
							"result": map[string]any{"generation": 1, "version": "0.1.23", "core": map[string]any{"id": "c", "name": "c"}, "methods": []string{}, "features": []string{}},
						})
					case "machine.exec":
						_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"stdout": ""}})
					case "terminal.put":
						_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{}})
					}
				}
			}()
			return cConn, nil
		}))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = c.Close() }()

		if _, eErr := c.Machines.Exec(context.Background(), []string{"true"}, nil); !errors.Is(eErr, ErrUnknownOutcome) {
			t.Fatalf("Machines.Exec(missing stderr) = %v, want ErrUnknownOutcome", eErr)
		}
		if _, pErr := c.Terminals.Put(context.Background(), "t1", "a.txt", []byte("x")); !errors.Is(pErr, ErrUnknownOutcome) {
			t.Fatalf("Terminals.Put({}) = %v, want ErrUnknownOutcome", pErr)
		}
	})

	t.Run("put_framed_response_mismatches_and_cancel", func(t *testing.T) {
		t.Parallel()
		// Helper to dial a framed server with a custom per-method reply map.
		newFramedClient := func(replies map[string]string) *Client {
			c, err := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
				cConn, sConn := net.Pipe()
				go func() {
					defer func() { _ = sConn.Close() }()
					br := bufio.NewReader(sConn)
					_, _ = br.ReadBytes('\n')
					_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":[],"features":[],"framed":true}}`+"\n")
					for {
						_, _, body, rErr := readBinaryFrame(br, MaxAttachFrameBytes)
						if rErr != nil {
							return
						}
						var req struct {
							ID     int64  `json:"id"`
							Method string `json:"method"`
						}
						_ = json.Unmarshal(body, &req)
						if raw, ok := replies[req.Method]; ok {
							msg := strings.ReplaceAll(raw, "$ID", string(mustMarshalID(req.ID)))
							_ = writeBinaryFrame(sConn, 0, FrameData, []byte(msg))
						}
					}
				}()
				return cConn, nil
			}))
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			t.Cleanup(func() { _ = c.Close() })
			return c
		}

		// put_begin returns CoreError -> OpenUpload and PutReader surface it.
		cBeginErr := newFramedClient(map[string]string{
			"terminal.put_begin": `{"jsonrpc":"2.0","id":$ID,"error":{"code":-32000,"message":"no term","data":{"kind":"not_found"}}}`,
		})
		if _, err := cBeginErr.Terminals.PutReader(context.Background(), "t1", "a.bin", bytes.NewReader([]byte("x")), nil); !errors.Is(err, ErrNotFound) {
			t.Fatalf("PutReader(begin err) = %v, want ErrNotFound", err)
		}

		// put_chunk returns wrong cumulative bytes -> ErrUnknownOutcome.
		tid := "0123456789abcdef"
		cWrongChunk := newFramedClient(map[string]string{
			"terminal.put_begin": `{"jsonrpc":"2.0","id":$ID,"result":{"transfer":"` + tid + `"}}`,
			"terminal.put_chunk": `{"jsonrpc":"2.0","id":$ID,"result":{"bytes":999}}`,
		})
		up, err := cWrongChunk.Terminals.OpenUpload(context.Background(), "t1", "a.bin", 4, &UploadOptions{TransferID: tid})
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}
		if _, wErr := up.WriteChunk(context.Background(), []byte("abcd")); !errors.Is(wErr, ErrInvalidResponse) {
			t.Fatalf("WriteChunk(wrong bytes) = %v, want ErrInvalidResponse", wErr)
		}
		_ = up.Close()

		// put_finish returns missing path -> ErrUnknownOutcome, and PutReader propagates Finish error.
		cBadFinish := newFramedClient(map[string]string{
			"terminal.put_begin":  `{"jsonrpc":"2.0","id":$ID,"result":{"transfer":"` + tid + `"}}`,
			"terminal.put_chunk":  `{"jsonrpc":"2.0","id":$ID,"result":{"bytes":4}}`,
			"terminal.put_finish": `{"jsonrpc":"2.0","id":$ID,"result":{"bytes":4}}`,
		})
		if _, pErr := cBadFinish.Terminals.PutReader(context.Background(), "t1", "a.bin", bytes.NewReader([]byte("abcd")), &PutReaderOptions{TransferID: tid}); !errors.Is(pErr, ErrUnknownOutcome) {
			t.Fatalf("PutReader(finish missing path) = %v, want ErrUnknownOutcome", pErr)
		}

		// put_finish returns wrong byte count -> ErrUnknownOutcome.
		cWrongFinishBytes := newFramedClient(map[string]string{
			"terminal.put_begin":  `{"jsonrpc":"2.0","id":$ID,"result":{"transfer":"` + tid + `"}}`,
			"terminal.put_chunk":  `{"jsonrpc":"2.0","id":$ID,"result":{"bytes":4}}`,
			"terminal.put_finish": `{"jsonrpc":"2.0","id":$ID,"result":{"path":"/p","bytes":99}}`,
		})
		if _, pErr := cWrongFinishBytes.Terminals.PutReader(context.Background(), "t1", "a.bin", bytes.NewReader([]byte("abcd")), &PutReaderOptions{TransferID: tid}); !errors.Is(pErr, ErrInvalidResponse) {
			t.Fatalf("PutReader(finish wrong bytes) = %v, want ErrInvalidResponse", pErr)
		}

		// put_abort returns CoreError -> Abort returns that CoreError.
		cAbortErr := newFramedClient(map[string]string{
			"terminal.put_begin": `{"jsonrpc":"2.0","id":$ID,"result":{"transfer":"` + tid + `"}}`,
			"terminal.put_abort": `{"jsonrpc":"2.0","id":$ID,"error":{"code":-32000,"message":"abort fail","data":{"kind":"unavailable"}}}`,
		})
		upA, err := cAbortErr.Terminals.OpenUpload(context.Background(), "t1", "a.bin", 4, &UploadOptions{TransferID: tid})
		if err != nil {
			t.Fatalf("OpenUpload(abort err) error = %v", err)
		}
		if aErr := upA.Abort(context.Background()); !errors.Is(aErr, ErrUnavailable) {
			t.Fatalf("Abort(server err) = %v, want ErrUnavailable", aErr)
		}
	})

	t.Run("open_framed_cancel_and_close_during_hello", func(t *testing.T) {
		t.Parallel()
		// Cancel ctx while peer stalls on hello.
		stallStarted := make(chan struct{})
		c1, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 512)
				_, _ = sConn.Read(buf)
				close(stallStarted)
				_, _ = io.Copy(io.Discard, sConn)
			}()
			return cConn, nil
		}))
		defer func() { _ = c1.Close() }()

		ctx, cancel := context.WithCancel(context.Background())
		go func() {
			<-stallStarted
			cancel()
		}()
		if _, err := openFramedConn(ctx, c1); !errors.Is(err, context.Canceled) {
			t.Fatalf("openFramedConn(cancel during hello) = %v, want context.Canceled", err)
		}

		// Client.Close while peer stalls on hello returns ErrClosed.
		stall2 := make(chan struct{})
		c2, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 512)
				_, _ = sConn.Read(buf)
				close(stall2)
				_, _ = io.Copy(io.Discard, sConn)
			}()
			return cConn, nil
		}))
		go func() {
			<-stall2
			_ = c2.Close()
		}()
		if _, err := openFramedConn(context.Background(), c2); !errors.Is(err, ErrClosed) {
			t.Fatalf("openFramedConn(close during hello) = %v, want ErrClosed", err)
		}
	})
}

// mustMarshalID encodes an int64 JSON-RPC id for test helper substitution.
func mustMarshalID(id int64) []byte {
	b, _ := json.Marshal(id)
	return b
}

// TestClientEventsAttachEdgePaths verifies client, event subscription, and
// attach session edge behaviors.
func TestClientEventsAttachEdgePaths(t *testing.T) {
	t.Parallel()

	t.Run("client_nil_ctx_track_closer_and_require_json_key", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient()
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		//nolint:staticcheck // intentionally testing nil context rejection.
		if hErr := c.Connect(nil); !errors.Is(hErr, ErrInvalidParams) {
			t.Fatalf("Connect(nil) = %v, want ErrInvalidParams", hErr)
		}
		//nolint:staticcheck // intentionally testing nil context rejection.
		if _, hErr := c.Hello(nil, nil); !errors.Is(hErr, ErrInvalidParams) {
			t.Fatalf("Hello(nil) = %v, want ErrInvalidParams", hErr)
		}
		if rErr := requireJSONKey(json.RawMessage(`"not-object"`), "id"); rErr == nil {
			t.Fatal("requireJSONKey on non-object should fail")
		}
		if rErr := requireJSONKey(json.RawMessage(`{"a":1}`), "b"); rErr == nil {
			t.Fatal("requireJSONKey on missing key should fail")
		}

		// trackCloser on closed client returns ErrClosed.
		_ = c.Close()
		if tErr := c.trackCloser(io.NopCloser(strings.NewReader(""))); !errors.Is(tErr, ErrClosed) {
			t.Fatalf("trackCloser(closed) = %v, want ErrClosed", tErr)
		}
	})

	t.Run("events_queue_overflow_and_backoff", func(t *testing.T) {
		t.Parallel()
		if d := jitteredBackoff(5*time.Second, time.Second); d > time.Second || d <= 0 {
			t.Fatalf("jitteredBackoff(5s, 1s) = %v, want (0, 1s]", d)
		}

		// OverflowDropOldest drops oldest non-critical event and invokes onDrop.
		var droppedOldest int
		qOld := newEventQueue(1, OverflowDropOldest, func(Event) { droppedOldest++ })
		qOld.Push(context.Background(), Event{Kind: EventKindChange, Seq: 1})
		qOld.Push(context.Background(), Event{Kind: EventKindChange, Seq: 2})
		ev, _, ok := qOld.Pop(context.Background())
		if !ok || ev.Seq != 2 || !ev.PossibleLoss || ev.DroppedBefore != 1 || droppedOldest != 1 {
			t.Fatalf("OverflowDropOldest = (%+v, ok=%v, dropped=%d)", ev, ok, droppedOldest)
		}
		qOld.Close(nil)

		// OverflowDropNewest drops newest non-critical event; popping while empty
		// emits EventKindDropped (events.go:1218) deterministically.
		var droppedNewest int
		qNew := newEventQueue(1, OverflowDropNewest, func(Event) { droppedNewest++ })
		qNew.Push(context.Background(), Event{Kind: EventKindChange, Seq: 10})
		qNew.Push(context.Background(), Event{Kind: EventKindChange, Seq: 11})
		ev1, _, ok := qNew.Pop(context.Background())
		if !ok || ev1.Seq != 10 || droppedNewest != 1 {
			t.Fatalf("OverflowDropNewest first = (%+v, ok=%v, dropped=%d)", ev1, ok, droppedNewest)
		}
		evDrop, _, ok := qNew.Pop(context.Background())
		if !ok || evDrop.Kind != EventKindDropped || !evDrop.PossibleLoss || evDrop.DroppedBefore != 1 {
			t.Fatalf("OverflowDropNewest synthetic drop = (%+v, ok=%v)", evDrop, ok)
		}
		// Pushing again after a drop attaches DroppedBefore onto the next event (events.go:1140).
		qNew.Push(context.Background(), Event{Kind: EventKindChange, Seq: 12})
		qNew.Push(context.Background(), Event{Kind: EventKindChange, Seq: 13})
		_, _, _ = qNew.Pop(context.Background())
		qNew.Push(context.Background(), Event{Kind: EventKindChange, Seq: 14})
		ev2, _, ok := qNew.Pop(context.Background())
		if !ok || ev2.Seq != 14 || !ev2.PossibleLoss || ev2.DroppedBefore != 1 {
			t.Fatalf("OverflowDropNewest attached drop = (%+v, ok=%v)", ev2, ok)
		}
		qNew.Close(nil)
	})

	t.Run("attach_marshal_and_raw_process_errors", func(t *testing.T) {
		t.Parallel()
		if _, mErr := marshalFramedRPCRequest(1, "m", make(chan int), 1024); mErr == nil {
			t.Fatal("marshalFramedRPCRequest(chan) should fail")
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, pErr := startRawProcessStream(canceled, "nonexistent-bin", nil, nil); !errors.Is(pErr, context.Canceled) {
			t.Fatalf("startRawProcessStream(canceled) = %v, want context.Canceled", pErr)
		}
		if _, pErr := startRawProcessStream(context.Background(), filepath.Join(t.TempDir(), "nonexistent-herdr-bin-xyz"), nil, nil); pErr == nil {
			t.Fatal("startRawProcessStream(missing binary) should fail")
		}

		// dialRawStream with unknown mode returns ErrInvalidParams.
		c, _ := NewClient()
		defer func() { _ = c.Close() }()
		c.cfg.mode = transportMode(99)
		if _, dErr := c.dialRawStream(context.Background()); !errors.Is(dErr, ErrInvalidParams) {
			t.Fatalf("dialRawStream(unknown mode) = %v, want ErrInvalidParams", dErr)
		}
	})

	t.Run("deterministic_upload_and_event_queue_branches", func(t *testing.T) {
		t.Parallel()
		// eventQueue.Push after Close always returns false, and OverflowBlock
		// returns false when ctx is canceled while full (events.go:1191-1195).
		qClosed := newEventQueue(2, OverflowBlock, nil)
		qClosed.Close(nil)
		if qClosed.Push(context.Background(), Event{Kind: EventKindChange, Seq: 1}) {
			t.Fatal("Push on closed eventQueue must return false")
		}
		qFullBlock := newEventQueue(1, OverflowBlock, nil)
		if !qFullBlock.Push(context.Background(), Event{Kind: EventKindChange, Seq: 1}) {
			t.Fatal("first Push on OverflowBlock should succeed")
		}
		canceledPush, cancelPush := context.WithCancel(context.Background())
		cancelPush()
		if qFullBlock.Push(canceledPush, Event{Kind: EventKindChange, Seq: 2}) {
			t.Fatal("Push(canceled) on full OverflowBlock must return false")
		}
		qFullBlock.Close(nil)

		// Upload.WriteChunk/Finish with done=true while fc is open hits u.done branch deterministically.
		srv := newFakeFramedUploadServer(t)
		c, err := NewClient(WithDialFunc(srv.dial))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = c.Close() }()

		up, err := c.Terminals.OpenUpload(context.Background(), "t1", "det.bin", 4, nil)
		if err != nil {
			t.Fatalf("OpenUpload() error = %v", err)
		}
		up.mu.Lock()
		up.done = true
		up.mu.Unlock()
		if _, wErr := up.WriteChunk(context.Background(), []byte("a")); !errors.Is(wErr, ErrClosed) {
			t.Fatalf("WriteChunk(done) = %v, want ErrClosed", wErr)
		}
		if _, fErr := up.Finish(context.Background()); !errors.Is(fErr, ErrClosed) {
			t.Fatalf("Finish(done) = %v, want ErrClosed", fErr)
		}

		// Holding opSem while fc is closed hits acquireOp's closeCh branch deterministically.
		if aErr := up.acquireOp(context.Background()); aErr != nil {
			t.Fatalf("acquireOp() error = %v", aErr)
		}
		_ = up.fc.Close()
		if _, wErr := up.WriteChunk(context.Background(), []byte("a")); !errors.Is(wErr, ErrClosed) {
			t.Fatalf("WriteChunk(fc closed + opSem held) = %v, want ErrClosed", wErr)
		}
		if _, fErr := up.Finish(context.Background()); !errors.Is(fErr, ErrClosed) {
			t.Fatalf("Finish(fc closed + opSem held) = %v, want ErrClosed", fErr)
		}
		up.mu.Lock()
		up.done = false
		up.mu.Unlock()
		if aErr := up.Abort(context.Background()); aErr != nil {
			t.Fatalf("Abort(fc closed + opSem held) = %v, want nil", aErr)
		}
		up.releaseOp()

		// waitReconnectBackoff returns false on canceled ctx and true on elapsed timer.
		canceledBackoff, cancelBackoff := context.WithCancel(context.Background())
		cancelBackoff()
		if waitReconnectBackoff(canceledBackoff, 10*time.Second) {
			t.Fatal("waitReconnectBackoff(canceled) = true, want false")
		}
		if !waitReconnectBackoff(context.Background(), time.Nanosecond) {
			t.Fatal("waitReconnectBackoff(1ns) = false, want true")
		}

		// PutReader cancels ctx after chunk 1 completes -> hits put.go:551 deterministically.
		prSrv := newFakeFramedUploadServer(t)
		prCtx, prCancel := context.WithCancel(context.Background())
		prSrv.onChunk = func() {
			prCancel()
		}
		cPR, err := NewClient(WithDialFunc(prSrv.dial))
		if err != nil {
			t.Fatalf("NewClient(prSrv) error = %v", err)
		}
		defer func() { _ = cPR.Close() }()
		prSize := uint64(8)
		if _, pErr := cPR.Terminals.PutReader(prCtx, "t1", "mid-cancel.bin", bytes.NewReader([]byte("abcdefgh")), &PutReaderOptions{
			Size:      &prSize,
			ChunkSize: 4,
		}); !errors.Is(pErr, context.Canceled) {
			t.Fatalf("PutReader(mid-chunk cancel) = %v, want context.Canceled", pErr)
		}

		// callFramedRPCPayload with failing writer hits attach.go:1432 deterministically.
		if _, fErr := callFramedRPCPayload[json.RawMessage](errWriter{err: errors.New("broken pipe")}, bufio.NewReader(strings.NewReader("")), 1024, 1, "m", []byte("{}"), c, nil); !errors.Is(fErr, ErrConnectionLost) {
			t.Fatalf("callFramedRPCPayload(errWriter) = %v, want ErrConnectionLost", fErr)
		}

		// initPrimaryRPC when client closes during dialFunc hits client.go:471 deterministically.
		var cCloseDial *Client
		cCloseDial, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			c1, c2 := net.Pipe()
			_ = c2.Close()
			_ = cCloseDial.Close()
			return c1, nil
		}))
		if cErr := cCloseDial.Connect(context.Background()); !errors.Is(cErr, ErrClosed) {
			t.Fatalf("Connect(close during dial) = %v, want ErrClosed", cErr)
		}

		// Attach readLoop non-EOF Read error hits attach.go:1067 deterministically.
		cAttErr, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 4096)
				_, _ = sConn.Read(buf)
				_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":["hello","terminal.attach"],"features":[],"framed":true}}`+"\n")
				hdr := make([]byte, 9)
				if _, rErr := io.ReadFull(sConn, hdr); rErr != nil {
					return
				}
				n := int(hdr[5]) | int(hdr[6])<<8 | int(hdr[7])<<16 | int(hdr[8])<<24
				body := make([]byte, n)
				if _, rErr := io.ReadFull(sConn, body); rErr != nil {
					return
				}
				reply := []byte(`{"jsonrpc":"2.0","id":2,"result":{"channel":1,"terminal":{"address":"t1","labels":{},"argv":["sh"],"cwd":"/","state":"live","created_ms":1,"screen":"exact","cols":80,"rows":24},"resize_notifications":false,"automatic_input":false,"size_control":false}}`)
				outHdr := []byte{0, 0, 0, 0, byte(FrameData), byte(len(reply)), byte(len(reply) >> 8), byte(len(reply) >> 16), byte(len(reply) >> 24)}
				_, _ = sConn.Write(append(outHdr, reply...))
			}()
			return &failAfterFirstFrameConn{Conn: cConn, readErr: errors.New("connection reset by peer")}, nil
		}))
		defer func() { _ = cAttErr.Close() }()
		sess, aErr := cAttErr.Terminals.Attach(context.Background(), AttachParams{Terminal: "t1", Cols: 80, Rows: 24})
		if aErr != nil {
			t.Fatalf("Attach(non-EOF err conn) error = %v", aErr)
		}
		defer func() { _ = sess.Close() }()
		var gotNonEOF error
		for _, fErr := range sess.Frames(context.Background()) {
			if fErr != nil {
				gotNonEOF = fErr
				break
			}
		}
		if !errors.Is(gotNonEOF, ErrConnectionLost) {
			t.Fatalf("Frames(non-EOF read error) = %v, want ErrConnectionLost", gotNonEOF)
		}

		// accountCredit returns early when done is already closed (attach.go:904).
		closedDone := make(chan struct{})
		close(closedDone)
		doneSess := &AttachSession{
			cfg:     attachConfig{autoCredit: true, creditThreshold: 1},
			closing: make(chan struct{}),
			done:    closedDone,
		}
		doneSess.accountCredit(10)
		if doneSess.pendingCredit != 0 {
			t.Fatalf("accountCredit on done session recorded %d bytes, want 0", doneSess.pendingCredit)
		}

		// sendFrame hits <-s.done (attach.go:958) and <-s.writeDone (attach.go:960) deterministically.
		sDone := &AttachSession{
			cfg:       attachConfig{maxFrameBytes: 64},
			writeCh:   make(chan attachWriteReq),
			closing:   make(chan struct{}),
			done:      closedDone,
			writeDone: make(chan struct{}),
		}
		if sErr := sDone.sendFrame(context.Background(), FrameFocus, []byte{1}); !errors.Is(sErr, ErrClosed) {
			t.Fatalf("sendFrame(done) = %v, want ErrClosed", sErr)
		}
		closedWriteDone := make(chan struct{})
		close(closedWriteDone)
		sWriteDone := &AttachSession{
			cfg:       attachConfig{maxFrameBytes: 64},
			writeCh:   make(chan attachWriteReq),
			closing:   make(chan struct{}),
			done:      make(chan struct{}),
			writeDone: closedWriteDone,
		}
		if sErr := sWriteDone.sendFrame(context.Background(), FrameFocus, []byte{1}); !errors.Is(sErr, ErrClosed) {
			t.Fatalf("sendFrame(writeDone) = %v, want ErrClosed", sErr)
		}

		// deliverFrame returns false when closing is closed (attach.go:1139).
		closedClosing := make(chan struct{})
		close(closedClosing)
		sClosing := &AttachSession{
			recvCh:  make(chan AttachFrame),
			closing: closedClosing,
			done:    make(chan struct{}),
		}
		if sClosing.deliverFrame(AttachFrame{Kind: FrameData}) {
			t.Fatal("deliverFrame(closing) = true, want false")
		}

		// readBinaryFrame returns io.ErrUnexpectedEOF on truncated payload (attach.go:1236).
		if _, _, _, rErr := readBinaryFrame(bytes.NewReader([]byte{1, 0, 0, 0, 0, 10, 0, 0, 0, 'a', 'b'}), 64); !errors.Is(rErr, io.ErrUnexpectedEOF) {
			t.Fatalf("readBinaryFrame(truncated) = %v, want io.ErrUnexpectedEOF", rErr)
		}

		// initPrimaryRPC on a closed client returns ErrClosed deterministically (client.go:433).
		cClosed, _ := NewClient()
		_ = cClosed.Close()
		if _, iErr := cClosed.initPrimaryRPC(context.Background(), false); !errors.Is(iErr, ErrClosed) {
			t.Fatalf("initPrimaryRPC(closed) = %v, want ErrClosed", iErr)
		}
	})
}

// TestReconnectBackoffCancelDeterministic verifies runSubscriptionLoop exits
// cleanly when cfg.backoffWait reports context cancellation (events.go:555).
func TestReconnectBackoffCancelDeterministic(t *testing.T) {
	t.Parallel()

	c, err := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
		return nil, ErrConnectionLost
	}))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	c.cfg.backoffWait = func(context.Context, time.Duration) bool { return false }
	defer func() { _ = c.Close() }()

	for _, sErr := range c.Events.Subscribe(context.Background(), SubscribeParams{}, WithReconnect(true)) {
		if sErr != nil {
			t.Fatalf("Subscribe(backoff canceled) yielded unexpected error: %v", sErr)
		}
	}
}

// TestSocketPutFramedEventsEdgePaths verifies socket resolution, upload
// chunking, framed RPC, and event reconnection edge cases.
func TestSocketPutFramedEventsEdgePaths(t *testing.T) {
	t.Run("socket_defaults_and_missing_home", func(t *testing.T) {
		rt := t.TempDir()
		t.Setenv("HC_SOCKET", "")
		t.Setenv("HC_SESSION", "")
		t.Setenv("XDG_RUNTIME_DIR", rt)
		if runtime.GOOS != "windows" {
			got, err := ResolveSocketPath("")
			if err != nil || !strings.HasSuffix(got, filepath.Join("herdr-core", "default.sock")) {
				t.Fatalf("ResolveSocketPath('') = (%q, %v)", got, err)
			}
			got2, err := resolveSocketPathForSession("")
			if err != nil || !strings.HasSuffix(got2, filepath.Join("herdr-core", "default.sock")) {
				t.Fatalf("resolveSocketPathForSession('') = (%q, %v)", got2, err)
			}
		}

		// stateDirForSession fails when XDG_STATE_HOME and home env vars are unset.
		t.Setenv("XDG_STATE_HOME", "")
		t.Setenv("HOME", "")
		t.Setenv("USERPROFILE", "")
		t.Setenv("HOMEDRIVE", "")
		t.Setenv("HOMEPATH", "")
		if _, err := stateDirForSession("prod"); err == nil {
			t.Fatal("stateDirForSession with no home env should fail")
		}
	})

	t.Run("put_hex_rand_and_abort_object_checks", func(t *testing.T) {
		t.Parallel()
		// Invalid hex digit in 16..64 char transfer ID (put.go:125).
		if err := validateTransferID("0123456789abcdef!"); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("validateTransferID(non-hex) = %v, want ErrInvalidParams", err)
		}
		// Failing randReader in OpenUpload propagates error (put.go:135, 231).
		cRand, _ := NewClient()
		cRand.cfg.randReader = errReader{err: errors.New("entropy failed")}
		defer func() { _ = cRand.Close() }()
		if _, err := cRand.Terminals.OpenUpload(context.Background(), "t1", "a.bin", 1, nil); err == nil || !strings.Contains(err.Error(), "entropy failed") {
			t.Fatalf("OpenUpload(bad randReader) = %v, want entropy failed", err)
		}

		// put_begin returning empty transfer and put_abort returning non-object (put.go:253, 461).
		newCustomFramed := func(replies map[string]string) *Client {
			cl, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
				cConn, sConn := net.Pipe()
				go func() {
					defer func() { _ = sConn.Close() }()
					br := bufio.NewReader(sConn)
					_, _ = br.ReadBytes('\n')
					_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":[],"features":[],"framed":true}}`+"\n")
					for {
						_, _, body, rErr := readBinaryFrame(br, MaxAttachFrameBytes)
						if rErr != nil {
							return
						}
						var req struct {
							ID     int64  `json:"id"`
							Method string `json:"method"`
						}
						_ = json.Unmarshal(body, &req)
						if raw, ok := replies[req.Method]; ok {
							msg := strings.ReplaceAll(raw, "$ID", string(mustMarshalID(req.ID)))
							_ = writeBinaryFrame(sConn, 0, FrameData, []byte(msg))
						}
					}
				}()
				return cConn, nil
			}))
			t.Cleanup(func() { _ = cl.Close() })
			return cl
		}

		tid := "0123456789abcdef"
		cEmptyTransfer := newCustomFramed(map[string]string{
			"terminal.put_begin": `{"jsonrpc":"2.0","id":$ID,"result":{}}`,
		})
		if _, err := cEmptyTransfer.Terminals.OpenUpload(context.Background(), "t1", "a.bin", 4, &UploadOptions{TransferID: tid}); !errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("OpenUpload(empty transfer) = %v, want ErrUnknownOutcome", err)
		}

		cBadAbort := newCustomFramed(map[string]string{
			"terminal.put_begin": `{"jsonrpc":"2.0","id":$ID,"result":{"transfer":"` + tid + `"}}`,
			"terminal.put_abort": `{"jsonrpc":"2.0","id":$ID,"result":true}`,
		})
		upAbort, err := cBadAbort.Terminals.OpenUpload(context.Background(), "t1", "a.bin", 4, &UploadOptions{TransferID: tid})
		if err != nil {
			t.Fatalf("OpenUpload(bad abort) error = %v", err)
		}
		if aErr := upAbort.Abort(context.Background()); !errors.Is(aErr, ErrUnknownOutcome) {
			t.Fatalf("Abort(non-object result) = %v, want ErrUnknownOutcome", aErr)
		}

		// Upload.acquireOp hitting client.closeCtx.Done() (put.go:289) and WriteChunk canceled while opSem held (put.go:330).
		srv := newFakeFramedUploadServer(t)
		cCloseOp, _ := NewClient(WithDialFunc(srv.dial))
		upOp, err := cCloseOp.Terminals.OpenUpload(context.Background(), "t1", "op.bin", 4, nil)
		if err != nil {
			t.Fatalf("OpenUpload(op) error = %v", err)
		}
		if aErr := upOp.acquireOp(context.Background()); aErr != nil {
			t.Fatalf("acquireOp() error = %v", aErr)
		}
		canceledCtx, cancelOp := context.WithCancel(context.Background())
		cancelOp()
		if _, wErr := upOp.WriteChunk(canceledCtx, []byte("a")); !errors.Is(wErr, context.Canceled) {
			t.Fatalf("WriteChunk(canceled + opSem held) = %v, want context.Canceled", wErr)
		}
		// Close client closeCtx directly (without closing fc.closeCh) to hit client.closeCtx.Done() cleanly.
		cCloseOp.closeCancel()
		if aErr := upOp.acquireOp(context.Background()); !errors.Is(aErr, ErrClosed) {
			t.Fatalf("acquireOp(client.closeCtx canceled) = %v, want ErrClosed", aErr)
		}
		upOp.releaseOp()
		_ = cCloseOp.Close()
	})

	t.Run("framed_open_and_call_edges", func(t *testing.T) {
		t.Parallel()
		// Dial error after Client.Close returns ErrClosed (framed.go:68).
		var cDialCloseErr *Client
		cDialCloseErr, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			_ = cDialCloseErr.Close()
			return nil, ErrCoreNotRunning
		}))
		if _, err := openFramedConn(context.Background(), cDialCloseErr); !errors.Is(err, ErrClosed) {
			t.Fatalf("openFramedConn(dial err + close) = %v, want ErrClosed", err)
		}

		// Dial succeeds after Client.Close -> trackCloser fails (framed.go:90) and maxMessageBytes cap (framed.go:75).
		var cTrackFail *Client
		cTrackFail, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			c1, c2 := net.Pipe()
			_ = c2.Close()
			_ = cTrackFail.Close()
			return c1, nil
		}))
		cTrackFail.cfg.maxMessageBytes = MaxAttachFrameBytes + 1024
		if _, err := openFramedConn(context.Background(), cTrackFail); !errors.Is(err, ErrClosed) {
			t.Fatalf("openFramedConn(trackCloser fail) = %v, want ErrClosed", err)
		}

		// framedConn.acquireTurn hitting client.closeCtx.Done() (framed.go:147) and fc.call acquireTurn error (framed.go:172-176).
		srv := newFakeFramedUploadServer(t)
		cTurn, _ := NewClient(WithDialFunc(srv.dial))
		fcTurn, err := openFramedConn(context.Background(), cTurn)
		if err != nil {
			t.Fatalf("openFramedConn(cTurn) error = %v", err)
		}
		if aErr := fcTurn.acquireTurn(context.Background()); aErr != nil {
			t.Fatalf("acquireTurn() error = %v", aErr)
		}
		// Unblock fc.call via goroutine canceling ctx while rpcSem is held.
		callCtx, cancelCall := context.WithCancel(context.Background())
		errCh := make(chan error, 1)
		go func() {
			errCh <- fcTurn.call(callCtx, "terminal.put_abort", nil, nil, callOptions{})
		}()
		cancelCall()
		if gotErr := <-errCh; !errors.Is(gotErr, context.Canceled) {
			t.Fatalf("fc.call(cancel while rpcSem held) = %v, want context.Canceled", gotErr)
		}
		// Close client closeCtx directly to hit acquireTurn client.closeCtx.Done().
		cTurn.closeCancel()
		if aErr := fcTurn.acquireTurn(context.Background()); !errors.Is(aErr, ErrClosed) {
			t.Fatalf("acquireTurn(client.closeCtx) = %v, want ErrClosed", aErr)
		}
		fcTurn.releaseTurn()
		_ = cTurn.Close()

		// framedConn.call timeout via client timeout (framed.go:239-242).
		cTO, _ := NewClient(
			WithTimeout(15*time.Millisecond),
			WithDialFunc(func(_ context.Context) (net.Conn, error) {
				cConn, sConn := net.Pipe()
				go func() {
					defer func() { _ = sConn.Close() }()
					br := bufio.NewReader(sConn)
					_, _ = br.ReadBytes('\n')
					_, _ = io.WriteString(sConn, `{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"0.1.23","core":{"id":"c","name":"c"},"methods":[],"features":[],"framed":true}}`+"\n")
					_, _, _, _ = readBinaryFrame(br, MaxAttachFrameBytes)
					// Keep sConn open without replying until client timeout closes cConn.
					_, _ = io.Copy(io.Discard, sConn)
				}()
				return cConn, nil
			}),
		)
		defer func() { _ = cTO.Close() }()
		fcTO, err := openFramedConn(context.Background(), cTO)
		if err != nil {
			t.Fatalf("openFramedConn(cTO) error = %v", err)
		}
		if cErr := fcTO.call(context.Background(), "terminal.put_finish", nil, nil, callOptions{mutating: true}); !errors.Is(cErr, context.DeadlineExceeded) || !errors.Is(cErr, ErrUnknownOutcome) {
			t.Fatalf("fcTO.call() = %v, want ErrUnknownOutcome wrapping DeadlineExceeded", cErr)
		}
	})

	t.Run("events_call_plain_sync_and_queue_edges", func(t *testing.T) {
		t.Parallel()
		c, _ := NewClient()
		defer func() { _ = c.Close() }()

		// eventQueue.Close(nil) then Close(err) records late error (events.go:1250).
		q := newEventQueue(2, OverflowBlock, nil)
		q.Close(nil)
		lateErr := errors.New("late close error")
		q.Close(lateErr)
		if _, popErr, ok := q.Pop(context.Background()); ok || !errors.Is(popErr, lateErr) {
			t.Fatalf("Pop after Close(nil)+Close(lateErr) = (%v, %v), want lateErr", ok, popErr)
		}

		// runSubscriptionLoop with already-canceled ctx exits immediately (events.go:538).
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		q2 := newEventQueue(2, OverflowBlock, nil)
		c.Events.runSubscriptionLoop(canceled, SubscribeParams{}, subscribeConfig{}, q2)

		// callPlainSync error branches (events.go:771, 785, 789, 792, 795).
		var out json.RawMessage
		if _, err := c.Events.callPlainSync(canceled, nil, 1, "hello", nil, &out, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("callPlainSync(canceled) = %v, want context.Canceled", err)
		}
		if _, err := c.Events.callPlainSync(context.Background(), nil, 1, "hello", make(chan int), &out, nil); err == nil {
			t.Fatal("callPlainSync(chan) should fail")
		}
		if _, err := c.Events.callPlainSync(context.Background(), fakeWriteConn{err: transport.ErrMessageTooLarge}, 1, "hello", nil, &out, nil); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("callPlainSync(too large) = %v, want ErrMessageTooLarge", err)
		}
		if _, err := c.Events.callPlainSync(context.Background(), fakeWriteConn{err: errors.New("broken")}, 1, "hello", nil, &out, nil); !errors.Is(err, ErrConnectionLost) {
			t.Fatalf("callPlainSync(write err) = %v, want ErrConnectionLost", err)
		}
		// WriteMessage cancels ctx during write -> returns ctx.Err() (events.go:789).
		wCtx, wCancel := context.WithCancel(context.Background())
		if _, err := c.Events.callPlainSync(wCtx, fakeWriteConn{err: errors.New("broken"), onWrite: wCancel}, 1, "hello", nil, &out, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("callPlainSync(write err + cancel) = %v, want context.Canceled", err)
		}

		// runOneSubscription when client closes during dial -> trackCloser fails (events.go:601).
		var cEvTrack *Client
		cEvTrack, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			c1, c2 := net.Pipe()
			_ = c2.Close()
			_ = cEvTrack.Close()
			return c1, nil
		}))
		if err := cEvTrack.Events.runOneSubscription(context.Background(), SubscribeParams{}, subscribeConfig{}, false, newEventQueue(2, OverflowBlock, nil)); !errors.Is(err, ErrClosed) {
			t.Fatalf("runOneSubscription(trackCloser fail) = %v, want ErrClosed", err)
		}

		// runOneSubscription with already-closed queue hits q.Push == false on snapshot (events.go:690).
		cSnap, _ := NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				dec := json.NewDecoder(sConn)
				enc := json.NewEncoder(sConn)
				for range 2 {
					var req struct {
						ID     json.RawMessage `json:"id"`
						Method string          `json:"method"`
					}
					if dErr := dec.Decode(&req); dErr != nil {
						return
					}
					if req.Method == "hello" {
						_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"generation": 1, "version": "0.1.23", "core": map[string]any{"id": "c", "name": "c"}, "methods": []string{"hello", "events.subscribe"}, "features": []string{}}})
					} else {
						_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{"seq": 1, "terminals": []any{}}})
					}
				}
			}()
			return cConn, nil
		}))
		defer func() { _ = cSnap.Close() }()
		qClosed := newEventQueue(2, OverflowBlock, nil)
		qClosed.Close(nil)
		if err := cSnap.Events.runOneSubscription(context.Background(), SubscribeParams{}, subscribeConfig{}, false, qClosed); err != nil {
			t.Fatalf("runOneSubscription(closed q) = %v, want nil", err)
		}
	})
}

// fakeWriteConn implements transport.Conn for deterministic callPlainSync error tests.
type fakeWriteConn struct {
	// err is returned by WriteMessage.
	err error
	// onWrite is optionally invoked when WriteMessage is called.
	onWrite func()
}

// ReadMessage returns io.EOF.
func (f fakeWriteConn) ReadMessage() ([]byte, error) { return nil, io.EOF }

// WriteMessage invokes onWrite (if set) and returns f.err.
func (f fakeWriteConn) WriteMessage([]byte) error {
	if f.onWrite != nil {
		f.onWrite()
	}
	return f.err
}

// Close is a no-op.
func (f fakeWriteConn) Close() error { return nil }

// errWriter always fails Write with err.
type errWriter struct {
	// err is returned by Write.
	err error
}

// Write always fails with w.err.
func (w errWriter) Write([]byte) (int, error) {
	return 0, w.err
}

// failAfterFirstFrameConn wraps a net.Conn and returns readErr instead of io.EOF
// once the underlying connection closes.
type failAfterFirstFrameConn struct {
	// Conn is the underlying net.Conn.
	net.Conn
	// readErr replaces io.EOF on Read.
	readErr error
}

// Read delegates to Conn.Read and replaces io.EOF with readErr.
func (c *failAfterFirstFrameConn) Read(p []byte) (int, error) {
	n, err := c.Conn.Read(p)
	if errors.Is(err, io.EOF) {
		return n, c.readErr
	}
	return n, err
}
