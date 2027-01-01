// Package jsonrpc implements a concurrent JSON-RPC 2.0 client over a framed
// [Conn].
//
// The client supports concurrent in-flight requests matched by numeric or
// string id, out-of-order and batch responses, context cancellation without
// corrupting wire frames, typed server errors, bounded server notification
// queues with loss reporting, non-blocking server-to-client request handling
// with panic recovery, and bounded-wait shutdown.
package jsonrpc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	// jsonrpcVersion is the protocol version string required by JSON-RPC 2.0.
	jsonrpcVersion = "2.0"

	// DefaultNotificationBuffer is the default capacity of the bounded server
	// notification queue.
	DefaultNotificationBuffer = 64

	// DefaultMaxServerRequests caps concurrent server-to-client request
	// handlers so a misbehaving peer cannot spawn unbounded goroutines.
	DefaultMaxServerRequests = 16

	// DefaultHandlerCloseTimeout is the maximum time Close waits for in-flight
	// server-request handlers to finish after canceling their context.
	DefaultHandlerCloseTimeout = 500 * time.Millisecond

	// maxErrorSnippetBytes caps the raw message excerpt attached to
	// [ErrInvalidResponse] errors.
	maxErrorSnippetBytes = 128

	// CodeParseError is the JSON-RPC 2.0 Parse error code (-32700).
	CodeParseError = -32700

	// CodeInvalidRequest is the JSON-RPC 2.0 Invalid Request code (-32600).
	CodeInvalidRequest = -32600

	// CodeMethodNotFound is the JSON-RPC 2.0 Method not found code (-32601).
	CodeMethodNotFound = -32601

	// CodeInvalidParams is the JSON-RPC 2.0 Invalid params code (-32602).
	CodeInvalidParams = -32602

	// CodeInternalError is the JSON-RPC 2.0 Internal error code (-32603).
	CodeInternalError = -32603

	// CodeServerBusy is the implementation-defined JSON-RPC 2.0 server error
	// code (-32000) returned when the client's concurrent server-request limit
	// is reached.
	CodeServerBusy = -32000
)

var (
	// ErrParseError matches a JSON-RPC 2.0 parse error (-32700).
	ErrParseError = errors.New("herdrcore: json-rpc parse error")

	// ErrInvalidRequest matches a JSON-RPC 2.0 invalid request error (-32600).
	ErrInvalidRequest = errors.New("herdrcore: json-rpc invalid request")

	// ErrMethodNotFound matches a JSON-RPC 2.0 method not found error (-32601).
	ErrMethodNotFound = errors.New("herdrcore: json-rpc method not found")

	// ErrInvalidParams matches a JSON-RPC 2.0 invalid params error (-32602).
	ErrInvalidParams = errors.New("herdrcore: json-rpc invalid params")

	// ErrInternalError matches a JSON-RPC 2.0 internal error (-32603).
	ErrInternalError = errors.New("herdrcore: json-rpc internal error")

	// ErrServerError matches JSON-RPC 2.0 implementation-defined server errors
	// in the reserved range -32099 to -32000.
	ErrServerError = errors.New("herdrcore: json-rpc server error")

	// ErrInvalidResponse is returned to a pending Call when the server replies
	// with a malformed response object (for example, non-numeric error.code,
	// non-object error, or a response missing both result and error).
	ErrInvalidResponse = errors.New("herdrcore: invalid json-rpc response")

	// ErrConnectionLost is returned to all pending calls when the underlying
	// connection drops. Calls are never retried automatically because the
	// server may have already executed the operation.
	ErrConnectionLost = errors.New("herdrcore: connection lost; operation may have been executed")

	// ErrClosed is returned when Call or Notify is invoked on a closed client.
	ErrClosed = errors.New("herdrcore: json-rpc client is closed")

	// ErrInvalidMethod is returned when Call or Notify is given an empty method.
	ErrInvalidMethod = errors.New("herdrcore: json-rpc method is required")
)

// Conn is the minimal framed message connection required by [Client].
// It matches transport.Conn structurally so both recipes compose without an
// adapter.
type Conn interface {
	// ReadMessage reads and returns one complete JSON message.
	ReadMessage() ([]byte, error)
	// WriteMessage writes one complete JSON message.
	//
	// If WriteMessage rejects a message before writing any bytes to the
	// underlying stream (for example, payload too large or invalid frame), it
	// may return an error implementing interface{ ConnectionIntact() bool }
	// returning true. Client returns such errors only to the caller that
	// attempted the write and keeps the connection alive for other calls. Any
	// other write error is treated as a connection failure.
	WriteMessage(msg []byte) error
	// Close closes the connection and unblocks any blocked ReadMessage or
	// WriteMessage calls.
	Close() error
}

// RPCError represents a JSON-RPC 2.0 error object returned by the server.
type RPCError struct {
	// Code is the numeric JSON-RPC error code.
	Code int `json:"code"`
	// Message is the human-readable error message from the server.
	Message string `json:"message"`
	// Data holds the raw JSON error data field, if present.
	Data json.RawMessage `json:"data,omitempty"`
}

// Error implements the error interface.
func (e *RPCError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Message == "" {
		return fmt.Sprintf("herdrcore: json-rpc error %d", e.Code)
	}
	return fmt.Sprintf("herdrcore: json-rpc error %d: %s", e.Code, e.Message)
}

// Is allows errors.Is to match standard JSON-RPC 2.0 sentinel errors by code.
func (e *RPCError) Is(target error) bool {
	switch target {
	case ErrParseError:
		return e.Code == CodeParseError
	case ErrInvalidRequest:
		return e.Code == CodeInvalidRequest
	case ErrMethodNotFound:
		return e.Code == CodeMethodNotFound
	case ErrInvalidParams:
		return e.Code == CodeInvalidParams
	case ErrInternalError:
		return e.Code == CodeInternalError
	case ErrServerError:
		return e.Code >= -32099 && e.Code <= -32000
	default:
		return false
	}
}

// DecodeData unmarshals e.Data into dst. It returns an error if e.Data is
// empty or invalid JSON.
func (e *RPCError) DecodeData(dst any) error {
	if e == nil || len(bytes.TrimSpace(e.Data)) == 0 {
		return errors.New("herdrcore: json-rpc error has no data payload")
	}
	return json.Unmarshal(e.Data, dst)
}

// DataField reads a stable top-level string field (for example "kind" or
// "code") from e.Data when e.Data is a JSON object.
func (e *RPCError) DataField(key string) (string, bool) {
	if e == nil || len(bytes.TrimSpace(e.Data)) == 0 {
		return "", false
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(e.Data, &fields); err != nil {
		return "", false
	}
	raw, ok := fields[key]
	if !ok {
		return "", false
	}
	var val string
	if err := json.Unmarshal(raw, &val); err != nil {
		return "", false
	}
	return val, true
}

// Notification represents a server-initiated JSON-RPC 2.0 notification.
type Notification struct {
	// Method is the notification method name.
	Method string
	// Params holds the raw JSON parameters, if present.
	Params json.RawMessage
	// DroppedBefore reports how many notifications were discarded because the
	// bounded queue was full immediately before this notification was enqueued.
	DroppedBefore uint64
}

// ServerRequestHandler handles a JSON-RPC 2.0 request initiated by the server.
// Returning an [*RPCError] sends its code, message, and data verbatim; any
// other non-nil error (or a panic, or an unmarshalable result) is sent as
// [CodeInternalError].
type ServerRequestHandler func(ctx context.Context, method string, params json.RawMessage) (any, error)

// ProtocolErrorHandler is called when the server sends a JSON-RPC error
// response with id: null (meaning the server could not associate the error
// with a request id). The handler must not block.
type ProtocolErrorHandler func(err *RPCError)

// MalformedMessageHandler is called (non-blocking) when the client receives a
// message that cannot be decoded or has no usable id.
type MalformedMessageHandler func(raw []byte, err error)

// Option configures a [Client].
type Option func(*clientConfig)

// clientConfig stores optional settings for [NewClient].
type clientConfig struct {
	// notifyBuf is the capacity of the notification queue.
	notifyBuf int
	// maxServerReqs caps concurrent server-to-client request handlers.
	maxServerReqs int
	// maxPendingServerResps caps queued outbound responses to server requests.
	maxPendingServerResps int
	// handlerCloseTimeout caps how long Close waits for server-request handlers.
	handlerCloseTimeout time.Duration
	// serverHandler handles requests sent by the server.
	serverHandler ServerRequestHandler
	// protocolErrHandler observes responses carrying id: null.
	protocolErrHandler ProtocolErrorHandler
	// malformedHandler observes unreadable messages without a known id.
	malformedHandler MalformedMessageHandler
	// onNotifyDropped is called (non-blocking) when a notification is dropped.
	onNotifyDropped func(method string)
	// logger receives optional structured diagnostic logs.
	logger *slog.Logger
}

// WithNotificationBuffer sets the capacity of the bounded server notification
// queue. Values <= 0 fall back to [DefaultNotificationBuffer].
func WithNotificationBuffer(size int) Option {
	return func(c *clientConfig) {
		if size > 0 {
			c.notifyBuf = size
		}
	}
}

// WithMaxServerRequests sets the maximum number of concurrent server-to-client
// request handlers. Requests arriving above this limit receive
// [CodeServerBusy] without blocking the read loop.
func WithMaxServerRequests(limit int) Option {
	return func(c *clientConfig) {
		if limit > 0 {
			c.maxServerReqs = limit
		}
	}
}

// WithHandlerCloseTimeout sets how long [Client.Close] waits for in-flight
// server-request handlers to return after their context is canceled.
func WithHandlerCloseTimeout(d time.Duration) Option {
	return func(c *clientConfig) {
		if d > 0 {
			c.handlerCloseTimeout = d
		}
	}
}

// WithServerRequestHandler sets the handler for JSON-RPC requests sent by the
// server to the client. Without this option, server requests receive
// [CodeMethodNotFound].
func WithServerRequestHandler(h ServerRequestHandler) Option {
	return func(c *clientConfig) {
		c.serverHandler = h
	}
}

// WithProtocolErrorHandler registers a non-blocking callback invoked whenever
// the server returns a response with id: null.
func WithProtocolErrorHandler(h ProtocolErrorHandler) Option {
	return func(c *clientConfig) {
		c.protocolErrHandler = h
	}
}

// WithMalformedMessageHandler registers a non-blocking callback invoked
// whenever an incoming message is unreadable or lacks a valid id.
func WithMalformedMessageHandler(h MalformedMessageHandler) Option {
	return func(c *clientConfig) {
		c.malformedHandler = h
	}
}

// WithOnNotificationDropped registers a non-blocking callback invoked whenever
// a server notification is discarded because the queue is full.
func WithOnNotificationDropped(fn func(method string)) Option {
	return func(c *clientConfig) {
		c.onNotifyDropped = fn
	}
}

// WithLogger attaches an optional [*slog.Logger] for client diagnostics.
func WithLogger(logger *slog.Logger) Option {
	return func(c *clientConfig) {
		c.logger = logger
	}
}

// writeRequest carries a complete marshaled frame from Call or Notify to
// writeLoop along with a result channel for pre-write or I/O errors.
type writeRequest struct {
	// payload is the complete JSON message to write.
	payload []byte
	// errCh receives nil on success or the write error (buffered size 1).
	errCh chan error
}

// rawResponse delivers a server response, validation error, or transport
// failure to a waiting Call.
type rawResponse struct {
	// result holds the raw JSON result payload.
	result json.RawMessage
	// rpcErr holds a JSON-RPC error returned by the server.
	rpcErr *RPCError
	// connErr holds a transport or response-validation failure.
	connErr error
}

// outboundRequest is the wire shape of a JSON-RPC 2.0 request or notification.
type outboundRequest struct {
	// JSONRPC is always "2.0".
	JSONRPC string `json:"jsonrpc"`
	// ID is omitted for notifications.
	ID *int64 `json:"id,omitempty"`
	// Method is the remote method name.
	Method string `json:"method"`
	// Params is the optional request parameter value.
	Params any `json:"params,omitempty"`
}

// outboundResponse is the wire shape of a response sent to a server request.
type outboundResponse struct {
	// JSONRPC is always "2.0".
	JSONRPC string `json:"jsonrpc"`
	// ID echoes the server's raw request id.
	ID json.RawMessage `json:"id"`
	// Result holds the handler result when Error is nil.
	Result any `json:"result,omitempty"`
	// Error holds the JSON-RPC error when the handler fails.
	Error *RPCError `json:"error,omitempty"`
}

// strictRPCError validates that an incoming error object includes a numeric
// code field.
type strictRPCError struct {
	// Code must be present and numeric.
	Code *int `json:"code"`
	// Message is the human-readable error message.
	Message string `json:"message"`
	// Data holds the raw JSON error data field, if present.
	Data json.RawMessage `json:"data,omitempty"`
}

// Client is a concurrent JSON-RPC 2.0 client operating over a [Conn].
type Client struct {
	// conn is the underlying framed message connection.
	conn Conn
	// cfg holds immutable client options.
	cfg clientConfig
	// nextID generates monotonically increasing numeric request IDs.
	nextID atomic.Int64

	// writeCh delivers complete marshaled client requests/notifications to writeLoop.
	writeCh chan writeRequest
	// serverRespCh is a bounded queue of outbound responses to server requests.
	serverRespCh chan []byte
	// eventCh is a bounded queue for asynchronous user hooks (protocol error,
	// malformed message, notification dropped) so they never block readLoop or
	// deadlock when calling Close.
	eventCh chan func()

	// notifyCh delivers server notifications to callers with bounded capacity.
	notifyCh chan Notification
	// pendingDrops counts notifications dropped since the last successful enqueue.
	pendingDrops atomic.Uint64
	// totalDrops counts all notifications dropped over the client's lifetime.
	totalDrops atomic.Uint64
	// malformedCount counts unreadable incoming messages without a known id.
	malformedCount atomic.Uint64
	// droppedServerResps counts outbound server-request responses dropped when
	// serverRespCh is full.
	droppedServerResps atomic.Uint64

	// serverSem bounds concurrent server-to-client request handlers.
	serverSem chan struct{}

	// mu guards pending, closed, and fatalErr.
	mu sync.Mutex
	// pending maps canonical request ID strings to waiting Call channels.
	pending map[string]chan rawResponse
	// closed reports whether the client has stopped accepting new calls.
	closed bool
	// fatalErr stores the shared error delivered to pending and subsequent calls.
	fatalErr error

	// done is closed when the client is closed or the connection drops.
	done chan struct{}
	// shutdownOnce ensures shutdown runs at most once.
	shutdownOnce sync.Once
	// closeOnce ensures Close is idempotent across concurrent callers.
	closeOnce sync.Once
	// handlerCtx is canceled when the client shuts down.
	handlerCtx context.Context
	// handlerCancel cancels handlerCtx on shutdown.
	handlerCancel context.CancelFunc
	// ioWG tracks readLoop and writeLoop.
	ioWG sync.WaitGroup
	// handlerWG tracks in-flight server-to-client request handler goroutines.
	handlerWG sync.WaitGroup
}

// NewClient creates a [Client] over conn and starts its background read and
// write loops. Call [Client.Close] when finished to release resources.
func NewClient(conn Conn, opts ...Option) *Client {
	cfg := clientConfig{
		notifyBuf:           DefaultNotificationBuffer,
		maxServerReqs:       DefaultMaxServerRequests,
		handlerCloseTimeout: DefaultHandlerCloseTimeout,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if cfg.maxPendingServerResps <= 0 {
		cfg.maxPendingServerResps = max(cfg.maxServerReqs*2, 32)
	}
	handlerCtx, handlerCancel := context.WithCancel(context.Background())
	c := &Client{
		conn:          conn,
		cfg:           cfg,
		writeCh:       make(chan writeRequest),
		serverRespCh:  make(chan []byte, cfg.maxPendingServerResps),
		eventCh:       make(chan func(), DefaultNotificationBuffer),
		notifyCh:      make(chan Notification, cfg.notifyBuf),
		serverSem:     make(chan struct{}, cfg.maxServerReqs),
		pending:       make(map[string]chan rawResponse),
		done:          make(chan struct{}),
		handlerCtx:    handlerCtx,
		handlerCancel: handlerCancel,
	}
	c.ioWG.Add(2)
	c.handlerWG.Add(1)
	go c.writeLoop()
	go c.readLoop()
	go c.eventLoop()
	return c
}

// Call invokes method with params and decodes the JSON result into result (if
// result is non-nil).
//
// Canceling ctx unblocks Call immediately and removes its entry from the
// pending table; any response arriving later is discarded. Once a frame has
// been handed to the writer, it is always written in full so canceling one
// call never corrupts the connection for other in-flight calls.
//
// If the underlying Conn rejects the message before writing any bytes (an
// error implementing interface{ ConnectionIntact() bool } returning true),
// only this Call receives that error and the connection remains active.
func (c *Client) Call(ctx context.Context, method string, params, result any) error {
	if ctx == nil {
		return errors.New("herdrcore: json-rpc: nil context")
	}
	if strings.TrimSpace(method) == "" {
		return ErrInvalidMethod
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	id := c.nextID.Add(1)
	idKey := strconv.FormatInt(id, 10)
	payload, err := json.Marshal(outboundRequest{
		JSONRPC: jsonrpcVersion,
		ID:      &id,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return fmt.Errorf("herdrcore: marshal json-rpc request %q: %w", method, err)
	}

	respCh := make(chan rawResponse, 1)
	c.mu.Lock()
	if c.closed {
		ferr := c.fatalErr
		c.mu.Unlock()
		return ferr
	}
	c.pending[idKey] = respCh
	c.mu.Unlock()

	req := writeRequest{
		payload: payload,
		errCh:   make(chan error, 1),
	}

	// Hand the complete frame to writeLoop. If ctx cancels before writeLoop
	// accepts the frame, remove the pending entry and never send it.
	select {
	case c.writeCh <- req:
	case <-ctx.Done():
		c.removePending(idKey)
		return ctx.Err()
	case <-c.done:
		c.removePending(idKey)
		return c.terminalError()
	}

	// Wait for write completion so pre-write validation errors (like
	// ErrMessageTooLarge) return immediately to this caller without tearing
	// down the connection.
	select {
	case writeErr := <-req.errCh:
		if writeErr != nil {
			c.removePending(idKey)
			return writeErr
		}
	case <-ctx.Done():
		c.removePending(idKey)
		return ctx.Err()
	case <-c.done:
		c.removePending(idKey)
		return c.terminalError()
	}

	select {
	case resp := <-respCh:
		return decodeCallResponse(method, resp, result)
	case <-ctx.Done():
		c.removePending(idKey)
		return ctx.Err()
	case <-c.done:
		// Prefer a response that already arrived before done closed.
		select {
		case resp := <-respCh:
			return decodeCallResponse(method, resp, result)
		default:
		}
		c.removePending(idKey)
		return c.terminalError()
	}
}

// decodeCallResponse converts a rawResponse into a decoded result or error.
func decodeCallResponse(method string, resp rawResponse, result any) error {
	if resp.connErr != nil {
		return resp.connErr
	}
	if resp.rpcErr != nil {
		return resp.rpcErr
	}
	if result != nil && len(bytes.TrimSpace(resp.result)) > 0 && !isJSONNull(resp.result) {
		if err := json.Unmarshal(resp.result, result); err != nil {
			return fmt.Errorf("herdrcore: decode json-rpc result for %q: %w", method, err)
		}
	}
	return nil
}

// Notify sends a JSON-RPC 2.0 notification (without an id and expecting no
// response). Pre-write errors from Conn (such as ErrMessageTooLarge) are
// returned directly without closing the connection.
func (c *Client) Notify(ctx context.Context, method string, params any) error {
	if ctx == nil {
		return errors.New("herdrcore: json-rpc: nil context")
	}
	if strings.TrimSpace(method) == "" {
		return ErrInvalidMethod
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c.mu.Lock()
	if c.closed {
		ferr := c.fatalErr
		c.mu.Unlock()
		return ferr
	}
	c.mu.Unlock()

	payload, err := json.Marshal(outboundRequest{
		JSONRPC: jsonrpcVersion,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return fmt.Errorf("herdrcore: marshal json-rpc notification %q: %w", method, err)
	}

	req := writeRequest{
		payload: payload,
		errCh:   make(chan error, 1),
	}
	select {
	case c.writeCh <- req:
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return c.terminalError()
	}

	select {
	case writeErr := <-req.errCh:
		return writeErr
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return c.terminalError()
	}
}

// Notifications returns the read-only channel of server notifications.
// The channel is closed when the client shuts down. When the bounded queue
// fills up, the newest notification is dropped so slow readers never stall RPC
// responses; the next delivered notification reports the gap in
// [Notification.DroppedBefore], and [Client.DroppedNotifications] reports the
// cumulative total.
func (c *Client) Notifications() <-chan Notification {
	return c.notifyCh
}

// DroppedNotifications returns the total number of server notifications
// discarded because the notification queue was full.
func (c *Client) DroppedNotifications() uint64 {
	return c.totalDrops.Load()
}

// MalformedMessages returns the total number of unreadable incoming messages
// (or messages lacking a usable id) ignored by the client.
func (c *Client) MalformedMessages() uint64 {
	return c.malformedCount.Load()
}

// DroppedServerResponses returns the number of outbound server-request
// responses discarded because the bounded server-response queue was full.
func (c *Client) DroppedServerResponses() uint64 {
	return c.droppedServerResps.Load()
}

// Close shuts down the client, closes the underlying [Conn] (unblocking any
// stuck read or write), fails all pending calls with [ErrClosed], waits for
// the read and write loops to exit, and waits up to the configured handler
// close timeout ([DefaultHandlerCloseTimeout]) for in-flight server-request
// handlers to return.
//
// If a server-request handler ignores its context or calls Close from within
// itself, Close still returns once the timeout expires; that handler goroutine
// may continue running in the background until it returns on its own. Close is
// safe to call multiple times and from multiple goroutines.
func (c *Client) Close() error {
	c.closeOnce.Do(func() {
		c.shutdown(ErrClosed)
		c.ioWG.Wait()

		handlersDone := make(chan struct{})
		go func() {
			c.handlerWG.Wait()
			close(handlersDone)
		}()

		timer := time.NewTimer(c.cfg.handlerCloseTimeout)
		defer timer.Stop()
		select {
		case <-handlersDone:
		case <-timer.C:
		}
	})
	return nil
}

// shutdown transitions the client to the closed state with err, closes conn to
// unblock any blocked I/O, and wakes all pending calls with the same error.
func (c *Client) shutdown(err error) {
	c.shutdownOnce.Do(func() {
		c.mu.Lock()
		c.closed = true
		c.fatalErr = err
		pending := c.pending
		c.pending = make(map[string]chan rawResponse)
		c.mu.Unlock()

		c.handlerCancel()
		close(c.done)
		_ = c.conn.Close()

		for _, ch := range pending {
			ch <- rawResponse{connErr: err}
		}
	})
}

// terminalError returns the stored fatal error after shutdown.
func (c *Client) terminalError() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.fatalErr != nil {
		return c.fatalErr
	}
	return ErrClosed
}

// removePending deletes idKey from the pending map if still present.
func (c *Client) removePending(idKey string) {
	c.mu.Lock()
	delete(c.pending, idKey)
	c.mu.Unlock()
}

// isConnectionIntact reports whether err indicates a pre-write rejection that
// left the underlying connection untouched.
func isConnectionIntact(err error) bool {
	var ci interface{ ConnectionIntact() bool }
	return errors.As(err, &ci) && ci.ConnectionIntact()
}

// writeLoop writes complete frames sequentially to conn until shutdown or a
// real write error occurs.
func (c *Client) writeLoop() {
	defer c.ioWG.Done()
	for {
		select {
		case req := <-c.writeCh:
			if err := c.conn.WriteMessage(req.payload); err != nil {
				if isConnectionIntact(err) {
					req.errCh <- err
					continue
				}
				connErr := fmt.Errorf("%w: %w", ErrConnectionLost, err)
				req.errCh <- connErr
				c.shutdown(connErr)
				return
			}
			req.errCh <- nil
		case payload := <-c.serverRespCh:
			if err := c.conn.WriteMessage(payload); err != nil {
				if isConnectionIntact(err) {
					continue
				}
				c.shutdown(fmt.Errorf("%w: %w", ErrConnectionLost, err))
				return
			}
		case <-c.done:
			return
		}
	}
}

// readLoop reads and dispatches incoming messages from conn until shutdown or
// a read error occurs. readLoop never blocks on handlers, notification
// readers, or outbound writes.
func (c *Client) readLoop() {
	defer c.ioWG.Done()
	defer close(c.notifyCh)

	for {
		msg, err := c.conn.ReadMessage()
		if err != nil {
			c.shutdown(fmt.Errorf("%w: %w", ErrConnectionLost, err))
			return
		}
		c.handleIncoming(msg)
	}
}

// handleIncoming parses one JSON-RPC message or JSON-RPC batch array and
// routes each item.
func (c *Client) handleIncoming(msg []byte) {
	trimmed := bytes.TrimSpace(msg)
	if len(trimmed) == 0 {
		c.reportMalformed(msg, errors.New("empty json-rpc message"))
		return
	}
	if trimmed[0] == '[' {
		var batch []json.RawMessage
		if err := json.Unmarshal(trimmed, &batch); err != nil {
			c.reportMalformed(msg, fmt.Errorf("invalid batch array: %w", err))
			return
		}
		if len(batch) == 0 {
			c.reportMalformed(msg, errors.New("empty batch array"))
			return
		}
		for _, item := range batch {
			c.handleSingleMessage(item)
		}
		return
	}
	c.handleSingleMessage(trimmed)
}

// handleSingleMessage inspects a single JSON-RPC object by raw fields so that
// a known id can always receive ErrInvalidResponse even when error or result
// is malformed.
func (c *Client) handleSingleMessage(msg []byte) {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(msg, &fields); err != nil || fields == nil {
		if err == nil {
			err = errors.New("json-rpc message is not an object")
		}
		c.reportMalformed(msg, err)
		return
	}

	// Messages with a "method" field are server-initiated requests or
	// notifications.
	if rawMethod, hasMethod := fields["method"]; hasMethod {
		var method string
		if err := json.Unmarshal(rawMethod, &method); err != nil || strings.TrimSpace(method) == "" {
			c.reportMalformed(msg, errors.New("invalid method field"))
			return
		}
		rawID, hasID := fields["id"]
		if !hasID || len(bytes.TrimSpace(rawID)) == 0 {
			c.enqueueNotification(method, fields["params"])
			return
		}
		c.dispatchServerRequest(rawID, method, fields["params"])
		return
	}

	// Otherwise this is a response to a client request.
	rawID, hasID := fields["id"]
	if !hasID {
		c.reportMalformed(msg, errors.New("response missing id"))
		return
	}
	idKey, isNull, ok := parseResponseID(rawID)
	if !ok {
		c.reportMalformed(msg, errors.New("response has invalid id"))
		return
	}
	if isNull {
		c.handleNullIDResponse(msg, fields["error"])
		return
	}

	c.mu.Lock()
	ch, exists := c.pending[idKey]
	if exists {
		delete(c.pending, idKey)
	}
	c.mu.Unlock()
	if !exists {
		// Unknown, duplicate, or canceled request id: discard safely.
		return
	}

	rawErr, hasErr := fields["error"]
	rawRes, hasRes := fields["result"]
	if hasErr && !isJSONNull(rawErr) {
		rpcErr, err := parseStrictRPCError(rawErr)
		if err != nil {
			ch <- rawResponse{connErr: invalidResponseError(msg, err.Error())}
			return
		}
		ch <- rawResponse{rpcErr: rpcErr}
		return
	}
	if !hasRes {
		ch <- rawResponse{connErr: invalidResponseError(msg, "response missing both result and error")}
		return
	}
	ch <- rawResponse{result: rawRes}
}

// handleNullIDResponse processes a JSON-RPC error response with id: null.
func (c *Client) handleNullIDResponse(msg, rawErr []byte) {
	var rpcErr *RPCError
	if len(bytes.TrimSpace(rawErr)) > 0 && !isJSONNull(rawErr) {
		parsed, err := parseStrictRPCError(rawErr)
		if err != nil {
			c.reportMalformed(msg, fmt.Errorf("id: null response with malformed error: %w", err))
			rpcErr = &RPCError{Code: CodeInvalidRequest, Message: "malformed error response with null id"}
		} else {
			rpcErr = parsed
		}
	} else {
		rpcErr = &RPCError{Code: CodeInvalidRequest, Message: "response with null id"}
	}
	if c.cfg.logger != nil {
		c.cfg.logger.Warn("jsonrpc: protocol error response with null id", "code", rpcErr.Code, "message", rpcErr.Message)
	}
	if c.cfg.protocolErrHandler != nil {
		h := c.cfg.protocolErrHandler
		c.enqueueEvent(func() { h(rpcErr) })
	}
}

// parseStrictRPCError decodes rawErr into an *RPCError, requiring a JSON
// object with an integer code field.
func parseStrictRPCError(rawErr []byte) (*RPCError, error) {
	var strict strictRPCError
	if err := json.Unmarshal(rawErr, &strict); err != nil {
		return nil, fmt.Errorf("malformed error object: %w", err)
	}
	if strict.Code == nil {
		return nil, errors.New("error object missing numeric code")
	}
	return &RPCError{
		Code:    *strict.Code,
		Message: strict.Message,
		Data:    strict.Data,
	}, nil
}

// invalidResponseError builds an ErrInvalidResponse error containing a bounded
// excerpt of msg.
func invalidResponseError(msg []byte, reason string) error {
	return fmt.Errorf("%w: %s (snippet: %q)", ErrInvalidResponse, reason, messageSnippet(msg, maxErrorSnippetBytes))
}

// messageSnippet returns at most max bytes of msg with whitespace collapsed for
// safe error reporting.
func messageSnippet(msg []byte, max int) string {
	s := strings.TrimSpace(string(msg))
	s = strings.ReplaceAll(s, "\r", " ")
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > max {
		return s[:max] + "..."
	}
	return s
}

// reportMalformed increments the malformed message counter, logs a warning if
// a logger is set, and invokes the optional MalformedMessageHandler.
func (c *Client) reportMalformed(raw []byte, err error) {
	c.malformedCount.Add(1)
	if c.cfg.logger != nil {
		c.cfg.logger.Warn("jsonrpc: ignoring malformed message", "error", err)
	}
	if c.cfg.malformedHandler != nil {
		cp := append([]byte(nil), raw...)
		h := c.cfg.malformedHandler
		c.enqueueEvent(func() { h(cp, err) })
	}
}

// enqueueNotification attempts a non-blocking send to notifyCh, tracking drops
// when the bounded queue is full.
func (c *Client) enqueueNotification(method string, params json.RawMessage) {
	dropped := c.pendingDrops.Swap(0)
	n := Notification{
		Method:        method,
		Params:        params,
		DroppedBefore: dropped,
	}
	select {
	case c.notifyCh <- n:
	default:
		// Restore any previous pending count plus this dropped notification.
		c.pendingDrops.Add(dropped + 1)
		c.totalDrops.Add(1)
		if c.cfg.onNotifyDropped != nil {
			h := c.cfg.onNotifyDropped
			c.enqueueEvent(func() { h(method) })
		}
	}
}

// eventLoop invokes asynchronous user hooks off readLoop so slow hooks or
// hooks calling Close never stall responses or deadlock ioWG.Wait.
func (c *Client) eventLoop() {
	defer c.handlerWG.Done()
	for {
		select {
		case fn := <-c.eventCh:
			fn()
		case <-c.done:
			return
		}
	}
}

// enqueueEvent schedules fn on eventLoop without blocking readLoop.
func (c *Client) enqueueEvent(fn func()) {
	select {
	case c.eventCh <- fn:
	case <-c.done:
	default:
	}
}

// dispatchServerRequest runs the configured ServerRequestHandler (or replies
// with CodeMethodNotFound) in a tracked goroutine. It never blocks readLoop:
// when the concurrent handler limit is reached, it immediately enqueues a
// CodeServerBusy error response.
func (c *Client) dispatchServerRequest(rawID json.RawMessage, method string, params json.RawMessage) {
	idCopy := append(json.RawMessage(nil), rawID...)
	paramsCopy := append(json.RawMessage(nil), params...)

	select {
	case c.serverSem <- struct{}{}:
	default:
		c.enqueueServerResponse(idCopy, nil, &RPCError{
			Code:    CodeServerBusy,
			Message: "too many concurrent server requests",
		})
		return
	}

	c.handlerWG.Add(1)
	go func() {
		defer c.handlerWG.Done()
		defer func() { <-c.serverSem }()

		if c.cfg.serverHandler == nil {
			c.enqueueServerResponse(idCopy, nil, &RPCError{
				Code:    CodeMethodNotFound,
				Message: fmt.Sprintf("method not found: %s", method),
			})
			return
		}

		res, err := c.invokeServerHandler(method, paramsCopy)
		if err != nil {
			var rpcErr *RPCError
			if errors.As(err, &rpcErr) {
				c.enqueueServerResponse(idCopy, nil, rpcErr)
			} else {
				c.enqueueServerResponse(idCopy, nil, &RPCError{
					Code:    CodeInternalError,
					Message: err.Error(),
				})
			}
			return
		}
		if res == nil {
			res = json.RawMessage("null")
		}
		c.enqueueServerResponse(idCopy, res, nil)
	}()
}

// invokeServerHandler runs c.cfg.serverHandler with panic recovery so a
// panicking handler produces a -32603 error response instead of crashing.
func (c *Client) invokeServerHandler(method string, params json.RawMessage) (res any, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("handler panic: %v", r)
		}
	}()
	return c.cfg.serverHandler(c.handlerCtx, method, params)
}

// enqueueServerResponse marshals a response to a server request (falling back
// to CodeInternalError if result cannot be marshaled to JSON) and enqueues it
// into the bounded serverRespCh without blocking readLoop.
func (c *Client) enqueueServerResponse(id json.RawMessage, result any, rpcErr *RPCError) {
	resp := outboundResponse{
		JSONRPC: jsonrpcVersion,
		ID:      id,
		Result:  result,
		Error:   rpcErr,
	}
	payload, err := json.Marshal(resp)
	if err != nil {
		fallback := outboundResponse{
			JSONRPC: jsonrpcVersion,
			ID:      id,
			Error: &RPCError{
				Code:    CodeInternalError,
				Message: fmt.Sprintf("marshal handler result: %v", err),
			},
		}
		payload, err = json.Marshal(fallback)
		if err != nil {
			return
		}
	}
	select {
	case c.serverRespCh <- payload:
	case <-c.done:
	default:
		c.droppedServerResps.Add(1)
	}
}

// isJSONNull reports whether raw is the JSON literal null.
func isJSONNull(raw json.RawMessage) bool {
	return bytes.Equal(bytes.TrimSpace(raw), []byte("null"))
}

// parseResponseID normalizes a JSON-RPC response id (number, string, or null)
// into a canonical lookup key.
func parseResponseID(raw json.RawMessage) (key string, isNull bool, ok bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return "", false, false
	}
	if bytes.Equal(trimmed, []byte("null")) {
		return "", true, true
	}
	if trimmed[0] == '"' {
		var s string
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return "", false, false
		}
		return s, false, true
	}
	var num int64
	if err := json.Unmarshal(trimmed, &num); err == nil {
		return strconv.FormatInt(num, 10), false, true
	}
	return "", false, false
}
