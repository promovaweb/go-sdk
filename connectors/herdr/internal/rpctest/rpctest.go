// Package rpctest provides a fake JSON-RPC 2.0 server for unit tests, running
// either in memory over net.Pipe or on a short temporary Unix domain socket.
//
// The server supports per-method handlers, artificial delays, deterministic
// out-of-order responses, server-initiated notifications, mid-message drops,
// call recording, and clear test failures on unexpected method calls.
package rpctest

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// maxPortableUnixSocketPath is the conservative sockaddr_un path limit
// (103 bytes excluding NUL) so temporary sockets work on both Linux (108) and
// macOS (104).
const maxPortableUnixSocketPath = 103

// Framing selects the wire framing used by [Server].
type Framing int

const (
	// FramingLine encodes one JSON message per line terminated by '\n'.
	FramingLine Framing = iota
	// FramingContentLength encodes messages with "Content-Length: <N>\r\n\r\n"
	// headers.
	FramingContentLength
)

// Option configures a [Server].
type Option func(*serverConfig)

// serverConfig holds optional settings for [NewMemoryServer] and
// [NewSocketServer].
type serverConfig struct {
	// framing selects line-delimited or Content-Length framing.
	framing Framing
	// allowUnexpected suppresses automatic t.Errorf on unregistered methods.
	allowUnexpected bool
}

// WithFraming sets the wire framing used by the fake server.
func WithFraming(f Framing) Option {
	return func(c *serverConfig) {
		c.framing = f
	}
}

// AllowUnexpected disables automatic t.Errorf when a client invokes an
// unregistered method. The server still replies with JSON-RPC error -32601.
func AllowUnexpected() Option {
	return func(c *serverConfig) {
		c.allowUnexpected = true
	}
}

// RPCError can be returned by a [HandlerFunc] to produce a JSON-RPC error
// response with a specific code, message, and optional data payload.
type RPCError struct {
	// Code is the numeric JSON-RPC error code.
	Code int `json:"code"`
	// Message is the human-readable error message.
	Message string `json:"message"`
	// Data holds optional structured error data.
	Data any `json:"data,omitempty"`
}

// Error implements the error interface.
func (e *RPCError) Error() string {
	return fmt.Sprintf("rpctest: json-rpc error %d: %s", e.Code, e.Message)
}

// HandlerFunc handles one incoming JSON-RPC request on [Server].
type HandlerFunc func(ctx context.Context, params json.RawMessage) (any, error)

// RecordedCall stores a copy of one request or notification received by
// [Server].
type RecordedCall struct {
	// Method is the JSON-RPC method name.
	Method string
	// Params holds a copy of the raw JSON params.
	Params json.RawMessage
	// ID holds a copy of the raw JSON id, empty for notifications.
	ID json.RawMessage
	// IsNotification is true when the message had no id.
	IsNotification bool
}

// dropSpec configures a mid-message drop triggered by a method call.
type dropSpec struct {
	// partial holds raw bytes written right before closing the connection.
	partial []byte
}

// peerConn tracks one active server-side connection with serialized writes.
type peerConn struct {
	// conn is the underlying net.Conn.
	conn net.Conn
	// writeMu serializes writes to conn.
	writeMu sync.Mutex
}

// Server is a fake JSON-RPC 2.0 server backed by either an in-memory net.Pipe
// or a short temporary Unix domain socket.
type Server struct {
	// t is the owning test.
	t testing.TB
	// cfg holds immutable server options.
	cfg serverConfig

	// socketPath is the Unix socket path when created by NewSocketServer.
	socketPath string
	// listener accepts Unix socket connections when created by NewSocketServer.
	listener net.Listener
	// memClient holds the client side of net.Pipe for NewMemoryServer.
	memClient net.Conn

	// ctx is canceled when Close is called.
	ctx context.Context
	// cancel cancels ctx.
	cancel context.CancelFunc
	// closeOnce ensures Close runs only once.
	closeOnce sync.Once
	// wg tracks all active server goroutines.
	wg sync.WaitGroup

	// mu guards handlers, delays, holds, drops, calls, unexpected, and peers.
	mu sync.Mutex
	// handlers maps method names to registered handlers.
	handlers map[string]HandlerFunc
	// delays maps method names to artificial response delays.
	delays map[string]time.Duration
	// holds maps method names to release channels for out-of-order responses.
	holds map[string]<-chan struct{}
	// drops maps method names to mid-message drop triggers.
	drops map[string]dropSpec
	// calls records every incoming request and notification.
	calls []RecordedCall
	// unexpected records calls to unregistered methods.
	unexpected []RecordedCall
	// peers tracks active connections so Notify and DropMidMessage can reach them.
	peers map[*peerConn]struct{}
	// closed reports whether Close has begun shutting down the server.
	closed bool
	// memClientClaimed tracks whether Dial has handed out the initial memClient.
	memClientClaimed bool
}

// NewMemoryServer creates a fake JSON-RPC server wired to an in-memory
// net.Pipe. Use [Server.ClientConn] to attach the client side. The server is
// closed automatically via t.Cleanup.
func NewMemoryServer(t testing.TB, opts ...Option) *Server {
	t.Helper()
	s := newServer(t, opts...)
	clientEnd, serverEnd := net.Pipe()
	s.memClient = clientEnd
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.serveConn(serverEnd)
	}()
	t.Cleanup(s.Close)
	return s
}

// NewSocketServer creates a fake JSON-RPC server listening on a temporary Unix
// domain socket with a short path that stays under the 104-byte macOS
// sockaddr_un limit. The server and temp directory are cleaned up via
// t.Cleanup.
func NewSocketServer(t testing.TB, opts ...Option) *Server {
	t.Helper()
	return newSocketServerWith(t, shortTempSocketDir, func(ctx context.Context, sock string) (net.Listener, error) {
		var lc net.ListenConfig
		return lc.Listen(ctx, "unix", sock)
	}, opts...)
}

// newSocketServerWith builds a Unix socket server using injectable directory
// and listener builders for deterministic testing.
func newSocketServerWith(
	t testing.TB,
	dirFn func(testing.TB) string,
	listenFn func(context.Context, string) (net.Listener, error),
	opts ...Option,
) *Server {
	t.Helper()
	dir := dirFn(t)
	sock := filepath.Join(dir, "s.sock")

	ln, err := listenFn(t.Context(), sock)
	if err != nil {
		t.Fatalf("rpctest: listen unix %s: %v", sock, err)
	}

	s := newServer(t, opts...)
	s.socketPath = sock
	s.listener = ln
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		s.acceptLoop()
	}()
	t.Cleanup(s.Close)
	return s
}

// newServer initializes common Server state.
func newServer(t testing.TB, opts ...Option) *Server {
	var cfg serverConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Server{
		t:        t,
		cfg:      cfg,
		ctx:      ctx,
		cancel:   cancel,
		handlers: make(map[string]HandlerFunc),
		delays:   make(map[string]time.Duration),
		holds:    make(map[string]<-chan struct{}),
		drops:    make(map[string]dropSpec),
		peers:    make(map[*peerConn]struct{}),
	}
}

// shortTempSocketDir creates a temporary directory whose "s.sock" path fits
// within maxPortableUnixSocketPath (103 bytes). Unlike t.TempDir(), which
// embeds the full test and subtest name and often exceeds 104 bytes on macOS,
// this uses a short prefix.
func shortTempSocketDir(t testing.TB) string {
	t.Helper()
	return shortTempSocketDirWith(t, os.MkdirTemp) //nolint:usetesting // t.TempDir() exceeds macOS 104-byte Unix socket path limit.
}

// shortTempSocketDirWith creates a short temporary socket directory using an
// injectable MkdirTemp implementation for deterministic error-path testing.
func shortTempSocketDirWith(t testing.TB, mkdirTemp func(string, string) (string, error)) string {
	t.Helper()
	dir, err := mkdirTemp("", "rpc-*")
	if err != nil {
		t.Fatalf("rpctest: create temp dir: %v", err)
	}
	if len(filepath.Join(dir, "s.sock")) <= maxPortableUnixSocketPath {
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		return dir
	}
	_ = os.RemoveAll(dir)
	// Fallback to /tmp only when TMPDIR itself is too long for sockaddr_un.
	dir, err = mkdirTemp("/tmp", "rpc-*")
	if err != nil {
		t.Fatalf("rpctest: create short temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// ClientConn returns the client-side [net.Conn] for a server created with
// [NewMemoryServer]. It returns nil for socket servers.
func (s *Server) ClientConn() net.Conn {
	return s.memClient
}

// Dial opens a new in-memory net.Pipe connection served by s, allowing
// dedicated secondary connections (such as events.subscribe or framed handshakes)
// to coexist alongside the primary RPC connection.
func (s *Server) Dial() (net.Conn, error) {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil, net.ErrClosed
	}
	if s.memClient != nil && !s.memClientClaimed {
		s.memClientClaimed = true
		conn := s.memClient
		s.mu.Unlock()
		return conn, nil
	}
	clientEnd, serverEnd := net.Pipe()
	s.wg.Add(1)
	s.mu.Unlock()

	go func() {
		defer s.wg.Done()
		s.serveConn(serverEnd)
	}()
	return clientEnd, nil
}

// SocketPath returns the temporary Unix socket path for a server created with
// [NewSocketServer]. It returns "" for memory servers.
func (s *Server) SocketPath() string {
	return s.socketPath
}

// Handle registers fn as the handler for method.
func (s *Server) Handle(method string, fn HandlerFunc) {
	s.mu.Lock()
	s.handlers[method] = fn
	s.mu.Unlock()
}

// HandleResult registers a static JSON result for method.
func (s *Server) HandleResult(method string, result any) {
	s.Handle(method, func(context.Context, json.RawMessage) (any, error) {
		return result, nil
	})
}

// HandleError registers a static JSON-RPC error response for method.
func (s *Server) HandleError(method string, code int, message string, data any) {
	s.Handle(method, func(context.Context, json.RawMessage) (any, error) {
		return nil, &RPCError{Code: code, Message: message, Data: data}
	})
}

// SetDelay adds an artificial delay before responding to method.
func (s *Server) SetDelay(method string, d time.Duration) {
	s.mu.Lock()
	s.delays[method] = d
	s.mu.Unlock()
}

// HoldMethod holds responses to method until release is closed, allowing
// deterministic out-of-order response tests without time.Sleep.
func (s *Server) HoldMethod(method string, release <-chan struct{}) {
	s.mu.Lock()
	s.holds[method] = release
	s.mu.Unlock()
}

// DropOnMethod causes the server to write partial raw bytes (if non-empty) and
// immediately close the connection when method is called.
func (s *Server) DropOnMethod(method string, partial []byte) {
	s.mu.Lock()
	s.drops[method] = dropSpec{partial: append([]byte(nil), partial...)}
	s.mu.Unlock()
}

// Notify sends a JSON-RPC 2.0 notification to every active client connection.
func (s *Server) Notify(method string, params any) error {
	payload, err := json.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		Method  string `json:"method"`
		Params  any    `json:"params,omitempty"`
	}{
		JSONRPC: "2.0",
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return err
	}
	return s.broadcastFramed(payload)
}

// DropMidMessage writes partial bytes directly to every active connection
// without completing the frame and immediately closes each connection.
func (s *Server) DropMidMessage(partial []byte) error {
	s.mu.Lock()
	peers := make([]*peerConn, 0, len(s.peers))
	for p := range s.peers {
		peers = append(peers, p)
	}
	s.mu.Unlock()

	var firstErr error
	for _, p := range peers {
		p.writeMu.Lock()
		if len(partial) > 0 {
			if _, err := p.conn.Write(partial); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		_ = p.conn.Close()
		p.writeMu.Unlock()
	}
	return firstErr
}

// Calls returns a snapshot copy of all requests and notifications received by
// the server in arrival order.
func (s *Server) Calls() []RecordedCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedCall, len(s.calls))
	copy(out, s.calls)
	return out
}

// UnexpectedCalls returns a snapshot copy of calls to unregistered methods.
func (s *Server) UnexpectedCalls() []RecordedCall {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]RecordedCall, len(s.unexpected))
	copy(out, s.unexpected)
	return out
}

// Close shuts down the server, closes all active connections, and waits for
// all server goroutines to exit. Close is idempotent.
func (s *Server) Close() {
	s.closeOnce.Do(func() {
		s.cancel()
		if s.listener != nil {
			_ = s.listener.Close()
		}
		if s.memClient != nil {
			_ = s.memClient.Close()
		}
		s.mu.Lock()
		s.closed = true
		for p := range s.peers {
			_ = p.conn.Close()
		}
		s.mu.Unlock()
		s.wg.Wait()
	})
}

// acceptLoop accepts incoming Unix socket connections until Close is called.
func (s *Server) acceptLoop() {
	for {
		conn, err := s.listener.Accept()
		if err != nil {
			return
		}
		s.wg.Add(1)
		go func(c net.Conn) {
			defer s.wg.Done()
			s.serveConn(c)
		}(conn)
	}
}

// serveConn reads framed messages from conn and dispatches each request in its
// own goroutine so responses can arrive out of order.
func (s *Server) serveConn(conn net.Conn) {
	peer := &peerConn{conn: conn}
	s.mu.Lock()
	s.peers[peer] = struct{}{}
	s.mu.Unlock()

	defer func() {
		s.mu.Lock()
		delete(s.peers, peer)
		s.mu.Unlock()
		_ = conn.Close()
	}()

	r := bufio.NewReader(conn)
	for {
		raw, err := readFrame(r, s.cfg.framing)
		if err != nil {
			return
		}
		var req struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      json.RawMessage `json:"id,omitempty"`
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params,omitempty"`
		}
		if err := json.Unmarshal(raw, &req); err != nil {
			_ = s.writeFramed(peer, []byte(`{"jsonrpc":"2.0","id":null,"error":{"code":-32700,"message":"parse error"}}`))
			continue
		}

		call := RecordedCall{
			Method:         req.Method,
			Params:         append(json.RawMessage(nil), req.Params...),
			ID:             append(json.RawMessage(nil), req.ID...),
			IsNotification: len(bytes.TrimSpace(req.ID)) == 0,
		}

		s.mu.Lock()
		s.calls = append(s.calls, call)
		drop, hasDrop := s.drops[req.Method]
		handler, hasHandler := s.handlers[req.Method]
		delay := s.delays[req.Method]
		hold := s.holds[req.Method]
		if !hasHandler && !hasDrop {
			s.unexpected = append(s.unexpected, call)
		}
		s.mu.Unlock()

		if hasDrop {
			peer.writeMu.Lock()
			if len(drop.partial) > 0 {
				_, _ = peer.conn.Write(drop.partial)
			}
			_ = peer.conn.Close()
			peer.writeMu.Unlock()
			return
		}

		if !hasHandler {
			if !s.cfg.allowUnexpected {
				s.t.Errorf("rpctest: unexpected JSON-RPC call to method %q (params=%s)", req.Method, string(req.Params))
			}
			if !call.IsNotification {
				s.sendError(peer, call.ID, &RPCError{
					Code:    -32601,
					Message: fmt.Sprintf("unexpected method %q", req.Method),
				})
			}
			continue
		}

		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			if hold != nil {
				select {
				case <-hold:
				case <-s.ctx.Done():
					return
				}
			}
			if delay > 0 {
				timer := time.NewTimer(delay)
				select {
				case <-timer.C:
				case <-s.ctx.Done():
					timer.Stop()
					return
				}
			}
			res, err := handler(s.ctx, call.Params)
			if call.IsNotification {
				return
			}
			if err != nil {
				var rpcErr *RPCError
				if errors.As(err, &rpcErr) {
					s.sendError(peer, call.ID, rpcErr)
				} else {
					s.sendError(peer, call.ID, &RPCError{Code: -32603, Message: err.Error()})
				}
				return
			}
			s.sendResult(peer, call.ID, res)
		}()
	}
}

// sendResult marshals and writes a JSON-RPC success response to peer.
func (s *Server) sendResult(peer *peerConn, id json.RawMessage, result any) {
	if result == nil {
		result = json.RawMessage("null")
	}
	payload, err := json.Marshal(struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Result  any             `json:"result"`
	}{
		JSONRPC: "2.0",
		ID:      id,
		Result:  result,
	})
	if err != nil {
		return
	}
	_ = s.writeFramed(peer, payload)
}

// sendError marshals and writes a JSON-RPC error response to peer.
func (s *Server) sendError(peer *peerConn, id json.RawMessage, rpcErr *RPCError) {
	payload, err := json.Marshal(struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Error   *RPCError       `json:"error"`
	}{
		JSONRPC: "2.0",
		ID:      id,
		Error:   rpcErr,
	})
	if err != nil {
		return
	}
	_ = s.writeFramed(peer, payload)
}

// broadcastFramed writes payload to every currently connected peer.
func (s *Server) broadcastFramed(payload []byte) error {
	s.mu.Lock()
	peers := make([]*peerConn, 0, len(s.peers))
	for p := range s.peers {
		peers = append(peers, p)
	}
	s.mu.Unlock()

	var firstErr error
	for _, p := range peers {
		if err := s.writeFramed(p, payload); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

// writeFramed writes one framed message to peer with write serialization.
func (s *Server) writeFramed(peer *peerConn, payload []byte) error {
	peer.writeMu.Lock()
	defer peer.writeMu.Unlock()
	return writeFrame(peer.conn, payload, s.cfg.framing)
}

// readFrame reads one message using the selected framing.
func readFrame(r *bufio.Reader, framing Framing) ([]byte, error) {
	if framing == FramingContentLength {
		contentLength := -1
		for {
			line, err := r.ReadString('\n')
			if err != nil {
				return nil, err
			}
			trimmed := strings.TrimRight(line, "\r\n")
			if trimmed == "" {
				if contentLength < 0 {
					continue
				}
				break
			}
			name, value, ok := strings.Cut(trimmed, ":")
			if ok && strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
				n, convErr := strconv.Atoi(strings.TrimSpace(value))
				if convErr != nil || n < 0 {
					return nil, fmt.Errorf("rpctest: invalid Content-Length %q", value)
				}
				contentLength = n
			}
		}
		buf := make([]byte, contentLength)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		return buf, nil
	}
	for {
		line, err := r.ReadBytes('\n')
		if err != nil {
			return nil, err
		}
		trimmed := bytes.TrimRight(line, "\r\n")
		if len(trimmed) == 0 {
			continue
		}
		return trimmed, nil
	}
}

// writeFrame writes one message using the selected framing.
func writeFrame(w io.Writer, payload []byte, framing Framing) error {
	if framing == FramingContentLength {
		header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(payload))
		buf := make([]byte, len(header)+len(payload))
		copy(buf, header)
		copy(buf[len(header):], payload)
		_, err := w.Write(buf)
		return err
	}
	buf := make([]byte, len(payload)+1)
	copy(buf, payload)
	buf[len(payload)] = '\n'
	_, err := w.Write(buf)
	return err
}
