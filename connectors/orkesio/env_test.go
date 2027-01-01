package orkesio

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// TestNewClientFromEnv verifies loading client settings from environment variables.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv(envBaseURL, "https://example.orkesio.dev")
	t.Setenv(envToken, "tok-env")
	t.Setenv(envInboxID, "inb-env")
	t.Setenv(envAdminToken, "adm-env")
	t.Setenv(envTimeout, "15s")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv: %v", err)
	}
	if c.baseURL.String() != "https://example.orkesio.dev" {
		t.Fatalf("baseURL = %q", c.baseURL.String())
	}
	if c.token.Reveal() != "tok-env" || c.inboxID != "inb-env" || c.adminToken.Reveal() != "adm-env" {
		t.Fatalf("unexpected credentials loaded from env")
	}
	if c.timeout != 15*time.Second {
		t.Fatalf("timeout = %v, want 15s", c.timeout)
	}
}

// TestNewClientFromEnvPrecedenceAndErrors verifies option precedence and safe error messages.
func TestNewClientFromEnvPrecedenceAndErrors(t *testing.T) {
	t.Setenv(envBaseURL, "")
	t.Setenv(envToken, "")
	t.Setenv(envInboxID, "")
	t.Setenv(envAdminToken, "")
	t.Setenv(envTimeout, "")

	if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("missing base URL = %v, want ErrMissingBaseURL", err)
	}

	if _, err := NewClientFromEnv(WithBaseURL("https://example.orkesio.dev")); !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("missing credentials = %v, want ErrMissingCredentials", err)
	}

	t.Setenv(envTimeout, "secret-not-duration")
	_, err := NewClientFromEnv(WithBaseURL("https://example.orkesio.dev"), WithToken(NewSecret("tok")))
	if err == nil {
		t.Fatal("invalid timeout succeeded, want error")
	}
	if strings.Contains(err.Error(), "secret-not-duration") {
		t.Fatalf("error leaked env value: %v", err)
	}

	// Explicit option overrides env.
	t.Setenv(envTimeout, "10s")
	t.Setenv(envBaseURL, "https://env.orkesio.dev")
	t.Setenv(envToken, "tok-env")
	c, err := NewClientFromEnv(WithBaseURL("https://override.orkesio.dev"), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("NewClientFromEnv override: %v", err)
	}
	if c.baseURL.String() != "https://override.orkesio.dev" || c.timeout != 5*time.Second {
		t.Fatalf("override not applied: base=%s timeout=%v", c.baseURL, c.timeout)
	}
}
