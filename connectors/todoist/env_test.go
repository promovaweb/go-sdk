package todoist

import (
	"errors"
	"testing"
	"time"
)

// TestNewClientFromEnv verifies loading credentials, base URL, and timeout
// from environment variables, option overrides, and validation errors.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv(envAPIToken, "")
	t.Setenv(envBaseURL, "")
	t.Setenv(envTimeout, "")

	if _, err := NewClientFromEnv(); !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("missing creds error = %v, want ErrMissingCredentials", err)
	}

	t.Setenv(envAPIToken, "env_tok_123456")
	t.Setenv(envBaseURL, "https://api.todoist.com")
	t.Setenv(envTimeout, "15s")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv() error = %v", err)
	}
	if c.timeout != 15*time.Second {
		t.Fatalf("timeout = %v, want 15s", c.timeout)
	}

	// Explicit option overrides environment.
	c2, err := NewClientFromEnv(WithTimeout(5 * time.Second))
	if err != nil || c2.timeout != 5*time.Second {
		t.Fatalf("override timeout = (%v, %v)", c2, err)
	}

	// Invalid timeout error must not leak raw env value.
	t.Setenv(envTimeout, "secret_bad_duration")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid TODOIST_TIMEOUT")
	}

	// Invalid base URL fails.
	t.Setenv(envTimeout, "")
	t.Setenv(envBaseURL, "http://insecure.example.com")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for insecure TODOIST_BASE_URL")
	}
}
