package linkedin_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// TestNewClientFromEnv verifies environment loading, missing credential error
// propagation, optional LinkedIn defaults, and explicit option precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	t.Setenv("COMPOSIO_ORG_API_KEY", "")
	t.Setenv("COMPOSIO_USER_API_KEY", "")
	t.Setenv("COMPOSIO_BASE_URL", "")
	t.Setenv("COMPOSIO_TIMEOUT", "")
	t.Setenv("COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID", "")
	t.Setenv("COMPOSIO_LINKEDIN_USER_ID", "")
	t.Setenv("COMPOSIO_LINKEDIN_VERSION", "")

	if _, err := linkedin.NewClientFromEnv(); !errors.Is(err, composio.ErrMissingCredentials) {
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
			Data:       json.RawMessage(`{"sub":"member_1"}`),
		})
	})

	t.Setenv("COMPOSIO_API_KEY", "ak_env_test_123456")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_LINKEDIN_CONNECTED_ACCOUNT_ID", "ca_env_li")
	t.Setenv("COMPOSIO_LINKEDIN_USER_ID", "user_env_li")
	t.Setenv("COMPOSIO_LINKEDIN_VERSION", "20270101_01")

	li, err := linkedin.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv() error = %v", err)
	}
	if li.Version() != "20270101_01" {
		t.Fatalf("Version() = %q, want 20270101_01", li.Version())
	}
	if _, _, err = li.GetMyInfo(t.Context(), linkedin.GetMyInfoParams{}); err != nil {
		t.Fatalf("GetMyInfo() error = %v", err)
	}
	if gotReq.ConnectedAccountID != "ca_env_li" || gotReq.UserID != "user_env_li" || gotReq.Version != "20270101_01" {
		t.Fatalf("request = %+v, want env defaults", gotReq)
	}

	// Explicit options override environment variables.
	liOverride, err := linkedin.NewClientFromEnv(
		linkedin.WithConnectedAccountID("ca_override"),
		linkedin.WithUserID("user_override"),
		linkedin.WithVersion("20270101_02"),
	)
	if err != nil {
		t.Fatalf("NewClientFromEnv(override) error = %v", err)
	}
	if _, _, err = liOverride.GetMyInfo(t.Context(), linkedin.GetMyInfoParams{}); err != nil {
		t.Fatalf("GetMyInfo(override) error = %v", err)
	}
	if gotReq.ConnectedAccountID != "ca_override" || gotReq.UserID != "user_override" || gotReq.Version != "20270101_02" {
		t.Fatalf("override request = %+v", gotReq)
	}
}
