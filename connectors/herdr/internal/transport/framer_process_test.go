package transport

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// errReader returns a fixed error after optional prefix bytes.
type errReader struct {
	// prefix holds bytes returned before err.
	prefix []byte
	// err is returned once prefix is exhausted.
	err error
}

// Read serves remaining prefix bytes and then returns err.
func (e *errReader) Read(p []byte) (int, error) {
	if len(e.prefix) > 0 {
		n := copy(p, e.prefix)
		e.prefix = e.prefix[n:]
		return n, nil
	}
	return 0, e.err
}

// TestTransportFramerAndProcessEdgePaths tests framer default limits,
// readBoundedLine buffer-full and error paths, Content-Length header edge
// cases, StartProcess pipe failures, and ProcessConn shutdown/wrapError paths.
func TestTransportFramerAndProcessEdgePaths(t *testing.T) {
	t.Parallel()

	t.Run("framer_default_max_bytes", func(t *testing.T) {
		t.Parallel()
		lf := NewLineFramer()
		var buf bytes.Buffer
		if err := lf.WriteMessage(&buf, []byte(`{"ok":true}`), 0); err != nil {
			t.Fatalf("lineFramer.WriteMessage(0): %v", err)
		}
		got, err := lf.ReadMessage(bufio.NewReader(&buf), 0)
		if err != nil || string(got) != `{"ok":true}` {
			t.Fatalf("lineFramer.ReadMessage(0) = %q, err = %v", string(got), err)
		}

		cf := NewContentLengthFramer()
		buf.Reset()
		if wErr := cf.WriteMessage(&buf, []byte(`{"ok":true}`), 0); wErr != nil {
			t.Fatalf("contentLengthFramer.WriteMessage(0): %v", wErr)
		}
		got, err = cf.ReadMessage(bufio.NewReader(&buf), 0)
		if err != nil || string(got) != `{"ok":true}` {
			t.Fatalf("contentLengthFramer.ReadMessage(0) = %q, err = %v", string(got), err)
		}
	})

	t.Run("readBoundedLine_buffer_full_and_errors", func(t *testing.T) {
		t.Parallel()
		// Multi-fragment line succeeding within limit using a 16-byte bufio buffer.
		line := strings.Repeat("a", 40) + "\n"
		r := bufio.NewReaderSize(strings.NewReader(line), 16)
		got, err := readBoundedLine(r, 50)
		if err != nil || len(got) != 40 {
			t.Fatalf("readBoundedLine multi-fragment = len %d, err = %v", len(got), err)
		}

		// Multi-fragment line exceeding limit during ErrBufferFull.
		r = bufio.NewReaderSize(strings.NewReader(strings.Repeat("b", 60)+"\n"), 16)
		if _, err := readBoundedLine(r, 20); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("readBoundedLine overflow in ErrBufferFull = %v, want ErrMessageTooLarge", err)
		}

		// Reader returning a non-EOF I/O error.
		boom := errors.New("disk read failed")
		r = bufio.NewReader(&errReader{err: boom})
		if _, err := readBoundedLine(r, 64); !errors.Is(err, boom) {
			t.Fatalf("readBoundedLine io err = %v, want boom", err)
		}

		// Exact maxBytes+1 non-\r payload (passes limit=maxBytes+1, fails trimmed > maxBytes).
		r = bufio.NewReader(strings.NewReader("12345\n"))
		if _, err := readBoundedLine(r, 4); !errors.Is(err, ErrMessageTooLarge) {
			t.Fatalf("readBoundedLine len=maxBytes+1 = %v, want ErrMessageTooLarge", err)
		}

		// Bare CR followed by EOF returns io.EOF (len(trimmed)==0 on EOF).
		r = bufio.NewReader(strings.NewReader("\r"))
		if _, err := readBoundedLine(r, 16); !errors.Is(err, io.EOF) {
			t.Fatalf("readBoundedLine bare CR EOF = %v, want io.EOF", err)
		}
	})

	t.Run("contentLengthFramer_header_edge_cases", func(t *testing.T) {
		t.Parallel()
		cf := NewContentLengthFramer()

		// Leading blank line before header block is skipped.
		got, err := cf.ReadMessage(bufio.NewReader(strings.NewReader("\r\nContent-Length: 2\r\n\r\n{}")), 64)
		if err != nil || string(got) != "{}" {
			t.Fatalf("leading blank line = %q, err = %v", string(got), err)
		}

		// EOF after first header line returns io.ErrUnexpectedEOF.
		if _, err := cf.ReadMessage(bufio.NewReader(strings.NewReader("Content-Length: 2\r\n")), 64); !errors.Is(err, io.ErrUnexpectedEOF) {
			t.Fatalf("EOF mid-headers = %v, want ErrUnexpectedEOF", err)
		}

		// Single header line exceeding maxHeaderBytes returns ErrInvalidFrame.
		longHdr := "X-Pad: " + strings.Repeat("a", maxHeaderBytes+10) + "\r\n\r\n"
		if _, err := cf.ReadMessage(bufio.NewReader(strings.NewReader(longHdr)), 64); !errors.Is(err, ErrInvalidFrame) {
			t.Fatalf("oversized header line = %v, want ErrInvalidFrame", err)
		}

		// Underlying reader error while reading headers propagates.
		boom := errors.New("broken stream")
		if _, err := cf.ReadMessage(bufio.NewReader(&errReader{err: boom}), 64); !errors.Is(err, boom) {
			t.Fatalf("header read io err = %v, want boom", err)
		}

		// Total header bytes across multiple lines exceeding maxHeaderBytes.
		var sb strings.Builder
		chunk := "X-H: " + strings.Repeat("x", 1000) + "\r\n"
		for range 10 {
			sb.WriteString(chunk)
		}
		sb.WriteString("\r\n")
		if _, err := cf.ReadMessage(bufio.NewReader(strings.NewReader(sb.String())), 64); !errors.Is(err, ErrInvalidFrame) {
			t.Fatalf("total header bytes overflow = %v, want ErrInvalidFrame", err)
		}

		// Too many header lines (> maxHeaderLines).
		sb.Reset()
		for range maxHeaderLines + 2 {
			sb.WriteString("X-A: 1\r\n")
		}
		sb.WriteString("\r\n")
		if _, err := cf.ReadMessage(bufio.NewReader(strings.NewReader(sb.String())), 64); !errors.Is(err, ErrInvalidFrame) {
			t.Fatalf("too many header lines = %v, want ErrInvalidFrame", err)
		}
	})

	t.Run("startProcessWith_pipe_errors", func(t *testing.T) {
		t.Parallel()
		for failAt := 1; failAt <= 3; failAt++ {
			call := 0
			_, err := startProcessWith(context.Background(), ProcessConfig{Program: "true"}, func() (*os.File, *os.File, error) {
				call++
				if call == failAt {
					return nil, nil, errors.New("pipe failed")
				}
				return os.Pipe()
			})
			if err == nil || !strings.Contains(err.Error(), "pipe") {
				t.Fatalf("failAt=%d err = %v, want pipe error", failAt, err)
			}
		}
	})

	t.Run("processConn_close_signals_and_wrapError_no_stderr", func(t *testing.T) {
		t.Parallel()
		// Exercise intactWriteError, NewFramedConn defaults, ProcessError.Error,
		// StartProcess validation/start-failure, ProcessConn.WriteMessage error,
		// ProcessConn.Stderr, and Stage 3 force-kill path.
		iwErr := intactWriteError{err: ErrMessageTooLarge}
		if !iwErr.ConnectionIntact() || !errors.Is(iwErr, ErrMessageTooLarge) || iwErr.Error() == "" {
			t.Fatal("intactWriteError.ConnectionIntact(), Unwrap, or Error failed")
		}

		tb := newTailBuffer(4)
		_, _ = tb.Write([]byte("abcdef"))
		if got, trunc := tb.Snapshot(); got != "cdef" || !trunc {
			t.Fatalf("tailBuffer.Snapshot() = (%q, %v), want (cdef, true)", got, trunc)
		}
		tb2 := newTailBuffer(4)
		_, _ = tb2.Write([]byte("abc"))
		_, _ = tb2.Write([]byte("de"))
		if got, trunc := tb2.Snapshot(); got != "bcde" || !trunc {
			t.Fatalf("tailBuffer2.Snapshot() = (%q, %v), want (bcde, true)", got, trunc)
		}
		tbDef := newTailBuffer(0)
		_, _ = tbDef.Write([]byte("hi"))

		c1, c2 := net.Pipe()
		fc := NewFramedConn(c1, nil, 0)
		_ = fc.Close()
		_ = c2.Close()

		pe := &ProcessError{Err: io.EOF, ExitCode: 2, Stderr: "boom\n"}
		if got := pe.Error(); !strings.Contains(got, "exit 2") || !strings.Contains(got, "boom") {
			t.Fatalf("ProcessError.Error() = %q", got)
		}

		if _, err := StartProcess(context.Background(), ProcessConfig{}); !errors.Is(err, ErrInvalidConfig) {
			t.Fatalf("StartProcess(empty) = %v, want ErrInvalidConfig", err)
		}
		canceledCtx, cancelNow := context.WithCancel(context.Background())
		cancelNow()
		if _, err := StartProcess(canceledCtx, ProcessConfig{Program: "true"}); !errors.Is(err, context.Canceled) {
			t.Fatalf("StartProcess(canceled) = %v, want context.Canceled", err)
		}
		if _, err := StartProcess(context.Background(), ProcessConfig{
			Program: filepath.Join(t.TempDir(), "does-not-exist-bin"),
		}); err == nil {
			t.Fatal("StartProcess(missing binary) = nil, want error")
		}

		// Exercise WriteMessage error, Stderr(), and Stage 3 KILL path on ProcessConn.
		r3, w3, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe 3: %v", err)
		}
		r4, w4, err := os.Pipe()
		if err != nil {
			_ = r3.Close()
			_ = w3.Close()
			t.Fatalf("os.Pipe 4: %v", err)
		}
		_ = w4.Close()
		_ = w3.Close() // closed stdin triggers WriteMessage error
		waitDone3 := make(chan struct{})
		stderrDone3 := make(chan struct{})
		close(stderrDone3)
		_, cancel3 := context.WithCancel(context.Background())
		pc3 := &ProcessConn{
			cmd:         &exec.Cmd{},
			stdin:       w3,
			stdout:      r3,
			stderrRead:  r4,
			stderr:      newTailBuffer(64),
			framer:      NewLineFramer(),
			maxBytes:    1024,
			cancel:      cancel3,
			gracePeriod: time.Millisecond,
			waitDone:    waitDone3,
			stderrDone:  stderrDone3,
			exitCode:    -1,
			onGroupSignal: func(sig string) {
				if sig == "KILL" {
					close(waitDone3)
				}
			},
		}
		if wErr := pc3.WriteMessage([]byte(`{"ok":true}`)); wErr == nil {
			t.Fatal("WriteMessage on closed stdin = nil, want error")
		}
		if wErr := pc3.WriteMessage([]byte("bad\nline")); !errors.Is(wErr, ErrInvalidFrame) {
			t.Fatalf("WriteMessage intact error = %v, want ErrInvalidFrame", wErr)
		}
		_, _ = pc3.Stderr()
		if cErr := pc3.Close(); cErr != nil {
			t.Fatalf("pc3.Close() = %v", cErr)
		}

		// Exercise wrapError when stderr is empty and exitCode < 0.
		waitDone := make(chan struct{})
		close(waitDone)
		stderrDone := make(chan struct{})
		close(stderrDone)
		pc := &ProcessConn{
			cmd:        &exec.Cmd{},
			cancel:     func() {},
			stderr:     newTailBuffer(64),
			waitDone:   waitDone,
			stderrDone: stderrDone,
			exitCode:   -1,
		}
		baseErr := errors.New("plain io error")
		if got := pc.wrapError(baseErr); !errors.Is(got, baseErr) {
			t.Fatalf("wrapError(no stderr, code -1) = %v, want baseErr", got)
		}

		// Exercise sendTermGroup and sendKillGroup with onGroupSignal hook and pid=0.
		var signals []string
		pc.onGroupSignal = func(sig string) { signals = append(signals, sig) }
		pc.sendTermGroup()
		pc.sendKillGroup()
		if len(signals) != 2 || signals[0] != "TERM" || signals[1] != "KILL" {
			t.Fatalf("signals = %v, want [TERM KILL]", signals)
		}

		// Exercise Stage 2 (SIGTERM exit) and termWait <= 0 clamping (GracePeriod=1ns).
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		r2, w2, err := os.Pipe()
		if err != nil {
			_ = r.Close()
			_ = w.Close()
			t.Fatalf("os.Pipe 2: %v", err)
		}
		_ = w2.Close()
		waitDone2 := make(chan struct{})
		stderrDone2 := make(chan struct{})
		close(stderrDone2)
		_, cancel := context.WithCancel(context.Background())
		pc2 := &ProcessConn{
			cmd:         &exec.Cmd{},
			stdin:       w,
			stdout:      r,
			stderrRead:  r2,
			stderr:      newTailBuffer(64),
			cancel:      cancel,
			gracePeriod: time.Nanosecond,
			waitDone:    waitDone2,
			stderrDone:  stderrDone2,
			exitCode:    -1,
			onGroupSignal: func(sig string) {
				if sig == "TERM" {
					close(waitDone2)
				}
			},
		}
		if cErr := pc2.Close(); cErr != nil {
			t.Fatalf("pc2.Close() = %v", cErr)
		}
	})

	t.Run("dialUnixWith_verify_peer_error", func(t *testing.T) {
		t.Parallel()
		if runtime.GOOS == "windows" {
			t.Skip("unix socket test skipped on windows")
		}
		dir, err := os.MkdirTemp("/tmp", "trn-*") //nolint:usetesting // macOS 104-byte Unix socket limit.
		if err != nil {
			t.Fatalf("MkdirTemp: %v", err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
		sock := filepath.Join(dir, "s.sock")
		var lc net.ListenConfig
		ln, err := lc.Listen(context.Background(), "unix", sock)
		if err != nil {
			t.Fatalf("listen: %v", err)
		}
		t.Cleanup(func() { _ = ln.Close() })

		_, err = dialUnixWith(
			context.Background(),
			UnixConfig{Path: sock, VerifyOwner: true},
			func(net.Conn) error { return ErrSocketOwnerMismatch },
		)
		if !errors.Is(err, ErrSocketOwnerMismatch) {
			t.Fatalf("dialUnixWith peer verify fail = %v, want ErrSocketOwnerMismatch", err)
		}
	})
}
