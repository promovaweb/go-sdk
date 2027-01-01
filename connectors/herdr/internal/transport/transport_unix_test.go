//go:build unix

package transport

import (
	"bytes"
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestDialUnixRoundTrip proves that DialUnix exchanges framed messages over a
// temporary Unix socket with both NDJSON and Content-Length framers.
func TestDialUnixRoundTrip(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		framer Framer
	}{
		{name: "line", framer: NewLineFramer()},
		{name: "content-length", framer: NewContentLengthFramer()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sock := filepath.Join(shortTempDir(t), "s.sock")
			var lc net.ListenConfig
			ln, err := lc.Listen(t.Context(), "unix", sock)
			if err != nil {
				t.Fatalf("Listen: %v", err)
			}
			t.Cleanup(func() { _ = ln.Close() })

			done := make(chan struct{})
			go func() {
				defer close(done)
				srv, acceptErr := ln.Accept()
				if acceptErr != nil {
					return
				}
				defer func() { _ = srv.Close() }()
				fc := NewFramedConn(srv, tc.framer, 4096)
				msg, readErr := fc.ReadMessage()
				if readErr != nil {
					return
				}
				_ = fc.WriteMessage(msg)
			}()

			conn, err := DialUnix(t.Context(), UnixConfig{
				Path:            sock,
				Framer:          tc.framer,
				MaxMessageBytes: 4096,
				VerifyOwner:     true,
			})
			if err != nil {
				t.Fatalf("DialUnix: %v", err)
			}
			defer func() { _ = conn.Close() }()

			want := []byte(`{"ping":1}`)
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
			_ = conn.Close()
			<-done
		})
	}
}

// TestDialUnixErrors proves that DialUnix distinguishes empty path, path too
// long, canceled context, missing socket, stale socket, permission denied, and
// unsafe world-writable socket permissions.
func TestDialUnixErrors(t *testing.T) {
	t.Parallel()

	if _, err := DialUnix(t.Context(), UnixConfig{}); !errors.Is(err, ErrInvalidConfig) {
		t.Fatalf("empty path err = %v, want ErrInvalidConfig", err)
	}

	longPath := filepath.Join(shortTempDir(t), strings.Repeat("a", 120)+".sock")
	if _, err := DialUnix(t.Context(), UnixConfig{Path: longPath}); !errors.Is(err, ErrSocketPathTooLong) {
		t.Fatalf("long path err = %v, want ErrSocketPathTooLong", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := DialUnix(ctx, UnixConfig{Path: filepath.Join(shortTempDir(t), "c.sock")}); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled ctx err = %v, want context.Canceled", err)
	}

	missing := filepath.Join(shortTempDir(t), "missing.sock")
	if _, err := DialUnix(t.Context(), UnixConfig{Path: missing}); !errors.Is(err, ErrSocketNotFound) {
		t.Fatalf("missing socket err = %v, want ErrSocketNotFound", err)
	}

	// Stale socket: bind a raw AF_UNIX fd and close it without unlinking so
	// the socket inode remains on disk with no listening process.
	stale := filepath.Join(shortTempDir(t), "stale.sock")
	fd, err := syscall.Socket(syscall.AF_UNIX, syscall.SOCK_STREAM, 0)
	if err != nil {
		t.Fatalf("syscall.Socket: %v", err)
	}
	if bindErr := syscall.Bind(fd, &syscall.SockaddrUnix{Name: stale}); bindErr != nil {
		_ = syscall.Close(fd)
		t.Fatalf("syscall.Bind: %v", bindErr)
	}
	_ = syscall.Close(fd)
	if _, dialErr := DialUnix(t.Context(), UnixConfig{Path: stale}); !errors.Is(dialErr, ErrSocketNotListening) {
		t.Fatalf("stale socket err = %v, want ErrSocketNotListening", dialErr)
	}

	// World-writable socket rejected when VerifyOwner is true.
	worldSock := filepath.Join(shortTempDir(t), "world.sock")
	var lc net.ListenConfig
	wln, err := lc.Listen(t.Context(), "unix", worldSock)
	if err != nil {
		t.Fatalf("Listen worldSock: %v", err)
	}
	t.Cleanup(func() { _ = wln.Close() })
	if err := os.Chmod(worldSock, 0o666); err != nil {
		t.Fatalf("Chmod worldSock: %v", err)
	}
	if _, err := DialUnix(t.Context(), UnixConfig{Path: worldSock, VerifyOwner: true}); !errors.Is(err, ErrSocketOwnerMismatch) {
		t.Fatalf("world-writable socket err = %v, want ErrSocketOwnerMismatch", err)
	}

	// Permission denied (skip when running as root).
	if os.Geteuid() != 0 {
		noPermDir := filepath.Join(shortTempDir(t), "noperm")
		if err := os.Mkdir(noPermDir, 0o700); err != nil {
			t.Fatalf("Mkdir: %v", err)
		}
		noPermSock := filepath.Join(noPermDir, "p.sock")
		pln, err := lc.Listen(t.Context(), "unix", noPermSock)
		if err != nil {
			t.Fatalf("Listen noPermSock: %v", err)
		}
		t.Cleanup(func() {
			_ = os.Chmod(noPermDir, 0o700)
			_ = pln.Close()
		})
		if err := os.Chmod(noPermSock, 0o000); err != nil {
			t.Fatalf("Chmod noPermSock: %v", err)
		}
		if _, err := DialUnix(t.Context(), UnixConfig{Path: noPermSock}); !errors.Is(err, ErrSocketPermission) {
			t.Fatalf("no-perm socket err = %v, want ErrSocketPermission", err)
		}
	}
}

// TestStartProcessStagedShutdownKillsGroup proves that Close terminates a
// stubborn child and its grandchild via the process group without leaving
// either process alive.
func TestStartProcessStagedShutdownKillsGroup(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	pidFile := filepath.Join(shortTempDir(t), "grandchild.pid")
	conn, err := StartProcess(t.Context(), ProcessConfig{
		Program: exe,
		Args:    []string{"-test.run=^TestTransportHelperProcess$"},
		Env: []string{
			helperEnvKey + "=1",
			"HELPER_MODE=ignore-eof-with-grandchild",
			"HELPER_GRANDCHILD_PID_FILE=" + pidFile,
		},
		GracePeriod: 50 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}

	// Wait for readiness message so the grandchild is running.
	if _, readErr := conn.ReadMessage(); readErr != nil {
		t.Fatalf("ReadMessage(ready): %v", readErr)
	}

	pidBytes, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("ReadFile(pidFile): %v", err)
	}
	grandchildPID, err := strconv.Atoi(strings.TrimSpace(string(pidBytes)))
	if err != nil || grandchildPID <= 0 {
		t.Fatalf("invalid grandchild pid %q: %v", string(pidBytes), err)
	}

	if err := conn.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	// Confirm the grandchild was killed with the process group.
	waitPIDGone(t, grandchildPID)
}

// TestStartProcessCleanExitKillsGrandchild proves that even when the child
// exits cleanly with status 0 upon stdin EOF, Close still kills any background
// grandchild left in the process group.
func TestStartProcessCleanExitKillsGrandchild(t *testing.T) {
	t.Parallel()
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	pidFile := filepath.Join(shortTempDir(t), "clean-gc.pid")
	conn, err := StartProcess(t.Context(), ProcessConfig{
		Program: exe,
		Args:    []string{"-test.run=^TestTransportHelperProcess$"},
		Env: []string{
			helperEnvKey + "=1",
			"HELPER_MODE=clean-exit-with-grandchild",
			"HELPER_GRANDCHILD_PID_FILE=" + pidFile,
		},
		GracePeriod: 200 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("StartProcess: %v", err)
	}

	if _, readErr := conn.ReadMessage(); readErr != nil {
		t.Fatalf("ReadMessage(ready): %v", readErr)
	}
	pidBytes, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatalf("ReadFile(pidFile): %v", err)
	}
	grandchildPID, err := strconv.Atoi(strings.TrimSpace(string(pidBytes)))
	if err != nil || grandchildPID <= 0 {
		t.Fatalf("invalid grandchild pid %q: %v", string(pidBytes), err)
	}

	if closeErr := conn.Close(); closeErr != nil {
		t.Fatalf("Close: %v", closeErr)
	}
	waitPIDGone(t, grandchildPID)
}

// TestCheckSocketOwnerRejectsUnsafe proves that CheckSocketOwner rejects
// regular files, symlinks, and sockets inside world-writable directories
// without the sticky bit, while accepting sticky-bit directories owned by the
// current user.
func TestCheckSocketOwnerRejectsUnsafe(t *testing.T) {
	t.Parallel()
	base := shortTempDir(t)

	// Regular file must be rejected.
	regFile := filepath.Join(base, "regular")
	if err := os.WriteFile(regFile, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := CheckSocketOwner(regFile); !errors.Is(err, ErrSocketOwnerMismatch) {
		t.Fatalf("regular file err = %v, want ErrSocketOwnerMismatch", err)
	}

	// Real socket in private dir.
	realSock := filepath.Join(base, "real.sock")
	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "unix", realSock)
	if err != nil {
		t.Fatalf("Listen: %v", err)
	}
	t.Cleanup(func() { _ = ln.Close() })

	// Symlink to real socket must be rejected.
	symSock := filepath.Join(base, "link.sock")
	if symErr := os.Symlink(realSock, symSock); symErr != nil {
		t.Fatalf("Symlink: %v", symErr)
	}
	if symCheckErr := CheckSocketOwner(symSock); !errors.Is(symCheckErr, ErrSocketOwnerMismatch) {
		t.Fatalf("symlink err = %v, want ErrSocketOwnerMismatch", symCheckErr)
	}

	// World-writable directory without sticky bit must be rejected.
	openDir := filepath.Join(base, "open")
	if mkErr := os.Mkdir(openDir, 0o700); mkErr != nil {
		t.Fatalf("Mkdir open: %v", mkErr)
	}
	if chErr := os.Chmod(openDir, 0o777); chErr != nil {
		t.Fatalf("Chmod open: %v", chErr)
	}
	openSock := filepath.Join(openDir, "o.sock")
	oln, oerr := lc.Listen(t.Context(), "unix", openSock)
	if oerr != nil {
		t.Fatalf("Listen openSock: %v", oerr)
	}
	t.Cleanup(func() { _ = oln.Close() })
	if openErr := CheckSocketOwner(openSock); !errors.Is(openErr, ErrSocketOwnerMismatch) {
		t.Fatalf("world-writable dir err = %v, want ErrSocketOwnerMismatch", openErr)
	}

	// World-writable directory WITH sticky bit owned by current user is allowed.
	if stErr := os.Chmod(openDir, os.ModeSticky|0o777); stErr != nil {
		t.Fatalf("Chmod sticky: %v", stErr)
	}
	if okErr := CheckSocketOwner(openSock); okErr != nil {
		t.Fatalf("sticky dir err = %v, want nil", okErr)
	}

	// Group-writable directory without sticky bit (0770) must be rejected.
	if grpErr := os.Chmod(openDir, 0o770); grpErr != nil {
		t.Fatalf("Chmod 0770: %v", grpErr)
	}
	if grpCheckErr := CheckSocketOwner(openSock); !errors.Is(grpCheckErr, ErrSocketOwnerMismatch) {
		t.Fatalf("group-writable dir err = %v, want ErrSocketOwnerMismatch", grpCheckErr)
	}

	// Group-writable directory WITH sticky bit owned by current user is allowed.
	if grpStErr := os.Chmod(openDir, os.ModeSticky|0o770); grpStErr != nil {
		t.Fatalf("Chmod sticky 0770: %v", grpStErr)
	}
	if grpOkErr := CheckSocketOwner(openSock); grpOkErr != nil {
		t.Fatalf("sticky group-writable dir err = %v, want nil", grpOkErr)
	}
}

// waitPIDGone polls until pid no longer exists or fails the test after 1 s.
func waitPIDGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(time.Second)
	for {
		err := syscall.Kill(pid, 0)
		if errors.Is(err, syscall.ESRCH) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("pid %d still alive after Close", pid)
		}
		time.Sleep(10 * time.Millisecond)
	}
}
