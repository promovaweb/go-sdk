package metaadsmcp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// testCall creates a local ToolCall with args for internal coverage tests.
func testCall(args map[string]any) sdkmcp.ToolCall {
	return sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "local"},
		Arguments: args,
	}
}

// findTool locates a tool by local name or fails the test.
func findTool(t *testing.T, tools []sdkmcp.Tool, name string) sdkmcp.Tool {
	t.Helper()
	for _, tl := range tools {
		if tl.Name == name {
			return tl
		}
	}
	t.Fatalf("tool %q not found", name)
	return sdkmcp.Tool{}
}

// newMockReg creates a custom-host AccountRegistry backed by an httptest.Server.
func newMockReg(t *testing.T, h http.HandlerFunc) *AccountRegistry {
	t.Helper()
	ts := httptest.NewServer(h)
	t.Cleanup(ts.Close)
	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "p",
		Label:              "Principal",
		APIKey:             composio.NewSecret("cmp_cov_123456"),
		UserID:             "u1",
		ConnectedAccountID: "ca1",
		ToolkitVersion:     metaads.DefaultVersion,
		BaseURL:            ts.URL,
		HTTPClient:         ts.Client(),
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return reg
}

// TestAccountsOptionsAndSecurityHelpers exercises all validation, money, and error helpers.
func TestAccountsOptionsAndSecurityHelpers(t *testing.T) {
	t.Parallel()

	// validateComposioBaseURL branches.
	for _, tc := range []struct {
		url    string
		custom bool
		ok     bool
	}{
		{"", false, true},
		{"https://backend.composio.dev", false, true},
		{"https://custom.example.com", false, false},
		{"https://custom.example.com", true, true},
		{"http://127.0.0.1:8080", true, true},
		{"http://localhost:8080", true, true},
		{"http://[::1]:8080", true, true},
		{"http://example.com", true, false},
		{"ftp://backend.composio.dev", true, false},
		{"https://user:pass@backend.composio.dev", true, false},
		{"://bad", true, false},
	} {
		err := validateComposioBaseURL(tc.url, tc.custom)
		if (err == nil) != tc.ok {
			t.Errorf("validateComposioBaseURL(%q, %v) = %v, want ok=%v", tc.url, tc.custom, err, tc.ok)
		}
	}

	// buildBoundClientWith error branches.
	baseEntry := accounts.Entry[accountConfig]{
		Alias: "a",
		Config: accountConfig{
			APIKey:             composio.NewSecret("k"),
			UserID:             "u1",
			ConnectedAccountID: "ca1",
			AllowCustomHosts:   true,
		},
	}
	for _, mutate := range []func(*accounts.Entry[accountConfig]){
		func(e *accounts.Entry[accountConfig]) { e.Config.APIKey = composio.Secret{} },
		func(e *accounts.Entry[accountConfig]) { e.Config.UserID = "" },
		func(e *accounts.Entry[accountConfig]) { e.Config.ConnectedAccountID = "" },
		func(e *accounts.Entry[accountConfig]) { e.Config.BaseURL = "ftp://bad" },
	} {
		e := baseEntry
		mutate(&e)
		if _, err := buildBoundClient(e); err == nil {
			t.Error("expected buildBoundClient error")
		}
	}
	if _, err := buildBoundClientWith(baseEntry, func(...composio.Option) (*composio.Client, error) {
		return nil, errors.New("boom")
	}, metaads.NewClient); err == nil {
		t.Error("expected composio constructor error")
	}
	if _, err := buildBoundClientWith(baseEntry, composio.NewClient, func(*composio.Client, ...metaads.Option) (*metaads.Client, error) {
		return nil, errors.New("boom")
	}); err == nil {
		t.Error("expected metaads constructor error")
	}

	// Registry & NewServer nil checks.
	reg := NewAccountRegistry(nil, WithCustomHosts())
	if _, err := NewServer(nil, nil); err == nil {
		t.Fatal("NewServer(nil) should error")
	}
	_ = Module(reg, nil, WithSpend(), WithPermanentDelete())
	if aliases, err := reg.ListAccounts(context.Background(), "nobody"); err != nil || len(aliases) != 0 {
		t.Fatalf("ListAccounts empty: %v %v", aliases, err)
	}
	if formatAccountDisplay(resolvedAccount{Alias: "a"}) != `"a"` {
		t.Fatal("formatAccountDisplay empty label should omit ()")
	}
	if formatAccountDisplay(resolvedAccount{Alias: "a", Label: "L"}) != `"a" ("L")` {
		t.Fatal("formatAccountDisplay with label")
	}

	// mapReadError & mapWriteError branches.
	if mapReadError(&metaads.ProviderError{Status: 400, Message: "bad"}) == nil {
		t.Fatal("ProviderError")
	}
	if mapReadError(&composio.ToolExecutionError{Message: "exec fail"}) == nil {
		t.Fatal("ToolExecutionError")
	}
	if mapReadError(&composio.APIError{StatusCode: 403}) == nil {
		t.Fatal("APIError")
	}
	if mapReadError(errors.New("dial")) == nil {
		t.Fatal("generic error")
	}
	if mapWriteError(metaads.ErrWriteResultUncertain, "hint") == nil {
		t.Fatal("ErrWriteResultUncertain")
	}
	if mapWriteError(&composio.APIError{StatusCode: 502}, "hint") == nil {
		t.Fatal("502 uncertain")
	}
	if mapWriteError(&metaads.ProviderError{Status: 400, Message: "bad"}, "hint") == nil {
		t.Fatal("400 write rejection")
	}

	// parseExactDecimalMoney exhaustive branches (BRL, JPY, overflow, malformed).
	if m, err := parseExactDecimalMoney("50.5", "BRL"); err != nil || m.MinorUnits != 5050 {
		t.Fatalf("50.5 BRL: %v %v", m, err)
	}
	if m, err := parseExactDecimalMoney("2000.00", "JPY"); err != nil || m.MinorUnits != 2000 {
		t.Fatalf("2000 JPY: %v %v", m, err)
	}
	for _, tc := range [][2]string{
		{"50.00", "ZZZ"},
		{"", "BRL"},
		{"-10.00", "BRL"},
		{"+10.00", "BRL"},
		{"1.2.3", "BRL"},
		{".50", "BRL"},
		{"12a.00", "BRL"},
		{"999999999999999999999999", "BRL"},
		{"50.", "BRL"},
		{"50.1a", "BRL"},
		{"2000.5", "JPY"},
		{"50.123", "BRL"},
		{"999999999999999", "BRL"},
		{"0.00", "BRL"},
	} {
		if _, err := parseExactDecimalMoney(tc[0], tc[1]); err == nil {
			t.Errorf("parseExactDecimalMoney(%q, %q) expected error", tc[0], tc[1])
		}
	}

	// formatMinorBudget, formatMoneyOrNone, parseOptionalMinor, jsonStringField, nextCursorAndComplete, normalizePageLimit, IDs.
	if formatMinorBudget("", "BRL") != "" || formatMinorBudget("bad", "BRL") != "bad" || !strings.Contains(formatMinorBudget("5000", ""), "unknown currency") {
		t.Fatal("formatMinorBudget")
	}
	if formatMoneyOrNone(nil) != "(none)" {
		t.Fatal("formatMoneyOrNone nil")
	}
	if m, err := parseOptionalMinor("", "daily_budget", "BRL"); err != nil || m != nil {
		t.Fatal("parseOptionalMinor empty")
	}
	if _, err := parseOptionalMinor("bad", "daily_budget", "BRL"); err == nil || !strings.Contains(err.Error(), "bad") {
		t.Fatal("parseOptionalMinor bad expected error citing received value")
	}
	if _, err := parseOptionalMinor("-500", "daily_budget", "BRL"); err == nil || !strings.Contains(err.Error(), "-500") {
		t.Fatal("parseOptionalMinor negative expected error citing received value")
	}
	if m, err := parseOptionalMinor("500", "daily_budget", "BRL"); err != nil || m == nil {
		t.Fatal("parseOptionalMinor valid")
	}
	if hasAdSetBudget(map[string]json.RawMessage{}) || hasAdSetBudget(map[string]json.RawMessage{"adsets": json.RawMessage(`"not-obj"`)}) {
		t.Fatal("hasAdSetBudget empty/invalid json")
	}
	mRaw := map[string]json.RawMessage{"a": json.RawMessage(`null`), "b": json.RawMessage(`123`)}
	if jsonStringField(mRaw, "missing") != "" || jsonStringField(mRaw, "a") != "" || jsonStringField(mRaw, "b") != "123" {
		t.Fatal("jsonStringField")
	}
	if _, ok := nextCursorAndComplete(graphPageEnvelope{}); !ok {
		t.Fatal("nil paging should be complete")
	}
	var envMore graphPageEnvelope
	_ = json.Unmarshal([]byte(`{"paging":{"cursors":{"after":"cur2"},"next":"https://graph.facebook.com/next"}}`), &envMore)
	if cur, ok := nextCursorAndComplete(envMore); ok || cur != "cur2" {
		t.Fatalf("nextCursorAndComplete more: %q %v", cur, ok)
	}
	var envDone graphPageEnvelope
	_ = json.Unmarshal([]byte(`{"paging":{"cursors":{"after":"cur2"}}}`), &envDone)
	if cur, ok := nextCursorAndComplete(envDone); !ok || cur != "" {
		t.Fatalf("nextCursorAndComplete done: %q %v", cur, ok)
	}
	if _, err := normalizePageLimit(-1); err == nil {
		t.Fatal("normalizePageLimit -1")
	}
	if n, err := normalizePageLimit(10); err != nil || n != 10 {
		t.Fatalf("normalizePageLimit 10: %d %v", n, err)
	}
	if _, err := validateNumericID("", "id"); err == nil {
		t.Fatal("validateNumericID empty")
	}
	if _, err := validateNumericID("12abc", "id"); err == nil {
		t.Fatal("validateNumericID non-digit")
	}
	if _, err := validateObjectOrAccountID("123", "id"); err != nil {
		t.Fatal("validateObjectOrAccountID numeric")
	}
	if _, err := campaignEffectiveStatusesForFilter("invalid"); err == nil {
		t.Fatal("campaignEffectiveStatusesForFilter invalid")
	}
	for _, f := range []string{"active", "paused", "issues", "paused_or_issues"} {
		if s, err := campaignEffectiveStatusesForFilter(f); err != nil || len(s) == 0 {
			t.Fatalf("filter %q: %v %v", f, s, err)
		}
	}
	func() {
		defer func() {
			if recover() == nil {
				t.Fatal("mustSchema should panic")
			}
		}()
		mustSchema(map[string]any{"bad": make(chan int)})
	}()
}

// TestOwnershipAndToolErrorBranches covers ownership mismatch, bad JSON, ID mismatch,
// and error branches across all default, optional, spend, and delete tools.
func TestOwnershipAndToolErrorBranches(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// Empty registry -> list_accounts + resolveAccount errors.
	emptyReg := NewAccountRegistry()
	defEmpty := defaultTools(emptyReg)
	if _, err := findTool(t, defEmpty, "list_accounts").Handler(ctx, testCall(nil)); err != nil {
		t.Fatalf("list_accounts: %v", err)
	}
	if _, err := resolveAccount(ctx, emptyReg, testCall(map[string]any{"account": 123})); err == nil {
		t.Fatal("bad account type")
	}
	for _, tl := range append(append(append(defaultTools(emptyReg)[1:], optionalWriteTools(emptyReg)...), spendTools(emptyReg)...), deleteTools(emptyReg)...) {
		if tl.Preview != nil {
			if _, err := tl.Preview(ctx, testCall(nil)); err == nil {
				t.Errorf("%s preview should fail without account", tl.Name)
			}
		}
		if _, err := tl.Handler(ctx, testCall(nil)); err == nil {
			t.Errorf("%s handler should fail without account", tl.Name)
		}
	}

	// Ownership failure cases: API error, wrong toolkit, missing/wrong user.
	caMode := "err"
	regOwn := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch caMode {
		case "err":
			w.WriteHeader(http.StatusInternalServerError)
		case "wrong_toolkit":
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"gmail"}}]}`))
		case "wrong_user":
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u2","toolkit":{"slug":"metaads"}}]}`))
		}
	})
	for _, m := range []string{"err", "wrong_toolkit", "wrong_user"} {
		caMode = m
		if _, err := resolveAccount(ctx, regOwn, testCall(nil)); err == nil {
			t.Errorf("resolveAccount(%s) expected error", m)
		}
	}

	// Upstream error + decode error + mismatch + edge cases server.
	execMode := "fail"
	reg := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		writeData := func(raw string) {
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":` + raw + `}`))
		}

		switch execMode {
		case "fail":
			_, _ = w.Write([]byte(`{"successful":false,"error":"provider rejected"}`))
		case "bad_json":
			writeData(`"not-json"`)
		case "mismatch":
			switch slug {
			case metaads.SlugGetObject:
				objID, _ := body.Arguments["object_id"].(string)
				switch objID {
				case "act_222":
					writeData(`{"id":"act_222","currency":"ZZZ"}`)
				case "1005":
					writeData(`{"id":"1005","name":"NoAcc"}`)
				default:
					writeData(`{"id":"9999"}`)
				}
			default:
				writeData(`{"data":[]}`)
			}
		case "write_fail":
			switch slug {
			case metaads.SlugGetObject:
				objID, _ := body.Arguments["object_id"].(string)
				switch objID {
				case "act_12345", "12345":
					writeData(`{"id":"act_12345","name":"Acc","currency":"BRL","timezone_name":"UTC"}`)
				case "1002":
					// Lifetime-only campaign to test switching lifetime -> daily.
					writeData(`{"id":"1002","name":"LifeCamp","status":"PAUSED","account_id":"12345","lifetime_budget":"20000","adsets":{"data":[]}}`)
				case "3001":
					// Standalone AD to test effective budget preview branches.
					writeData(`{"id":"3001","name":"Ad1","status":"PAUSED","account_id":"12345","adset_id":"2001","campaign_id":"1001"}`)
				case "2001":
					writeData(`{"id":"2001","name":"AdSet1","status":"ACTIVE","account_id":"12345","lifetime_budget":"10000"}`)
				case "3002":
					writeData(`{"id":"3002","name":"Ad2","status":"PAUSED","account_id":"12345","adset_id":"2002","campaign_id":"1001"}`)
				case "2002":
					writeData(`{"id":"2002","name":"AdSet2","status":"ACTIVE","account_id":"12345","daily_budget":"5000"}`)
				default:
					writeData(`{"id":"` + objID + `","name":"Camp","status":"PAUSED","account_id":"12345","daily_budget":"5000","adsets":{"data":[]}}`)
				}
			default:
				_, _ = w.Write([]byte(`{"successful":false,"error":"write failed"}`))
			}
		}
	})

	defTools := defaultTools(reg)
	optTools := optionalWriteTools(reg)
	spTools := spendTools(reg)
	delTools := deleteTools(reg)
	allWrite := append(append(optTools, spTools...), delTools...)

	// Invalid arg checks + upstream failures on default tools.
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"list_ad_accounts", map[string]any{"limit": 999}},
		{"list_ad_accounts", map[string]any{}},
		{"get_insights", map[string]any{"object_id": "bad!"}},
		{"get_insights", map[string]any{"object_id": "act_12345", "max_rows": 999}},
		{"get_insights", map[string]any{"object_id": "act_12345", "since": "2027-01-01", "until": "2027-01-07"}},
		{"list_campaigns", map[string]any{"ad_account_id": "bad"}},
		{"list_campaigns", map[string]any{"ad_account_id": "act_12345", "limit": 999}},
		{"list_campaigns", map[string]any{"ad_account_id": "act_12345", "status_filter": "bad"}},
		{"list_campaigns", map[string]any{"ad_account_id": "act_12345"}},
		{"list_ad_sets", map[string]any{"ad_account_id": "bad"}},
		{"list_ad_sets", map[string]any{"ad_account_id": "act_12345", "limit": 999}},
		{"list_ad_sets", map[string]any{"ad_account_id": "act_12345", "status_filter": "bad"}},
		{"list_ad_sets", map[string]any{"ad_account_id": "act_12345"}},
		{"list_ads", map[string]any{"ad_account_id": "bad"}},
		{"list_ads", map[string]any{"ad_account_id": "act_12345", "limit": 999}},
		{"list_ads", map[string]any{"ad_account_id": "act_12345"}},
		{"get_object", map[string]any{"object_id": "bad"}},
		{"get_object", map[string]any{"object_id": "1001"}},
		{"list_activities", map[string]any{"object_id": "bad"}},
		{"list_activities", map[string]any{"object_id": "act_12345", "limit": 999}},
		{"list_activities", map[string]any{"object_id": "act_12345"}},
	} {
		if _, err := findTool(t, defTools, tc.name).Handler(ctx, testCall(tc.args)); err == nil {
			t.Errorf("default %s(%v) expected error", tc.name, tc.args)
		}
	}

	// Bad JSON decode branches on default tools + fetchObjectStrict/fetchAdAccountCurrency.
	execMode = "bad_json"
	for _, tc := range []struct {
		name string
		args map[string]any
	}{
		{"list_ad_accounts", map[string]any{}},
		{"list_ads", map[string]any{"ad_account_id": "act_12345"}},
		{"get_object", map[string]any{"object_id": "1001"}},
		{"list_activities", map[string]any{"object_id": "act_12345"}},
	} {
		if _, err := findTool(t, defTools, tc.name).Handler(ctx, testCall(tc.args)); err == nil {
			t.Errorf("bad_json %s expected error", tc.name)
		}
	}
	acc, _ := reg.Resolve("local", "p")
	if _, _, err := fetchAdAccountCurrency(ctx, acc.Client.metaads, "bad"); err == nil {
		t.Error("fetchAdAccountCurrency bad id")
	}
	if _, _, err := fetchAdAccountCurrency(ctx, acc.Client.metaads, "act_12345"); err == nil {
		t.Error("fetchAdAccountCurrency bad json")
	}

	// Mismatch & unknown currency branches.
	execMode = "mismatch"
	if _, err := fetchObjectStrict(ctx, acc.Client.metaads, "1001", "id"); err == nil {
		t.Error("fetchObjectStrict mismatch")
	}
	if _, _, err := fetchAdAccountCurrency(ctx, acc.Client.metaads, "act_12345"); err == nil {
		t.Error("fetchAdAccountCurrency mismatch")
	}
	if _, _, err := fetchAdAccountCurrency(ctx, acc.Client.metaads, "act_222"); err == nil {
		t.Error("fetchAdAccountCurrency unknown currency")
	}
	if _, _, _, _, _, err := prepareBudgetChange(ctx, acc.Client.metaads, testCall(map[string]any{"campaign_id": "1005", "currency": "BRL", "daily_budget": "10.00"})); err == nil {
		t.Error("prepareBudgetChange missing account_id")
	}

	// Write/spend/delete validation + write failure branches.
	execMode = "write_fail"
	runBothErr := func(name string, args map[string]any) {
		t.Helper()
		tl := findTool(t, allWrite, name)
		if _, err := tl.Preview(ctx, testCall(args)); err == nil {
			t.Errorf("%s preview(%v) expected error", name, args)
		}
		if _, err := tl.Handler(ctx, testCall(args)); err == nil {
			t.Errorf("%s handler(%v) expected error", name, args)
		}
	}

	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "bad"})
	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "act_12345"})
	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "act_12345", "name": "C"})
	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "act_12345", "name": "C", "objective": "OUTCOME_SALES", "currency": "USD"})
	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "act_12345", "name": "C", "objective": "OUTCOME_SALES", "daily_budget": "10.00", "lifetime_budget": "20.00"})
	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "act_12345", "name": "C", "objective": "OUTCOME_SALES", "daily_budget": "bad"})
	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "act_12345", "name": "C", "objective": "OUTCOME_SALES", "lifetime_budget": "bad"})
	if _, err := findTool(t, allWrite, "create_paused_campaign").Handler(ctx, testCall(map[string]any{"ad_account_id": "act_12345", "name": "C", "objective": "OUTCOME_SALES"})); err == nil {
		t.Error("create_paused_campaign write fail")
	}

	runBothErr("pause_object", map[string]any{"object_id": "bad"})
	if _, err := findTool(t, allWrite, "pause_object").Handler(ctx, testCall(map[string]any{"object_id": "1001"})); err == nil {
		t.Error("pause_object write fail")
	}

	runBothErr("rename_object", map[string]any{"object_id": "bad"})
	runBothErr("rename_object", map[string]any{"object_id": "1001"})
	runBothErr("rename_object", map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})
	if _, err := findTool(t, allWrite, "rename_object").Handler(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN", "new_name": "N"})); err == nil {
		t.Error("rename_object write fail")
	}

	runBothErr("activate_object", map[string]any{"object_id": "bad"})
	runBothErr("activate_object", map[string]any{"object_id": "1001"})
	if _, err := findTool(t, allWrite, "activate_object").Preview(ctx, testCall(map[string]any{"object_id": "1002", "object_type": "CAMPAIGN"})); err != nil {
		t.Errorf("activate lifetime preview: %v", err)
	}
	if _, err := findTool(t, allWrite, "activate_object").Preview(ctx, testCall(map[string]any{"object_id": "3001", "object_type": "AD"})); err != nil {
		t.Errorf("activate standalone AD effective_lifetime preview: %v", err)
	}
	if _, err := findTool(t, allWrite, "activate_object").Preview(ctx, testCall(map[string]any{"object_id": "3002", "object_type": "AD"})); err != nil {
		t.Errorf("activate standalone AD effective_daily preview: %v", err)
	}
	if _, err := findTool(t, allWrite, "activate_object").Handler(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil {
		t.Error("activate_object write fail")
	}

	runBothErr("adjust_budget", map[string]any{"campaign_id": "bad"})
	runBothErr("adjust_budget", map[string]any{"campaign_id": "1001", "currency": "BRL"})
	runBothErr("adjust_budget", map[string]any{"campaign_id": "1001", "currency": "BRL", "daily_budget": "10.00", "lifetime_budget": "20.00"})
	runBothErr("adjust_budget", map[string]any{"campaign_id": "1001", "daily_budget": "10.00"})
	runBothErr("adjust_budget", map[string]any{"campaign_id": "1001", "currency": "BRL", "lifetime_budget": "bad"})
	runBothErr("adjust_budget", map[string]any{"campaign_id": "1001", "currency": "BRL", "spend_cap": "bad"})
	if p, err := findTool(t, allWrite, "adjust_budget").Preview(ctx, testCall(map[string]any{"campaign_id": "1002", "currency": "BRL", "daily_budget": "50.00"})); err != nil || !strings.Contains(p.Summary, "SWITCHING from lifetime") {
		t.Fatalf("adjust_budget lifetime->daily switch preview: %v %v", p, err)
	}
	if _, err := findTool(t, allWrite, "adjust_budget").Handler(ctx, testCall(map[string]any{"campaign_id": "1001", "currency": "BRL", "daily_budget": "80.00"})); err == nil {
		t.Error("adjust_budget write fail")
	}

	runBothErr("delete_object", map[string]any{"object_id": "bad"})
	runBothErr("delete_object", map[string]any{"object_id": "1001"})
	if _, err := findTool(t, allWrite, "delete_object").Handler(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil {
		t.Error("delete_object write fail")
	}

	// ListCampaigns / ListAdSets list-call failure after currency succeeds.
	if _, err := findTool(t, defTools, "list_campaigns").Handler(ctx, testCall(map[string]any{"ad_account_id": "act_12345"})); err == nil {
		t.Error("list_campaigns exec fail")
	}
	if _, err := findTool(t, defTools, "list_ad_sets").Handler(ctx, testCall(map[string]any{"ad_account_id": "act_12345"})); err == nil {
		t.Error("list_ad_sets exec fail")
	}

	// Bad JSON on ListCampaigns & ListAdSets after currency succeeds.
	regBadList := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, metaads.SlugGetObject) {
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"act_12345","currency":"BRL"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":"not-json"}`))
	})
	defBadList := defaultTools(regBadList)
	if _, err := findTool(t, defBadList, "list_campaigns").Handler(ctx, testCall(map[string]any{"ad_account_id": "act_12345"})); err == nil {
		t.Error("list_campaigns bad json")
	}
	if _, err := findTool(t, defBadList, "list_ad_sets").Handler(ctx, testCall(map[string]any{"ad_account_id": "act_12345"})); err == nil {
		t.Error("list_ad_sets bad json")
	}

	// Upstream fail on Preview & Handler object/account fetches.
	execMode = "fail"
	if _, _, err := fetchAdAccountCurrency(ctx, acc.Client.metaads, "act_12345"); err == nil {
		t.Error("fetchAdAccountCurrency upstream fail")
	}
	runBothErr("create_paused_campaign", map[string]any{"ad_account_id": "act_12345", "name": "C", "objective": "OUTCOME_SALES"})
	runBothErr("pause_object", map[string]any{"object_id": "1001"})
	runBothErr("rename_object", map[string]any{"object_id": "1001", "object_type": "CAMPAIGN", "new_name": "N"})
	runBothErr("activate_object", map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})
	runBothErr("adjust_budget", map[string]any{"campaign_id": "1001", "currency": "BRL", "daily_budget": "10.00"})
	runBothErr("delete_object", map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})

	// Mismatch on currency lookup inside prepareBudgetChange (account_id="222" -> unknown currency).
	regBadCur := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/") {
		case metaads.SlugGetObject:
			switch body.Arguments["object_id"] {
			case "act_222":
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"act_222","currency":"ZZZ"}}`))
			case "act_12345", "12345":
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"act_12345","currency":"BRL","timezone_name":"UTC"}}`))
			case "1009":
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"1009","name":"Camp","status":"PAUSED","account_id":"222"}}`))
			default:
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"1010","name":"EmptyChild","status":"PAUSED","account_id":"12345","adsets":{"data":[]}}}`))
			}
		case metaads.SlugGetInsights:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"data":[]}}`))
		case metaads.SlugSetAdObjectStatus:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"success":true}}`))
		}
	})
	accBadCur, _ := regBadCur.Resolve("local", "p")
	if _, _, _, _, _, err := prepareBudgetChange(ctx, accBadCur.Client.metaads, testCall(map[string]any{"campaign_id": "1009", "currency": "BRL", "daily_budget": "10.00"})); err == nil {
		t.Error("prepareBudgetChange unknown currency")
	}
	// get_insights with explicit since/until + activate_object with empty WillSpendIDs.
	if _, err := findTool(t, defaultTools(regBadCur), "get_insights").Handler(ctx, testCall(map[string]any{"object_id": "act_12345", "since": "2027-01-01", "until": "2027-01-07"})); err != nil {
		t.Errorf("get_insights since/until: %v", err)
	}
	if _, err := findTool(t, spendTools(regBadCur), "activate_object").Handler(ctx, testCall(map[string]any{"object_id": "1010", "object_type": "CAMPAIGN"})); err != nil {
		t.Errorf("activate_object empty willSpend: %v", err)
	}
}

// TestAdjustBudgetUnknownCurrentLargeIncreaseAndActiveCampaign verifies R11:
// unreadable/negative current budget values are refused citing the received
// value, >= 2x increases display a prominent warning with the exact difference,
// active campaigns highlight immediate spend, and ad-set-level campaigns report
// that budget is managed at ad set level instead of "(none)".
func TestAdjustBudgetUnknownCurrentLargeIncreaseAndActiveCampaign(t *testing.T) {
	ctx := context.Background()

	var campPayload string
	reg := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch body.Arguments["object_id"] {
		case "act_12345", "12345":
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"act_12345","currency":"BRL","timezone_name":"UTC"}}`))
		default:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":` + campPayload + `}`))
		}
	})
	adjTool := findTool(t, spendTools(reg), "adjust_budget")

	// 1. Unreadable daily_budget, lifetime_budget, and spend_cap must be refused citing received value.
	for _, tc := range []struct {
		payload string
		wantVal string
	}{
		{`{"id":"1001","name":"Camp","status":"PAUSED","account_id":"12345","daily_budget":"80.00"}`, "80.00"},
		{`{"id":"1001","name":"Camp","status":"PAUSED","account_id":"12345","daily_budget":"-500"}`, "-500"},
		{`{"id":"1001","name":"Camp","status":"PAUSED","account_id":"12345","lifetime_budget":"corrupt"}`, "corrupt"},
		{`{"id":"1001","name":"Camp","status":"PAUSED","account_id":"12345","spend_cap":"-1"}`, "-1"},
	} {
		campPayload = tc.payload
		_, err := adjTool.Preview(ctx, testCall(map[string]any{
			"campaign_id":  "1001",
			"currency":     "BRL",
			"daily_budget": "100.00",
		}))
		if err == nil || !strings.Contains(err.Error(), tc.wantVal) {
			t.Errorf("payload %s: expected error citing %q, got %v", tc.payload, tc.wantVal, err)
		}
	}

	// 2. Active campaign + >= 2x budget increase (80.00 -> 8000.00, decimal comma mistake).
	campPayload = `{"id":"1001","name":"Camp Ativa","status":"ACTIVE","effective_status":"ACTIVE","account_id":"12345","daily_budget":"8000"}`
	prevActive, err := adjTool.Preview(ctx, testCall(map[string]any{
		"campaign_id":  "1001",
		"currency":     "BRL",
		"daily_budget": "8000.00",
	}))
	if err != nil {
		t.Fatalf("active large increase preview: %v", err)
	}
	for _, want := range []string{`status="ACTIVE"`, "ACTIVE CAMPAIGN WARNING", "LARGE INCREASE (>= 2x)", "+BRL 7920.00"} {
		if !strings.Contains(prevActive.Summary, want) {
			t.Errorf("active large increase preview missing %q: %s", want, prevActive.Summary)
		}
	}

	// 3. Ad-set-level budget (ABO) without campaign-level budget and missing status.
	campPayload = `{"id":"1001","name":"Camp ABO","account_id":"12345","adsets":{"data":[{"id":"2001","daily_budget":"5000"}]}}`
	prevABO, err := adjTool.Preview(ctx, testCall(map[string]any{
		"campaign_id":  "1001",
		"currency":     "BRL",
		"daily_budget": "100.00",
	}))
	if err != nil {
		t.Fatalf("ABO preview: %v", err)
	}
	if !strings.Contains(prevABO.Summary, "set at ad set level") || strings.Contains(prevABO.Summary, "(none)") {
		t.Errorf("ABO preview should state ad set level instead of (none): %s", prevABO.Summary)
	}
	if !strings.Contains(prevABO.Summary, `status="UNKNOWN"`) {
		t.Errorf(`missing status should show status="UNKNOWN": %s`, prevABO.Summary)
	}
}

// TestObjectTypeVerificationChildBudgetSummaryAndStateGuards verifies R12:
// real object_type verification in preview and handler (rejecting mismatches
// and unverifiable types), child listing by name with exact daily sum or
// unknown total (never zero), and refusal of already-ACTIVE activation or
// already-PAUSED pause.
func TestObjectTypeVerificationChildBudgetSummaryAndStateGuards(t *testing.T) {
	ctx := context.Background()

	// Unit coverage for inferMetaObjectType and summarizeWillSpendChildren.
	for _, tc := range []struct {
		obj  map[string]json.RawMessage
		want string
	}{
		{map[string]json.RawMessage{"object_type": json.RawMessage(`"CAMPAIGN"`)}, "CAMPAIGN"},
		{map[string]json.RawMessage{"object_type": json.RawMessage(`"adset"`)}, "AD_SET"},
		{map[string]json.RawMessage{"object_type": json.RawMessage(`"adcreative"`)}, "AD_CREATIVE"},
		{map[string]json.RawMessage{"object_type": json.RawMessage(`"customaudience"`)}, "CUSTOM_AUDIENCE"},
		{map[string]json.RawMessage{"adset_id": json.RawMessage(`"2001"`)}, "AD"},
		{map[string]json.RawMessage{"campaign_id": json.RawMessage(`"1001"`)}, "AD_SET"},
		{map[string]json.RawMessage{"objective": json.RawMessage(`"OUTCOME_SALES"`)}, "CAMPAIGN"},
		{map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[]}`)}, "CAMPAIGN"},
		{map[string]json.RawMessage{"object_story_spec": json.RawMessage(`{}`)}, "AD_CREATIVE"},
		{map[string]json.RawMessage{"subtype": json.RawMessage(`"CUSTOM"`)}, "CUSTOM_AUDIENCE"},
		{map[string]json.RawMessage{"id": json.RawMessage(`"1"`)}, ""},
	} {
		if got := inferMetaObjectType(tc.obj); got != tc.want {
			t.Errorf("inferMetaObjectType(%v) = %q, want %q", tc.obj, got, tc.want)
		}
	}

	// Unit coverage for objectFieldsForType: only documented fields per type.
	for _, tc := range []struct {
		typ      string
		children bool
		wantHas  []string
		wantNo   []string
	}{
		{"CAMPAIGN", false, []string{"objective", "effective_status"}, []string{"adsets"}},
		{"CAMPAIGN", true, []string{"objective", "adsets.limit(100)", "ads.limit(100)"}, nil},
		{"AD_SET", false, []string{"campaign_id", "effective_status"}, []string{"objective", "ads.limit"}},
		{"AD_SET", true, []string{"campaign_id", "ads.limit(100)"}, []string{"objective"}},
		{"AD", true, []string{"adset_id", "campaign_id", "effective_status"}, []string{"objective"}},
		{"AD_CREATIVE", true, []string{"status", "object_story_spec"}, []string{"effective_status", "objective"}},
		{"CUSTOM_AUDIENCE", true, []string{"subtype"}, []string{"status", "effective_status", "objective"}},
	} {
		got, err := objectFieldsForType(tc.typ, tc.children)
		if err != nil {
			t.Fatalf("objectFieldsForType(%q, %v) error: %v", tc.typ, tc.children, err)
		}
		for _, want := range tc.wantHas {
			if !strings.Contains(got, want) {
				t.Errorf("objectFieldsForType(%q, %v) = %q, missing %q", tc.typ, tc.children, got, want)
			}
		}
		for _, forbid := range tc.wantNo {
			if strings.Contains(got, forbid) {
				t.Errorf("objectFieldsForType(%q, %v) = %q, must not request %q", tc.typ, tc.children, got, forbid)
			}
		}
	}
	if _, err := objectFieldsForType("UNKNOWN_TYPE", false); err == nil {
		t.Fatal("objectFieldsForType(UNKNOWN_TYPE) expected error")
	}

	campDaily := &metaads.Money{MinorUnits: 5000, Currency: "BRL"}
	// Missing or unreadable adsets must warn and report unknown (never partial sum or "none").
	if desc, tot := summarizeWillSpendChildren(map[string]json.RawMessage{}, campDaily, "BRL"); !strings.Contains(desc, "WARNING:") || !strings.Contains(tot, "unknown") {
		t.Fatalf("missing adsets must warn and report unknown: desc=%q tot=%q", desc, tot)
	}
	if desc, tot := summarizeWillSpendChildren(map[string]json.RawMessage{"adsets": json.RawMessage(`"not-an-object"`)}, campDaily, "BRL"); !strings.Contains(desc, "WARNING:") || !strings.Contains(tot, "unknown") {
		t.Fatalf("unreadable adsets must warn and report unknown: desc=%q tot=%q", desc, tot)
	}
	// Paginated adsets must warn and report unknown (never a partial sum).
	paginatedAdSets := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"Conjunto A","status":"ACTIVE","daily_budget":"3000"}],"paging":{"next":"https://graph.facebook.com/next"}}`)}
	if desc, tot := summarizeWillSpendChildren(paginatedAdSets, nil, "BRL"); !strings.Contains(desc, "WARNING:") || !strings.Contains(tot, "unknown") || strings.Contains(tot, "30.00") {
		t.Fatalf("paginated adsets must warn and report unknown (never partial sum): desc=%q tot=%q", desc, tot)
	}
	// Paginated nested ads inside an active ad set must warn about unlisted ads.
	paginatedAds := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"Conjunto A","status":"ACTIVE","daily_budget":"3000","ads":{"data":[{"id":"3001","name":"Anuncio 1","status":"ACTIVE"}],"paging":{"next":"https://graph.facebook.com/next"}}}]}`)}
	if desc, _ := summarizeWillSpendChildren(paginatedAds, nil, "BRL"); !strings.Contains(desc, "WARNING:") || !strings.Contains(desc, "more ads exist") {
		t.Fatalf("paginated nested ads must warn: desc=%q", desc)
	}
	// Unreadable nested ads inside an active ad set must also warn.
	badAds := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"Conjunto A","status":"ACTIVE","daily_budget":"3000","ads":"bad"}]}`)}
	if desc, _ := summarizeWillSpendChildren(badAds, nil, "BRL"); !strings.Contains(desc, "WARNING:") {
		t.Fatalf("unreadable nested ads must warn: desc=%q", desc)
	}
	if _, tot := summarizeWillSpendChildren(map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[]}`)}, campDaily, "BRL"); !strings.Contains(tot, "BRL 50.00") {
		t.Fatalf("empty adsets with campDaily: %q", tot)
	}
	if _, tot := summarizeWillSpendChildren(map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[]}`)}, nil, "BRL"); !strings.Contains(tot, "unknown") {
		t.Fatalf("empty adsets without campDaily: %q", tot)
	}
	// Only paused children -> no active ad sets.
	pausedOnly := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"P","status":"PAUSED"}]}`)}
	if _, tot := summarizeWillSpendChildren(pausedOnly, campDaily, "BRL"); !strings.Contains(tot, "BRL 50.00") {
		t.Fatalf("paused only with campDaily: %q", tot)
	}
	if _, tot := summarizeWillSpendChildren(pausedOnly, nil, "BRL"); !strings.Contains(tot, "unknown") {
		t.Fatalf("paused only without campDaily: %q", tot)
	}
	// Active children with readable daily budgets -> exact sum in BRL.
	twoDaily := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"Conjunto A","status":"ACTIVE","daily_budget":"3000","ads":{"data":[{"id":"3001","name":"Anuncio 1","status":"ACTIVE"}]}},{"id":"2002","name":"Conjunto B","status":"ACTIVE","daily_budget":"4500"}]}`)}
	names, tot := summarizeWillSpendChildren(twoDaily, nil, "BRL")
	if !strings.Contains(names, "Conjunto A") || !strings.Contains(names, "Conjunto B") || !strings.Contains(names, "Anuncio 1") || !strings.Contains(tot, "BRL 75.00") {
		t.Fatalf("two daily children: names=%q tot=%q", names, tot)
	}
	// Active child with unreadable budget -> total is unknown, never 0.
	unreadableChild := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"Conjunto X","status":"ACTIVE","daily_budget":"bad"}]}`)}
	if _, tot := summarizeWillSpendChildren(unreadableChild, nil, "BRL"); !strings.Contains(tot, "unknown") || strings.Contains(tot, "0.00") {
		t.Fatalf("unreadable child must report unknown, never zero: %q", tot)
	}
	// Active child with lifetime budget only (no campaign daily) -> unknown daily total.
	lifeChild := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"Conjunto Life","status":"ACTIVE","lifetime_budget":"10000"}]}`)}
	if _, tot := summarizeWillSpendChildren(lifeChild, nil, "BRL"); !strings.Contains(tot, "unknown") {
		t.Fatalf("lifetime child without campDaily: %q", tot)
	}
	// Active child without budget + with/without campaign daily.
	noBudgetChild := map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"Conjunto CBO","status":"ACTIVE"}]}`)}
	if desc, tot := summarizeWillSpendChildren(noBudgetChild, campDaily, "BRL"); !strings.Contains(desc, "uses campaign budget") || !strings.Contains(tot, "BRL 50.00") {
		t.Fatalf("CBO child: desc=%q tot=%q", desc, tot)
	}
	if _, tot := summarizeWillSpendChildren(noBudgetChild, nil, "BRL"); !strings.Contains(tot, "unknown") {
		t.Fatalf("no budget child without campDaily: %q", tot)
	}

	// End-to-end tool tests: type mismatch, unverifiable type, already ACTIVE, already PAUSED, AD_SET/AD activate preview.
	var objPayload string
	reg := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch body.Arguments["object_id"] {
		case "act_12345", "12345":
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"act_12345","currency":"BRL","timezone_name":"UTC"}}`))
		case "2001":
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"2001","name":"Conjunto 1","status":"PAUSED","campaign_id":"1001","account_id":"12345","daily_budget":"2500","ads":{"data":[]}}}`))
		case "3001":
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"3001","name":"Ad 1","status":"PAUSED","adset_id":"2001","campaign_id":"1001","account_id":"12345"}}`))
		default:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":` + objPayload + `}`))
		}
	})
	actTool := findTool(t, spendTools(reg), "activate_object")
	renTool := findTool(t, optionalWriteTools(reg), "rename_object")
	delTool := findTool(t, deleteTools(reg), "delete_object")
	pauseTool := findTool(t, optionalWriteTools(reg), "pause_object")

	// Unsupported object_type refused in preview & handler before calling Meta API.
	for _, tl := range []sdkmcp.Tool{actTool, renTool, delTool} {
		args := map[string]any{"object_id": "1001", "object_type": "UNSUPPORTED_TYPE", "new_name": "X"}
		if _, err := tl.Preview(ctx, testCall(args)); err == nil {
			t.Errorf("%s preview unsupported object_type expected error", tl.Name)
		}
		if _, err := tl.Handler(ctx, testCall(args)); err == nil {
			t.Errorf("%s handler unsupported object_type expected error", tl.Name)
		}
	}

	// Swapped object_type (campaign 1001 requested as AD) refused in preview & handler for activate, rename, delete.
	objPayload = `{"id":"1001","name":"Camp","status":"PAUSED","objective":"OUTCOME_SALES","account_id":"12345"}`
	for _, tl := range []sdkmcp.Tool{actTool, renTool, delTool} {
		args := map[string]any{"object_id": "1001", "object_type": "AD", "new_name": "X"}
		if _, err := tl.Preview(ctx, testCall(args)); err == nil || !strings.Contains(err.Error(), "CAMPAIGN") {
			t.Errorf("%s preview mismatch expected CAMPAIGN error, got %v", tl.Name, err)
		}
		if _, err := tl.Handler(ctx, testCall(args)); err == nil || !strings.Contains(err.Error(), "CAMPAIGN") {
			t.Errorf("%s handler mismatch expected CAMPAIGN error, got %v", tl.Name, err)
		}
	}

	// Unverifiable object_type refused in preview & handler.
	objPayload = `{"id":"1001","name":"Mystery","status":"PAUSED","account_id":"12345"}`
	if _, err := delTool.Preview(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil {
		t.Error("delete preview unverifiable type expected error")
	}

	// Already ACTIVE refused on activate_object (preview & handler).
	objPayload = `{"id":"1001","name":"Camp Ativa","status":"ACTIVE","objective":"OUTCOME_SALES","account_id":"12345"}`
	if _, err := actTool.Preview(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil || !strings.Contains(err.Error(), "already ACTIVE") {
		t.Errorf("activate already ACTIVE preview: %v", err)
	}
	if _, err := actTool.Handler(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil || !strings.Contains(err.Error(), "already ACTIVE") {
		t.Errorf("activate already ACTIVE handler: %v", err)
	}

	// Already PAUSED refused on pause_object (preview & handler).
	objPayload = `{"id":"1001","name":"Camp Pausada","status":"PAUSED","objective":"OUTCOME_SALES","account_id":"12345"}`
	if _, err := pauseTool.Preview(ctx, testCall(map[string]any{"object_id": "1001"})); err == nil || !strings.Contains(err.Error(), "already PAUSED") {
		t.Errorf("pause already PAUSED preview: %v", err)
	}
	if _, err := pauseTool.Handler(ctx, testCall(map[string]any{"object_id": "1001"})); err == nil || !strings.Contains(err.Error(), "already PAUSED") {
		t.Errorf("pause already PAUSED handler: %v", err)
	}

	// AD_SET and standalone AD activate previews exercise non-campaign dailyTotalText branches.
	if prev, err := actTool.Preview(ctx, testCall(map[string]any{"object_id": "2001", "object_type": "AD_SET"})); err != nil || !strings.Contains(prev.Summary, "BRL 25.00") {
		t.Errorf("AD_SET activate preview: %v %v", prev.Summary, err)
	}
	if prev, err := actTool.Preview(ctx, testCall(map[string]any{"object_id": "3001", "object_type": "AD"})); err != nil || !strings.Contains(prev.Summary, "BRL 25.00") {
		t.Errorf("AD activate preview: %v %v", prev.Summary, err)
	}

	// ActivateObject dry-run error after type verification passes (missing account_id).
	objPayload = `{"id":"1001","name":"NoAccount","status":"PAUSED","objective":"OUTCOME_SALES"}`
	if _, err := actTool.Preview(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil {
		t.Error("activate preview missing account_id expected error")
	}

	// pause_object Handler write error on an ACTIVE object (reaches PauseObject call).
	regPauseFail := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		if strings.HasSuffix(r.URL.Path, metaads.SlugGetObject) {
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"1001","name":"ActiveCamp","status":"ACTIVE","objective":"OUTCOME_SALES"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"successful":false,"error":"pause failed"}`))
	})
	if _, err := findTool(t, optionalWriteTools(regPauseFail), "pause_object").Handler(ctx, testCall(map[string]any{"object_id": "1001"})); err == nil {
		t.Error("pause_object handler upstream failure expected error")
	}
}

// TestDeleteObjectChildrenUsageAndUncertainWriteResponses verifies R13:
// campaign/ad-set deletion previews list all children with name and status and
// refuse when child lists are missing/paginated; active objects highlight
// spending; audience/creative previews report referencing ads or unknown usage;
// and write/spend/delete handlers return uncertain_outcome on false/missing/mismatched responses.
func TestDeleteObjectChildrenUsageAndUncertainWriteResponses(t *testing.T) {
	ctx := context.Background()

	// Unit coverage of summarizeDeleteImpact across all object types and failure modes.
	for _, bad := range []struct {
		typ string
		obj map[string]json.RawMessage
	}{
		{"CAMPAIGN", map[string]json.RawMessage{}},
		{"CAMPAIGN", map[string]json.RawMessage{"adsets": json.RawMessage(`"bad"`)}},
		{"CAMPAIGN", map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[],"paging":{"next":"https://graph.facebook.com/next"}}`)}},
		{"CAMPAIGN", map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"A","status":"ACTIVE","ads":"bad"}]}`)}},
		{"CAMPAIGN", map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[{"id":"2001","name":"A","status":"ACTIVE","ads":{"data":[],"paging":{"next":"https://graph.facebook.com/next"}}}]}`)}},
		{"AD_SET", map[string]json.RawMessage{}},
		{"AD_SET", map[string]json.RawMessage{"ads": json.RawMessage(`"bad"`)}},
		{"AD_SET", map[string]json.RawMessage{"ads": json.RawMessage(`{"data":[],"paging":{"next":"https://graph.facebook.com/next"}}`)}},
	} {
		if _, err := summarizeDeleteImpact(bad.obj, bad.typ); err == nil {
			t.Errorf("summarizeDeleteImpact(%s, %v) expected refusal", bad.typ, bad.obj)
		}
	}
	if txt, err := summarizeDeleteImpact(map[string]json.RawMessage{"adsets": json.RawMessage(`{"data":[]}`)}, "CAMPAIGN"); err != nil || !strings.Contains(txt, "children_deleted=[none]") {
		t.Fatalf("empty campaign children: %q %v", txt, err)
	}
	if txt, err := summarizeDeleteImpact(map[string]json.RawMessage{"ads": json.RawMessage(`{"data":[{"id":"3001","name":"Ad 1","status":"ACTIVE"}]}`)}, "AD_SET"); err != nil || !strings.Contains(txt, "Ad 1") || !strings.Contains(txt, "ACTIVE") {
		t.Fatalf("ad set children: %q %v", txt, err)
	}
	if txt, err := summarizeDeleteImpact(map[string]json.RawMessage{"ads": json.RawMessage(`{"data":[{"id":"3001","name":"Ad Usando","status":"ACTIVE"}]}`)}, "CUSTOM_AUDIENCE"); err != nil || !strings.Contains(txt, "IN-USE WARNING") || !strings.Contains(txt, "Ad Usando") {
		t.Fatalf("audience in use: %q %v", txt, err)
	}
	if txt, err := summarizeDeleteImpact(map[string]json.RawMessage{}, "AD_CREATIVE"); err != nil || !strings.Contains(txt, "usage_check=unknown") {
		t.Fatalf("creative unknown usage: %q %v", txt, err)
	}
	if txt, err := summarizeDeleteImpact(map[string]json.RawMessage{}, "AD"); err != nil || !strings.Contains(txt, "children_deleted=[none]") {
		t.Fatalf("ad delete impact: %q %v", txt, err)
	}

	// End-to-end delete preview (ACTIVE campaign with children + missing children refusal) and uncertain write responses.
	var objPayload string
	var writeResp string
	reg := newMockReg(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca1","user_id":"u1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		switch slug {
		case metaads.SlugGetObject:
			if body.Arguments["object_id"] == "act_12345" || body.Arguments["object_id"] == "12345" {
				_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":{"id":"act_12345","currency":"BRL","timezone_name":"UTC"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":` + objPayload + `}`))
		default:
			_, _ = w.Write([]byte(`{"successful":true,"log_id":"l1","data":` + writeResp + `}`))
		}
	})
	delTool := findTool(t, deleteTools(reg), "delete_object")
	renTool := findTool(t, optionalWriteTools(reg), "rename_object")

	// ACTIVE campaign preview lists children + ACTIVE SPEND WARNING.
	objPayload = `{"id":"1001","name":"Camp Ativa","status":"ACTIVE","effective_status":"ACTIVE","objective":"OUTCOME_SALES","account_id":"12345","adsets":{"data":[{"id":"2001","name":"Conjunto 1","status":"ACTIVE","ads":{"data":[{"id":"3001","name":"Ad 1","status":"ACTIVE"}]}}]}}`
	prevAct, err := delTool.Preview(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"}))
	if err != nil {
		t.Fatalf("delete ACTIVE campaign preview: %v", err)
	}
	for _, want := range []string{"Conjunto 1", "Ad 1", "ACTIVE SPEND WARNING"} {
		if !strings.Contains(prevAct.Summary, want) {
			t.Errorf("delete ACTIVE preview missing %q: %s", want, prevAct.Summary)
		}
	}

	// Campaign missing adsets in preview -> refused.
	objPayload = `{"id":"1001","name":"Camp Sem Filhos","status":"PAUSED","objective":"OUTCOME_SALES","account_id":"12345"}`
	if _, err := delTool.Preview(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil {
		t.Error("delete campaign missing adsets expected refusal")
	}

	// rename_object returning success:false or empty or wrong ID -> uncertain_outcome.
	for _, resp := range []string{`{"success":false}`, `{}`, `{"id":"9999"}`} {
		writeResp = resp
		_, err := renTool.Handler(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN", "new_name": "Novo"}))
		if err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
			t.Errorf("rename_object resp %s expected uncertain_outcome, got %v", resp, err)
		}
	}

	// delete_object returning success:false -> uncertain_outcome.
	writeResp = `{"success":false}`
	if _, err := delTool.Handler(ctx, testCall(map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"})); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
		t.Errorf("delete_object success:false expected uncertain_outcome, got %v", err)
	}

	// Direct unit coverage for verifyWriteResult / verifyWriteConfirmation (false flag, empty ID, mismatched ID).
	for _, tc := range []struct {
		ok   bool
		want string
		got  string
	}{
		{false, "1001", "1001"},
		{true, "1001", ""},
		{true, "1001", "9999"},
	} {
		if _, err := verifyWriteResult(tc.ok, tc.want, tc.got, "test_op", map[string]any{}); err == nil || !strings.Contains(err.Error(), "uncertain_outcome") {
			t.Errorf("verifyWriteResult(%t, %q, %q) expected uncertain_outcome, got %v", tc.ok, tc.want, tc.got, err)
		}
	}
}
