package herdrcore

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"os"
	"runtime"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/jsonrpc"
)

// TestClientLifecycleAndConfigPaths verifies client connection setup,
// handshake validation, invocation timeouts, and close behavior.
func TestClientLifecycleAndConfigPaths(t *testing.T) {
	t.Parallel()

	t.Run("close_returns_tracked_closer_error", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient()
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		boom := errors.New("closer boom")
		if tErr := c.trackCloser(errCloser{err: boom}); tErr != nil {
			t.Fatalf("trackCloser() error = %v", tErr)
		}
		if cErr := c.Close(); !errors.Is(cErr, boom) {
			t.Fatalf("Close() = %v, want boom", cErr)
		}
	})

	t.Run("hello_discover_and_read_decode_errors", func(t *testing.T) {
		t.Parallel()
		newPlainClient := func(autoHello bool, replyFn func(method string) any) *Client {
			cl, err := NewClient(
				WithAutoHello(autoHello),
				WithDialFunc(func(_ context.Context) (net.Conn, error) {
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
							_ = enc.Encode(map[string]any{
								"jsonrpc": "2.0",
								"id":      req.ID,
								"result":  replyFn(req.Method),
							})
						}
					}()
					return cConn, nil
				}),
			)
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			t.Cleanup(func() { _ = cl.Close() })
			return cl
		}

		// Manual Hello with missing generation+version -> ErrInvalidResponse (client.go:222).
		cBadHello := newPlainClient(false, func(string) any { return map[string]any{} })
		if _, err := cBadHello.Hello(context.Background(), nil); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("Hello({}) = %v, want ErrInvalidResponse", err)
		}

		// Manual Hello with wrong generation -> ErrUnsupportedGeneration (client.go:230).
		cWrongGen := newPlainClient(false, func(string) any {
			return map[string]any{"generation": 99, "version": "9.0", "core": map[string]any{"id": "c", "name": "c"}}
		})
		if _, err := cWrongGen.Hello(context.Background(), nil); !errors.Is(err, ErrUnsupportedGeneration) {
			t.Fatalf("Hello(gen 99) = %v, want ErrUnsupportedGeneration", err)
		}

		// Auto-hello with missing generation+version (client.go:508) and wrong generation (client.go:516).
		cAutoBad := newPlainClient(true, func(string) any { return map[string]any{} })
		if err := cAutoBad.Connect(context.Background()); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("Connect(auto-hello {}) = %v, want ErrInvalidResponse", err)
		}
		cAutoWrong := newPlainClient(true, func(string) any {
			return map[string]any{"generation": 99, "version": "9.0", "core": map[string]any{"id": "c", "name": "c"}}
		})
		if err := cAutoWrong.Connect(context.Background()); !errors.Is(err, ErrUnsupportedGeneration) {
			t.Fatalf("Connect(auto-hello gen 99) = %v, want ErrUnsupportedGeneration", err)
		}

		// Discover returning empty/non-object JSON -> ErrInvalidResponse (client.go:255, 260).
		cBadDisc := newPlainClient(false, func(string) any { return "not-an-object" })
		if _, err := cBadDisc.Discover(context.Background()); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("Discover(string) = %v, want ErrInvalidResponse", err)
		}

		// Read call receiving unmarshalable type -> ErrInvalidResponse (client.go:364).
		cBadDecode := newPlainClient(false, func(string) any { return "not-a-struct" })
		var dst struct {
			OK bool `json:"ok"`
		}
		if err := cBadDecode.callWithOptions(context.Background(), "server.status", nil, &dst, callOptions{}); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("callWithOptions(bad decode) = %v, want ErrInvalidResponse", err)
		}

		// callWithOptions on closed client -> ErrClosed (client.go:311).
		_ = cBadDecode.Close()
		if err := cBadDecode.callWithOptions(context.Background(), "server.status", nil, &dst, callOptions{}); !errors.Is(err, ErrClosed) {
			t.Fatalf("callWithOptions(closed) = %v, want ErrClosed", err)
		}
	})

	t.Run("ensure_rpc_and_init_primary_edges", func(t *testing.T) {
		t.Parallel()
		// Close while another goroutine is mid-dial hits ensureRPC closeCtx.Done() (client.go:409)
		// and initPrimaryRPC dial-error after Close (client.go:458).
		dialStarted := make(chan struct{})
		releaseDial := make(chan struct{})
		var cRace *Client
		cRace, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			close(dialStarted)
			<-releaseDial
			return nil, ErrCoreNotRunning
		}))

		err1 := make(chan error, 1)
		err2 := make(chan error, 1)
		go func() {
			_, e := cRace.ensureRPC(context.Background(), true)
			err1 <- e
		}()
		<-dialStarted
		go func() {
			_, e := cRace.ensureRPC(context.Background(), true)
			err2 <- e
		}()
		_ = cRace.Close()
		close(releaseDial)
		if e := <-err1; !errors.Is(e, ErrClosed) {
			t.Fatalf("first ensureRPC = %v, want ErrClosed", e)
		}
		if e := <-err2; !errors.Is(e, ErrClosed) {
			t.Fatalf("second ensureRPC = %v, want ErrClosed", e)
		}

		// initPrimaryRPC with existing != nil and needHello == true (client.go:441-450):
		// first connect without autoHello, then call initPrimaryRPC(true) to run auto-hello on existing rpc.
		cReuse, _ := NewClient(
			WithAutoHello(true),
			WithDialFunc(func(_ context.Context) (net.Conn, error) {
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
						_ = enc.Encode(map[string]any{
							"jsonrpc": "2.0", "id": req.ID,
							"result": map[string]any{"generation": 1, "version": "0.1.23", "core": map[string]any{"id": "c", "name": "c"}, "methods": []string{"hello"}, "features": []string{}},
						})
					}
				}()
				return cConn, nil
			}),
		)
		defer func() { _ = cReuse.Close() }()
		if _, err := cReuse.initPrimaryRPC(context.Background(), false); err != nil {
			t.Fatalf("initPrimaryRPC(false) error = %v", err)
		}
		if _, err := cReuse.initPrimaryRPC(context.Background(), true); err != nil {
			t.Fatalf("initPrimaryRPC(true on existing) error = %v", err)
		}

		// Same path when auto-hello on existing rpc fails -> drops rpc (client.go:444-447).
		cReuseFail, _ := NewClient(
			WithAutoHello(true),
			WithDialFunc(func(_ context.Context) (net.Conn, error) {
				cConn, sConn := net.Pipe()
				go func() {
					defer func() { _ = sConn.Close() }()
					dec := json.NewDecoder(sConn)
					enc := json.NewEncoder(sConn)
					for {
						var req struct {
							ID json.RawMessage `json:"id"`
						}
						if dErr := dec.Decode(&req); dErr != nil {
							return
						}
						_ = enc.Encode(map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": map[string]any{}})
					}
				}()
				return cConn, nil
			}),
		)
		defer func() { _ = cReuseFail.Close() }()
		if _, err := cReuseFail.initPrimaryRPC(context.Background(), false); err != nil {
			t.Fatalf("initPrimaryRPC(false) error = %v", err)
		}
		if _, err := cReuseFail.initPrimaryRPC(context.Background(), true); !errors.Is(err, ErrInvalidResponse) {
			t.Fatalf("initPrimaryRPC(true failing) = %v, want ErrInvalidResponse", err)
		}

		// Auto-hello interrupted by Client.Close() returns ErrClosed (client.go:482).
		helloArrived := make(chan struct{})
		var cHelloClose *Client
		cHelloClose, _ = NewClient(WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				buf := make([]byte, 512)
				_, _ = sConn.Read(buf)
				close(helloArrived)
				_, _ = sConn.Read(buf)
			}()
			return cConn, nil
		}))
		go func() {
			<-helloArrived
			_ = cHelloClose.Close()
		}()
		if err := cHelloClose.Connect(context.Background()); !errors.Is(err, ErrClosed) {
			t.Fatalf("Connect(close during hello) = %v, want ErrClosed", err)
		}
	})

	t.Run("dial_transport_translate_and_autostart_edges", func(t *testing.T) {
		t.Parallel()
		c, _ := NewClient()
		defer func() { _ = c.Close() }()

		// dialTransport with canceled ctx (client.go:551) and unknown mode (client.go:618).
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := c.dialTransport(canceled); !errors.Is(err, context.Canceled) {
			t.Fatalf("dialTransport(canceled) = %v, want context.Canceled", err)
		}
		c.cfg.mode = transportMode(99)
		if _, err := c.dialTransport(context.Background()); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("dialTransport(unknown mode) = %v, want ErrInvalidParams", err)
		}

		// dialTransport modeUnixSocket with empty socketPath and invalid session (client.go:565-570).
		cUnix, _ := NewClient()
		defer func() { _ = cUnix.Close() }()
		cUnix.cfg.socketPath = ""
		cUnix.cfg.session = "../invalid"
		if _, err := cUnix.dialTransport(context.Background()); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("dialTransport(invalid session) = %v, want ErrInvalidParams", err)
		}

		// dialTransport modeHCConnect with autoStart=true and a real executable (client.go:603).
		if runtime.GOOS != "windows" {
			exe, err := os.Executable()
			if err != nil {
				t.Fatalf("os.Executable: %v", err)
			}
			cHC, _ := NewClient(WithHCConnect(exe), WithAutoStart(true))
			defer func() { _ = cHC.Close() }()
			conn, err := cHC.dialTransport(context.Background())
			if err != nil {
				t.Fatalf("dialTransport(modeHCConnect) error = %v", err)
			}
			_ = conn.Close()
		}

		// translateCallError with populated helloState on CodeMethodNotFound (client.go:667)
		// and jsonrpc.ErrInvalidResponse for read/write (client.go:704-709).
		c.helloState = &HelloResult{Generation: 1, Version: "0.1.23"}
		var pve *ProtocolVersionError
		errMNF := c.translateCallError("future.method", &jsonrpc.RPCError{Code: jsonrpc.CodeMethodNotFound, Message: "no"}, false)
		if !errors.As(errMNF, &pve) || pve.ServerVersion != "0.1.23" {
			t.Fatalf("translateCallError(MNF with hs) = %v", errMNF)
		}
		if err := c.translateCallError("server.status", jsonrpc.ErrInvalidResponse, false); !errors.Is(err, ErrInvalidResponse) || errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("translateCallError(read ErrInvalidResponse) = %v", err)
		}
		if err := c.translateCallError("server.stop", jsonrpc.ErrInvalidResponse, true); !errors.Is(err, ErrUnknownOutcome) {
			t.Fatalf("translateCallError(write ErrInvalidResponse) = %v", err)
		}

		// checkHCConnectAutoStart branches (client.go:739, 742, 745, 749).
		if err := checkHCConnectAutoStart(context.Background(), false, "", func(string) (string, error) {
			return "", ErrInvalidParams
		}, nil); !errors.Is(err, ErrInvalidParams) {
			t.Fatalf("checkHCConnectAutoStart(resolve err) = %v", err)
		}
		if err := checkHCConnectAutoStart(canceled, false, "/x.sock", nil, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("checkHCConnectAutoStart(canceled) = %v", err)
		}
		if err := checkHCConnectAutoStart(context.Background(), false, "", func(string) (string, error) {
			return "", nil
		}, nil); !errors.Is(err, ErrCoreNotRunning) {
			t.Fatalf("checkHCConnectAutoStart(empty path) = %v", err)
		}
		probeCtx, probeCancel := context.WithCancel(context.Background())
		if err := checkHCConnectAutoStart(probeCtx, false, "/x.sock", nil, func(context.Context, string) bool {
			probeCancel()
			return false
		}); !errors.Is(err, context.Canceled) {
			t.Fatalf("checkHCConnectAutoStart(cancel in probe) = %v", err)
		}

		// Remaining client.go lines: 161 (rpc.Close error), 202 (Hello ensureRPC err),
		// 285 (callWithOptions canceled ctx), 308/311 (invoke canceled/closed).
		closeBoom := errors.New("conn close boom")
		cCloseRPC, _ := NewClient(
			WithAutoHello(false),
			WithDialFunc(func(_ context.Context) (net.Conn, error) {
				c1, c2 := net.Pipe()
				t.Cleanup(func() { _ = c2.Close() })
				return &failCloseConn{Conn: c1, closeErr: closeBoom}, nil
			}),
		)
		if err := cCloseRPC.Connect(context.Background()); err != nil {
			t.Fatalf("Connect(failCloseConn) error = %v", err)
		}
		_ = cCloseRPC.Close()
		if _, err := cCloseRPC.Hello(context.Background(), nil); !errors.Is(err, ErrClosed) {
			t.Fatalf("Hello(closed) = %v, want ErrClosed", err)
		}
		if err := c.callWithOptions(canceled, "server.status", nil, nil, callOptions{}); !errors.Is(err, context.Canceled) {
			t.Fatalf("callWithOptions(canceled) = %v, want context.Canceled", err)
		}
		if err := c.invoke(canceled, nil, "server.status", nil, nil, callOptions{}); !errors.Is(err, context.Canceled) {
			t.Fatalf("invoke(canceled) = %v, want context.Canceled", err)
		}
		if err := cCloseRPC.invoke(context.Background(), nil, "server.status", nil, nil, callOptions{}); !errors.Is(err, ErrClosed) {
			t.Fatalf("invoke(closed) = %v, want ErrClosed", err)
		}
	})
}

// failCloseConn wraps net.Conn and returns closeErr from Close.
type failCloseConn struct {
	// Conn is the underlying net.Conn.
	net.Conn
	// closeErr is returned by Close.
	closeErr error
}

// Close closes the underlying connection and returns closeErr.
func (f *failCloseConn) Close() error {
	_ = f.Conn.Close()
	return f.closeErr
}

// errCloser is an io.Closer whose Close always returns err.
type errCloser struct {
	// err is returned by Close.
	err error
}

// Close returns e.err.
func (e errCloser) Close() error { return e.err }
