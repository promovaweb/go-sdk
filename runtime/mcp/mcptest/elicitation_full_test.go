package mcptest

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// TestAssertElicitationShowsFullPreview verifies both passing and error paths
// of AssertElicitationShowsFullPreview and checkElicitationShowsFullPreview.
func TestAssertElicitationShowsFullPreview(t *testing.T) {
	t.Parallel()

	var executed atomic.Int32
	tail := "DROP TABLE production_payments; -- tail-marker"
	longSQL := "SELECT " + strings.Repeat("col_name, ", 60) + "id FROM t; " + tail

	mod := sdkmcp.Module{
		Name: "db",
		Tools: []sdkmcp.Tool{
			{
				Name:                "run_sql",
				Description:         "Run SQL query.",
				Default:             true,
				Permission:          sdkmcp.PermissionWrite,
				RequireConfirmation: true,
				Annotations:         sdkmcp.WriteAnnotations("Run SQL", false),
				InputSchema:         json.RawMessage(`{"type":"object","properties":{"sql":{"type":"string"}}}`),
				Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
					return sdkmcp.Preview{
						Summary: "Execute SQL\n" + sdkmcp.FormatPreviewBody("SQL", call.Arguments["sql"].(string)),
						Details: map[string]any{
							"database": "prod-primary",
						},
					}, nil
				},
				Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
					executed.Add(1)
					return map[string]any{"ok": true}, nil
				},
			},
			{
				Name:        "read_only",
				Description: "Read only tool.",
				Default:     true,
				Permission:  sdkmcp.PermissionRead,
				Annotations: sdkmcp.ReadOnlyAnnotations("Read only"),
				Handler: func(_ context.Context, _ sdkmcp.ToolCall) (any, error) {
					return map[string]any{"ok": true}, nil
				},
			},
		},
	}

	srv, err := sdkmcp.New(
		sdkmcp.WithPermissions(sdkmcp.Permissions{Read: true, Write: true}),
		sdkmcp.WithModule(mod),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	ctx := context.Background()
	AssertElicitationShowsFullPreview(ctx, t, srv, FullElicitationConfig{
		Tool:               "db_run_sql",
		Arguments:          map[string]any{"sql": longSQL},
		ExpectedSubstrings: []string{tail, "database: prod-primary"},
		VerifyNotExecuted: func() {
			if executed.Load() != 0 {
				t.Fatalf("handler executed despite declined elicitation: %d", executed.Load())
			}
		},
	})

	// Error branches for 100% coverage.
	if err := checkElicitationShowsFullPreview(ctx, srv, FullElicitationConfig{}); err == nil {
		t.Fatalf("expected error for empty Tool")
	}
	if err := checkElicitationShowsFullPreview(ctx, srv, FullElicitationConfig{Tool: "db_run_sql"}); err == nil {
		t.Fatalf("expected error for empty ExpectedSubstrings")
	}
	if err := checkElicitationShowsFullPreview(ctx, nil, FullElicitationConfig{Tool: "db_run_sql", ExpectedSubstrings: []string{"x"}}); err == nil {
		t.Fatalf("expected error for nil server")
	}
	if err := checkElicitationShowsFullPreview(ctx, srv, FullElicitationConfig{
		Tool:               "db_read_only",
		ExpectedSubstrings: []string{"x"},
	}); err == nil || !strings.Contains(err.Error(), "did not trigger an Elicitation") {
		t.Fatalf("expected non-eliciting error, got %v", err)
	}
	if err := checkElicitationShowsFullPreview(ctx, srv, FullElicitationConfig{
		Tool:               "db_run_sql",
		Arguments:          map[string]any{"sql": "SELECT 1"},
		ExpectedSubstrings: []string{"NOT_PRESENT"},
	}); err == nil || !strings.Contains(err.Error(), "missing expected substring") {
		t.Fatalf("expected missing substring error, got %v", err)
	}

	// CallTool protocol error (unknown tool) and validateElicitationOutcome branches.
	if err := checkElicitationShowsFullPreview(ctx, srv, FullElicitationConfig{
		Tool:               "db_does_not_exist",
		ExpectedSubstrings: []string{"x"},
	}); err == nil {
		t.Fatalf("expected CallTool error for unknown tool")
	}
	if err := validateElicitationOutcome("db_run_sql", true, "msg", &mcp.CallToolResult{}, []string{"msg"}); err == nil {
		t.Fatalf("expected error when IsError=false")
	}
	if err := validateElicitationOutcome("db_run_sql", true, "msg", &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: `{"code":"other"}`}},
	}, []string{"msg"}); err == nil {
		t.Fatalf("expected error for wrong code")
	}

	// AssertElicitationShowsFullPreview calls t.Fatal on failure.
	spy := &fatalSpyTB{}
	func() {
		defer func() { _ = recover() }()
		AssertElicitationShowsFullPreview(ctx, spy, srv, FullElicitationConfig{})
	}()
	if !spy.called {
		t.Fatalf("expected AssertElicitationShowsFullPreview to call Fatal on invalid config")
	}
}
