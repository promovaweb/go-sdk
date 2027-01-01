package instagram_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// TestNewClientFromEnv verifies environment-based configuration, option
// overrides, and error propagation from composio.NewClientFromEnv.
func TestNewClientFromEnv(t *testing.T) {
	t.Run("missing_composio_api_key", func(t *testing.T) {
		t.Setenv("COMPOSIO_API_KEY", "")
		t.Setenv("COMPOSIO_ORG_API_KEY", "")
		t.Setenv("COMPOSIO_USER_API_KEY", "")
		t.Setenv("COMPOSIO_BASE_URL", "")
		t.Setenv("COMPOSIO_TIMEOUT", "")

		_, err := instagram.NewClientFromEnv()
		if !errors.Is(err, composio.ErrMissingCredentials) {
			t.Fatalf("NewClientFromEnv() error = %v, want ErrMissingCredentials", err)
		}
	})

	t.Run("env_defaults_and_explicit_override", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		var captured composio.ToolExecuteRequest
		srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&captured)
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
				Successful: true,
				LogID:      "log_env",
				Data:       json.RawMessage(`{"id":"17841400000000001"}`),
			})
		})

		t.Setenv("COMPOSIO_API_KEY", "ak_env_test_123456")
		t.Setenv("COMPOSIO_BASE_URL", srv.URL())
		t.Setenv("COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID", "ca_env_ig_1")
		t.Setenv("COMPOSIO_INSTAGRAM_USER_ID", "user_env_ig_1")
		t.Setenv("COMPOSIO_INSTAGRAM_VERSION", "20270101_00")

		ig, err := instagram.NewClientFromEnv()
		if err != nil {
			t.Fatalf("NewClientFromEnv() error = %v", err)
		}
		if ig.Version() != "20270101_00" {
			t.Fatalf("Version() = %q, want 20270101_00", ig.Version())
		}
		if _, _, callErr := ig.GetUserInfo(t.Context(), instagram.GetUserInfoParams{}); callErr != nil {
			t.Fatalf("GetUserInfo() error = %v", callErr)
		}
		if captured.ConnectedAccountID != "ca_env_ig_1" || captured.UserID != "user_env_ig_1" || captured.Version != "20270101_00" {
			t.Fatalf("captured = %+v", captured)
		}

		// Explicit options override environment variables.
		igOverride, err := instagram.NewClientFromEnv(
			instagram.WithConnectedAccountID("ca_override"),
			instagram.WithVersion("20270102_00"),
		)
		if err != nil {
			t.Fatalf("NewClientFromEnv(override) error = %v", err)
		}
		if igOverride.Version() != "20270102_00" {
			t.Fatalf("override Version() = %q, want 20270102_00", igOverride.Version())
		}
		if _, _, callErr := igOverride.GetUserInfo(t.Context(), instagram.GetUserInfoParams{}); callErr != nil {
			t.Fatalf("GetUserInfo(override) error = %v", callErr)
		}
		if captured.ConnectedAccountID != "ca_override" || captured.Version != "20270102_00" {
			t.Fatalf("override captured = %+v", captured)
		}
	})

	t.Run("invalid_explicit_option", func(t *testing.T) {
		srv := composiotest.NewServer(t)
		t.Setenv("COMPOSIO_API_KEY", "ak_env_test_123456")
		t.Setenv("COMPOSIO_BASE_URL", srv.URL())
		t.Setenv("COMPOSIO_INSTAGRAM_CONNECTED_ACCOUNT_ID", "")
		t.Setenv("COMPOSIO_INSTAGRAM_USER_ID", "")
		t.Setenv("COMPOSIO_INSTAGRAM_VERSION", "")

		if _, err := instagram.NewClientFromEnv(instagram.WithMaxPollAttempts(0)); err == nil {
			t.Fatal("expected error for invalid explicit option")
		}
	})
}
