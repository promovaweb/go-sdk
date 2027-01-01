package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/connectors/composio/composiotest"
)

// TestRun verifies the basic example against [composiotest.Server] without
// calling any real API.
func TestRun(t *testing.T) {
	srv := composiotest.NewServer(t)
	srv.HandleTool("GMAIL_FETCH_EMAILS", func(_ string, _ composio.ToolExecuteRequest) composio.ToolExecuteResponse {
		return composio.ToolExecuteResponse{
			Successful: true,
			LogID:      "log_basic_1",
			Data:       json.RawMessage(`{"messages":[{"id":"msg_1"}]}`),
		}
	})

	t.Setenv("COMPOSIO_API_KEY", "ak_example_123456")
	t.Setenv("COMPOSIO_BASE_URL", srv.URL())
	t.Setenv("COMPOSIO_USER_ID", "user_demo")

	var out bytes.Buffer
	if err := run(t.Context(), &out); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(out.String(), "log_basic_1") {
		t.Fatalf("output = %q, want log_basic_1", out.String())
	}
}
