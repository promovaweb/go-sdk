package herdrcore

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// framedConn manages a dedicated binary-framed connection opened via
// `hello{framed: true}` for channel-0 JSON-RPC calls (such as chunked uploads).
//
// Closing framedConn or canceling a call context immediately closes the
// underlying stream so neither reads nor writes ever block indefinitely even
// when the peer stops reading.
type framedConn struct {
	// client is the owning SDK client.
	client *Client
	// raw is the dedicated bidirectional byte stream.
	raw io.ReadWriteCloser
	// br buffers reads from raw, preserving bytes arriving right after hello.
	br *bufio.Reader
	// maxFrameBytes is the maximum binary frame payload size (capped at 16 MiB).
	maxFrameBytes int

	// rpcSem is a 1-token channel semaphore serializing channel-0 JSON-RPC calls
	// while remaining selectable against ctx.Done() and closeCh.
	rpcSem chan struct{}
	// nextID increments for each framed JSON-RPC request (hello uses id 1).
	nextID int64

	// closed records whether Close has been called.
	closed atomic.Bool
	// closeCh is closed once by Close to unblock any waiter on rpcSem.
	closeCh chan struct{}
	// closeOnce ensures raw is closed and untracked at most once.
	closeOnce sync.Once
	// closeErr stores the error returned by closing raw.
	closeErr error
}

// openFramedConn dials a dedicated raw stream, tracks it on c so Client.Close
// tears it down, and upgrades the stream to binary framed mode with
// `hello{generation: 1, framed: true}`.
func openFramedConn(ctx context.Context, c *Client) (*framedConn, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("herdrcore: framed connect: %w", err)
	}
	if c.closeCtx.Err() != nil {
		return nil, ErrClosed
	}

	dialCtx, cancelDial := c.linkCloseContext(ctx)
	defer cancelDial()

	raw, err := c.dialRawStream(dialCtx)
	if err != nil {
		if c.closeCtx.Err() != nil {
			return nil, ErrClosed
		}
		return nil, err
	}

	maxFrame := c.cfg.maxMessageBytes
	if maxFrame <= 0 || maxFrame > MaxAttachFrameBytes {
		maxFrame = MaxAttachFrameBytes
	}

	sem := make(chan struct{}, 1)
	sem <- struct{}{}
	fc := &framedConn{
		client:        c,
		raw:           raw,
		br:            bufio.NewReader(raw),
		maxFrameBytes: maxFrame,
		rpcSem:        sem,
		nextID:        1,
		closeCh:       make(chan struct{}),
	}
	if trackErr := c.trackCloser(fc); trackErr != nil {
		_ = raw.Close()
		return nil, trackErr
	}

	helloCtx, cancelLink := c.linkCloseContext(ctx)
	defer cancelLink()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && c.cfg.timeout > 0 {
		var cancelTimeout context.CancelFunc
		helloCtx, cancelTimeout = context.WithTimeout(helloCtx, c.cfg.timeout)
		defer cancelTimeout()
	}

	stopAbort := context.AfterFunc(helloCtx, func() {
		_ = fc.Close()
	})
	defer stopAbort()

	gen := ProtocolGeneration
	framedTrue := true
	helloRes, err := callPlainHelloFramed(fc.raw, fc.br, maxFrame, helloRequest{
		Generation: &gen,
		Framed:     &framedTrue,
	}, c)
	if err != nil {
		_ = fc.Close()
		if c.closeCtx.Err() != nil {
			return nil, ErrClosed
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, fmt.Errorf("herdrcore: hello: %w", ctxErr)
		}
		return nil, err
	}
	if helloRes.Generation != ProtocolGeneration {
		_ = fc.Close()
		return nil, &ProtocolVersionError{
			FoundGeneration:    helloRes.Generation,
			RequiredGeneration: ProtocolGeneration,
			ServerVersion:      helloRes.Version,
		}
	}
	if !helloRes.Framed {
		_ = fc.Close()
		return nil, fmt.Errorf("%w: core did not switch to framed mode", ErrNeedsFramed)
	}
	return fc, nil
}

// acquireTurn waits for exclusive access to channel-0 RPC on fc while honoring
// ctx.Done(), Client.Close, and fc.Close.
func (fc *framedConn) acquireTurn(ctx context.Context) error {
	select {
	case <-fc.rpcSem:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-fc.client.closeCtx.Done():
		return ErrClosed
	case <-fc.closeCh:
		return ErrClosed
	}
}

// releaseTurn returns the channel-0 RPC token.
func (fc *framedConn) releaseTurn() {
	fc.rpcSem <- struct{}{}
}

// call sends one JSON-RPC request over channel 0 on this framed connection,
// validates the response, and translates errors consistently with Client.
func (fc *framedConn) call(ctx context.Context, method string, params, out any, opts callOptions) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("herdrcore: %s: %w", method, err)
	}
	if fc.closed.Load() || fc.client.closeCtx.Err() != nil {
		return ErrClosed
	}

	if err := fc.acquireTurn(ctx); err != nil {
		if errors.Is(err, ErrClosed) {
			return ErrClosed
		}
		return fmt.Errorf("herdrcore: %s: %w", method, err)
	}
	defer fc.releaseTurn()

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("herdrcore: %s: %w", method, err)
	}
	if fc.closed.Load() || fc.client.closeCtx.Err() != nil {
		return ErrClosed
	}

	// Marshal and verify request size once before writing any frame so an
	// oversized outgoing request is rejected cleanly without ErrUnknownOutcome.
	fc.nextID++
	id := fc.nextID
	reqPayload, err := marshalFramedRPCRequest(id, method, params, fc.maxFrameBytes)
	if err != nil {
		return err
	}

	callCtx, cancelLink := fc.client.linkCloseContext(ctx)
	defer cancelLink()
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && fc.client.cfg.timeout > 0 {
		var cancelTimeout context.CancelFunc
		callCtx, cancelTimeout = context.WithTimeout(callCtx, fc.client.cfg.timeout)
		defer cancelTimeout()
	}

	// Closing raw on context cancel or Close unblocks any stuck read/write
	// immediately even if the peer stopped reading.
	stopAbort := context.AfterFunc(callCtx, func() {
		_ = fc.raw.Close()
	})
	defer stopAbort()

	start := time.Now()
	raw, err := callFramedRPCPayload[json.RawMessage](fc.raw, fc.br, fc.maxFrameBytes, id, method, reqPayload, fc.client, nil)
	if fc.client.cfg.logger != nil {
		fc.client.cfg.logger.Debug("herdrcore framed rpc",
			slog.String("method", method),
			slog.Duration("duration", time.Since(start)),
			slog.Bool("ok", err == nil),
		)
	}
	if err != nil {
		var coreErr *CoreError
		var pve *ProtocolVersionError
		if errors.As(err, &coreErr) || errors.As(err, &pve) {
			return err
		}
		if errors.Is(err, ErrMessageTooLarge) {
			// Outgoing size was already validated above, so ErrMessageTooLarge
			// here comes from reading an oversized response after sending.
			_ = fc.Close()
			return wrapFramedErr(method, opts.mutating, err)
		}
		if fc.closed.Load() || fc.client.closeCtx.Err() != nil {
			return wrapFramedErr(method, opts.mutating, ErrClosed)
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			_ = fc.Close()
			return wrapFramedErr(method, opts.mutating, ctxErr)
		}
		if callErr := callCtx.Err(); callErr != nil {
			_ = fc.Close()
			return wrapFramedErr(method, opts.mutating, callErr)
		}
		if errors.Is(err, ErrConnectionLost) {
			_ = fc.Close()
			return wrapFramedErr(method, opts.mutating, ErrConnectionLost)
		}
		return wrapFramedErr(method, opts.mutating, fmt.Errorf("%w: %w", ErrInvalidResponse, err))
	}

	trimmed := bytes.TrimSpace(raw)
	if out != nil {
		if err := json.Unmarshal(trimmed, out); err != nil {
			return wrapFramedErr(method, opts.mutating, fmt.Errorf("%w: decode %s: %w", ErrInvalidResponse, method, err))
		}
	}
	if opts.validateResponse != nil {
		if err := opts.validateResponse(trimmed); err != nil {
			return wrapFramedErr(method, opts.mutating, fmt.Errorf("%w: %s: %w", ErrInvalidResponse, method, err))
		}
	}
	return nil
}

// wrapFramedErr wraps cause in UnknownOutcomeError when mutating is true, or
// returns cause directly for read-only framed calls.
func wrapFramedErr(method string, mutating bool, cause error) error {
	if mutating {
		return &UnknownOutcomeError{Method: method, Cause: cause}
	}
	return cause
}

// Close closes the underlying raw stream immediately without waiting for any
// in-flight RPC call. It is idempotent and safe for concurrent calls.
func (fc *framedConn) Close() error {
	fc.closed.Store(true)
	fc.closeOnce.Do(func() {
		close(fc.closeCh)
		fc.client.untrackCloser(fc)
		fc.closeErr = fc.raw.Close()
	})
	return fc.closeErr
}
