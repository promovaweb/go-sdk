package hotmart

import (
	"errors"
	"strings"
	"testing"
	"time"
)

// TestNewClientFromEnv verifies environment variable parsing, OAuth2 client
// credentials, static access token fallback, precedence of explicit options,
// and missing credential rejection.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing credentials", func(t *testing.T) {
		for _, k := range []string{envClientID, envClientSecret, envBasic, envAccessToken, envTokenURL, envEnvironment, envBaseURL, envTimeout} {
			t.Setenv(k, "")
		}
		_, err := NewClientFromEnv()
		if !errors.Is(err, ErrMissingCredentials) {
			t.Fatalf("err = %v, want ErrMissingCredentials", err)
		}
	})

	t.Run("partial client credentials rejected", func(t *testing.T) {
		t.Setenv(envClientID, "only-id")
		t.Setenv(envClientSecret, "")
		_, err := NewClientFromEnv()
		if err == nil || !strings.Contains(err.Error(), envClientSecret) {
			t.Fatalf("err = %v, want missing secret error", err)
		}
	})

	t.Run("client credentials with basic and token url", func(t *testing.T) {
		t.Setenv(envClientID, "cid")
		t.Setenv(envClientSecret, "csec")
		t.Setenv(envBasic, "Y2lkOmNzZWM=")
		t.Setenv(envTokenURL, "https://auth.example/token")
		t.Setenv(envEnvironment, "sandbox")
		t.Setenv(envTimeout, "15s")
		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv: %v", err)
		}
		if c.baseURL.String() != Sandbox.BaseURL() {
			t.Fatalf("baseURL = %q, want %q", c.baseURL.String(), Sandbox.BaseURL())
		}
		if c.timeout != 15*time.Second {
			t.Fatalf("timeout = %v, want 15s", c.timeout)
		}
	})

	t.Run("invalid token url", func(t *testing.T) {
		t.Setenv(envClientID, "cid")
		t.Setenv(envClientSecret, "csec")
		t.Setenv(envTokenURL, "http://remote.example/token")
		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error for insecure token URL")
		}
	})

	t.Run("access token fallback and explicit overrides", func(t *testing.T) {
		t.Setenv(envClientID, "")
		t.Setenv(envClientSecret, "")
		t.Setenv(envAccessToken, "bearer-tok")
		t.Setenv(envBaseURL, "https://custom.example")
		c, err := NewClientFromEnv(WithTimeout(5 * time.Second))
		if err != nil {
			t.Fatalf("NewClientFromEnv: %v", err)
		}
		if c.baseURL.String() != "https://custom.example" {
			t.Fatalf("baseURL = %q", c.baseURL.String())
		}
		if c.timeout != 5*time.Second {
			t.Fatalf("timeout = %v, want 5s", c.timeout)
		}
	})

	t.Run("invalid environment", func(t *testing.T) {
		t.Setenv(envAccessToken, "tok")
		t.Setenv(envEnvironment, "staging")
		_, err := NewClientFromEnv()
		if err == nil || strings.Contains(err.Error(), "staging") {
			t.Fatalf("err = %v, want sanitized invalid environment error", err)
		}
	})

	t.Run("invalid timeout", func(t *testing.T) {
		t.Setenv(envAccessToken, "tok")
		t.Setenv(envTimeout, "not-a-duration")
		_, err := NewClientFromEnv()
		if err == nil || strings.Contains(err.Error(), "not-a-duration") {
			t.Fatalf("err = %v, want sanitized invalid timeout error", err)
		}
	})

	t.Run("invalid option bubbles error", func(t *testing.T) {
		t.Setenv(envAccessToken, "tok")
		_, err := NewClientFromEnv(WithTimeout(-1))
		if err == nil {
			t.Fatal("expected error for negative timeout")
		}
	})
}
