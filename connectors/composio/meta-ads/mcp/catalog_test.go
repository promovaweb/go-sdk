package metaadsmcp_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/mcptest"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
	metaadsmcp "github.com/promovaweb/go-sdk/connectors/composio/meta-ads/mcp"
)

// parseTopLevelGraphFields extracts top-level field names from a Meta Graph API
// fields query string, ignoring nested {...} blocks and .modifier(...) clauses.
func parseTopLevelGraphFields(fields string) []string {
	var out []string
	var cur strings.Builder
	depth := 0
	for _, ch := range fields {
		switch ch {
		case '{', '(':
			depth++
		case '}', ')':
			if depth > 0 {
				depth--
			}
		case ',':
			if depth == 0 {
				if name := strings.TrimSpace(cur.String()); name != "" {
					if dot := strings.IndexByte(name, '.'); dot >= 0 {
						name = name[:dot]
					}
					out = append(out, name)
				}
				cur.Reset()
			}
		default:
			if depth == 0 {
				cur.WriteRune(ch)
			}
		}
	}
	if name := strings.TrimSpace(cur.String()); name != "" {
		if dot := strings.IndexByte(name, '.'); dot >= 0 {
			name = name[:dot]
		}
		out = append(out, name)
	}
	return out
}

// validateMetaNodeFields checks that every top-level field in fields is valid
// for nodeType according to Meta Graph API documentation.
func validateMetaNodeFields(nodeType, fields string) string {
	if strings.TrimSpace(fields) == "" {
		return ""
	}
	allowed := map[string]map[string]bool{
		"AdAccount": {
			"id": true, "name": true, "currency": true, "timezone_name": true,
			"account_id": true, "account_status": true, "spend_cap": true, "amount_spent": true,
			"attribution_spec": true,
		},
		"Campaign": {
			"id": true, "name": true, "status": true, "effective_status": true,
			"objective": true, "account_id": true, "daily_budget": true, "lifetime_budget": true,
			"spend_cap": true, "budget_remaining": true, "start_time": true, "stop_time": true,
			"end_time": true, "adsets": true, "ads": true,
		},
		"AdSet": {
			"id": true, "name": true, "status": true, "effective_status": true,
			"campaign_id": true, "account_id": true, "daily_budget": true, "lifetime_budget": true,
			"budget_remaining": true, "billing_event": true, "optimization_goal": true,
			"start_time": true, "end_time": true, "ads": true,
		},
		"Ad": {
			"id": true, "name": true, "status": true, "effective_status": true,
			"adset_id": true, "campaign_id": true, "account_id": true, "creative": true,
		},
		"AdCreative": {
			"id": true, "name": true, "status": true, "account_id": true,
			"object_story_spec": true, "title": true, "body": true, "thumbnail_url": true,
		},
		"CustomAudience": {
			"id": true, "name": true, "subtype": true, "account_id": true,
			"description": true, "approximate_count_lower_bound": true, "approximate_count_upper_bound": true,
		},
	}
	set, ok := allowed[nodeType]
	if !ok {
		return ""
	}
	for _, f := range parseTopLevelGraphFields(fields) {
		if !set[f] {
			return f
		}
	}
	return ""
}

// newFakeComposioMetaAdsServer serves deterministic Composio v3.1 connected
// account ownership and Meta Ads tool execution payloads while recording requests.
func newFakeComposioMetaAdsServer(t *testing.T, rec *mcptest.RequestRecorder) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if rec != nil {
			rec.Record(r.Method, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		p := r.URL.Path

		if p == "/api/v3.1/connected_accounts" {
			_, _ = w.Write([]byte(`{"items":[{"id":"ca_meta_1","user_id":"user_1","toolkit":{"slug":"metaads"}}]}`))
			return
		}

		if !strings.HasPrefix(p, "/api/v3.1/tools/execute/") {
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"not found"}`))
			return
		}

		slug := strings.TrimPrefix(p, "/api/v3.1/tools/execute/")
		var body struct {
			Arguments map[string]any `json:"arguments"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)

		writeExec := func(data any) {
			raw, _ := json.Marshal(data)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"successful": true,
				"log_id":     "log_test_1",
				"data":       json.RawMessage(raw),
			})
		}

		switch slug {
		case metaads.SlugGetAdAccounts:
			writeExec(map[string]any{
				"data": []map[string]any{{
					"id":             "act_12345",
					"account_id":     "12345",
					"name":           "Conta Principal",
					"currency":       "BRL",
					"timezone_name":  "America/Sao_Paulo",
					"account_status": 1,
					"spend_cap":      "100000",
					"amount_spent":   "25000",
				}},
			})
		case metaads.SlugGetObject:
			objID, _ := body.Arguments["object_id"].(string)
			reqFields, _ := body.Arguments["fields"].(string)
			nodeTypes := map[string]string{
				"act_12345": "AdAccount",
				"12345":     "AdAccount",
				"1001":      "Campaign",
				"1002":      "Campaign",
				"2001":      "AdSet",
				"3001":      "Ad",
				"8001":      "AdCreative",
				"9001":      "CustomAudience",
			}
			if nt, ok := nodeTypes[objID]; ok {
				if bad := validateMetaNodeFields(nt, reqFields); bad != "" {
					_ = json.NewEncoder(w).Encode(map[string]any{
						"successful": false,
						"error":      "Tried accessing nonexisting field (" + bad + ") on node type (" + nt + ")",
					})
					return
				}
			}
			switch objID {
			case "act_12345", "12345":
				writeExec(map[string]any{
					"id":            "act_12345",
					"name":          "Conta Principal",
					"currency":      "BRL",
					"timezone_name": "America/Sao_Paulo",
				})
			case "1001":
				writeExec(map[string]any{
					"id":               "1001",
					"name":             "Campanha Vendas Q1",
					"status":           "PAUSED",
					"effective_status": "PAUSED",
					"objective":        "OUTCOME_SALES",
					"account_id":       "12345",
					"daily_budget":     "5000",
					"spend_cap":        "50000",
					"adsets": map[string]any{
						"data": []map[string]any{{
							"id":               "2001",
							"name":             "Conjunto Lookalike",
							"status":           "ACTIVE",
							"effective_status": "CAMPAIGN_PAUSED",
							"daily_budget":     "5000",
							"ads": map[string]any{
								"data": []map[string]any{{
									"id":               "3001",
									"name":             "Anuncio Video 1",
									"status":           "ACTIVE",
									"effective_status": "CAMPAIGN_PAUSED",
								}},
							},
						}},
					},
				})
			case "1002":
				writeExec(map[string]any{
					"id":               "1002",
					"name":             "Campanha Ativa Q1",
					"status":           "ACTIVE",
					"effective_status": "ACTIVE",
					"objective":        "OUTCOME_SALES",
					"account_id":       "12345",
				})
			case "2001":
				writeExec(map[string]any{
					"id":               "2001",
					"name":             "Conjunto Lookalike",
					"status":           "ACTIVE",
					"effective_status": "ACTIVE",
					"campaign_id":      "1001",
					"account_id":       "12345",
					"daily_budget":     "5000",
					"ads":              map[string]any{"data": []any{}},
				})
			case "3001":
				writeExec(map[string]any{
					"id":               "3001",
					"name":             "Anuncio Video 1",
					"status":           "PAUSED",
					"effective_status": "PAUSED",
					"adset_id":         "2001",
					"campaign_id":      "1001",
					"account_id":       "12345",
				})
			case "8001":
				writeExec(map[string]any{
					"id":                "8001",
					"name":              "Criativo Video 1",
					"status":            "ACTIVE",
					"account_id":        "12345",
					"object_story_spec": map[string]any{"page_id": "42"},
				})
			case "9001":
				writeExec(map[string]any{
					"id":         "9001",
					"name":       "Publico Principal",
					"subtype":    "CUSTOM",
					"account_id": "12345",
				})
			default:
				writeExec(map[string]any{
					"id":               objID,
					"name":             "Objeto " + objID,
					"status":           "PAUSED",
					"effective_status": "PAUSED",
					"objective":        "OUTCOME_SALES",
					"account_id":       "12345",
				})
			}
		case metaads.SlugGetInsights:
			writeExec(map[string]any{
				"data": []map[string]any{{
					"account_id":    "12345",
					"campaign_id":   "1001",
					"campaign_name": "Campanha Vendas Q1",
					"date_start":    "2027-01-01",
					"date_stop":     "2027-01-07",
					"spend":         "142.50",
					"impressions":   "12000",
					"clicks":        "310",
					"reach":         "9800",
					"actions":       []map[string]any{{"action_type": "purchase", "value": "14"}},
				}},
			})
		case metaads.SlugListCampaigns:
			writeExec(map[string]any{
				"data": []map[string]any{{
					"id":               "1001",
					"name":             "Campanha Vendas Q1",
					"status":           "PAUSED",
					"effective_status": "PAUSED",
					"objective":        "OUTCOME_SALES",
					"daily_budget":     "5000",
				}},
			})
		case metaads.SlugListAdSets:
			writeExec(map[string]any{
				"data": []map[string]any{{
					"id":               "2001",
					"name":             "Conjunto Lookalike",
					"campaign_id":      "1001",
					"status":           "ACTIVE",
					"effective_status": "CAMPAIGN_PAUSED",
					"daily_budget":     "5000",
				}},
			})
		case metaads.SlugListAds:
			writeExec(map[string]any{
				"data": []map[string]any{{
					"id":               "3001",
					"name":             "Anuncio Video 1",
					"campaign_id":      "1001",
					"adset_id":         "2001",
					"status":           "ACTIVE",
					"effective_status": "CAMPAIGN_PAUSED",
				}},
			})
		case metaads.SlugListActivities:
			writeExec(map[string]any{
				"data": []map[string]any{{
					"event_type":            "update_campaign_budget",
					"translated_event_type": "Orçamento atualizado",
					"event_time":            "2027-01-01T12:00:00+0000",
					"object_id":             "1001",
					"object_name":           "Campanha Vendas Q1",
				}},
			})
		case metaads.SlugCreateCampaign:
			writeExec(map[string]any{"id": "1002"})
		case metaads.SlugSetAdObjectStatus, metaads.SlugRenameAdObject, metaads.SlugUpdateCampaign,
			metaads.SlugDeleteCampaign, metaads.SlugDeleteAdObject, metaads.SlugDeleteCustomAudience:
			writeExec(map[string]any{"success": true})
		default:
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`{"message":"unknown slug ` + slug + `"}`))
		}
	}))
}

// TestCatalogCoversAllClientOperationsAndRoutes enforces via reflection and
// mcptest.AssertCatalogContract that every exported context-accepting method on
// *metaads.Client appears in OperationCatalog() and every exposed operation
// hits its expected Composio execution route.
func TestCatalogCoversAllClientOperationsAndRoutes(t *testing.T) {
	t.Parallel()

	ctxType := reflect.TypeFor[context.Context]()
	cliType := reflect.TypeFor[*metaads.Client]()
	var discovered []string
	for m := range cliType.NumMethod() {
		method := cliType.Method(m)
		if !method.IsExported() {
			continue
		}
		if method.Type.NumIn() < 2 || !method.Type.In(1).Implements(ctxType) {
			continue
		}
		discovered = append(discovered, "Client."+method.Name)
	}

	var rec mcptest.RequestRecorder
	ts := newFakeComposioMetaAdsServer(t, &rec)
	defer ts.Close()

	reg := metaadsmcp.NewAccountRegistry(metaadsmcp.WithCustomHosts())
	if err := reg.Register("local", metaadsmcp.Account{
		Alias:              "principal",
		Label:              "Meta Principal",
		APIKey:             composio.NewSecret("cmp_key_contract_123456"),
		UserID:             "user_1",
		ConnectedAccountID: "ca_meta_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := metaadsmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
		sdkmcp.WithGroups("spend", "permanent_delete"),
	}, metaadsmcp.WithSpend(), metaadsmcp.WithPermanentDelete())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ctx := context.Background()
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	rawCatalog := metaadsmcp.OperationCatalog()
	entries := make([]mcptest.CatalogEntry, 0, len(rawCatalog))
	for _, e := range rawCatalog {
		entries = append(entries, mcptest.CatalogEntry{
			Operation:      e.Service + "." + e.Method,
			Group:          e.Group,
			Tool:           e.Tool,
			ExcludedReason: e.ExcludedReason,
		})
	}

	mcptest.AssertCatalogContract(ctx, t, h, mcptest.CatalogConfig{
		Discovered:       discovered,
		Catalog:          entries,
		ResetRequests:    rec.Reset,
		RecordedRequests: rec.Requests,
		Probes: map[string]mcptest.RouteProbe{
			"Client.GetAdAccounts": {
				Arguments:    map[string]any{},
				Method:       http.MethodPost,
				PathContains: metaads.SlugGetAdAccounts,
			},
			"Client.InsightsReport": {
				Arguments:    map[string]any{"object_id": "act_12345"},
				Method:       http.MethodPost,
				PathContains: metaads.SlugGetInsights,
			},
			"Client.GetInsights": {
				Arguments:    map[string]any{"object_id": "act_12345"},
				Method:       http.MethodPost,
				PathContains: metaads.SlugGetInsights,
			},
			"Client.ListCampaigns": {
				Arguments:    map[string]any{"ad_account_id": "act_12345"},
				Method:       http.MethodPost,
				PathContains: metaads.SlugListCampaigns,
			},
			"Client.ListAdSets": {
				Arguments:    map[string]any{"ad_account_id": "act_12345"},
				Method:       http.MethodPost,
				PathContains: metaads.SlugListAdSets,
			},
			"Client.ListAds": {
				Arguments:    map[string]any{"ad_account_id": "act_12345"},
				Method:       http.MethodPost,
				PathContains: metaads.SlugListAds,
			},
			"Client.GetObject": {
				Arguments:    map[string]any{"object_id": "1001"},
				Method:       http.MethodPost,
				PathContains: metaads.SlugGetObject,
			},
			"Client.ListActivities": {
				Arguments:    map[string]any{"object_id": "act_12345"},
				Method:       http.MethodPost,
				PathContains: metaads.SlugListActivities,
			},
			"Client.CreatePausedCampaign": {
				Arguments:    map[string]any{"ad_account_id": "act_12345", "name": "Nova Campanha", "objective": "OUTCOME_SALES", "daily_budget": "50.00"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugCreateCampaign,
			},
			"Client.CreateCampaign": {
				Arguments:    map[string]any{"ad_account_id": "act_12345", "name": "Nova Campanha", "objective": "OUTCOME_SALES", "daily_budget": "50.00"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugCreateCampaign,
			},
			"Client.PauseObject": {
				Arguments:    map[string]any{"object_id": "1002"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugSetAdObjectStatus,
			},
			"Client.SetAdObjectStatus": {
				Arguments:    map[string]any{"object_id": "1002"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugSetAdObjectStatus,
			},
			"Client.RenameAdObject": {
				Arguments:    map[string]any{"object_id": "1001", "object_type": "CAMPAIGN", "new_name": "Campanha Renomeada"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugRenameAdObject,
			},
			"Client.ActivateObject": {
				Arguments:    map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugSetAdObjectStatus,
			},
			"Client.AdjustBudget": {
				Arguments:    map[string]any{"campaign_id": "1001", "currency": "BRL", "daily_budget": "80.00"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugUpdateCampaign,
			},
			"Client.UpdateCampaign": {
				Arguments:    map[string]any{"campaign_id": "1001", "currency": "BRL", "daily_budget": "80.00"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugUpdateCampaign,
			},
			"Client.DeleteObject": {
				Arguments:    map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugDeleteCampaign,
			},
			"Client.DeleteCampaign": {
				Arguments:    map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugDeleteCampaign,
			},
			"Client.DeleteAdObject": {
				Arguments:    map[string]any{"object_id": "2001", "object_type": "AD_SET"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugDeleteAdObject,
			},
			"Client.DeleteCustomAudience": {
				Arguments:    map[string]any{"object_id": "9001", "object_type": "CUSTOM_AUDIENCE"},
				Confirmed:    true,
				Method:       http.MethodPost,
				PathContains: metaads.SlugDeleteCustomAudience,
			},
		},
	})
}

// TestPreviewCoversEveryInputSchemaProperty verifies that every non-account
// input property of every write, spend, and delete tool appears in its preview.
func TestPreviewCoversEveryInputSchemaProperty(t *testing.T) {
	t.Parallel()

	ts := newFakeComposioMetaAdsServer(t, nil)
	defer ts.Close()

	reg := metaadsmcp.NewAccountRegistry(metaadsmcp.WithCustomHosts())
	if err := reg.Register("local", metaadsmcp.Account{
		Alias:              "principal",
		Label:              "Meta Principal",
		APIKey:             composio.NewSecret("cmp_key_preview_123456"),
		UserID:             "user_1",
		ConnectedAccountID: "ca_meta_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	mod := metaadsmcp.Module(reg, metaadsmcp.WithSpend(), metaadsmcp.WithPermanentDelete())

	mcptest.AssertPreviewCoversInputSchema(context.Background(), t, mod, mcptest.PreviewCoverageConfig{
		Variants: map[string][]mcptest.PreviewVariant{
			"create_paused_campaign": {
				{
					Name:    "daily",
					Account: "principal",
					Arguments: map[string]any{
						"ad_account_id": "act_12345",
						"name":          "Lancamento Q2",
						"objective":     "OUTCOME_SALES",
						"currency":      "BRL",
						"daily_budget":  "50.00",
					},
					AlternateArguments: map[string]any{
						"ad_account_id": "act_12345",
						"currency":      "BRL",
					},
					SkipProperties: map[string]string{
						"lifetime_budget": "mutually exclusive with daily_budget; covered in lifetime variant",
						"ad_account_id":   "fixed fake ad account act_12345 in test server",
						"currency":        "must match ad account currency BRL",
					},
					Expect: map[string]string{
						"name":         "Lancamento Q2",
						"objective":    "OUTCOME_SALES",
						"daily_budget": "daily BRL 50.00 (5000 minor units)",
					},
				},
				{
					Name:    "lifetime",
					Account: "principal",
					Arguments: map[string]any{
						"ad_account_id":   "act_12345",
						"name":            "Lancamento Q2",
						"objective":       "OUTCOME_LEADS",
						"currency":        "BRL",
						"lifetime_budget": "500.00",
					},
					SkipProperties: map[string]string{
						"daily_budget":  "mutually exclusive with lifetime_budget; covered in daily variant",
						"ad_account_id": "fixed fake ad account act_12345 in test server",
						"currency":      "must match ad account currency BRL",
					},
					Expect: map[string]string{
						"name":            "Lancamento Q2",
						"objective":       "OUTCOME_LEADS",
						"lifetime_budget": "lifetime BRL 500.00 (50000 minor units)",
					},
				},
			},
			"pause_object": {
				{
					Name:      "pause",
					Account:   "principal",
					Arguments: map[string]any{"object_id": "1002"},
					Expect:    map[string]string{"object_id": "#1002"},
				},
			},
			"rename_object": {
				{
					Name:    "rename",
					Account: "principal",
					Arguments: map[string]any{
						"object_id":   "1001",
						"object_type": "CAMPAIGN",
						"new_name":    "Campanha Nova",
					},
					Expect: map[string]string{
						"object_id":   "#1001",
						"object_type": "CAMPAIGN",
						"new_name":    "Campanha Nova",
					},
				},
			},
			"activate_object": {
				{
					Name:    "activate",
					Account: "principal",
					Arguments: map[string]any{
						"object_id":   "1001",
						"object_type": "CAMPAIGN",
					},
					Expect: map[string]string{
						"object_id":   "#1001",
						"object_type": "CAMPAIGN",
					},
				},
			},
			"adjust_budget": {
				{
					Name:    "daily_and_cap",
					Account: "principal",
					Arguments: map[string]any{
						"campaign_id":  "1001",
						"currency":     "BRL",
						"daily_budget": "80.00",
						"spend_cap":    "900.00",
					},
					SkipProperties: map[string]string{
						"lifetime_budget": "mutually exclusive with daily_budget; covered in lifetime variant",
						"currency":        "must match ad account currency BRL",
					},
					Expect: map[string]string{
						"campaign_id":  "#1001",
						"daily_budget": "BRL 80.00 (8000 minor units)",
						"spend_cap":    "BRL 900.00 (90000 minor units)",
					},
				},
				{
					Name:    "lifetime",
					Account: "principal",
					Arguments: map[string]any{
						"campaign_id":     "1001",
						"currency":        "BRL",
						"lifetime_budget": "1200.00",
					},
					SkipProperties: map[string]string{
						"daily_budget": "mutually exclusive with lifetime_budget; covered in daily variant",
						"spend_cap":    "covered in daily_and_cap variant",
						"currency":     "must match ad account currency BRL",
					},
					Expect: map[string]string{
						"campaign_id":     "#1001",
						"lifetime_budget": "BRL 1200.00 (120000 minor units)",
					},
				},
			},
			"delete_object": {
				{
					Name:    "delete",
					Account: "principal",
					Arguments: map[string]any{
						"object_id":   "1001",
						"object_type": "CAMPAIGN",
					},
					Expect: map[string]string{
						"object_id":   "#1001",
						"object_type": "CAMPAIGN",
					},
				},
			},
		},
	})
}

// TestStrictMetaNodeFieldsPerObjectType proves against a fake Meta Graph API
// server that rejects undocumented fields per node type that activate_object,
// rename_object, delete_object, and pause_object only request fields documented
// for each object type and refuse mismatched or non-pausable nodes.
func TestStrictMetaNodeFieldsPerObjectType(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ts := newFakeComposioMetaAdsServer(t, nil)
	defer ts.Close()

	reg := metaadsmcp.NewAccountRegistry(metaadsmcp.WithCustomHosts())
	if err := reg.Register("local", metaadsmcp.Account{
		Alias:              "principal",
		Label:              "Meta Principal",
		APIKey:             composio.NewSecret("cmp_key_strict_123456"),
		UserID:             "user_1",
		ConnectedAccountID: "ca_meta_1",
		BaseURL:            ts.URL,
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	srv, err := metaadsmcp.NewServer(reg, []sdkmcp.Option{
		sdkmcp.AllowWrite(),
		sdkmcp.AllowDelete(),
		sdkmcp.WithAllGroups(),
		sdkmcp.WithGroups("spend", "permanent_delete"),
	}, metaadsmcp.WithSpend(), metaadsmcp.WithPermanentDelete())
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	h, err := mcptest.NewHarness(ctx, srv)
	if err != nil {
		t.Fatalf("NewHarness: %v", err)
	}
	defer func() { _ = h.Close() }()

	// Valid (tool, object_id, object_type) pairs must succeed in preview without
	// requesting any undocumented field on the node type.
	for _, tc := range []struct {
		name string
		tool string
		args map[string]any
	}{
		{"rename_campaign", "metaads_rename_object", map[string]any{"object_id": "1001", "object_type": "CAMPAIGN", "new_name": "Nova Campanha"}},
		{"rename_ad_set", "metaads_rename_object", map[string]any{"object_id": "2001", "object_type": "AD_SET", "new_name": "Novo Conjunto"}},
		{"rename_ad", "metaads_rename_object", map[string]any{"object_id": "3001", "object_type": "AD", "new_name": "Novo Anuncio"}},
		{"activate_campaign", "metaads_activate_object", map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"}},
		{"activate_ad", "metaads_activate_object", map[string]any{"object_id": "3001", "object_type": "AD"}},
		{"delete_campaign", "metaads_delete_object", map[string]any{"object_id": "1001", "object_type": "CAMPAIGN"}},
		{"delete_ad_set", "metaads_delete_object", map[string]any{"object_id": "2001", "object_type": "AD_SET"}},
		{"delete_ad", "metaads_delete_object", map[string]any{"object_id": "3001", "object_type": "AD"}},
		{"delete_ad_creative", "metaads_delete_object", map[string]any{"object_id": "8001", "object_type": "AD_CREATIVE"}},
		{"delete_custom_audience", "metaads_delete_object", map[string]any{"object_id": "9001", "object_type": "CUSTOM_AUDIENCE"}},
		{"pause_campaign", "metaads_pause_object", map[string]any{"object_id": "1002"}},
		{"pause_ad_set", "metaads_pause_object", map[string]any{"object_id": "2001"}},
	} {
		t.Run("ok_"+tc.name, func(t *testing.T) {
			res, callErr := h.CallTool(ctx, tc.tool, tc.args)
			if callErr != nil {
				t.Fatalf("CallTool(%s): %v", tc.tool, callErr)
			}
			if res.IsError {
				t.Fatalf("CallTool(%s) returned error: %+v", tc.tool, res.Content)
			}
		})
	}

	// Swapped object types and non-pausable nodes (AD_CREATIVE, CUSTOM_AUDIENCE)
	// must be refused by the strict Meta field check or type verification.
	for _, tc := range []struct {
		name string
		tool string
		args map[string]any
	}{
		{"rename_ad_set_as_campaign", "metaads_rename_object", map[string]any{"object_id": "2001", "object_type": "CAMPAIGN", "new_name": "X"}},
		{"activate_ad_set_as_campaign", "metaads_activate_object", map[string]any{"object_id": "2001", "object_type": "CAMPAIGN"}},
		{"delete_audience_as_creative", "metaads_delete_object", map[string]any{"object_id": "9001", "object_type": "AD_CREATIVE"}},
		{"delete_creative_as_ad", "metaads_delete_object", map[string]any{"object_id": "8001", "object_type": "AD"}},
		{"pause_ad_creative", "metaads_pause_object", map[string]any{"object_id": "8001"}},
		{"pause_custom_audience", "metaads_pause_object", map[string]any{"object_id": "9001"}},
	} {
		t.Run("reject_"+tc.name, func(t *testing.T) {
			res, callErr := h.CallTool(ctx, tc.tool, tc.args)
			if callErr != nil {
				t.Fatalf("CallTool(%s) transport error: %v", tc.tool, callErr)
			}
			if !res.IsError {
				t.Fatalf("CallTool(%s) expected error result, got ok: %+v", tc.tool, res.Content)
			}
		})
	}
}
