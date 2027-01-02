package sdkmcp

import (
	"context"
	"encoding/json"
	"io"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
)

// sampleModule builds a module containing read, write, delete, and bulk
// destructive tools across two groups for server tests.
func sampleModule() Module {
	return Module{
		Name:        "crm",
		Description: "Sample CRM module.",
		Tools: []Tool{
			{
				Name:        "contacts_list",
				Description: "List contacts.",
				Group:       "contacts",
				Default:     true,
				Permission:  PermissionRead,
				Annotations: ReadOnlyAnnotations("List contacts"),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return ListResult[string]{Items: []string{"c1", "c2"}}, nil
				},
			},
			{
				Name:         "contacts_create",
				Description:  "Create contact.",
				Group:        "contacts",
				Default:      false,
				Permission:   PermissionWrite,
				InputSchema:  json.RawMessage(`{"type":"object","properties":{"name":{"type":"string"}}}`),
				OutputSchema: json.RawMessage(`{"type":"object","properties":{"created":{"type":"boolean"}}}`),
				Annotations:  WriteAnnotations("Create contact", false),
				Handler: func(_ context.Context, call ToolCall) (any, error) {
					return map[string]any{"created": true, "account": call.Account}, nil
				},
			},
			{
				Name:        "contacts_delete",
				Description: "Delete contact.",
				Group:       "contacts",
				Default:     false,
				Permission:  PermissionDelete,
				InputSchema: json.RawMessage(`{"type":"object","properties":{"id":{"type":"string"},"account":{"type":"string"}}}`),
				Annotations: DestructiveAnnotations("Delete contact", true),
				Handler: func(_ context.Context, call ToolCall) (any, error) {
					return map[string]any{"deleted": call.Arguments["id"]}, nil
				},
			},
			{
				Name:            "contacts_purge",
				Description:     "Purge all contacts.",
				Group:           "admin",
				Default:         false,
				Permission:      PermissionDelete,
				BulkDestructive: true,
				Annotations:     DestructiveAnnotations("Purge all contacts", true),
				Handler: func(_ context.Context, _ ToolCall) (any, error) {
					return map[string]any{"purged": true}, nil
				},
			},
		},
	}
}

// connectTestClient connects an in-memory client to srv for internal package tests.
func connectTestClient(t *testing.T, ctx context.Context, srv *Server, clientOpts *mcp.ClientOptions) (*mcp.ClientSession, func()) {
	t.Helper()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.ConnectStdio(ctx, st)
	if err != nil {
		t.Fatalf("server connect: %v", err)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "unit-client", Version: "0.1.0"}, clientOpts)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		_ = ss.Close()
		t.Fatalf("client connect: %v", err)
	}
	return cs, func() {
		_ = cs.Close()
		_ = ss.Close()
	}
}

// TestNewValidationErrors covers every configuration, module, tool, and annotation validation error.
func TestNewValidationErrors(t *testing.T) {
	t.Parallel()

	validTool := Tool{
		Name:        "ping",
		Description: "Ping.",
		Default:     true,
		Permission:  PermissionRead,
		Annotations: ReadOnlyAnnotations("Ping"),
		Handler:     func(_ context.Context, _ ToolCall) (any, error) { return map[string]any{"ok": true}, nil },
	}
	validMod := Module{Name: "demo", Tools: []Tool{validTool}}

	cases := []struct {
		name string
		opts []Option
		want string
	}{
		{name: "empty branding name", opts: []Option{WithBranding(Branding{Version: "1.0.0"}), WithModule(validMod)}, want: "branding Name"},
		{name: "empty branding version", opts: []Option{WithBranding(Branding{Name: "x"}), WithModule(validMod)}, want: "branding Version"},
		{name: "no modules", opts: []Option{WithStderr(io.Discard)}, want: "at least one module"},
		{name: "max response too small", opts: []Option{WithMaxResponseBytes(10), WithModule(validMod)}, want: "max response bytes"},
		{name: "non-positive confirm ttl", opts: []Option{WithConfirmTTL(0), WithModule(validMod)}, want: "confirm TTL"},
		{name: "empty module name", opts: []Option{WithModule(Module{Tools: []Tool{validTool}})}, want: "module Name"},
		{name: "empty module tools", opts: []Option{WithModule(Module{Name: "empty"})}, want: "at least one tool"},
		{name: "empty tool name", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Description: "d"}}})}, want: "empty Name"},
		{name: "empty tool description", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t"}}})}, want: "Description"},
		{name: "nil handler", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d"}}})}, want: "Handler"},
		{name: "nil annotations", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionRead, Handler: validTool.Handler}}})}, want: "Annotations"},
		{name: "empty annotation title", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionRead, Annotations: &mcp.ToolAnnotations{}, Handler: validTool.Handler}}})}, want: "Annotations.Title"},
		{name: "nil destructive hint", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionRead, Annotations: &mcp.ToolAnnotations{Title: "T"}, Handler: validTool.Handler}}})}, want: "DestructiveHint"},
		{name: "nil open world hint", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionRead, Annotations: &mcp.ToolAnnotations{Title: "T", DestructiveHint: BoolPtr(false)}, Handler: validTool.Handler}}})}, want: "OpenWorldHint"},
		{name: "bulk without delete", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionWrite, BulkDestructive: true, Annotations: WriteAnnotations("T", false), Handler: validTool.Handler}}})}, want: "PermissionDelete"},
		{name: "read mismatch", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionRead, Annotations: WriteAnnotations("T", false), Handler: validTool.Handler}}})}, want: "ReadOnlyHint=true"},
		{name: "write mismatch", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionWrite, Annotations: ReadOnlyAnnotations("T"), Handler: validTool.Handler}}})}, want: "ReadOnlyHint=false"},
		{name: "delete mismatch", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionDelete, Annotations: WriteAnnotations("T", false), Handler: validTool.Handler}}})}, want: "DestructiveHint=true"},
		{name: "invalid permission", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: Permission("other"), Annotations: ReadOnlyAnnotations("T"), Handler: validTool.Handler}}})}, want: "invalid permission"},
		{name: "invalid input schema", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionRead, InputSchema: json.RawMessage("{"), Annotations: ReadOnlyAnnotations("T"), Handler: validTool.Handler}}})}, want: "InputSchema"},
		{name: "invalid output schema", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{{Name: "t", Description: "d", Permission: PermissionRead, OutputSchema: json.RawMessage("{"), Annotations: ReadOnlyAnnotations("T"), Handler: validTool.Handler}}})}, want: "OutputSchema"},
		{name: "duplicate tool", opts: []Option{WithModule(Module{Name: "m", Tools: []Tool{validTool, validTool}})}, want: "duplicate tool name"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := New(tc.opts...)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got error %v, want substring %q", err, tc.want)
			}
		})
	}

	// Verify nil option, nil stderr, nil clock, WithPermissions, and invalid permission Allows fallback.
	srv, err := New(nil, WithStderr(nil), WithClock(nil), WithPermissions(Permissions{Read: true}), WithModule(validMod))
	if err != nil {
		t.Fatalf("New with nil option/stderr/clock: %v", err)
	}
	if srv.now().IsZero() {
		t.Fatalf("expected non-zero default clock")
	}
	if srv.Permissions().Allows(Permission("unknown"), false) {
		t.Fatalf("unknown permission must not be allowed")
	}
}

// TestProfilesGroupsPrefixAndMultiModule verifies default profile, group selection,
// explicit tool filters, prefix policies, and multi-module composition.
func TestProfilesGroupsPrefixAndMultiModule(t *testing.T) {
	t.Parallel()

	// Single module with PrefixMultiOnly omits prefix and exposes only Default tools.
	srv1, err := New(
		WithStderr(io.Discard),
		WithPrefixPolicy(PrefixMultiOnly),
		WithModule(sampleModule()),
	)
	if err != nil {
		t.Fatalf("New srv1: %v", err)
	}
	if got := srv1.RegisteredTools(); len(got) != 1 || got[0] != "contacts_list" {
		t.Fatalf("unexpected default tools: %v", got)
	}
	if srv1.Branding().Name != "mcp-server" {
		t.Fatalf("unexpected default branding: %+v", srv1.Branding())
	}

	// Module-level Groups + IncludeDefault + EnabledTools.
	modFiltered := sampleModule()
	modFiltered.Groups = []string{"admin"}
	modFiltered.EnabledTools = []string{"contacts_create"}
	modFiltered.IncludeDefault = true
	srv2, err := New(WithStderr(io.Discard), WithModule(modFiltered))
	if err != nil {
		t.Fatalf("New srv2: %v", err)
	}
	if got := srv2.RegisteredTools(); len(got) != 3 {
		t.Fatalf("expected 3 tools (default + admin + create), got %v", got)
	}

	// Server-level WithGroups, WithTools, and WithIncludeDefault.
	srv3, err := New(
		WithStderr(io.Discard),
		WithGroups("admin"),
		WithTools("crm_contacts_create"),
		WithIncludeDefault(),
		WithModule(sampleModule()),
	)
	if err != nil {
		t.Fatalf("New srv3: %v", err)
	}
	if got := srv3.RegisteredTools(); len(got) != 3 {
		t.Fatalf("expected 3 tools via server filters, got %v", got)
	}

	// Multi-module forces prefix even with PrefixMultiOnly and skips double prefixing.
	modA := Module{
		Name: "alpha",
		Tools: []Tool{{
			Name: "alpha_ping", Description: "Ping A.", Default: true, Permission: PermissionRead,
			Annotations: ReadOnlyAnnotations("Ping A"),
			Handler:     func(_ context.Context, _ ToolCall) (any, error) { return map[string]any{"ok": true}, nil },
		}},
	}
	modB := Module{
		Name: "beta",
		Tools: []Tool{{
			Name: "ping", Description: "Ping B.", Default: true, Permission: PermissionRead,
			Annotations: ReadOnlyAnnotations("Ping B"),
			Handler:     func(_ context.Context, _ ToolCall) (any, error) { return map[string]any{"ok": true}, nil },
		}},
	}
	srvMulti, err := New(WithStderr(io.Discard), WithPrefixPolicy(PrefixMultiOnly), WithModule(modA), WithModule(modB))
	if err != nil {
		t.Fatalf("New srvMulti: %v", err)
	}
	got := srvMulti.RegisteredTools()
	if len(got) != 2 || got[0] != "alpha_ping" || got[1] != "beta_ping" {
		t.Fatalf("unexpected multi-module tool names: %v", got)
	}

	// Verify AccountListerFunc adapter.
	lister := AccountListerFunc(func(_ context.Context, subject string) ([]string, error) {
		return []string{subject + "-main"}, nil
	})
	accounts, err := lister.ListAccounts(context.Background(), "u1")
	if err != nil || len(accounts) != 1 || accounts[0] != "u1-main" {
		t.Fatalf("unexpected accounts: %v err=%v", accounts, err)
	}
}

// TestTwoLayerPermissionsListAndCall verifies that permissions are enforced on
// tools/list AND again on direct tools/call, including module ceilings and auth.Identity scopes.
func TestTwoLayerPermissionsListAndCall(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	mod := sampleModule()
	modPerms := Permissions{Read: true, Write: true, Delete: false, BulkDestructive: false}
	mod.Permissions = &modPerms

	srv, err := New(
		WithStderr(io.Discard),
		WithGroups("contacts", "admin"),
		AllowWrite(),
		AllowDelete(),
		AllowBulkDestructive(),
		WithModule(mod),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	cs, cleanup := connectTestClient(t, ctx, srv, nil)
	defer cleanup()

	// tools/list must only return read + write (module ceiling blocks delete & bulk).
	listRes, err := cs.ListTools(ctx, &mcp.ListToolsParams{})
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(listRes.Tools) != 2 {
		t.Fatalf("expected 2 listed tools (read+write), got %d", len(listRes.Tools))
	}

	// Direct call to hidden delete tool is rejected with permission_denied.
	delRes, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "crm_contacts_delete", Arguments: map[string]any{"id": "1"}})
	if err != nil || !delRes.IsError {
		t.Fatalf("expected permission_denied error on hidden delete tool")
	}
	var toolErr ToolError
	_ = json.Unmarshal([]byte(delRes.Content[0].(*mcp.TextContent).Text), &toolErr)
	if toolErr.Code != CodePermissionDenied {
		t.Fatalf("got code %q, want %q", toolErr.Code, CodePermissionDenied)
	}

	// Direct call to hidden bulk tool is rejected with bulk_destructive_disabled.
	purgeRes, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "crm_contacts_purge", Arguments: map[string]any{}})
	if err != nil || !purgeRes.IsError {
		t.Fatalf("expected bulk_destructive_disabled error on hidden bulk tool")
	}
	_ = json.Unmarshal([]byte(purgeRes.Content[0].(*mcp.TextContent).Text), &toolErr)
	if toolErr.Code != CodeBulkDestructiveDisabled {
		t.Fatalf("got code %q, want %q", toolErr.Code, CodeBulkDestructiveDisabled)
	}

	// Verify auth.Identity in context restricts effective permissions further.
	readOnlyID := auth.Identity{
		Subject:  "usr_1",
		ClientID: "oauth_client",
		Method:   auth.MethodOAuth,
		Scopes:   []string{auth.ScopeRead},
	}
	readOnlyCtx := auth.ContextWithIdentity(ctx, readOnlyID)
	writeReg := srv.tools["crm_contacts_create"]
	if srv.effectivePermissions(readOnlyID, writeReg).Allows(PermissionWrite, false) {
		t.Fatalf("expected auth.Identity with only read scope to block write")
	}

	if id, authErr := srv.resolveCaller(readOnlyCtx, nil); authErr != nil || id.Subject != "usr_1" {
		t.Fatalf("expected identity from context, got %+v err=%v", id, authErr)
	}

	// Verify listToolsMiddleware handles non-ListToolsResult and unknown tools cleanly.
	mw := srv.listToolsMiddleware()
	nextNonList := mw(func(_ context.Context, _ string, _ mcp.Request) (mcp.Result, error) {
		return &mcp.CallToolResult{}, nil
	})
	if _, mwErr := nextNonList(ctx, "tools/list", nil); mwErr != nil {
		t.Fatalf("unexpected middleware error: %v", mwErr)
	}
	nextUnknownTool := mw(func(_ context.Context, _ string, _ mcp.Request) (mcp.Result, error) {
		return &mcp.ListToolsResult{Tools: []*mcp.Tool{{Name: "unregistered"}}}, nil
	})
	res, err := nextUnknownTool(readOnlyCtx, "tools/list", nil)
	if err != nil || len(res.(*mcp.ListToolsResult).Tools) != 0 {
		t.Fatalf("expected unregistered tool to be filtered out")
	}
}
