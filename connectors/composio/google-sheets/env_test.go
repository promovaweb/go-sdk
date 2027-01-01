package sheets

import (
	"strings"
	"testing"
)

// TestNewClientFromEnv verifies R2: environment variable loading and option precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing api key", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "")
		t.Setenv(envConnectedAccountID, "")
		t.Setenv(envUserID, "")
		t.Setenv(envVersion, "")

		_, err := NewClientFromEnv()
		if err == nil {
			t.Fatal("expected error when COMPOSIO_API_KEY is missing")
		}
	})

	t.Run("loads optional env vars", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "ak_test_env_key")
		t.Setenv(envConnectedAccountID, "ca_env_123")
		t.Setenv(envUserID, "user_env_456")
		t.Setenv(envVersion, "20261224_99")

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
		if c.Version() != "20261224_99" {
			t.Fatalf("Version() = %q, want 20261224_99", c.Version())
		}
	})

	t.Run("explicit options override env vars", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "ak_test_env_key")
		t.Setenv(envConnectedAccountID, "ca_env")
		t.Setenv(envUserID, "user_env")
		t.Setenv(envVersion, "20261224_01")

		c, err := NewClientFromEnv(
			WithConnectedAccountID("ca_override"),
			WithUserID("user_override"),
			WithVersion("20261224_02"),
		)
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.connectedAccountID != "ca_override" {
			t.Fatalf("connectedAccountID = %q, want ca_override", c.connectedAccountID)
		}
		if c.userID != "user_override" {
			t.Fatalf("userID = %q, want user_override", c.userID)
		}
		if c.Version() != "20261224_02" {
			t.Fatalf("Version() = %q, want 20261224_02", c.Version())
		}
	})

	t.Run("whitespace env vars ignored and invalid option fails", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "ak_test_env_key")
		t.Setenv(envConnectedAccountID, "   ")
		t.Setenv(envUserID, "\t")
		t.Setenv(envVersion, " ")

		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if c.connectedAccountID != "" || c.userID != "" || c.Version() != DefaultVersion {
			t.Fatalf("unexpected defaults: ca=%q user=%q ver=%q", c.connectedAccountID, c.userID, c.Version())
		}

		_, err = NewClientFromEnv(WithVersion(""))
		if err == nil || !strings.Contains(err.Error(), "version") {
			t.Fatalf("expected version error, got %v", err)
		}
	})
}
