package herdrcore

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/jsonrpc"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/transport"
)

// waitGraceMargin is added to an explicit wait timeout so the core's own wait
// check-in arrives before the client-side context deadline expires.
const waitGraceMargin = 5 * time.Second

// callOptions customizes timeout, mutation classification, and response
// validation for a single JSON-RPC call.
type callOptions struct {
	// mutating marks state-changing RPC methods that must report ErrUnknownOutcome
	// when the outcome on the core cannot be confirmed.
	mutating bool
	// waitCall disables the short DefaultTimeout cap for core-timed waits.
	waitCall bool
	// waitTimeout is the caller-supplied wait duration when waitCall is true.
	waitTimeout *time.Duration
	// validateResponse checks that the decoded response contains required fields.
	validateResponse func(raw json.RawMessage) error
}

// Client is a concurrency-safe JSON-RPC 2.0 client for herdr-core (hc).
//
// A single Client multiplexes concurrent RPC calls over one connection by
// JSON-RPC request ID. Subscriptions ([EventsService.Subscribe]) and live
// terminal streams ([TerminalsService.Attach]) open dedicated connections so
// they never block ordinary RPC calls. Call [Client.Close] when finished to
// release all underlying sockets or child processes.
type Client struct {
	// Server exposes core lifecycle and inspection operations (server.*).
	Server *ServerService
	// Templates exposes template listing operations (templates.*).
	Templates *TemplatesService
	// Terminals exposes terminal lifecycle and interaction operations (terminal.*).
	Terminals *TerminalsService
	// Events exposes live event subscriptions (events.subscribe).
	Events *EventsService
	// Files exposes file read, write, and exact text edit operations (file.*).
	Files *FilesService
	// Documents exposes opaque versioned JSON document operations (doc.*).
	Documents *DocumentsService
	// Machines exposes peer machine management and direct exec operations (machine.*).
	Machines *MachinesService

	// cfg holds the immutable configuration resolved at NewClient time.
	cfg config

	// closeCtx is canceled when Close is called, aborting in-flight dials,
	// subscriptions, and attach streams immediately.
	closeCtx context.Context
	// closeCancel cancels closeCtx during Close.
	closeCancel context.CancelFunc

	// initMu serializes opening and handshaking the primary RPC connection via
	// initDone so waiting callers can abort immediately when ctx is canceled.
	initMu sync.Mutex
	// initDone is non-nil while one goroutine is dialing or running auto-hello.
	initDone chan struct{}

	// mu guards closed, rpc, helloState, and activeClosers.
	mu sync.Mutex
	// closed reports whether Close has been called.
	closed bool
	// rpc is the active JSON-RPC 2.0 client, initialized lazily or via Connect.
	rpc *jsonrpc.Client
	// helloState holds the last verified HelloResult for the active connection.
	helloState *HelloResult
	// activeClosers tracks dedicated connections opened for events or attach so
	// Client.Close tears them down cleanly.
	activeClosers map[io.Closer]struct{}
}

// NewClient constructs a [Client] with opts. It validates configuration without
// opening a connection or starting herdr-core.
func NewClient(opts ...Option) (*Client, error) {
	cfg := config{
		mode:            modeUnixSocket,
		session:         DefaultSession,
		verifyOwner:     true,
		autoHello:       true,
		timeout:         DefaultTimeout,
		maxMessageBytes: DefaultMaxMessageBytes,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("herdrcore: option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	closeCtx, closeCancel := context.WithCancel(context.Background())
	c := &Client{
		cfg:           cfg,
		closeCtx:      closeCtx,
		closeCancel:   closeCancel,
		activeClosers: make(map[io.Closer]struct{}),
	}
	c.Server = &ServerService{client: c}
	c.Templates = &TemplatesService{client: c}
	c.Terminals = &TerminalsService{client: c}
	c.Events = &EventsService{client: c}
	c.Files = &FilesService{client: c}
	c.Documents = &DocumentsService{client: c}
	c.Machines = &MachinesService{client: c}
	return c, nil
}

// Connect eagerly opens the underlying transport and, when [WithAutoHello] is
// enabled (default), performs the `hello` handshake to verify protocol
// generation compatibility.
func (c *Client) Connect(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	_, err := c.ensureRPC(ctx, true)
	return err
}

// Close closes the underlying transport connection and all active event or
// attach streams, preventing further calls. It is safe to call Close
// concurrently or multiple times.
func (c *Client) Close() error {
	c.mu.Lock()
	c.closed = true
	rpc := c.rpc
	c.rpc = nil
	c.helloState = nil
	closers := make([]io.Closer, 0, len(c.activeClosers))
	for cl := range c.activeClosers {
		closers = append(closers, cl)
	}
	clear(c.activeClosers)
	c.mu.Unlock()

	c.closeCancel()

	var firstErr error
	for _, cl := range closers {
		if err := cl.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if rpc != nil {
		// jsonrpc.Client.Close always returns nil.
		_ = rpc.Close()
	}
	return firstErr
}

// trackCloser registers a dedicated stream closer with the client. It returns
// ErrClosed if the client has already been closed.
func (c *Client) trackCloser(cl io.Closer) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return ErrClosed
	}
	c.activeClosers[cl] = struct{}{}
	return nil
}

// untrackCloser removes a dedicated stream closer from the client.
func (c *Client) untrackCloser(cl io.Closer) {
	c.mu.Lock()
	delete(c.activeClosers, cl)
	c.mu.Unlock()
}

// Hello sends the `hello` handshake method with the requested options. If
// opts.Generation is nil, [ProtocolGeneration] is sent. It validates that the
// core speaks [ProtocolGeneration] and returns [*ProtocolVersionError] if not.
//
// Passing Framed: true on the shared plain-mode connection is rejected because
// switching the shared connection to binary framing would break concurrent RPC
// calls; use [TerminalsService.Attach] for framed streams.
func (c *Client) Hello(ctx context.Context, opts *HelloOptions) (HelloResult, error) {
	if ctx == nil {
		return HelloResult{}, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if opts != nil && opts.Framed != nil && *opts.Framed {
		return HelloResult{}, fmt.Errorf("%w: framed mode cannot be enabled on the shared plain connection; use Terminals.Attach", ErrInvalidParams)
	}
	rpc, err := c.ensureRPC(ctx, false)
	if err != nil {
		return HelloResult{}, err
	}

	req := helloRequest{}
	gen := ProtocolGeneration
	if opts != nil {
		if opts.Generation != nil {
			gen = *opts.Generation
		}
		req.Framed = opts.Framed
		req.Core = opts.Core
		req.CallsYou = opts.CallsYou
		req.Features = opts.Features
	}
	req.Generation = &gen

	var out HelloResult
	if err := c.invoke(ctx, rpc, "hello", req, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.Generation == 0 && out.Version == "" {
				return errors.New("missing generation and version in hello result")
			}
			return nil
		},
	}); err != nil {
		return HelloResult{}, err
	}
	if out.Generation != ProtocolGeneration {
		return out, &ProtocolVersionError{
			FoundGeneration:    out.Generation,
			RequiredGeneration: ProtocolGeneration,
			ServerVersion:      out.Version,
		}
	}

	c.mu.Lock()
	if c.rpc == rpc {
		cp := out
		c.helloState = &cp
	}
	c.mu.Unlock()

	return out, nil
}

// Discover calls `rpc.discover` and returns the raw OpenRPC 1.x document
// advertised by the running herdr-core instance.
func (c *Client) Discover(ctx context.Context) (json.RawMessage, error) {
	var out json.RawMessage
	if err := c.callWithOptions(ctx, "rpc.discover", struct{}{}, &out, callOptions{
		validateResponse: func(raw json.RawMessage) error {
			trimmed := bytes.TrimSpace(raw)
			if len(trimmed) == 0 || trimmed[0] != '{' {
				return errors.New("rpc.discover result must be a JSON object")
			}
			return nil
		},
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// call ensures an active connection (with automatic hello when configured),
// checks method support if known, and executes one JSON-RPC request.
func (c *Client) call(ctx context.Context, method string, params, out any, mutating bool) error {
	return c.callWithOptions(ctx, method, params, out, callOptions{mutating: mutating})
}

// callWithOptions executes one JSON-RPC request with custom timeout and
// response validation rules.
func (c *Client) callWithOptions(ctx context.Context, method string, params, out any, opts callOptions) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("herdrcore: %s: %w", method, err)
	}
	rpc, err := c.ensureRPC(ctx, true)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("herdrcore: %s: %w", method, err)
	}

	c.mu.Lock()
	hs := c.helloState
	c.mu.Unlock()
	if hs != nil && len(hs.Methods) > 0 && !slices.Contains(hs.Methods, method) {
		return &ProtocolVersionError{
			FoundGeneration:    hs.Generation,
			RequiredGeneration: ProtocolGeneration,
			ServerVersion:      hs.Version,
			Method:             method,
		}
	}

	return c.invoke(ctx, rpc, method, params, out, opts)
}

// invoke runs a single JSON-RPC call on rpc with timeout, logging, response
// validation, and error translation. Params are never logged to avoid leaking
// env or sent text.
func (c *Client) invoke(ctx context.Context, rpc *jsonrpc.Client, method string, params, out any, opts callOptions) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("herdrcore: %s: %w", method, err)
	}
	if c.closeCtx.Err() != nil {
		return ErrClosed
	}

	callCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		if opts.waitCall {
			if opts.waitTimeout != nil {
				callCtx, cancel = context.WithTimeout(ctx, *opts.waitTimeout+waitGraceMargin)
				defer cancel()
			}
			// When opts.waitTimeout is nil, the core enforces its own configured
			// wait timeout (default 180s or 10s for interrupt), so do not apply
			// the short DefaultTimeout.
		} else if c.cfg.timeout > 0 {
			callCtx, cancel = context.WithTimeout(ctx, c.cfg.timeout)
			defer cancel()
		}
	}

	start := time.Now()
	var raw json.RawMessage
	err := rpc.Call(callCtx, method, params, &raw)
	if c.cfg.logger != nil {
		c.cfg.logger.Debug("herdrcore rpc",
			slog.String("method", method),
			slog.Duration("duration", time.Since(start)),
			slog.Bool("ok", err == nil),
		)
	}
	if err != nil {
		translated := c.translateCallError(method, err, opts.mutating)
		if errors.Is(err, jsonrpc.ErrConnectionLost) {
			c.dropRPC(rpc)
		}
		return translated
	}

	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		invErr := fmt.Errorf("%w: %s returned null or empty result", ErrInvalidResponse, method)
		if opts.mutating {
			return &UnknownOutcomeError{Method: method, Cause: invErr}
		}
		return invErr
	}
	if out != nil {
		if err := json.Unmarshal(trimmed, out); err != nil {
			invErr := fmt.Errorf("%w: decode %s: %w", ErrInvalidResponse, method, err)
			if opts.mutating {
				return &UnknownOutcomeError{Method: method, Cause: invErr}
			}
			return invErr
		}
	}
	if opts.validateResponse != nil {
		if err := opts.validateResponse(trimmed); err != nil {
			invErr := fmt.Errorf("%w: %s: %w", ErrInvalidResponse, method, err)
			if opts.mutating {
				return &UnknownOutcomeError{Method: method, Cause: invErr}
			}
			return invErr
		}
	}
	return nil
}

// ensureRPC returns the active JSON-RPC client, opening the transport and
// optionally performing the initial hello handshake when needed.
//
// Initialization is coordinated via initDone so concurrent callers send at most
// one hello handshake per connection while remaining responsive to ctx.Done().
func (c *Client) ensureRPC(ctx context.Context, runAutoHello bool) (*jsonrpc.Client, error) {
	for {
		// Fast path when already connected and handshaked.
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return nil, ErrClosed
		}
		if c.rpc != nil && (!runAutoHello || !c.cfg.autoHello || c.helloState != nil) {
			rpc := c.rpc
			c.mu.Unlock()
			return rpc, nil
		}
		c.mu.Unlock()

		// Acquire single-flight initialization slot without blocking canceled callers.
		c.initMu.Lock()
		if c.initDone != nil {
			waitCh := c.initDone
			c.initMu.Unlock()
			select {
			case <-waitCh:
				continue
			case <-ctx.Done():
				return nil, fmt.Errorf("herdrcore: connect: %w", ctx.Err())
			case <-c.closeCtx.Done():
				return nil, ErrClosed
			}
		}
		done := make(chan struct{})
		c.initDone = done
		c.initMu.Unlock()

		rpc, err := c.initPrimaryRPC(ctx, runAutoHello)

		c.initMu.Lock()
		if c.initDone == done {
			c.initDone = nil
		}
		c.initMu.Unlock()
		close(done)

		return rpc, err
	}
}

// initPrimaryRPC performs the single-flight dial and optional auto-hello.
func (c *Client) initPrimaryRPC(ctx context.Context, runAutoHello bool) (*jsonrpc.Client, error) {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil, ErrClosed
	}
	existing := c.rpc
	needHello := runAutoHello && c.cfg.autoHello && c.helloState == nil
	c.mu.Unlock()

	if existing != nil {
		if needHello {
			if err := c.performAutoHello(ctx, existing); err != nil {
				if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
					c.dropRPC(existing)
				}
				return nil, err
			}
		}
		return existing, nil
	}

	dialCtx, cancelDial := c.linkCloseContext(ctx)
	defer cancelDial()

	conn, err := c.dialTransport(dialCtx)
	if err != nil {
		if c.closeCtx.Err() != nil {
			return nil, ErrClosed
		}
		return nil, err
	}

	var rpcOpts []jsonrpc.Option
	if c.cfg.logger != nil {
		rpcOpts = append(rpcOpts, jsonrpc.WithLogger(c.cfg.logger))
	}
	rpc := jsonrpc.NewClient(conn, rpcOpts...)

	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		_ = rpc.Close()
		return nil, ErrClosed
	}
	c.rpc = rpc
	c.mu.Unlock()

	if runAutoHello && c.cfg.autoHello {
		if err := c.performAutoHello(dialCtx, rpc); err != nil {
			c.dropRPC(rpc)
			if c.closeCtx.Err() != nil {
				return nil, ErrClosed
			}
			return nil, err
		}
	}
	return rpc, nil
}

// linkCloseContext returns a child context derived from ctx that is also
// canceled when c.Close() is called.
func (c *Client) linkCloseContext(ctx context.Context) (context.Context, context.CancelFunc) {
	linked, cancel := context.WithCancel(ctx)
	stop := context.AfterFunc(c.closeCtx, cancel)
	return linked, func() {
		stop()
		cancel()
	}
}

// performAutoHello executes the protocol generation handshake on rpc.
func (c *Client) performAutoHello(ctx context.Context, rpc *jsonrpc.Client) error {
	gen := ProtocolGeneration
	var out HelloResult
	if err := c.invoke(ctx, rpc, "hello", helloRequest{Generation: &gen}, &out, callOptions{
		validateResponse: func(_ json.RawMessage) error {
			if out.Generation == 0 && out.Version == "" {
				return errors.New("missing generation and version in hello result")
			}
			return nil
		},
	}); err != nil {
		return err
	}
	if out.Generation != ProtocolGeneration {
		return &ProtocolVersionError{
			FoundGeneration:    out.Generation,
			RequiredGeneration: ProtocolGeneration,
			ServerVersion:      out.Version,
		}
	}
	c.mu.Lock()
	if c.rpc == rpc {
		cp := out
		c.helloState = &cp
	}
	c.mu.Unlock()
	return nil
}

// dropRPC clears and closes rpc if it is still the active connection.
func (c *Client) dropRPC(rpc *jsonrpc.Client) {
	c.mu.Lock()
	if c.rpc == rpc {
		c.rpc = nil
		c.helloState = nil
	}
	c.mu.Unlock()
	_ = rpc.Close()
}

// dialTransport opens a framed JSON-RPC connection according to c.cfg.mode.
func (c *Client) dialTransport(ctx context.Context) (transport.Conn, error) {
	dialCtx := ctx
	var cancel context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.cfg.timeout > 0 {
		dialCtx, cancel = context.WithTimeout(ctx, c.cfg.timeout)
		defer cancel()
	}
	if err := dialCtx.Err(); err != nil {
		return nil, err
	}

	switch c.cfg.mode {
	case modeDialFunc:
		nc, err := c.cfg.dialFunc(dialCtx)
		if err != nil {
			return nil, translateDialError(err, "custom dialer")
		}
		return transport.NewFramedConn(nc, transport.NewLineFramer(), c.cfg.maxMessageBytes), nil

	case modeUnixSocket:
		path := c.cfg.socketPath
		if path == "" {
			var err error
			path, err = resolveSocketPathForSession(c.cfg.session)
			if err != nil {
				return nil, err
			}
		}
		conn, err := transport.DialUnix(dialCtx, transport.UnixConfig{
			Path:            path,
			Framer:          transport.NewLineFramer(),
			MaxMessageBytes: c.cfg.maxMessageBytes,
			VerifyOwner:     c.cfg.verifyOwner,
		})
		if err != nil {
			return nil, translateDialError(err, path)
		}
		return conn, nil

	case modeHCConnect:
		if err := checkHCConnectAutoStart(dialCtx, c.cfg.autoStart, c.cfg.socketPath, func(_ string) (string, error) {
			return resolveSocketPathForSession(c.cfg.session)
		}, probeUnixSocket); err != nil {
			return nil, err
		}
		args := []string{"connect"}
		if c.cfg.session != "" && c.cfg.session != DefaultSession {
			args = append(args, "--session", c.cfg.session)
		}
		conn, err := transport.StartProcess(dialCtx, transport.ProcessConfig{
			Program:         c.cfg.hcPath,
			Args:            args,
			Env:             c.cfg.processEnv,
			Framer:          transport.NewLineFramer(),
			MaxMessageBytes: c.cfg.maxMessageBytes,
		})
		if err != nil {
			return nil, translateDialError(err, c.cfg.hcPath)
		}
		return conn, nil

	case modeCommand:
		conn, err := transport.StartProcess(dialCtx, transport.ProcessConfig{
			Program:         c.cfg.commandProgram,
			Args:            c.cfg.commandArgs,
			Env:             c.cfg.processEnv,
			Framer:          transport.NewLineFramer(),
			MaxMessageBytes: c.cfg.maxMessageBytes,
		})
		if err != nil {
			return nil, translateDialError(err, c.cfg.commandProgram)
		}
		return conn, nil

	default:
		return nil, fmt.Errorf("%w: unknown transport mode", ErrInvalidParams)
	}
}

// translateDialError maps internal transport dial errors to public sentinels.
func translateDialError(err error, target string) error {
	switch {
	case errors.Is(err, transport.ErrSocketNotFound), errors.Is(err, transport.ErrSocketNotListening):
		return fmt.Errorf("%w at %s: %w", ErrCoreNotRunning, target, err)
	case errors.Is(err, transport.ErrSocketPermission), errors.Is(err, transport.ErrSocketOwnerMismatch):
		return fmt.Errorf("%w at %s: %w", ErrSocketPermission, target, err)
	case errors.Is(err, transport.ErrSocketPathTooLong):
		return fmt.Errorf("%w: %w", ErrSocketPathTooLong, err)
	case errors.Is(err, transport.ErrUnsupportedPlatform):
		return fmt.Errorf("%w: %w", ErrUnsupportedPlatform, err)
	default:
		return fmt.Errorf("herdrcore: connect %s: %w", target, err)
	}
}

// translateCallError converts internal JSON-RPC and transport errors into
// public typed errors and sentinels.
func (c *Client) translateCallError(method string, err error, mutating bool) error {
	var rpcErr *jsonrpc.RPCError
	if errors.As(err, &rpcErr) {
		var dataFields struct {
			Kind string `json:"kind"`
			Hint string `json:"hint"`
		}
		if len(rpcErr.Data) > 0 {
			_ = json.Unmarshal(rpcErr.Data, &dataFields)
		}
		kind := ErrorKind(dataFields.Kind)
		if kind == KindUnsupportedGeneration {
			return &ProtocolVersionError{
				RequiredGeneration: ProtocolGeneration,
				Message:            rpcErr.Message,
			}
		}
		if rpcErr.Code == jsonrpc.CodeMethodNotFound {
			c.mu.Lock()
			hs := c.helloState
			c.mu.Unlock()
			pve := &ProtocolVersionError{
				RequiredGeneration: ProtocolGeneration,
				Method:             method,
				Message:            rpcErr.Message,
			}
			if hs != nil {
				pve.FoundGeneration = hs.Generation
				pve.ServerVersion = hs.Version
			}
			return pve
		}
		return &CoreError{
			Method:  method,
			Code:    rpcErr.Code,
			Kind:    kind,
			Message: rpcErr.Message,
			Hint:    dataFields.Hint,
			Data:    append(json.RawMessage(nil), rpcErr.Data...),
		}
	}

	if errors.Is(err, transport.ErrMessageTooLarge) && !errors.Is(err, jsonrpc.ErrConnectionLost) {
		// Refused before writing bytes to the wire; connection stays intact and
		// the operation definitely did not execute.
		return fmt.Errorf("%w: %w", ErrMessageTooLarge, err)
	}
	if errors.Is(err, jsonrpc.ErrClosed) {
		if mutating {
			return &UnknownOutcomeError{Method: method, Cause: ErrClosed}
		}
		return ErrClosed
	}
	if errors.Is(err, jsonrpc.ErrConnectionLost) {
		cause := ErrConnectionLost
		if errors.Is(err, transport.ErrMessageTooLarge) {
			cause = fmt.Errorf("%w: %w", ErrMessageTooLarge, ErrConnectionLost)
		}
		if mutating {
			return &UnknownOutcomeError{Method: method, Cause: cause}
		}
		return fmt.Errorf("%w: %s", cause, method)
	}
	if errors.Is(err, jsonrpc.ErrInvalidResponse) {
		invErr := fmt.Errorf("%w: %w", ErrInvalidResponse, err)
		if mutating {
			return &UnknownOutcomeError{Method: method, Cause: invErr}
		}
		return invErr
	}
	if mutating && (errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled)) {
		return &UnknownOutcomeError{Method: method, Cause: err}
	}
	return fmt.Errorf("herdrcore: %s: %w", method, err)
}

// checkHCConnectAutoStart enforces the no-auto-start guarantee before spawning
// local `hc connect`. When the platform cannot probe a local socket (such as
// Windows) and autoStart is false, it refuses with a clear error pointing to
// WithAutoStart(true).
func checkHCConnectAutoStart(
	ctx context.Context,
	autoStart bool,
	explicitSocket string,
	resolve func(string) (string, error),
	probe func(context.Context, string) bool,
) error {
	if autoStart {
		return nil
	}
	sockPath := explicitSocket
	if sockPath == "" {
		var err error
		sockPath, err = resolve("")
		if err != nil {
			if errors.Is(err, ErrUnsupportedPlatform) {
				return fmt.Errorf("%w: cannot probe whether herdr-core is running before spawning hc connect; pass WithAutoStart(true) to allow hc connect to start a stopped core", ErrUnsupportedPlatform)
			}
			return err
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if sockPath == "" {
		return fmt.Errorf("%w: cannot probe whether herdr-core is running before spawning hc connect; pass WithAutoStart(true) to allow hc connect to start a stopped core", ErrCoreNotRunning)
	}
	if !probe(ctx, sockPath) {
		if err := ctx.Err(); err != nil {
			return err
		}
		return fmt.Errorf("%w: no core listening at %s (pass WithAutoStart(true) to allow hc connect to start it)", ErrCoreNotRunning, sockPath)
	}
	return nil
}

// requireJSONKey checks that raw is a JSON object containing key.
func requireJSONKey(raw json.RawMessage, key string) error {
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return err
	}
	if _, ok := obj[key]; !ok {
		return fmt.Errorf("missing required field %q", key)
	}
	return nil
}
