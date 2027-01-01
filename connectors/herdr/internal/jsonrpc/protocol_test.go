package jsonrpc

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
)

// blockingWriteConn is a Conn whose WriteMessage blocks on a channel or returns
// a scripted error, used to test backpressure, context cancellation, and write
// error handling deterministically.
type blockingWriteConn struct {
	// mu protects writeGate and writeErr.
	mu sync.Mutex
	// writeStarted signals when WriteMessage has been entered.
	writeStarted chan struct{}
	// writeGate blocks WriteMessage until closed.
	writeGate chan struct{}
	// holdWriteOnClose keeps WriteMessage blocked on writeGate even after Close.
	holdWriteOnClose bool
	// writeErr is the error returned once writeGate opens.
	writeErr error
	// readCh delivers scripted incoming messages to ReadMessage.
	readCh chan []byte
	// closed is closed once when Close is called.
	closed chan struct{}
	// closeOnce ensures closed is closed at most once.
	closeOnce sync.Once
}

// newBlockingWriteConn constructs an initialized blockingWriteConn.
func newBlockingWriteConn() *blockingWriteConn {
	return &blockingWriteConn{
		writeStarted: make(chan struct{}, 16),
		writeGate:    make(chan struct{}),
		readCh:       make(chan []byte, 16),
		closed:       make(chan struct{}),
	}
}

// ReadMessage returns the next scripted incoming message or io.EOF when closed.
func (b *blockingWriteConn) ReadMessage() ([]byte, error) {
	select {
	case msg := <-b.readCh:
		return msg, nil
	case <-b.closed:
		return nil, io.EOF
	}
}

// WriteMessage signals writeStarted, waits for writeGate or closed, and returns writeErr.
func (b *blockingWriteConn) WriteMessage(_ []byte) error {
	select {
	case b.writeStarted <- struct{}{}:
	default:
	}
	b.mu.Lock()
	err := b.writeErr
	gate := b.writeGate
	hold := b.holdWriteOnClose
	b.mu.Unlock()
	if gate != nil {
		if hold {
			<-gate
			return err
		}
		select {
		case <-gate:
		case <-b.closed:
			if err != nil {
				return err
			}
			return io.EOF
		}
	}
	return err
}

// Close closes the connection and unblocks any pending ReadMessage or WriteMessage.
func (b *blockingWriteConn) Close() error {
	b.closeOnce.Do(func() { close(b.closed) })
	return nil
}

// intactErr satisfies the connectionIntactError interface.
type intactErr struct {
	// msg is the error message text.
	msg string
}

// Error returns the error message.
func (e intactErr) Error() string { return e.msg }

// ConnectionIntact reports that the underlying connection remains usable.
func (e intactErr) ConnectionIntact() bool { return true }

// TestJSONRPCProtocolEdgePaths tests RPCError helpers, Call/Notify validation
// and backpressure/cancellation paths, server response write errors, malformed
// incoming messages/batches, null-id error handling, and response ID parsing.
func TestJSONRPCProtocolEdgePaths(t *testing.T) {
	t.Parallel()

	t.Run("rpc_error_helpers", func(t *testing.T) {
		t.Parallel()
		var nilErr *RPCError
		if got := nilErr.Error(); got != "<nil>" {
			t.Fatalf("nil RPCError.Error() = %q", got)
		}
		if err := nilErr.DecodeData(&struct{}{}); err == nil {
			t.Fatal("nil RPCError.DecodeData returned nil, want error")
		}
		if _, ok := nilErr.DataField("k"); ok {
			t.Fatal("nil RPCError.DataField = true, want false")
		}

		noMsg := &RPCError{Code: -32000}
		if !strings.Contains(noMsg.Error(), "-32000") {
			t.Fatalf("noMsg.Error() = %q", noMsg.Error())
		}
		if errors.Is(noMsg, errors.New("unrelated")) {
			t.Fatal("RPCError matched unrelated error, want false")
		}

		badJSON := &RPCError{Code: -32000, Message: "m", Data: json.RawMessage(`"not-obj"`)}
		if _, ok := badJSON.DataField("k"); ok {
			t.Fatal("non-object DataField = true, want false")
		}
		missingKey := &RPCError{Code: -32000, Data: json.RawMessage(`{"a":1}`)}
		if _, ok := missingKey.DataField("b"); ok {
			t.Fatal("missing key DataField = true, want false")
		}
		if _, ok := missingKey.DataField("a"); ok {
			t.Fatal("non-string key DataField = true, want false")
		}
	})

	t.Run("call_and_notify_input_validation_and_decode_error", func(t *testing.T) {
		t.Parallel()
		conn := newBlockingWriteConn()
		close(conn.writeGate)
		c := NewClient(conn)
		defer func() { _ = c.Close() }()

		// terminalError before shutdown returns ErrClosed.
		if err := c.terminalError(); !errors.Is(err, ErrClosed) {
			t.Fatalf("terminalError before shutdown = %v, want ErrClosed", err)
		}

		var nilCtx context.Context
		if err := c.Call(nilCtx, "m", nil, nil); err == nil {
			t.Fatal("Call(nil) = nil, want error")
		}
		if err := c.Call(context.Background(), "   ", nil, nil); !errors.Is(err, ErrInvalidMethod) {
			t.Fatalf("Call(empty) = %v, want ErrInvalidMethod", err)
		}
		if err := c.Call(context.Background(), "m", func() {}, nil); err == nil {
			t.Fatal("Call(bad params) = nil, want marshal error")
		}
		if err := c.Notify(nilCtx, "m", nil); err == nil {
			t.Fatal("Notify(nil) = nil, want error")
		}
		if err := c.Notify(context.Background(), "   ", nil); !errors.Is(err, ErrInvalidMethod) {
			t.Fatalf("Notify(empty) = %v, want ErrInvalidMethod", err)
		}
		if err := c.Notify(context.Background(), "m", func() {}); err == nil {
			t.Fatal("Notify(bad params) = nil, want marshal error")
		}

		canceledCtx, cancelNow := context.WithCancel(context.Background())
		cancelNow()
		if err := c.Call(canceledCtx, "m", nil, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("Call(canceled) = %v, want context.Canceled", err)
		}
		if err := c.Notify(canceledCtx, "m", nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("Notify(canceled) = %v, want context.Canceled", err)
		}
		_ = c.Close()
		if err := c.Call(context.Background(), "m", nil, nil); !errors.Is(err, ErrClosed) {
			t.Fatalf("Call(closed) = %v, want ErrClosed", err)
		}

		var out int
		err := decodeCallResponse("test.op", rawResponse{result: json.RawMessage(`"not-an-int"`)}, &out)
		if err == nil || !strings.Contains(err.Error(), "decode json-rpc result") {
			t.Fatalf("decodeCallResponse err = %v, want decode error", err)
		}
	})

	t.Run("call_and_notify_write_ch_cancel_and_close_synctest", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			conn := newBlockingWriteConn()
			c := NewClient(conn)
			defer func() { _ = c.Close() }()

			// Block writeLoop on the first message.
			firstDone := make(chan error, 1)
			go func() {
				firstDone <- c.Notify(context.Background(), "first", nil)
			}()
			<-conn.writeStarted

			// Fill writeCh to capacity so subsequent sends block at select on writeCh.
			for range cap(c.writeCh) {
				c.writeCh <- writeRequest{payload: []byte(`{}`), errCh: make(chan error, 1)}
			}

			// Call canceled while parked on full writeCh.
			ctx1, cancel1 := context.WithCancel(context.Background())
			callErrCh := make(chan error, 1)
			go func() {
				callErrCh <- c.Call(ctx1, "blocked.call", nil, nil)
			}()
			synctest.Wait()
			cancel1()
			if err := <-callErrCh; !errors.Is(err, context.Canceled) {
				t.Fatalf("Call canceled on full writeCh = %v, want context.Canceled", err)
			}

			// Notify canceled while parked on full writeCh.
			ctx2, cancel2 := context.WithCancel(context.Background())
			notifyErrCh := make(chan error, 1)
			go func() {
				notifyErrCh <- c.Notify(ctx2, "blocked.notify", nil)
			}()
			synctest.Wait()
			cancel2()
			if err := <-notifyErrCh; !errors.Is(err, context.Canceled) {
				t.Fatalf("Notify canceled on full writeCh = %v, want context.Canceled", err)
			}

			// Call and Notify unblocked by Close while parked on full writeCh.
			callCloseCh := make(chan error, 1)
			notifyCloseCh := make(chan error, 1)
			go func() {
				callCloseCh <- c.Call(context.Background(), "close.call", nil, nil)
			}()
			go func() {
				notifyCloseCh <- c.Notify(context.Background(), "close.notify", nil)
			}()
			synctest.Wait()
			_ = c.Close()
			if err := <-callCloseCh; err == nil {
				t.Fatal("Call on Close while writeCh full returned nil, want error")
			}
			if err := <-notifyCloseCh; err == nil {
				t.Fatal("Notify on Close while writeCh full returned nil, want error")
			}
			if firstErr := <-firstDone; firstErr == nil {
				t.Fatal("first Notify on Close returned nil, want error")
			}
		})
	})

	t.Run("call_and_notify_wait_errCh_cancel_and_close_synctest", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			// Cancel Notify while waiting on req.errCh.
			conn := newBlockingWriteConn()
			c := NewClient(conn)
			ctx, cancel := context.WithCancel(context.Background())
			errCh := make(chan error, 1)
			go func() {
				errCh <- c.Notify(ctx, "slow.notify", nil)
			}()
			<-conn.writeStarted
			synctest.Wait()
			cancel()
			if err := <-errCh; !errors.Is(err, context.Canceled) {
				t.Fatalf("Notify canceled waiting on errCh = %v, want context.Canceled", err)
			}
			close(conn.writeGate)
			_ = c.Close()

			// Close while Notify waits on req.errCh.
			conn2 := newBlockingWriteConn()
			c2 := NewClient(conn2)
			errCh2 := make(chan error, 1)
			go func() {
				errCh2 <- c2.Notify(context.Background(), "close.wait", nil)
			}()
			<-conn2.writeStarted
			synctest.Wait()
			_ = c2.Close()
			if err := <-errCh2; err == nil {
				t.Fatal("Notify on Close waiting on errCh returned nil, want error")
			}

			// Close while Call waits on req.errCh (writeLoop still blocked in WriteMessage,
			// so req.errCh stays empty and Call deterministically takes case <-c.done).
			connCallDone := newBlockingWriteConn()
			connCallDone.holdWriteOnClose = true
			cCallDone := NewClient(connCallDone)
			callDoneCh := make(chan error, 1)
			go func() {
				callDoneCh <- cCallDone.Call(context.Background(), "close.wait.errch", nil, nil)
			}()
			<-connCallDone.writeStarted
			synctest.Wait()
			closeDone := make(chan error, 1)
			go func() {
				closeDone <- cCallDone.Close()
			}()
			if err := <-callDoneCh; !errors.Is(err, ErrClosed) {
				t.Fatalf("Call on Close while waiting on errCh = %v, want ErrClosed", err)
			}
			close(connCallDone.writeGate)
			if err := <-closeDone; err != nil {
				t.Fatalf("cCallDone.Close() = %v, want nil", err)
			}

			// Close while Call waits on respCh (covers case <-c.done in Call).
			conn3 := newBlockingWriteConn()
			close(conn3.writeGate)
			c3 := NewClient(conn3)
			callCh := make(chan error, 1)
			go func() {
				callCh <- c3.Call(context.Background(), "wait.resp", nil, nil)
			}()
			<-conn3.writeStarted
			synctest.Wait()
			// Remove pending entry manually so shutdown does not deliver on respCh,
			// forcing Call to take the case <-c.done branch deterministically.
			c3.removePending("1")
			_ = c3.Close()
			if err := <-callCh; !errors.Is(err, ErrClosed) {
				t.Fatalf("Call on Close without respCh delivery = %v, want ErrClosed", err)
			}

			// Call waiting on respCh when both respCh and c.done are ready:
			// cover case resp := <-respCh inside case <-c.done by delivering a
			// response after Close is already in flight? Even simpler: cancel Call
			// on ctx.Done while waiting on respCh (line 548).
			conn4 := newBlockingWriteConn()
			close(conn4.writeGate)
			c4 := NewClient(conn4)
			ctx4, cancel4 := context.WithCancel(context.Background())
			callCh4 := make(chan error, 1)
			go func() {
				callCh4 <- c4.Call(ctx4, "cancel.resp", nil, nil)
			}()
			<-conn4.writeStarted
			synctest.Wait()
			cancel4()
			if err := <-callCh4; !errors.Is(err, context.Canceled) {
				t.Fatalf("Call canceled waiting on respCh = %v, want context.Canceled", err)
			}
			_ = c4.Close()
		})
	})

	t.Run("writeLoop_serverRespCh_intact_and_fatal_errors", func(t *testing.T) {
		t.Parallel()
		conn1 := newBlockingWriteConn()
		conn1.writeErr = intactErr{msg: "too big"}
		close(conn1.writeGate)
		c1 := NewClient(conn1)
		c1.serverRespCh <- []byte(`{"jsonrpc":"2.0","id":1,"result":null}`)
		<-conn1.writeStarted
		if err := c1.Close(); err != nil {
			t.Fatalf("c1.Close() = %v", err)
		}

		conn2 := newBlockingWriteConn()
		conn2.writeErr = errors.New("broken pipe")
		close(conn2.writeGate)
		c2 := NewClient(conn2)
		c2.serverRespCh <- []byte(`{"jsonrpc":"2.0","id":1,"result":null}`)
		<-c2.done
		_ = c2.Close()
	})

	t.Run("incoming_malformed_batches_null_id_and_helpers", func(t *testing.T) {
		t.Parallel()
		logger := slog.New(slog.NewTextHandler(io.Discard, nil))
		conn := newBlockingWriteConn()
		close(conn.writeGate)
		var protoErrs []*RPCError
		var mu sync.Mutex
		c := NewClient(
			conn,
			WithLogger(logger),
			WithProtocolErrorHandler(func(err *RPCError) {
				mu.Lock()
				protoErrs = append(protoErrs, err)
				mu.Unlock()
			}),
		)
		defer func() { _ = c.Close() }()

		c.handleIncoming([]byte("   "))
		c.handleIncoming([]byte("[not-json"))
		c.handleIncoming([]byte("[]"))
		c.handleSingleMessage([]byte("null"))
		c.handleSingleMessage([]byte(`{"jsonrpc":"2.0","method":123}`))
		c.handleSingleMessage([]byte(`{"jsonrpc":"2.0","method":"   "}`))
		c.handleSingleMessage([]byte(`{"jsonrpc":"2.0","result":1}`))
		c.handleSingleMessage([]byte(`{"jsonrpc":"2.0","id":{},"result":1}`))
		c.handleSingleMessage([]byte(`{"jsonrpc":"2.0","id":null,"error":"bad"}`))
		c.handleSingleMessage([]byte(`{"jsonrpc":"2.0","id":null}`))

		if _, err := parseStrictRPCError([]byte(`{"message":"no code"}`)); err == nil {
			t.Fatal("parseStrictRPCError missing code returned nil, want error")
		}
		long := strings.Repeat("a", maxErrorSnippetBytes+20)
		if got := messageSnippet([]byte(long), maxErrorSnippetBytes); !strings.HasSuffix(got, "...") {
			t.Fatalf("messageSnippet = %q, want ... suffix", got)
		}

		// enqueueServerResponse fallback marshal error and dropped counter.
		c.enqueueServerResponse(json.RawMessage(`{bad`), func() {}, nil)

		connBlock := newBlockingWriteConn()
		cBlock := NewClient(connBlock)
		defer func() { _ = cBlock.Close() }()
		go func() { _ = cBlock.Notify(context.Background(), "hold", nil) }()
		<-connBlock.writeStarted
		for range cap(cBlock.serverRespCh) {
			cBlock.serverRespCh <- []byte(`{}`)
		}
		cBlock.enqueueServerResponse(json.RawMessage(`1`), map[string]bool{"ok": true}, nil)
		if cBlock.DroppedServerResponses() == 0 {
			t.Fatal("expected DroppedServerResponses() > 0 when serverRespCh is full")
		}

		// dispatchServerRequest returning nil result and returning *RPCError.
		connSrv := newBlockingWriteConn()
		close(connSrv.writeGate)
		cSrv := NewClient(connSrv, WithServerRequestHandler(func(_ context.Context, method string, _ json.RawMessage) (any, error) {
			if method == "srv.rpcerr" {
				return nil, &RPCError{Code: -32005, Message: "denied"}
			}
			return nil, nil
		}))
		cSrv.dispatchServerRequest(json.RawMessage(`7`), "srv.nil", nil)
		<-connSrv.writeStarted
		cSrv.dispatchServerRequest(json.RawMessage(`8`), "srv.rpcerr", nil)
		<-connSrv.writeStarted
		_ = cSrv.Close()

		if _, _, ok := parseResponseID(nil); ok {
			t.Fatal("parseResponseID(nil) = ok, want false")
		}
		if _, _, ok := parseResponseID(json.RawMessage(`"unterminated`)); ok {
			t.Fatal("parseResponseID(unterminated string) = ok, want false")
		}
	})
}
