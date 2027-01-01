package facebook

import (
	"testing"
)

// TestNewClientFromEnv verifies environment loading and option precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing COMPOSIO_API_KEY", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "")
		if _, err := NewClientFromEnv(); err == nil {
			t.Fatal("expected error when COMPOSIO_API_KEY is missing")
		}
	})

	t.Run("reads facebook env vars and options override", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "test-api-key")
		t.Setenv(envConnectedAccountID, "ca_env_1")
		t.Setenv(envUserID, "usr_env_1")
		t.Setenv(envVersion, "20261229_02")

		c, err := NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv: %v", err)
		}
		if c.connectedAccountID != "ca_env_1" || c.userID != "usr_env_1" || c.Version() != "20261229_02" {
			t.Fatalf("unexpected env values: ca=%q user=%q ver=%q", c.connectedAccountID, c.userID, c.Version())
		}

		c2, err := NewClientFromEnv(WithVersion("20270101_00"))
		if err != nil {
			t.Fatalf("NewClientFromEnv with override: %v", err)
		}
		if c2.Version() != "20270101_00" {
			t.Fatalf("Version = %q, want 20270101_00", c2.Version())
		}
	})

	t.Run("invalid option returns error", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "test-api-key")
		if _, err := NewClientFromEnv(WithVersion(" ")); err == nil {
			t.Fatal("expected error for invalid option")
		}
	})
}
