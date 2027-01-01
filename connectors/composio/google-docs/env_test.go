package docs_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	docs "github.com/promovaweb/go-sdk/connectors/composio/google-docs"
)

// TestNewClientFromEnvMissingAPIKey verifies NewClientFromEnv fails when
// COMPOSIO_API_KEY is not set.
func TestNewClientFromEnvMissingAPIKey(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	if _, err := docs.NewClientFromEnv(); err == nil {
		t.Fatal("expected error when COMPOSIO_API_KEY is empty")
	}
}

// TestNewClientFromEnvDefaultsAndOverrides verifies environment variables are
// read by NewClientFromEnv and explicit Options take precedence (0001 R2).
func TestNewClientFromEnvDefaultsAndOverrides(t *testing.T) {
	var captured composio.ToolExecuteRequest
	srv := composiotest.NewServer(t)
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&captured)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			Data:       json.RawMessage(`{"documents":[]}`),
			LogID:      "log_env",
		})
	})

	t.Setenv("COMPOSIO_API_KEY", "test-api-key")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_GOOGLEDOCS_CONNECTED_ACCOUNT_ID", "ca_env_docs")
	t.Setenv("COMPOSIO_GOOGLEDOCS_USER_ID", "user_env_docs")
	t.Setenv("COMPOSIO_GOOGLEDOCS_VERSION", "20261214_99")

	cli, err := docs.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv: %v", err)
	}
	if got := cli.Version(); got != "20261214_99" {
		t.Fatalf("Version() = %q, want 20261214_99", got)
	}
	if _, _, err = cli.SearchDocuments(context.Background(), docs.SearchDocumentsParams{}); err != nil {
		t.Fatalf("SearchDocuments: %v", err)
	}
	if captured.ConnectedAccountID != "ca_env_docs" {
		t.Fatalf("ConnectedAccountID = %q, want ca_env_docs", captured.ConnectedAccountID)
	}
	if captured.UserID != "user_env_docs" {
		t.Fatalf("UserID = %q, want user_env_docs", captured.UserID)
	}
	if captured.Version != "20261214_99" {
		t.Fatalf("Version = %q, want 20261214_99", captured.Version)
	}

	// Explicit Option must override env values.
	cliOverride, err := docs.NewClientFromEnv(
		docs.WithConnectedAccountID("ca_explicit"),
		docs.WithUserID("user_explicit"),
		docs.WithVersion("20261299_01"),
	)
	if err != nil {
		t.Fatalf("NewClientFromEnv override: %v", err)
	}
	if _, _, err = cliOverride.SearchDocuments(context.Background(), docs.SearchDocumentsParams{}); err != nil {
		t.Fatalf("SearchDocuments override: %v", err)
	}
	if captured.ConnectedAccountID != "ca_explicit" || captured.UserID != "user_explicit" || captured.Version != "20261299_01" {
		t.Fatalf("unexpected override request: %+v", captured)
	}
}
