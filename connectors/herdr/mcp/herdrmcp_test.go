package herdrmcp_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	herdr "github.com/promovaweb/go-sdk/connectors/herdr"
	"github.com/promovaweb/go-sdk/connectors/herdr/herdrcoretest"
	herdrmcp "github.com/promovaweb/go-sdk/connectors/herdr/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

func authCtx(scopes ...string) context.Context {
	return auth.ContextWithIdentity(context.Background(), auth.Identity{
		Subject: "test-user",
		Scopes:  scopes,
	})
}

const testSecretToken = "herdr_test_super_secret_token_987654321"

func newTestClient(t *testing.T, opts ...herdrcoretest.Option) (*herdrcoretest.Server, *herdr.Client) {
	t.Helper()
	fake := herdrcoretest.NewServer(t, opts...)
	client, err := fake.Client(t)
	if err != nil {
		t.Fatalf("fake.Client() error = %v", err)
	}
	return fake, client
}

func extractText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	if res == nil || len(res.Content) == 0 {
		t.Fatalf("expected non-empty CallToolResult content")
	}
	tc, ok := res.Content[0].(*mcp.TextContent)
	if !ok {
		t.Fatalf("expected *mcp.TextContent, got %T", res.Content[0])
	}
	return tc.Text
}

func TestNewServer_DefaultReadOnlyProfile(t *testing.T) {
	t.Parallel()

	_, client := newTestClient(t)
	srv, err := herdrmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	cat := srv.Catalog()
	if len(cat.Tools) == 0 {
		t.Fatalf("expected read-only tools in catalog, got 0")
	}

	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		if !strings.HasPrefix(tool.Name, "herdr_") {
			t.Errorf("tool %q missing herdr_ prefix", tool.Name)
		}
		if tool.Permission != sdkmcp.PermissionRead {
			t.Errorf("tool %q has permission %q in default read-only profile", tool.Name, tool.Permission)
		}
		found[tool.Name] = true
	}

	for _, readTool := range []string{
		"herdr_server_status",
		"herdr_hello",
		"herdr_list_terminals",
		"herdr_get_terminal",
		"herdr_read_terminal",
		"herdr_list_templates",
		"herdr_list_machines",
		"herdr_get_document",
	} {
		if !found[readTool] {
			t.Errorf("missing expected read tool %q in catalog", readTool)
		}
	}

	for _, writeTool := range []string{
		"herdr_run_terminal",
		"herdr_send_terminal",
		"herdr_send_keys",
		"herdr_interrupt_terminal",
		"herdr_kill_terminal",
		"herdr_remove_terminal",
		"herdr_label_terminal",
		"herdr_set_document",
	} {
		if found[writeTool] {
			t.Errorf("write tool %q must NOT be exposed in default read-only profile", writeTool)
		}
		if _, err := srv.CallTool(context.Background(), writeTool, map[string]any{}); err == nil {
			t.Errorf("CallTool(%q) succeeded in read-only profile, want error", writeTool)
		}
	}
}

func TestNewServer_WriteEnabledProfile(t *testing.T) {
	t.Parallel()

	_, client := newTestClient(t)
	srv, err := herdrmcp.NewServer(client, herdrmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer(WithEnableWriteTools(true)) error = %v", err)
	}

	cat := srv.Catalog()
	found := make(map[string]bool, len(cat.Tools))
	for _, tool := range cat.Tools {
		found[tool.Name] = true
	}

	for _, name := range []string{
		"herdr_server_status",
		"herdr_hello",
		"herdr_list_terminals",
		"herdr_get_terminal",
		"herdr_read_terminal",
		"herdr_list_templates",
		"herdr_list_machines",
		"herdr_get_document",
		"herdr_run_terminal",
		"herdr_send_terminal",
		"herdr_send_keys",
		"herdr_interrupt_terminal",
		"herdr_kill_terminal",
		"herdr_remove_terminal",
		"herdr_label_terminal",
		"herdr_set_document",
	} {
		if !found[name] {
			t.Errorf("expected tool %q in write-enabled catalog", name)
		}
	}
}

func TestCallTool_ReadAndWriteOffline(t *testing.T) {
	t.Parallel()

	fake, client := newTestClient(t,
		herdrcoretest.WithVersion("0.1.23-offline"),
		herdrcoretest.WithTemplates(herdr.TemplateInfo{
			Name:        "agent",
			Description: "Coding agent template",
			Command:     "agent --auto",
		}),
		herdrcoretest.WithTerminals(herdr.Terminal{
			Address: "t1",
			State:   herdr.TerminalStateLive,
			Labels:  map[string]string{"env": "test"},
		}),
	)
	fake.SetScreen("t1", "hello from offline screen\n")

	srv, err := herdrmcp.NewServer(client, herdrmcp.WithEnableWriteTools(true))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	ctx := authCtx(auth.ScopeRead, auth.ScopeWrite)

	// Read: server_status
	res, err := srv.CallTool(ctx, "herdr_server_status", map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("herdr_server_status failed: err=%v res=%v", err, res)
	}
	if txt := extractText(t, res); !strings.Contains(txt, "0.1.23-offline") {
		t.Errorf("expected version in server_status output, got: %s", txt)
	}

	// Read: hello
	res, err = srv.CallTool(ctx, "herdr_hello", map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("herdr_hello failed: err=%v res=%v", err, res)
	}

	// Read: list_terminals
	res, err = srv.CallTool(ctx, "herdr_list_terminals", map[string]any{"all": true})
	if err != nil || res.IsError {
		t.Fatalf("herdr_list_terminals failed: err=%v res=%v", err, res)
	}
	if txt := extractText(t, res); !strings.Contains(txt, `"t1"`) {
		t.Errorf("expected t1 in list_terminals output, got: %s", txt)
	}

	// Read: get_terminal
	res, err = srv.CallTool(ctx, "herdr_get_terminal", map[string]any{"terminal": "t1"})
	if err != nil || res.IsError {
		t.Fatalf("herdr_get_terminal failed: err=%v res=%v", err, res)
	}

	// Read: read_terminal
	res, err = srv.CallTool(ctx, "herdr_read_terminal", map[string]any{"terminal": "t1", "lines": 50})
	if err != nil || res.IsError {
		t.Fatalf("herdr_read_terminal failed: err=%v res=%v", err, res)
	}
	if txt := extractText(t, res); !strings.Contains(txt, "hello from offline screen") {
		t.Errorf("expected screen text in read_terminal output, got: %s", txt)
	}

	// Read: list_templates
	res, err = srv.CallTool(ctx, "herdr_list_templates", map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("herdr_list_templates failed: err=%v res=%v", err, res)
	}
	if txt := extractText(t, res); !strings.Contains(txt, "agent") {
		t.Errorf("expected agent template in list_templates output, got: %s", txt)
	}

	// Read: list_machines
	res, err = srv.CallTool(ctx, "herdr_list_machines", map[string]any{})
	if err != nil || res.IsError {
		t.Fatalf("herdr_list_machines failed: err=%v res=%v", err, res)
	}

	// Write: run_terminal
	res, err = srv.CallTool(ctx, "herdr_run_terminal", map[string]any{
		"argv": []string{"echo", "ok"},
		"name": "worker-1",
	})
	if err != nil || res.IsError {
		t.Fatalf("herdr_run_terminal failed: err=%v res=%v", err, res)
	}

	// Write: send_terminal
	res, err = srv.CallTool(ctx, "herdr_send_terminal", map[string]any{
		"terminal": "t1",
		"text":     "status",
	})
	if err != nil || res.IsError {
		t.Fatalf("herdr_send_terminal failed: err=%v res=%v", err, res)
	}
	if sent := fake.SentTexts("t1"); len(sent) != 1 || sent[0] != "status" {
		t.Errorf("SentTexts(t1) = %v, want [status]", sent)
	}

	// Write: send_keys
	res, err = srv.CallTool(ctx, "herdr_send_keys", map[string]any{
		"terminal": "t1",
		"keys":     []string{"enter"},
	})
	if err != nil || res.IsError {
		t.Fatalf("herdr_send_keys failed: err=%v res=%v", err, res)
	}

	// Write: interrupt_terminal
	res, err = srv.CallTool(ctx, "herdr_interrupt_terminal", map[string]any{
		"terminal": "t1",
	})
	if err != nil || res.IsError {
		t.Fatalf("herdr_interrupt_terminal failed: err=%v res=%v", err, res)
	}

	// Write: label_terminal
	res, err = srv.CallTool(ctx, "herdr_label_terminal", map[string]any{
		"terminal": "t1",
		"labels":   map[string]string{"role": "builder"},
	})
	if err != nil || res.IsError {
		t.Fatalf("herdr_label_terminal failed: err=%v res=%v", err, res)
	}

	// Write: kill_terminal + remove_terminal
	res, err = srv.CallTool(ctx, "herdr_kill_terminal", map[string]any{"terminal": "t1"})
	if err != nil || res.IsError {
		t.Fatalf("herdr_kill_terminal failed: err=%v res=%v", err, res)
	}
	res, err = srv.CallTool(ctx, "herdr_remove_terminal", map[string]any{"terminal": "t1"})
	if err != nil || res.IsError {
		t.Fatalf("herdr_remove_terminal failed: err=%v res=%v", err, res)
	}

	// Write + Read: set_document + get_document
	res, err = srv.CallTool(ctx, "herdr_set_document", map[string]any{
		"name":    "state",
		"value":   map[string]any{"step": "done"},
		"version": 0,
	})
	if err != nil || res.IsError {
		t.Fatalf("herdr_set_document failed: err=%v res=%v", err, res)
	}
	res, err = srv.CallTool(ctx, "herdr_get_document", map[string]any{"name": "state"})
	if err != nil || res.IsError {
		t.Fatalf("herdr_get_document failed: err=%v res=%v", err, res)
	}
	if txt := extractText(t, res); !strings.Contains(txt, "done") {
		t.Errorf("expected document content in get_document output, got: %s", txt)
	}
}

func TestCallTool_ErrorDoesNotLeakSecrets(t *testing.T) {
	t.Parallel()

	fake, client := newTestClient(t)
	fake.SetError("terminal.list", herdr.KindUnavailable, "upstream failure with token "+testSecretToken)

	srv, err := herdrmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	res, err := srv.CallTool(authCtx(auth.ScopeRead), "herdr_list_terminals", map[string]any{})
	if err != nil {
		t.Fatalf("CallTool() unexpected transport error = %v", err)
	}
	if !res.IsError {
		t.Fatalf("expected IsError = true for injected core error")
	}

	txt := extractText(t, res)
	if strings.Contains(txt, testSecretToken) {
		t.Fatalf("secret token leaked in error response: %s", txt)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(txt), &payload); err != nil {
		t.Fatalf("error payload is not valid JSON: %v", err)
	}
	if payload["code"] != sdkmcp.CodeUpstreamError {
		t.Errorf("error code = %v, want %q", payload["code"], sdkmcp.CodeUpstreamError)
	}
}

func TestRegisterTools_Validation(t *testing.T) {
	t.Parallel()

	_, client := newTestClient(t)
	if err := herdrmcp.RegisterTools(nil, client); err == nil {
		t.Errorf("RegisterTools(nil, client) expected error")
	}
	srv, err := herdrmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if err := herdrmcp.RegisterTools(srv, nil); err == nil {
		t.Errorf("RegisterTools(srv, nil) expected error")
	}
	if err := herdrmcp.RegisterTools(srv, client); err != nil {
		t.Errorf("RegisterTools(srv, client) unexpected error = %v", err)
	}
}

func TestCallTool_Concurrency(t *testing.T) {
	t.Parallel()

	_, client := newTestClient(t, herdrcoretest.WithTerminals(herdr.Terminal{
		Address: "t1",
		State:   herdr.TerminalStateLive,
	}))

	srv, err := herdrmcp.NewServer(client)
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	const workers = 12
	var wg sync.WaitGroup
	errs := make(chan error, workers)

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res, err := srv.CallTool(authCtx(auth.ScopeRead), "herdr_list_terminals", map[string]any{})
			if err != nil {
				errs <- err
				return
			}
			if res.IsError {
				errs <- sdkmcp.NewToolError("test_error", "unexpected tool error", "")
			}
		}()
	}
	wg.Wait()
	close(errs)

	for err := range errs {
		t.Errorf("concurrent CallTool failed: %v", err)
	}
}
