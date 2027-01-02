package metaadsmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// defaultTools builds the read-only default profile (8 tools, <= 14).
func defaultTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_accounts",
			Group:       "default",
			Default:     true,
			Description: "List configured Composio Meta Ads connections for the current user (aliases and labels only; no secrets).",
			Permission:  sdkmcp.PermissionRead,
			InputSchema: mustSchema(map[string]any{
				"type":                 "object",
				"properties":           map[string]any{},
				"additionalProperties": false,
			}),
			Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
				list := reg.List(call.Identity.Subject)
				return map[string]any{
					"count":    len(list),
					"accounts": list,
				}, nil
			},
		},
		toolListAdAccounts(reg),
		toolGetInsights(reg),
		toolListCampaigns(reg),
		toolListAdSets(reg),
		toolListAds(reg),
		toolGetObject(reg),
		toolListActivities(reg),
	}
}

// graphPageEnvelope decodes standard Meta Graph API list envelopes ({data, paging}).
type graphPageEnvelope struct {
	// Data holds the page items.
	Data []map[string]json.RawMessage `json:"data"`
	// Paging holds optional cursor pagination metadata.
	Paging *struct {
		// Cursors holds before/after cursor tokens.
		Cursors *struct {
			// After is the next-page cursor token.
			After string `json:"after"`
		} `json:"cursors"`
		// Next is the next-page URL when more pages exist.
		Next string `json:"next"`
	} `json:"paging"`
}

// nextCursorAndComplete extracts next_cursor and complete from a Meta Graph paging block.
func nextCursorAndComplete(env graphPageEnvelope) (string, bool) {
	if env.Paging == nil {
		return "", true
	}
	after := ""
	if env.Paging.Cursors != nil {
		after = strings.TrimSpace(env.Paging.Cursors.After)
	}
	hasMore := strings.TrimSpace(env.Paging.Next) != ""
	if hasMore {
		return after, false
	}
	return "", true
}

// toolListAdAccounts implements metaads_list_ad_accounts.
func toolListAdAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_ad_accounts",
		Group:       "default",
		Default:     true,
		Description: "List Meta Ad Accounts accessible to the connected Composio account, with currency, timezone, status, and formatted spend cap.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"limit":   map[string]any{"type": "integer", "minimum": 1, "maximum": maxPageLimit, "description": "Maximum ad accounts to return (default 25, max 100)."},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			tr, _, err := acc.Client.metaads.GetAdAccounts(ctx, metaads.GetAdAccountsParams{
				Limit:  &limit,
				Fields: "id,account_id,name,currency,timezone_name,account_status,spend_cap,amount_spent",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode ad accounts response.", "Retry or verify the connected account.")
			}
			nextCursor, complete := nextCursorAndComplete(env)
			items := make([]map[string]any, 0, len(env.Data))
			for _, row := range env.Data {
				cur := strings.ToUpper(jsonStringField(row, "currency"))
				items = append(items, map[string]any{
					"id":                     jsonStringField(row, "id"),
					"name":                   sdkmcp.Untrusted("ad_account_name", jsonStringField(row, "name")),
					"currency":               cur,
					"timezone":               jsonStringField(row, "timezone_name"),
					"account_status":         jsonStringField(row, "account_status"),
					"spend_cap_formatted":    formatMinorBudget(jsonStringField(row, "spend_cap"), cur),
					"amount_spent_formatted": formatMinorBudget(jsonStringField(row, "amount_spent"), cur),
				})
			}
			return map[string]any{
				"account":     acc.Alias,
				"count":       len(items),
				"complete":    complete,
				"next_cursor": nextCursor,
				"ad_accounts": items,
			}, nil
		},
	}
}

// toolGetInsights implements metaads_get_insights.
func toolGetInsights(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_insights",
		Group:       "default",
		Default:     true,
		Description: "Get spend and conversion results by ad account, campaign, ad set, or ad, with explicit currency, timezone, attribution mode, and date range.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":        map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"object_id":      map[string]any{"type": "string", "description": "Ad account ID ('act_123') or numeric campaign/adset/ad ID."},
				"level":          map[string]any{"type": "string", "enum": []string{"account", "campaign", "adset", "ad"}, "description": "Aggregation level (default 'campaign')."},
				"since":          map[string]any{"type": "string", "description": "Start date YYYY-MM-DD (requires until; mutually exclusive with date_preset)."},
				"until":          map[string]any{"type": "string", "description": "End date YYYY-MM-DD (requires since; mutually exclusive with date_preset)."},
				"date_preset":    map[string]any{"type": "string", "enum": []string{"today", "yesterday", "last_7d", "last_14d", "last_30d", "this_month", "last_month", "maximum"}, "description": "Predefined Meta date range (default 'last_7d' when since/until omitted)."},
				"time_increment": map[string]any{"type": "string", "description": "Optional split ('1' for daily, 'monthly', or 'all_days')."},
				"max_rows":       map[string]any{"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum rows to collect (default 50, max 200)."},
			},
			"required":             []string{"object_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			objID, err := validateObjectOrAccountID(argString(call, "object_id"), "object_id")
			if err != nil {
				return nil, err
			}
			level := strings.TrimSpace(argString(call, "level"))
			if level == "" {
				level = "campaign"
			}
			since := strings.TrimSpace(argString(call, "since"))
			until := strings.TrimSpace(argString(call, "until"))
			preset := strings.TrimSpace(argString(call, "date_preset"))
			if since == "" && until == "" && preset == "" {
				preset = "last_7d"
			}
			maxRows := argInt(call, "max_rows")
			if maxRows == 0 {
				maxRows = 50
			}
			if maxRows < 1 || maxRows > 200 {
				return nil, sdkmcp.NewToolError("invalid_arguments", "max_rows must be between 1 and 200.", "Pass a max_rows value between 1 and 200.")
			}

			res, err := acc.Client.metaads.InsightsReport(ctx, metaads.InsightsReportRequest{
				ObjectID:      objID,
				Level:         level,
				Since:         since,
				Until:         until,
				DatePreset:    preset,
				TimeIncrement: strings.TrimSpace(argString(call, "time_increment")),
				MaxRows:       maxRows,
				MaxPages:      5,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			rows := make([]map[string]any, 0, len(res.Rows))
			for _, r := range res.Rows {
				actions := make([]map[string]any, 0, len(r.Results))
				for _, a := range r.Results {
					actions = append(actions, map[string]any{
						"action_type": a.ActionType,
						"value":       a.Value,
					})
				}
				rows = append(rows, map[string]any{
					"date_start":    r.DateStart,
					"date_stop":     r.DateStop,
					"campaign_id":   r.CampaignID,
					"campaign_name": sdkmcp.Untrusted("campaign_name", r.CampaignName),
					"adset_id":      r.AdSetID,
					"adset_name":    sdkmcp.Untrusted("adset_name", r.AdSetName),
					"ad_id":         r.AdID,
					"ad_name":       sdkmcp.Untrusted("ad_name", r.AdName),
					"currency":      res.Currency,
					"spend":         r.Spend,
					"impressions":   r.Impressions,
					"clicks":        r.Clicks,
					"reach":         r.Reach,
					"results":       actions,
				})
			}

			period := map[string]any{"date_preset": preset}
			if since != "" {
				period = map[string]any{"since": since, "until": until}
			}

			return map[string]any{
				"account":            acc.Alias,
				"object_id":          res.ObjectID,
				"ad_account_id":      res.AccountID,
				"level":              level,
				"period":             period,
				"currency":           res.Currency,
				"timezone":           res.Timezone,
				"attribution_source": res.AttributionSource,
				"count":              len(rows),
				"complete":           !res.Truncated,
				"next_cursor":        res.NextCursor,
				"rows":               rows,
			}, nil
		},
	}
}

// campaignEffectiveStatusesForFilter maps friendly status_filter values to Meta effective_status lists.
func campaignEffectiveStatusesForFilter(filter string) ([]string, error) {
	switch strings.ToLower(strings.TrimSpace(filter)) {
	case "", "all":
		return nil, nil
	case "active":
		return []string{"ACTIVE"}, nil
	case "paused":
		return []string{"PAUSED", "CAMPAIGN_PAUSED"}, nil
	case "issues":
		return []string{"WITH_ISSUES", "DISAPPROVED", "PENDING_REVIEW", "IN_PROCESS"}, nil
	case "paused_or_issues":
		return []string{"PAUSED", "CAMPAIGN_PAUSED", "WITH_ISSUES", "DISAPPROVED", "PENDING_REVIEW"}, nil
	default:
		return nil, sdkmcp.NewToolError("invalid_arguments", fmt.Sprintf("Unsupported status_filter %q.", filter), "Use one of: all, active, paused, issues, paused_or_issues.")
	}
}

// toolListCampaigns implements metaads_list_campaigns.
func toolListCampaigns(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_campaigns",
		Group:       "default",
		Default:     true,
		Description: "List campaigns in a Meta Ad Account, optionally filtering active, paused, or errored/issue campaigns, with currency-formatted budgets.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"ad_account_id": map[string]any{"type": "string", "description": "Meta ad account ID ('act_123' or '123')."},
				"status_filter": map[string]any{"type": "string", "enum": []string{"all", "active", "paused", "issues", "paused_or_issues"}, "description": "Filter by effective status (default 'all')."},
				"limit":         map[string]any{"type": "integer", "minimum": 1, "maximum": maxPageLimit, "description": "Maximum campaigns to return (default 25, max 100)."},
				"after":         map[string]any{"type": "string", "description": "Optional pagination cursor from next_cursor."},
			},
			"required":             []string{"ad_account_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			actID, err := validateAdAccountID(argString(call, "ad_account_id"))
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			statuses, err := campaignEffectiveStatusesForFilter(argString(call, "status_filter"))
			if err != nil {
				return nil, err
			}
			currency, timezone, err := fetchAdAccountCurrency(ctx, acc.Client.metaads, actID)
			if err != nil {
				return nil, err
			}
			tr, _, err := acc.Client.metaads.ListCampaigns(ctx, metaads.ListCampaignsParams{
				AdAccountID:     actID,
				Limit:           &limit,
				After:           strings.TrimSpace(argString(call, "after")),
				EffectiveStatus: statuses,
				Fields:          "id,name,status,effective_status,objective,daily_budget,lifetime_budget,spend_cap,start_time,stop_time",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode campaigns response.", "Retry or verify the ad account ID.")
			}
			nextCursor, complete := nextCursorAndComplete(env)
			items := make([]map[string]any, 0, len(env.Data))
			for _, row := range env.Data {
				items = append(items, map[string]any{
					"id":               jsonStringField(row, "id"),
					"name":             sdkmcp.Untrusted("campaign_name", jsonStringField(row, "name")),
					"status":           jsonStringField(row, "status"),
					"effective_status": jsonStringField(row, "effective_status"),
					"objective":        jsonStringField(row, "objective"),
					"currency":         currency,
					"daily_budget":     formatMinorBudget(jsonStringField(row, "daily_budget"), currency),
					"lifetime_budget":  formatMinorBudget(jsonStringField(row, "lifetime_budget"), currency),
					"spend_cap":        formatMinorBudget(jsonStringField(row, "spend_cap"), currency),
					"start_time":       jsonStringField(row, "start_time"),
					"stop_time":        jsonStringField(row, "stop_time"),
				})
			}
			return map[string]any{
				"account":       acc.Alias,
				"ad_account_id": actID,
				"currency":      currency,
				"timezone":      timezone,
				"status_filter": argString(call, "status_filter"),
				"count":         len(items),
				"complete":      complete,
				"next_cursor":   nextCursor,
				"campaigns":     items,
			}, nil
		},
	}
}

// toolListAdSets implements metaads_list_ad_sets.
func toolListAdSets(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_ad_sets",
		Group:       "default",
		Default:     true,
		Description: "List ad sets in a Meta Ad Account with status, effective status, and currency-formatted budgets.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"ad_account_id": map[string]any{"type": "string", "description": "Meta ad account ID ('act_123' or '123')."},
				"status_filter": map[string]any{"type": "string", "enum": []string{"all", "active", "paused", "issues", "paused_or_issues"}, "description": "Filter by effective status (default 'all')."},
				"limit":         map[string]any{"type": "integer", "minimum": 1, "maximum": maxPageLimit, "description": "Maximum ad sets to return (default 25, max 100)."},
			},
			"required":             []string{"ad_account_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			actID, err := validateAdAccountID(argString(call, "ad_account_id"))
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			statuses, err := campaignEffectiveStatusesForFilter(argString(call, "status_filter"))
			if err != nil {
				return nil, err
			}
			currency, timezone, err := fetchAdAccountCurrency(ctx, acc.Client.metaads, actID)
			if err != nil {
				return nil, err
			}
			tr, _, err := acc.Client.metaads.ListAdSets(ctx, metaads.ListAdSetsParams{
				AdAccountID:     actID,
				Limit:           &limit,
				EffectiveStatus: statuses,
				Fields:          "id,name,campaign_id,status,effective_status,daily_budget,lifetime_budget,start_time,end_time",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode ad sets response.", "Retry or verify the ad account ID.")
			}
			nextCursor, complete := nextCursorAndComplete(env)
			items := make([]map[string]any, 0, len(env.Data))
			for _, row := range env.Data {
				items = append(items, map[string]any{
					"id":               jsonStringField(row, "id"),
					"name":             sdkmcp.Untrusted("adset_name", jsonStringField(row, "name")),
					"campaign_id":      jsonStringField(row, "campaign_id"),
					"status":           jsonStringField(row, "status"),
					"effective_status": jsonStringField(row, "effective_status"),
					"currency":         currency,
					"daily_budget":     formatMinorBudget(jsonStringField(row, "daily_budget"), currency),
					"lifetime_budget":  formatMinorBudget(jsonStringField(row, "lifetime_budget"), currency),
					"start_time":       jsonStringField(row, "start_time"),
					"end_time":         jsonStringField(row, "end_time"),
				})
			}
			return map[string]any{
				"account":       acc.Alias,
				"ad_account_id": actID,
				"currency":      currency,
				"timezone":      timezone,
				"count":         len(items),
				"complete":      complete,
				"next_cursor":   nextCursor,
				"ad_sets":       items,
			}, nil
		},
	}
}

// toolListAds implements metaads_list_ads.
func toolListAds(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_ads",
		Group:       "default",
		Default:     true,
		Description: "List ads in a Meta Ad Account with status, effective status, campaign ID, and ad set ID.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":       map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"ad_account_id": map[string]any{"type": "string", "description": "Meta ad account ID ('act_123' or '123')."},
				"limit":         map[string]any{"type": "integer", "minimum": 1, "maximum": maxPageLimit, "description": "Maximum ads to return (default 25, max 100)."},
			},
			"required":             []string{"ad_account_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			actID, err := validateAdAccountID(argString(call, "ad_account_id"))
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			tr, _, err := acc.Client.metaads.ListAds(ctx, metaads.ListAdsParams{
				AdAccountID: actID,
				Limit:       &limit,
				Fields:      "id,name,campaign_id,adset_id,status,effective_status",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode ads response.", "Retry or verify the ad account ID.")
			}
			nextCursor, complete := nextCursorAndComplete(env)
			items := make([]map[string]any, 0, len(env.Data))
			for _, row := range env.Data {
				items = append(items, map[string]any{
					"id":               jsonStringField(row, "id"),
					"name":             sdkmcp.Untrusted("ad_name", jsonStringField(row, "name")),
					"campaign_id":      jsonStringField(row, "campaign_id"),
					"adset_id":         jsonStringField(row, "adset_id"),
					"status":           jsonStringField(row, "status"),
					"effective_status": jsonStringField(row, "effective_status"),
				})
			}
			return map[string]any{
				"account":       acc.Alias,
				"ad_account_id": actID,
				"count":         len(items),
				"complete":      complete,
				"next_cursor":   nextCursor,
				"ads":           items,
			}, nil
		},
	}
}

// toolGetObject implements metaads_get_object.
func toolGetObject(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_object",
		Group:       "default",
		Default:     true,
		Description: "Read a Meta Ads campaign, ad set, or ad by numeric ID, verifying the returned ID matches and formatting budgets with currency.",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"object_id": map[string]any{"type": "string", "description": "Numeric Meta object ID (campaign, ad set, or ad)."},
			},
			"required":             []string{"object_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			objID, err := validateNumericID(argString(call, "object_id"), "object_id")
			if err != nil {
				return nil, err
			}
			obj, err := fetchObjectStrict(ctx, acc.Client.metaads, objID, "id,name,status,effective_status,objective,account_id,daily_budget,lifetime_budget,spend_cap,start_time,stop_time,end_time")
			if err != nil {
				return nil, err
			}
			currency := ""
			actID := jsonStringField(obj, "account_id")
			if actID != "" {
				if cur, _, cErr := fetchAdAccountCurrency(ctx, acc.Client.metaads, actID); cErr == nil {
					currency = cur
				}
			}
			return map[string]any{
				"account":          acc.Alias,
				"id":               objID,
				"ad_account_id":    actID,
				"name":             sdkmcp.Untrusted("object_name", jsonStringField(obj, "name")),
				"status":           jsonStringField(obj, "status"),
				"effective_status": jsonStringField(obj, "effective_status"),
				"objective":        jsonStringField(obj, "objective"),
				"currency":         currency,
				"daily_budget":     formatMinorBudget(jsonStringField(obj, "daily_budget"), currency),
				"lifetime_budget":  formatMinorBudget(jsonStringField(obj, "lifetime_budget"), currency),
				"spend_cap":        formatMinorBudget(jsonStringField(obj, "spend_cap"), currency),
				"start_time":       jsonStringField(obj, "start_time"),
				"stop_time":        jsonStringField(obj, "stop_time"),
				"end_time":         jsonStringField(obj, "end_time"),
			}, nil
		},
	}
}

// toolListActivities implements metaads_list_activities.
func toolListActivities(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_activities",
		Group:       "default",
		Default:     true,
		Description: "List recent audit activities on a Meta Ad Account or campaign (status changes, budget updates, edits).",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"object_id": map[string]any{"type": "string", "description": "Ad account ID ('act_123') or numeric object ID."},
				"limit":     map[string]any{"type": "integer", "minimum": 1, "maximum": maxPageLimit, "description": "Maximum activity entries to return (default 25, max 100)."},
				"after":     map[string]any{"type": "string", "description": "Optional pagination cursor from next_cursor."},
			},
			"required":             []string{"object_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			objID, err := validateObjectOrAccountID(argString(call, "object_id"), "object_id")
			if err != nil {
				return nil, err
			}
			limit, err := normalizePageLimit(argInt(call, "limit"))
			if err != nil {
				return nil, err
			}
			tr, _, err := acc.Client.metaads.ListActivities(ctx, metaads.ListActivitiesParams{
				ObjectID: objID,
				Limit:    &limit,
				After:    strings.TrimSpace(argString(call, "after")),
				Fields:   "type,event_type,event_time,object_id,object_name,translated_event_type",
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			var env graphPageEnvelope
			if err := tr.Decode(&env); err != nil {
				return nil, sdkmcp.NewToolError("upstream_error", "Could not decode activities response.", "Retry or verify the object ID.")
			}
			nextCursor, complete := nextCursorAndComplete(env)
			items := make([]map[string]any, 0, len(env.Data))
			for _, row := range env.Data {
				items = append(items, map[string]any{
					"event_type":            jsonStringField(row, "event_type"),
					"translated_event_type": sdkmcp.Untrusted("activity_label", jsonStringField(row, "translated_event_type")),
					"event_time":            jsonStringField(row, "event_time"),
					"object_id":             jsonStringField(row, "object_id"),
					"object_name":           sdkmcp.Untrusted("object_name", jsonStringField(row, "object_name")),
				})
			}
			return map[string]any{
				"account":     acc.Alias,
				"object_id":   objID,
				"count":       len(items),
				"complete":    complete,
				"next_cursor": nextCursor,
				"activities":  items,
			}, nil
		},
	}
}
