//go:build unix

package herdrcore

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
)

// TestSocketUnixHelpers covers probeUnixSocket, dialRawUnix,
// translateRawUnixDialError, and resolveDefaultSocketPath branches.
func TestSocketUnixHelpers(t *testing.T) {
	t.Run("probe_and_dial_raw_unix", func(t *testing.T) {
		t.Parallel()
		// Empty path and canceled context return false / errors.
		if probeUnixSocket(context.Background(), "") {
			t.Fatal("probeUnixSocket('') = true, want false")
		}
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if probeUnixSocket(canceled, "/tmp/never.sock") {
			t.Fatal("probeUnixSocket(canceled) = true, want false")
		}

		// Missing socket returns false on probe and ErrCoreNotRunning on dial.
		dir, err := os.MkdirTemp("/tmp", "hcu-*") //nolint:usetesting // t.TempDir() exceeds macOS 104-byte Unix socket path limit.
		if err != nil {
			t.Fatalf("MkdirTemp: %v", err)
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })

		missing := filepath.Join(dir, "missing.sock")
		if probeUnixSocket(context.Background(), missing) {
			t.Fatal("probeUnixSocket(missing) = true, want false")
		}

		if _, dErr := dialRawUnix(context.Background(), "", false); !errors.Is(dErr, ErrInvalidParams) {
			t.Fatalf("dialRawUnix(empty) = %v, want ErrInvalidParams", dErr)
		}
		tooLong := "/" + strings.Repeat("a", 200) + ".sock"
		if _, dErr := dialRawUnix(context.Background(), tooLong, false); !errors.Is(dErr, ErrSocketPathTooLong) {
			t.Fatalf("dialRawUnix(tooLong) = %v, want ErrSocketPathTooLong", dErr)
		}
		if _, dErr := dialRawUnix(canceled, missing, false); !errors.Is(dErr, context.Canceled) {
			t.Fatalf("dialRawUnix(canceled) = %v, want context.Canceled", dErr)
		}
		if _, dErr := dialRawUnix(context.Background(), missing, true); !errors.Is(dErr, ErrCoreNotRunning) {
			t.Fatalf("dialRawUnix(missing, verifyOwner=true) = %v, want ErrCoreNotRunning", dErr)
		}

		// Live listener succeeds on probeUnixSocket and dialRawUnix.
		sock := filepath.Join(dir, "ok.sock")
		ln, err := (&net.ListenConfig{}).Listen(context.Background(), "unix", sock)
		if err != nil {
			t.Fatalf("Listen(unix): %v", err)
		}
		defer func() { _ = ln.Close() }()
		go func() {
			for {
				conn, aErr := ln.Accept()
				if aErr != nil {
					return
				}
				_ = conn.Close()
			}
		}()

		if !probeUnixSocket(context.Background(), sock) {
			t.Fatal("probeUnixSocket(live) = false, want true")
		}
		conn, err := dialRawUnix(context.Background(), sock, false)
		if err != nil {
			t.Fatalf("dialRawUnix(live) error = %v", err)
		}
		_ = conn.Close()
	})

	t.Run("translate_raw_unix_dial_errors", func(t *testing.T) {
		t.Parallel()
		if err := translateRawUnixDialError("/tmp/x.sock", os.ErrNotExist); !errors.Is(err, ErrCoreNotRunning) {
			t.Fatalf("ErrNotExist -> %v, want ErrCoreNotRunning", err)
		}
		if err := translateRawUnixDialError("/tmp/x.sock", syscall.EACCES); !errors.Is(err, ErrSocketPermission) {
			t.Fatalf("EACCES -> %v, want ErrSocketPermission", err)
		}
		other := errors.New("weird")
		if err := translateRawUnixDialError("/tmp/x.sock", other); !errors.Is(err, other) {
			t.Fatalf("other -> %v, want wrapped other", err)
		}
	})

	t.Run("resolve_default_socket_path_without_xdg_runtime", func(t *testing.T) {
		t.Setenv(envXDGRuntimeDir, "")
		t.Setenv("HC_SOCKET", "")
		got, err := resolveDefaultSocketPath("ci")
		if err != nil || !strings.HasSuffix(got, filepath.Join("herdr-core", "ci.sock")) && !strings.HasSuffix(got, filepath.Join("herdr-core", "ci", "ci.sock")) {
			t.Fatalf("resolveDefaultSocketPath(ci) = (%q, %v)", got, err)
		}

		// When /run/user/<uid> does not exist, falls back to stateDirForSession.
		stateBase := t.TempDir()
		t.Setenv(envXDGStateHome, stateBase)
		gotState, err := resolveDefaultSocketPathWith("ci", func(string) (os.FileInfo, error) {
			return nil, os.ErrNotExist
		})
		wantState := filepath.Join(stateBase, "herdr-core", "ci", "ci.sock")
		if err != nil || gotState != wantState {
			t.Fatalf("resolveDefaultSocketPathWith(missing /run/user) = (%q, %v), want %q", gotState, err, wantState)
		}

		// When stateDirForSession also fails (HOME empty), returns the error.
		t.Setenv(envXDGStateHome, "")
		t.Setenv("HOME", "")
		if _, err := resolveDefaultSocketPathWith("ci", func(string) (os.FileInfo, error) {
			return nil, os.ErrNotExist
		}); err == nil {
			t.Fatal("resolveDefaultSocketPathWith(no HOME) should fail")
		}
	})
}
