package notion_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	notion "github.com/promovaweb/go-sdk/connectors/composio/notion"
)

// TestNewClientFromEnv verifies environment loading, missing credential error
// propagation, optional Notion defaults, and explicit option precedence
// (Spec 0001: R2).
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	t.Setenv("COMPOSIO_ORG_API_KEY", "")
	t.Setenv("COMPOSIO_USER_API_KEY", "")
	t.Setenv("COMPOSIO_BASE_URL", "")
	t.Setenv("COMPOSIO_TIMEOUT", "")
	t.Setenv("COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID", "")
	t.Setenv("COMPOSIO_NOTION_USER_ID", "")
	t.Setenv("COMPOSIO_NOTION_VERSION", "")

	if _, err := notion.NewClientFromEnv(); !errors.Is(err, composio.ErrMissingCredentials) {
		t.Fatalf("NewClientFromEnv() without keys = %v, want ErrMissingCredentials", err)
	}

	srv := composiotest.NewServer(t)
	var gotReq composio.ToolExecuteRequest
	srv.HandleFunc("POST /api/v3.1/tools/execute/{slug}", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&gotReq)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_env",
			Data:       json.RawMessage(`{"ok":true}`),
		})
	})

	t.Setenv("COMPOSIO_API_KEY", "ak_env_test_123456")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_NOTION_CONNECTED_ACCOUNT_ID", "ca_env")
	t.Setenv("COMPOSIO_NOTION_USER_ID", "usr_env")
	t.Setenv("COMPOSIO_NOTION_VERSION", "20261211_99")

	client, err := notion.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv() error = %v", err)
	}
	if client.Version() != "20261211_99" {
		t.Fatalf("Version() = %q, want 20261211_99", client.Version())
	}
	res, _, err := client.WhoAmI(context.Background(), notion.WhoAmIParams{})
	if err != nil {
		t.Fatalf("WhoAmI() error = %v", err)
	}
	var out map[string]bool
	if decErr := res.Decode(&out); decErr != nil || !out["ok"] {
		t.Fatalf("Decode() = %v, %v", out, decErr)
	}
	if gotReq.ConnectedAccountID != "ca_env" || gotReq.UserID != "usr_env" || gotReq.Version != "20261211_99" {
		t.Fatalf("request = %+v, want env defaults", gotReq)
	}

	clientOverride, err := notion.NewClientFromEnv(
		notion.WithConnectedAccountID("ca_override"),
		notion.WithUserID("usr_override"),
		notion.WithVersion("20261211_01"),
	)
	if err != nil {
		t.Fatalf("NewClientFromEnv(override) error = %v", err)
	}
	if _, _, err := clientOverride.WhoAmI(context.Background(), notion.WhoAmIParams{}); err != nil {
		t.Fatalf("WhoAmI(override) error = %v", err)
	}
	if gotReq.ConnectedAccountID != "ca_override" || gotReq.UserID != "usr_override" || gotReq.Version != "20261211_01" {
		t.Fatalf("override request = %+v", gotReq)
	}
}
