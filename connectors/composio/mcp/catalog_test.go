package composiomcp_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	composiomcp "github.com/promovaweb/go-sdk/connectors/composio/mcp"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
)

// TestOperationCatalogExhaustiveAndContract verifies by reflection that every
// exported HTTP operation on *composio.Client (excluding Go pagination
// iterators All*) appears in OperationCatalog(), and uses
// mcptest.AssertCatalogContract to prove every exposed tool hits its expected
// HTTP method and path.
func TestOperationCatalogExhaustiveAndContract(t *testing.T) {
	t.Parallel()

	clientType := reflect.TypeOf((*composio.Client)(nil)).Elem()
	var discovered []string
	for i := range clientType.NumField() {
		f := clientType.Field(i)
		if !f.IsExported() || f.Type.Kind() != reflect.Pointer {
			continue
		}
		for m := range f.Type.NumMethod() {
			method := f.Type.Method(m)
			if !method.IsExported() || strings.HasPrefix(method.Name, "All") {
				continue
			}
			discovered = append(discovered, f.Name+"."+method.Name)
		}
	}

	if len(discovered) != 111 {
		t.Fatalf("expected 111 exported Composio SDK operations, discovered %d", len(discovered))
	}

	rec := &mcptest.RequestRecorder{}
	inner := newFakeComposioServer()
	defer inner.Close()
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.Record(r.Method, r.URL.Path)
		inner.Config.Handler.ServeHTTP(w, r)
	}))
	defer ts.Close()

	reg := composiomcp.NewAccountRegistry(composiomcp.WithCustomHosts())
	if err := reg.Register("local", composiomcp.Account{
		Alias:   "principal",
		Label:   "Conta Alice",
		APIKey:  composio.NewSecret("ak_local_test"),
		UserID:  "user_alice",
		BaseURL: ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := composiomcp.NewServer(
		reg,
		[]sdkmcp.Option{
			sdkmcp.AllowWrite(),
			sdkmcp.AllowDelete(),
			sdkmcp.WithAllGroups(),
			sdkmcp.WithGroups("disconnect", "tool_execute"),
		},
		composiomcp.WithClock(fixedClock),
		composiomcp.WithDisconnect(),
		composiomcp.WithAllowedTools("GMAIL_FETCH_EMAILS"),
	)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	rawCat := composiomcp.OperationCatalog()
	entries := make([]mcptest.CatalogEntry, 0, len(rawCat))
	for _, e := range rawCat {
		entries = append(entries, mcptest.CatalogEntry{
			Operation:      e.Service + "." + e.Method,
			Group:          e.Group,
			Tool:           e.Tool,
			ExcludedReason: e.ExcludedReason,
		})
	}

	probes := map[string]mcptest.RouteProbe{
		"ConnectedAccounts.List":     {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/connected_accounts"},
		"ConnectedAccounts.Get":      {Arguments: map[string]any{"connected_account_id": "ca_alice_gmail"}, Method: "GET", PathContains: "/api/v3.1/connected_accounts/ca_alice_gmail"},
		"ConnectedAccounts.Link":     {Arguments: map[string]any{"auth_config_id": "ac_gmail", "alias": "Meu Gmail"}, Method: "POST", PathContains: "/api/v3.1/connected_accounts/link", Confirmed: true},
		"ConnectedAccounts.Update":   {Arguments: map[string]any{"connected_account_id": "ca_alice_gmail", "alias": "Gmail Novo"}, Method: "PATCH", PathContains: "/api/v3.1/connected_accounts/ca_alice_gmail", Confirmed: true},
		"ConnectedAccounts.Revoke":   {Arguments: map[string]any{"connected_account_id": "ca_alice_gmail"}, Method: "POST", PathContains: "/api/v3.1/connected_accounts/ca_alice_gmail/revoke", Confirmed: true},
		"ConnectedAccounts.Delete":   {Arguments: map[string]any{"connected_account_id": "ca_alice_gmail"}, Method: "DELETE", PathContains: "/api/v3.1/connected_accounts/ca_alice_gmail", Confirmed: true},
		"Toolkits.List":              {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/toolkits"},
		"Toolkits.Get":               {Arguments: map[string]any{"slug": "gmail"}, Method: "GET", PathContains: "/api/v3.1/toolkits/gmail"},
		"Toolkits.Categories":        {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/toolkits/categories"},
		"Toolkits.Changelog":         {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/toolkits/changelog"},
		"Toolkits.ListScopes":        {Arguments: map[string]any{"toolkit_slug": "gmail"}, Method: "GET", PathContains: "/api/v3.1/toolkits/gmail/scopes"},
		"Toolkits.ScopeGrantContext": {Arguments: map[string]any{"toolkit_slug": "gmail"}, Method: "GET", PathContains: "/api/v3.1/toolkits/gmail/scopes/grant_context"},
		"Toolkits.ScopeCoverage":     {Arguments: map[string]any{"toolkit_slug": "gmail", "scopes": []any{"gmail.readonly"}}, Method: "POST", PathContains: "/api/v3.1/toolkits/gmail/scopes/coverage"},
		"Toolkits.RecommendScopes":   {Arguments: map[string]any{"toolkit_slug": "gmail", "tools": []any{"GMAIL_FETCH_EMAILS"}}, Method: "POST", PathContains: "/api/v3.1/toolkits/gmail/scopes/recommended"},
		"Toolkits.ListMulti":         {Arguments: map[string]any{"toolkits": []any{"gmail"}}, Method: "POST", PathContains: "/api/v3.1/toolkits/multi"},
		"Tools.List":                 {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/tools"},
		"Tools.Get":                  {Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS"}, Method: "GET", PathContains: "/api/v3.1/tools/GMAIL_FETCH_EMAILS"},
		"Tools.Enum":                 {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/tools/enum"},
		"Tools.Execute":              {Arguments: map[string]any{"tool_slug": "GMAIL_FETCH_EMAILS", "connected_account_id": "ca_alice_gmail", "arguments": map[string]any{"max_results": 5}}, Method: "POST", PathContains: "/api/v3.1/tools/execute/GMAIL_FETCH_EMAILS", Confirmed: true},
		"Logs.QueryExecutions":       {Arguments: map[string]any{}, Method: "POST", PathContains: "/api/v3.1/logs/tool_execution"},
		"Logs.GetExecution":          {Arguments: map[string]any{"log_id": "log_1"}, Method: "GET", PathContains: "/api/v3.1/logs/tool_execution/log_1"},
		"Triggers.ListActive":        {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/trigger_instances/active"},
		"Triggers.ListTypes":         {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/triggers_types"},
		"Triggers.GetType":           {Arguments: map[string]any{"slug": "GMAIL_NEW_GMAIL_MESSAGE"}, Method: "GET", PathContains: "/api/v3.1/triggers_types/GMAIL_NEW_GMAIL_MESSAGE"},
		"Triggers.EnumTypes":         {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/triggers_types/list/enum"},
		"Triggers.UpsertInstance":    {Arguments: map[string]any{"trigger_slug": "GMAIL_NEW_GMAIL_MESSAGE", "connected_account_id": "ca_alice_gmail"}, Method: "POST", PathContains: "/api/v3.1/trigger_instances/GMAIL_NEW_GMAIL_MESSAGE/upsert", Confirmed: true},
		"Triggers.UpdateInstance":    {Arguments: map[string]any{"trigger_id": "trig_alice_1", "status": "disable"}, Method: "PATCH", PathContains: "/api/v3.1/trigger_instances/manage/trig_alice_1", Confirmed: true},
		"Triggers.DeleteInstance":    {Arguments: map[string]any{"trigger_id": "trig_alice_1"}, Method: "DELETE", PathContains: "/api/v3.1/trigger_instances/manage/trig_alice_1", Confirmed: true},
		"AuthConfigs.List":           {Arguments: map[string]any{}, Method: "GET", PathContains: "/api/v3.1/auth_configs"},
		"AuthConfigs.Get":            {Arguments: map[string]any{"auth_config_id": "ac_gmail"}, Method: "GET", PathContains: "/api/v3.1/auth_configs/ac_gmail"},
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		Probes:           probes,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
	})
}
