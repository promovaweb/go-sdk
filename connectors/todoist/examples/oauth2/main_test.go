package main

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	"github.com/promovaweb/go-sdk/connectors/todoist/todoisttest"
)

// TestRun exercises the OAuth 2.0 example against local test servers.
func TestRun(t *testing.T) {
	tokenSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"acc_ex_123456","refresh_token":"ref_ex2_123456","token_type":"Bearer","scope":"data:read","expires_in":3600}`))
	}))
	defer tokenSrv.Close()

	apiSrv := todoisttest.NewServer(t,
		todoisttest.WithToken(todoist.NewSecret("acc_ex_123456")),
		todoisttest.WithTasks(todoist.Task{ID: "6task0001", Content: "OAuth task"}),
	)

	t.Setenv("TODOIST_TOKEN_URL", tokenSrv.URL)
	t.Setenv("TODOIST_CLIENT_ID", "cid_1")
	t.Setenv("TODOIST_CLIENT_SECRET", "csec_123456")
	t.Setenv("TODOIST_REFRESH_TOKEN", "ref_ex1_123456")
	t.Setenv("TODOIST_BASE_URL", apiSrv.URL())

	var buf bytes.Buffer
	if err := run(context.Background(), &buf); err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if !strings.Contains(buf.String(), "tasks: 1") {
		t.Fatalf("unexpected output:\n%s", buf.String())
	}
}
