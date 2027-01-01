package herdrcore

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/transport"
)

// stepCancelCtx returns nil for the first failAfter calls to Err() and
// context.Canceled thereafter, allowing deterministic testing of defensive
// post-lock/post-acquire ctx.Err() checks without timing races.
type stepCancelCtx struct {
	// Context is the underlying parent context.
	context.Context
	// failAfter is the number of Err() calls that return nil before failing.
	failAfter int32
	// calls tracks how many times Err() has been invoked.
	calls atomic.Int32
}

// Err returns nil until calls exceeds failAfter, then returns context.Canceled.
func (s *stepCancelCtx) Err() error {
	if s.calls.Add(1) > s.failAfter {
		return context.Canceled
	}
	return nil
}

// zeroWriteWriter implements io.Writer and returns (0, nil) to exercise
// io.ErrShortWrite in writeFull.
type zeroWriteWriter struct{}

// Write always reports zero bytes written with no error.
func (zeroWriteWriter) Write([]byte) (int, error) { return 0, nil }

// failWriteWriter implements io.Writer and returns a fixed error.
type failWriteWriter struct {
	// err is the error returned by Write.
	err error
}

// Write always fails with f.err.
func (f failWriteWriter) Write([]byte) (int, error) { return 0, f.err }

// gatedRWConn blocks Write until gate is closed or Close is called.
type gatedRWConn struct {
	// writeStarted signals when Write has been entered.
	writeStarted chan struct{}
	// writeGate blocks Write until closed.
	writeGate chan struct{}
	// writeErr is returned once writeGate opens when non-nil.
	writeErr error
	// closed is closed once when Close is called.
	closed chan struct{}
	// closeOnce ensures closed is closed at most once.
	closeOnce sync.Once
}

// newGatedRWConn constructs an initialized gatedRWConn.
func newGatedRWConn() *gatedRWConn {
	return &gatedRWConn{
		writeStarted: make(chan struct{}, 8),
		writeGate:    make(chan struct{}),
		closed:       make(chan struct{}),
	}
}

// Read blocks until Close is called and then returns io.EOF.
func (g *gatedRWConn) Read([]byte) (int, error) {
	<-g.closed
	return 0, io.EOF
}

// Write signals writeStarted, waits for writeGate or closed, and returns len(p) or writeErr.
func (g *gatedRWConn) Write(p []byte) (int, error) {
	select {
	case g.writeStarted <- struct{}{}:
	default:
	}
	select {
	case <-g.writeGate:
		if g.writeErr != nil {
			return 0, g.writeErr
		}
		return len(p), nil
	case <-g.closed:
		if g.writeErr != nil {
			return 0, g.writeErr
		}
		return 0, io.ErrClosedPipe
	}
}

// Close closes the connection and unblocks pending Read and Write calls.
func (g *gatedRWConn) Close() error {
	g.closeOnce.Do(func() { close(g.closed) })
	return nil
}

// TestStreamAndUploadCancellationPaths verifies cancellation, shutdown, and
// flow-control edge cases across client, events, framed calls, attach, and put.
func TestStreamAndUploadCancellationPaths(t *testing.T) {
	t.Parallel()

	t.Run("client_call_post_ensureRPC_ctx_cancel_and_singleflight_close", func(t *testing.T) {
		t.Parallel()
		// 1. ctx cancels right after ensureRPC succeeds (client.go:285).
		srv := rpctest.NewMemoryServer(t)
		srv.HandleResult("hello", HelloResult{
			Generation: ProtocolGeneration,
			Version:    "1.0.0",
			Methods:    []string{"hello", "server.status"},
		})
		ctx, cancel := context.WithCancel(context.Background())
		c, err := NewClient(
			WithAutoHello(false),
			WithDialFunc(func(context.Context) (net.Conn, error) {
				conn, dErr := srv.Dial()
				cancel()
				return conn, dErr
			}),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		defer func() { _ = c.Close() }()
		if err := c.callWithOptions(ctx, "server.status", nil, nil, callOptions{}); !errors.Is(err, context.Canceled) {
			t.Fatalf("call after dial cancel = %v, want context.Canceled", err)
		}

		// 2. Second caller waiting on initDone unblocks with ErrClosed when Client.Close runs (client.go:409).
		synctest.Test(t, func(t *testing.T) {
			dialEntered := make(chan struct{})
			dialRelease := make(chan struct{})
			c2, err := NewClient(
				WithAutoHello(false),
				WithDialFunc(func(dctx context.Context) (net.Conn, error) {
					close(dialEntered)
					select {
					case <-dialRelease:
						return nil, errors.New("aborted")
					case <-dctx.Done():
						return nil, dctx.Err()
					}
				}),
			)
			if err != nil {
				t.Fatalf("NewClient 2: %v", err)
			}
			err1 := make(chan error, 1)
			go func() {
				_, e := c2.ensureRPC(context.Background(), false)
				err1 <- e
			}()
			<-dialEntered

			err2 := make(chan error, 1)
			go func() {
				_, e := c2.ensureRPC(context.Background(), false)
				err2 <- e
			}()
			synctest.Wait()

			_ = c2.Close()
			close(dialRelease)
			if firstErr := <-err1; firstErr == nil {
				t.Fatal("first ensureRPC after aborted dial returned nil, want error")
			}
			if got := <-err2; !errors.Is(got, ErrClosed) {
				t.Fatalf("waiter on initDone after Close = %v, want ErrClosed", got)
			}
		})
	})

	t.Run("framed_call_turn_cancel_close_and_post_acquire_checks", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			c, err := NewClient(WithAutoHello(false), WithDialFunc(func(context.Context) (net.Conn, error) {
				c1, _ := net.Pipe()
				return c1, nil
			}))
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			defer func() { _ = c.Close() }()

			// Helper to build a minimal framedConn with held turn.
			makeFC := func() *framedConn {
				p1, p2 := net.Pipe()
				t.Cleanup(func() { _ = p1.Close(); _ = p2.Close() })
				fc := &framedConn{
					client:        c,
					raw:           p1,
					br:            bufio.NewReader(p1),
					maxFrameBytes: 4096,
					rpcSem:        make(chan struct{}, 1),
					closeCh:       make(chan struct{}),
				}
				return fc
			}

			// 1. acquireTurn returns ctx.Err() (framed.go:176).
			fc1 := makeFC()
			ctx1, cancel1 := context.WithCancel(context.Background())
			res1 := make(chan error, 1)
			go func() {
				res1 <- fc1.call(ctx1, "server.status", nil, nil, callOptions{})
			}()
			synctest.Wait()
			cancel1()
			if got := <-res1; !errors.Is(got, context.Canceled) {
				t.Fatalf("framed call turn ctx cancel = %v, want context.Canceled", got)
			}

			// 2. acquireTurn returns ErrClosed (framed.go:173).
			fc2 := makeFC()
			res2 := make(chan error, 1)
			go func() {
				res2 <- fc2.call(context.Background(), "server.status", nil, nil, callOptions{})
			}()
			synctest.Wait()
			_ = fc2.Close()
			if got := <-res2; !errors.Is(got, ErrClosed) {
				t.Fatalf("framed call turn close = %v, want ErrClosed", got)
			}

			// 3. Post-acquire ctx.Err() check (framed.go:180) via stepCancelCtx.
			fc3 := makeFC()
			fc3.rpcSem <- struct{}{}
			sctx := &stepCancelCtx{Context: context.Background(), failAfter: 1}
			if got := fc3.call(sctx, "server.status", nil, nil, callOptions{}); !errors.Is(got, context.Canceled) {
				t.Fatalf("framed call post-acquire ctx cancel = %v, want context.Canceled", got)
			}

			// 4. Post-acquire fc.closed check (framed.go:183).
			fc4 := makeFC()
			res4 := make(chan error, 1)
			go func() {
				res4 <- fc4.call(context.Background(), "server.status", nil, nil, callOptions{})
			}()
			synctest.Wait()
			fc4.closed.Store(true)
			fc4.rpcSem <- struct{}{}
			if got := <-res4; !errors.Is(got, ErrClosed) {
				t.Fatalf("framed call post-acquire closed = %v, want ErrClosed", got)
			}
		})
	})

	t.Run("events_subscribe_close_and_early_notifs_push_cancel", func(t *testing.T) {
		t.Parallel()
		// 1. Subscribe yields ErrClosed when runOneSubscription returns an error
		// while client is already closed (events.go:510).
		cClosed, err := NewClient(
			WithDialFunc(func(context.Context) (net.Conn, error) {
				return nil, errors.New("dial failed")
			}),
		)
		if err != nil {
			t.Fatalf("NewClient closed: %v", err)
		}
		// Close client inside dialer so runOneSubscription returns an error while closeCtx is canceled.
		cClosed.cfg.dialFunc = func(context.Context) (net.Conn, error) {
			cClosed.closeCancel()
			return nil, errors.New("dial interrupted")
		}
		gotErr510 := false
		for _, subErr := range cClosed.Events.Subscribe(context.Background(), SubscribeParams{}) {
			if errors.Is(subErr, ErrClosed) {
				gotErr510 = true
			}
		}
		if !gotErr510 {
			t.Fatal("Subscribe with error + closeCtx canceled did not yield ErrClosed")
		}
		_ = cClosed.Close()

		// 1b. Subscribe yields ErrClosed when Client.Close interrupts an active stream.
		p1, p2 := net.Pipe()
		defer func() { _ = p2.Close() }()
		helloSent := make(chan struct{})
		go func() {
			r := bufio.NewReader(p2)
			// hello
			_, _ = r.ReadBytes('\n')
			_, _ = p2.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"1.0.0","methods":["hello","events.subscribe"]}}` + "\n"))
			// events.subscribe
			_, _ = r.ReadBytes('\n')
			_, _ = p2.Write([]byte(`{"jsonrpc":"2.0","id":2,"result":{"seq":0,"terminals":[]}}` + "\n"))
			close(helloSent)
			// Keep open until closed.
			_, _ = io.Copy(io.Discard, r)
		}()

		c, err := NewClient(
			WithDialFunc(func(context.Context) (net.Conn, error) { return p1, nil }),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		gotCloseErr := make(chan error, 1)
		go func() {
			for _, subErr := range c.Events.Subscribe(context.Background(), SubscribeParams{}) {
				if subErr != nil {
					gotCloseErr <- subErr
					return
				}
			}
			gotCloseErr <- nil
		}()
		<-helloSent
		_ = c.Close()
		if subErr := <-gotCloseErr; !errors.Is(subErr, ErrClosed) {
			t.Fatalf("Subscribe on Client.Close = %v, want ErrClosed", subErr)
		}

		// 2. Yield ErrClosed when q.Pop returns (ok=false, err=nil) and client is closed (events.go:517).
		p3, p4 := net.Pipe()
		defer func() { _ = p4.Close() }()
		subReady := make(chan struct{})
		go func() {
			r := bufio.NewReader(p4)
			_, _ = r.ReadBytes('\n')
			_, _ = p4.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"1.0.0","methods":["hello","events.subscribe"]}}` + "\n"))
			_, _ = r.ReadBytes('\n')
			_, _ = p4.Write([]byte(`{"jsonrpc":"2.0","id":2,"result":{"seq":0,"terminals":[]}}` + "\n"))
			close(subReady)
			_, _ = io.Copy(io.Discard, r)
		}()
		c2, err := NewClient(
			WithDialFunc(func(context.Context) (net.Conn, error) { return p3, nil }),
		)
		if err != nil {
			t.Fatalf("NewClient 2: %v", err)
		}
		// Close client cleanly before consuming next event so runOnce sees ctx.Err() != nil -> returns nil -> q.Close(nil).
		gotCloseErr2 := make(chan error, 1)
		go func() {
			for ev, subErr := range c2.Events.Subscribe(context.Background(), SubscribeParams{}) {
				if subErr != nil {
					gotCloseErr2 <- subErr
					return
				}
				if ev.Kind == EventKindSnapshot {
					// Cancel closeCtx without dropping p3 first so subCtx cancels cleanly.
					c2.closeCancel()
				}
			}
			gotCloseErr2 <- nil
		}()
		<-subReady
		if subErr := <-gotCloseErr2; !errors.Is(subErr, ErrClosed) {
			t.Fatalf("Subscribe clean closeCtx cancel = %v, want ErrClosed", subErr)
		}
		_ = c2.Close()

		// 3. runOnce: earlyNotifs q.Push canceled (events.go:702) and top-of-loop ctx.Err()!=nil (events.go:718).
		c3, err := NewClient(WithDialFunc(func(context.Context) (net.Conn, error) {
			a, _ := net.Pipe()
			return a, nil
		}))
		if err != nil {
			t.Fatalf("NewClient 3: %v", err)
		}
		defer func() { _ = c3.Close() }()

		// 3a. earlyNotifs push canceled when queue is full (buffer=1, snapshot fills it).
		synctest.Test(t, func(t *testing.T) {
			a1, a2 := net.Pipe()
			defer func() { _ = a2.Close() }()
			go func() {
				r := bufio.NewReader(a2)
				_, _ = r.ReadBytes('\n') // hello
				_, _ = a2.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"1.0.0","methods":["hello","events.subscribe"]}}` + "\n"))
				_, _ = r.ReadBytes('\n') // events.subscribe
				// Send an early notification before the subscribe response.
				_, _ = a2.Write([]byte(`{"jsonrpc":"2.0","method":"events.notification","params":{"seq":1,"event":{"type":"terminal.created","terminal":"t1"}}}` + "\n"))
				_, _ = a2.Write([]byte(`{"jsonrpc":"2.0","id":2,"result":{"seq":0,"terminals":[]}}` + "\n"))
				_, _ = io.Copy(io.Discard, r)
			}()
			cIn, err := NewClient(WithDialFunc(func(context.Context) (net.Conn, error) { return a1, nil }))
			if err != nil {
				t.Fatalf("NewClient inside synctest: %v", err)
			}
			defer func() { _ = cIn.Close() }()
			qSmall := newEventQueue(1, OverflowBlock, nil)
			ctxEarly, cancelEarly := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() {
				done <- cIn.Events.runOneSubscription(ctxEarly, SubscribeParams{}, subscribeConfig{bufferSize: 1}, false, qSmall)
			}()
			synctest.Wait()
			cancelEarly()
			if err := <-done; err != nil {
				t.Fatalf("runOneSubscription earlyNotifs cancel = %v, want nil", err)
			}
		})

		// 3b. Top-of-loop ctx.Err() != nil (events.go:718) via stepCancelCtx.
		b3, b4 := net.Pipe()
		go func() {
			r := bufio.NewReader(b4)
			_, _ = r.ReadBytes('\n')
			_, _ = b4.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"1.0.0","methods":["hello","events.subscribe"]}}` + "\n"))
			_, _ = r.ReadBytes('\n')
			_, _ = b4.Write([]byte(`{"jsonrpc":"2.0","id":2,"result":{"seq":0,"terminals":[]}}` + "\n"))
			_, _ = io.Copy(io.Discard, r)
		}()
		c3.cfg.dialFunc = func(context.Context) (net.Conn, error) { return b3, nil }
		qBig := newEventQueue(4, OverflowBlock, nil)
		sctxLoop := &stepCancelCtx{Context: context.Background(), failAfter: 0}
		if err := c3.Events.runOneSubscription(sctxLoop, SubscribeParams{}, subscribeConfig{bufferSize: 4}, false, qBig); err != nil {
			t.Fatalf("runOneSubscription top-of-loop cancel = %v, want nil", err)
		}
		_ = b4.Close()
	})

	t.Run("attach_remaining_branches", func(t *testing.T) {
		t.Parallel()
		// 1. trackCloser returning ErrClosed during Attach (attach.go:429).
		p1, p2 := net.Pipe()
		defer func() { _ = p2.Close() }()
		var cClose *Client
		go func() {
			r := bufio.NewReader(p2)
			// hello (framed)
			_, _ = r.ReadBytes('\n')
			_, _ = p2.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"1.0.0","framed":true,"methods":["hello","terminal.attach"]}}` + "\n"))
			// RPC channel 0 request for terminal.attach
			_, _, _, _ = readBinaryFrame(r, MaxAttachFrameBytes)
			// Mark client closed right before replying (without canceling closeCtx yet)
			// so callFramedRPCValidated succeeds and trackCloser(sess) returns ErrClosed.
			cClose.mu.Lock()
			cClose.closed = true
			cClose.mu.Unlock()
			resp := []byte(`{"jsonrpc":"2.0","id":2,"result":{"channel":1,"terminal":{"address":"t1"},"cols":80,"rows":24}}`)
			_ = writeBinaryFrame(p2, 0, FrameData, resp)
		}()
		var err error
		cClose, err = NewClient(
			WithAutoHello(false),
			WithDialFunc(func(context.Context) (net.Conn, error) { return p1, nil }),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		if _, aErr := cClose.Terminals.Attach(context.Background(), AttachParams{Terminal: "t1", Cols: 80, Rows: 24}); !errors.Is(aErr, ErrClosed) {
			t.Fatalf("Attach when client closes before trackCloser = %v, want ErrClosed", aErr)
		}

		// 2. WriteAutomaticInput multi-chunk loop ctx.Err() (attach.go:719) via stepCancelCtx.
		sessChunk := &AttachSession{
			cfg:       attachConfig{maxFrameBytes: 4},
			writeCh:   make(chan attachWriteReq, 1),
			closing:   make(chan struct{}),
			done:      make(chan struct{}),
			writeDone: make(chan struct{}),
		}
		go func() {
			req := <-sessChunk.writeCh
			req.errCh <- nil
		}()
		sctxChunk := &stepCancelCtx{Context: context.Background(), failAfter: 2}
		if wErr := sessChunk.WriteAutomaticInput(sctxChunk, []byte("12345678")); !errors.Is(wErr, context.Canceled) {
			t.Fatalf("WriteAutomaticInput second-chunk cancel = %v, want context.Canceled", wErr)
		}

		// 3. Concurrent Detach canceled while waiting on detachDone (attach.go:826).
		sessDetach := &AttachSession{
			detachDone: make(chan struct{}),
		}
		sessDetach.detachStarted.Store(true)
		dctx, dcancel := context.WithCancel(context.Background())
		dcancel()
		if dErr := sessDetach.Detach(dctx); !errors.Is(dErr, context.Canceled) {
			t.Fatalf("concurrent Detach canceled = %v, want context.Canceled", dErr)
		}

		// 4. sendFrame select cases (enqueue done/ctx.Done, wait closing/done/writeDone) + drainErrOr.
		if got := drainErrOr(make(chan error, 1), ErrClosed); !errors.Is(got, ErrClosed) {
			t.Fatalf("drainErrOr(empty) = %v, want ErrClosed", got)
		}
		chWithErr := make(chan error, 1)
		chWithErr <- ErrConnectionLost
		if got := drainErrOr(chWithErr, ErrClosed); !errors.Is(got, ErrConnectionLost) {
			t.Fatalf("drainErrOr(ready) = %v, want ErrConnectionLost", got)
		}

		// Enqueue select: closing, done, and ctx.Done (writeCh unbuffered, no reader).
		synctest.Test(t, func(t *testing.T) {
			sClosing := &AttachSession{
				cfg:       attachConfig{maxFrameBytes: 4096},
				writeCh:   make(chan attachWriteReq),
				closing:   make(chan struct{}),
				done:      make(chan struct{}),
				writeDone: make(chan struct{}),
			}
			closingRes := make(chan error, 1)
			go func() {
				closingRes <- sClosing.sendFrame(context.Background(), FrameData, []byte("x"))
			}()
			synctest.Wait()
			close(sClosing.closing)
			if got := <-closingRes; !errors.Is(got, ErrClosed) {
				t.Fatalf("sendFrame enqueue closing = %v, want ErrClosed", got)
			}

			sDone := &AttachSession{
				cfg:       attachConfig{maxFrameBytes: 4096},
				writeCh:   make(chan attachWriteReq),
				closing:   make(chan struct{}),
				done:      make(chan struct{}),
				writeDone: make(chan struct{}),
			}
			doneRes := make(chan error, 1)
			go func() {
				doneRes <- sDone.sendFrame(context.Background(), FrameData, []byte("x"))
			}()
			synctest.Wait()
			close(sDone.done)
			if got := <-doneRes; !errors.Is(got, ErrClosed) {
				t.Fatalf("sendFrame enqueue done = %v, want ErrClosed", got)
			}

			sCtx := &AttachSession{
				cfg:       attachConfig{maxFrameBytes: 4096},
				writeCh:   make(chan attachWriteReq),
				closing:   make(chan struct{}),
				done:      make(chan struct{}),
				writeDone: make(chan struct{}),
			}
			ctx, cancel := context.WithCancel(context.Background())
			res := make(chan error, 1)
			go func() {
				res <- sCtx.sendFrame(ctx, FrameData, []byte("x"))
			}()
			synctest.Wait()
			cancel()
			if got := <-res; !errors.Is(got, context.Canceled) {
				t.Fatalf("sendFrame enqueue ctx.Done = %v, want context.Canceled", got)
			}

			// Wait select: closing, done, writeDone (writeCh buffered so enqueue succeeds, no errCh reply).
			for _, tc := range []struct {
				name    string
				closeFn func(*AttachSession)
				want    error
			}{
				{"closing", func(s *AttachSession) { close(s.closing) }, ErrClosed},
				{"done", func(s *AttachSession) { close(s.done) }, ErrClosed},
				{"writeDone", func(s *AttachSession) { close(s.writeDone) }, ErrConnectionLost},
			} {
				s := &AttachSession{
					cfg:       attachConfig{maxFrameBytes: 4096},
					writeCh:   make(chan attachWriteReq, 1),
					closing:   make(chan struct{}),
					done:      make(chan struct{}),
					writeDone: make(chan struct{}),
				}
				out := make(chan error, 1)
				go func() {
					out <- s.sendFrame(context.Background(), FrameData, []byte("x"))
				}()
				synctest.Wait()
				tc.closeFn(s)
				if got := <-out; !errors.Is(got, tc.want) {
					t.Fatalf("sendFrame wait %s = %v, want %v", tc.name, got, tc.want)
				}
			}
		})

		// 5. writeLoop creditWake write failure (attach.go:1030) and case <-s.done (attach.go:1035).
		gcFail := newGatedRWConn()
		gcFail.writeErr = errors.New("credit write failed")
		close(gcFail.writeGate)
		sCredit := &AttachSession{
			conn:       gcFail,
			channel:    1,
			closeReqCh: make(chan chan error),
			writeCh:    make(chan attachWriteReq),
			creditWake: make(chan struct{}, 1),
			closing:    make(chan struct{}),
			done:       make(chan struct{}),
			writeDone:  make(chan struct{}),
		}
		sCredit.pendingCredit = 64
		sCredit.creditWake <- struct{}{}
		sCredit.writeLoop()
		if !errors.Is(sCredit.terminalErr(), ErrConnectionLost) {
			t.Fatalf("writeLoop credit fail termErr = %v, want ErrConnectionLost", sCredit.terminalErr())
		}

		sLoopClosing := &AttachSession{
			closeReqCh: make(chan chan error),
			writeCh:    make(chan attachWriteReq),
			creditWake: make(chan struct{}, 1),
			closing:    make(chan struct{}),
			done:       make(chan struct{}),
			writeDone:  make(chan struct{}),
		}
		close(sLoopClosing.closing)
		sLoopClosing.writeLoop()

		sLoopDone := &AttachSession{
			closeReqCh: make(chan chan error),
			writeCh:    make(chan attachWriteReq),
			creditWake: make(chan struct{}, 1),
			closing:    make(chan struct{}),
			done:       make(chan struct{}),
			writeDone:  make(chan struct{}),
		}
		close(sLoopDone.done)
		sLoopDone.writeLoop()

		// 6. readLoop deliverFrame returning false for FrameResize, FrameSizeControl, and unknown kind (attach.go:1090, 1103, 1127)
		// plus deliverFrame done branches (attach.go:1137, 1146).
		cDummy, err := NewClient(WithAutoHello(false), WithDialFunc(func(context.Context) (net.Conn, error) {
			a, _ := net.Pipe()
			return a, nil
		}))
		if err != nil {
			t.Fatalf("NewClient dummy: %v", err)
		}
		defer func() { _ = cDummy.Close() }()

		runReadLoopDrop := func(kind FrameKind, payload []byte) {
			var buf bytes.Buffer
			_ = writeBinaryFrame(&buf, 1, kind, payload)
			gc := newGatedRWConn()
			s := &AttachSession{
				client:       cDummy,
				conn:         gc,
				reader:       bufio.NewReader(&buf),
				channel:      1,
				cfg:          attachConfig{maxFrameBytes: 4096},
				recvCh:       make(chan AttachFrame, 1),
				closing:      make(chan struct{}),
				done:         make(chan struct{}),
				readDone:     make(chan struct{}),
				remoteClosed: make(chan struct{}),
			}
			// Fill recvCh and close closing so deliverFrame returns false immediately.
			s.recvCh <- AttachFrame{Kind: FrameData}
			close(s.closing)
			s.readLoop()
		}
		var resizePayload [4]byte
		binary.LittleEndian.PutUint16(resizePayload[0:2], 80)
		binary.LittleEndian.PutUint16(resizePayload[2:4], 24)
		runReadLoopDrop(FrameResize, resizePayload[:])

		var scPayload [5]byte
		binary.LittleEndian.PutUint16(scPayload[0:2], 80)
		binary.LittleEndian.PutUint16(scPayload[2:4], 24)
		scPayload[4] = 1
		runReadLoopDrop(FrameSizeControl, scPayload[:])
		runReadLoopDrop(FrameKind(99), []byte("future"))

		// deliverFrame: fast-path done (1137) and enqueue-select done (1146).
		sDelFast := &AttachSession{
			recvCh:  make(chan AttachFrame),
			closing: make(chan struct{}),
			done:    make(chan struct{}),
		}
		close(sDelFast.done)
		if sDelFast.deliverFrame(AttachFrame{}) {
			t.Fatal("deliverFrame with closed done = true, want false")
		}
		synctest.Test(t, func(t *testing.T) {
			sDelWait := &AttachSession{
				recvCh:  make(chan AttachFrame),
				closing: make(chan struct{}),
				done:    make(chan struct{}),
			}
			okCh := make(chan bool, 1)
			go func() {
				okCh <- sDelWait.deliverFrame(AttachFrame{})
			}()
			synctest.Wait()
			close(sDelWait.done)
			if <-okCh {
				t.Fatal("deliverFrame unblocked by done = true, want false")
			}
		})

		// 7. writeFull io.ErrShortWrite (attach.go:1248) and callPlainHelloFramed maxBytes & write error (attach.go:1287, 1291).
		if wfErr := writeFull(zeroWriteWriter{}, []byte("abc")); !errors.Is(wfErr, io.ErrShortWrite) {
			t.Fatalf("writeFull(zeroWriteWriter) = %v, want io.ErrShortWrite", wfErr)
		}
		if _, hErr := callPlainHelloFramed(io.Discard, bufio.NewReader(strings.NewReader("")), 4, helloRequest{}, cDummy); !errors.Is(hErr, ErrMessageTooLarge) {
			t.Fatalf("callPlainHelloFramed(maxBytes=4) = %v, want ErrMessageTooLarge", hErr)
		}
		if _, hErr := callPlainHelloFramed(failWriteWriter{err: errors.New("broken")}, bufio.NewReader(strings.NewReader("")), 4096, helloRequest{}, cDummy); !errors.Is(hErr, ErrConnectionLost) {
			t.Fatalf("callPlainHelloFramed(write fail) = %v, want ErrConnectionLost", hErr)
		}

		// 8. dialRawStream modeHCConnect with non-default session and autoStart=false error (attach.go:1503-1507).
		// Without explicit socket path, checkHCConnectAutoStart invokes the session socket resolver.
		cHC, err := NewClient(
			WithAutoHello(false),
			WithHCConnect(""),
			WithSession("nonexistent-test-session"),
			WithAutoStart(false),
		)
		if err != nil {
			t.Fatalf("NewClient hc: %v", err)
		}
		defer func() { _ = cHC.Close() }()
		if _, dErr := cHC.dialRawStream(context.Background()); dErr == nil {
			t.Fatal("dialRawStream(modeHCConnect missing socket, autoStart=false) = nil, want error")
		}
		// WithAutoStart(true) and non-default session hits args = append(args, "--session", ...) and fails starting missing hc binary.
		cHC2, err := NewClient(
			WithAutoHello(false),
			WithHCConnect(filepath.Join(t.TempDir(), "missing-hc")),
			WithSession("custom-session"),
			WithAutoStart(true),
		)
		if err != nil {
			t.Fatalf("NewClient hc2: %v", err)
		}
		defer func() { _ = cHC2.Close() }()
		if _, dErr := cHC2.dialRawStream(context.Background()); dErr == nil {
			t.Fatal("dialRawStream(modeHCConnect missing hc binary) = nil, want error")
		}

		// 9. startRawProcessStreamWith pipe failures (attach.go:1554-1562).
		for failAt := 1; failAt <= 2; failAt++ {
			call := 0
			_, pErr := startRawProcessStreamWith(context.Background(), "true", nil, nil, func() (*os.File, *os.File, error) {
				call++
				if call == failAt {
					return nil, nil, errors.New("pipe boom")
				}
				return os.Pipe()
			})
			if pErr == nil || !strings.Contains(pErr.Error(), "pipe") {
				t.Fatalf("startRawProcessStreamWith failAt=%d = %v, want pipe error", failAt, pErr)
			}
		}
		// 10. PutReader chunk loop ctx.Err() cancellation triggers Abort (put.go:555).
		pPut1, pPut2 := net.Pipe()
		defer func() { _ = pPut2.Close() }()
		aborted := make(chan struct{}, 1)
		go func() {
			r := bufio.NewReader(pPut2)
			_, _ = r.ReadBytes('\n') // hello
			_, _ = pPut2.Write([]byte(`{"jsonrpc":"2.0","id":1,"result":{"generation":1,"version":"1.0.0","framed":true,"methods":["hello","terminal.put_begin","terminal.put_chunk","terminal.put_abort"]}}` + "\n"))
			for {
				_, _, payload, rErr := readBinaryFrame(r, MaxAttachFrameBytes)
				if rErr != nil {
					return
				}
				switch {
				case strings.Contains(string(payload), "terminal.put_begin"):
					_ = writeBinaryFrame(pPut2, 0, FrameData, []byte(`{"jsonrpc":"2.0","id":2,"result":{"transfer":"0123456789abcdef"}}`))
				case strings.Contains(string(payload), "terminal.put_chunk"):
					_ = writeBinaryFrame(pPut2, 0, FrameData, []byte(`{"jsonrpc":"2.0","id":3,"result":{"offset":4}}`))
				case strings.Contains(string(payload), "terminal.put_abort"):
					aborted <- struct{}{}
					_ = writeBinaryFrame(pPut2, 0, FrameData, []byte(`{"jsonrpc":"2.0","id":4,"result":{"ok":true}}`))
					return
				}
			}
		}()
		cPut, err := NewClient(WithDialFunc(func(context.Context) (net.Conn, error) { return pPut1, nil }))
		if err != nil {
			t.Fatalf("NewClient put: %v", err)
		}
		defer func() { _ = cPut.Close() }()
		sz := uint64(8)
		// stepCancelCtx returns nil for OpenUpload's 3 ctx.Err() checks (openFramedConn + 2 in fc.call)
		// and context.Canceled on the 4th check at the top of PutReader's chunk loop (put.go:555).
		sctxPut := &stepCancelCtx{Context: context.Background(), failAfter: 3}
		if _, putErr := cPut.Terminals.PutReader(sctxPut, "t1", "a.bin", strings.NewReader("12345678"), &PutReaderOptions{ChunkSize: 4, Size: &sz, TransferID: "0123456789abcdef"}); !errors.Is(putErr, context.Canceled) {
			t.Fatalf("PutReader chunk loop cancel = %v, want context.Canceled", putErr)
		}
		<-aborted
		_ = transport.DefaultGracePeriod
	})
}
