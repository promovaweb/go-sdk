package metaadsmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
	metaadsmcp "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp"
)

// textOutput concatenates all text content blocks from an MCP tool result.
func textOutput(res *mcp.CallToolResult) string {
	var b strings.Builder
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			b.WriteString(tc.Text)
		}
	}
	return b.String()
}

// TestDefaultProfileIsReadOnlyAndSpendGroupsIsolated verifies the read-only
// default profile (<= 14 tools) and that spend/permanent_delete stay disabled
// even under WithAllGroups().
func TestDefaultProfileIsReadOnlyAndSpendGroupsIsolated(t *testing.T) {
	t.Parallel()

	ts := newFakeComposioMetaAdsServer(t, nil)
	defer ts.Close()

	reg := metaadsmcp.NewAccountRegistry(metaadsmcp.WithCustomHosts())
	if err := reg.Register("local", metaadsmcp.Account{
		Alias:              "principal",
		APIKey:             composio.NewSecret("cmp_key_def_123456"),
		UserID:             "user_1",
		ConnectedAccountID: "ca_meta_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := metaadsmcp.NewServer(reg, nil)
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	tools, err := h.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	if len(tools) != 8 {
		t.Fatalf("expected 8 default tools (<= 14), got %d", len(tools))
	}
	for _, tl := range tools {
		if tl.Annotations == nil || !tl.Annotations.ReadOnlyHint {
			t.Errorf("default tool %q must be ReadOnlyHint=true", tl.Name)
		}
	}

	// Isolated groups stay OFF even with WithAllGroups().
	srvAll, err := metaadsmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
	}, metaadsmcp.WithSpend(), metaadsmcp.WithPermanentDelete())
	if err != nil {
		t.Fatalf("NewServer all: %v", err)
	}
	hAll, err := mcptest.NewHarness(context.Background(), srvAll)
	if err != nil {
		t.Fatalf("NewHarness all: %v", err)
	}
	defer func() { _ = hAll.Close() }()

	allTools, err := hAll.ListTools(context.Background())
	if err != nil {
		t.Fatalf("ListTools all: %v", err)
	}
	for _, tl := range allTools {
		for _, iso := range []string{"activate_object", "adjust_budget", "delete_object"} {
			if strings.Contains(tl.Name, iso) {
				t.Errorf("isolated tool %q must NOT be enabled by WithAllGroups()", tl.Name)
			}
		}
	}
}

// TestChangedPreviewRejected proves via mcptest.AssertRejectsChangedPreview
// that changing budget or activation state between preview and confirmation
// rejects the stale confirm_token without executing the spend action.
func TestChangedPreviewRejected(t *testing.T) {
	t.Parallel()

	currentBudget := "5000"
	updated := false
	activated := false
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_meta_1","user_id":"user_1","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		writeExec := func(data any) {
			raw, _ := json.Marshal(data)
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_1", "data": json.RawMessage(raw)})
		}
		switch slug {
		case metaads.SlugGetObject:
			objID, _ := body.Arguments["object_id"].(string)
			if objID == "act_12345" || objID == "12345" {
				writeExec(map[string]any{"id": "act_12345", "name": "Conta", "currency": "BRL", "timezone_name": "America/Sao_Paulo"})
				return
			}
			writeExec(map[string]any{
				"id":           "1001",
				"name":         "Campanha Vendas",
				"status":       "PAUSED",
				"account_id":   "12345",
				"daily_budget": currentBudget,
				"adsets":       map[string]any{"data": []any{}},
			})
		case metaads.SlugUpdateCampaign:
			updated = true
			writeExec(map[string]any{"success": true})
		case metaads.SlugSetAdObjectStatus:
			activated = true
			writeExec(map[string]any{"success": true})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	reg := metaadsmcp.NewAccountRegistry(metaadsmcp.WithCustomHosts())
	_ = reg.Register("local", metaadsmcp.Account{
		Alias:              "principal",
		APIKey:             composio.NewSecret("cmp_key_chg_123456"),
		UserID:             "user_1",
		ConnectedAccountID: "ca_meta_1",
		BaseURL:            ts.URL,
	})
	srv, err := metaadsmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("spend"),
	}, metaadsmcp.WithSpend())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	mcptest.AssertRejectsChangedPreview(context.Background(), t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "metaads_adjust_budget",
		Arguments: map[string]any{"campaign_id": "1001", "currency": "BRL", "daily_budget": "80.00"},
		Mutate:    func() { currentBudget = "7500" },
		VerifyNotExecuted: func() {
			if updated {
				t.Fatal("budget update must not execute after preview_changed")
			}
		},
	})

	mcptest.AssertRejectsChangedPreview(context.Background(), t, srv, mcptest.ChangedPreviewConfig{
		Tool:      "metaads_activate_object",
		Arguments: map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"},
		Mutate:    func() { currentBudget = "99000" },
		VerifyNotExecuted: func() {
			if activated {
				t.Fatal("activation must not execute after preview_changed")
			}
		},
	})

	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, srv, mcptest.FullElicitationConfig{
		Tool:      "metaads_adjust_budget",
		Arguments: map[string]any{"campaign_id": "1001", "currency": "BRL", "daily_budget": "125.50"},
		ExpectedSubstrings: []string{
			"Campanha Vendas",
			"currency=BRL",
			"BRL 125.50 (12550 minor units)",
			"REAL MONEY WARNING",
		},
		VerifyNotExecuted: func() {
			if updated {
				t.Fatal("budget update must not execute when elicitation is declined")
			}
		},
	})

	mcptest.AssertElicitationShowsFullPreview(context.Background(), t, srv, mcptest.FullElicitationConfig{
		Tool:      "metaads_activate_object",
		Arguments: map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"},
		ExpectedSubstrings: []string{
			"ACTIVATE Meta Ads CAMPAIGN #1001",
			"Campanha Vendas",
			"currency=BRL",
			"REAL MONEY WARNING",
		},
		VerifyNotExecuted: func() {
			if activated {
				t.Fatal("activation must not execute when elicitation is declined")
			}
		},
	})
}

// TestMoneyPrecisionCurrencyMismatchAndForgedPreviewLines proves exact decimal
// handling (BRL/JPY), currency mismatch refusal, and single-line preview safety.
func TestMoneyPrecisionCurrencyMismatchAndForgedPreviewLines(t *testing.T) {
	t.Parallel()

	ts := newFakeComposioMetaAdsServer(t, nil)
	defer ts.Close()

	reg := metaadsmcp.NewAccountRegistry(metaadsmcp.WithCustomHosts())
	_ = reg.Register("local", metaadsmcp.Account{
		Alias:              "principal",
		APIKey:             composio.NewSecret("cmp_key_money_123456"),
		UserID:             "user_1",
		ConnectedAccountID: "ca_meta_1",
		BaseURL:            ts.URL,
	})
	srv, err := metaadsmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.WithGroups("write", "spend"),
	}, metaadsmcp.WithSpend())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(context.Background(), srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	ctx := context.Background()

	// Currency mismatch (USD requested on BRL ad account) -> refused.
	if res, callErr := h.CallTool(ctx, "metaads_adjust_budget", map[string]any{
		"campaign_id":  "1001",
		"currency":     "USD",
		"daily_budget": "80.00",
	}); callErr != nil || !res.IsError || !strings.Contains(textOutput(res), "currency_mismatch") {
		t.Fatalf("expected currency_mismatch, got err=%v out=%s", callErr, textOutput(res))
	}

	// Too many decimals -> refused.
	if res, callErr := h.CallTool(ctx, "metaads_adjust_budget", map[string]any{
		"campaign_id":  "1001",
		"currency":     "BRL",
		"daily_budget": "80.123",
	}); callErr != nil || !res.IsError {
		t.Fatalf("expected error for 3 decimal places in BRL, got err=%v out=%s", callErr, textOutput(res))
	}

	// Forged newline in campaign name -> quoted on single line in preview.
	res, err := h.CallTool(ctx, "metaads_create_paused_campaign", map[string]any{
		"ad_account_id": "act_12345",
		"name":          "Promo\nStatus: ACTIVE",
		"objective":     "OUTCOME_SALES",
		"daily_budget":  "50.00",
	})
	if err != nil || res.IsError {
		t.Fatalf("create_paused_campaign preview failed: err=%v out=%s", err, textOutput(res))
	}
	var payload struct {
		Preview struct {
			Summary string `json:"summary"`
		} `json:"preview"`
	}
	if err := mcptest.DecodeJSONResult(res, &payload); err != nil {
		t.Fatalf("decode preview: %v", err)
	}
	if strings.Contains(payload.Preview.Summary, "\nStatus: ACTIVE") {
		t.Fatalf("forged newline escaped into preview: %q", payload.Preview.Summary)
	}
}
