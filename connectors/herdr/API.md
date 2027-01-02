# Referência Completa de API — `github.com/promovaweb/go-sdk/connectors/herdr`

> Gerado automaticamente via AST por `gosdk apidoc --write`. Não edite manualmente.

- Voltar para o guia do módulo: [README.md](./README.md)
- Resumo: 5 pacote(s), 109 tipo(s), 43 função(ões), 113 método(s), 19 constante(s), 37 variável(is)

## Pacote `herdrcore`

```go
import "github.com/promovaweb/go-sdk/connectors/herdr"
```

Package herdrcore provides a Go SDK for herdr-core (hc), the
local terminal runtime for coding agents.

The client communicates with a running herdr-core instance over JSON-RPC 2.0
using either a local Unix domain socket or stdin/stdout via `hc connect`
(including remote cores over SSH such as `ssh host hc connect`). Connecting
never starts a stopped core unless [WithAutoStart] is explicitly enabled for
local `hc connect`.

Every exported method takes a [context.Context] as its first argument, uses
typed input and response structures, distinguishes absent optional fields
from zero values, and accepts unknown fields returned by newer herdr-core
versions. State-changing operations are never retried automatically; if a
connection drops mid-write, the SDK returns [ErrUnknownOutcome].

On Windows, herdr-core uses named pipes rather than Unix sockets. Because
this SDK depends only on the Go standard library, direct socket dialing
returns [ErrUnsupportedPlatform] on Windows; use [WithHCConnect] or
[WithSSH] instead.

### Constantes

- `DefaultAttachCreditThreshold` = `32 << 10`: DefaultAttachCreditThreshold is the default number of consumed DATA bytes
- `DefaultAttachFrameBuffer` = `128`: DefaultAttachFrameBuffer is the default bounded queue size for incoming
- `DefaultEventBuffer` = `64`: DefaultEventBuffer is the default bounded queue size for live event
- `DefaultEventIdleTimeout` = `45 * time.Second`: DefaultEventIdleTimeout is the maximum silence tolerated on a live
- `DefaultMaxMessageBytes` = `16 << 20`: DefaultMaxMessageBytes is the default maximum size in bytes for a single
- `DefaultPutChunkBytes` = `512 << 10`: DefaultPutChunkBytes is the default chunk size used by
- `DefaultReconnectInitialBackoff` = `200 * time.Millisecond`: DefaultReconnectInitialBackoff is the initial wait before reconnecting a
- `DefaultReconnectMaxBackoff` = `5 * time.Second`: DefaultReconnectMaxBackoff caps exponential backoff between event
- `DefaultSession` = `"default"`: DefaultSession is the default herdr-core session name used when HC_SESSION
- `DefaultTimeout` = `30 * time.Second`: DefaultTimeout is the default per-call timeout applied when a caller's
- `MaxAttachFrameBytes` = `16 << 20`: MaxAttachFrameBytes is the protocol maximum payload size for a single
- `MaxDocumentBytes` = `1 << 20`: MaxDocumentBytes is the maximum serialized JSON size accepted by doc.set
- `MaxExecInputBytes` = `8 << 20`: MaxExecInputBytes is the maximum raw stdin payload accepted by
- `MaxExecTimeout` = `600 * time.Second`: MaxExecTimeout is the maximum execution timeout accepted by machine.exec
- `MaxFileBytes` = `8 << 20`: MaxFileBytes is the maximum raw file payload size accepted by file.write
- `MaxPutBytes` = `8 << 20`: MaxPutBytes is the maximum raw file size accepted by terminal.put and
- `MaxPutChunkBytes` = `1 << 20`: MaxPutChunkBytes is the maximum raw byte size per terminal.put_chunk
- `ProtocolGeneration` (`uint32`) = `1`: ProtocolGeneration is the herdr-core JSON-RPC protocol generation spoken
- `Version` = `"0.3.1"`: Version is the semantic version of the herdrcore module.

### Variáveis e Erros

- `ErrAlreadyAdded`: ErrAlreadyAdded reports that a machine is already registered.
- `ErrBlocked`: ErrBlocked reports that the terminal is blocked and refused input without force.
- `ErrCancelled`: ErrCancelled reports that the core cancelled the operation.
- `ErrClosed`: ErrClosed reports that the client was already closed.
- `ErrConfig`: ErrConfig reports a herdr-core configuration error.
- `ErrConflict`: ErrConflict reports a version or state conflict.
- `ErrConnectionLost`: ErrConnectionLost reports that the transport closed while a call was in flight.
- `ErrCoreNotRunning`: ErrCoreNotRunning reports that no herdr-core instance is listening on the
- `ErrEditFailed`: ErrEditFailed reports that a text edit failed to match uniquely.
- `ErrFinished`: ErrFinished reports that the terminal has already finished.
- `ErrHCMissing`: ErrHCMissing reports that hc is missing on the remote machine.
- `ErrIO`: ErrIO reports an I/O failure on the core.
- `ErrIncompatible`: ErrIncompatible reports an incompatible peer or remote core.
- `ErrInternal`: ErrInternal reports an internal herdr-core error.
- `ErrInvalidParams`: ErrInvalidParams reports invalid method parameters.
- `ErrInvalidResponse`: ErrInvalidResponse reports that the core returned a malformed, null, or
- `ErrInvalidTemplate`: ErrInvalidTemplate reports an invalid or unusable template.
- `ErrIteratorReused`: ErrIteratorReused is yielded when a single-use [EventsService.Subscribe]
- `ErrLive`: ErrLive reports that the terminal is still live (for example on terminal.rm).
- `ErrMachineUnknown`: ErrMachineUnknown reports an unknown machine name.
- `ErrMessageTooLarge`: ErrMessageTooLarge reports that a JSON-RPC message exceeded MaxMessageBytes.
- `ErrMethodNotSupported`: ErrMethodNotSupported reports that the connected core does not support the
- `ErrNameTaken`: ErrNameTaken reports that a terminal or machine name is already taken.
- `ErrNeedsFramed`: ErrNeedsFramed reports that the method requires framed connection mode.
- `ErrNeedsTarget`: ErrNeedsTarget reports that a target terminal is required.
- `ErrNeedsUpdate`: ErrNeedsUpdate reports that the target core needs an update.
- `ErrNotFound`: ErrNotFound reports that the requested resource was not found.
- `ErrNotText`: ErrNotText reports that a file is not valid text.
- `ErrSocketPathTooLong`: ErrSocketPathTooLong reports that the Unix socket path exceeds the OS limit.
- `ErrSocketPermission`: ErrSocketPermission reports insufficient permissions to access the socket
- `ErrSpawnFailed`: ErrSpawnFailed reports that spawning a program failed.
- `ErrStatusMismatch`: ErrStatusMismatch reports that the terminal status did not match the `if` condition.
- `ErrUnavailable`: ErrUnavailable reports that the core or target is temporarily unavailable.
- `ErrUnknownOutcome`: ErrUnknownOutcome reports that the connection dropped or timed out during
- `ErrUnreachable`: ErrUnreachable reports that a remote machine is unreachable.
- `ErrUnsupportedGeneration`: ErrUnsupportedGeneration reports that the core protocol generation is unsupported.
- `ErrUnsupportedPlatform`: ErrUnsupportedPlatform reports that direct Unix socket dialing is not

### Funções

```go
func ResolveSocketPath(session string) (string, error)
```

- **Parâmetros:** `session string`
- **Retornos:** `string`, `error`

ResolveSocketPath returns the default herdr-core Unix socket path for the
given session using the standard herdr-core resolution rules:

 1. If HC_SOCKET is set in the environment, its value is returned directly.
 2. Session defaults to HC_SESSION if set, otherwise "default".
 3. On Unix, uses $XDG_RUNTIME_DIR/herdr-core/<session>.sock when
    XDG_RUNTIME_DIR is an absolute path.
 4. Otherwise on Linux, uses /run/user/<uid>/herdr-core/<session>.sock if
    /run/user/<uid> exists.
 5. Otherwise falls back to $XDG_STATE_HOME/herdr-core/<session>/<session>.sock
    (or $HOME/.local/state/herdr-core/<session>/<session>.sock).

On Windows, ResolveSocketPath returns [ErrUnsupportedPlatform] because
herdr-core uses named pipes rather than Unix sockets.

### Tipos

#### `type AttachCloseReason` (struct)

```go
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
```

AttachCloseReason describes why the core closed an attach channel.

**Campos:**

- `Reason` (`TerminalReason`) — tag ``json:"reason,omitempty"``: Reason is the terminal finish or loss reason (for example "exited",
- `ExitCode` (`*int32`) — tag ``json:"exit_code,omitempty"``: ExitCode is the process exit code, when exited normally.
- `Signal` (`*int32`) — tag ``json:"signal,omitempty"``: Signal is the terminating signal number, when ended by signal.
- `Raw` (`json.RawMessage`) — tag ``json:"-"``: Raw preserves the raw JSON payload sent in the CLOSE frame.

#### `type AttachDisplayFacts` (struct)

```go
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
```

AttachDisplayFacts is the payload sent in a FACTS frame (kind 5). It carries
the viewer's display colors/cell geometry and an optional preferred grid size
without claiming size control.

**Campos:**

- `BG` (`*string`) — tag ``json:"bg,omitempty"``: BG is the default background color as "#rrggbb".
- `Cell` (`*[2]uint32`) — tag ``json:"cell,omitempty"``: Cell is the cell size in pixels as [width, height].
- `Cursor` (`*string`) — tag ``json:"cursor,omitempty"``: Cursor is the cursor color as "#rrggbb".
- `FG` (`*string`) — tag ``json:"fg,omitempty"``: FG is the default foreground color as "#rrggbb".
- `Size` (`*InitialSize`) — tag ``json:"size,omitempty"``: Size is the viewer's preferred grid size (applied while this viewer leads).

#### `type AttachFrame` (struct)

```go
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
```

AttachFrame is one ordered frame received from the core on an attach channel.

**Campos:**

- `Kind` (`FrameKind`): Kind identifies the frame type (FrameData, FrameResize, FrameSizeControl,
- `Data` (`[]byte`): Data holds raw stream bytes for FrameData (or raw payload for unknown kinds).
- `Cols` (`uint16`): Cols is the grid width for FrameResize and FrameSizeControl.
- `Rows` (`uint16`): Rows is the grid height for FrameResize and FrameSizeControl.
- `Leads` (`bool`): Leads reports whether this viewer currently leads size control (bit 0 of
- `CloseReason` (`*AttachCloseReason`): CloseReason holds the decoded close reason for FrameClose, when non-empty.

#### `type AttachOption` (named)

```go
type AttachOption func(*attachConfig) error
```

AttachOption configures local behavior of [TerminalsService.Attach].

**Construtores:**

```go
func WithAttachAutoCredit(enabled bool) AttachOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `AttachOption`

WithAttachAutoCredit enables or disables automatic CREDIT frames as DATA
bytes are consumed (default true).

```go
func WithAttachCreditThreshold(bytes uint32) AttachOption
```

- **Parâmetros:** `bytes uint32`
- **Retornos:** `AttachOption`

WithAttachCreditThreshold sets how many consumed DATA bytes accumulate
before an automatic CREDIT frame is sent (default [DefaultAttachCreditThreshold]).

```go
func WithAttachDetachTimeout(d time.Duration) AttachOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `AttachOption`

WithAttachDetachTimeout sets the maximum duration [AttachSession.Close]
waits for the core's CLOSE acknowledgment before forcing the connection closed
(default 500ms).

```go
func WithAttachFrameBuffer(size int) AttachOption
```

- **Parâmetros:** `size int`
- **Retornos:** `AttachOption`

WithAttachFrameBuffer sets the local queue capacity for incoming attach
frames (default [DefaultAttachFrameBuffer]).

```go
func WithAttachMaxFrameBytes(n int) AttachOption
```

- **Parâmetros:** `n int`
- **Retornos:** `AttachOption`

WithAttachMaxFrameBytes sets the maximum binary frame payload size accepted
or sent on an attach stream (default [MaxAttachFrameBytes], 16 MiB).

#### `type AttachParams` (struct)

```go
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
```

AttachParams configures `terminal.attach`.

**Campos:**

- `Terminal` (`string`) — tag ``json:"terminal"``: Terminal is the live terminal address, name, or "machine/t7" (required).
- `Cols` (`uint16`) — tag ``json:"cols"``: Cols is the viewer's initial width in columns (required, >= 1).
- `Rows` (`uint16`) — tag ``json:"rows"``: Rows is the viewer's initial height in rows (required, >= 1).
- `Caller` (`*string`) — tag ``json:"caller,omitempty"``: Caller identifies the calling terminal (`HC_TERMINAL_ID`), if any.
- `Display` (`*Display`) — tag ``json:"display,omitempty"``: Display reports the viewer's colors and cell geometry for display queries.
- `History` (`*uint`) — tag ``json:"history,omitempty"``: History is the number of scrollback lines to show first (main screen only).
- `Observe` (`*bool`) — tag ``json:"observe,omitempty"``: Observe opens a watch-only stream that never types or resizes.
- `ResizeNotifications` (`*bool`) — tag ``json:"resize_notifications,omitempty"``: ResizeNotifications opts an observer into core-to-viewer RESIZE frames
- `Resumed` (`*bool`) — tag ``json:"resumed,omitempty"``: Resumed joins passively after a dropped line.
- `SizeControl` (`*bool`) — tag ``json:"size_control,omitempty"``: SizeControl requests ordered SIZE_CONTROL frames when supported by the core.

#### `type AttachSession` (struct)

```go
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
```

AttachSession represents a live framed attach stream to a herdr-core terminal.

It implements [io.ReadWriteCloser] for simple byte streaming and also
exposes [AttachSession.ReadFrame] and [AttachSession.Frames] for callers
that need exact ordering of DATA, RESIZE, SIZE_CONTROL, and CLOSE frames.

Call [AttachSession.Detach] or [AttachSession.Close] to disconnect without
terminating the terminal's running program.

**Métodos:**

```go
func (s *AttachSession) AutomaticInput() bool
```

- **Retornos:** `bool`

AutomaticInput reports whether both `hello.features` and `terminal.attach`
confirmed support for AUTOMATIC_INPUT (kind 6). When false,
[AttachSession.WriteAutomaticInput] falls back to DATA (kind 0).

```go
func (s *AttachSession) Channel() uint32
```

- **Retornos:** `uint32`

Channel returns the stream channel ID assigned by herdr-core.

```go
func (s *AttachSession) Close() error
```

- **Retornos:** `error`

Close detaches cleanly without terminating the terminal process and releases
all session resources within the configured detach timeout (default 500ms).
It is safe to call concurrently and multiple times.

```go
func (s *AttachSession) CloseReason() (AttachCloseReason, bool)
```

- **Retornos:** `AttachCloseReason`, `bool`

CloseReason returns the structured close reason sent by herdr-core in its
CLOSE frame (for example exit code, signal, or loss reason), if received.

```go
func (s *AttachSession) Detach(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Detach sends an empty CLOSE frame (kind 2) to detach this viewer without
terminating the terminal's program, waits briefly for the core's CLOSE
acknowledgment (bounded by ctx), closes the dedicated connection, and waits
for the background loops to exit.

Detach always honors ctx even if the incoming frame queue is full or the
core stopped reading. Concurrent calls wait for completion bounded by their
own ctx.

```go
func (s *AttachSession) Done() <-chan struct{}
```

- **Retornos:** `<-chan struct{}`

Done returns a channel that is closed when the attach session terminates
(either because the process ended, the viewer detached, or the connection dropped).

```go
func (s *AttachSession) Focus(ctx context.Context, focused bool) error
```

- **Parâmetros:** `ctx context.Context`, `focused bool`
- **Retornos:** `error`

Focus sends a FOCUS frame (kind 4: 1 gained focus, 0 lost focus).

```go
func (s *AttachSession) Frames(ctx context.Context) iter.Seq2[AttachFrame, error]
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `iter.Seq2[AttachFrame, error]`

Frames returns a single-use [iter.Seq2] yielding every ordered [AttachFrame]
until CLOSE, context cancellation, or stream error.

```go
func (s *AttachSession) Read(p []byte) (int, error)
```

- **Parâmetros:** `p []byte`
- **Retornos:** `int`, `error`

Read reads raw terminal output bytes (DATA frames) into p, automatically
replenishing flow-control CREDIT when enabled. When the core closes the
stream (process exited or viewer detached), Read returns io.EOF and
[AttachSession.CloseReason] reports the reason. If the connection drops
unexpectedly or a frame exceeds the configured limit, Read returns that error.

```go
func (s *AttachSession) ReadFrame(ctx context.Context) (AttachFrame, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `AttachFrame`, `error`

ReadFrame reads the next ordered frame (DATA, RESIZE, SIZE_CONTROL, CLOSE,
or unknown future kind) from the attach stream, respecting ctx cancellation.
Consuming a DATA frame automatically accounts flow-control CREDIT when enabled.

```go
func (s *AttachSession) Resize(ctx context.Context, cols, rows uint16) error
```

- **Parâmetros:** `ctx context.Context`, `cols uint16`, `rows uint16`
- **Retornos:** `error`

Resize sends a RESIZE frame (kind 3: u16 LE cols, u16 LE rows) to update the
terminal grid size. Observe-only sessions reject Resize with [ErrInvalidParams].

```go
func (s *AttachSession) ResizeNotifications() bool
```

- **Retornos:** `bool`

ResizeNotifications reports whether the entire attach path confirmed
core-to-observer RESIZE frames before replacement paints.

```go
func (s *AttachSession) SendCredit(ctx context.Context, n uint32) error
```

- **Parâmetros:** `ctx context.Context`, `n uint32`
- **Retornos:** `error`

SendCredit sends a CREDIT frame (kind 1: u32 LE) informing the core that n
bytes of output have been consumed.

```go
func (s *AttachSession) SendFacts(ctx context.Context, facts AttachDisplayFacts) error
```

- **Parâmetros:** `ctx context.Context`, `facts AttachDisplayFacts`
- **Retornos:** `error`

SendFacts sends a FACTS frame (kind 5) with JSON display facts and optional
preferred grid size.

```go
func (s *AttachSession) SizeControl() bool
```

- **Retornos:** `bool`

SizeControl reports whether both `hello.features` and `terminal.attach`
confirmed ordered SIZE_CONTROL (kind 7) support.

```go
func (s *AttachSession) Terminal() Terminal
```

- **Retornos:** `Terminal`

Terminal returns the terminal snapshot returned when `terminal.attach` succeeded.

```go
func (s *AttachSession) Write(p []byte) (int, error)
```

- **Parâmetros:** `p []byte`
- **Retornos:** `int`, `error`

Write sends raw human input bytes to the terminal as DATA frames (kind 0).
Payloads larger than the configured frame limit are split into multiple
frames. Observe-only sessions reject writes with [ErrInvalidParams].
Input bytes are never logged or included in errors.

```go
func (s *AttachSession) WriteAutomaticInput(ctx context.Context, data []byte) error
```

- **Parâmetros:** `ctx context.Context`, `data []byte`
- **Retornos:** `error`

WriteAutomaticInput sends terminal-generated query reply bytes (for example
mode 2048 or XTGETTCAP responses). When both `hello.features` and
`terminal.attach` confirmed `automatic_input`, frames are sent with kind 6
([FrameAutomaticInput]); otherwise they fall back to [FrameData] as required
by the herdr-core protocol.

#### `type ChildrenMode` (named)

```go
type ChildrenMode string
```

ChildrenMode selects how `terminal.wait` waits on child terminals.

#### `type Client` (struct)

```go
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
```

Client is a concurrency-safe JSON-RPC 2.0 client for herdr-core (hc).

A single Client multiplexes concurrent RPC calls over one connection by
JSON-RPC request ID. Subscriptions ([EventsService.Subscribe]) and live
terminal streams ([TerminalsService.Attach]) open dedicated connections so
they never block ordinary RPC calls. Call [Client.Close] when finished to
release all underlying sockets or child processes.

**Campos:**

- `Server` (`*ServerService`): Server exposes core lifecycle and inspection operations (server.*).
- `Templates` (`*TemplatesService`): Templates exposes template listing operations (templates.*).
- `Terminals` (`*TerminalsService`): Terminals exposes terminal lifecycle and interaction operations (terminal.*).
- `Events` (`*EventsService`): Events exposes live event subscriptions (events.subscribe).
- `Files` (`*FilesService`): Files exposes file read, write, and exact text edit operations (file.*).
- `Documents` (`*DocumentsService`): Documents exposes opaque versioned JSON document operations (doc.*).
- `Machines` (`*MachinesService`): Machines exposes peer machine management and direct exec operations (machine.*).

**Construtores:**

```go
func NewClient(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClient constructs a [Client] with opts. It validates configuration without
opening a connection or starting herdr-core.

```go
func NewClientFromEnv(opts ...Option) (*Client, error)
```

- **Parâmetros:** `opts ...Option`
- **Retornos:** `*Client`, `error`

NewClientFromEnv constructs a [Client] configured from environment variables,
then applies any explicit opts (which override environment values).

Recognized variables:
  - HC_SOCKET: overrides the Unix socket path directly.
  - HC_SESSION: selects the herdr-core session name (default "default").
  - HERDRCORE_TIMEOUT: default per-call timeout as a Go duration (e.g. "30s").
  - HERDRCORE_HC_PATH: when set (and HC_SOCKET is unset), configures
    [WithHCConnect] with that executable path.

Socket path discovery also consults XDG_RUNTIME_DIR and XDG_STATE_HOME on
Unix when HC_SOCKET is not set.

**Métodos:**

```go
func (c *Client) Close() error
```

- **Retornos:** `error`

Close closes the underlying transport connection and all active event or
attach streams, preventing further calls. It is safe to call Close
concurrently or multiple times.

```go
func (c *Client) Connect(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Connect eagerly opens the underlying transport and, when [WithAutoHello] is
enabled (default), performs the `hello` handshake to verify protocol
generation compatibility.

```go
func (c *Client) Discover(ctx context.Context) (json.RawMessage, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `json.RawMessage`, `error`

Discover calls `rpc.discover` and returns the raw OpenRPC 1.x document
advertised by the running herdr-core instance.

```go
func (c *Client) Hello(ctx context.Context, opts *HelloOptions) (HelloResult, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *HelloOptions`
- **Retornos:** `HelloResult`, `error`

Hello sends the `hello` handshake method with the requested options. If
opts.Generation is nil, [ProtocolGeneration] is sent. It validates that the
core speaks [ProtocolGeneration] and returns [*ProtocolVersionError] if not.

Passing Framed: true on the shared plain-mode connection is rejected because
switching the shared connection to binary framing would break concurrent RPC
calls; use [TerminalsService.Attach] for framed streams.

#### `type CoreError` (struct)

```go
type CoreError struct {
	// Method is the JSON-RPC method name that produced the error.
	Method string
	// Code is the JSON-RPC 2.0 error code (for example -32000 or -32602).
	Code int
	// Kind is the stable error kind from data.kind, if present.
	Kind ErrorKind
	// Message is the human-readable error message from the core.
	Message string
	// Hint is an optional recovery hint from data.hint, if present.
	Hint string
	// Data holds the raw JSON data object returned by the core.
	Data json.RawMessage
}
```

CoreError is a structured JSON-RPC error returned by herdr-core.

Known values of Kind unwrap to their corresponding Err* sentinel via
[errors.Is]. Unknown future kinds are preserved verbatim in Kind.

**Campos:**

- `Method` (`string`): Method is the JSON-RPC method name that produced the error.
- `Code` (`int`): Code is the JSON-RPC 2.0 error code (for example -32000 or -32602).
- `Kind` (`ErrorKind`): Kind is the stable error kind from data.kind, if present.
- `Message` (`string`): Message is the human-readable error message from the core.
- `Hint` (`string`): Hint is an optional recovery hint from data.hint, if present.
- `Data` (`json.RawMessage`): Data holds the raw JSON data object returned by the core.

**Métodos:**

```go
func (e *CoreError) Error() string
```

- **Retornos:** `string`

Error returns a concise description of the core error without sensitive inputs.

```go
func (e *CoreError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns the matching sentinel error for Kind (or JSON-RPC code), or
nil if Kind is an unrecognized future kind.

#### `type CoreInfo` (struct)

```go
type CoreInfo struct {
	// ID is the permanent random core identifier, reset only when state is wiped.
	ID string `json:"id"`
	// Name is the core's display name (the hostname by default).
	Name string `json:"name"`
}
```

CoreInfo identifies a herdr-core instance permanently across restarts.

**Campos:**

- `ID` (`string`) — tag ``json:"id"``: ID is the permanent random core identifier, reset only when state is wiped.
- `Name` (`string`) — tag ``json:"name"``: Name is the core's display name (the hostname by default).

#### `type Display` (struct)

```go
type Display struct {
	// BG is the default background color as "#rrggbb".
	BG *string `json:"bg,omitempty"`
	// Cell is the cell size in pixels as [width, height].
	Cell *[2]uint32 `json:"cell,omitempty"`
	// Cursor is the cursor color as "#rrggbb".
	Cursor *string `json:"cursor,omitempty"`
	// FG is the default foreground color as "#rrggbb".
	FG *string `json:"fg,omitempty"`
}
```

Display reports a viewer's terminal colors and cell geometry to answer
program display queries before a viewer attaches.

**Campos:**

- `BG` (`*string`) — tag ``json:"bg,omitempty"``: BG is the default background color as "#rrggbb".
- `Cell` (`*[2]uint32`) — tag ``json:"cell,omitempty"``: Cell is the cell size in pixels as [width, height].
- `Cursor` (`*string`) — tag ``json:"cursor,omitempty"``: Cursor is the cursor color as "#rrggbb".
- `FG` (`*string`) — tag ``json:"fg,omitempty"``: FG is the default foreground color as "#rrggbb".

#### `type DocConflictError` (struct)

```go
type DocConflictError struct {
	// Name is the document name that conflicted.
	Name string
	// ExpectedVersion is the optimistic concurrency version passed by the caller.
	ExpectedVersion uint64
	// CoreError is the underlying structured error returned by herdr-core.
	CoreError *CoreError
}
```

DocConflictError is returned by [DocumentsService.Set] when the document's
current version on the core does not match ExpectedVersion.

**Campos:**

- `Name` (`string`): Name is the document name that conflicted.
- `ExpectedVersion` (`uint64`): ExpectedVersion is the optimistic concurrency version passed by the caller.
- `CoreError` (`*CoreError`): CoreError is the underlying structured error returned by herdr-core.

**Métodos:**

```go
func (e *DocConflictError) Error() string
```

- **Retornos:** `string`

Error returns a concise description of the version conflict without leaking
document contents.

```go
func (e *DocConflictError) Unwrap() []error
```

- **Retornos:** `[]error`

Unwrap exposes both [ErrConflict] and the underlying [*CoreError].

#### `type DocEvent` (struct)

```go
type DocEvent struct {
	// Name is the document name.
	Name string `json:"name"`
	// Version is the document's new version number.
	Version uint64 `json:"version"`
}
```

DocEvent is the typed payload for `doc` events. The event carries no value;
call doc.get to read the updated document.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the document name.
- `Version` (`uint64`) — tag ``json:"version"``: Version is the document's new version number.

#### `type DocGetOptions` (struct)

```go
type DocGetOptions struct {
	// On selects a named peer machine instead of the local core.
	On *string
}
```

DocGetOptions configures [DocumentsService.Get] (`doc.get`).

**Campos:**

- `On` (`*string`): On selects a named peer machine instead of the local core.

#### `type DocGetResult` (struct)

```go
type DocGetResult struct {
	// Value holds the raw opaque JSON document value (or JSON null when absent/deleted).
	Value json.RawMessage `json:"value"`
	// Version is the monotonically increasing version (0 when never written;
	// deletions retain their version).
	Version uint64 `json:"version"`
}
```

DocGetResult is returned by [DocumentsService.Get] (`doc.get`).

**Campos:**

- `Value` (`json.RawMessage`) — tag ``json:"value"``: Value holds the raw opaque JSON document value (or JSON null when absent/deleted).
- `Version` (`uint64`) — tag ``json:"version"``: Version is the monotonically increasing version (0 when never written;

**Métodos:**

```go
func (r DocGetResult) Decode(dst any) error
```

- **Parâmetros:** `dst any`
- **Retornos:** `error`

Decode unmarshals Value into dst. Returns [ErrNotFound] when the document
has no value (null or absent).

```go
func (r DocGetResult) Exists() bool
```

- **Retornos:** `bool`

Exists reports whether Value is present and not JSON null.

```go
func (r DocGetResult) GoString() string
```

- **Retornos:** `string`

GoString redacts Value so %#v never exposes document contents.

```go
func (r DocGetResult) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts Value so document contents never appear in slog output.

```go
func (r DocGetResult) String() string
```

- **Retornos:** `string`

String redacts Value so document contents never appear in formatted output.

#### `type DocSetOptions` (struct)

```go
type DocSetOptions struct {
	// On selects a named peer machine instead of the local core.
	On *string
}
```

DocSetOptions configures [DocumentsService.Set] (`doc.set`).

**Campos:**

- `On` (`*string`): On selects a named peer machine instead of the local core.

#### `type DocSetResult` (struct)

```go
type DocSetResult struct {
	// Version is the new document version assigned by the core.
	Version uint64 `json:"version"`
}
```

DocSetResult is returned by [DocumentsService.Set] (`doc.set`).

**Campos:**

- `Version` (`uint64`) — tag ``json:"version"``: Version is the new document version assigned by the core.

#### `type DocumentsService` (struct)

```go
type DocumentsService struct {
	// client is the owning SDK client.
	client *Client
}
```

DocumentsService exposes opaque versioned JSON document operations (`doc.*`).

**Métodos:**

```go
func (s *DocumentsService) Get(ctx context.Context, name string, opts *DocGetOptions) (DocGetResult, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `opts *DocGetOptions`
- **Retornos:** `DocGetResult`, `error`

Get reads an opaque JSON document and its version (`doc.get`).

```go
func (s *DocumentsService) Set(ctx context.Context, name string, value any, version uint64, opts *DocSetOptions) (DocSetResult, error)
```

- **Parâmetros:** `ctx context.Context`, `name string`, `value any`, `version uint64`, `opts *DocSetOptions`
- **Retornos:** `DocSetResult`, `error`

Set writes an opaque JSON document (at most [MaxDocumentBytes], 1 MiB
serialized) if its current version matches version (`doc.set`). Passing nil
for value deletes the document value while retaining its version.

On version mismatch, Set returns [*DocConflictError] (matching [ErrConflict]).
Document contents are never logged or included in errors. This call is
mutating and is never retried automatically.

#### `type ErrorKind` (named)

```go
type ErrorKind string
```

ErrorKind is the stable machine-readable error kind returned by herdr-core
in JSON-RPC error `data.kind`. It is an open string type so new error kinds
introduced by future herdr-core versions are preserved without failing to
decode.

#### `type Event` (struct)

```go
type Event struct {
	// Kind classifies the event envelope.
	Kind EventKind `json:"kind"`
	// Seq is the core sequence number for this event or snapshot.
	Seq uint64 `json:"seq"`
	// Method is the raw JSON-RPC notification method name when applicable.
	Method string `json:"method,omitempty"`
	// Type is the event type for EventKindChange (open string).
	Type EventType `json:"type,omitempty"`
	// Terminal is the terminal address (for example "t7" or "vps/t7"), absent on doc events.
	Terminal *string `json:"terminal,omitempty"`
	// Machine is the remote machine name for events originating on an added machine.
	Machine *string `json:"machine,omitempty"`
	// PossibleLoss is true on `missed` notifications, post-reconnect snapshots,
	// or whenever local overflow dropped events before this item.
	PossibleLoss bool `json:"possible_loss,omitempty"`
	// DroppedBefore reports how many events were dropped locally due to a slow
	// consumer immediately before this event.
	DroppedBefore uint64 `json:"dropped_before,omitempty"`
	// Reconnected is true when this snapshot was obtained after an automatic reconnect.
	Reconnected bool `json:"reconnected,omitempty"`

	// Snapshot holds the terminal snapshot for EventKindSnapshot and EventKindMissed.
	Snapshot *SnapshotEvent `json:"snapshot,omitempty"`
	// Created holds the terminal record for EventTypeCreated.
	Created *Terminal `json:"created,omitempty"`
	// Lost holds details for EventTypeLost.
	Lost *LostEvent `json:"lost,omitempty"`
	// Restarted holds the terminal record for EventTypeRestarted.
	Restarted *Terminal `json:"restarted,omitempty"`
	// Keep holds details for EventTypeKeep.
	Keep *KeepEvent `json:"keep,omitempty"`
	// Finished holds details for EventTypeFinished.
	Finished *FinishedEvent `json:"finished,omitempty"`
	// Removed is non-nil for EventTypeRemoved.
	Removed *RemovedEvent `json:"removed,omitempty"`
	// Status holds details for EventTypeStatus.
	Status *StatusEvent `json:"status,omitempty"`
	// Turn holds details for EventTypeTurn.
	Turn *TurnEvent `json:"turn,omitempty"`
	// Title holds details for EventTypeTitle.
	Title *TitleEvent `json:"title,omitempty"`
	// Labels holds details for EventTypeLabels.
	Labels *LabelsEvent `json:"labels,omitempty"`
	// Size holds details for EventTypeSize.
	Size *SizeEvent `json:"size,omitempty"`
	// Foreground holds the foreground process for EventTypeForeground when non-null.
	Foreground *Foreground `json:"foreground,omitempty"`
	// ForegroundCleared is true for EventTypeForeground when the core sent null.
	ForegroundCleared bool `json:"foreground_cleared,omitempty"`
	// Doc holds details for EventTypeDoc.
	Doc *DocEvent `json:"doc,omitempty"`
	// RawData preserves the raw JSON data payload for EventKindChange and EventKindUnknown.
	RawData json.RawMessage `json:"raw_data,omitempty"`
}
```

Event is one item yielded by [EventsService.Subscribe].

Inspect Kind first:
  - [EventKindSnapshot]: Snapshot is non-nil. Check Reconnected and PossibleLoss.
  - [EventKindMissed]: Snapshot is non-nil and PossibleLoss is true.
  - [EventKindHeartbeat]: Seq holds the current sequence number.
  - [EventKindChange]: Type identifies the change, the matching typed field
    is populated for known types, and RawData always preserves the raw JSON
    payload (including for unknown future event types).
  - [EventKindUnknown]: Method and RawData preserve an unrecognized
    notification method without failing the stream.

**Campos:**

- `Kind` (`EventKind`) — tag ``json:"kind"``: Kind classifies the event envelope.
- `Seq` (`uint64`) — tag ``json:"seq"``: Seq is the core sequence number for this event or snapshot.
- `Method` (`string`) — tag ``json:"method,omitempty"``: Method is the raw JSON-RPC notification method name when applicable.
- `Type` (`EventType`) — tag ``json:"type,omitempty"``: Type is the event type for EventKindChange (open string).
- `Terminal` (`*string`) — tag ``json:"terminal,omitempty"``: Terminal is the terminal address (for example "t7" or "vps/t7"), absent on doc events.
- `Machine` (`*string`) — tag ``json:"machine,omitempty"``: Machine is the remote machine name for events originating on an added machine.
- `PossibleLoss` (`bool`) — tag ``json:"possible_loss,omitempty"``: PossibleLoss is true on `missed` notifications, post-reconnect snapshots,
- `DroppedBefore` (`uint64`) — tag ``json:"dropped_before,omitempty"``: DroppedBefore reports how many events were dropped locally due to a slow
- `Reconnected` (`bool`) — tag ``json:"reconnected,omitempty"``: Reconnected is true when this snapshot was obtained after an automatic reconnect.
- `Snapshot` (`*SnapshotEvent`) — tag ``json:"snapshot,omitempty"``: Snapshot holds the terminal snapshot for EventKindSnapshot and EventKindMissed.
- `Created` (`*Terminal`) — tag ``json:"created,omitempty"``: Created holds the terminal record for EventTypeCreated.
- `Lost` (`*LostEvent`) — tag ``json:"lost,omitempty"``: Lost holds details for EventTypeLost.
- `Restarted` (`*Terminal`) — tag ``json:"restarted,omitempty"``: Restarted holds the terminal record for EventTypeRestarted.
- `Keep` (`*KeepEvent`) — tag ``json:"keep,omitempty"``: Keep holds details for EventTypeKeep.
- `Finished` (`*FinishedEvent`) — tag ``json:"finished,omitempty"``: Finished holds details for EventTypeFinished.
- `Removed` (`*RemovedEvent`) — tag ``json:"removed,omitempty"``: Removed is non-nil for EventTypeRemoved.
- `Status` (`*StatusEvent`) — tag ``json:"status,omitempty"``: Status holds details for EventTypeStatus.
- `Turn` (`*TurnEvent`) — tag ``json:"turn,omitempty"``: Turn holds details for EventTypeTurn.
- `Title` (`*TitleEvent`) — tag ``json:"title,omitempty"``: Title holds details for EventTypeTitle.
- `Labels` (`*LabelsEvent`) — tag ``json:"labels,omitempty"``: Labels holds details for EventTypeLabels.
- `Size` (`*SizeEvent`) — tag ``json:"size,omitempty"``: Size holds details for EventTypeSize.
- `Foreground` (`*Foreground`) — tag ``json:"foreground,omitempty"``: Foreground holds the foreground process for EventTypeForeground when non-null.
- `ForegroundCleared` (`bool`) — tag ``json:"foreground_cleared,omitempty"``: ForegroundCleared is true for EventTypeForeground when the core sent null.
- `Doc` (`*DocEvent`) — tag ``json:"doc,omitempty"``: Doc holds details for EventTypeDoc.
- `RawData` (`json.RawMessage`) — tag ``json:"raw_data,omitempty"``: RawData preserves the raw JSON data payload for EventKindChange and EventKindUnknown.

#### `type EventKind` (named)

```go
type EventKind string
```

EventKind identifies the envelope kind of an item yielded by
[EventsService.Subscribe]. It is an open string type.

#### `type EventType` (named)

```go
type EventType string
```

EventType identifies the `type` field inside an `event` notification. It is
an open string type so new event types added by newer herdr-core versions are
preserved verbatim without failing to decode.

#### `type EventsService` (struct)

```go
type EventsService struct {
	// client is the parent SDK client.
	client *Client
}
```

EventsService exposes live event subscriptions (`events.subscribe`).

**Métodos:**

```go
func (s *EventsService) Subscribe(ctx context.Context, params SubscribeParams, opts ...SubscribeOption) iter.Seq2[Event, error]
```

- **Parâmetros:** `ctx context.Context`, `params SubscribeParams`, `opts ...SubscribeOption`
- **Retornos:** `iter.Seq2[Event, error]`

Subscribe opens a dedicated plain-mode JSON-RPC connection to herdr-core,
executes `events.subscribe` with params, and yields the initial snapshot
followed by ordered change, heartbeat, and missed events as an [iter.Seq2].

Because Subscribe uses its own connection, it never blocks or interferes with
ordinary RPC calls on the same [Client]. Breaking out of the range loop or
canceling ctx immediately closes the dedicated connection and stops all
background goroutines before Subscribe returns.

The returned iterator is single-use; ranging over it a second time yields
[ErrIteratorReused].

#### `type ExecOptions` (struct)

```go
type ExecOptions struct {
	// Cwd sets the working directory (defaults to the core's directory, or the
	// remote machine's home when On is set).
	Cwd *string
	// Env overrides environment variables on top of the core's environment.
	// Values are never logged or included in errors.
	Env map[string]string
	// Input provides raw bytes for the program's stdin (at most [MaxExecInputBytes]).
	// When nil, stdin is closed. Values are never logged or included in errors.
	Input []byte
	// On runs the program on a named peer machine instead of the local core.
	On *string
	// Timeout bounds how long the program may run (default 60s on core, at most
	// [MaxExecTimeout]). Nil omits the field so the core uses its default.
	Timeout *time.Duration
}
```

ExecOptions configures [MachinesService.Exec] (`machine.exec`).

Commands are always executed with separate arguments (Argv) and never
assembled into a shell command line. Env and Input are redacted from logs
and formatted output.

**Campos:**

- `Cwd` (`*string`): Cwd sets the working directory (defaults to the core's directory, or the
- `Env` (`map[string]string`): Env overrides environment variables on top of the core's environment.
- `Input` (`[]byte`): Input provides raw bytes for the program's stdin (at most [MaxExecInputBytes]).
- `On` (`*string`): On runs the program on a named peer machine instead of the local core.
- `Timeout` (`*time.Duration`): Timeout bounds how long the program may run (default 60s on core, at most

**Métodos:**

```go
func (o ExecOptions) GoString() string
```

- **Retornos:** `string`

GoString redacts Env and Input so %#v never exposes secrets.

```go
func (o ExecOptions) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts Env and Input so secrets never appear in slog output.

```go
func (o ExecOptions) String() string
```

- **Retornos:** `string`

String redacts Env and Input so secrets never appear in formatted output.

#### `type ExecResult` (struct)

```go
type ExecResult struct {
	// Code is the process exit code, or nil when a signal ended it.
	Code *int32 `json:"code,omitempty"`
	// Signal is the Unix signal that ended the process, if any.
	Signal *int32 `json:"signal,omitempty"`
	// Stdout holds the raw bytes written to stdout (capped at 8 MiB by the core).
	Stdout []byte `json:"stdout"`
	// Stderr holds the raw bytes written to stderr (capped at 1 MiB by the core).
	Stderr []byte `json:"stderr"`
	// Truncated is true when stdout or stderr exceeded the core's capture cap.
	Truncated bool `json:"truncated"`
	// TimedOut is true when the program hit Timeout and was terminated.
	TimedOut bool `json:"timed_out"`
	// MS is how long the program ran, in milliseconds.
	MS uint64 `json:"ms"`
}
```

ExecResult is returned by [MachinesService.Exec] (`machine.exec`).

A nonzero exit code, terminating signal, or TimedOut=true is returned as a
normal ExecResult with a nil error, distinct from connection or RPC errors.
Stdout and Stderr are decoded from base64 into raw bytes and marshal back to
base64 identically with [json.Marshal].

**Campos:**

- `Code` (`*int32`) — tag ``json:"code,omitempty"``: Code is the process exit code, or nil when a signal ended it.
- `Signal` (`*int32`) — tag ``json:"signal,omitempty"``: Signal is the Unix signal that ended the process, if any.
- `Stdout` (`[]byte`) — tag ``json:"stdout"``: Stdout holds the raw bytes written to stdout (capped at 8 MiB by the core).
- `Stderr` (`[]byte`) — tag ``json:"stderr"``: Stderr holds the raw bytes written to stderr (capped at 1 MiB by the core).
- `Truncated` (`bool`) — tag ``json:"truncated"``: Truncated is true when stdout or stderr exceeded the core's capture cap.
- `TimedOut` (`bool`) — tag ``json:"timed_out"``: TimedOut is true when the program hit Timeout and was terminated.
- `MS` (`uint64`) — tag ``json:"ms"``: MS is how long the program ran, in milliseconds.

**Métodos:**

```go
func (r ExecResult) Duration() time.Duration
```

- **Retornos:** `time.Duration`

Duration returns the command runtime as a [time.Duration].

```go
func (r ExecResult) GoString() string
```

- **Retornos:** `string`

GoString redacts Stdout and Stderr so %#v never exposes command output.

```go
func (r ExecResult) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts Stdout and Stderr so command output never leaks into slog.

```go
func (r ExecResult) String() string
```

- **Retornos:** `string`

String redacts Stdout and Stderr so command output never leaks into logs.

#### `type FileEdit` (struct)

```go
type FileEdit struct {
	// Old is the exact text to locate and replace.
	Old string `json:"old"`
	// New is the replacement text.
	New string `json:"new"`
}
```

FileEdit describes one exact text replacement for [FilesService.Edit].
Old must appear exactly once in the file; edits must not overlap.

**Campos:**

- `Old` (`string`) — tag ``json:"old"``: Old is the exact text to locate and replace.
- `New` (`string`) — tag ``json:"new"``: New is the replacement text.

**Métodos:**

```go
func (e FileEdit) GoString() string
```

- **Retornos:** `string`

GoString redacts edit text so %#v never exposes file contents.

```go
func (e FileEdit) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts edit text so file contents never appear in slog output.

```go
func (e FileEdit) String() string
```

- **Retornos:** `string`

String redacts edit text so file contents never appear in formatted output.

#### `type FileEditOptions` (struct)

```go
type FileEditOptions struct {
	// Cwd sets the base directory for a relative path.
	Cwd *string
	// On selects a named peer machine instead of the local core.
	On *string
}
```

FileEditOptions configures [FilesService.Edit] (`file.edit`).

**Campos:**

- `Cwd` (`*string`): Cwd sets the base directory for a relative path.
- `On` (`*string`): On selects a named peer machine instead of the local core.

#### `type FileReadOptions` (struct)

```go
type FileReadOptions struct {
	// Cwd sets the base directory for a relative path (defaults to the core's
	// working directory, or the remote machine's home when On is set).
	Cwd *string
	// Offset is the 1-indexed first line to return. Nil omits the field.
	Offset *uint64
	// Limit bounds the number of lines returned (up to 8 MiB). Nil returns all.
	Limit *uint64
	// On selects a named peer machine instead of the local core.
	On *string
}
```

FileReadOptions configures [FilesService.Read] (`file.read`).

**Campos:**

- `Cwd` (`*string`): Cwd sets the base directory for a relative path (defaults to the core's
- `Offset` (`*uint64`): Offset is the 1-indexed first line to return. Nil omits the field.
- `Limit` (`*uint64`): Limit bounds the number of lines returned (up to 8 MiB). Nil returns all.
- `On` (`*string`): On selects a named peer machine instead of the local core.

#### `type FileReadResult` (struct)

```go
type FileReadResult struct {
	// Text contains the requested lines as stored in the file, preserving line endings.
	Text string `json:"text"`
	// First is the 1-indexed first line returned (when Last < First, no lines were returned).
	First uint64 `json:"first"`
	// Last is the 1-indexed last line returned.
	Last uint64 `json:"last"`
	// Lines is the total number of lines in the file.
	Lines uint64 `json:"lines"`
}
```

FileReadResult is returned by [FilesService.Read] (`file.read`).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text contains the requested lines as stored in the file, preserving line endings.
- `First` (`uint64`) — tag ``json:"first"``: First is the 1-indexed first line returned (when Last < First, no lines were returned).
- `Last` (`uint64`) — tag ``json:"last"``: Last is the 1-indexed last line returned.
- `Lines` (`uint64`) — tag ``json:"lines"``: Lines is the total number of lines in the file.

**Métodos:**

```go
func (r FileReadResult) GoString() string
```

- **Retornos:** `string`

GoString redacts file text so %#v never exposes file contents.

```go
func (r FileReadResult) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts file text so file contents never appear in slog output.

```go
func (r FileReadResult) String() string
```

- **Retornos:** `string`

String redacts file text so file contents never appear in formatted output.

#### `type FileResult` (struct)

```go
type FileResult struct {
	// Path is the resolved absolute path of the written file.
	Path string `json:"path"`
	// Bytes is the total byte length written.
	Bytes uint64 `json:"bytes"`
}
```

FileResult is returned by [FilesService.Write] (`file.write`) and
[FilesService.Edit] (`file.edit`).

**Campos:**

- `Path` (`string`) — tag ``json:"path"``: Path is the resolved absolute path of the written file.
- `Bytes` (`uint64`) — tag ``json:"bytes"``: Bytes is the total byte length written.

#### `type FileWriteOptions` (struct)

```go
type FileWriteOptions struct {
	// Cwd sets the base directory for a relative path.
	Cwd *string
	// On selects a named peer machine instead of the local core.
	On *string
}
```

FileWriteOptions configures [FilesService.Write] (`file.write`).

**Campos:**

- `Cwd` (`*string`): Cwd sets the base directory for a relative path.
- `On` (`*string`): On selects a named peer machine instead of the local core.

#### `type FilesService` (struct)

```go
type FilesService struct {
	// client is the owning SDK client.
	client *Client
}
```

FilesService exposes file read, write, and exact text edit operations
(`file.*`) on the local core or a named peer machine.

**Métodos:**

```go
func (s *FilesService) Edit(ctx context.Context, path string, edits []FileEdit, opts *FileEditOptions) (FileResult, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `edits []FileEdit`, `opts *FileEditOptions`
- **Retornos:** `FileResult`, `error`

Edit applies exact, non-overlapping text replacements to a file atomically
(`file.edit`): all edits succeed or none are written. Fails with
[ErrEditFailed] when an Old string does not match uniquely or overlaps, and
[ErrNotText] for binary files. This call is mutating and is never retried
automatically.

```go
func (s *FilesService) Read(ctx context.Context, path string, opts *FileReadOptions) (FileReadResult, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `opts *FileReadOptions`
- **Retornos:** `FileReadResult`, `error`

Read reads a text file on the local core or a peer machine (`file.read`).
Binary files are rejected by the core with [ErrNotText].

```go
func (s *FilesService) Write(ctx context.Context, path string, data []byte, opts *FileWriteOptions) (FileResult, error)
```

- **Parâmetros:** `ctx context.Context`, `path string`, `data []byte`, `opts *FileWriteOptions`
- **Retornos:** `FileResult`, `error`

Write atomically writes binary or text bytes to a file on the local core or
a peer machine, creating missing parent directories (`file.write`). Existing
files keep their mode and symlinks are followed. Data is capped at
[MaxFileBytes] (8 MiB raw) and is never logged or included in errors. This
call is mutating and is never retried automatically.

#### `type FinishedEvent` (struct)

```go
type FinishedEvent struct {
	// Reason explains why the terminal ended.
	Reason *TerminalReason `json:"reason,omitempty"`
	// ExitCode is the exit code, if the program exited normally.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the terminating signal number, if ended by signal.
	Signal *int32 `json:"signal,omitempty"`
	// FinishedMS is the finish timestamp in milliseconds since Unix epoch.
	FinishedMS *uint64 `json:"finished_ms,omitempty"`
}
```

FinishedEvent is the typed payload for `finished` events.

**Campos:**

- `Reason` (`*TerminalReason`) — tag ``json:"reason,omitempty"``: Reason explains why the terminal ended.
- `ExitCode` (`*int32`) — tag ``json:"exit_code,omitempty"``: ExitCode is the exit code, if the program exited normally.
- `Signal` (`*int32`) — tag ``json:"signal,omitempty"``: Signal is the terminating signal number, if ended by signal.
- `FinishedMS` (`*uint64`) — tag ``json:"finished_ms,omitempty"``: FinishedMS is the finish timestamp in milliseconds since Unix epoch.

#### `type FirstMessage` (struct)

```go
type FirstMessage struct {
	// Sent is true when the first message was delivered to the agent.
	Sent bool `json:"sent"`
	// Reason explains why the first message was not sent, if Sent is false.
	Reason *string `json:"reason,omitempty"`
	// Started reports whether the agent started working on the first message.
	Started *bool `json:"started,omitempty"`
	// Turn is the turn number when the first message went in.
	Turn *uint64 `json:"turn,omitempty"`
}
```

FirstMessage reports whether a template's first message was delivered.

**Campos:**

- `Sent` (`bool`) — tag ``json:"sent"``: Sent is true when the first message was delivered to the agent.
- `Reason` (`*string`) — tag ``json:"reason,omitempty"``: Reason explains why the first message was not sent, if Sent is false.
- `Started` (`*bool`) — tag ``json:"started,omitempty"``: Started reports whether the agent started working on the first message.
- `Turn` (`*uint64`) — tag ``json:"turn,omitempty"``: Turn is the turn number when the first message went in.

#### `type Foreground` (struct)

```go
type Foreground struct {
	// PID is the foreground process group leader PID.
	PID int32 `json:"pid"`
	// Name is the OS process name (for example "node", "vim", "sh").
	Name string `json:"name"`
	// Argv is the foreground process command line arguments.
	Argv []string `json:"argv"`
	// Cwd is the current working directory resolved by the OS.
	Cwd string `json:"cwd"`
}
```

Foreground describes the foreground process group running inside a live terminal.

**Campos:**

- `PID` (`int32`) — tag ``json:"pid"``: PID is the foreground process group leader PID.
- `Name` (`string`) — tag ``json:"name"``: Name is the OS process name (for example "node", "vim", "sh").
- `Argv` (`[]string`) — tag ``json:"argv"``: Argv is the foreground process command line arguments.
- `Cwd` (`string`) — tag ``json:"cwd"``: Cwd is the current working directory resolved by the OS.

#### `type FrameKind` (named)

```go
type FrameKind uint8
```

FrameKind identifies the binary frame type on a framed herdr-core connection.

#### `type GetOptions` (struct)

```go
type GetOptions struct {
	// Caller identifies the calling terminal so a parent inspecting its child
	// marks the child's news as seen.
	Caller *string
}
```

GetOptions configures [TerminalsService.Get] (`terminal.get`).

**Campos:**

- `Caller` (`*string`): Caller identifies the calling terminal so a parent inspecting its child

#### `type HelloOptions` (struct)

```go
type HelloOptions struct {
	// Generation is the protocol generation spoken by the caller. When nil,
	// [ProtocolGeneration] (1) is sent.
	Generation *uint32
	// Framed requests switching the connection to binary framed mode after the
	// reply. Plain line-delimited calls should leave this nil or false.
	Framed *bool
	// Core identifies a peer core dialing in.
	Core *CoreInfo
	// CallsYou sets the name the peer core uses for this core.
	CallsYou *string
	// Features lists optional protocol features supported by the caller.
	Features []string
}
```

HelloOptions configures a manual [Client.Hello] handshake request.

**Campos:**

- `Generation` (`*uint32`): Generation is the protocol generation spoken by the caller. When nil,
- `Framed` (`*bool`): Framed requests switching the connection to binary framed mode after the
- `Core` (`*CoreInfo`): Core identifies a peer core dialing in.
- `CallsYou` (`*string`): CallsYou sets the name the peer core uses for this core.
- `Features` (`[]string`): Features lists optional protocol features supported by the caller.

#### `type HelloResult` (struct)

```go
type HelloResult struct {
	// Generation is the protocol generation spoken by the core.
	Generation uint32 `json:"generation"`
	// Version is the herdr-core version string (for example "0.1.23").
	Version string `json:"version"`
	// Core identifies the connected core instance.
	Core CoreInfo `json:"core"`
	// Framed reports whether this connection switched to framed mode.
	Framed bool `json:"framed"`
	// Methods lists all JSON-RPC method names supported by this core.
	Methods []string `json:"methods"`
	// Features lists optional protocol features advertised by this core.
	Features []string `json:"features"`
	// KeepsRunningAfterLogout reports whether systemd lingering is enabled
	// (nil when unsupported, not applicable, or unknown).
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the account name for `loginctl enable-linger`, if applicable.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
	// LoginSession is the OS login session inherited by the core, when available.
	LoginSession *LoginSession `json:"login_session,omitempty"`
}
```

HelloResult is the response returned by the `hello` handshake method.

**Campos:**

- `Generation` (`uint32`) — tag ``json:"generation"``: Generation is the protocol generation spoken by the core.
- `Version` (`string`) — tag ``json:"version"``: Version is the herdr-core version string (for example "0.1.23").
- `Core` (`CoreInfo`) — tag ``json:"core"``: Core identifies the connected core instance.
- `Framed` (`bool`) — tag ``json:"framed"``: Framed reports whether this connection switched to framed mode.
- `Methods` (`[]string`) — tag ``json:"methods"``: Methods lists all JSON-RPC method names supported by this core.
- `Features` (`[]string`) — tag ``json:"features"``: Features lists optional protocol features advertised by this core.
- `KeepsRunningAfterLogout` (`*bool`) — tag ``json:"keeps_running_after_logout,omitempty"``: KeepsRunningAfterLogout reports whether systemd lingering is enabled
- `LogoutLingerUser` (`*string`) — tag ``json:"logout_linger_user,omitempty"``: LogoutLingerUser is the account name for `loginctl enable-linger`, if applicable.
- `LoginSession` (`*LoginSession`) — tag ``json:"login_session,omitempty"``: LoginSession is the OS login session inherited by the core, when available.

#### `type HolderInfo` (struct)

```go
type HolderInfo struct {
	// PID is the holder process ID.
	PID uint32 `json:"pid"`
	// Instance identifies this holder instance.
	Instance string `json:"instance"`
	// Current is true when this holder matches the core build and accepts new terminals.
	Current bool `json:"current"`
	// Terminals is the count of live terminals owned by this holder.
	Terminals uint64 `json:"terminals"`
}
```

HolderInfo describes one terminal holder process managed by the core.

**Campos:**

- `PID` (`uint32`) — tag ``json:"pid"``: PID is the holder process ID.
- `Instance` (`string`) — tag ``json:"instance"``: Instance identifies this holder instance.
- `Current` (`bool`) — tag ``json:"current"``: Current is true when this holder matches the core build and accepts new terminals.
- `Terminals` (`uint64`) — tag ``json:"terminals"``: Terminals is the count of live terminals owned by this holder.

#### `type IdleOrWorking` (named)

```go
type IdleOrWorking string
```

IdleOrWorking is the status precondition accepted by `terminal.send`'s `if` field.

#### `type InitialSize` (struct)

```go
type InitialSize struct {
	// Cols is the initial terminal width in columns (at least 1).
	Cols uint16 `json:"cols"`
	// Rows is the initial terminal height in rows (at least 1).
	Rows uint16 `json:"rows"`
}
```

InitialSize sets the initial grid size before a program starts.

**Campos:**

- `Cols` (`uint16`) — tag ``json:"cols"``: Cols is the initial terminal width in columns (at least 1).
- `Rows` (`uint16`) — tag ``json:"rows"``: Rows is the initial terminal height in rows (at least 1).

#### `type InterruptOptions` (struct)

```go
type InterruptOptions struct {
	// Timeout is how long to watch for an effect after pressing the stop key.
	// Nil omits the field so the core uses its default (10s).
	Timeout *time.Duration
}
```

InterruptOptions configures [TerminalsService.Interrupt] (`terminal.interrupt`).

**Campos:**

- `Timeout` (`*time.Duration`): Timeout is how long to watch for an effect after pressing the stop key.

#### `type InterruptOutcome` (named)

```go
type InterruptOutcome string
```

InterruptOutcome describes what `terminal.interrupt` observed after pressing
the stop key.

#### `type InterruptResult` (struct)

```go
type InterruptResult struct {
	// Key is the key sent ("esc" for status-reporting programs, else "ctrl+c").
	Key string `json:"key"`
	// Outcome is what was observed ("stopped", "exited", "still_working", "unknown").
	Outcome InterruptOutcome `json:"outcome"`
}
```

InterruptResult is returned by [TerminalsService.Interrupt] (`terminal.interrupt`).

**Campos:**

- `Key` (`string`) — tag ``json:"key"``: Key is the key sent ("esc" for status-reporting programs, else "ctrl+c").
- `Outcome` (`InterruptOutcome`) — tag ``json:"outcome"``: Outcome is what was observed ("stopped", "exited", "still_working", "unknown").

#### `type KeepEvent` (struct)

```go
type KeepEvent struct {
	// Keep reports the terminal's updated keep flag.
	Keep bool `json:"keep"`
}
```

KeepEvent is the typed payload for `keep` events.

**Campos:**

- `Keep` (`bool`) — tag ``json:"keep"``: Keep reports the terminal's updated keep flag.

#### `type KeysOptions` (struct)

```go
type KeysOptions struct {
	// Caller identifies the calling terminal.
	Caller *string
}
```

KeysOptions configures [TerminalsService.Keys] (`terminal.keys`).

**Campos:**

- `Caller` (`*string`): Caller identifies the calling terminal.

#### `type KeysResult` (struct)

```go
type KeysResult struct {
	// Turn is the terminal turn count when the keys were pressed.
	Turn uint64 `json:"turn"`
	// Status is the program's status word, if reported.
	Status *string `json:"status,omitempty"`
}
```

KeysResult is returned by [TerminalsService.Keys] (`terminal.keys`).

**Campos:**

- `Turn` (`uint64`) — tag ``json:"turn"``: Turn is the terminal turn count when the keys were pressed.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status is the program's status word, if reported.

#### `type KillOptions` (struct)

```go
type KillOptions struct {
	// Caller identifies the calling terminal.
	Caller *string
}
```

KillOptions configures [TerminalsService.Kill] (`terminal.kill`).

**Campos:**

- `Caller` (`*string`): Caller identifies the calling terminal.

#### `type LabelsEvent` (struct)

```go
type LabelsEvent struct {
	// Labels holds the terminal's complete current label set.
	Labels map[string]string `json:"labels"`
	// Record is populated with the full Terminal when a label change causes
	// the terminal to newly match the subscription's label filter.
	Record *Terminal `json:"record,omitempty"`
}
```

LabelsEvent is the typed payload for `labels` events.

**Campos:**

- `Labels` (`map[string]string`) — tag ``json:"labels"``: Labels holds the terminal's complete current label set.
- `Record` (`*Terminal`) — tag ``json:"record,omitempty"``: Record is populated with the full Terminal when a label change causes

#### `type ListOptions` (struct)

```go
type ListOptions struct {
	// All includes finished terminals when true.
	All *bool
	// Labels filters to terminals carrying all specified key/value pairs.
	Labels map[string]string
}
```

ListOptions configures [TerminalsService.List] (`terminal.list`).

**Campos:**

- `All` (`*bool`): All includes finished terminals when true.
- `Labels` (`map[string]string`): Labels filters to terminals carrying all specified key/value pairs.

#### `type ListResult` (struct)

```go
type ListResult struct {
	// Terminals lists matching terminals on this core and connected machines.
	Terminals []Terminal `json:"terminals"`
	// HiddenFinished is the number of finished terminals omitted because All was false.
	HiddenFinished uint64 `json:"hidden_finished"`
	// Machines lists registered peer machines and their connection status.
	Machines []MachineView `json:"machines"`
}
```

ListResult is returned by [TerminalsService.List] (`terminal.list`).

**Campos:**

- `Terminals` (`[]Terminal`) — tag ``json:"terminals"``: Terminals lists matching terminals on this core and connected machines.
- `HiddenFinished` (`uint64`) — tag ``json:"hidden_finished"``: HiddenFinished is the number of finished terminals omitted because All was false.
- `Machines` (`[]MachineView`) — tag ``json:"machines"``: Machines lists registered peer machines and their connection status.

#### `type LoginSession` (struct)

```go
type LoginSession struct {
	// ID is the OS login session identifier.
	ID uint32 `json:"id"`
	// User is the OS user identifier that owns the session.
	User uint32 `json:"user"`
	// GUI reports whether the session originated from a GUI login (nil when unknown).
	GUI *bool `json:"gui,omitempty"`
}
```

LoginSession describes the OS login session inherited by the core process.

**Campos:**

- `ID` (`uint32`) — tag ``json:"id"``: ID is the OS login session identifier.
- `User` (`uint32`) — tag ``json:"user"``: User is the OS user identifier that owns the session.
- `GUI` (`*bool`) — tag ``json:"gui,omitempty"``: GUI reports whether the session originated from a GUI login (nil when unknown).

#### `type LostEvent` (struct)

```go
type LostEvent struct {
	// Reason explains why the terminal program was lost.
	Reason *TerminalReason `json:"reason,omitempty"`
	// ExitCode is the exit code, if any.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the terminating signal number, if any.
	Signal *int32 `json:"signal,omitempty"`
	// FinishedMS is nil while the kept terminal remains live awaiting recovery.
	FinishedMS *uint64 `json:"finished_ms,omitempty"`
}
```

LostEvent is the typed payload for `lost` events on kept terminals.

**Campos:**

- `Reason` (`*TerminalReason`) — tag ``json:"reason,omitempty"``: Reason explains why the terminal program was lost.
- `ExitCode` (`*int32`) — tag ``json:"exit_code,omitempty"``: ExitCode is the exit code, if any.
- `Signal` (`*int32`) — tag ``json:"signal,omitempty"``: Signal is the terminating signal number, if any.
- `FinishedMS` (`*uint64`) — tag ``json:"finished_ms,omitempty"``: FinishedMS is nil while the kept terminal remains live awaiting recovery.

#### `type Machine` (struct)

```go
type Machine struct {
	// Name is the local alias for the peer machine (used in `machine/t7`).
	Name string `json:"name"`
	// Target is the SSH target or custom command used to reach the machine.
	Target string `json:"target"`
	// ID is the remote core's permanent random identifier.
	ID string `json:"id"`
	// Host is the remote core's hostname.
	Host string `json:"host"`
	// Version is the remote hc version when last seen.
	Version string `json:"version"`
	// Session is the remote hc session name, or nil for its default session.
	Session *string `json:"session,omitempty"`
	// Temporary marks a short-lived sandbox machine.
	Temporary bool `json:"temporary,omitempty"`
	// Via indicates Target is a custom command rather than an SSH target.
	Via bool `json:"via,omitempty"`
	// KeepsRunningAfterLogout reports the last observed systemd linger status.
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the remote account for `loginctl enable-linger`.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
}
```

Machine describes a registered peer machine returned by `machine.add` and
`machine.rename`.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the local alias for the peer machine (used in `machine/t7`).
- `Target` (`string`) — tag ``json:"target"``: Target is the SSH target or custom command used to reach the machine.
- `ID` (`string`) — tag ``json:"id"``: ID is the remote core's permanent random identifier.
- `Host` (`string`) — tag ``json:"host"``: Host is the remote core's hostname.
- `Version` (`string`) — tag ``json:"version"``: Version is the remote hc version when last seen.
- `Session` (`*string`) — tag ``json:"session,omitempty"``: Session is the remote hc session name, or nil for its default session.
- `Temporary` (`bool`) — tag ``json:"temporary,omitempty"``: Temporary marks a short-lived sandbox machine.
- `Via` (`bool`) — tag ``json:"via,omitempty"``: Via indicates Target is a custom command rather than an SSH target.
- `KeepsRunningAfterLogout` (`*bool`) — tag ``json:"keeps_running_after_logout,omitempty"``: KeepsRunningAfterLogout reports the last observed systemd linger status.
- `LogoutLingerUser` (`*string`) — tag ``json:"logout_linger_user,omitempty"``: LogoutLingerUser is the remote account for `loginctl enable-linger`.

#### `type MachineAddOptions` (struct)

```go
type MachineAddOptions struct {
	// Target is the SSH destination (`vps`, `user@10.0.0.7`, `user@10.0.0.7:2222`,
	// or a Host from ~/.ssh/config). Mutually exclusive with Via.
	Target *string
	// Name is the local alias for the machine (defaults to Target's host;
	// required when Via is set).
	Name *string
	// Session selects the remote hc session (nil for default).
	Session *string
	// Temporary marks the machine as short-lived (for example a task sandbox).
	Temporary *bool
	// Via specifies a custom transport command instead of ssh (requires Name).
	Via *string
}
```

MachineAddOptions configures [MachinesService.Add] (`machine.add`).

**Campos:**

- `Target` (`*string`): Target is the SSH destination (`vps`, `user@10.0.0.7`, `user@10.0.0.7:2222`,
- `Name` (`*string`): Name is the local alias for the machine (defaults to Target's host;
- `Session` (`*string`): Session selects the remote hc session (nil for default).
- `Temporary` (`*bool`): Temporary marks the machine as short-lived (for example a task sandbox).
- `Via` (`*string`): Via specifies a custom transport command instead of ssh (requires Name).

#### `type MachineListResult` (struct)

```go
type MachineListResult struct {
	// Machines lists all registered peer machines and their connection status.
	Machines []MachineView `json:"machines"`
}
```

MachineListResult is returned by [MachinesService.List] (`machine.list`).

**Campos:**

- `Machines` (`[]MachineView`) — tag ``json:"machines"``: Machines lists all registered peer machines and their connection status.

#### `type MachineState` (named)

```go
type MachineState string
```

MachineState describes the connection state of a peer machine.

#### `type MachineView` (struct)

```go
type MachineView struct {
	// Name is the local alias for the peer machine.
	Name string `json:"name"`
	// Target is the SSH target or custom command used to reach the machine.
	Target string `json:"target"`
	// ID is the remote core's permanent identifier.
	ID string `json:"id"`
	// Host is the remote core's hostname.
	Host string `json:"host"`
	// Version is the remote hc version when last seen.
	Version string `json:"version"`
	// State is the current connection state (connecting, connected, needs_login, unreachable).
	State MachineState `json:"state"`
	// Session is the remote hc session name (nil for default).
	Session *string `json:"session,omitempty"`
	// SinceMS is when the machine stopped being connected (ms since epoch).
	SinceMS *uint64 `json:"since_ms,omitempty"`
	// Temporary marks a short-lived sandbox machine.
	Temporary bool `json:"temporary,omitempty"`
	// Via indicates Target is a custom command rather than a plain SSH target.
	Via bool `json:"via,omitempty"`
	// Why explains the current non-connected state, if any.
	Why *string `json:"why,omitempty"`
	// KeepsRunningAfterLogout reports the last observed systemd linger state.
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the remote account for loginctl enable-linger.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
}
```

MachineView describes a registered peer machine as returned by `terminal.list`.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the local alias for the peer machine.
- `Target` (`string`) — tag ``json:"target"``: Target is the SSH target or custom command used to reach the machine.
- `ID` (`string`) — tag ``json:"id"``: ID is the remote core's permanent identifier.
- `Host` (`string`) — tag ``json:"host"``: Host is the remote core's hostname.
- `Version` (`string`) — tag ``json:"version"``: Version is the remote hc version when last seen.
- `State` (`MachineState`) — tag ``json:"state"``: State is the current connection state (connecting, connected, needs_login, unreachable).
- `Session` (`*string`) — tag ``json:"session,omitempty"``: Session is the remote hc session name (nil for default).
- `SinceMS` (`*uint64`) — tag ``json:"since_ms,omitempty"``: SinceMS is when the machine stopped being connected (ms since epoch).
- `Temporary` (`bool`) — tag ``json:"temporary,omitempty"``: Temporary marks a short-lived sandbox machine.
- `Via` (`bool`) — tag ``json:"via,omitempty"``: Via indicates Target is a custom command rather than a plain SSH target.
- `Why` (`*string`) — tag ``json:"why,omitempty"``: Why explains the current non-connected state, if any.
- `KeepsRunningAfterLogout` (`*bool`) — tag ``json:"keeps_running_after_logout,omitempty"``: KeepsRunningAfterLogout reports the last observed systemd linger state.
- `LogoutLingerUser` (`*string`) — tag ``json:"logout_linger_user,omitempty"``: LogoutLingerUser is the remote account for loginctl enable-linger.

#### `type MachinesService` (struct)

```go
type MachinesService struct {
	// client is the owning SDK client.
	client *Client
}
```

MachinesService exposes peer machine management (`machine.*`) and direct
non-terminal command execution (`machine.exec`).

**Métodos:**

```go
func (s *MachinesService) Add(ctx context.Context, opts *MachineAddOptions) (Machine, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *MachineAddOptions`
- **Retornos:** `Machine`, `error`

Add registers a peer machine by dialing it over SSH (or a custom Via command)
and verifying that hc responds there (`machine.add`). This call is mutating
and is never retried automatically.

```go
func (s *MachinesService) Connect(ctx context.Context, machine string) (MachineView, error)
```

- **Parâmetros:** `ctx context.Context`, `machine string`
- **Retornos:** `MachineView`, `error`

Connect immediately dials a registered peer machine and reports its current
connection state (`machine.connect`). This call is mutating and is never
retried automatically.

```go
func (s *MachinesService) Exec(ctx context.Context, argv []string, opts *ExecOptions) (ExecResult, error)
```

- **Parâmetros:** `ctx context.Context`, `argv []string`, `opts *ExecOptions`
- **Retornos:** `ExecResult`, `error`

Exec runs a program without a terminal on the local core or a peer machine
(`machine.exec`), passing argv as separate arguments (never via a shell).

A nonzero exit code or command timeout is returned in [ExecResult] with a
nil error, distinct from transport errors ([ErrConnectionLost],
[ErrUnknownOutcome]) or RPC errors ([ErrSpawnFailed], [ErrMachineUnknown]).
Because exec can run up to 600s, it is not cut short by [DefaultTimeout] when
ctx has no deadline. This call is mutating and is never retried automatically.

```go
func (s *MachinesService) List(ctx context.Context) (MachineListResult, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `MachineListResult`, `error`

List returns all peer machines registered with the core (`machine.list`).

```go
func (s *MachinesService) Remove(ctx context.Context, machine string) (RemoveResult, error)
```

- **Parâmetros:** `ctx context.Context`, `machine string`
- **Retornos:** `RemoveResult`, `error`

Remove forgets a registered peer machine (`machine.rm`). Programs running on
the remote machine keep running there. This call is mutating and is never
retried automatically.

```go
func (s *MachinesService) Rename(ctx context.Context, machine, newName string) (Machine, error)
```

- **Parâmetros:** `ctx context.Context`, `machine string`, `newName string`
- **Retornos:** `Machine`, `error`

Rename changes the local alias of a registered peer machine (`machine.rename`).
Addresses using the old name stop working. This call is mutating and is never
retried automatically.

#### `type Option` (named)

```go
type Option func(*config) error
```

Option configures a [Client].

**Construtores:**

```go
func WithAutoHello(enabled bool) Option
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `Option`

WithAutoHello controls whether the Client automatically sends a `hello`
handshake with [ProtocolGeneration] when opening a connection (enabled by
default).

```go
func WithAutoStart(allow bool) Option
```

- **Parâmetros:** `allow bool`
- **Retornos:** `Option`

WithAutoStart allows local [WithHCConnect] connections to start a stopped
herdr-core instance. By default (false), connecting never starts the core.

```go
func WithCommand(program string, args ...string) Option
```

- **Parâmetros:** `program string`, `args ...string`
- **Retornos:** `Option`

WithCommand configures the Client to speak JSON-RPC 2.0 over stdin/stdout
with a child process started using program and separate args (never via a
shell). This supports both test fakes and remote wrappers such as
`WithCommand("ssh", "box", "hc", "connect")`.

Note: if the command invokes `hc connect` on a local or remote host, `hc`
itself may start a stopped core there because the SDK cannot probe arbitrary
commands beforehand.

```go
func WithDialFunc(fn func(ctx context.Context) (net.Conn, error)) Option
```

- **Parâmetros:** `fn func(ctx context.Context) (net.Conn, error)`
- **Retornos:** `Option`

WithDialFunc configures the Client to open JSON-RPC connections using fn.
It is primarily used by [github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest]
for in-memory net.Pipe tests.

```go
func WithEnv(env []string) Option
```

- **Parâmetros:** `env []string`
- **Retornos:** `Option`

WithEnv sets an explicit environment slice for subprocess transports
([WithHCConnect], [WithCommand], [WithSSH]). When unset, subprocesses
receive an empty environment rather than inheriting all parent variables.

```go
func WithHCConnect(hcPath string) Option
```

- **Parâmetros:** `hcPath string`
- **Retornos:** `Option`

WithHCConnect configures the Client to speak JSON-RPC 2.0 over stdin/stdout
by spawning `hc connect` (using hcPath, or "hc" when empty).

Because `hc connect` starts a stopped core on its own, on Unix the SDK probes
the local socket first and returns [ErrCoreNotRunning] if no core is running
unless [WithAutoStart](true) is also provided. On platforms without local
Unix socket probing (such as Windows), [WithHCConnect] refuses to spawn `hc`
and returns [ErrUnsupportedPlatform] unless [WithAutoStart](true) is passed.

```go
func WithLogger(logger *slog.Logger) Option
```

- **Parâmetros:** `logger *slog.Logger`
- **Retornos:** `Option`

WithLogger configures an optional structured logger for debug events.
Terminal environment variables and sent text are never written to the logger.

```go
func WithMaxMessageBytes(n int) Option
```

- **Parâmetros:** `n int`
- **Retornos:** `Option`

WithMaxMessageBytes sets the maximum JSON-RPC message size in bytes
(default [DefaultMaxMessageBytes]).

```go
func WithSSH(target string, opts ...SSHOption) Option
```

- **Parâmetros:** `target string`, `opts ...SSHOption`
- **Retornos:** `Option`

WithSSH configures the Client to connect to a remote herdr-core by spawning
`ssh` with separate arguments (`BatchMode=yes`, `StrictHostKeyChecking=yes`,
`ForwardAgent=no`, `ClearAllForwardings=yes`, `--`, target, `hc`, `connect`).

Note: because the remote side executes `hc connect` and the SDK cannot probe
the remote socket beforehand, connecting over SSH starts the remote
herdr-core if it is stopped.

```go
func WithSession(session string) Option
```

- **Parâmetros:** `session string`
- **Retornos:** `Option`

WithSession selects the herdr-core session name (equivalent to HC_SESSION).
When used with Unix sockets, it selects `<session>.sock`; when used with
[WithHCConnect], it passes `--session <session>`.

```go
func WithSocketPath(path string) Option
```

- **Parâmetros:** `path string`
- **Retornos:** `Option`

WithSocketPath configures the Client to connect directly to a herdr-core
Unix domain socket at path. Connecting never starts a stopped core.

```go
func WithTimeout(d time.Duration) Option
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `Option`

WithTimeout sets the default per-call timeout used when a caller's context
has no deadline (default [DefaultTimeout]). Wait operations
([TerminalsService.Wait], [TerminalsService.Interrupt], and Run/Send with
Wait=true) are not cut short by this default: they honor the wait timeout
(with a grace margin) or the core's own wait timeout unless the caller's
context carries a deadline.

```go
func WithVerifySocketOwner(verify bool) Option
```

- **Parâmetros:** `verify bool`
- **Retornos:** `Option`

WithVerifySocketOwner enables or disables Unix socket ownership and parent
directory permission verification before connecting (enabled by default).

#### `type OverflowPolicy` (named)

```go
type OverflowPolicy int
```

OverflowPolicy controls how [EventsService.Subscribe] handles a slow
consumer when the local event queue is full.

#### `type ProtocolVersionError` (struct)

```go
type ProtocolVersionError struct {
	// FoundGeneration is the protocol generation reported by the core (0 if
	// the core rejected hello before returning a generation).
	FoundGeneration uint32
	// RequiredGeneration is the protocol generation required by this SDK.
	RequiredGeneration uint32
	// ServerVersion is the herdr-core version string, when known.
	ServerVersion string
	// Method is the unsupported RPC method name, when the failure is a missing
	// method rather than a generation mismatch.
	Method string
	// Message provides additional context from the core or SDK.
	Message string
}
```

ProtocolVersionError reports a protocol generation mismatch or an
unsupported RPC method against the connected herdr-core instance.

**Campos:**

- `FoundGeneration` (`uint32`): FoundGeneration is the protocol generation reported by the core (0 if
- `RequiredGeneration` (`uint32`): RequiredGeneration is the protocol generation required by this SDK.
- `ServerVersion` (`string`): ServerVersion is the herdr-core version string, when known.
- `Method` (`string`): Method is the unsupported RPC method name, when the failure is a missing
- `Message` (`string`): Message provides additional context from the core or SDK.

**Métodos:**

```go
func (e *ProtocolVersionError) Error() string
```

- **Retornos:** `string`

Error returns a human-readable summary including found and required versions.

```go
func (e *ProtocolVersionError) Unwrap() error
```

- **Retornos:** `error`

Unwrap returns [ErrMethodNotSupported] when Method is set, or
[ErrUnsupportedGeneration] otherwise.

#### `type PutBeginResult` (struct)

```go
type PutBeginResult struct {
	// Transfer is the transfer identifier accepted by the core.
	Transfer string `json:"transfer"`
}
```

PutBeginResult is the wire result of `terminal.put_begin`.

**Campos:**

- `Transfer` (`string`) — tag ``json:"transfer"``: Transfer is the transfer identifier accepted by the core.

#### `type PutPieceResult` (struct)

```go
type PutPieceResult struct {
	// Bytes is the cumulative number of raw bytes received so far.
	Bytes uint64 `json:"bytes"`
}
```

PutPieceResult is returned by [Upload.WriteChunk] (`terminal.put_chunk`).

**Campos:**

- `Bytes` (`uint64`) — tag ``json:"bytes"``: Bytes is the cumulative number of raw bytes received so far.

#### `type PutReaderOptions` (struct)

```go
type PutReaderOptions struct {
	// Size is the exact total byte length of the reader, when known ahead of
	// time. PutReader reads exactly Size bytes and never reads beyond Size, so
	// it can safely consume from live network streams that do not close on EOF.
	// When nil, PutReader reads up to [MaxPutBytes] into memory first to
	// determine the exact length required by terminal.put_begin.
	Size *uint64
	// ChunkSize overrides the raw bytes per terminal.put_chunk call (default
	// [DefaultPutChunkBytes], maximum [MaxPutChunkBytes]).
	ChunkSize int
	// TransferID optionally specifies the 16..64 hex-digit transfer identifier.
	// When empty, a random 32-hex-digit identifier is generated automatically.
	TransferID string
}
```

PutReaderOptions configures [TerminalsService.PutReader].

**Campos:**

- `Size` (`*uint64`): Size is the exact total byte length of the reader, when known ahead of
- `ChunkSize` (`int`): ChunkSize overrides the raw bytes per terminal.put_chunk call (default
- `TransferID` (`string`): TransferID optionally specifies the 16..64 hex-digit transfer identifier.

#### `type PutResult` (struct)

```go
type PutResult struct {
	// Path is where the file landed as seen by the terminal's machine.
	Path string `json:"path"`
	// Bytes is the total number of raw bytes written.
	Bytes uint64 `json:"bytes"`
}
```

PutResult is returned by [TerminalsService.Put], [Upload.Finish], and
[TerminalsService.PutReader].

**Campos:**

- `Path` (`string`) — tag ``json:"path"``: Path is where the file landed as seen by the terminal's machine.
- `Bytes` (`uint64`) — tag ``json:"bytes"``: Bytes is the total number of raw bytes written.

#### `type ReadHow` (named)

```go
type ReadHow string
```

ReadHow describes how `terminal.read` collected the returned text.

#### `type ReadOptions` (struct)

```go
type ReadOptions struct {
	// Lines is the number of scrollback history lines above the screen to
	// include. Nil omits the field; 0 explicitly requests screen-only output.
	Lines *uint64
	// Caller identifies the calling terminal.
	Caller *string
}
```

ReadOptions configures [TerminalsService.Read] (`terminal.read`).

**Campos:**

- `Lines` (`*uint64`): Lines is the number of scrollback history lines above the screen to
- `Caller` (`*string`): Caller identifies the calling terminal.

#### `type ReadResult` (struct)

```go
type ReadResult struct {
	// Text is the terminal screen and requested history text.
	Text string `json:"text"`
	// Complete is false when part of the requested history could not be read.
	Complete bool `json:"complete"`
	// How describes how the text was captured ("screen", "history", or "stitched").
	How ReadHow `json:"how"`
	// Why explains why only the screen was read ("working", "blocked", "error"),
	// or nil when Complete is true.
	Why *string `json:"why,omitempty"`
}
```

ReadResult is returned by [TerminalsService.Read] (`terminal.read`).

**Campos:**

- `Text` (`string`) — tag ``json:"text"``: Text is the terminal screen and requested history text.
- `Complete` (`bool`) — tag ``json:"complete"``: Complete is false when part of the requested history could not be read.
- `How` (`ReadHow`) — tag ``json:"how"``: How describes how the text was captured ("screen", "history", or "stitched").
- `Why` (`*string`) — tag ``json:"why,omitempty"``: Why explains why only the screen was read ("working", "blocked", "error"),

#### `type RemoveOptions` (struct)

```go
type RemoveOptions struct {
	// Caller identifies the calling terminal.
	Caller *string
}
```

RemoveOptions configures [TerminalsService.Remove] (`terminal.rm`).

**Campos:**

- `Caller` (`*string`): Caller identifies the calling terminal.

#### `type RemoveResult` (struct)

```go
type RemoveResult struct {
	// Removed is the address of the removed terminal.
	Removed string `json:"removed"`
}
```

RemoveResult is returned by [TerminalsService.Remove] (`terminal.rm`).

**Campos:**

- `Removed` (`string`) — tag ``json:"removed"``: Removed is the address of the removed terminal.

#### `type RemovedEvent` (struct)

```go
type RemovedEvent struct{}
```

RemovedEvent is the typed payload for `removed` events.

#### `type RestartOptions` (struct)

```go
type RestartOptions struct {
	// Environment optionally replaces the environment for the next core process
	// (must include PATH when set). Values are never logged or included in errors.
	Environment map[string]string
}
```

RestartOptions configures [ServerService.Restart] (`server.restart`).

**Campos:**

- `Environment` (`map[string]string`): Environment optionally replaces the environment for the next core process

**Métodos:**

```go
func (o RestartOptions) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts Environment values so secrets never appear in slog output.

```go
func (o RestartOptions) String() string
```

- **Retornos:** `string`

String redacts Environment values so secrets never appear in formatted output.

#### `type RunOptions` (struct)

```go
type RunOptions struct {
	// Argv is the program and arguments, or a template name and its task.
	// When both Argv and Line are empty, the core starts the machine's shell.
	Argv []string
	// Line is a shell command line executed via the machine's shell (`sh -c`
	// on Unix, `%COMSPEC% /d /s /c` on Windows) instead of Argv.
	Line *string
	// Cwd sets the initial working directory.
	Cwd *string
	// Env overrides environment variables on top of the core's environment.
	// Values are never logged or included in errors.
	Env map[string]string
	// Name sets a unique terminal name (1-32 chars of a-z, 0-9, -, _, .).
	Name *string
	// Labels attaches free-form key/value labels to the new terminal.
	Labels map[string]string
	// Parent explicitly sets the parent terminal address.
	Parent *string
	// Caller identifies the calling terminal (equivalent to HC_TERMINAL_ID).
	Caller *string
	// On runs the terminal on a named peer machine (`machine/t7`).
	On *string
	// Display reports initial viewer colors and cell size.
	Display *Display
	// Size sets the initial terminal columns and rows before start.
	Size *InitialSize
	// Keep enables in-place recovery if the terminal is lost unexpectedly.
	Keep *bool
	// NoNotify suppresses automatic notes typed into the parent terminal when
	// this terminal changes state or finishes.
	NoNotify *bool
	// NoParent detaches the terminal from any parent even when started from one.
	NoParent *bool
	// OutliveParent keeps the terminal running after its parent program ends.
	// By default, child terminals end with their parent.
	OutliveParent *bool
	// DieWithParent is accepted for protocol compatibility but ignored by
	// herdr-core 0.1.23+: children already end with their parent by default
	// unless OutliveParent is true.
	DieWithParent *bool
	// RemoveOnExit removes the terminal automatically right after it exits.
	RemoveOnExit *bool
	// Wait waits until the program is not working (like terminal.wait) and
	// populates Output and Wait in [RunResult].
	Wait *bool
	// Timeout bounds Wait before checking in. Nil omits the field so the core
	// uses its configured default (180s).
	Timeout *time.Duration
}
```

RunOptions configures [TerminalsService.Run] (`terminal.run`).

Env values are treated as sensitive and are redacted from slog output and
formatted strings.

**Campos:**

- `Argv` (`[]string`): Argv is the program and arguments, or a template name and its task.
- `Line` (`*string`): Line is a shell command line executed via the machine's shell (`sh -c`
- `Cwd` (`*string`): Cwd sets the initial working directory.
- `Env` (`map[string]string`): Env overrides environment variables on top of the core's environment.
- `Name` (`*string`): Name sets a unique terminal name (1-32 chars of a-z, 0-9, -, _, .).
- `Labels` (`map[string]string`): Labels attaches free-form key/value labels to the new terminal.
- `Parent` (`*string`): Parent explicitly sets the parent terminal address.
- `Caller` (`*string`): Caller identifies the calling terminal (equivalent to HC_TERMINAL_ID).
- `On` (`*string`): On runs the terminal on a named peer machine (`machine/t7`).
- `Display` (`*Display`): Display reports initial viewer colors and cell size.
- `Size` (`*InitialSize`): Size sets the initial terminal columns and rows before start.
- `Keep` (`*bool`): Keep enables in-place recovery if the terminal is lost unexpectedly.
- `NoNotify` (`*bool`): NoNotify suppresses automatic notes typed into the parent terminal when
- `NoParent` (`*bool`): NoParent detaches the terminal from any parent even when started from one.
- `OutliveParent` (`*bool`): OutliveParent keeps the terminal running after its parent program ends.
- `DieWithParent` (`*bool`): DieWithParent is accepted for protocol compatibility but ignored by
- `RemoveOnExit` (`*bool`): RemoveOnExit removes the terminal automatically right after it exits.
- `Wait` (`*bool`): Wait waits until the program is not working (like terminal.wait) and
- `Timeout` (`*time.Duration`): Timeout bounds Wait before checking in. Nil omits the field so the core

**Métodos:**

```go
func (o RunOptions) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue redacts Env values so secrets never appear in slog output.

```go
func (o RunOptions) String() string
```

- **Retornos:** `string`

String redacts Env values so secrets never appear in formatted output.

#### `type RunResult` (struct)

```go
type RunResult struct {
	// Terminal embeds all standard terminal facts.
	Terminal
	// Output contains the terminal text when RunOptions.Wait was true.
	Output *string `json:"output,omitempty"`
	// Wait describes how the wait ended when RunOptions.Wait was true.
	Wait *WaitResult `json:"wait,omitempty"`
}
```

RunResult is returned by [TerminalsService.Run] (`terminal.run`).

**Campos:**

- `Terminal` (`Terminal`): Terminal embeds all standard terminal facts.
- `Output` (`*string`) — tag ``json:"output,omitempty"``: Output contains the terminal text when RunOptions.Wait was true.
- `Wait` (`*WaitResult`) — tag ``json:"wait,omitempty"``: Wait describes how the wait ended when RunOptions.Wait was true.

#### `type SSHOption` (named)

```go
type SSHOption func(*sshConfig) error
```

SSHOption configures [WithSSH].

**Construtores:**

```go
func WithSSHBinary(path string) SSHOption
```

- **Parâmetros:** `path string`
- **Retornos:** `SSHOption`

WithSSHBinary sets the local ssh executable path used by [WithSSH].

```go
func WithSSHConnectTimeout(d time.Duration) SSHOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `SSHOption`

WithSSHConnectTimeout sets the SSH ConnectTimeout in seconds.

```go
func WithSSHIdentityFile(path string) SSHOption
```

- **Parâmetros:** `path string`
- **Retornos:** `SSHOption`

WithSSHIdentityFile sets the private key file passed to ssh via -i.
Paths containing whitespace, NUL, or '%' are rejected to prevent ssh option
token expansion.

```go
func WithSSHKnownHostsFile(path string) SSHOption
```

- **Parâmetros:** `path string`
- **Retornos:** `SSHOption`

WithSSHKnownHostsFile sets the UserKnownHostsFile option for ssh.
Paths containing whitespace, NUL, or '%' are rejected.

```go
func WithSSHPort(port int) SSHOption
```

- **Parâmetros:** `port int`
- **Retornos:** `SSHOption`

WithSSHPort sets the TCP port passed to ssh via -p.

```go
func WithSSHRemoteHC(name string) SSHOption
```

- **Parâmetros:** `name string`
- **Retornos:** `SSHOption`

WithSSHRemoteHC sets the remote hc executable name invoked over SSH.

```go
func WithSSHSession(session string) SSHOption
```

- **Parâmetros:** `session string`
- **Retornos:** `SSHOption`

WithSSHSession selects the remote herdr-core session passed to
`hc connect --session <session>`.

#### `type ScreenQuality` (named)

```go
type ScreenQuality string
```

ScreenQuality describes whether saved terminal history is exact or inexact.

#### `type Secret` (struct)

```go
type Secret struct {
	// value points to the raw credential. fmt cannot call methods on values held
	// in unexported fields, so it prints them by reflection; behind a pointer it
	// prints an address instead of the credential.
	value *string
}
```

Secret wraps a sensitive credential string so that formatting, logging, and
text or JSON marshaling always emit a redacted placeholder instead of the
underlying value. The zero value is an empty secret. Two secrets with the same
content are not equal under ==; compare revealed values in constant time.

**Construtores:**

```go
func NewSecret(value string) Secret
```

- **Parâmetros:** `value string`
- **Retornos:** `Secret`

NewSecret returns a [Secret] containing value.

**Métodos:**

```go
func (s Secret) Format(state fmt.State, verb rune)
```

- **Parâmetros:** `state fmt.State`, `verb rune`

Format implements [fmt.Formatter] so every formatting verb, including %v,
%+v, %#v, %s, %q, and %x, emits a redacted value rather than the raw secret.

```go
func (s Secret) GoString() string
```

- **Retornos:** `string`

GoString implements [fmt.GoStringer] and always returns a redacted
representation.

```go
func (s Secret) IsZero() bool
```

- **Retornos:** `bool`

IsZero reports whether the secret holds an empty value.

```go
func (s Secret) LogValue() slog.Value
```

- **Retornos:** `slog.Value`

LogValue implements [slog.LogValuer] and always returns a redacted string
attribute.

```go
func (s Secret) MarshalJSON() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalJSON implements [json.Marshaler] and always encodes the redacted
placeholder as a JSON string.

```go
func (s Secret) MarshalText() ([]byte, error)
```

- **Retornos:** `[]byte`, `error`

MarshalText implements [encoding.TextMarshaler] and always emits the redacted
placeholder.

```go
func (s Secret) Reveal() string
```

- **Retornos:** `string`

Reveal returns the raw underlying credential string. Callers must avoid
logging or persisting the returned value.

```go
func (s Secret) String() string
```

- **Retornos:** `string`

String implements [fmt.Stringer] and always returns a redacted placeholder.

#### `type SendOptions` (struct)

```go
type SendOptions struct {
	// Caller identifies the sending terminal so a subsequent wait from the same
	// caller tracks the turn started by this send.
	Caller *string
	// Force delivers the text even if the program's status is "blocked" (for
	// example to answer a prompt). By default blocked terminals refuse sends
	// with [ErrBlocked].
	Force *bool
	// If requires the terminal's current status to be exactly "idle" or
	// "working", failing with [ErrStatusMismatch] otherwise.
	If *IdleOrWorking
	// Wait waits for the turn started by this send and populates WaitResult.
	Wait *bool
	// Timeout bounds Wait before checking in. Nil omits the field so the core
	// uses its configured default (180s).
	Timeout *time.Duration
}
```

SendOptions configures [TerminalsService.Send] (`terminal.send`).

**Campos:**

- `Caller` (`*string`): Caller identifies the sending terminal so a subsequent wait from the same
- `Force` (`*bool`): Force delivers the text even if the program's status is "blocked" (for
- `If` (`*IdleOrWorking`): If requires the terminal's current status to be exactly "idle" or
- `Wait` (`*bool`): Wait waits for the turn started by this send and populates WaitResult.
- `Timeout` (`*time.Duration`): Timeout bounds Wait before checking in. Nil omits the field so the core

#### `type SendResult` (struct)

```go
type SendResult struct {
	// Turn is the turn number when the text went in.
	Turn uint64 `json:"turn"`
	// Status is the program's status word when the text went in, if known.
	Status *string `json:"status,omitempty"`
	// Started reports whether the program transitioned to "working" shortly
	// after delivery (nil when the program does not report status).
	Started *bool `json:"started,omitempty"`
	// Wait describes how the turn ended when SendOptions.Wait was true.
	Wait *WaitResult `json:"wait,omitempty"`
}
```

SendResult is returned by [TerminalsService.Send] (`terminal.send`).

**Campos:**

- `Turn` (`uint64`) — tag ``json:"turn"``: Turn is the turn number when the text went in.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status is the program's status word when the text went in, if known.
- `Started` (`*bool`) — tag ``json:"started,omitempty"``: Started reports whether the program transitioned to "working" shortly
- `Wait` (`*WaitResult`) — tag ``json:"wait,omitempty"``: Wait describes how the turn ended when SendOptions.Wait was true.

#### `type ServerService` (struct)

```go
type ServerService struct {
	// client is the owning SDK client.
	client *Client
}
```

ServerService exposes core lifecycle and status operations (`server.*`).

**Métodos:**

```go
func (s *ServerService) Restart(ctx context.Context, opts *RestartOptions) (StopResult, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *RestartOptions`
- **Retornos:** `StopResult`, `error`

Restart performs a planned restart of the core while keeping running programs
alive for adoption by the next core (`server.restart`). This call is mutating
and is never retried automatically.

```go
func (s *ServerService) Status(ctx context.Context) (ServerStatus, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `ServerStatus`, `error`

Status returns the running core's identity, version, PID, uptime, holders,
and terminal counts (`server.status`).

```go
func (s *ServerService) Stop(ctx context.Context) (StopResult, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `StopResult`, `error`

Stop stops the core and its programs (`server.stop`). Kept terminals remain
pending and recover when the core next starts. This call is mutating and is
never retried automatically.

#### `type ServerStatus` (struct)

```go
type ServerStatus struct {
	// Core identifies the running herdr-core instance.
	Core CoreInfo `json:"core"`
	// Version is the herdr-core version string.
	Version string `json:"version"`
	// PID is the core process ID.
	PID uint32 `json:"pid"`
	// UptimeMS is how long the core has been running, in milliseconds.
	UptimeMS uint64 `json:"uptime_ms"`
	// Holder is the active holder receiving new terminals, or nil if none.
	Holder *HolderInfo `json:"holder,omitempty"`
	// Holders lists all active and draining holders.
	Holders []HolderInfo `json:"holders"`
	// Live is the number of live terminals.
	Live uint64 `json:"live"`
	// Finished is the number of finished terminals still retained.
	Finished uint64 `json:"finished"`
	// InstalledBy names the package manager that installed hc (nil for plain installs).
	InstalledBy *string `json:"installed_by,omitempty"`
	// KeepsRunningAfterLogout reports whether systemd lingering is enabled.
	KeepsRunningAfterLogout *bool `json:"keeps_running_after_logout,omitempty"`
	// LogoutLingerUser is the account for `loginctl enable-linger`, when applicable.
	LogoutLingerUser *string `json:"logout_linger_user,omitempty"`
}
```

ServerStatus is returned by [ServerService.Status] (`server.status`).

**Campos:**

- `Core` (`CoreInfo`) — tag ``json:"core"``: Core identifies the running herdr-core instance.
- `Version` (`string`) — tag ``json:"version"``: Version is the herdr-core version string.
- `PID` (`uint32`) — tag ``json:"pid"``: PID is the core process ID.
- `UptimeMS` (`uint64`) — tag ``json:"uptime_ms"``: UptimeMS is how long the core has been running, in milliseconds.
- `Holder` (`*HolderInfo`) — tag ``json:"holder,omitempty"``: Holder is the active holder receiving new terminals, or nil if none.
- `Holders` (`[]HolderInfo`) — tag ``json:"holders"``: Holders lists all active and draining holders.
- `Live` (`uint64`) — tag ``json:"live"``: Live is the number of live terminals.
- `Finished` (`uint64`) — tag ``json:"finished"``: Finished is the number of finished terminals still retained.
- `InstalledBy` (`*string`) — tag ``json:"installed_by,omitempty"``: InstalledBy names the package manager that installed hc (nil for plain installs).
- `KeepsRunningAfterLogout` (`*bool`) — tag ``json:"keeps_running_after_logout,omitempty"``: KeepsRunningAfterLogout reports whether systemd lingering is enabled.
- `LogoutLingerUser` (`*string`) — tag ``json:"logout_linger_user,omitempty"``: LogoutLingerUser is the account for `loginctl enable-linger`, when applicable.

**Métodos:**

```go
func (s ServerStatus) Uptime() time.Duration
```

- **Retornos:** `time.Duration`

Uptime returns the core uptime as a [time.Duration].

#### `type SizeEvent` (struct)

```go
type SizeEvent struct {
	// Cols is the updated terminal width in columns.
	Cols uint16 `json:"cols"`
	// Rows is the updated terminal height in rows.
	Rows uint16 `json:"rows"`
}
```

SizeEvent is the typed payload for `size` events.

**Campos:**

- `Cols` (`uint16`) — tag ``json:"cols"``: Cols is the updated terminal width in columns.
- `Rows` (`uint16`) — tag ``json:"rows"``: Rows is the updated terminal height in rows.

#### `type SnapshotEvent` (struct)

```go
type SnapshotEvent struct {
	// Seq is the core sequence number at which this snapshot was taken.
	Seq uint64 `json:"seq"`
	// Terminals holds the matching terminals at Seq (empty for doc-only subscriptions).
	Terminals []Terminal `json:"terminals"`
	// Reconnected reports whether this snapshot came from an automatic reconnect.
	Reconnected bool `json:"reconnected,omitempty"`
}
```

SnapshotEvent holds the terminal list returned by the initial
`events.subscribe` response, a `missed` notification, or a reconnect.

**Campos:**

- `Seq` (`uint64`) — tag ``json:"seq"``: Seq is the core sequence number at which this snapshot was taken.
- `Terminals` (`[]Terminal`) — tag ``json:"terminals"``: Terminals holds the matching terminals at Seq (empty for doc-only subscriptions).
- `Reconnected` (`bool`) — tag ``json:"reconnected,omitempty"``: Reconnected reports whether this snapshot came from an automatic reconnect.

#### `type Status` (struct)

```go
type Status struct {
	// State is the program's own status word (idle, working, done, blocked, error, etc.).
	State StatusState `json:"state"`
	// App is the reporting application name, when provided.
	App string `json:"app,omitempty"`
	// Kind classifies blocked states (permission, question, auth), when provided.
	Kind *StatusKind `json:"kind,omitempty"`
	// Msg is a short status message, when provided.
	Msg string `json:"msg,omitempty"`
	// Progress is a 0..100 progress percentage, when provided.
	Progress *uint8 `json:"progress,omitempty"`
	// Title is a status record title, when provided.
	Title string `json:"title,omitempty"`
}
```

Status is a single OSC 7501 status record reported by a terminal program.

**Campos:**

- `State` (`StatusState`) — tag ``json:"state"``: State is the program's own status word (idle, working, done, blocked, error, etc.).
- `App` (`string`) — tag ``json:"app,omitempty"``: App is the reporting application name, when provided.
- `Kind` (`*StatusKind`) — tag ``json:"kind,omitempty"``: Kind classifies blocked states (permission, question, auth), when provided.
- `Msg` (`string`) — tag ``json:"msg,omitempty"``: Msg is a short status message, when provided.
- `Progress` (`*uint8`) — tag ``json:"progress,omitempty"``: Progress is a 0..100 progress percentage, when provided.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is a status record title, when provided.

#### `type StatusEvent` (struct)

```go
type StatusEvent struct {
	// Status is the root OSC 7501 status record (nil when cleared).
	Status *Status `json:"status,omitempty"`
	// Records maps additional OSC 7501 record IDs to their latest status.
	Records map[string]Status `json:"records,omitempty"`
	// Reported indicates whether the program ever reported a 7501 status.
	Reported *bool `json:"reported,omitempty"`
	// StatusMS is when the effective state last changed (epoch ms, or nil).
	StatusMS *uint64 `json:"status_ms,omitempty"`
}
```

StatusEvent is the typed payload for `status` events.

**Campos:**

- `Status` (`*Status`) — tag ``json:"status,omitempty"``: Status is the root OSC 7501 status record (nil when cleared).
- `Records` (`map[string]Status`) — tag ``json:"records,omitempty"``: Records maps additional OSC 7501 record IDs to their latest status.
- `Reported` (`*bool`) — tag ``json:"reported,omitempty"``: Reported indicates whether the program ever reported a 7501 status.
- `StatusMS` (`*uint64`) — tag ``json:"status_ms,omitempty"``: StatusMS is when the effective state last changed (epoch ms, or nil).

#### `type StatusKind` (named)

```go
type StatusKind string
```

StatusKind classifies a blocked OSC 7501 status record.

#### `type StatusState` (named)

```go
type StatusState string
```

StatusState is the OSC 7501 status word reported by a program.

#### `type StopResult` (struct)

```go
type StopResult struct {
	// Stopped reports whether the core accepted the stop or restart request.
	Stopped bool `json:"stopped"`
}
```

StopResult is returned by [ServerService.Stop] and [ServerService.Restart].

**Campos:**

- `Stopped` (`bool`) — tag ``json:"stopped"``: Stopped reports whether the core accepted the stop or restart request.

#### `type SubscribeOption` (named)

```go
type SubscribeOption func(*subscribeConfig) error
```

SubscribeOption configures local behavior of [EventsService.Subscribe].

**Construtores:**

```go
func WithEventBuffer(size int) SubscribeOption
```

- **Parâmetros:** `size int`
- **Retornos:** `SubscribeOption`

WithEventBuffer sets the local queue capacity between the socket reader and
the iterator consumer (default [DefaultEventBuffer]).

```go
func WithEventIdleTimeout(d time.Duration) SubscribeOption
```

- **Parâmetros:** `d time.Duration`
- **Retornos:** `SubscribeOption`

WithEventIdleTimeout sets the maximum duration without any incoming message
(including heartbeats, which herdr-core sends every 15 s) before treating
the subscription connection as lost (default [DefaultEventIdleTimeout], 45 s).
Passing 0 disables the idle timeout. When [WithReconnect](true) is enabled,
an idle timeout triggers a reconnect.

```go
func WithOnEventDropped(fn func(Event)) SubscribeOption
```

- **Parâmetros:** `fn func(Event)`
- **Retornos:** `SubscribeOption`

WithOnEventDropped registers an optional callback invoked when local
overflow drops an event under [OverflowDropOldest] or [OverflowDropNewest].

```go
func WithReconnect(enabled bool) SubscribeOption
```

- **Parâmetros:** `enabled bool`
- **Retornos:** `SubscribeOption`

WithReconnect enables or disables automatic reconnection when a live event
subscription drops mid-stream (default false). Reconnection applies only to
this read-only subscription and never retries state-changing calls. After
reconnecting, a fresh [EventKindSnapshot] is yielded with Reconnected and
PossibleLoss set to true so consumers know intermediate events may have been
missed and sequence numbers may have reset.

```go
func WithReconnectBackoff(initial, maxDelay time.Duration) SubscribeOption
```

- **Parâmetros:** `initial time.Duration`, `maxDelay time.Duration`
- **Retornos:** `SubscribeOption`

WithReconnectBackoff configures the initial and maximum backoff delays used
when [WithReconnect](true) is enabled.

```go
func WithSlowConsumerPolicy(policy OverflowPolicy) SubscribeOption
```

- **Parâmetros:** `policy OverflowPolicy`
- **Retornos:** `SubscribeOption`

WithSlowConsumerPolicy selects how the subscription reacts when the local
event buffer fills up (default [OverflowBlock]).

#### `type SubscribeParams` (struct)

```go
type SubscribeParams struct {
	// Terminal restricts events to this terminal address or name.
	Terminal *string `json:"terminal,omitempty"`
	// ChildrenOf restricts events to children of this terminal.
	ChildrenOf *string `json:"children_of,omitempty"`
	// Labels restricts events to terminals carrying all of these labels.
	Labels map[string]string `json:"labels,omitempty"`
	// Docs subscribes to document change events by name or "prefix*".
	Docs []string `json:"docs,omitempty"`
}
```

SubscribeParams configures the server-side filter for `events.subscribe`.
Nil or empty fields are omitted from the wire request.

**Campos:**

- `Terminal` (`*string`) — tag ``json:"terminal,omitempty"``: Terminal restricts events to this terminal address or name.
- `ChildrenOf` (`*string`) — tag ``json:"children_of,omitempty"``: ChildrenOf restricts events to children of this terminal.
- `Labels` (`map[string]string`) — tag ``json:"labels,omitempty"``: Labels restricts events to terminals carrying all of these labels.
- `Docs` (`[]string`) — tag ``json:"docs,omitempty"``: Docs subscribes to document change events by name or "prefix*".

#### `type TemplateInfo` (struct)

```go
type TemplateInfo struct {
	// Name is the template identifier passed as argv[0] in terminal.run.
	Name string `json:"name"`
	// Description is the human-readable description of the template role.
	Description string `json:"description"`
	// Command is the command line configured in the template.
	Command string `json:"command"`
	// Error is non-nil when the template file is malformed and cannot be used.
	Error *string `json:"error,omitempty"`
}
```

TemplateInfo describes one launch template configured in herdr-core.

**Campos:**

- `Name` (`string`) — tag ``json:"name"``: Name is the template identifier passed as argv[0] in terminal.run.
- `Description` (`string`) — tag ``json:"description"``: Description is the human-readable description of the template role.
- `Command` (`string`) — tag ``json:"command"``: Command is the command line configured in the template.
- `Error` (`*string`) — tag ``json:"error,omitempty"``: Error is non-nil when the template file is malformed and cannot be used.

#### `type TemplatesResult` (struct)

```go
type TemplatesResult struct {
	// Templates lists all discovered templates.
	Templates []TemplateInfo `json:"templates"`
}
```

TemplatesResult is returned by [TemplatesService.List] (`templates.list`).

**Campos:**

- `Templates` (`[]TemplateInfo`) — tag ``json:"templates"``: Templates lists all discovered templates.

#### `type TemplatesService` (struct)

```go
type TemplatesService struct {
	// client is the owning SDK client.
	client *Client
}
```

TemplatesService exposes template listing operations (`templates.*`).

**Métodos:**

```go
func (s *TemplatesService) List(ctx context.Context) (TemplatesResult, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `TemplatesResult`, `error`

List returns the templates configured in herdr-core (`templates.list`).

#### `type Terminal` (struct)

```go
type Terminal struct {
	// Address is the permanent terminal address on this core (for example "t7" or "vps/t7").
	Address string `json:"address"`
	// Name is the optional unique human-readable name among live terminals.
	Name *string `json:"name,omitempty"`
	// Labels holds free-form key/value labels attached to the terminal.
	Labels map[string]string `json:"labels"`
	// Argv is the command and arguments used to start the terminal.
	Argv []string `json:"argv"`
	// Cwd is the launch working directory.
	Cwd string `json:"cwd"`
	// State is the lifecycle state ("live" or "finished").
	State TerminalState `json:"state"`
	// CreatedMS is the creation timestamp in milliseconds since Unix epoch.
	CreatedMS uint64 `json:"created_ms"`
	// FinishedMS is the finish timestamp in milliseconds since Unix epoch, if finished.
	FinishedMS *uint64 `json:"finished_ms,omitempty"`
	// ExitCode is the process exit code, if exited normally.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the terminating signal number, if ended by signal.
	Signal *int32 `json:"signal,omitempty"`
	// Reason explains why the terminal ended or is pending.
	Reason *TerminalReason `json:"reason,omitempty"`
	// PID is the child process ID while live, if known.
	PID *uint32 `json:"pid,omitempty"`
	// Parent is the address of the parent terminal that started this one.
	Parent *string `json:"parent,omitempty"`
	// Notify reports whether the parent receives notes about this terminal.
	Notify bool `json:"notify,omitempty"`
	// DieWithParent reports whether this terminal ends when its parent ends.
	DieWithParent bool `json:"die_with_parent,omitempty"`
	// Keep reports whether this terminal recovers in place after unexpected loss.
	Keep bool `json:"keep,omitempty"`
	// RemoveOnExit reports whether this terminal is removed automatically after exit.
	RemoveOnExit bool `json:"rm,omitempty"`
	// Screen indicates whether saved screen history is "exact" or "inexact".
	Screen ScreenQuality `json:"screen"`
	// Cols is the current terminal width in columns.
	Cols uint16 `json:"cols"`
	// Rows is the current terminal height in rows.
	Rows uint16 `json:"rows"`
	// Title is the current terminal window title.
	Title string `json:"title,omitempty"`
	// Identity is the TERM_PROGRAM identity fixed at start.
	Identity string `json:"identity,omitempty"`
	// Template is the template name that started this terminal, if any.
	Template *string `json:"template,omitempty"`
	// Foreground describes the currently running foreground process, if live.
	Foreground *Foreground `json:"foreground,omitempty"`
	// Status is the root OSC 7501 status record, or nil if never reported.
	Status *Status `json:"status,omitempty"`
	// StatusMS is when Status last changed, in milliseconds since Unix epoch.
	StatusMS *uint64 `json:"status_ms,omitempty"`
	// Records holds additional OSC 7501 records keyed by record ID.
	Records map[string]Status `json:"records,omitempty"`
	// Reported is true if the program has ever sent an OSC 7501 report.
	Reported bool `json:"reported,omitempty"`
	// Turn increments each time the program's status leaves "working".
	Turn uint64 `json:"turn,omitempty"`
	// FirstMessage holds template first-message delivery info when retained.
	FirstMessage *FirstMessage `json:"first_message,omitempty"`
	// Submit is the template override submit key, if any.
	Submit *string `json:"submit,omitempty"`
	// Stop is the template override stop key, if any.
	Stop *string `json:"stop,omitempty"`
	// PasteGapMS is the template override pause between paste and submit in ms.
	PasteGapMS *uint64 `json:"paste_gap_ms,omitempty"`
}
```

Terminal holds the observed facts of one herdr-core terminal.

**Campos:**

- `Address` (`string`) — tag ``json:"address"``: Address is the permanent terminal address on this core (for example "t7" or "vps/t7").
- `Name` (`*string`) — tag ``json:"name,omitempty"``: Name is the optional unique human-readable name among live terminals.
- `Labels` (`map[string]string`) — tag ``json:"labels"``: Labels holds free-form key/value labels attached to the terminal.
- `Argv` (`[]string`) — tag ``json:"argv"``: Argv is the command and arguments used to start the terminal.
- `Cwd` (`string`) — tag ``json:"cwd"``: Cwd is the launch working directory.
- `State` (`TerminalState`) — tag ``json:"state"``: State is the lifecycle state ("live" or "finished").
- `CreatedMS` (`uint64`) — tag ``json:"created_ms"``: CreatedMS is the creation timestamp in milliseconds since Unix epoch.
- `FinishedMS` (`*uint64`) — tag ``json:"finished_ms,omitempty"``: FinishedMS is the finish timestamp in milliseconds since Unix epoch, if finished.
- `ExitCode` (`*int32`) — tag ``json:"exit_code,omitempty"``: ExitCode is the process exit code, if exited normally.
- `Signal` (`*int32`) — tag ``json:"signal,omitempty"``: Signal is the terminating signal number, if ended by signal.
- `Reason` (`*TerminalReason`) — tag ``json:"reason,omitempty"``: Reason explains why the terminal ended or is pending.
- `PID` (`*uint32`) — tag ``json:"pid,omitempty"``: PID is the child process ID while live, if known.
- `Parent` (`*string`) — tag ``json:"parent,omitempty"``: Parent is the address of the parent terminal that started this one.
- `Notify` (`bool`) — tag ``json:"notify,omitempty"``: Notify reports whether the parent receives notes about this terminal.
- `DieWithParent` (`bool`) — tag ``json:"die_with_parent,omitempty"``: DieWithParent reports whether this terminal ends when its parent ends.
- `Keep` (`bool`) — tag ``json:"keep,omitempty"``: Keep reports whether this terminal recovers in place after unexpected loss.
- `RemoveOnExit` (`bool`) — tag ``json:"rm,omitempty"``: RemoveOnExit reports whether this terminal is removed automatically after exit.
- `Screen` (`ScreenQuality`) — tag ``json:"screen"``: Screen indicates whether saved screen history is "exact" or "inexact".
- `Cols` (`uint16`) — tag ``json:"cols"``: Cols is the current terminal width in columns.
- `Rows` (`uint16`) — tag ``json:"rows"``: Rows is the current terminal height in rows.
- `Title` (`string`) — tag ``json:"title,omitempty"``: Title is the current terminal window title.
- `Identity` (`string`) — tag ``json:"identity,omitempty"``: Identity is the TERM_PROGRAM identity fixed at start.
- `Template` (`*string`) — tag ``json:"template,omitempty"``: Template is the template name that started this terminal, if any.
- `Foreground` (`*Foreground`) — tag ``json:"foreground,omitempty"``: Foreground describes the currently running foreground process, if live.
- `Status` (`*Status`) — tag ``json:"status,omitempty"``: Status is the root OSC 7501 status record, or nil if never reported.
- `StatusMS` (`*uint64`) — tag ``json:"status_ms,omitempty"``: StatusMS is when Status last changed, in milliseconds since Unix epoch.
- `Records` (`map[string]Status`) — tag ``json:"records,omitempty"``: Records holds additional OSC 7501 records keyed by record ID.
- `Reported` (`bool`) — tag ``json:"reported,omitempty"``: Reported is true if the program has ever sent an OSC 7501 report.
- `Turn` (`uint64`) — tag ``json:"turn,omitempty"``: Turn increments each time the program's status leaves "working".
- `FirstMessage` (`*FirstMessage`) — tag ``json:"first_message,omitempty"``: FirstMessage holds template first-message delivery info when retained.
- `Submit` (`*string`) — tag ``json:"submit,omitempty"``: Submit is the template override submit key, if any.
- `Stop` (`*string`) — tag ``json:"stop,omitempty"``: Stop is the template override stop key, if any.
- `PasteGapMS` (`*uint64`) — tag ``json:"paste_gap_ms,omitempty"``: PasteGapMS is the template override pause between paste and submit in ms.

**Métodos:**

```go
func (t Terminal) CreatedAt() time.Time
```

- **Retornos:** `time.Time`

CreatedAt returns the terminal creation time as a UTC [time.Time].

```go
func (t Terminal) FinishedAt() (time.Time, bool)
```

- **Retornos:** `time.Time`, `bool`

FinishedAt returns the terminal finish time and true when FinishedMS is set.

```go
func (t Terminal) PasteGap() (time.Duration, bool)
```

- **Retornos:** `time.Duration`, `bool`

PasteGap returns the configured paste gap duration and true when PasteGapMS is set.

#### `type TerminalReason` (named)

```go
type TerminalReason string
```

TerminalReason describes why a terminal ended or is pending.

#### `type TerminalState` (named)

```go
type TerminalState string
```

TerminalState is the lifecycle state of a terminal ("live" or "finished").

#### `type TerminalsService` (struct)

```go
type TerminalsService struct {
	// client is the owning SDK client.
	client *Client
}
```

TerminalsService exposes terminal lifecycle and interaction operations
(`terminal.*`).

**Métodos:**

```go
func (s *TerminalsService) Attach(ctx context.Context, params AttachParams, opts ...AttachOption) (*AttachSession, error)
```

- **Parâmetros:** `ctx context.Context`, `params AttachParams`, `opts ...AttachOption`
- **Retornos:** `*AttachSession`, `error`

Attach opens a dedicated binary framed connection to herdr-core, performs
the `hello` handshake with `framed: true`, calls `terminal.attach`, and
returns a live [*AttachSession].

Because Attach uses its own dedicated connection, it never blocks or
interferes with ordinary RPC calls on the same [Client]. Call
[AttachSession.Detach] or [AttachSession.Close] to disconnect cleanly
without terminating the remote terminal process.

```go
func (s *TerminalsService) Get(ctx context.Context, terminal string, opts *GetOptions) (Terminal, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `opts *GetOptions`
- **Retornos:** `Terminal`, `error`

Get returns the observed facts of one terminal, live or finished (`terminal.get`).

```go
func (s *TerminalsService) Interrupt(ctx context.Context, terminal string, opts *InterruptOptions) (InterruptResult, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `opts *InterruptOptions`
- **Retornos:** `InterruptResult`, `error`

Interrupt presses the terminal's stop key (esc for status-reporting programs,
else ctrl+c) and reports what happened (`terminal.interrupt`). This call is
mutating and is never retried automatically.

```go
func (s *TerminalsService) Keep(ctx context.Context, terminal string, keep bool) (Terminal, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `keep bool`
- **Retornos:** `Terminal`, `error`

Keep toggles whether a live terminal recovers in place after unexpected loss
(`terminal.keep`). This call is mutating and is never retried automatically.

```go
func (s *TerminalsService) Keys(ctx context.Context, terminal string, keys []string, opts *KeysOptions) (KeysResult, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `keys []string`, `opts *KeysOptions`
- **Retornos:** `KeysResult`, `error`

Keys presses one or more named keys in a live terminal (`terminal.keys`).
This call is mutating and is never retried automatically.

```go
func (s *TerminalsService) Kill(ctx context.Context, terminal string, opts *KillOptions) (Terminal, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `opts *KillOptions`
- **Retornos:** `Terminal`, `error`

Kill ends the program in a live terminal (`terminal.kill`).
This call is mutating and is never retried automatically.

```go
func (s *TerminalsService) Label(ctx context.Context, terminal string, labels map[string]string) (Terminal, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `labels map[string]string`
- **Retornos:** `Terminal`, `error`

Label sets or removes free-form labels on a terminal (`terminal.label`).
Pass an empty string value for a key to remove that label. This call is
mutating and is never retried automatically.

```go
func (s *TerminalsService) List(ctx context.Context, opts *ListOptions) (ListResult, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *ListOptions`
- **Retornos:** `ListResult`, `error`

List returns live terminals (and finished terminals when All is true),
optionally filtered by labels (`terminal.list`).

```go
func (s *TerminalsService) OpenUpload(ctx context.Context, terminal, name string, totalBytes uint64, opts *UploadOptions) (*Upload, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `name string`, `totalBytes uint64`, `opts *UploadOptions`
- **Retornos:** `*Upload`, `error`

OpenUpload opens a dedicated binary-framed connection and starts a chunked
upload beside a live terminal (`terminal.put_begin`).

If `terminal.put_begin` returns an unexpected transfer identifier or fails
with [ErrUnknownOutcome], OpenUpload attempts to abort the transfer and
closes the framed connection so the core discards any partial upload.
Call [Upload.Finish], [Upload.Abort], or [Upload.Close] to release resources.

```go
func (s *TerminalsService) Put(ctx context.Context, terminal, name string, data []byte) (PutResult, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `name string`, `data []byte`
- **Retornos:** `PutResult`, `error`

Put writes a complete file beside a live terminal in a single plain RPC call
(`terminal.put`). For ordinary files up to [MaxPutBytes] (8 MiB raw), Put is
sufficient; use [TerminalsService.OpenUpload] or [TerminalsService.PutReader]
when streaming large files in chunks over a dedicated framed connection.
Data is never logged or included in errors. This call is mutating and is
never retried automatically.

```go
func (s *TerminalsService) PutReader(ctx context.Context, terminal, name string, r io.Reader, opts *PutReaderOptions) (PutResult, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `name string`, `r io.Reader`, `opts *PutReaderOptions`
- **Retornos:** `PutResult`, `error`

PutReader uploads the contents of r beside a live terminal using a dedicated
framed [Upload] session (`OpenUpload`, `WriteChunk`, `Finish`).

When opts.Size is provided, PutReader reads exactly *opts.Size bytes and
never reads beyond *opts.Size, so it works safely on streaming readers that
do not close on EOF. On any read error, RPC error, or context cancellation,
PutReader aborts and closes the upload session so no partial transfer remains.

```go
func (s *TerminalsService) Read(ctx context.Context, terminal string, opts *ReadOptions) (ReadResult, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `opts *ReadOptions`
- **Retornos:** `ReadResult`, `error`

Read returns the terminal screen plus optional scrollback history (`terminal.read`).

```go
func (s *TerminalsService) Remove(ctx context.Context, terminal string, opts *RemoveOptions) (RemoveResult, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `opts *RemoveOptions`
- **Retornos:** `RemoveResult`, `error`

Remove deletes a finished terminal record (`terminal.rm`).
This call is mutating and is never retried automatically.

```go
func (s *TerminalsService) Run(ctx context.Context, opts *RunOptions) (RunResult, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *RunOptions`
- **Retornos:** `RunResult`, `error`

Run starts a program or template in a new terminal (`terminal.run`).
This call is mutating and is never retried automatically.

```go
func (s *TerminalsService) Send(ctx context.Context, terminal, text string, opts *SendOptions) (SendResult, error)
```

- **Parâmetros:** `ctx context.Context`, `terminal string`, `text string`, `opts *SendOptions`
- **Retornos:** `SendResult`, `error`

Send pastes text into a live terminal and submits it with Enter (`terminal.send`).
The sent text is never logged or included in returned errors. This call is
mutating and is never retried automatically.

```go
func (s *TerminalsService) Wait(ctx context.Context, opts *WaitOptions) (WaitResult, error)
```

- **Parâmetros:** `ctx context.Context`, `opts *WaitOptions`
- **Retornos:** `WaitResult`, `error`

Wait waits until a terminal stops working, exits, prints matching output, or
a child terminal reports news (`terminal.wait`).

#### `type TitleEvent` (struct)

```go
type TitleEvent struct {
	// Title is the terminal's new title.
	Title string `json:"title"`
}
```

TitleEvent is the typed payload for `title` events.

**Campos:**

- `Title` (`string`) — tag ``json:"title"``: Title is the terminal's new title.

#### `type TurnEvent` (struct)

```go
type TurnEvent struct {
	// Turn is the updated turn counter after a turn ended.
	Turn uint64 `json:"turn"`
	// State is the status word the turn ended on.
	State StatusState `json:"state"`
}
```

TurnEvent is the typed payload for `turn` events.

**Campos:**

- `Turn` (`uint64`) — tag ``json:"turn"``: Turn is the updated turn counter after a turn ended.
- `State` (`StatusState`) — tag ``json:"state"``: State is the status word the turn ended on.

#### `type UnknownOutcomeError` (struct)

```go
type UnknownOutcomeError struct {
	// Method is the mutating JSON-RPC method whose outcome is unknown.
	Method string
	// Cause is the underlying transport or context error.
	Cause error
}
```

UnknownOutcomeError is returned when the transport drops or the call context
expires after a state-changing request was dispatched, leaving its outcome
on the core unknown.

**Campos:**

- `Method` (`string`): Method is the mutating JSON-RPC method whose outcome is unknown.
- `Cause` (`error`): Cause is the underlying transport or context error.

**Métodos:**

```go
func (e *UnknownOutcomeError) Error() string
```

- **Retornos:** `string`

Error describes the interrupted write and warns that the outcome is unknown.

```go
func (e *UnknownOutcomeError) Unwrap() []error
```

- **Retornos:** `[]error`

Unwrap exposes both [ErrUnknownOutcome] and the underlying Cause to errors.Is
and errors.As.

#### `type Upload` (struct)

```go
type Upload struct {
	// fc is the dedicated framed connection for this upload session.
	fc *framedConn
	// transfer is the validated 16..64 hex-digit transfer identifier.
	transfer string
	// totalBytes is the declared total raw byte length.
	totalBytes uint64

	// opSem serializes WriteChunk, Finish, and Abort while respecting ctx.Done().
	opSem chan struct{}
	// mu guards offset and done for lock-free inspection and Close.
	mu sync.Mutex
	// offset is the cumulative raw bytes acknowledged by the core.
	offset uint64
	// done reports whether Finish, Abort, or Close has already ended the session.
	done bool
}
```

Upload represents an active chunked file upload (`terminal.put_begin`,
`terminal.put_chunk`, `terminal.put_finish`, `terminal.put_abort`) bound to
a single dedicated binary-framed connection.

Because herdr-core discards an in-progress upload automatically when its
framed connection closes, all operations on Upload share the same connection,
and calling [Upload.Close] or [Client.Close] cleanly terminates the session
without ever blocking.

**Métodos:**

```go
func (u *Upload) Abort(ctx context.Context) error
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `error`

Abort cancels the upload on the core (`terminal.put_abort`) and closes the
dedicated framed connection.

Abort always marks the session closed and closes the framed connection before
returning, even if ctx expires while another operation holds the connection
(causing herdr-core to discard the unfinished transfer immediately).

```go
func (u *Upload) Close() error
```

- **Retornos:** `error`

Close closes the dedicated framed connection immediately without blocking,
even if the peer has stopped reading. Per the herdr-core protocol, closing
the connection automatically discards any unfinished upload on the core.

```go
func (u *Upload) Finish(ctx context.Context) (PutResult, error)
```

- **Parâmetros:** `ctx context.Context`
- **Retornos:** `PutResult`, `error`

Finish finalizes the upload so the file lands atomically beside the terminal
(`terminal.put_finish`) and closes the dedicated framed connection.

If fewer than totalBytes have been uploaded, Finish aborts the upload,
closes the connection, and returns [ErrInvalidParams]. Waits for any
in-flight WriteChunk respecting ctx. This call is mutating and is never
retried automatically.

```go
func (u *Upload) Offset() uint64
```

- **Retornos:** `uint64`

Offset returns the cumulative raw bytes acknowledged by the core so far.

```go
func (u *Upload) TransferID() string
```

- **Retornos:** `string`

TransferID returns the transfer identifier for this upload session.

```go
func (u *Upload) WriteChunk(ctx context.Context, data []byte) (PutPieceResult, error)
```

- **Parâmetros:** `ctx context.Context`, `data []byte`
- **Retornos:** `PutPieceResult`, `error`

WriteChunk uploads the next piece of the file at the current offset on this
upload's framed connection (`terminal.put_chunk`). Concurrent calls to
WriteChunk are serialized so each chunk sees the updated offset. Rejects
chunks larger than [MaxPutChunkBytes] or that would exceed totalBytes.
Data is never logged or included in errors. This call is mutating and is
never retried automatically.

#### `type UploadOptions` (struct)

```go
type UploadOptions struct {
	// TransferID optionally specifies the 16..64 hex-digit transfer identifier.
	// When empty, a random 32-hex-digit identifier is generated automatically.
	TransferID string
}
```

UploadOptions configures [TerminalsService.OpenUpload].

**Campos:**

- `TransferID` (`string`): TransferID optionally specifies the 16..64 hex-digit transfer identifier.

#### `type WaitOptions` (struct)

```go
type WaitOptions struct {
	// Terminal is the target terminal address or name (optional when Children
	// is set, in which case it defaults to Caller).
	Terminal *string
	// Caller identifies the calling terminal.
	Caller *string
	// Children waits on child terminals instead of a single terminal ("any" or "all").
	Children *ChildrenMode
	// Output ends the wait when plain output printed after the wait starts
	// contains this substring (for plain programs, not agents).
	Output *string
	// Timeout bounds how long to wait before checking in. Nil omits the field
	// so the core uses its configured default (180s).
	Timeout *time.Duration
}
```

WaitOptions configures [TerminalsService.Wait] (`terminal.wait`).

**Campos:**

- `Terminal` (`*string`): Terminal is the target terminal address or name (optional when Children
- `Caller` (`*string`): Caller identifies the calling terminal.
- `Children` (`*ChildrenMode`): Children waits on child terminals instead of a single terminal ("any" or "all").
- `Output` (`*string`): Output ends the wait when plain output printed after the wait starts
- `Timeout` (`*time.Duration`): Timeout bounds how long to wait before checking in. Nil omits the field

#### `type WaitReason` (named)

```go
type WaitReason string
```

WaitReason explains why `terminal.wait` (or a waited `run`/`send`) returned.

#### `type WaitResult` (struct)

```go
type WaitResult struct {
	// Terminal is the address of the terminal waited on.
	Terminal string `json:"terminal"`
	// Ended is false on timeout (check-in) or incoming message interruption.
	Ended bool `json:"ended"`
	// Reason explains why the wait returned (status, exit, output, timeout, etc.).
	Reason WaitReason `json:"reason"`
	// Turn is the terminal's turn count at the time the wait returned.
	Turn uint64 `json:"turn"`
	// Status is the program's reported status word, if any.
	Status *string `json:"status,omitempty"`
	// ExitCode is the exit code if the terminal exited.
	ExitCode *int32 `json:"exit_code,omitempty"`
	// Signal is the signal number if the terminal was terminated by signal.
	Signal *int32 `json:"signal,omitempty"`
	// From is the sender's terminal address when Reason is "message" (nil if human).
	From *string `json:"from,omitempty"`
	// Children holds per-child results when waiting with ChildrenMode.
	Children []WaitResult `json:"children"`
}
```

WaitResult is returned by [TerminalsService.Wait] and embedded in [RunResult]
and [SendResult] when `wait` is true.

**Campos:**

- `Terminal` (`string`) — tag ``json:"terminal"``: Terminal is the address of the terminal waited on.
- `Ended` (`bool`) — tag ``json:"ended"``: Ended is false on timeout (check-in) or incoming message interruption.
- `Reason` (`WaitReason`) — tag ``json:"reason"``: Reason explains why the wait returned (status, exit, output, timeout, etc.).
- `Turn` (`uint64`) — tag ``json:"turn"``: Turn is the terminal's turn count at the time the wait returned.
- `Status` (`*string`) — tag ``json:"status,omitempty"``: Status is the program's reported status word, if any.
- `ExitCode` (`*int32`) — tag ``json:"exit_code,omitempty"``: ExitCode is the exit code if the terminal exited.
- `Signal` (`*int32`) — tag ``json:"signal,omitempty"``: Signal is the signal number if the terminal was terminated by signal.
- `From` (`*string`) — tag ``json:"from,omitempty"``: From is the sender's terminal address when Reason is "message" (nil if human).
- `Children` (`[]WaitResult`) — tag ``json:"children"``: Children holds per-child results when waiting with ChildrenMode.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/herdr/examples/basic"
```

Command basic demonstrates connecting to herdr-core and listing terminals.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/herdr/examples/events"
```

Command events demonstrates subscribing to live herdr-core events.

## Pacote `main`

```go
import "github.com/promovaweb/go-sdk/connectors/herdr/examples/exec"
```

Command exec demonstrates running a program without a terminal via
Machines.Exec using separate argv elements.

## Pacote `herdrcoretest`

```go
import "github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
```

Package herdrcoretest provides an in-memory fake herdr-core server for
deterministic testing of applications built with
[github.com/promovaweb/go-sdk/connectors/herdr].

The fake server communicates strictly over in-memory [net.Pipe] connections
in plain JSON-RPC 2.0 mode and never opens a real Unix socket or starts an
external `hc` process. It implements all 31 plain-mode RPC methods (hello,
rpc.discover, server.*, templates.list, terminal.* including terminal.put,
events.subscribe, file.*, doc.* with optimistic version conflicts, and
machine.* including machine.exec). Binary-framed methods (terminal.attach
and chunked uploads terminal.put_begin/put_chunk/put_finish/put_abort) are
outside plain-mode rpctest and return [herdrcore.ErrNeedsFramed].

### Tipos

#### `type Option` (named)

```go
type Option func(*Server)
```

Option configures a fake [Server].

**Construtores:**

```go
func WithFiles(files map[string][]byte) Option
```

- **Parâmetros:** `files map[string][]byte`
- **Retornos:** `Option`

WithFiles seeds initial files in the fake core's in-memory filesystem.

```go
func WithGeneration(gen uint32) Option
```

- **Parâmetros:** `gen uint32`
- **Retornos:** `Option`

WithGeneration overrides the protocol generation returned by hello
(default [herdrcore.ProtocolGeneration]).

```go
func WithMachines(machines ...herdrcore.MachineView) Option
```

- **Parâmetros:** `machines ...herdrcore.MachineView`
- **Retornos:** `Option`

WithMachines seeds initial peer machines in the fake core.

```go
func WithMethods(methods ...string) Option
```

- **Parâmetros:** `methods ...string`
- **Retornos:** `Option`

WithMethods overrides the method list advertised by hello.

```go
func WithTemplates(templates ...herdrcore.TemplateInfo) Option
```

- **Parâmetros:** `templates ...herdrcore.TemplateInfo`
- **Retornos:** `Option`

WithTemplates seeds the templates returned by templates.list.

```go
func WithTerminals(terminals ...herdrcore.Terminal) Option
```

- **Parâmetros:** `terminals ...herdrcore.Terminal`
- **Retornos:** `Option`

WithTerminals seeds initial terminals in the fake core.

```go
func WithVersion(version string) Option
```

- **Parâmetros:** `version string`
- **Retornos:** `Option`

WithVersion sets the herdr-core version string advertised by hello and
server.status (default "0.1.23-test").

#### `type Server` (struct)

```go
type Server struct {
	// rpc is the underlying in-memory JSON-RPC test server.
	rpc *rpctest.Server

	// mu guards all mutable state below.
	mu sync.Mutex
	// version is the advertised herdr-core version string.
	version string
	// generation is the advertised protocol generation.
	generation uint32
	// core is the fake core identity.
	core herdrcore.CoreInfo
	// methods lists the methods advertised in hello.
	methods []string
	// templates holds seeded templates.
	templates []herdrcore.TemplateInfo
	// terminals maps terminal address to its mutable entry.
	terminals map[string]*terminalEntry
	// nextID increments for each newly created terminal (t1, t2, ...).
	nextID uint32
	// eventSeq increments for each emitted fake event notification.
	eventSeq uint64
	// stopped records whether server.stop was called.
	stopped bool
	// restarted records whether server.restart was called.
	restarted bool
	// methodErrors maps method name to an injected fake error.
	methodErrors map[string]injectedError
	// files maps file path to its raw bytes in memory.
	files map[string][]byte
	// docs maps document name to its versioned entry.
	docs map[string]*docEntry
	// machines maps local machine alias to its MachineView.
	machines map[string]herdrcore.MachineView
	// putFiles maps terminal address -> filename -> uploaded bytes.
	putFiles map[string]map[string][]byte
	// execHandler optionally customizes machine.exec responses in tests.
	execHandler func(argv []string, input []byte) (herdrcore.ExecResult, error)
}
```

Server is an in-memory fake herdr-core JSON-RPC 2.0 server backed by
net.Pipe. It never touches real sockets or external processes.

**Construtores:**

```go
func NewServer(t testing.TB, opts ...Option) *Server
```

- **Parâmetros:** `t testing.TB`, `opts ...Option`
- **Retornos:** `*Server`

NewServer creates and starts an in-memory fake herdr-core server registered
with t.Cleanup.

**Métodos:**

```go
func (s *Server) Calls() []string
```

- **Retornos:** `[]string`

Calls returns all JSON-RPC method names received by the fake server in order.

```go
func (s *Server) Client(t testing.TB, opts ...herdrcore.Option) (*herdrcore.Client, error)
```

- **Parâmetros:** `t testing.TB`, `opts ...herdrcore.Option`
- **Retornos:** `*herdrcore.Client`, `error`

Client returns a [*herdrcore.Client] wired to this in-memory server via
[herdrcore.WithDialFunc] and registers [herdrcore.Client.Close] in t.Cleanup.

```go
func (s *Server) DropOn(method string)
```

- **Parâmetros:** `method string`

DropOn configures the server to drop the connection immediately when method
is received, simulating a mid-flight transport failure.

```go
func (s *Server) EmitEvent(evType herdrcore.EventType, terminal string, data any) uint64
```

- **Parâmetros:** `evType herdrcore.EventType`, `terminal string`, `data any`
- **Retornos:** `uint64`

EmitEvent sends a synthetic `event` notification to connected subscribers
with a monotonically increasing sequence number.

```go
func (s *Server) FileBytes(path string) ([]byte, bool)
```

- **Parâmetros:** `path string`
- **Retornos:** `[]byte`, `bool`

FileBytes returns a copy of the bytes stored at path in the fake core, and
whether the file exists.

```go
func (s *Server) HoldMethod(method string) (release func())
```

- **Parâmetros:** `method string`
- **Retornos:** `release func()`

HoldMethod pauses method handling until the returned release function is
called, enabling deterministic concurrency and cancellation tests.

```go
func (s *Server) PutFiles(address string) map[string][]byte
```

- **Parâmetros:** `address string`
- **Retornos:** `map[string][]byte`

PutFiles returns a copy of all files uploaded via terminal.put for address.

```go
func (s *Server) SentTexts(address string) []string
```

- **Parâmetros:** `address string`
- **Retornos:** `[]string`

SentTexts returns a copy of all texts delivered to terminal via terminal.send.

```go
func (s *Server) SetError(method string, kind herdrcore.ErrorKind, message string)
```

- **Parâmetros:** `method string`, `kind herdrcore.ErrorKind`, `message string`

SetError injects a structured herdr-core error for method. Pass an empty
kind and message to clear the injected error.

```go
func (s *Server) SetExecHandler(fn func(argv []string, input []byte) (herdrcore.ExecResult, error))
```

- **Parâmetros:** `fn func(argv []string, input []byte) (herdrcore.ExecResult, error)`

SetExecHandler registers a custom handler for machine.exec calls on the fake
core. When nil, machine.exec returns exit code 0 with empty stdout/stderr.

```go
func (s *Server) SetScreen(address, text string)
```

- **Parâmetros:** `address string`, `text string`

SetScreen sets the screen text returned by terminal.read for a terminal.

