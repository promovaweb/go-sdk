package herdrcore_test

import (
	"errors"
	"path/filepath"
	"testing"

	herdrcore "github.com/promovaweb/go-sdk/connectors/herdr"
)

// TestNewClientFromEnv verifies environment variable parsing and error handling
// with an isolated environment.
func TestNewClientFromEnv(t *testing.T) {
	clearHerdrEnv(t)

	sock := filepath.Join(shortSocketDir(t), "custom.sock")
	assertNotRealSocket(t, sock)

	t.Setenv("HC_SOCKET", sock)
	t.Setenv("HC_SESSION", "scratch")
	t.Setenv("HERDRCORE_TIMEOUT", "15s")

	c, err := herdrcore.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv() error = %v", err)
	}
	_ = c.Close()

	// Invalid duration must return ErrInvalidParams.
	t.Setenv("HERDRCORE_TIMEOUT", "not-a-duration")
	if _, err := herdrcore.NewClientFromEnv(); !errors.Is(err, herdrcore.ErrInvalidParams) {
		t.Fatalf("NewClientFromEnv(bad timeout) error = %v, want ErrInvalidParams", err)
	}
}

// TestNewClientFromEnvHCPath verifies HERDRCORE_HC_PATH selects hc connect
// mode when HC_SOCKET is unset.
func TestNewClientFromEnvHCPath(t *testing.T) {
	clearHerdrEnv(t)
	t.Setenv("HERDRCORE_HC_PATH", "/custom/bin/hc")

	c, err := herdrcore.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv(HERDRCORE_HC_PATH) error = %v", err)
	}
	_ = c.Close()
}
