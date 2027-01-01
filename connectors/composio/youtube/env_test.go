package youtube

import (
	"testing"
)

// TestNewClientFromEnv verifies environment defaults and option precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing API key", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "")
		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error when COMPOSIO_API_KEY is missing")
		}
	})

	t.Run("reads defaults from environment", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "test-key")
		t.Setenv(envConnectedAccountID, "ca_env_123")
		t.Setenv(envUserID, "user_env_456")
		t.Setenv(envVersion, "20261221_99")

		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.connectedAccountID != "ca_env_123" {
			t.Fatalf("connectedAccountID = %q, want ca_env_123", c.connectedAccountID)
		}
		if c.userID != "user_env_456" {
			t.Fatalf("userID = %q, want user_env_456", c.userID)
		}
		if c.Version() != "20261221_99" {
			t.Fatalf("Version() = %q, want 20261221_99", c.Version())
		}
	})

	t.Run("explicit options override environment", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "test-key")
		t.Setenv(envConnectedAccountID, "ca_env")
		t.Setenv(envUserID, "user_env")
		t.Setenv(envVersion, "20261201_00")

		c, err := NewClientFromEnv(
			WithConnectedAccountID("ca_opt"),
			WithUserID("user_opt"),
			WithVersion("20261221_00"),
		)
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.connectedAccountID != "ca_opt" || c.userID != "user_opt" || c.Version() != "20261221_00" {
			t.Fatalf("unexpected overrides: %+v", c)
		}
	})
}
