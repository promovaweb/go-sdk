package composio

import (
	"errors"
	"testing"
	"time"
)

// TestNewClientFromEnv covers loading COMPOSIO_API_KEY, COMPOSIO_ORG_API_KEY,
// COMPOSIO_USER_API_KEY, COMPOSIO_BASE_URL, and COMPOSIO_TIMEOUT, as well as
// option precedence and error handling.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv(envAPIKey, "ak_env_123456")
	t.Setenv(envOrgAPIKey, "ok_env_123456")
	t.Setenv(envUserAPIKey, "uk_env_123456")
	t.Setenv(envBaseURL, "https://backend.composio.dev")
	t.Setenv(envTimeout, "15s")

	c, err := NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv() error = %v", err)
	}
	if c.apiKey.Reveal() != "ak_env_123456" || c.orgAPIKey.Reveal() != "ok_env_123456" || c.userAPIKey.Reveal() != "uk_env_123456" {
		t.Fatal("expected all three keys from environment")
	}
	if c.timeout != 15*time.Second {
		t.Fatalf("timeout = %v, want 15s", c.timeout)
	}

	// Explicit options override environment variables.
	c2, err := NewClientFromEnv(WithAPIKey(NewSecret("ak_override_123456")), WithTimeout(5*time.Second))
	if err != nil {
		t.Fatalf("NewClientFromEnv(override) error = %v", err)
	}
	if c2.apiKey.Reveal() != "ak_override_123456" || c2.timeout != 5*time.Second {
		t.Fatal("explicit options did not override environment")
	}
}

// TestNewClientFromEnvErrors verifies missing credentials and invalid
// environment values.
func TestNewClientFromEnvErrors(t *testing.T) {
	t.Setenv(envAPIKey, "")
	t.Setenv(envOrgAPIKey, "")
	t.Setenv(envUserAPIKey, "")
	t.Setenv(envBaseURL, "")
	t.Setenv(envTimeout, "")

	_, err := NewClientFromEnv()
	if !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("error = %v, want ErrMissingCredentials", err)
	}

	t.Setenv(envAPIKey, "ak_env_123456")
	t.Setenv(envTimeout, "not-a-duration")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid COMPOSIO_TIMEOUT")
	}

	t.Setenv(envTimeout, "")
	t.Setenv(envBaseURL, "http://insecure.example.com")
	if _, err := NewClientFromEnv(); err == nil {
		t.Fatal("expected error for insecure COMPOSIO_BASE_URL")
	}
}
