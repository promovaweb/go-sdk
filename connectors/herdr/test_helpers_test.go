package herdrcore_test

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
)

// realSocketSnapshot captures the real host's HC_SOCKET and default runtime
// socket at test binary startup so tests can assert they never touch it.
var realSocketSnapshot = func() []string {
	var paths []string
	if s := strings.TrimSpace(os.Getenv("HC_SOCKET")); s != "" {
		paths = append(paths, filepath.Clean(s))
	}
	if rt := strings.TrimSpace(os.Getenv("XDG_RUNTIME_DIR")); rt != "" {
		paths = append(paths, filepath.Clean(filepath.Join(rt, "herdr-core", "default.sock")))
	}
	paths = append(paths, filepath.Clean(filepath.Join("/run/user", strconv.Itoa(os.Getuid()), "herdr-core", "default.sock")))
	return paths
}()

// clearHerdrEnv clears HC_SESSION, HC_SOCKET, HC_TERMINAL_ID, XDG_RUNTIME_DIR,
// XDG_STATE_HOME, HERDRCORE_TIMEOUT, and HERDRCORE_HC_PATH for the duration of
// the test so no test ever resolves or connects to the host's real herdr-core.
func clearHerdrEnv(t testing.TB) {
	t.Helper()
	for _, key := range []string{
		"HC_SESSION",
		"HC_SOCKET",
		"HC_TERMINAL_ID",
		"XDG_RUNTIME_DIR",
		"XDG_STATE_HOME",
		"HERDRCORE_TIMEOUT",
		"HERDRCORE_HC_PATH",
	} {
		t.Setenv(key, "")
	}
}

// assertNotRealSocket fails the test if path points to any known real host
// herdr-core socket.
func assertNotRealSocket(t testing.TB, path string) {
	t.Helper()
	cleaned := filepath.Clean(path)
	for _, forbidden := range realSocketSnapshot {
		if cleaned == forbidden {
			t.Fatalf("resolved socket path %q matches real host herdr-core socket", path)
		}
	}
}

// shortSocketDir creates a short temporary directory under /tmp suitable for
// Unix domain socket paths without exceeding macOS's 104-byte sockaddr_un limit
// even when TMPDIR is long.
func shortSocketDir(t testing.TB) string {
	t.Helper()
	base := "/tmp"
	if runtime.GOOS == "windows" {
		base = ""
	}
	dir, err := os.MkdirTemp(base, "hc-*") //nolint:usetesting // t.TempDir() exceeds macOS 104-byte Unix socket path limit.
	if err != nil {
		t.Fatalf("create short socket temp dir: %v", err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	return dir
}
