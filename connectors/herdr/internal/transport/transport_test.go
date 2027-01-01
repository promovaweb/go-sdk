package transport

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// helperEnvKey triggers the in-binary child process helper when set to "1".
const helperEnvKey = "GO_TRANSPORT_TEST_HELPER"

// TestTransportHelperProcess acts as a fake child process when invoked by
// StartProcess tests. It is a no-op during normal test runs.
func TestTransportHelperProcess(t *testing.T) {
	if os.Getenv(helperEnvKey) != "1" {
		return
	}
	mode := os.Getenv("HELPER_MODE")
	switch mode {
	case "echo-line":
		runHelperEcho(NewLineFramer())
	case "echo-cl":
		runHelperEcho(NewContentLengthFramer())
	case "stderr-exit":
		for i := range 200 {
			fmt.Fprintf(os.Stderr, "noise-line-%04d\n", i)
		}
		fmt.Fprint(os.Stderr, "FINAL-STDERR-MARKER\n")
		os.Exit(2)
	case "burst-200-exit":
		for i := range 200 {
			fmt.Fprintf(os.Stdout, `{"seq":%d}`+"\n", i)
		}
		os.Exit(0)
	case "clean-exit-with-grandchild":
		pidFile := os.Getenv("HELPER_GRANDCHILD_PID_FILE")
		// #nosec G204 -- test helper runs itself.
		sub := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestTransportHelperProcess$")
		sub.Env = []string{helperEnvKey + "=1", "HELPER_MODE=sleep"}
		// Redirect grandchild stdio to /dev/null so parent can exit cleanly.
		devNull, _ := os.OpenFile(os.DevNull, os.O_RDWR, 0)
		if devNull != nil {
			sub.Stdin = devNull
			sub.Stdout = devNull
			sub.Stderr = devNull
		}
		if err := sub.Start(); err == nil && pidFile != "" {
			_ = os.WriteFile(pidFile, []byte(strconv.Itoa(sub.Process.Pid)), 0o600)
		}
		_, _ = os.Stdout.Write([]byte(`{"ready":true}` + "\n"))
		// Wait for stdin EOF, then exit cleanly with code 0 while grandchild sleeps.
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(0)
	case "ignore-eof-with-grandchild":
		// Spawn a grandchild that sleeps and keeps stdout/stderr open.
		pidFile := os.Getenv("HELPER_GRANDCHILD_PID_FILE")
		// #nosec G204 -- test helper runs itself.
		sub := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestTransportHelperProcess$")
		sub.Env = []string{helperEnvKey + "=1", "HELPER_MODE=sleep"}
		sub.Stdout = os.Stdout
		sub.Stderr = os.Stderr
		if err := sub.Start(); err == nil && pidFile != "" {
			_ = os.WriteFile(pidFile, []byte(strconv.Itoa(sub.Process.Pid)), 0o600)
		}
		// Signal readiness to parent.
		_, _ = os.Stdout.Write([]byte(`{"ready":true}` + "\n"))
		// Ignore stdin EOF and stay alive until killed.
		_, _ = io.Copy(io.Discard, os.Stdin)
		select {}
	case "sleep":
		time.Sleep(30 * time.Second)
	}
	os.Exit(0)
}

// runHelperEcho echoes framed messages from stdin back to stdout until EOF.
func runHelperEcho(framer Framer) {
	r := bufio.NewReader(os.Stdin)
	for {
		msg, err := framer.ReadMessage(r, DefaultMaxMessageBytes)
		if err != nil {
			os.Exit(0)
		}
		if err := framer.WriteMessage(os.Stdout, msg, DefaultMaxMessageBytes); err != nil {
			os.Exit(1)
		}
	}
}

// shortTempDir creates a short temporary directory suitable for Unix domain
// sockets without exceeding macOS's 104-byte sockaddr_un path limit.
func shortTempDir(t testing.TB) string {
	t.Helper()
	base := "/tmp"
	if runtime.GOOS == "windows" {
		base = ""
	}
	dir, err := os.MkdirTemp(base, "trp-*") //nolint:usetesting // t.TempDir() exceeds macOS 104-byte Unix socket path limit.
	if err != nil {
		t.Fatalf("os.MkdirTemp: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}

// TestFramersRoundTrip proves that both LineFramer and ContentLengthFramer
// encode and decode multiple messages identically through the Framer interface.
func TestFramersRoundTrip(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		framer Framer
	}{
		{name: "line", framer: NewLineFramer()},
		{name: "content-length", framer: NewContentLengthFramer()},
	}
	msgs := [][]byte{
		[]byte(`{"jsonrpc":"2.0","id":1,"method":"ping"}`),
		[]byte(`{"jsonrpc":"2.0","id":2,"result":{"ok":true}}`),
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var buf bytes.Buffer
			for _, m := range msgs {
				if err := tc.framer.WriteMessage(&buf, m, 1024); err != nil {
					t.Fatalf("WriteMessage: %v", err)
				}
			}
			r := bufio.NewReader(&buf)
			for i, want := range msgs {
				got, err := tc.framer.ReadMessage(r, 1024)
				if err != nil {
					t.Fatalf("ReadMessage[%d]: %v", i, err)
				}
				if !bytes.Equal(got, want) {
					t.Fatalf("ReadMessage[%d] = %q, want %q", i, got, want)
				}
			}
			if _, err := tc.framer.ReadMessage(r, 1024); !errors.Is(err, io.EOF) {
				t.Fatalf("trailing ReadMessage err = %v, want io.EOF", err)
			}
		})
	}
}

// TestFramersLimitsAndErrors proves that both framers enforce maxBytes and
// reject malformed frames with ErrMessageTooLarge or ErrInvalidFrame.
func TestFramersLimitsAndErrors(t *testing.T) {
	t.Parallel()

	lf := NewLineFramer()
	if err := lf.WriteMessage(io.Discard, bytes.Repeat([]byte("a"), 20), 10); !errors.Is(err, ErrMessageTooLarge) {
		t.Fatalf("line write too large err = %v, want ErrMessageTooLarge", err)
	} else if ci, ok := err.(interface{ ConnectionIntact() bool }); !ok || !ci.ConnectionIntact() {
		t.Fatalf("line write too large must report ConnectionIntact() == true")
	}
	if err := lf.WriteMessage(io.Discard, []byte("a\nb"), 100); !errors.Is(err, ErrInvalidFrame) {
		t.Fatalf("line write embedded LF err = %v, want ErrInvalidFrame", err)
	} else if ci, ok := err.(interface{ ConnectionIntact() bool }); !ok || !ci.ConnectionIntact() {
		t.Fatalf("line write invalid frame must report ConnectionIntact() == true")
	}
	if _, err := lf.ReadMessage(bufio.NewReader(strings.NewReader(strings.Repeat("x", 50)+"\n")), 10); !errors.Is(err, ErrMessageTooLarge) {
		t.Fatalf("line read too large err = %v, want ErrMessageTooLarge", err)
	}
	if _, err := lf.ReadMessage(bufio.NewReader(strings.NewReader(`{"truncated":1`)), 100); !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Fatalf("line read without trailing LF err = %v, want io.ErrUnexpectedEOF", err)
	}
	// Empty lines and CRLF should be handled cleanly.
	got, err := lf.ReadMessage(bufio.NewReader(strings.NewReader("\r\n\n{\"a\":1}\r\n")), 100)
	if err != nil || string(got) != `{"a":1}` {
		t.Fatalf("line read CRLF = (%q, %v), want ({\"a\":1}, nil)", got, err)
	}

	clf := NewContentLengthFramer()
	if err := clf.WriteMessage(io.Discard, bytes.Repeat([]byte("a"), 20), 10); !errors.Is(err, ErrMessageTooLarge) {
		t.Fatalf("CL write too large err = %v, want ErrMessageTooLarge", err)
	} else if ci, ok := err.(interface{ ConnectionIntact() bool }); !ok || !ci.ConnectionIntact() {
		t.Fatalf("CL write too large must report ConnectionIntact() == true")
	}

	badInputs := []struct {
		name string
		in   string
		want error
	}{
		{name: "missing-cl", in: "Content-Type: application/json\r\n\r\n{}", want: ErrInvalidFrame},
		{name: "bad-cl", in: "Content-Length: abc\r\n\r\n", want: ErrInvalidFrame},
		{name: "neg-cl", in: "Content-Length: -5\r\n\r\n", want: ErrInvalidFrame},
		{name: "conflict-cl", in: "Content-Length: 2\r\nContent-Length: 3\r\n\r\n{}", want: ErrInvalidFrame},
		{name: "malformed-hdr", in: "NoColonHere\r\n\r\n", want: ErrInvalidFrame},
		{name: "too-large", in: "Content-Length: 500\r\n\r\n{}", want: ErrMessageTooLarge},
		{name: "empty-body", in: "Content-Length: 5\r\n\r\n", want: io.ErrUnexpectedEOF},
		{name: "truncated-body", in: "Content-Length: 10\r\n\r\nshort", want: io.ErrUnexpectedEOF},
	}
	for _, tc := range badInputs {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := clf.ReadMessage(bufio.NewReader(strings.NewReader(tc.in)), 64)
			if !errors.Is(err, tc.want) {
				t.Fatalf("ReadMessage(%q) err = %v, want %v", tc.name, err, tc.want)
			}
		})
	}
}

// TestStartProcessRoundTrip proves that StartProcess exchanges framed messages
// over stdin/stdout with both framers and exits cleanly when Close closes stdin.
func TestStartProcessRoundTrip(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}

	for _, tc := range []struct {
		name   string
		mode   string
		framer Framer
	}{
		{name: "line", mode: "echo-line", framer: NewLineFramer()},
		{name: "content-length", mode: "echo-cl", framer: NewContentLengthFramer()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			conn, err := StartProcess(t.Context(), ProcessConfig{
				Program: exe,
				Args:    []string{"-test.run=^TestTransportHelperProcess$"},
				Env:     []string{helperEnvKey + "=1", "HELPER_MODE=" + tc.mode},
				Framer:  tc.framer,
			})
			if err != nil {
				t.Fatalf("StartProcess: %v", err)
			}
			want := []byte(`{"method":"echo","id":1}`)
			if writeErr := conn.WriteMessage(want); writeErr != nil {
				t.Fatalf("WriteMessage: %v", writeErr)
			}
			got, err := conn.ReadMessage()
			if err != nil {
				t.Fatalf("ReadMessage: %v", err)
			}
			if !bytes.Equal(got, want) {
				t.Fatalf("got %q, want %q", got, want)
			}
			// Concurrent Close calls must be idempotent and fast.
			var wg sync.WaitGroup
			for range 4 {
				wg.Add(1)
				go func() {
					defer wg.Done()
					_ = conn.Close()
				}()
			}
			wg.Wait()
		})
	}
}

// TestStartProcessStderrTail proves that stderr is bounded to MaxStderrBytes,
// retains the trailing output, and is surfaced via ProcessError on early exit.
func TestStartProcessStderrTail(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	conn, err := StartProcess(t.Context(), ProcessConfig{
		Program:        exe,
		Args:           []string{"-test.run=^TestTransportHelperProcess$"},
		Env:            []string{helperEnvKey + "=1", "HELPER_MODE=stderr-exit"},
		MaxStderrBytes: 128,
	})
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer func() { _ = conn.Close() }()

	_, err = conn.ReadMessage()
	if err == nil {
		t.Fatal("ReadMessage succeeded, want error on child exit")
	}
	var perr *ProcessError
	if !errors.As(err, &perr) {
		t.Fatalf("err = %T (%v), want *ProcessError", err, err)
	}
	if !perr.StderrTruncated {
		t.Fatalf("StderrTruncated = false, want true")
	}
	if len(perr.Stderr) > 128 {
		t.Fatalf("len(Stderr) = %d, want <= 128", len(perr.Stderr))
	}
	if !strings.Contains(perr.Stderr, "FINAL-STDERR-MARKER") {
		t.Fatalf("Stderr = %q, missing FINAL-STDERR-MARKER", perr.Stderr)
	}
	if perr.ExitCode != 2 {
		t.Fatalf("ExitCode = %d, want 2", perr.ExitCode)
	}
}

// TestStartProcessNoLostTrailingMessages proves that all 200 messages written
// by a child process immediately before exiting are delivered without loss
// because stdout uses a dedicated os.Pipe not closed by cmd.Wait.
func TestStartProcessNoLostTrailingMessages(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	conn, err := StartProcess(t.Context(), ProcessConfig{
		Program: exe,
		Args:    []string{"-test.run=^TestTransportHelperProcess$"},
		Env:     []string{helperEnvKey + "=1", "HELPER_MODE=burst-200-exit"},
	})
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}
	defer func() { _ = conn.Close() }()

	for i := range 200 {
		msg, readErr := conn.ReadMessage()
		if readErr != nil {
			t.Fatalf("lost message at index %d: %v", i, readErr)
		}
		want := fmt.Sprintf(`{"seq":%d}`, i)
		if string(msg) != want {
			t.Fatalf("msg[%d] = %q, want %q", i, string(msg), want)
		}
	}
	if _, readErr := conn.ReadMessage(); !errors.Is(readErr, io.EOF) {
		t.Fatalf("trailing ReadMessage err = %v, want io.EOF", readErr)
	}
}

// TestCloseDoesNotSignalAfterChildExited proves that once the child process
// has already exited (and its process group was cleaned up by the wait
// goroutine), a later Close sends zero signals to -pid so a reused PID can
// never be hit.
func TestCloseDoesNotSignalAfterChildExited(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	conn, err := StartProcess(t.Context(), ProcessConfig{
		Program: exe,
		Args:    []string{"-test.run=^TestTransportHelperProcess$"},
		Env:     []string{helperEnvKey + "=1", "HELPER_MODE=burst-200-exit"},
	})
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}

	// Wait until the child has exited and the wait goroutine has finished.
	<-conn.waitDone

	// Install signal hook after waitDone: Close must not send any signal.
	signaled := false
	conn.onGroupSignal = func(string) {
		signaled = true
	}

	// Trailing messages already in stdout pipe are still readable before Close.
	if msg, readErr := conn.ReadMessage(); readErr != nil || string(msg) != `{"seq":0}` {
		t.Fatalf("first trailing message = (%q, %v), want ({\"seq\":0}, nil)", msg, readErr)
	}

	if closeErr := conn.Close(); closeErr != nil {
		t.Fatalf("Close: %v", closeErr)
	}
	if signaled {
		t.Fatal("Close sent a process-group signal after child had already exited")
	}
}

// FuzzLineFramerRead fuzzes NewLineFramer().ReadMessage to ensure arbitrary
// byte streams never panic, allocate past maxBytes, or loop forever.
func FuzzLineFramerRead(f *testing.F) {
	f.Add([]byte("{\"jsonrpc\":\"2.0\",\"id\":1}\n"))
	f.Add([]byte("\r\n\n{\"a\":1}\r\n{\"b\":2}"))
	f.Add([]byte(""))
	f.Add(bytes.Repeat([]byte("x"), 200))

	framer := NewLineFramer()
	f.Fuzz(func(t *testing.T, data []byte) {
		r := bufio.NewReader(bytes.NewReader(data))
		const limit = 128
		for range 32 {
			msg, err := framer.ReadMessage(r, limit)
			if err != nil {
				return
			}
			if len(msg) > limit {
				t.Fatalf("ReadMessage returned %d bytes, limit %d", len(msg), limit)
			}
		}
	})
}

// FuzzContentLengthFramerRead fuzzes NewContentLengthFramer().ReadMessage to
// ensure arbitrary byte streams never panic, allocate past maxBytes, or hang.
func FuzzContentLengthFramerRead(f *testing.F) {
	f.Add([]byte("Content-Length: 2\r\n\r\n{}"))
	f.Add([]byte("Content-Type: application/json\r\nContent-Length: 5\r\n\r\nhello"))
	f.Add([]byte("Content-Length: -1\r\n\r\n"))
	f.Add([]byte("Content-Length: 999999999\r\n\r\n"))
	f.Add([]byte("BadHeader\r\n\r\n"))

	framer := NewContentLengthFramer()
	f.Fuzz(func(t *testing.T, data []byte) {
		r := bufio.NewReader(bytes.NewReader(data))
		const limit = 128
		for range 32 {
			msg, err := framer.ReadMessage(r, limit)
			if err != nil {
				return
			}
			if len(msg) > limit {
				t.Fatalf("ReadMessage returned %d bytes, limit %d", len(msg), limit)
			}
		}
	})
}
