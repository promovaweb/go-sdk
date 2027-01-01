package gmail_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	gmail "github.com/promovaweb/go-sdk/connectors/composio/gmail"
)

// TestNewClientFromEnvMissingAPIKey verifies NewClientFromEnv fails when
// COMPOSIO_API_KEY is not set.
func TestNewClientFromEnvMissingAPIKey(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := gmail.NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is empty")
	}
}

// TestNewClientFromEnvDefaultsAndOverrides verifies environment variables are
// read by NewClientFromEnv and explicit Options take precedence.
func TestNewClientFromEnvDefaultsAndOverrides(t *testing.T) {
	var captured composio.ToolExecuteRequest
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			Data:       json.RawMessage(`{"email":"user@example.com"}`),
			LogID:      "log_env",
		})
	})

	t.Setenv("COMPOSIO_API_KEY", "test-api-key")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_GMAIL_CONNECTED_ACCOUNT_ID", "ca_env_gmail")
	t.Setenv("COMPOSIO_GMAIL_USER_ID", "user_env_gmail")
	t.Setenv("COMPOSIO_GMAIL_VERSION", "20261201_99")

	cli, err := gmail.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv: %v", err)
	}
	if got := cli.Version(); got != "20261201_99" {
		t.Fatalf("Version() = %q, want 20261201_99", got)
	}
	if _, _, err = cli.WhoAmI(context.Background(), gmail.WhoAmIParams{}); err != nil {
		t.Fatalf("WhoAmI: %v", err)
	}
	if captured.ConnectedAccountID != "ca_env_gmail" {
		t.Fatalf("ConnectedAccountID = %q, want ca_env_gmail", captured.ConnectedAccountID)
	}
	if captured.UserID != "user_env_gmail" {
		t.Fatalf("UserID = %q, want user_env_gmail", captured.UserID)
	}
	if captured.Version != "20261201_99" {
		t.Fatalf("Version = %q, want 20261201_99", captured.Version)
	}

	// Explicit Option must override env values.
	cliOverride, err := gmail.NewClientFromEnv(
		gmail.WithConnectedAccountID("ca_explicit"),
		gmail.WithUserID("user_explicit"),
		gmail.WithVersion("20261299_01"),
	)
	if err != nil {
		t.Fatalf("NewClientFromEnv override: %v", err)
	}
	if _, _, err = cliOverride.WhoAmI(context.Background(), gmail.WhoAmIParams{}); err != nil {
		t.Fatalf("WhoAmI override: %v", err)
	}
	if captured.ConnectedAccountID != "ca_explicit" || captured.UserID != "user_explicit" || captured.Version != "20261299_01" {
		t.Fatalf("unexpected override request: %+v", captured)
	}
}
