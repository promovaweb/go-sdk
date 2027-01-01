package calendar_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
	calendar "github.com/promovaweb/go-sdk/connectors/composio/google-calendar"
)

// TestNewClientFromEnv verifies environment loading, missing credential error
// propagation, optional Google Calendar defaults, and explicit option
// precedence.
func TestNewClientFromEnv(t *testing.T) {
	t.Setenv("COMPOSIO_API_KEY", "")
	t.Setenv("COMPOSIO_ORG_API_KEY", "")
	t.Setenv("COMPOSIO_USER_API_KEY", "")
	t.Setenv("COMPOSIO_BASE_URL", "")
	t.Setenv("COMPOSIO_TIMEOUT", "")
	t.Setenv("COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID", "")
	t.Setenv("COMPOSIO_GOOGLECALENDAR_USER_ID", "")
	t.Setenv("COMPOSIO_GOOGLECALENDAR_VERSION", "")

	if _, err := calendar.NewClientFromEnv(); !errors.Is(err, composio.ErrMissingCredentials) {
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
			Data:       json.RawMessage(`{"email":"demo@example.com"}`),
		})
	})

	t.Setenv("COMPOSIO_API_KEY", "ak_env_test_123456")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_GOOGLECALENDAR_CONNECTED_ACCOUNT_ID", "ca_env_cal")
	t.Setenv("COMPOSIO_GOOGLECALENDAR_USER_ID", "user_env_cal")
	t.Setenv("COMPOSIO_GOOGLECALENDAR_VERSION", "20270101_01")

	cal, err := calendar.NewClientFromEnv()
	if err != nil {
		t.Fatalf("NewClientFromEnv() error = %v", err)
	}
	if cal.Version() != "20270101_01" {
		t.Fatalf("Version() = %q, want 20270101_01", cal.Version())
	}
	if _, _, err = cal.GetCurrentUser(t.Context(), calendar.GetCurrentUserParams{}); err != nil {
		t.Fatalf("GetCurrentUser() error = %v", err)
	}
	if gotReq.ConnectedAccountID != "ca_env_cal" || gotReq.UserID != "user_env_cal" || gotReq.Version != "20270101_01" {
		t.Fatalf("request = %+v, want env defaults", gotReq)
	}

	calOverride, err := calendar.NewClientFromEnv(
		calendar.WithConnectedAccountID("ca_override"),
		calendar.WithUserID("user_override"),
		calendar.WithVersion("20270101_02"),
	)
	if err != nil {
		t.Fatalf("NewClientFromEnv(override) error = %v", err)
	}
	if _, _, err = calOverride.GetCurrentUser(t.Context(), calendar.GetCurrentUserParams{}); err != nil {
		t.Fatalf("GetCurrentUser(override) error = %v", err)
	}
	if gotReq.ConnectedAccountID != "ca_override" || gotReq.UserID != "user_override" || gotReq.Version != "20270101_02" {
		t.Fatalf("override request = %+v", gotReq)
	}
}
