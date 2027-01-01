package eduzz

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// TestNewClientFromEnv verifies environment variable parsing, option
// precedence, and error handling without leaking raw values.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing_credentials", func(t *testing.T) {
		t.Setenv(envAccessToken, "")
		t.Setenv(envBaseURL, "")
		t.Setenv(envTimeout, "")

		_, err := NewClientFromEnv()
		if !errors.Is(err, ErrMissingCredentials) {
			t.Fatalf("NewClientFromEnv() error = %v, want ErrMissingCredentials", err)
		}
	})

	t.Run("from_env_vars", func(t *testing.T) {
		t.Setenv(envAccessToken, "eduzz_tok_123456")
		t.Setenv(envBaseURL, "https://api.eduzz.com")
		t.Setenv(envTimeout, "15s")

		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.baseURL.String() != "https://api.eduzz.com" {
			t.Fatalf("baseURL = %q", c.baseURL.String())
		}
		if c.timeout != 15*time.Second {
			t.Fatalf("timeout = %v, want 15s", c.timeout)
		}
	})

	t.Run("explicit_options_override_env", func(t *testing.T) {
		t.Setenv(envAccessToken, "")
		t.Setenv(envBaseURL, "https://api.eduzz.com")
		t.Setenv(envTimeout, "15s")

		c, err := NewClientFromEnv(
			WithAuth(BearerAuth(NewSecret("explicit_token_123456"))),
			WithBaseURL("http://127.0.0.1:9999"),
			WithTimeout(5*time.Second),
		)
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.baseURL.String() != "http://127.0.0.1:9999" {
			t.Fatalf("baseURL = %q", c.baseURL.String())
		}
		if c.timeout != 5*time.Second {
			t.Fatalf("timeout = %v, want 5s", c.timeout)
		}
	})

	t.Run("invalid_timeout_does_not_leak_value", func(t *testing.T) {
		t.Setenv(envAccessToken, "tok_123456")
		t.Setenv(envTimeout, "secret_value_not_duration")

		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error for invalid timeout")
		}
		if strings.Contains(err.Error(), "secret_value_not_duration") {
			t.Fatalf("error leaked env value: %v", err)
		}
	})

	t.Run("invalid_base_url", func(t *testing.T) {
		t.Setenv(envAccessToken, "tok_123456")
		t.Setenv(envBaseURL, "http://api.eduzz.com")
		t.Setenv(envTimeout, "")

		if _, err := NewClientFromEnv(); err == nil {
			t.Fatal("expected error for insecure base URL")
		}
	})
}
