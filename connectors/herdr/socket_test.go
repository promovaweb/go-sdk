package herdrcore_test

import (
	"errors"
	"path/filepath"
	"runtime"
	"testing"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestResolveSocketPath verifies HC_SOCKET, HC_SESSION, and XDG_RUNTIME_DIR
// resolution order without ever resolving the host's real socket.
func TestResolveSocketPath(t *testing.T) {
	if runtime.GOOS == "windows" {
		clearHerdrEnv(t)
		if _, err := herdrcore.ResolveSocketPath("default"); !errors.Is(err, herdrcore.ErrUnsupportedPlatform) {
			t.Fatalf("Windows ResolveSocketPath() error = %v, want ErrUnsupportedPlatform", err)
		}
		return
	}

	t.Run("hc_socket_override", func(t *testing.T) {
		clearHerdrEnv(t)
		want := filepath.Join(shortSocketDir(t), "override.sock")
		t.Setenv("HC_SOCKET", want)
		got, err := herdrcore.ResolveSocketPath("")
		if err != nil {
			t.Fatalf("ResolveSocketPath() error = %v", err)
		}
		assertNotRealSocket(t, got)
		if got != want {
			t.Fatalf("ResolveSocketPath() = %q, want %q", got, want)
		}
	})

	t.Run("xdg_runtime_and_session", func(t *testing.T) {
		clearHerdrEnv(t)
		rt := shortSocketDir(t)
		t.Setenv("XDG_RUNTIME_DIR", rt)
		t.Setenv("HC_SESSION", "ci")

		got, err := herdrcore.ResolveSocketPath("")
		if err != nil {
			t.Fatalf("ResolveSocketPath() error = %v", err)
		}
		assertNotRealSocket(t, got)
		want := filepath.Join(rt, "herdr-core", "ci.sock")
		if got != want {
			t.Fatalf("ResolveSocketPath() = %q, want %q", got, want)
		}
	})

	t.Run("invalid_session_rejected", func(t *testing.T) {
		clearHerdrEnv(t)
		if _, err := herdrcore.ResolveSocketPath("../escape"); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("ResolveSocketPath(invalid) error = %v, want ErrInvalidParams", err)
		}
		if _, err := herdrcore.ResolveSocketPath("bad session"); !errors.Is(err, herdrcore.ErrInvalidParams) {
			t.Fatalf("ResolveSocketPath(space) error = %v, want ErrInvalidParams", err)
		}
	})
}
