package herdrcore_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/rpctest"
)

// TestHelperProcess acts as a fake `hc connect` child process speaking
// line-delimited JSON-RPC 2.0 over stdin/stdout when GO_WANT_HERDR_HELPER=1.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HERDR_HELPER") != "1" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req struct {
			ID     json.RawMessage `json:"id"`
			Method string          `json:"method"`
		}
		if err := json.Unmarshal(line, &req); err != nil {
			continue
		}
		var result any
		switch req.Method {
		case "hello":
			result = herdrcore.HelloResult{
				Generation: herdrcore.ProtocolGeneration,
				Version:    "0.1.23-subproc",
				Core:       herdrcore.CoreInfo{ID: "sub-1", Name: "subproc"},
				Methods:    []string{"hello", "server.status"},
				Features:   []string{},
			}
		case "server.status":
			result = herdrcore.ServerStatus{
				Core:     herdrcore.CoreInfo{ID: "sub-1", Name: "subproc"},
				Version:  "0.1.23-subproc",
				PID:      999,
				UptimeMS: 500,
				Holders:  []herdrcore.HolderInfo{},
			}
		default:
			result = map[string]any{}
		}
		resp, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0",
			"id":      req.ID,
			"result":  result,
		})
		_, _ = fmt.Fprintf(os.Stdout, "%s\n", resp)
	}
	os.Exit(0)
}

// TestClientConcurrentCalls verifies that multiple goroutines can invoke RPC
// methods concurrently on a single Client and receive out-of-order responses
// matched by JSON-RPC ID.
func TestClientConcurrentCalls(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	release := srv.HoldMethod("server.status")

	var wg sync.WaitGroup
	errs := make(chan error, 2)

	wg.Go(func() {
		_, callErr := client.Server.Status(context.Background())
		errs <- callErr
	})

	// While server.status is held, templates.list must still complete independently.
	if _, err := client.Templates.List(context.Background()); err != nil {
		t.Fatalf("Templates.List() while status held error = %v", err)
	}

	release()
	wg.Wait()
	close(errs)
	for callErr := range errs {
		if callErr != nil {
			t.Fatalf("concurrent Server.Status() error = %v", callErr)
		}
	}
}

// TestClientContextCancellation verifies that canceling a call's context
// unblocks the caller immediately without corrupting subsequent calls on the
// same connection.
func TestClientContextCancellation(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	if err := client.Connect(context.Background()); err != nil {
		t.Fatalf("Connect() error = %v", err)
	}

	release := srv.HoldMethod("server.status")
	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		_, callErr := client.Server.Status(ctx)
		done <- callErr
	}()

	cancel()
	if err := <-done; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled Server.Status() error = %v, want context.Canceled", err)
	}
	release()

	// Connection must remain healthy for subsequent calls.
	if _, err := client.Templates.List(context.Background()); err != nil {
		t.Fatalf("Templates.List() after cancellation error = %v", err)
	}
}

// TestClientMaxMessageBytes verifies that messages exceeding WithMaxMessageBytes
// fail with ErrMessageTooLarge.
func TestClientMaxMessageBytes(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t, herdrcore.WithMaxMessageBytes(128))
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	_, err = client.Server.Status(context.Background())
	if !errors.Is(err, herdrcore.ErrMessageTooLarge) && !errors.Is(err, herdrcore.ErrConnectionLost) {
		t.Fatalf("oversized response error = %v, want ErrMessageTooLarge or ErrConnectionLost", err)
	}
}

// TestClientUnixSocket verifies direct Unix socket connection against a
// temporary short socket server and verifies ErrCoreNotRunning when no core
// is listening.
func TestClientUnixSocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix socket test skipped on Windows")
	}
	clearHerdrEnv(t)

	// Missing socket returns ErrCoreNotRunning without starting anything.
	missingSock := filepath.Join(shortSocketDir(t), "missing.sock")
	assertNotRealSocket(t, missingSock)
	missingClient, err := herdrcore.NewClient(
		herdrcore.WithSocketPath(missingSock),
		herdrcore.WithVerifySocketOwner(false),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = missingClient.Close() }()
	if _, callErr := missingClient.Server.Status(context.Background()); !errors.Is(callErr, herdrcore.ErrCoreNotRunning) {
		t.Fatalf("missing socket error = %v, want ErrCoreNotRunning", callErr)
	}

	// Temporary Unix socket server succeeds.
	srv := rpctest.NewSocketServer(t)
	assertNotRealSocket(t, srv.SocketPath())
	srv.HandleResult("hello", herdrcore.HelloResult{
		Generation: herdrcore.ProtocolGeneration,
		Version:    "0.1.23-sock",
		Core:       herdrcore.CoreInfo{ID: "sock-1", Name: "sock"},
		Methods:    []string{"hello", "server.status"},
		Features:   []string{},
	})
	srv.HandleResult("server.status", herdrcore.ServerStatus{
		Core:     herdrcore.CoreInfo{ID: "sock-1", Name: "sock"},
		Version:  "0.1.23-sock",
		PID:      123,
		UptimeMS: 2500,
		Holders:  []herdrcore.HolderInfo{},
	})

	client, err := herdrcore.NewClient(
		herdrcore.WithSocketPath(srv.SocketPath()),
		herdrcore.WithVerifySocketOwner(false),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	st, err := client.Server.Status(context.Background())
	if err != nil {
		t.Fatalf("Server.Status() over Unix socket error = %v", err)
	}
	if st.Uptime() != 2500*time.Millisecond {
		t.Fatalf("Uptime() = %v, want 2.5s", st.Uptime())
	}
}

// TestClientHCConnectDoesNotAutoStart verifies that WithHCConnect refuses to
// spawn hc when no core is listening unless WithAutoStart(true) is set.
func TestClientHCConnectDoesNotAutoStart(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix socket probe test skipped on Windows")
	}
	clearHerdrEnv(t)

	tmpDir := shortSocketDir(t)
	t.Setenv("XDG_RUNTIME_DIR", tmpDir)
	resolved, err := herdrcore.ResolveSocketPath("isolated")
	if err != nil {
		t.Fatalf("ResolveSocketPath() error = %v", err)
	}
	assertNotRealSocket(t, resolved)

	client, err := herdrcore.NewClient(
		herdrcore.WithSession("isolated"),
		herdrcore.WithHCConnect("/nonexistent/hc-should-not-run"),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	if _, err := client.Server.Status(context.Background()); !errors.Is(err, herdrcore.ErrCoreNotRunning) {
		t.Fatalf("WithHCConnect without autoStart error = %v, want ErrCoreNotRunning", err)
	}
}

// TestClientCommandSubprocess verifies JSON-RPC communication over stdin/stdout
// using a fake child process started with separate arguments.
func TestClientCommandSubprocess(t *testing.T) {
	t.Parallel()

	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable() error = %v", err)
	}
	client, err := herdrcore.NewClient(
		herdrcore.WithCommand(exe, "-test.run=^TestHelperProcess$"),
		herdrcore.WithEnv([]string{"GO_WANT_HERDR_HELPER=1"}),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	st, err := client.Server.Status(context.Background())
	if err != nil {
		t.Fatalf("Server.Status() over subprocess error = %v", err)
	}
	if st.Version != "0.1.23-subproc" {
		t.Fatalf("Version = %q, want %q", st.Version, "0.1.23-subproc")
	}
}

// TestClientProtocolVersionErrors verifies typed ProtocolVersionError for
// generation mismatch and unsupported methods, including found and required
// version fields.
func TestClientProtocolVersionErrors(t *testing.T) {
	t.Parallel()

	t.Run("generation_mismatch", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t,
			herdrcoretest.WithGeneration(2),
			herdrcoretest.WithVersion("2.0.0"),
		)
		client, err := srv.Client(t)
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}

		_, err = client.Server.Status(context.Background())
		if !errors.Is(err, herdrcore.ErrUnsupportedGeneration) {
			t.Fatalf("error = %v, want ErrUnsupportedGeneration", err)
		}
		var pve *herdrcore.ProtocolVersionError
		if !errors.As(err, &pve) {
			t.Fatalf("errors.As(ProtocolVersionError) = false for %T", err)
		}
		if pve.RequiredGeneration != herdrcore.ProtocolGeneration {
			t.Fatalf("RequiredGeneration = %d, want %d", pve.RequiredGeneration, herdrcore.ProtocolGeneration)
		}
	})

	t.Run("method_not_supported_from_hello", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t,
			herdrcoretest.WithVersion("0.1.10"),
			herdrcoretest.WithMethods("hello", "server.status"),
		)
		client, err := srv.Client(t)
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}

		_, err = client.Templates.List(context.Background())
		if !errors.Is(err, herdrcore.ErrMethodNotSupported) {
			t.Fatalf("error = %v, want ErrMethodNotSupported", err)
		}
		var pve *herdrcore.ProtocolVersionError
		if !errors.As(err, &pve) {
			t.Fatalf("errors.As(ProtocolVersionError) = false")
		}
		if pve.Method != "templates.list" || pve.ServerVersion != "0.1.10" {
			t.Fatalf("ProtocolVersionError = %+v, want Method=templates.list ServerVersion=0.1.10", pve)
		}
	})
}

// TestClientUnknownResponseFieldsAndMarshalRoundTrip verifies that unknown
// fields from future herdr-core versions are accepted without error and that
// json.Marshal preserves response fields cleanly.
func TestClientUnknownResponseFieldsAndMarshalRoundTrip(t *testing.T) {
	t.Parallel()

	srv := rpctest.NewMemoryServer(t)
	srv.HandleResult("hello", map[string]any{
		"generation":   1,
		"version":      "0.9.0",
		"core":         map[string]any{"id": "c1", "name": "box"},
		"framed":       false,
		"methods":      []string{"hello", "server.status"},
		"features":     []string{"future_feature"},
		"future_field": "ignored_gracefully",
	})
	srv.HandleResult("server.status", map[string]any{
		"core":         map[string]any{"id": "c1", "name": "box"},
		"version":      "0.9.0",
		"pid":          42,
		"uptime_ms":    1000,
		"holders":      []any{},
		"live":         1,
		"finished":     0,
		"future_extra": true,
	})

	client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
		return srv.ClientConn(), nil
	}))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	defer func() { _ = client.Close() }()

	st, err := client.Server.Status(context.Background())
	if err != nil {
		t.Fatalf("Server.Status() error = %v", err)
	}
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatalf("json.Marshal(ServerStatus) error = %v", err)
	}
	var roundTrip herdrcore.ServerStatus
	if err := json.Unmarshal(raw, &roundTrip); err != nil {
		t.Fatalf("json.Unmarshal(ServerStatus) error = %v", err)
	}
	if roundTrip.PID != 42 || roundTrip.UptimeMS != 1000 || roundTrip.Core.ID != "c1" {
		t.Fatalf("round-trip ServerStatus = %+v", roundTrip)
	}
}

// TestClientClose verifies Close is idempotent and subsequent calls return ErrClosed.
func TestClientClose(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("first Close() error = %v", err)
	}
	if err := client.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}
	if _, err := client.Server.Status(context.Background()); !errors.Is(err, herdrcore.ErrClosed) {
		t.Fatalf("call after Close() error = %v, want ErrClosed", err)
	}
}

// clientAuditPartialConn wraps a net.Conn to simulate partial writes (chunking
// each Write into small slices) and optional failure mid-write after failAfter
// bytes have been written to the wire.
type clientAuditPartialConn struct {
	// Conn is the underlying net.Conn being wrapped.
	net.Conn
	// chunkSize is the maximum bytes written per underlying Write call.
	chunkSize int
	// failAfter triggers a mid-write disconnect once total written bytes reach it.
	failAfter int
	// written tracks cumulative bytes written so far.
	written int
	// mu guards failAfter and written.
	mu sync.Mutex
}

// Write writes b in small chunks and optionally simulates a mid-write disconnect.
func (p *clientAuditPartialConn) Write(b []byte) (int, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	total := 0
	for len(b) > 0 {
		step := min(len(b), p.chunkSize)
		if p.failAfter > 0 && p.written+step > p.failAfter {
			rem := p.failAfter - p.written
			if rem > 0 {
				n, _ := p.Conn.Write(b[:rem])
				p.written += n
				total += n
			}
			_ = p.Close()
			return total, errors.New("simulated mid-write disconnect")
		}
		n, err := p.Conn.Write(b[:step])
		p.written += n
		total += n
		if err != nil {
			return total, err
		}
		b = b[n:]
	}
	return total, nil
}

// TestClientAuditCloseRace verifies concurrent Connect, Call, and Close do not
// race or deadlock and never run duplicate hello handshakes.
func TestClientAuditCloseRace(t *testing.T) {
	t.Parallel()

	for range 20 {
		var helloCalls atomic.Int32
		srv := rpctest.NewMemoryServer(t)
		srv.Handle("hello", func(_ context.Context, _ json.RawMessage) (any, error) {
			helloCalls.Add(1)
			return herdrcore.HelloResult{
				Generation: herdrcore.ProtocolGeneration,
				Version:    "0.1.23-test",
				Core:       herdrcore.CoreInfo{ID: "r1", Name: "r1"},
				Methods:    []string{"hello", "server.status"},
				Features:   []string{},
			}, nil
		})
		srv.HandleResult("server.status", herdrcore.ServerStatus{
			Core:     herdrcore.CoreInfo{ID: "r1", Name: "r1"},
			Version:  "0.1.23-test",
			PID:      1,
			UptimeMS: 10,
			Holders:  []herdrcore.HolderInfo{},
		})

		client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			return srv.ClientConn(), nil
		}))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		var wg sync.WaitGroup
		for range 4 {
			wg.Go(func() {
				_, _ = client.Server.Status(context.Background())
			})
		}
		wg.Go(func() {
			_ = client.Close()
		})
		wg.Wait()

		if n := helloCalls.Load(); n > 1 {
			t.Fatalf("hello called %d times on a single connection, want <= 1", n)
		}
	}
}

// TestClientAuditDelayedResponseAndMonotonicIDs verifies that JSON-RPC IDs are
// never reused after cancellation and that a delayed response for a canceled
// request is safely discarded without affecting subsequent calls.
func TestClientAuditDelayedResponseAndMonotonicIDs(t *testing.T) {
	t.Parallel()

	var seenIDs []int64
	var mu sync.Mutex
	allowDelayed := make(chan struct{})
	firstReqArrived := make(chan struct{})

	client := newEventsTestClient(t, func(conn net.Conn, _ int) {
		sc := bufio.NewScanner(conn)
		var delayedID json.RawMessage
		for sc.Scan() {
			var req struct {
				ID     json.RawMessage `json:"id"`
				Method string          `json:"method"`
			}
			if err := json.Unmarshal(sc.Bytes(), &req); err != nil {
				return
			}
			var idNum int64
			_ = json.Unmarshal(req.ID, &idNum)
			mu.Lock()
			seenIDs = append(seenIDs, idNum)
			mu.Unlock()

			switch req.Method {
			case "hello":
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result": herdrcore.HelloResult{
						Generation: herdrcore.ProtocolGeneration,
						Version:    "0.1.23-test",
						Core:       herdrcore.CoreInfo{ID: "id-1", Name: "id-1"},
						Methods:    []string{"hello", "server.status", "templates.list"},
						Features:   []string{},
					},
				})
			case "server.status":
				delayedID = append(json.RawMessage(nil), req.ID...)
				close(firstReqArrived)
				go func(id json.RawMessage) {
					<-allowDelayed
					_ = eventsTestWriteJSON(conn, map[string]any{
						"jsonrpc": "2.0",
						"id":      id,
						"result": herdrcore.ServerStatus{
							Core:     herdrcore.CoreInfo{ID: "stale", Name: "stale"},
							Version:  "stale",
							PID:      999,
							UptimeMS: 1,
							Holders:  []herdrcore.HolderInfo{},
						},
					})
				}(delayedID)
			case "templates.list":
				// Flush the delayed response for the canceled call first, then reply to this call.
				close(allowDelayed)
				_ = eventsTestWriteJSON(conn, map[string]any{
					"jsonrpc": "2.0",
					"id":      req.ID,
					"result":  map[string]any{"templates": []any{}},
				})
			}
		}
	})

	ctx1, cancel1 := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := client.Server.Status(ctx1)
		errCh <- err
	}()

	<-firstReqArrived
	cancel1()
	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled call error = %v, want context.Canceled", err)
	}

	if _, err := client.Templates.List(context.Background()); err != nil {
		t.Fatalf("Templates.List() after delayed response error = %v", err)
	}

	mu.Lock()
	defer mu.Unlock()
	for i := 1; i < len(seenIDs); i++ {
		if seenIDs[i] <= seenIDs[i-1] {
			t.Fatalf("non-monotonic JSON-RPC IDs observed: %v", seenIDs)
		}
	}
}

// TestClientAuditPartialWriteAndOversizedRequest verifies that:
//  1. A partial write that drops mid-frame on a mutating RPC returns
//     UnknownOutcomeError (ErrUnknownOutcome).
//  2. An oversized outbound request fails with ErrMessageTooLarge while keeping
//     the connection intact for subsequent calls.
//  3. A pre-canceled context on a mutating call returns context.Canceled rather
//     than ErrUnknownOutcome.
//  4. Hello with Framed: true on the shared plain connection is rejected.
func TestClientAuditPartialWriteAndOversizedRequest(t *testing.T) {
	t.Parallel()

	t.Run("partial_write_drop_mutating_returns_unknown_outcome", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t)
		var wrapped *clientAuditPartialConn
		client, err := herdrcore.NewClient(herdrcore.WithDialFunc(func(_ context.Context) (net.Conn, error) {
			cConn, sConn := net.Pipe()
			go func() {
				defer func() { _ = sConn.Close() }()
				// Answer hello then wait for mutating call to drop mid-write.
				sc := bufio.NewScanner(sConn)
				if sc.Scan() {
					var req struct {
						ID json.RawMessage `json:"id"`
					}
					_ = json.Unmarshal(sc.Bytes(), &req)
					_ = eventsTestWriteJSON(sConn, map[string]any{
						"jsonrpc": "2.0",
						"id":      req.ID,
						"result": herdrcore.HelloResult{
							Generation: herdrcore.ProtocolGeneration,
							Version:    "0.1.23-test",
							Core:       herdrcore.CoreInfo{ID: "pw", Name: "pw"},
							Methods:    []string{"hello", "server.stop"},
							Features:   []string{},
						},
					})
				}
				buf := make([]byte, 16)
				for {
					if _, err := sConn.Read(buf); err != nil {
						return
					}
				}
			}()
			wrapped = &clientAuditPartialConn{Conn: cConn, chunkSize: 4}
			return wrapped, nil
		}))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		defer func() { _ = client.Close() }()
		_ = srv

		if connErr := client.Connect(context.Background()); connErr != nil {
			t.Fatalf("Connect() error = %v", connErr)
		}
		// Force a mid-write disconnect 10 bytes into the next request.
		wrapped.mu.Lock()
		wrapped.failAfter = wrapped.written + 10
		wrapped.mu.Unlock()

		_, err = client.Server.Stop(context.Background())
		if !errors.Is(err, herdrcore.ErrUnknownOutcome) {
			t.Fatalf("Server.Stop() mid-write drop error = %v, want ErrUnknownOutcome", err)
		}
	})

	t.Run("oversized_outbound_request_keeps_connection_alive", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t)
		client, err := srv.Client(t, herdrcore.WithMaxMessageBytes(2048))
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}
		if connErr := client.Connect(context.Background()); connErr != nil {
			t.Fatalf("Connect() error = %v", connErr)
		}

		// Oversized terminal.send request must fail locally with ErrMessageTooLarge.
		bigText := string(make([]byte, 4096))
		_, err = client.Terminals.Send(context.Background(), "t1", bigText, nil)
		if !errors.Is(err, herdrcore.ErrMessageTooLarge) {
			t.Fatalf("oversized Send() error = %v, want ErrMessageTooLarge", err)
		}
		if errors.Is(err, herdrcore.ErrUnknownOutcome) {
			t.Fatalf("oversized pre-write rejection must not return ErrUnknownOutcome: %v", err)
		}

		// Connection must remain healthy after pre-write rejection.
		if _, err := client.Server.Status(context.Background()); err != nil {
			t.Fatalf("Server.Status() after oversized request error = %v", err)
		}
	})

	t.Run("precanceled_mutating_call_is_not_unknown_outcome", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t)
		client, err := srv.Client(t)
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}
		if connErr := client.Connect(context.Background()); connErr != nil {
			t.Fatalf("Connect() error = %v", connErr)
		}

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		_, err = client.Server.Stop(ctx)
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("pre-canceled Stop() error = %v, want context.Canceled", err)
		}
		if errors.Is(err, herdrcore.ErrUnknownOutcome) {
			t.Fatalf("pre-canceled Stop() must not report ErrUnknownOutcome: %v", err)
		}
	})

	t.Run("hello_framed_rejected_on_shared_plain_connection", func(t *testing.T) {
		t.Parallel()
		srv := herdrcoretest.NewServer(t)
		client, err := srv.Client(t)
		if err != nil {
			t.Fatalf("srv.Client() error = %v", err)
		}
		framed := true
		if _, err := client.Hello(context.Background(), &herdrcore.HelloOptions{Framed: &framed}); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("Hello(Framed: true) error = %v, want ErrInvalidParams", err)
		}
	})
}

// TestClientNilContextAndAutoStartOption verifies nil contexts are rejected
// and WithAutoStart(true) attempts to spawn the configured binary.
func TestClientNilContextAndAutoStartOption(t *testing.T) {
	t.Parallel()

	srv := herdrcoretest.NewServer(t)
	client, err := srv.Client(t)
	if err != nil {
		t.Fatalf("srv.Client() error = %v", err)
	}

	var nilCtx context.Context
	if connectErr := client.Connect(nilCtx); !errors.Is(connectErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Connect(nil) error = %v, want ErrInvalidParams", connectErr)
	}
	if _, helloErr := client.Hello(nilCtx, nil); !errors.Is(helloErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Hello(nil) error = %v, want ErrInvalidParams", helloErr)
	}
	if _, statusErr := client.Server.Status(nilCtx); !errors.Is(statusErr, herdrcore.ErrInvalidParams) {
		t.Fatalf("Status(nil) error = %v, want ErrInvalidParams", statusErr)
	}

	autoClient, err := herdrcore.NewClient(
		herdrcore.WithHCConnect("/nonexistent/hc-binary"),
		herdrcore.WithAutoStart(true),
		herdrcore.WithSession("scratch"),
	)
	if err != nil {
		t.Fatalf("NewClient(WithAutoStart) error = %v", err)
	}
	defer func() { _ = autoClient.Close() }()
	if _, statusErr := autoClient.Server.Status(context.Background()); statusErr == nil {
		t.Fatal("expected error spawning nonexistent hc binary")
	}
}
