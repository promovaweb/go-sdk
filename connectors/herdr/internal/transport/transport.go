// Package transport provides framed message connections over local Unix domain
// sockets and child processes using stdin and stdout.
//
// Both transports share the [Conn] interface and delegate wire framing to a
// [Framer] implementation, allowing line-delimited JSON ([NewLineFramer]) and
// Content-Length framing ([NewContentLengthFramer]) to be swapped without
// changing the RPC client.
package transport

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultMaxMessageBytes is the default maximum size of a single framed
	// message (16 MiB, matching the herdr-core protocol frame cap).
	DefaultMaxMessageBytes = 16 << 20

	// DefaultMaxStderrBytes is the default maximum number of trailing bytes
	// retained from a child process's stderr (8 KiB).
	DefaultMaxStderrBytes = 8 << 10

	// DefaultGracePeriod is the default wait duration after closing a child's
	// stdin before terminating its process group.
	DefaultGracePeriod = 2 * time.Second

	// maxHeaderBytes caps the total size of Content-Length header blocks to
	// prevent unbounded memory allocation on malformed streams.
	maxHeaderBytes = 8 << 10

	// maxHeaderLines caps the number of header lines accepted before the
	// blank separator line in Content-Length framing.
	maxHeaderLines = 32
)

var (
	// ErrInvalidConfig reports an invalid [UnixConfig] or [ProcessConfig].
	ErrInvalidConfig = errors.New("herdrcore: invalid transport configuration")

	// ErrMessageTooLarge reports a message whose payload exceeds the configured
	// maximum byte limit.
	ErrMessageTooLarge = errors.New("herdrcore: message too large")

	// ErrInvalidFrame reports a malformed message frame on read or write.
	ErrInvalidFrame = errors.New("herdrcore: invalid message frame")

	// ErrSocketPathTooLong reports a Unix socket path that exceeds the
	// operating system's sockaddr_un path limit.
	ErrSocketPathTooLong = errors.New("herdrcore: unix socket path too long")

	// ErrSocketNotFound reports that the Unix socket path does not exist.
	ErrSocketNotFound = errors.New("herdrcore: unix socket does not exist")

	// ErrSocketNotListening reports that the Unix socket exists on disk, but
	// no server is currently accepting connections on it.
	ErrSocketNotListening = errors.New("herdrcore: unix socket exists but no server is listening")

	// ErrSocketPermission reports that the current user lacks permission to
	// connect to the Unix socket.
	ErrSocketPermission = errors.New("herdrcore: permission denied opening unix socket")

	// ErrSocketOwnerMismatch reports that the Unix socket is not a socket, is
	// a symlink, is owned by a different user, or resides in an unsafe
	// directory.
	ErrSocketOwnerMismatch = errors.New("herdrcore: unix socket owner or permissions are unsafe")

	// ErrUnsupportedPlatform reports an operation that is not supported on the
	// current operating system.
	ErrUnsupportedPlatform = errors.New("herdrcore: operation not supported on this platform")
)

// intactWriteError wraps a pre-write validation error (such as
// [ErrMessageTooLarge] or [ErrInvalidFrame]) to signal that no bytes were
// written and the underlying connection remains intact.
type intactWriteError struct {
	// err is the underlying validation error.
	err error
}

// Error implements the error interface.
func (e intactWriteError) Error() string {
	return e.err.Error()
}

// Unwrap returns the underlying error for errors.Is and errors.As.
func (e intactWriteError) Unwrap() error {
	return e.err
}

// ConnectionIntact reports that no bytes were written to the stream and the
// connection can still be used by other calls.
func (intactWriteError) ConnectionIntact() bool {
	return true
}

// Conn is a bidirectional framed message connection.
type Conn interface {
	// ReadMessage reads and returns the next complete message payload.
	ReadMessage() ([]byte, error)
	// WriteMessage writes a single complete message payload.
	//
	// If WriteMessage rejects a message before writing any bytes to the
	// underlying stream (such as ErrMessageTooLarge or ErrInvalidFrame), the
	// returned error implements interface{ ConnectionIntact() bool } returning
	// true so callers know the connection is still usable.
	WriteMessage(msg []byte) error
	// Close terminates the connection and unblocks any pending reads or writes.
	// Close is safe to call concurrently and multiple times.
	Close() error
}

// Framer encodes and decodes discrete message payloads over a byte stream.
type Framer interface {
	// ReadMessage reads one complete message payload from r, enforcing maxBytes.
	ReadMessage(r *bufio.Reader, maxBytes int) ([]byte, error)
	// WriteMessage writes one complete message payload to w, enforcing maxBytes.
	WriteMessage(w io.Writer, msg []byte, maxBytes int) error
}

// lineFramer implements newline-delimited JSON (NDJSON) framing, one message
// per line terminated by '\n'.
type lineFramer struct{}

// NewLineFramer returns a [Framer] that encodes one message per line
// terminated by '\n'. Messages must not contain raw newline or carriage return
// bytes.
func NewLineFramer() Framer {
	return lineFramer{}
}

// ReadMessage reads one newline-delimited message from r without allocating
// more than maxBytes. Empty lines between messages are skipped. A non-empty
// trailing line without a terminating '\n' returns [io.ErrUnexpectedEOF].
func (lineFramer) ReadMessage(r *bufio.Reader, maxBytes int) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMessageBytes
	}
	for {
		line, err := readBoundedLine(r, maxBytes)
		if err != nil {
			return nil, err
		}
		line = bytes.TrimSuffix(line, []byte("\r"))
		if len(line) == 0 {
			continue
		}
		return line, nil
	}
}

// WriteMessage writes msg followed by '\n' to w. It rejects payloads larger
// than maxBytes or containing embedded '\n' or '\r' bytes before writing any
// bytes, returning an error with ConnectionIntact() == true.
func (lineFramer) WriteMessage(w io.Writer, msg []byte, maxBytes int) error {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMessageBytes
	}
	if len(msg) > maxBytes {
		return intactWriteError{err: fmt.Errorf("%w: %d bytes exceeds limit of %d", ErrMessageTooLarge, len(msg), maxBytes)}
	}
	if bytes.ContainsAny(msg, "\r\n") {
		return intactWriteError{err: fmt.Errorf("%w: newline-delimited message cannot contain CR or LF", ErrInvalidFrame)}
	}
	buf := make([]byte, len(msg)+1)
	copy(buf, msg)
	buf[len(msg)] = '\n'
	_, err := w.Write(buf)
	return err
}

// readBoundedLine reads bytes until '\n' or EOF, failing with
// [ErrMessageTooLarge] if the line (excluding the trailing '\n' and optional
// '\r') exceeds maxBytes. A non-empty line terminated by EOF without '\n'
// returns [io.ErrUnexpectedEOF].
func readBoundedLine(r *bufio.Reader, maxBytes int) ([]byte, error) {
	// Allow one extra byte for an optional '\r' before '\n'.
	limit := maxBytes + 1
	var out []byte
	for {
		frag, err := r.ReadSlice('\n')
		if errors.Is(err, bufio.ErrBufferFull) {
			if len(out)+len(frag) > limit {
				return nil, fmt.Errorf("%w: line exceeds limit of %d bytes", ErrMessageTooLarge, maxBytes)
			}
			out = append(out, frag...)
			continue
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}
		hasNewline := len(frag) > 0 && frag[len(frag)-1] == '\n'
		if hasNewline {
			frag = frag[:len(frag)-1]
		}
		if len(out)+len(frag) > limit {
			return nil, fmt.Errorf("%w: line exceeds limit of %d bytes", ErrMessageTooLarge, maxBytes)
		}
		if len(out) == 0 {
			if len(frag) == 0 && errors.Is(err, io.EOF) {
				return nil, io.EOF
			}
			cp := make([]byte, len(frag))
			copy(cp, frag)
			out = cp
		} else {
			out = append(out, frag...)
		}
		trimmed := bytes.TrimSuffix(out, []byte("\r"))
		if len(trimmed) > maxBytes {
			return nil, fmt.Errorf("%w: line exceeds limit of %d bytes", ErrMessageTooLarge, maxBytes)
		}
		if errors.Is(err, io.EOF) {
			if len(trimmed) == 0 {
				return nil, io.EOF
			}
			if !hasNewline {
				return nil, io.ErrUnexpectedEOF
			}
		}
		return out, nil
	}
}

// contentLengthFramer implements LSP-style "Content-Length: <N>\r\n\r\n<body>"
// message framing.
type contentLengthFramer struct{}

// NewContentLengthFramer returns a [Framer] that encodes messages using
// "Content-Length: <N>\r\n\r\n" headers followed by N payload bytes.
func NewContentLengthFramer() Framer {
	return contentLengthFramer{}
}

// ReadMessage reads headers until a blank line, validates Content-Length
// against maxBytes, and reads the exact payload byte count. An EOF before the
// body begins when Content-Length > 0 returns [io.ErrUnexpectedEOF].
func (contentLengthFramer) ReadMessage(r *bufio.Reader, maxBytes int) ([]byte, error) {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMessageBytes
	}
	contentLength := -1
	totalHeaderBytes := 0
	for lines := 0; lines <= maxHeaderLines; lines++ {
		line, err := readBoundedLine(r, maxHeaderBytes)
		if err != nil {
			if errors.Is(err, io.EOF) && lines == 0 {
				return nil, io.EOF
			}
			if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
				return nil, io.ErrUnexpectedEOF
			}
			if errors.Is(err, ErrMessageTooLarge) {
				return nil, fmt.Errorf("%w: header line too long", ErrInvalidFrame)
			}
			return nil, err
		}
		totalHeaderBytes += len(line) + 1
		if totalHeaderBytes > maxHeaderBytes {
			return nil, fmt.Errorf("%w: header block exceeds %d bytes", ErrInvalidFrame, maxHeaderBytes)
		}
		trimmed := strings.TrimSuffix(string(line), "\r")
		if trimmed == "" {
			if lines == 0 {
				// Ignore stray blank lines before a header block.
				lines--
				continue
			}
			break
		}
		if lines == maxHeaderLines {
			return nil, fmt.Errorf("%w: too many header lines", ErrInvalidFrame)
		}
		name, value, ok := strings.Cut(trimmed, ":")
		if !ok {
			return nil, fmt.Errorf("%w: malformed header line", ErrInvalidFrame)
		}
		if !strings.EqualFold(strings.TrimSpace(name), "Content-Length") {
			continue
		}
		n, parseErr := strconv.Atoi(strings.TrimSpace(value))
		if parseErr != nil || n < 0 {
			return nil, fmt.Errorf("%w: invalid Content-Length value", ErrInvalidFrame)
		}
		if contentLength >= 0 && contentLength != n {
			return nil, fmt.Errorf("%w: conflicting Content-Length headers", ErrInvalidFrame)
		}
		contentLength = n
	}
	if contentLength < 0 {
		return nil, fmt.Errorf("%w: missing Content-Length header", ErrInvalidFrame)
	}
	if contentLength > maxBytes {
		return nil, fmt.Errorf("%w: Content-Length %d exceeds limit of %d", ErrMessageTooLarge, contentLength, maxBytes)
	}
	payload := make([]byte, contentLength)
	if _, err := io.ReadFull(r, payload); err != nil {
		if errors.Is(err, io.EOF) && contentLength > 0 {
			return nil, io.ErrUnexpectedEOF
		}
		return nil, err
	}
	return payload, nil
}

// WriteMessage writes a Content-Length header followed by msg to w. If msg
// exceeds maxBytes, it returns an error with ConnectionIntact() == true before
// writing any bytes.
func (contentLengthFramer) WriteMessage(w io.Writer, msg []byte, maxBytes int) error {
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMessageBytes
	}
	if len(msg) > maxBytes {
		return intactWriteError{err: fmt.Errorf("%w: %d bytes exceeds limit of %d", ErrMessageTooLarge, len(msg), maxBytes)}
	}
	header := fmt.Sprintf("Content-Length: %d\r\n\r\n", len(msg))
	buf := make([]byte, len(header)+len(msg))
	copy(buf, header)
	copy(buf[len(header):], msg)
	_, err := w.Write(buf)
	return err
}

// FramedConn adapts an [io.ReadWriteCloser] into a [Conn] using a [Framer].
type FramedConn struct {
	// rwc is the underlying byte stream.
	rwc io.ReadWriteCloser
	// reader buffers reads from rwc.
	reader *bufio.Reader
	// framer encodes and decodes messages.
	framer Framer
	// maxBytes limits each message payload.
	maxBytes int
	// readMu serializes ReadMessage calls.
	readMu sync.Mutex
	// writeMu serializes WriteMessage calls.
	writeMu sync.Mutex
	// closeOnce ensures Close runs only once.
	closeOnce sync.Once
	// closeErr caches the result of Close.
	closeErr error
}

// NewFramedConn wraps rwc with framer and maxBytes. If framer is nil,
// [NewLineFramer] is used. If maxBytes is non-positive,
// [DefaultMaxMessageBytes] is used.
func NewFramedConn(rwc io.ReadWriteCloser, framer Framer, maxBytes int) *FramedConn {
	if framer == nil {
		framer = NewLineFramer()
	}
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMessageBytes
	}
	return &FramedConn{
		rwc:      rwc,
		reader:   bufio.NewReader(rwc),
		framer:   framer,
		maxBytes: maxBytes,
	}
}

// ReadMessage reads the next framed message from the underlying stream.
func (c *FramedConn) ReadMessage() ([]byte, error) {
	c.readMu.Lock()
	defer c.readMu.Unlock()
	return c.framer.ReadMessage(c.reader, c.maxBytes)
}

// WriteMessage writes a single framed message to the underlying stream.
func (c *FramedConn) WriteMessage(msg []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	return c.framer.WriteMessage(c.rwc, msg, c.maxBytes)
}

// Close closes the underlying stream. It is safe to call concurrently and
// multiple times.
func (c *FramedConn) Close() error {
	c.closeOnce.Do(func() {
		c.closeErr = c.rwc.Close()
	})
	return c.closeErr
}

// UnixConfig configures [DialUnix].
type UnixConfig struct {
	// Path is the filesystem path to the Unix domain socket.
	Path string
	// Framer selects the message framing codec. Defaults to [NewLineFramer].
	Framer Framer
	// MaxMessageBytes limits the size of each sent or received message.
	// Defaults to [DefaultMaxMessageBytes].
	MaxMessageBytes int
	// VerifyOwner checks via Lstat that the path is a real Unix socket (not a
	// symlink or regular file), is owned by the current effective user, is not
	// world-writable, and resides in a safe parent directory. On Linux it also
	// verifies the peer process UID via SO_PEERCRED after connecting. On
	// non-Unix platforms this option returns [ErrUnsupportedPlatform].
	VerifyOwner bool
}

// DialUnix connects to a local Unix domain socket using ctx for the dial
// deadline and returns a framed [Conn].
func DialUnix(ctx context.Context, cfg UnixConfig) (*FramedConn, error) {
	return dialUnixWith(ctx, cfg, verifyPeerOwner)
}

// dialUnixWith connects to a Unix domain socket using an injectable
// peer-credential verifier for deterministic testing.
func dialUnixWith(ctx context.Context, cfg UnixConfig, verifyPeer func(net.Conn) error) (*FramedConn, error) {
	if strings.TrimSpace(cfg.Path) == "" {
		return nil, fmt.Errorf("%w: unix socket path is required", ErrInvalidConfig)
	}
	maxLen := maxUnixSocketPath()
	if len(cfg.Path) > maxLen {
		return nil, fmt.Errorf("%w: %d bytes exceeds platform limit of %d", ErrSocketPathTooLong, len(cfg.Path), maxLen)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("herdrcore: dial unix socket: %w", err)
	}
	if cfg.VerifyOwner {
		if err := CheckSocketOwner(cfg.Path); err != nil {
			return nil, err
		}
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, "unix", cfg.Path)
	if err != nil {
		return nil, classifyUnixDialError(cfg.Path, err)
	}
	if cfg.VerifyOwner {
		if err := verifyPeer(conn); err != nil {
			_ = conn.Close()
			return nil, err
		}
	}
	return NewFramedConn(conn, cfg.Framer, cfg.MaxMessageBytes), nil
}

// CheckSocketOwner verifies via Lstat that path is a Unix domain socket (not a
// symlink or regular file), is owned by the current effective user, is not
// world-writable, and resides in a parent directory that cannot be modified by
// other users. On non-Unix systems it returns [ErrUnsupportedPlatform].
func CheckSocketOwner(path string) error {
	return checkSocketOwner(path)
}

// ProcessConfig configures [StartProcess].
type ProcessConfig struct {
	// Program is the executable name or path. It is invoked directly without a
	// shell.
	Program string
	// Args are the arguments passed directly to Program.
	Args []string
	// Dir sets the working directory of the child process when non-empty.
	Dir string
	// Env sets the explicit environment of the child process. When nil, an
	// empty environment is passed so host variables are not inherited by
	// accident.
	Env []string
	// Framer selects the message framing codec. Defaults to [NewLineFramer].
	Framer Framer
	// MaxMessageBytes limits the size of each sent or received message.
	// Defaults to [DefaultMaxMessageBytes].
	MaxMessageBytes int
	// MaxStderrBytes limits how many trailing bytes of stderr are retained for
	// error reporting. Defaults to [DefaultMaxStderrBytes].
	MaxStderrBytes int
	// GracePeriod is how long Close waits after closing stdin before sending
	// SIGTERM and then SIGKILL to the process group. Defaults to
	// [DefaultGracePeriod].
	GracePeriod time.Duration
}

// ProcessError enriches a transport failure with the child process's exit code
// and captured trailing stderr.
type ProcessError struct {
	// Err is the underlying I/O or exit error.
	Err error
	// ExitCode is the child exit code when the process has exited, or -1 if
	// unavailable.
	ExitCode int
	// Stderr holds the trailing bytes captured from the child's stderr.
	Stderr string
	// StderrTruncated reports whether earlier stderr bytes were discarded.
	StderrTruncated bool
}

// Error implements the error interface.
func (e *ProcessError) Error() string {
	var b strings.Builder
	b.WriteString("herdrcore: process transport error")
	if e.ExitCode >= 0 {
		fmt.Fprintf(&b, " (exit %d)", e.ExitCode)
	}
	if e.Err != nil {
		fmt.Fprintf(&b, ": %v", e.Err)
	}
	if s := strings.TrimSpace(e.Stderr); s != "" {
		fmt.Fprintf(&b, ": stderr: %s", s)
	}
	return b.String()
}

// Unwrap returns the underlying error so errors.Is and errors.As work through
// [ProcessError].
func (e *ProcessError) Unwrap() error {
	return e.Err
}

// tailBuffer retains the last max bytes written to it without unbounded
// memory growth.
type tailBuffer struct {
	// mu guards buf and truncated.
	mu sync.Mutex
	// max is the maximum number of trailing bytes retained.
	max int
	// buf holds the most recent bytes up to max.
	buf []byte
	// truncated records whether any earlier bytes were dropped.
	truncated bool
}

// newTailBuffer creates a rolling tail buffer keeping at most max bytes.
func newTailBuffer(max int) *tailBuffer {
	if max <= 0 {
		max = DefaultMaxStderrBytes
	}
	return &tailBuffer{max: max}
}

// Write appends p to the rolling tail buffer, discarding the oldest bytes when
// the total exceeds max.
func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if len(p) >= t.max {
		t.truncated = t.truncated || len(t.buf) > 0 || len(p) > t.max
		t.buf = append(t.buf[:0], p[len(p)-t.max:]...)
		return len(p), nil
	}
	t.buf = append(t.buf, p...)
	if len(t.buf) > t.max {
		excess := len(t.buf) - t.max
		copy(t.buf, t.buf[excess:])
		t.buf = t.buf[:t.max]
		t.truncated = true
	}
	return len(p), nil
}

// Snapshot returns the retained trailing bytes and whether earlier bytes were
// discarded.
func (t *tailBuffer) Snapshot() (string, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf), t.truncated
}

// ProcessConn is a framed [Conn] backed by a child process communicating over
// dedicated OS pipes attached to stdin and stdout.
type ProcessConn struct {
	// cmd is the running child command.
	cmd *exec.Cmd
	// pid is the child's process ID (and process group ID on Unix).
	pid int
	// cancel terminates the command context during forced shutdown.
	cancel context.CancelFunc
	// stdin writes frames to the child process.
	stdin *os.File
	// stdout reads frames from the child process; owned by ProcessConn so
	// cmd.Wait never closes it before trailing messages are read.
	stdout *os.File
	// stderrRead reads trailing stderr output from the child.
	stderrRead *os.File
	// reader buffers reads from stdout.
	reader *bufio.Reader
	// framer encodes and decodes messages.
	framer Framer
	// maxBytes limits each message payload.
	maxBytes int
	// gracePeriod controls staged shutdown timing.
	gracePeriod time.Duration
	// stderr captures the trailing bytes of child stderr.
	stderr *tailBuffer
	// readMu serializes ReadMessage calls.
	readMu sync.Mutex
	// writeMu serializes WriteMessage calls.
	writeMu sync.Mutex
	// stderrDone is closed when the stderr reader goroutine exits.
	stderrDone chan struct{}
	// waitDone is closed when cmd.Wait has completed.
	waitDone chan struct{}
	// waitMu guards waitErr and exitCode.
	waitMu sync.Mutex
	// waitErr holds the error returned by cmd.Wait.
	waitErr error
	// exitCode holds the child exit status once waitDone is closed, or -1.
	exitCode int
	// closeOnce ensures Close runs only once.
	closeOnce sync.Once
	// closeErr caches the error returned by Close.
	closeErr error
	// onGroupSignal is an optional test hook called whenever a process-group
	// termination signal is sent.
	onGroupSignal func(kind string)
}

// StartProcess launches cfg.Program directly (without a shell) using explicit
// OS pipes for stdin, stdout, and stderr, and returns a [ProcessConn].
//
// Because stdout is backed by an explicit os.Pipe owned by [ProcessConn],
// messages written by the child right before exiting remain readable until EOF
// even after the child process terminates. As soon as the direct child exits,
// its process group is terminated so no background grandchildren remain alive
// and Close never signals a potentially reused PID later. Programs that
// daemonize into the background should be accessed over a Unix socket instead
// of stdin/stdout.
//
// The ctx parameter controls startup only; once started, the child runs until
// [ProcessConn.Close] is called or the child exits on its own.
func StartProcess(ctx context.Context, cfg ProcessConfig) (*ProcessConn, error) {
	return startProcessWith(ctx, cfg, os.Pipe)
}

// startProcessWith starts a subprocess using an injectable pipe constructor
// for deterministic error-path testing.
func startProcessWith(ctx context.Context, cfg ProcessConfig, pipeFn func() (*os.File, *os.File, error)) (*ProcessConn, error) {
	if strings.TrimSpace(cfg.Program) == "" {
		return nil, fmt.Errorf("%w: program is required", ErrInvalidConfig)
	}
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("herdrcore: start process: %w", err)
	}
	framer := cfg.Framer
	if framer == nil {
		framer = NewLineFramer()
	}
	maxBytes := cfg.MaxMessageBytes
	if maxBytes <= 0 {
		maxBytes = DefaultMaxMessageBytes
	}
	grace := cfg.GracePeriod
	if grace <= 0 {
		grace = DefaultGracePeriod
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
	stderrR, stderrW, err := pipeFn()
	if err != nil {
		_ = stdinR.Close()
		_ = stdinW.Close()
		_ = stdoutR.Close()
		_ = stdoutW.Close()
		return nil, fmt.Errorf("herdrcore: create stderr pipe: %w", err)
	}

	procCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	// #nosec G204 -- Program and Args are explicitly configured by the SDK, never passed through a shell.
	cmd := exec.CommandContext(procCtx, cfg.Program, cfg.Args...)
	cmd.Dir = cfg.Dir
	if cfg.Env == nil {
		cmd.Env = []string{}
	} else {
		cmd.Env = append([]string(nil), cfg.Env...)
	}
	cmd.Stdin = stdinR
	cmd.Stdout = stdoutW
	cmd.Stderr = stderrW
	cmd.WaitDelay = grace
	configureProcessGroup(cmd)

	if err := cmd.Start(); err != nil {
		cancel()
		_ = stdinR.Close()
		_ = stdinW.Close()
		_ = stdoutR.Close()
		_ = stdoutW.Close()
		_ = stderrR.Close()
		_ = stderrW.Close()
		return nil, fmt.Errorf("herdrcore: start process %q: %w", cfg.Program, err)
	}

	// Close the child ends of all pipes in the parent immediately so EOF is
	// observed as soon as the child (and any descendants) exit.
	_ = stdinR.Close()
	_ = stdoutW.Close()
	_ = stderrW.Close()

	pc := &ProcessConn{
		cmd:         cmd,
		pid:         cmd.Process.Pid,
		cancel:      cancel,
		stdin:       stdinW,
		stdout:      stdoutR,
		stderrRead:  stderrR,
		reader:      bufio.NewReader(stdoutR),
		framer:      framer,
		maxBytes:    maxBytes,
		gracePeriod: grace,
		stderr:      newTailBuffer(cfg.MaxStderrBytes),
		stderrDone:  make(chan struct{}),
		waitDone:    make(chan struct{}),
		exitCode:    -1,
	}

	go func() {
		defer close(pc.stderrDone)
		_, _ = io.Copy(pc.stderr, stderrR)
	}()

	go func() {
		defer close(pc.waitDone)
		werr := cmd.Wait()
		// Immediately clean up any grandchildren left in the process group
		// right after Wait returns, so Close never needs to signal -pid later
		// when the PID could have been reused by another process.
		pc.sendKillGroup()
		code := -1
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		}
		pc.waitMu.Lock()
		pc.waitErr = werr
		pc.exitCode = code
		pc.waitMu.Unlock()
	}()

	return pc, nil
}

// ReadMessage reads the next framed message from the child's stdout. If the
// read fails and stderr output or exit status is available, it wraps the error
// in a [*ProcessError].
func (p *ProcessConn) ReadMessage() ([]byte, error) {
	p.readMu.Lock()
	defer p.readMu.Unlock()
	msg, err := p.framer.ReadMessage(p.reader, p.maxBytes)
	if err != nil {
		return nil, p.wrapError(err)
	}
	return msg, nil
}

// WriteMessage writes a single framed message to the child's stdin.
func (p *ProcessConn) WriteMessage(msg []byte) error {
	p.writeMu.Lock()
	defer p.writeMu.Unlock()
	if err := p.framer.WriteMessage(p.stdin, msg, p.maxBytes); err != nil {
		var ci interface{ ConnectionIntact() bool }
		if errors.As(err, &ci) && ci.ConnectionIntact() {
			return err
		}
		return p.wrapError(err)
	}
	return nil
}

// Stderr returns the trailing bytes captured from the child's stderr and
// whether earlier bytes were truncated.
func (p *ProcessConn) Stderr() (string, bool) {
	return p.stderr.Snapshot()
}

// Close shuts down the child process and its process group in stages:
//
//  1. Closes stdin and waits up to GracePeriod for the child to exit cleanly.
//  2. If the child is still running, sends SIGTERM to the process group and
//     waits briefly, then sends SIGKILL to the process group.
//  3. If the child had already exited, its process group was already cleaned
//     up immediately after cmd.Wait returned, so Close sends no further signals
//     and cannot hit a reused PID.
//  4. Closes stdout and stderr pipes and waits for internal goroutines to exit.
//
// Close never blocks on a slow ReadMessage caller or a grandchild holding
// stdout/stderr open.
func (p *ProcessConn) Close() error {
	p.closeOnce.Do(func() {
		_ = p.stdin.Close()

		timer := time.NewTimer(p.gracePeriod)
		defer timer.Stop()

		exited := false
		select {
		case <-p.waitDone:
			exited = true
		case <-timer.C:
		}

		if !exited {
			// Stage 2: ask the process group to terminate politely.
			p.sendTermGroup()
			termWait := min(p.gracePeriod/2, 500*time.Millisecond)
			if termWait <= 0 {
				termWait = 50 * time.Millisecond
			}
			termTimer := time.NewTimer(termWait)
			defer termTimer.Stop()

			select {
			case <-p.waitDone:
				exited = true
			case <-termTimer.C:
			}
		}

		if !exited {
			// Stage 3: force kill the still-running process group.
			p.sendKillGroup()
			p.cancel()
		} else {
			p.cancel()
		}

		_ = p.stdout.Close()
		_ = p.stderrRead.Close()

		if !exited {
			<-p.waitDone
		}
		<-p.stderrDone
	})
	return p.closeErr
}

// sendTermGroup sends SIGTERM to the process group and notifies the test hook.
func (p *ProcessConn) sendTermGroup() {
	if p.onGroupSignal != nil {
		p.onGroupSignal("TERM")
	}
	terminateProcessGroup(p.cmd, p.pid)
}

// sendKillGroup sends SIGKILL to the process group and notifies the test hook.
func (p *ProcessConn) sendKillGroup() {
	if p.onGroupSignal != nil {
		p.onGroupSignal("KILL")
	}
	killProcessGroup(p.cmd, p.pid)
}

// wrapError enriches err with child stderr and exit code when available.
func (p *ProcessConn) wrapError(err error) error {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, os.ErrClosed) {
		select {
		case <-p.waitDone:
		case <-time.After(50 * time.Millisecond):
		}
		select {
		case <-p.stderrDone:
		case <-time.After(50 * time.Millisecond):
		}
	}
	stderrText, truncated := p.stderr.Snapshot()
	p.waitMu.Lock()
	code := p.exitCode
	p.waitMu.Unlock()
	if stderrText == "" && code < 0 {
		return err
	}
	return &ProcessError{
		Err:             err,
		ExitCode:        code,
		Stderr:          stderrText,
		StderrTruncated: truncated,
	}
}
