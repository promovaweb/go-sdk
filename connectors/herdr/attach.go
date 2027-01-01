package herdrcore

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"iter"
	"os"
	"os/exec"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/promovaweb/go-sdk/connectors/herdr/internal/jsonrpc"
	"github.com/promovaweb/go-sdk/connectors/herdr/internal/transport"
)

const (
	// MaxAttachFrameBytes is the protocol maximum payload size for a single
	// binary frame in framed mode (16 MiB).
	MaxAttachFrameBytes = 16 << 20

	// DefaultAttachFrameBuffer is the default bounded queue size for incoming
	// attach frames.
	DefaultAttachFrameBuffer = 128

	// DefaultAttachCreditThreshold is the default number of consumed DATA bytes
	// after which an automatic CREDIT frame is sent back to the core (32 KiB,
	// well within the 256 KiB initial stream credit).
	DefaultAttachCreditThreshold = 32 << 10

	// frameHeaderBytes is the fixed binary header size:
	// [channel u32 LE][kind u8][len u32 LE].
	frameHeaderBytes = 9
)

// FrameKind identifies the binary frame type on a framed herdr-core connection.
type FrameKind uint8

const (
	// FrameData carries a JSON-RPC message on channel 0 or raw terminal stream
	// bytes on an attach channel.
	FrameData FrameKind = 0
	// FrameCredit carries a u32 LE count of consumed DATA bytes.
	FrameCredit FrameKind = 1
	// FrameClose terminates a channel; from the core it may carry a JSON reason.
	FrameClose FrameKind = 2
	// FrameResize carries u16 LE cols and u16 LE rows (viewer -> core, or
	// core -> observer when resize_notifications is negotiated).
	FrameResize FrameKind = 3
	// FrameFocus carries a single byte (1 gained focus, 0 lost focus).
	FrameFocus FrameKind = 4
	// FrameFacts carries JSON display facts (Display plus optional preferred size).
	FrameFacts FrameKind = 5
	// FrameAutomaticInput carries terminal-generated reply bytes that must not
	// count as human activity or claim size ownership.
	FrameAutomaticInput FrameKind = 6
	// FrameSizeControl carries core -> viewer u16 LE cols, u16 LE rows, u8 flags
	// (bit 0 indicates this viewer leads).
	FrameSizeControl FrameKind = 7
)

// AttachParams configures `terminal.attach`.
type AttachParams struct {
	// Terminal is the live terminal address, name, or "machine/t7" (required).
	Terminal string `json:"terminal"`
	// Cols is the viewer's initial width in columns (required, >= 1).
	Cols uint16 `json:"cols"`
	// Rows is the viewer's initial height in rows (required, >= 1).
	Rows uint16 `json:"rows"`
	// Caller identifies the calling terminal (`HC_TERMINAL_ID`), if any.
	Caller *string `json:"caller,omitempty"`
	// Display reports the viewer's colors and cell geometry for display queries.
	Display *Display `json:"display,omitempty"`
	// History is the number of scrollback lines to show first (main screen only).
	History *uint `json:"history,omitempty"`
	// Observe opens a watch-only stream that never types or resizes.
	Observe *bool `json:"observe,omitempty"`
	// ResizeNotifications opts an observer into core-to-viewer RESIZE frames
	// before replacement paints.
	ResizeNotifications *bool `json:"resize_notifications,omitempty"`
	// Resumed joins passively after a dropped line.
	Resumed *bool `json:"resumed,omitempty"`
	// SizeControl requests ordered SIZE_CONTROL frames when supported by the core.
	SizeControl *bool `json:"size_control,omitempty"`
}

// AttachDisplayFacts is the payload sent in a FACTS frame (kind 5). It carries
// the viewer's display colors/cell geometry and an optional preferred grid size
// without claiming size control.
type AttachDisplayFacts struct {
	// BG is the default background color as "#rrggbb".
	BG *string `json:"bg,omitempty"`
	// Cell is the cell size in pixels as [width, height].
	Cell *[2]uint32 `json:"cell,omitempty"`
	// Cursor is the cursor color as "#rrggbb".
	Cursor *string `json:"cursor,omitempty"`
	// FG is the default foreground color as "#rrggbb".
	FG *string `json:"fg,omitempty"`
	// Size is the viewer's preferred grid size (applied while this viewer leads).
	Size *InitialSize `json:"size,omitempty"`
}

// AttachCloseReason describes why the core closed an attach channel.
type AttachCloseReason struct {
	// Reason is the terminal finish or loss reason (for example "exited",
	// "killed", "server_stop", "signaled", "size_control_lost").
	Reason TerminalReason `json:"reason,omitempty"`
	// ExitCode is the process exit code, when exited normally.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the terminating signal number, when ended by signal.
	Signal *int32 `json:"signal,omitempty"`
	// Raw preserves the raw JSON payload sent in the CLOSE frame.
	Raw json.RawMessage `json:"-"`
}

// AttachFrame is one ordered frame received from the core on an attach channel.
type AttachFrame struct {
	// Kind identifies the frame type (FrameData, FrameResize, FrameSizeControl,
	// FrameClose, or an unknown future FrameKind).
	Kind FrameKind
	// Data holds raw stream bytes for FrameData (or raw payload for unknown kinds).
	Data []byte
	// Cols is the grid width for FrameResize and FrameSizeControl.
	Cols uint16
	// Rows is the grid height for FrameResize and FrameSizeControl.
	Rows uint16
	// Leads reports whether this viewer currently leads size control (bit 0 of
	// FrameSizeControl flags).
	Leads bool
	// CloseReason holds the decoded close reason for FrameClose, when non-empty.
	CloseReason *AttachCloseReason
}

// AttachOption configures local behavior of [TerminalsService.Attach].
type AttachOption func(*attachConfig) error

// attachConfig holds validated local options for one attach session.
type attachConfig struct {
	// maxFrameBytes bounds each binary frame payload in bytes (<= 16 MiB).
	maxFrameBytes int
	// frameBuffer bounds the incoming frame queue.
	frameBuffer int
	// autoCredit enables automatic CREDIT frames as DATA bytes are consumed.
	autoCredit bool
	// creditThreshold controls how many consumed bytes trigger a CREDIT frame.
	creditThreshold uint32
	// detachTimeout caps how long Close waits for the core's CLOSE reply.
	detachTimeout time.Duration
}

// WithAttachMaxFrameBytes sets the maximum binary frame payload size accepted
// or sent on an attach stream (default [MaxAttachFrameBytes], 16 MiB).
func WithAttachMaxFrameBytes(n int) AttachOption {
	return func(c *attachConfig) error {
		if n <= 0 || n > MaxAttachFrameBytes {
			return fmt.Errorf("%w: attach max frame bytes %d must be between 1 and %d", ErrInvalidParams, n, MaxAttachFrameBytes)
		}
		c.maxFrameBytes = n
		return nil
	}
}

// WithAttachFrameBuffer sets the local queue capacity for incoming attach
// frames (default [DefaultAttachFrameBuffer]).
func WithAttachFrameBuffer(size int) AttachOption {
	return func(c *attachConfig) error {
		if size <= 0 {
			return fmt.Errorf("%w: attach frame buffer must be positive", ErrInvalidParams)
		}
		c.frameBuffer = size
		return nil
	}
}

// WithAttachAutoCredit enables or disables automatic CREDIT frames as DATA
// bytes are consumed (default true).
func WithAttachAutoCredit(enabled bool) AttachOption {
	return func(c *attachConfig) error {
		c.autoCredit = enabled
		return nil
	}
}

// WithAttachCreditThreshold sets how many consumed DATA bytes accumulate
// before an automatic CREDIT frame is sent (default [DefaultAttachCreditThreshold]).
func WithAttachCreditThreshold(bytes uint32) AttachOption {
	return func(c *attachConfig) error {
		if bytes == 0 {
			return fmt.Errorf("%w: attach credit threshold must be positive", ErrInvalidParams)
		}
		c.creditThreshold = bytes
		return nil
	}
}

// WithAttachDetachTimeout sets the maximum duration [AttachSession.Close]
// waits for the core's CLOSE acknowledgment before forcing the connection closed
// (default 500ms).
func WithAttachDetachTimeout(d time.Duration) AttachOption {
	return func(c *attachConfig) error {
		if d <= 0 {
			return fmt.Errorf("%w: attach detach timeout must be positive", ErrInvalidParams)
		}
		c.detachTimeout = d
		return nil
	}
}

// attachWireResult matches the AttachResult schema from herdr-core.
type attachWireResult struct {
	// Channel is the assigned stream channel ID.
	Channel uint32 `json:"channel"`
	// Terminal is the live terminal snapshot at attach time.
	Terminal Terminal `json:"terminal"`
	// ResizeNotifications reports whether the path sends RESIZE before repaints.
	ResizeNotifications bool `json:"resize_notifications"`
	// AutomaticInput reports whether the path accepts AUTOMATIC_INPUT (kind 6).
	AutomaticInput bool `json:"automatic_input"`
	// SizeControl reports whether the path supports SIZE_CONTROL (kind 7).
	SizeControl bool `json:"size_control"`
}

// attachWriteReq represents a single outbound frame queued for writeLoop.
type attachWriteReq struct {
	// kind is the binary frame kind.
	kind FrameKind
	// payload holds the frame bytes.
	payload []byte
	// errCh receives nil on success or the write error (buffered size 1).
	errCh chan error
}

// Attach opens a dedicated binary framed connection to herdr-core, performs
// the `hello` handshake with `framed: true`, calls `terminal.attach`, and
// returns a live [*AttachSession].
//
// Because Attach uses its own dedicated connection, it never blocks or
// interferes with ordinary RPC calls on the same [Client]. Call
// [AttachSession.Detach] or [AttachSession.Close] to disconnect cleanly
// without terminating the remote terminal process.
func (s *TerminalsService) Attach(ctx context.Context, params AttachParams, opts ...AttachOption) (*AttachSession, error) {
	if ctx == nil {
		return nil, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if s.client.closeCtx.Err() != nil {
		return nil, ErrClosed
	}
	if params.Terminal == "" {
		return nil, fmt.Errorf("%w: terminal is required", ErrInvalidParams)
	}
	if params.Cols == 0 || params.Rows == 0 {
		return nil, fmt.Errorf("%w: cols and rows must be at least 1", ErrInvalidParams)
	}

	cfg := attachConfig{
		maxFrameBytes:   MaxAttachFrameBytes,
		frameBuffer:     DefaultAttachFrameBuffer,
		autoCredit:      true,
		creditThreshold: DefaultAttachCreditThreshold,
		detachTimeout:   500 * time.Millisecond,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("herdrcore: attach option must not be nil")
		}
		if err := opt(&cfg); err != nil {
			return nil, err
		}
	}

	dialCtx, cancelDial := s.client.linkCloseContext(ctx)
	defer cancelDial()

	// Apply the client's default timeout to the entire opening handshake
	// (dial + hello + terminal.attach) when ctx has no deadline. Once open,
	// the live AttachSession does not inherit this opening deadline.
	openCtx := dialCtx
	var cancelOpen context.CancelFunc
	if _, hasDeadline := ctx.Deadline(); !hasDeadline && s.client.cfg.timeout > 0 {
		openCtx, cancelOpen = context.WithTimeout(dialCtx, s.client.cfg.timeout)
		defer cancelOpen()
	}

	rawConn, err := s.client.dialRawStream(openCtx)
	if err != nil {
		if s.client.closeCtx.Err() != nil {
			return nil, ErrClosed
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if openCtx.Err() != nil {
			return nil, fmt.Errorf("herdrcore: terminal.attach: %w", openCtx.Err())
		}
		return nil, err
	}

	cleanupConn := true
	defer func() {
		if cleanupConn {
			_ = rawConn.Close()
		}
	}()

	// Abort handshake immediately if caller ctx, openCtx timeout, or client closeCtx cancels.
	stopHandshakeClose := context.AfterFunc(openCtx, func() {
		_ = rawConn.Close()
	})

	br := bufio.NewReader(rawConn)

	// Step 1: Plain-mode `hello` with framed: true.
	gen := ProtocolGeneration
	framedTrue := true
	features := []string{"automatic_input"}
	if params.ResizeNotifications != nil && *params.ResizeNotifications {
		features = append(features, "resize_notifications")
	}
	if params.SizeControl != nil && *params.SizeControl {
		features = append(features, "size_control")
	}
	helloOut, err := callPlainHelloFramed(rawConn, br, s.client.cfg.maxMessageBytes, helloRequest{
		Generation: &gen,
		Framed:     &framedTrue,
		Features:   features,
	}, s.client)
	if err != nil {
		stopHandshakeClose()
		if s.client.closeCtx.Err() != nil {
			return nil, ErrClosed
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if openCtx.Err() != nil {
			return nil, fmt.Errorf("herdrcore: hello: %w", openCtx.Err())
		}
		return nil, err
	}
	if helloOut.Generation != ProtocolGeneration {
		stopHandshakeClose()
		return nil, &ProtocolVersionError{
			FoundGeneration:    helloOut.Generation,
			RequiredGeneration: ProtocolGeneration,
			ServerVersion:      helloOut.Version,
		}
	}
	if !helloOut.Framed {
		stopHandshakeClose()
		return nil, fmt.Errorf("%w: core did not switch connection to framed mode", ErrNeedsFramed)
	}
	if len(helloOut.Methods) > 0 && !slices.Contains(helloOut.Methods, "terminal.attach") {
		stopHandshakeClose()
		return nil, &ProtocolVersionError{
			FoundGeneration:    helloOut.Generation,
			RequiredGeneration: ProtocolGeneration,
			ServerVersion:      helloOut.Version,
			Method:             "terminal.attach",
		}
	}

	// Step 2: Framed-mode `terminal.attach` RPC on channel 0.
	rpcMaxBytes := s.client.cfg.maxMessageBytes
	if rpcMaxBytes <= 0 || rpcMaxBytes > MaxAttachFrameBytes {
		rpcMaxBytes = MaxAttachFrameBytes
	}
	attachRes, err := callFramedRPCValidated[attachWireResult](rawConn, br, rpcMaxBytes, 2, "terminal.attach", params, s.client, func(raw json.RawMessage, out *attachWireResult) error {
		if kErr := requireJSONKey(raw, "channel"); kErr != nil {
			return kErr
		}
		if kErr := requireJSONKey(raw, "terminal"); kErr != nil {
			return kErr
		}
		if out.Terminal.Address == "" {
			return errors.New("missing terminal.address in terminal.attach result")
		}
		return nil
	})
	stopHandshakeClose()
	if err != nil {
		if s.client.closeCtx.Err() != nil {
			return nil, ErrClosed
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if openCtx.Err() != nil {
			return nil, fmt.Errorf("herdrcore: terminal.attach: %w", openCtx.Err())
		}
		return nil, err
	}

	serverHasAutoInput := slices.Contains(helloOut.Features, "automatic_input")
	serverHasSizeControl := slices.Contains(helloOut.Features, "size_control")

	sess := &AttachSession{
		client:              s.client,
		conn:                rawConn,
		reader:              br,
		cfg:                 cfg,
		channel:             attachRes.Channel,
		terminal:            attachRes.Terminal,
		observe:             params.Observe != nil && *params.Observe,
		resizeNotifications: attachRes.ResizeNotifications,
		automaticInput:      serverHasAutoInput && attachRes.AutomaticInput,
		sizeControl:         serverHasSizeControl && attachRes.SizeControl,
		recvCh:              make(chan AttachFrame, cfg.frameBuffer),
		writeCh:             make(chan attachWriteReq),
		closeReqCh:          make(chan chan error, 1),
		creditWake:          make(chan struct{}, 1),
		closing:             make(chan struct{}),
		done:                make(chan struct{}),
		readDone:            make(chan struct{}),
		writeDone:           make(chan struct{}),
		remoteClosed:        make(chan struct{}),
		detachDone:          make(chan struct{}),
	}

	if err := s.client.trackCloser(sess); err != nil {
		return nil, err
	}
	cleanupConn = false

	go sess.writeLoop()
	go sess.readLoop()
	return sess, nil
}

// AttachSession represents a live framed attach stream to a herdr-core terminal.
//
// It implements [io.ReadWriteCloser] for simple byte streaming and also
// exposes [AttachSession.ReadFrame] and [AttachSession.Frames] for callers
// that need exact ordering of DATA, RESIZE, SIZE_CONTROL, and CLOSE frames.
//
// Call [AttachSession.Detach] or [AttachSession.Close] to disconnect without
// terminating the terminal's running program.
type AttachSession struct {
	// client is the parent SDK client used for tracking active closers.
	client *Client
	// conn is the dedicated raw bidirectional connection for this attach stream.
	conn io.ReadWriteCloser
	// reader buffers reads across the plain-to-framed transition.
	reader *bufio.Reader
	// cfg holds validated local attach options.
	cfg attachConfig

	// channel is the stream channel ID assigned by herdr-core.
	channel uint32
	// terminal holds the terminal snapshot returned by terminal.attach.
	terminal Terminal
	// observe reports whether this session is watch-only.
	observe bool
	// resizeNotifications reports negotiated observer RESIZE support.
	resizeNotifications bool
	// automaticInput reports negotiated AUTOMATIC_INPUT (kind 6) support.
	automaticInput bool
	// sizeControl reports negotiated SIZE_CONTROL (kind 7) support.
	sizeControl bool

	// readBufMu guards readBuf used by Read(p).
	readBufMu sync.Mutex
	// readBuf buffers leftover DATA bytes across Read(p) calls.
	readBuf []byte

	// creditMu guards pendingCredit for automatic CREDIT accounting.
	creditMu sync.Mutex
	// pendingCredit accumulates consumed DATA bytes awaiting a CREDIT frame.
	pendingCredit uint32
	// creditWake notifies writeLoop when pendingCredit reaches creditThreshold.
	creditWake chan struct{}

	// recvCh carries ordered frames from readLoop to Read/ReadFrame/Frames.
	recvCh chan AttachFrame
	// writeCh delivers outbound frame requests to writeLoop.
	writeCh chan attachWriteReq
	// closeReqCh delivers a single detach CLOSE request to writeLoop.
	closeReqCh chan chan error

	// mu guards termErr, closeReason, hasCloseReason, detached, and detachErr.
	mu sync.Mutex
	// termErr holds any terminal transport or frame error observed by readLoop or writeLoop.
	termErr error
	// closeReason holds the decoded CLOSE payload from herdr-core.
	closeReason AttachCloseReason
	// hasCloseReason reports whether a core CLOSE frame was received.
	hasCloseReason bool
	// detached reports whether Detach or Close was initiated locally.
	detached bool
	// detachErr stores the result of the first Detach/Close call.
	detachErr error

	// closing is closed immediately when Detach/Close starts so readLoop,
	// writeLoop, and in-flight writes unblock without deadlocking.
	closing chan struct{}
	// done is closed once the session has ended (remote close, detach, or error).
	done chan struct{}
	// readDone is closed when readLoop has exited.
	readDone chan struct{}
	// writeDone is closed when writeLoop has exited.
	writeDone chan struct{}
	// remoteClosed is closed when a CLOSE frame arrives from the core.
	remoteClosed chan struct{}
	// detachDone is closed when the first Detach/Close call finishes.
	detachDone chan struct{}

	// detachStarted ensures only one goroutine drives Detach/Close cleanup
	// while concurrent callers wait bounded by their own ctx.
	detachStarted atomic.Bool
	// framesUsed ensures Frames iterator is single-use.
	framesUsed atomic.Bool
}

// Terminal returns the terminal snapshot returned when `terminal.attach` succeeded.
func (s *AttachSession) Terminal() Terminal {
	return s.terminal
}

// Channel returns the stream channel ID assigned by herdr-core.
func (s *AttachSession) Channel() uint32 {
	return s.channel
}

// ResizeNotifications reports whether the entire attach path confirmed
// core-to-observer RESIZE frames before replacement paints.
func (s *AttachSession) ResizeNotifications() bool {
	return s.resizeNotifications
}

// AutomaticInput reports whether both `hello.features` and `terminal.attach`
// confirmed support for AUTOMATIC_INPUT (kind 6). When false,
// [AttachSession.WriteAutomaticInput] falls back to DATA (kind 0).
func (s *AttachSession) AutomaticInput() bool {
	return s.automaticInput
}

// SizeControl reports whether both `hello.features` and `terminal.attach`
// confirmed ordered SIZE_CONTROL (kind 7) support.
func (s *AttachSession) SizeControl() bool {
	return s.sizeControl
}

// Done returns a channel that is closed when the attach session terminates
// (either because the process ended, the viewer detached, or the connection dropped).
func (s *AttachSession) Done() <-chan struct{} {
	return s.done
}

// CloseReason returns the structured close reason sent by herdr-core in its
// CLOSE frame (for example exit code, signal, or loss reason), if received.
func (s *AttachSession) CloseReason() (AttachCloseReason, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.closeReason, s.hasCloseReason
}

// Read reads raw terminal output bytes (DATA frames) into p, automatically
// replenishing flow-control CREDIT when enabled. When the core closes the
// stream (process exited or viewer detached), Read returns io.EOF and
// [AttachSession.CloseReason] reports the reason. If the connection drops
// unexpectedly or a frame exceeds the configured limit, Read returns that error.
func (s *AttachSession) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}

	s.readBufMu.Lock()
	defer s.readBufMu.Unlock()

	if len(s.readBuf) > 0 {
		n := copy(p, s.readBuf)
		s.readBuf = s.readBuf[n:]
		return n, nil
	}

	for {
		frame, ok := <-s.recvCh
		if !ok {
			if err := s.terminalErr(); err != nil {
				return 0, err
			}
			return 0, io.EOF
		}
		switch frame.Kind {
		case FrameData:
			if len(frame.Data) == 0 {
				continue
			}
			// #nosec G115 -- frame.Data length is bounded by MaxAttachFrameBytes (16 MiB).
			s.accountCredit(uint32(len(frame.Data)))
			n := copy(p, frame.Data)
			if n < len(frame.Data) {
				s.readBuf = append(s.readBuf[:0], frame.Data[n:]...)
			}
			return n, nil
		case FrameClose:
			return 0, io.EOF
		default:
			// Control frames (RESIZE, SIZE_CONTROL) do not carry byte output
			// for io.Reader callers; use ReadFrame or Frames for ordered control.
			continue
		}
	}
}

// ReadFrame reads the next ordered frame (DATA, RESIZE, SIZE_CONTROL, CLOSE,
// or unknown future kind) from the attach stream, respecting ctx cancellation.
// Consuming a DATA frame automatically accounts flow-control CREDIT when enabled.
func (s *AttachSession) ReadFrame(ctx context.Context) (AttachFrame, error) {
	if ctx == nil {
		return AttachFrame{}, fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	select {
	case <-ctx.Done():
		return AttachFrame{}, ctx.Err()
	case frame, ok := <-s.recvCh:
		if !ok {
			if err := s.terminalErr(); err != nil {
				return AttachFrame{}, err
			}
			return AttachFrame{}, io.EOF
		}
		if frame.Kind == FrameData && len(frame.Data) > 0 {
			// #nosec G115 -- frame.Data length is bounded by MaxAttachFrameBytes (16 MiB).
			s.accountCredit(uint32(len(frame.Data)))
		}
		return frame, nil
	}
}

// Frames returns a single-use [iter.Seq2] yielding every ordered [AttachFrame]
// until CLOSE, context cancellation, or stream error.
func (s *AttachSession) Frames(ctx context.Context) iter.Seq2[AttachFrame, error] {
	return func(yield func(AttachFrame, error) bool) {
		if !s.framesUsed.CompareAndSwap(false, true) {
			yield(AttachFrame{}, ErrIteratorReused)
			return
		}
		if ctx == nil {
			yield(AttachFrame{}, fmt.Errorf("%w: context must not be nil", ErrInvalidParams))
			return
		}
		for {
			frame, err := s.ReadFrame(ctx)
			if err != nil {
				if errors.Is(err, io.EOF) && !errors.Is(err, ErrConnectionLost) {
					return
				}
				yield(AttachFrame{}, err)
				return
			}
			if !yield(frame, nil) {
				return
			}
			if frame.Kind == FrameClose {
				return
			}
		}
	}
}

// Write sends raw human input bytes to the terminal as DATA frames (kind 0).
// Payloads larger than the configured frame limit are split into multiple
// frames. Observe-only sessions reject writes with [ErrInvalidParams].
// Input bytes are never logged or included in errors.
func (s *AttachSession) Write(p []byte) (int, error) {
	if s.observe {
		return 0, fmt.Errorf("%w: cannot write input on an observe-only attach session", ErrInvalidParams)
	}
	if len(p) == 0 {
		return 0, nil
	}
	written := 0
	for written < len(p) {
		chunk := p[written:]
		if len(chunk) > s.cfg.maxFrameBytes {
			chunk = chunk[:s.cfg.maxFrameBytes]
		}
		if err := s.sendFrame(context.Background(), FrameData, chunk); err != nil {
			return written, err
		}
		written += len(chunk)
	}
	return written, nil
}

// WriteAutomaticInput sends terminal-generated query reply bytes (for example
// mode 2048 or XTGETTCAP responses). When both `hello.features` and
// `terminal.attach` confirmed `automatic_input`, frames are sent with kind 6
// ([FrameAutomaticInput]); otherwise they fall back to [FrameData] as required
// by the herdr-core protocol.
func (s *AttachSession) WriteAutomaticInput(ctx context.Context, data []byte) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.observe {
		return fmt.Errorf("%w: cannot write input on an observe-only attach session", ErrInvalidParams)
	}
	if len(data) == 0 {
		return nil
	}
	kind := FrameData
	if s.automaticInput {
		kind = FrameAutomaticInput
	}
	for len(data) > 0 {
		if err := ctx.Err(); err != nil {
			return err
		}
		chunk := data
		if len(chunk) > s.cfg.maxFrameBytes {
			chunk = chunk[:s.cfg.maxFrameBytes]
		}
		if err := s.sendFrame(ctx, kind, chunk); err != nil {
			return err
		}
		data = data[len(chunk):]
	}
	return nil
}

// Resize sends a RESIZE frame (kind 3: u16 LE cols, u16 LE rows) to update the
// terminal grid size. Observe-only sessions reject Resize with [ErrInvalidParams].
func (s *AttachSession) Resize(ctx context.Context, cols, rows uint16) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if s.observe {
		return fmt.Errorf("%w: cannot resize an observe-only attach session", ErrInvalidParams)
	}
	if cols == 0 || rows == 0 {
		return fmt.Errorf("%w: cols and rows must be at least 1", ErrInvalidParams)
	}
	var payload [4]byte
	binary.LittleEndian.PutUint16(payload[0:2], cols)
	binary.LittleEndian.PutUint16(payload[2:4], rows)
	return s.sendFrame(ctx, FrameResize, payload[:])
}

// Focus sends a FOCUS frame (kind 4: 1 gained focus, 0 lost focus).
func (s *AttachSession) Focus(ctx context.Context, focused bool) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	var b byte
	if focused {
		b = 1
	}
	return s.sendFrame(ctx, FrameFocus, []byte{b})
}

// SendFacts sends a FACTS frame (kind 5) with JSON display facts and optional
// preferred grid size.
func (s *AttachSession) SendFacts(ctx context.Context, facts AttachDisplayFacts) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	// AttachDisplayFacts contains only primitive fields, so json.Marshal cannot fail.
	payload, _ := json.Marshal(facts)
	if len(payload) > s.cfg.maxFrameBytes {
		return fmt.Errorf("%w: facts payload %d exceeds frame limit %d", ErrMessageTooLarge, len(payload), s.cfg.maxFrameBytes)
	}
	return s.sendFrame(ctx, FrameFacts, payload)
}

// SendCredit sends a CREDIT frame (kind 1: u32 LE) informing the core that n
// bytes of output have been consumed.
func (s *AttachSession) SendCredit(ctx context.Context, n uint32) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if n == 0 {
		return nil
	}
	var payload [4]byte
	binary.LittleEndian.PutUint32(payload[0:4], n)
	return s.sendFrame(ctx, FrameCredit, payload[:])
}

// Detach sends an empty CLOSE frame (kind 2) to detach this viewer without
// terminating the terminal's program, waits briefly for the core's CLOSE
// acknowledgment (bounded by ctx), closes the dedicated connection, and waits
// for the background loops to exit.
//
// Detach always honors ctx even if the incoming frame queue is full or the
// core stopped reading. Concurrent calls wait for completion bounded by their
// own ctx.
func (s *AttachSession) Detach(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("%w: context must not be nil", ErrInvalidParams)
	}

	if !s.detachStarted.CompareAndSwap(false, true) {
		select {
		case <-s.detachDone:
			s.mu.Lock()
			err := s.detachErr
			s.mu.Unlock()
			return err
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	defer close(s.detachDone)

	s.mu.Lock()
	s.detached = true
	s.mu.Unlock()

	// Step 1: Ask writeLoop to send the empty CLOSE frame, bounded by ctx so a
	// stuck peer never blocks Detach.
	closeErrCh := make(chan error, 1)
	closeSent := false
	select {
	case s.closeReqCh <- closeErrCh:
		select {
		case err := <-closeErrCh:
			closeSent = err == nil
		case <-s.writeDone:
		case <-ctx.Done():
		}
	case <-s.writeDone:
	case <-ctx.Done():
	}

	// Step 2: Signal closing immediately so readLoop unblocks even if recvCh
	// is full without a reader.
	s.closeClosing()

	// Step 3: If CLOSE went out cleanly, wait briefly for the core's CLOSE ack.
	if closeSent {
		select {
		case <-s.remoteClosed:
		case <-s.readDone:
		case <-ctx.Done():
		}
	}

	// Step 4: Force-close the dedicated connection to unblock any stuck read or
	// write, then wait for background loops bounded by ctx.
	s.client.untrackCloser(s)
	connErr := s.conn.Close()

	select {
	case <-s.readDone:
	case <-ctx.Done():
	}
	select {
	case <-s.writeDone:
	case <-ctx.Done():
	}

	s.mu.Lock()
	s.detachErr = connErr
	s.mu.Unlock()
	return connErr
}

// Close detaches cleanly without terminating the terminal process and releases
// all session resources within the configured detach timeout (default 500ms).
// It is safe to call concurrently and multiple times.
func (s *AttachSession) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.detachTimeout)
	defer cancel()
	return s.Detach(ctx)
}

// accountCredit tracks consumed DATA bytes and notifies writeLoop without ever
// blocking Read or ReadFrame.
func (s *AttachSession) accountCredit(n uint32) {
	if !s.cfg.autoCredit || n == 0 {
		return
	}
	select {
	case <-s.closing:
		return
	case <-s.done:
		return
	default:
	}

	s.creditMu.Lock()
	s.pendingCredit += n
	shouldWake := s.pendingCredit >= s.cfg.creditThreshold
	s.creditMu.Unlock()

	if shouldWake {
		select {
		case s.creditWake <- struct{}{}:
		default:
		}
	}
}

// takePendingCredit atomically drains accumulated automatic credit bytes.
func (s *AttachSession) takePendingCredit() uint32 {
	s.creditMu.Lock()
	n := s.pendingCredit
	s.pendingCredit = 0
	s.creditMu.Unlock()
	return n
}

// sendFrame enqueues one binary frame for writeLoop, respecting ctx, closing,
// and session termination. If ctx cancels after writeLoop accepted the frame,
// the connection is closed so a half-written frame can never corrupt the stream.
func (s *AttachSession) sendFrame(ctx context.Context, kind FrameKind, payload []byte) error {
	if len(payload) > s.cfg.maxFrameBytes {
		return fmt.Errorf("%w: frame payload %d exceeds limit %d", ErrMessageTooLarge, len(payload), s.cfg.maxFrameBytes)
	}
	select {
	case <-s.closing:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	req := attachWriteReq{
		kind:    kind,
		payload: append([]byte(nil), payload...),
		errCh:   make(chan error, 1),
	}

	select {
	case s.writeCh <- req:
	case <-s.closing:
		return ErrClosed
	case <-s.done:
		return ErrClosed
	case <-s.writeDone:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	}

	select {
	case err := <-req.errCh:
		return err
	case <-s.closing:
		return drainErrOr(req.errCh, ErrClosed)
	case <-s.done:
		return drainErrOr(req.errCh, ErrClosed)
	case <-s.writeDone:
		return drainErrOr(req.errCh, ErrConnectionLost)
	case <-ctx.Done():
		// Closing the connection guarantees a partial write cannot leave a
		// half-framed stream alive and unblocks writeLoop immediately.
		s.setTermErr(fmt.Errorf("%w: %w", ErrConnectionLost, ctx.Err()))
		_ = s.conn.Close()
		return ctx.Err()
	}
}

// drainErrOr returns a buffered error from ch if one is already ready, or
// fallback otherwise.
func drainErrOr(ch <-chan error, fallback error) error {
	select {
	case err := <-ch:
		return err
	default:
		return fallback
	}
}

// writeLoop serializes all outbound binary frames on s.conn. Any write failure
// closes s.conn immediately because a partial frame leaves the stream unusable.
func (s *AttachSession) writeLoop() {
	defer close(s.writeDone)

	writeOrFail := func(kind FrameKind, payload []byte) error {
		if err := writeBinaryFrame(s.conn, s.channel, kind, payload); err != nil {
			connErr := fmt.Errorf("%w: write frame kind %d", ErrConnectionLost, kind)
			s.setTermErr(connErr)
			_ = s.conn.Close()
			return connErr
		}
		return nil
	}

	for {
		select {
		case closeErrCh := <-s.closeReqCh:
			err := writeBinaryFrame(s.conn, s.channel, FrameClose, nil)
			closeErrCh <- err
			return

		case req := <-s.writeCh:
			if err := writeOrFail(req.kind, req.payload); err != nil {
				req.errCh <- err
				return
			}
			req.errCh <- nil

		case <-s.creditWake:
			if n := s.takePendingCredit(); n > 0 {
				var payload [4]byte
				binary.LittleEndian.PutUint32(payload[0:4], n)
				if err := writeOrFail(FrameCredit, payload[:]); err != nil {
					return
				}
			}

		case <-s.closing:
			return

		case <-s.done:
			return
		}
	}
}

// readLoop reads binary frames from s.reader and dispatches them to s.recvCh
// until CLOSE, EOF, protocol error, or Detach/Close.
func (s *AttachSession) readLoop() {
	defer func() {
		s.client.untrackCloser(s)
		close(s.recvCh)
		s.closeDone()
		close(s.readDone)
	}()

	for {
		ch, kind, payload, err := readBinaryFrame(s.reader, s.cfg.maxFrameBytes)
		if err != nil {
			s.mu.Lock()
			detached := s.detached
			s.mu.Unlock()
			if !detached {
				if errors.Is(err, ErrMessageTooLarge) {
					s.setTermErr(err)
				} else if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
					s.setTermErr(fmt.Errorf("%w: unexpected EOF", ErrConnectionLost))
				} else {
					s.setTermErr(fmt.Errorf("%w: %w", ErrConnectionLost, err))
				}
			}
			_ = s.conn.Close()
			return
		}
		if ch != s.channel {
			continue
		}

		switch kind {
		case FrameData:
			if !s.deliverFrame(AttachFrame{Kind: FrameData, Data: payload}) {
				return
			}

		case FrameResize:
			if len(payload) != 4 {
				s.setTermErr(fmt.Errorf("%w: invalid RESIZE frame length %d", ErrInvalidResponse, len(payload)))
				_ = s.conn.Close()
				return
			}
			cols := binary.LittleEndian.Uint16(payload[0:2])
			rows := binary.LittleEndian.Uint16(payload[2:4])
			if !s.deliverFrame(AttachFrame{Kind: FrameResize, Cols: cols, Rows: rows}) {
				return
			}

		case FrameSizeControl:
			if len(payload) != 5 {
				s.setTermErr(fmt.Errorf("%w: invalid SIZE_CONTROL frame length %d", ErrInvalidResponse, len(payload)))
				_ = s.conn.Close()
				return
			}
			cols := binary.LittleEndian.Uint16(payload[0:2])
			rows := binary.LittleEndian.Uint16(payload[2:4])
			leads := (payload[4] & 1) != 0
			if !s.deliverFrame(AttachFrame{Kind: FrameSizeControl, Cols: cols, Rows: rows, Leads: leads}) {
				return
			}

		case FrameClose:
			var reason AttachCloseReason
			trimmed := bytes.TrimSpace(payload)
			if len(trimmed) > 0 {
				_ = json.Unmarshal(trimmed, &reason)
				reason.Raw = append(json.RawMessage(nil), trimmed...)
			}
			s.mu.Lock()
			s.closeReason = reason
			s.hasCloseReason = true
			s.mu.Unlock()
			s.closeRemoteClosed()

			rCopy := reason
			_ = s.deliverFrame(AttachFrame{Kind: FrameClose, CloseReason: &rCopy})
			_ = s.conn.Close()
			return

		default:
			// Preserve unknown future frame kinds without failing the stream.
			if !s.deliverFrame(AttachFrame{Kind: kind, Data: payload}) {
				return
			}
		}
	}
}

// deliverFrame pushes frame onto recvCh unless the session is closing or detached.
func (s *AttachSession) deliverFrame(frame AttachFrame) bool {
	select {
	case <-s.done:
		return false
	default:
	}
	select {
	case s.recvCh <- frame:
		return true
	case <-s.closing:
		return false
	case <-s.done:
		return false
	}
}

// setTermErr records the first terminal error for the attach stream.
func (s *AttachSession) setTermErr(err error) {
	s.mu.Lock()
	if s.termErr == nil {
		s.termErr = err
	}
	s.mu.Unlock()
}

// terminalErr returns the recorded terminal error, if any.
func (s *AttachSession) terminalErr() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.termErr
}

// closeClosing closes the closing channel once.
func (s *AttachSession) closeClosing() {
	select {
	case <-s.closing:
	default:
		close(s.closing)
	}
}

// closeDone closes the done channel once.
func (s *AttachSession) closeDone() {
	select {
	case <-s.done:
	default:
		close(s.done)
	}
}

// closeRemoteClosed closes the remoteClosed channel once.
func (s *AttachSession) closeRemoteClosed() {
	select {
	case <-s.remoteClosed:
	default:
		close(s.remoteClosed)
	}
}

// writeBinaryFrame encodes and writes one herdr-core binary frame:
// [channel u32 LE][kind u8][len u32 LE][payload].
func writeBinaryFrame(w io.Writer, channel uint32, kind FrameKind, payload []byte) error {
	var hdr [frameHeaderBytes]byte
	binary.LittleEndian.PutUint32(hdr[0:4], channel)
	hdr[4] = byte(kind)
	// #nosec G115 -- payload length is bounded by MaxAttachFrameBytes (16 MiB).
	binary.LittleEndian.PutUint32(hdr[5:9], uint32(len(payload)))

	if err := writeFull(w, hdr[:]); err != nil {
		return err
	}
	if len(payload) > 0 {
		if err := writeFull(w, payload); err != nil {
			return err
		}
	}
	return nil
}

// readBinaryFrame reads one herdr-core binary frame from r, enforcing
// maxPayloadBytes before allocating the payload slice.
func readBinaryFrame(r io.Reader, maxPayloadBytes int) (channel uint32, kind FrameKind, payload []byte, err error) {
	var hdr [frameHeaderBytes]byte
	if _, err := io.ReadFull(r, hdr[:]); err != nil {
		return 0, 0, nil, err
	}
	channel = binary.LittleEndian.Uint32(hdr[0:4])
	kind = FrameKind(hdr[4])
	length := binary.LittleEndian.Uint32(hdr[5:9])
	// #nosec G115 -- maxPayloadBytes is positive and bounded by MaxAttachFrameBytes.
	if uint64(length) > uint64(maxPayloadBytes) {
		return 0, 0, nil, fmt.Errorf("%w: frame payload %d exceeds limit %d", ErrMessageTooLarge, length, maxPayloadBytes)
	}
	if length == 0 {
		return channel, kind, nil, nil
	}
	payload = make([]byte, length)
	if _, err := io.ReadFull(r, payload); err != nil {
		return 0, 0, nil, err
	}
	return channel, kind, payload, nil
}

// writeFull writes all bytes of p to w, handling partial writes safely.
func writeFull(w io.Writer, p []byte) error {
	for len(p) > 0 {
		n, err := w.Write(p)
		if n > 0 {
			p = p[n:]
		}
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

// matchesRPCID reports whether rawID encodes the expected numeric JSON-RPC id.
func matchesRPCID(rawID json.RawMessage, want int64) bool {
	trimmed := bytes.TrimSpace(rawID)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return false
	}
	var got int64
	if err := json.Unmarshal(trimmed, &got); err != nil {
		return false
	}
	return got == want
}

// callPlainHelloFramed sends `hello` over a newly opened plain-mode stream and
// reads the matching newline-delimited response using br so any bytes arriving
// immediately after the newline remain buffered in br for binary frame reads.
func callPlainHelloFramed(w io.Writer, br *bufio.Reader, maxBytes int, req helloRequest, c *Client) (HelloResult, error) {
	const reqID int64 = 1
	// helloRequest contains only primitive fields, so json.Marshal cannot fail.
	payload, _ := json.Marshal(struct {
		JSONRPC string       `json:"jsonrpc"`
		ID      int64        `json:"id"`
		Method  string       `json:"method"`
		Params  helloRequest `json:"params"`
	}{
		JSONRPC: "2.0",
		ID:      reqID,
		Method:  "hello",
		Params:  req,
	})
	if len(payload) > maxBytes {
		return HelloResult{}, fmt.Errorf("%w: hello request exceeds limit %d", ErrMessageTooLarge, maxBytes)
	}
	payload = append(payload, '\n')
	if writeErr := writeFull(w, payload); writeErr != nil {
		return HelloResult{}, fmt.Errorf("%w: hello", ErrConnectionLost)
	}

	for {
		line, rErr := readBoundedPlainLine(br, maxBytes)
		if rErr != nil {
			if errors.Is(rErr, ErrMessageTooLarge) {
				return HelloResult{}, rErr
			}
			return HelloResult{}, fmt.Errorf("%w: hello", ErrConnectionLost)
		}

		var env struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Result json.RawMessage   `json:"result"`
			Error  *jsonrpc.RPCError `json:"error"`
		}
		if uErr := json.Unmarshal(line, &env); uErr != nil {
			return HelloResult{}, fmt.Errorf("%w: decode hello response: %w", ErrInvalidResponse, uErr)
		}
		if env.Method != "" && len(bytes.TrimSpace(env.ID)) == 0 {
			// Skip any stray notification arriving before hello reply.
			continue
		}
		if !matchesRPCID(env.ID, reqID) {
			continue
		}
		if env.Error != nil {
			return HelloResult{}, c.translateCallError("hello", env.Error, false)
		}
		trimmed := bytes.TrimSpace(env.Result)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			return HelloResult{}, fmt.Errorf("%w: hello returned null or empty result", ErrInvalidResponse)
		}
		var out HelloResult
		if uErr := json.Unmarshal(trimmed, &out); uErr != nil {
			return HelloResult{}, fmt.Errorf("%w: decode hello result: %w", ErrInvalidResponse, uErr)
		}
		if out.Generation == 0 && out.Version == "" {
			return HelloResult{}, fmt.Errorf("%w: missing generation and version in hello result", ErrInvalidResponse)
		}
		return out, nil
	}
}

// readBoundedPlainLine reads one '\n'-terminated JSON line from br without
// exceeding maxBytes.
func readBoundedPlainLine(br *bufio.Reader, maxBytes int) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMessageBytes
	}
	var out []byte
	for {
		frag, err := br.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			if len(out)+len(frag) > maxBytes+1 {
				return nil, fmt.Errorf("%w: line exceeds limit of %d bytes", ErrMessageTooLarge, maxBytes)
			}
			out = append(out, frag...)
			continue
		}
		if err != nil {
			return nil, err
		}
		if len(frag) > 0 && frag[len(frag)-1] == '\n' {
			frag = frag[:len(frag)-1]
		}
		out = append(out, frag...)
		out = bytes.TrimSuffix(out, []byte("\r"))
		if len(out) > maxBytes {
			return nil, fmt.Errorf("%w: line exceeds limit of %d bytes", ErrMessageTooLarge, maxBytes)
		}
		if len(out) == 0 {
			continue
		}
		return out, nil
	}
}

// marshalFramedRPCRequest encodes a single JSON-RPC 2.0 request and verifies
// that it fits within maxFrameBytes before any bytes are written.
func marshalFramedRPCRequest(id int64, method string, params any, maxFrameBytes int) ([]byte, error) {
	payload, err := json.Marshal(struct {
		JSONRPC string `json:"jsonrpc"`
		ID      int64  `json:"id"`
		Method  string `json:"method"`
		Params  any    `json:"params,omitempty"`
	}{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	})
	if err != nil {
		return nil, fmt.Errorf("herdrcore: marshal %s: %w", method, err)
	}
	if len(payload) > maxFrameBytes {
		return nil, fmt.Errorf("%w: %s request size %d exceeds frame limit %d", ErrMessageTooLarge, method, len(payload), maxFrameBytes)
	}
	return payload, nil
}

// callFramedRPCValidated sends a single JSON-RPC request as a DATA frame on
// channel 0, validates the matching reply with validate, and decodes it into T.
func callFramedRPCValidated[T any](
	w io.Writer,
	br *bufio.Reader,
	maxFrameBytes int,
	id int64,
	method string,
	params any,
	c *Client,
	validate func(raw json.RawMessage, out *T) error,
) (T, error) {
	var zero T
	payload, err := marshalFramedRPCRequest(id, method, params, maxFrameBytes)
	if err != nil {
		return zero, err
	}
	return callFramedRPCPayload[T](w, br, maxFrameBytes, id, method, payload, c, validate)
}

// callFramedRPCPayload writes a pre-marshaled JSON-RPC request payload as a
// DATA frame on channel 0 and reads frames until the matching reply arrives.
func callFramedRPCPayload[T any](
	w io.Writer,
	br *bufio.Reader,
	maxFrameBytes int,
	id int64,
	method string,
	payload []byte,
	c *Client,
	validate func(raw json.RawMessage, out *T) error,
) (T, error) {
	var zero T
	if writeErr := writeBinaryFrame(w, 0, FrameData, payload); writeErr != nil {
		return zero, fmt.Errorf("%w: %s", ErrConnectionLost, method)
	}

	for {
		ch, kind, body, rErr := readBinaryFrame(br, maxFrameBytes)
		if rErr != nil {
			if errors.Is(rErr, ErrMessageTooLarge) {
				return zero, rErr
			}
			return zero, fmt.Errorf("%w: %s", ErrConnectionLost, method)
		}
		if ch != 0 || kind != FrameData {
			continue
		}
		var env struct {
			ID     json.RawMessage   `json:"id"`
			Method string            `json:"method"`
			Result json.RawMessage   `json:"result"`
			Error  *jsonrpc.RPCError `json:"error"`
		}
		if uErr := json.Unmarshal(body, &env); uErr != nil {
			return zero, fmt.Errorf("%w: decode %s response: %w", ErrInvalidResponse, method, uErr)
		}
		if env.Method != "" && len(bytes.TrimSpace(env.ID)) == 0 {
			continue
		}
		if !matchesRPCID(env.ID, id) {
			continue
		}
		if env.Error != nil {
			return zero, c.translateCallError(method, env.Error, false)
		}
		trimmed := bytes.TrimSpace(env.Result)
		if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
			return zero, fmt.Errorf("%w: %s returned null or empty result", ErrInvalidResponse, method)
		}
		var out T
		if uErr := json.Unmarshal(trimmed, &out); uErr != nil {
			return zero, fmt.Errorf("%w: decode %s result: %w", ErrInvalidResponse, method, uErr)
		}
		if validate != nil {
			if vErr := validate(trimmed, &out); vErr != nil {
				return zero, fmt.Errorf("%w: %s: %w", ErrInvalidResponse, method, vErr)
			}
		}
		return out, nil
	}
}

// dialRawStream opens a dedicated raw bidirectional byte stream according to
// c.cfg.mode, suitable for switching from plain hello to binary framed mode.
func (c *Client) dialRawStream(ctx context.Context) (io.ReadWriteCloser, error) {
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
		return nc, nil

	case modeUnixSocket:
		path := c.cfg.socketPath
		if path == "" {
			var err error
			path, err = resolveSocketPathForSession(c.cfg.session)
			if err != nil {
				return nil, err
			}
		}
		return dialRawUnix(dialCtx, path, c.cfg.verifyOwner)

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
		return startRawProcessStream(dialCtx, c.cfg.hcPath, args, c.cfg.processEnv)

	case modeCommand:
		return startRawProcessStream(dialCtx, c.cfg.commandProgram, c.cfg.commandArgs, c.cfg.processEnv)

	default:
		return nil, fmt.Errorf("%w: unknown transport mode", ErrInvalidParams)
	}
}

// rawProcessStream exposes a child process's stdin/stdout as a raw
// io.ReadWriteCloser for binary framed mode over `hc connect` or `ssh`.
type rawProcessStream struct {
	// cmd is the running child process.
	cmd *exec.Cmd
	// cancel terminates the command context on forced shutdown.
	cancel context.CancelFunc
	// stdin writes raw bytes to the child process.
	stdin *os.File
	// stdout reads raw bytes from the child process.
	stdout *os.File
	// waitDone closes when cmd.Wait returns.
	waitDone chan struct{}
	// closeOnce ensures Close runs at most once.
	closeOnce sync.Once
}

// startRawProcessStream spawns program directly (without a shell) with raw
// stdin/stdout pipes for binary framed communication.
func startRawProcessStream(ctx context.Context, program string, args, env []string) (io.ReadWriteCloser, error) {
	return startRawProcessStreamWith(ctx, program, args, env, os.Pipe)
}

// startRawProcessStreamWith spawns a raw process stream using an injectable
// pipe constructor for deterministic error-path testing.
func startRawProcessStreamWith(
	ctx context.Context,
	program string,
	args, env []string,
	pipeFn func() (*os.File, *os.File, error),
) (io.ReadWriteCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	stdinR, stdinW, err := pipeFn()
	if err != nil {
		return nil, fmt.Errorf("herdrcore: create stdin pipe: %w", err)
	}
	stdoutR, stdoutW, err := pipeFn()
	if err != nil {
		_ = stdinR.Close()
		_ = stdinW.Close()
		return nil, fmt.Errorf("herdrcore: create stdout pipe: %w", err)
	}

	procCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	// #nosec G204 -- program and args are explicitly configured by the SDK, never via a shell.
	cmd := exec.CommandContext(procCtx, program, args...)
	if env == nil {
		cmd.Env = []string{}
	} else {
		cmd.Env = append([]string(nil), env...)
	}
	cmd.Stdin = stdinR
	cmd.Stdout = stdoutW
	cmd.WaitDelay = transport.DefaultGracePeriod

	if err := cmd.Start(); err != nil {
		cancel()
		_ = stdinR.Close()
		_ = stdinW.Close()
		_ = stdoutR.Close()
		_ = stdoutW.Close()
		return nil, fmt.Errorf("herdrcore: start process %q: %w", program, err)
	}
	_ = stdinR.Close()
	_ = stdoutW.Close()

	rps := &rawProcessStream{
		cmd:      cmd,
		cancel:   cancel,
		stdin:    stdinW,
		stdout:   stdoutR,
		waitDone: make(chan struct{}),
	}
	go func() {
		defer close(rps.waitDone)
		_ = cmd.Wait()
	}()
	return rps, nil
}

// Read reads raw bytes from the child process stdout.
func (p *rawProcessStream) Read(b []byte) (int, error) {
	return p.stdout.Read(b)
}

// Write writes raw bytes to the child process stdin.
func (p *rawProcessStream) Write(b []byte) (int, error) {
	return p.stdin.Write(b)
}

// Close closes stdin, waits briefly for exit, cancels if needed, and closes stdout.
func (p *rawProcessStream) Close() error {
	p.closeOnce.Do(func() {
		_ = p.stdin.Close()
		timer := time.NewTimer(500 * time.Millisecond)
		defer timer.Stop()
		select {
		case <-p.waitDone:
		case <-timer.C:
			p.cancel()
		}
		_ = p.stdout.Close()
		<-p.waitDone
		p.cancel()
	})
	return nil
}
