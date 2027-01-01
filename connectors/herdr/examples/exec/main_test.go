package main

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestRunMissingCore verifies the exec example returns ErrCoreNotRunning
// cleanly when pointing at a nonexistent temporary socket without executing
// any real command or touching a real herdr-core instance.
func TestRunMissingCore(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix socket test skipped on Windows")
	}
	base := "/tmp"
	if runtime.GOOS == "windows" {
		base = ""
	}
	dir, err := os.MkdirTemp(base, "hc-*") //nolint:usetesting // t.TempDir() exceeds macOS 104-byte Unix socket path limit.
	if err != nil {
		t.Fatalf("create short socket temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	t.Setenv("HC_SESSION", "")
	t.Setenv("HC_TERMINAL_ID", "")
	t.Setenv("XDG_RUNTIME_DIR", "")
	t.Setenv("HC_SOCKET", filepath.Join(dir, "missing.sock"))

	if err := run(context.Background(), []string{"uname", "-a"}); !errors.Is(err, herdrcore.ErrCoreNotRunning) {
		t.Fatalf("run() error = %v, want ErrCoreNotRunning", err)
	}
}
