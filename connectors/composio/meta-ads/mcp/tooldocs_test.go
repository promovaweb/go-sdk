package metaadsmcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	"github.com/promovaweb/go-sdk/runtime/mcp/tooldocs"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// newPreviewFakeMetaAdsServer serves deterministic fictional Meta Ads payloads
// for recording real confirmation previews during TestToolDocsUpToDate.
func newPreviewFakeMetaAdsServer(t *testing.T) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_meta_doc","user_id":"user_doc","toolkit":{"slug":"metaads"}}]}`))
			return
		}
		slug := strings.TrimPrefix(r.URL.Path, "/api/v3.1/tools/execute/")
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		writeExec := func(data any) {
			raw, _ := json.Marshal(data)
			_ = json.NewEncoder(w).Encode(map[string]any{"successful": true, "log_id": "log_doc", "data": json.RawMessage(raw)})
		}
		switch slug {
		case metaads.SlugGetObject:
			objID, _ := body.Arguments["object_id"].(string)
			if objID == "act_12345" || objID == "12345" {
				writeExec(map[string]any{"id": "act_12345", "name": "Conta Principal", "currency": "BRL", "timezone_name": "America/Sao_Paulo"})
				return
			}
			if objID == "1002" {
				writeExec(map[string]any{
					"id":        "1002",
					"name":      "Campanha Ativa Q1",
					"status":    "ACTIVE",
					"objective": "OUTCOME_SALES",
				})
				return
			}
			writeExec(map[string]any{
				"id":           objID,
				"name":         "Campanha Vendas Q1",
				"status":       "PAUSED",
				"objective":    "OUTCOME_SALES",
				"account_id":   "12345",
				"daily_budget": "5000",
				"spend_cap":    "50000",
				"adsets": map[string]any{
					"data": []map[string]any{{
						"id":           "2001",
						"name":         "Conjunto Lookalike",
						"status":       "ACTIVE",
						"daily_budget": "5000",
						"ads": map[string]any{
							"data": []map[string]any{{
								"id":     "3001",
								"name":   "Anuncio Video 1",
								"status": "ACTIVE",
							}},
						},
					}},
				},
			})
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

// previewSamples returns deterministic tool inputs for recording live previews.
func previewSamples() map[string]mcptest.PreviewSample {
	const acc = "principal"
	return map[string]mcptest.PreviewSample{
		"metaads_create_paused_campaign": {
			Account: acc,
			Arguments: map[string]any{
				"ad_account_id": "act_12345",
				"name":          "Lancamento Q2",
				"objective":     "OUTCOME_SALES",
				"currency":      "BRL",
				"daily_budget":  "50.00",
			},
		},
		"metaads_pause_object": {
			Account:   acc,
			Arguments: map[string]any{"object_id": "1002"},
		},
		"metaads_rename_object": {
			Account: acc,
			Arguments: map[string]any{
				"object_id":   "1001",
				"object_type": "CAMPAIGN",
				"new_name":    "Campanha Vendas Q2",
			},
		},
		"metaads_activate_object": {
			Account: acc,
			Arguments: map[string]any{
				"object_id":   "1001",
				"object_type": "CAMPAIGN",
			},
		},
		"metaads_adjust_budget": {
			Account: acc,
			Arguments: map[string]any{
				"campaign_id":  "1001",
				"currency":     "BRL",
				"daily_budget": "80.00",
			},
		},
		"metaads_delete_object": {
			Account: acc,
			Arguments: map[string]any{
				"object_id":   "1001",
				"object_type": "CAMPAIGN",
			},
		},
	}
}

// TestToolDocsUpToDate verifies that mcp/docs/tools.md, mcp/docs/tools.json,
// and every real confirmation_example in mcp/docs/tools.pt.json match the live
// Meta Ads MCP module.
func TestToolDocsUpToDate(t *testing.T) {
	t.Parallel()

	srv := newPreviewFakeMetaAdsServer(t)
	defer srv.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	if err := reg.Register("local", Account{
		Alias:              "principal",
		Label:              "Meta Ads Principal",
		APIKey:             composio.NewSecret("cmp_key_docs_123456"),
		UserID:             "user_doc",
		ConnectedAccountID: "ca_meta_doc",
		BaseURL:            srv.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := Module(reg, WithSpend(), WithPermanentDelete())
	previews, err := mcptest.RecordPreviews(context.Background(), mod, previewSamples(), nil)
	if err != nil {
		t.Fatalf("mcptest.RecordPreviews: %v", err)
	}

	cfg := tooldocs.Config{
		Version:          "0.1.0",
		Title:            "Ferramentas do servidor MCP do Meta Ads",
		ExpectedPreviews: previews,
	}

	const (
		ptPath   = "docs/tools.pt.json"
		mdPath   = "docs/tools.md"
		jsonPath = "docs/tools.json"
	)

	if os.Getenv("UPDATE_TOOL_DOCS") == "1" {
		if err := mcptest.UpdateCatalogPreviews(ptPath, previews); err != nil {
			t.Fatalf("mcptest.UpdateCatalogPreviews: %v", err)
		}
		if err := tooldocs.WriteFiles(mod, cfg, ptPath, mdPath, jsonPath); err != nil {
			t.Fatalf("tooldocs.WriteFiles: %v", err)
		}
	}

	tooldocs.AssertUpToDate(t, mod, cfg, ptPath, mdPath, jsonPath)
}
