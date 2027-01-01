package drive

import (
	"testing"
)

// TestNewClientFromEnv verifies environment variable loading and option precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing api key", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "")
		if _, err := NewClientFromEnv(); err == nil {
			t.Fatal("expected error when COMPOSIO_API_KEY is missing")
		}
	})

	t.Run("reads drive env vars", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "test-key")
		t.Setenv("COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID", "ca_env_123")
		t.Setenv("COMPOSIO_GOOGLEDRIVE_USER_ID", "usr_env_456")
		t.Setenv("COMPOSIO_GOOGLEDRIVE_VERSION", "20261228_99")

		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.connectedAccountID != "ca_env_123" {
			t.Fatalf("connectedAccountID = %q, want ca_env_123", c.connectedAccountID)
		}
		if c.userID != "usr_env_456" {
			t.Fatalf("userID = %q, want usr_env_456", c.userID)
		}
		if c.Version() != "20261228_99" {
			t.Fatalf("Version() = %q, want 20261228_99", c.Version())
		}
	})

	t.Run("explicit options override env", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "test-key")
		t.Setenv("COMPOSIO_GOOGLEDRIVE_CONNECTED_ACCOUNT_ID", "ca_env")
		t.Setenv("COMPOSIO_GOOGLEDRIVE_USER_ID", "usr_env")
		t.Setenv("COMPOSIO_GOOGLEDRIVE_VERSION", "20261228_01")

		c, err := NewClientFromEnv(
			WithConnectedAccountID("ca_opt"),
			WithUserID("usr_opt"),
			WithVersion("20261228_02"),
		)
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.connectedAccountID != "ca_opt" || c.userID != "usr_opt" || c.Version() != "20261228_02" {
			t.Fatalf("unexpected overrides: ca=%q user=%q ver=%q", c.connectedAccountID, c.userID, c.Version())
		}
	})

	t.Run("invalid option returns error", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "test-key")
		if _, err := NewClientFromEnv(WithVersion("   ")); err == nil {
			t.Fatal("expected error for blank version option")
		}
	})
}
