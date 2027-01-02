package metaadsmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// spendTools builds the isolated "spend" group (WithSpend). Every tool in this
// group can spend real money and is disabled by default even under WithAllGroups.
func spendTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolActivateObject(reg),
		toolAdjustBudget(reg),
	}
}

// deleteTools builds the isolated "permanent_delete" group (WithPermanentDelete).
func deleteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolDeleteObject(reg),
	}
}

// summarizeWillSpendChildren builds a human-readable summary of active child ad
// sets and ads by name, including each ad set's budget and the exact daily
// spend sum in currency. When the child adsets list is missing, unreadable, or
// paginated/incomplete (paging.next non-empty), it returns an explicit warning
// and an unknown daily total — never a partial sum or "none".
func summarizeWillSpendChildren(obj map[string]json.RawMessage, campDaily *metaads.Money, currency string) (string, string) {
	raw, ok := obj["adsets"]
	if !ok || len(raw) == 0 {
		return "WARNING: child ad sets list missing or unreadable (incomplete)", "unknown (WARNING: child ad sets list missing or unreadable)"
	}
	var env struct {
		Data   []map[string]json.RawMessage `json:"data"`
		Paging struct {
			Next string `json:"next"`
		} `json:"paging"`
	}
	if json.Unmarshal(raw, &env) != nil || env.Data == nil {
		return "WARNING: child ad sets list unreadable (incomplete)", "unknown (WARNING: child ad sets list unreadable)"
	}
	adSetsIncomplete := strings.TrimSpace(env.Paging.Next) != ""
	if len(env.Data) == 0 && !adSetsIncomplete {
		if campDaily != nil {
			return "no active ad sets", formatMoneyOrNone(campDaily)
		}
		return "no active ad sets", "unknown (no active ad sets with readable daily budget)"
	}

	var entries []string
	var dailySum int64
	unknownDaily := adSetsIncomplete
	activeAdSets := 0

	for _, as := range env.Data {
		st := jsonStringField(as, "status")
		if st != "" && !strings.EqualFold(st, "ACTIVE") {
			continue
		}
		activeAdSets++
		asID := jsonStringField(as, "id")
		asName := sdkmcp.QuotePreviewLabel(jsonStringField(as, "name"))
		dMoney, dErr := parseOptionalMinor(jsonStringField(as, "daily_budget"), "daily_budget", currency)
		lMoney, lErr := parseOptionalMinor(jsonStringField(as, "lifetime_budget"), "lifetime_budget", currency)

		var budgetDesc string
		switch {
		case dErr != nil || lErr != nil:
			budgetDesc = "budget=UNREADABLE"
			unknownDaily = true
		case dMoney != nil:
			budgetDesc = "daily=" + formatMoneyOrNone(dMoney)
			dailySum += dMoney.MinorUnits
		case lMoney != nil:
			budgetDesc = "lifetime=" + formatMoneyOrNone(lMoney)
			if campDaily == nil {
				unknownDaily = true
			}
		default:
			if campDaily != nil {
				budgetDesc = "uses campaign budget"
			} else {
				budgetDesc = "budget=unknown"
				unknownDaily = true
			}
		}

		var activeAds []string
		adsIncomplete := false
		if rawAds, hasAds := as["ads"]; hasAds && len(rawAds) > 0 {
			var adsEnv struct {
				Data   []map[string]json.RawMessage `json:"data"`
				Paging struct {
					Next string `json:"next"`
				} `json:"paging"`
			}
			if json.Unmarshal(rawAds, &adsEnv) != nil {
				adsIncomplete = true
			} else {
				if strings.TrimSpace(adsEnv.Paging.Next) != "" {
					adsIncomplete = true
				}
				for _, ad := range adsEnv.Data {
					adSt := jsonStringField(ad, "status")
					if adSt == "" || strings.EqualFold(adSt, "ACTIVE") {
						activeAds = append(activeAds, fmt.Sprintf("%s (#%s)", sdkmcp.QuotePreviewLabel(jsonStringField(ad, "name")), jsonStringField(ad, "id")))
					}
				}
			}
		}
		entry := fmt.Sprintf("ad_set %s (#%s, %s)", asName, asID, budgetDesc)
		if len(activeAds) > 0 && adsIncomplete {
			entry += fmt.Sprintf(" [ads: %s; WARNING: more ads exist (paginated)]", strings.Join(activeAds, ", "))
		} else if len(activeAds) > 0 {
			entry += fmt.Sprintf(" [ads: %s]", strings.Join(activeAds, ", "))
		} else if adsIncomplete {
			entry += " [ads: WARNING: incomplete/unreadable]"
		}
		entries = append(entries, entry)
	}

	if adSetsIncomplete {
		entries = append(entries, "WARNING: child ad sets list is paginated/incomplete (more ad sets exist beyond this page)")
	}

	if activeAdSets == 0 && !adSetsIncomplete {
		if campDaily != nil {
			return "no active ad sets", formatMoneyOrNone(campDaily)
		}
		return "no active ad sets", "unknown (no active ad sets)"
	}

	var totalText string
	switch {
	case adSetsIncomplete:
		totalText = "unknown (WARNING: child ad sets list is paginated/incomplete; real daily spend may be higher)"
	case unknownDaily:
		totalText = "unknown (at least one child has unreadable or non-daily budget)"
	case campDaily != nil:
		totalText = formatMoneyOrNone(campDaily) + " (campaign daily budget)"
	default:
		sumMoney := metaads.Money{MinorUnits: dailySum, Currency: currency}
		totalText = formatMoneyOrNone(&sumMoney)
	}
	return strings.Join(entries, "; "), totalText
}

// toolActivateObject implements metaads_activate_object.
func toolActivateObject(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "activate_object",
		Group:               "spend",
		Description:         "Activate a Meta Ads campaign, ad set, or ad (sets status to ACTIVE; SPENDS REAL MONEY). Isolated spend group. Preview inspects budgets, currency, schedule, and children that will start spending.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"object_id":   map[string]any{"type": "string", "description": "Numeric Meta campaign, ad set, or ad ID."},
				"object_type": map[string]any{"type": "string", "enum": []string{"CAMPAIGN", "AD_SET", "AD"}, "description": "Meta object type to activate."},
			},
			"required":             []string{"object_id", "object_type"},
			"additionalProperties": false,
		}),
		Preview: makePreview(func(ctx context.Context, call sdkmcp.ToolCall) (string, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return "", err
			}
			objID, err := validateNumericID(argString(call, "object_id"), "object_id")
			if err != nil {
				return "", err
			}
			objType, err := call.RequiredString("object_type")
			if err != nil {
				return "", err
			}
			fields, err := objectFieldsForType(objType, true)
			if err != nil {
				return "", err
			}
			obj, err := fetchObjectStrict(ctx, acc.Client.metaads, objID, fields)
			if err != nil {
				return "", err
			}
			if err = verifyMetaObjectType(obj, objType); err != nil {
				return "", err
			}
			if strings.EqualFold(jsonStringField(obj, "status"), "ACTIVE") {
				return "", sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Meta Ads %s #%s (%s) is already ACTIVE.", objType, objID, sdkmcp.QuotePreviewLabel(jsonStringField(obj, "name"))),
					"No activation is needed.",
				)
			}
			dry, err := acc.Client.metaads.ActivateObject(ctx, metaads.ActivateObjectRequest{
				ObjectID:   objID,
				ObjectType: objType,
				DryRun:     true,
			})
			if err != nil {
				return "", mapReadError(err)
			}
			budgetParts := make([]string, 0, 3)
			if dry.DailyBudget != nil {
				budgetParts = append(budgetParts, "daily="+formatMoneyOrNone(dry.DailyBudget))
			}
			if dry.LifetimeBudget != nil {
				budgetParts = append(budgetParts, "lifetime="+formatMoneyOrNone(dry.LifetimeBudget))
			}
			if dry.SpendCap != nil {
				budgetParts = append(budgetParts, "spend_cap="+formatMoneyOrNone(dry.SpendCap))
			}
			if len(budgetParts) == 0 && dry.EffectiveDailyBudget != nil {
				budgetParts = append(budgetParts, fmt.Sprintf("effective_daily(%s)=%s", dry.EffectiveBudgetSource, formatMoneyOrNone(dry.EffectiveDailyBudget)))
			}
			if len(budgetParts) == 0 && dry.EffectiveLifetimeBudget != nil {
				budgetParts = append(budgetParts, fmt.Sprintf("effective_lifetime(%s)=%s", dry.EffectiveBudgetSource, formatMoneyOrNone(dry.EffectiveLifetimeBudget)))
			}
			budgetText := "none at object level (check child ad sets)"
			if len(budgetParts) > 0 {
				budgetText = strings.Join(budgetParts, ", ")
			}
			childrenSummary := "self only"
			dailyTotalText := "unknown (no readable daily budget)"
			if strings.EqualFold(dry.ObjectType, "CAMPAIGN") {
				childrenSummary, dailyTotalText = summarizeWillSpendChildren(obj, dry.DailyBudget, dry.Currency)
			} else if dry.DailyBudget != nil {
				dailyTotalText = formatMoneyOrNone(dry.DailyBudget)
			} else if dry.EffectiveDailyBudget != nil {
				dailyTotalText = formatMoneyOrNone(dry.EffectiveDailyBudget)
			}
			return fmt.Sprintf(
				"ACTIVATE Meta Ads %s #%s (%s) on account %s (currency=%s, timezone=%s): status %s -> ACTIVE; budget=%s; will_spend=[%s]; estimated_daily_total=%s; paused_children=%v. REAL MONEY WARNING: activating this object starts live ad spend immediately and is never retried automatically.",
				dry.ObjectType, objID, sdkmcp.QuotePreviewLabel(dry.Name), formatAccountDisplay(acc), dry.Currency, dry.Timezone, dry.PreviousStatus, budgetText, childrenSummary, dailyTotalText, dry.PausedChildren,
			), nil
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
			objType, err := call.RequiredString("object_type")
			if err != nil {
				return nil, err
			}
			fields, err := objectFieldsForType(objType, false)
			if err != nil {
				return nil, err
			}
			obj, err := fetchObjectStrict(ctx, acc.Client.metaads, objID, fields)
			if err != nil {
				return nil, err
			}
			if err = verifyMetaObjectType(obj, objType); err != nil {
				return nil, err
			}
			if strings.EqualFold(jsonStringField(obj, "status"), "ACTIVE") {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Meta Ads %s #%s is already ACTIVE.", objType, objID),
					"No activation is needed.",
				)
			}
			res, err := acc.Client.metaads.ActivateObject(ctx, metaads.ActivateObjectRequest{
				ObjectID:          objID,
				ObjectType:        objType,
				ConfirmActivation: true,
			})
			if err != nil {
				return nil, mapWriteError(err, "Check metaads_get_object before retrying to verify whether the object is now ACTIVE.")
			}
			willSpend := res.WillSpendIDs
			if willSpend == nil {
				willSpend = []string{}
			}
			return verifyWriteResult(res.Activated, objID, res.ObjectID, "activate_object", map[string]any{
				"account":        acc.Alias,
				"object_id":      res.ObjectID,
				"object_type":    res.ObjectType,
				"name":           sdkmcp.Untrusted("object_name", res.Name),
				"currency":       res.Currency,
				"status":         res.NewStatus,
				"activated":      res.Activated,
				"will_spend_ids": willSpend,
			})
		},
	}
}

// parseOptionalMinor reads an optional Meta Graph API minor-unit string into
// *metaads.Money. Missing or "0" values return (nil, nil); unparseable or
// negative values return an error citing the received value so an unknown
// current budget is never silently presented as "(none)".
func parseOptionalMinor(raw, field, currency string) (*metaads.Money, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" || trimmed == "0" {
		return nil, nil
	}
	n, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || n < 0 {
		return nil, sdkmcp.NewToolError(
			"upstream_error",
			fmt.Sprintf("Meta returned an unreadable or negative current %s value %q; refusing to assume none.", field, trimmed),
			"Inspect the campaign budget directly in Meta Ads Manager before retrying.",
		)
	}
	return &metaads.Money{MinorUnits: n, Currency: currency}, nil
}

// formatPrevBudget formats a previous campaign budget, distinguishing between
// an unset budget ("(none)") and a campaign whose budget is configured at the
// ad set level (ABO).
func formatPrevBudget(prev *metaads.Money, adSetLevelBudget bool) string {
	if prev != nil {
		return formatMoneyOrNone(prev)
	}
	if adSetLevelBudget {
		return "set at ad set level (not campaign level)"
	}
	return "(none)"
}

// formatLargeIncreaseWarning highlights when a budget increase is at least 2x
// the current amount, including the exact difference (guarding against decimal
// separator mistakes such as 80.00 -> 8000.00).
func formatLargeIncreaseWarning(prev *metaads.Money, next metaads.Money) string {
	if prev == nil || prev.MinorUnits <= 0 || next.MinorUnits < prev.MinorUnits*2 {
		return ""
	}
	diff := metaads.Money{MinorUnits: next.MinorUnits - prev.MinorUnits, Currency: next.Currency}
	return fmt.Sprintf(" [WARNING: LARGE INCREASE (>= 2x): +%s (%d minor units)]", diff.String(), diff.MinorUnits)
}

// hasAdSetBudget reports whether the campaign payload includes ad sets (meaning
// budget is managed at ad set level when campaign-level budgets are unset).
func hasAdSetBudget(obj map[string]json.RawMessage) bool {
	raw, ok := obj["adsets"]
	if !ok || len(raw) == 0 {
		return false
	}
	var env struct {
		Data []map[string]json.RawMessage `json:"data"`
	}
	if json.Unmarshal(raw, &env) != nil {
		return false
	}
	return len(env.Data) > 0
}

// prepareBudgetChange reads the campaign and ad account currency, parses exact
// decimal strings into metaads.Money, and returns the validated request +
// human-readable before/after diff and campaign status.
func prepareBudgetChange(ctx context.Context, cli *metaads.Client, call sdkmcp.ToolCall) (metaads.AdjustBudgetRequest, string, string, string, string, error) {
	campID, err := validateNumericID(argString(call, "campaign_id"), "campaign_id")
	if err != nil {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", err
	}
	dailyStr := strings.TrimSpace(argString(call, "daily_budget"))
	lifeStr := strings.TrimSpace(argString(call, "lifetime_budget"))
	capStr := strings.TrimSpace(argString(call, "spend_cap"))
	if dailyStr == "" && lifeStr == "" && capStr == "" {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", sdkmcp.NewToolError("invalid_arguments", "At least one of daily_budget, lifetime_budget, or spend_cap is required.", "Provide an exact decimal string such as \"80.00\".")
	}
	if dailyStr != "" && lifeStr != "" {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", sdkmcp.NewToolError("invalid_arguments", "daily_budget and lifetime_budget are mutually exclusive.", "Specify only daily_budget or lifetime_budget.")
	}

	obj, err := fetchObjectStrict(ctx, cli, campID, "id,name,status,effective_status,account_id,daily_budget,lifetime_budget,spend_cap,adsets.limit(1){id,daily_budget,lifetime_budget}")
	if err != nil {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", err
	}
	actID := jsonStringField(obj, "account_id")
	if actID == "" {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", sdkmcp.NewToolError("upstream_error", fmt.Sprintf("Campaign %q did not return account_id; cannot verify currency.", campID), "Verify the campaign ID and ad account permissions.")
	}
	accountCurrency, _, err := fetchAdAccountCurrency(ctx, cli, actID)
	if err != nil {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", err
	}
	reqCur, err := call.RequiredString("currency")
	if err != nil {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", err
	}
	if strings.ToUpper(strings.TrimSpace(reqCur)) != accountCurrency {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", sdkmcp.NewToolError(
			"currency_mismatch",
			fmt.Sprintf("Requested currency %q does not match ad account currency %q.", reqCur, accountCurrency),
			fmt.Sprintf("Pass currency=%q to confirm the exact billing currency.", accountCurrency),
		)
	}

	prevDaily, err := parseOptionalMinor(jsonStringField(obj, "daily_budget"), "daily_budget", accountCurrency)
	if err != nil {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", err
	}
	prevLife, err := parseOptionalMinor(jsonStringField(obj, "lifetime_budget"), "lifetime_budget", accountCurrency)
	if err != nil {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", err
	}
	prevCap, err := parseOptionalMinor(jsonStringField(obj, "spend_cap"), "spend_cap", accountCurrency)
	if err != nil {
		return metaads.AdjustBudgetRequest{}, "", "", "", "", err
	}

	adSetLevel := prevDaily == nil && prevLife == nil && hasAdSetBudget(obj)
	campStatus := jsonStringField(obj, "effective_status")
	if campStatus == "" {
		campStatus = jsonStringField(obj, "status")
	}
	if campStatus == "" {
		campStatus = "UNKNOWN"
	}

	req := metaads.AdjustBudgetRequest{
		ObjectID:            campID,
		ObjectType:          "CAMPAIGN",
		AccountID:           actID,
		ConfirmBudgetChange: true,
	}

	var changes []string
	if dailyStr != "" {
		m, mErr := parseExactDecimalMoney(dailyStr, accountCurrency)
		if mErr != nil {
			return metaads.AdjustBudgetRequest{}, "", "", "", "", mErr
		}
		req.DailyBudget = &m
		switchNote := ""
		if prevLife != nil && prevDaily == nil {
			switchNote = fmt.Sprintf(" [SWITCHING from lifetime %s]", formatMoneyOrNone(prevLife))
		}
		changes = append(changes, fmt.Sprintf("daily_budget: %s -> %s%s%s", formatPrevBudget(prevDaily, adSetLevel), formatMoneyOrNone(&m), switchNote, formatLargeIncreaseWarning(prevDaily, m)))
	}
	if lifeStr != "" {
		m, mErr := parseExactDecimalMoney(lifeStr, accountCurrency)
		if mErr != nil {
			return metaads.AdjustBudgetRequest{}, "", "", "", "", mErr
		}
		req.LifetimeBudget = &m
		switchNote := ""
		if prevDaily != nil && prevLife == nil {
			switchNote = fmt.Sprintf(" [SWITCHING from daily %s]", formatMoneyOrNone(prevDaily))
		}
		changes = append(changes, fmt.Sprintf("lifetime_budget: %s -> %s%s%s", formatPrevBudget(prevLife, adSetLevel), formatMoneyOrNone(&m), switchNote, formatLargeIncreaseWarning(prevLife, m)))
	}
	if capStr != "" {
		m, mErr := parseExactDecimalMoney(capStr, accountCurrency)
		if mErr != nil {
			return metaads.AdjustBudgetRequest{}, "", "", "", "", mErr
		}
		req.SpendCap = &m
		changes = append(changes, fmt.Sprintf("spend_cap: %s -> %s%s", formatMoneyOrNone(prevCap), formatMoneyOrNone(&m), formatLargeIncreaseWarning(prevCap, m)))
	}

	return req, jsonStringField(obj, "name"), campStatus, accountCurrency, strings.Join(changes, "; "), nil
}

// toolAdjustBudget implements metaads_adjust_budget.
func toolAdjustBudget(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "adjust_budget",
		Group:               "spend",
		Description:         "Change a Meta Ads campaign daily budget, lifetime budget, or spend cap (SPENDS REAL MONEY). Isolated spend group. Accepts exact decimal strings and requires explicit currency matching the ad account; preview shows exact before/after amounts, minor units, currency, campaign status, large-increase warnings, and daily vs lifetime type.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":         map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"campaign_id":     map[string]any{"type": "string", "description": "Numeric Meta campaign ID."},
				"currency":        map[string]any{"type": "string", "description": "Required 3-letter ISO-4217 currency code matching the ad account (e.g. 'BRL', 'USD', 'JPY')."},
				"daily_budget":    map[string]any{"type": "string", "description": "Optional exact decimal daily budget string (e.g. '80.00' for BRL/USD, '2000' for JPY); mutually exclusive with lifetime_budget."},
				"lifetime_budget": map[string]any{"type": "string", "description": "Optional exact decimal lifetime budget string; mutually exclusive with daily_budget."},
				"spend_cap":       map[string]any{"type": "string", "description": "Optional exact decimal campaign spend cap string."},
			},
			"required":             []string{"campaign_id", "currency"},
			"additionalProperties": false,
		}),
		Preview: makePreview(func(ctx context.Context, call sdkmcp.ToolCall) (string, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return "", err
			}
			req, campName, campStatus, cur, diffText, err := prepareBudgetChange(ctx, acc.Client.metaads, call)
			if err != nil {
				return "", err
			}
			activeWarn := ""
			if strings.EqualFold(campStatus, "ACTIVE") {
				activeWarn = " ACTIVE CAMPAIGN WARNING: campaign is ACTIVE and this budget change takes effect and spends immediately."
			}
			return fmt.Sprintf(
				"ADJUST BUDGET on Meta Ads campaign #%s (%s, status=%s) in account %s (currency=%s): %s.%s REAL MONEY WARNING: changes live campaign spend limits and is never retried automatically.",
				req.ObjectID, sdkmcp.QuotePreviewLabel(campName), sdkmcp.QuotePreviewLabel(campStatus), formatAccountDisplay(acc), cur, diffText, activeWarn,
			), nil
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			req, _, _, _, _, err := prepareBudgetChange(ctx, acc.Client.metaads, call)
			if err != nil {
				return nil, err
			}
			res, err := acc.Client.metaads.AdjustBudget(ctx, req)
			if err != nil {
				return nil, mapWriteError(err, "Check metaads_get_object before retrying to confirm the current campaign budget.")
			}
			return verifyWriteResult(true, req.ObjectID, res.ObjectID, "adjust_budget", map[string]any{
				"account":                  acc.Alias,
				"campaign_id":              res.ObjectID,
				"currency":                 res.Currency,
				"previous_daily_budget":    formatMoneyOrNone(res.PreviousDailyBudget),
				"new_daily_budget":         formatMoneyOrNone(res.NewDailyBudget),
				"previous_lifetime_budget": formatMoneyOrNone(res.PreviousLifetimeBudget),
				"new_lifetime_budget":      formatMoneyOrNone(res.NewLifetimeBudget),
				"previous_spend_cap":       formatMoneyOrNone(res.PreviousSpendCap),
				"new_spend_cap":            formatMoneyOrNone(res.NewSpendCap),
			})
		},
	}
}

// summarizeDeleteImpact inspects the object being deleted to:
//   - list all child ad sets and ads (name and status) for CAMPAIGN/AD_SET,
//     refusing when child lists are missing, unreadable, or paginated;
//   - flag referencing ads for CUSTOM_AUDIENCE/AD_CREATIVE, or explicitly state
//     that usage could not be determined from the API response.
func summarizeDeleteImpact(obj map[string]json.RawMessage, objType string) (string, error) {
	switch strings.ToUpper(strings.TrimSpace(objType)) {
	case "CAMPAIGN":
		raw, ok := obj["adsets"]
		if !ok || len(raw) == 0 {
			return "", sdkmcp.NewToolError(
				"upstream_error",
				"Could not read child ad sets for campaign; refusing permanent deletion without listing what will be lost.",
				"Inspect the campaign's ad sets with metaads_list_ad_sets before retrying.",
			)
		}
		var env graphPageEnvelope
		if json.Unmarshal(raw, &env) != nil {
			return "", sdkmcp.NewToolError("upstream_error", "Could not decode child ad sets for campaign; refusing permanent deletion.", "Inspect the campaign before retrying.")
		}
		if _, complete := nextCursorAndComplete(env); !complete {
			return "", sdkmcp.NewToolError("upstream_error", "Campaign has more child ad sets than could be read in one page; refusing permanent deletion without listing all children.", "Delete child ad sets individually or verify in Meta Ads Manager.")
		}
		if len(env.Data) == 0 {
			return "children_deleted=[none]", nil
		}
		items := make([]string, 0, len(env.Data))
		for _, as := range env.Data {
			asDesc := fmt.Sprintf("ad_set %s (#%s, status=%s)", sdkmcp.QuotePreviewLabel(jsonStringField(as, "name")), jsonStringField(as, "id"), jsonStringField(as, "status"))
			if rawAds, hasAds := as["ads"]; hasAds && len(rawAds) > 0 {
				var adsEnv graphPageEnvelope
				if json.Unmarshal(rawAds, &adsEnv) != nil {
					return "", sdkmcp.NewToolError("upstream_error", "Could not decode child ads inside campaign; refusing permanent deletion.", "Inspect child ads before retrying.")
				}
				if _, adsComplete := nextCursorAndComplete(adsEnv); !adsComplete {
					return "", sdkmcp.NewToolError("upstream_error", "Campaign ad set has paginated child ads that could not all be listed; refusing permanent deletion.", "Verify child ads in Meta Ads Manager.")
				}
				if len(adsEnv.Data) > 0 {
					adNames := make([]string, 0, len(adsEnv.Data))
					for _, ad := range adsEnv.Data {
						adNames = append(adNames, fmt.Sprintf("%s (#%s, status=%s)", sdkmcp.QuotePreviewLabel(jsonStringField(ad, "name")), jsonStringField(ad, "id"), jsonStringField(ad, "status")))
					}
					asDesc += fmt.Sprintf(" [ads: %s]", strings.Join(adNames, ", "))
				}
			}
			items = append(items, asDesc)
		}
		return fmt.Sprintf("children_deleted=[%s]", strings.Join(items, "; ")), nil

	case "AD_SET":
		raw, ok := obj["ads"]
		if !ok || len(raw) == 0 {
			return "", sdkmcp.NewToolError(
				"upstream_error",
				"Could not read child ads for ad set; refusing permanent deletion without listing what will be lost.",
				"Inspect the ad set's ads with metaads_list_ads before retrying.",
			)
		}
		var env graphPageEnvelope
		if json.Unmarshal(raw, &env) != nil {
			return "", sdkmcp.NewToolError("upstream_error", "Could not decode child ads for ad set; refusing permanent deletion.", "Inspect the ad set before retrying.")
		}
		if _, complete := nextCursorAndComplete(env); !complete {
			return "", sdkmcp.NewToolError("upstream_error", "Ad set has more child ads than could be read in one page; refusing permanent deletion without listing all children.", "Delete child ads individually or verify in Meta Ads Manager.")
		}
		if len(env.Data) == 0 {
			return "children_deleted=[none]", nil
		}
		adNames := make([]string, 0, len(env.Data))
		for _, ad := range env.Data {
			adNames = append(adNames, fmt.Sprintf("ad %s (#%s, status=%s)", sdkmcp.QuotePreviewLabel(jsonStringField(ad, "name")), jsonStringField(ad, "id"), jsonStringField(ad, "status")))
		}
		return fmt.Sprintf("children_deleted=[%s]", strings.Join(adNames, "; ")), nil

	case "CUSTOM_AUDIENCE", "AD_CREATIVE":
		raw, ok := obj["ads"]
		if ok && len(raw) > 0 {
			var env graphPageEnvelope
			if json.Unmarshal(raw, &env) == nil && len(env.Data) > 0 {
				adNames := make([]string, 0, len(env.Data))
				for _, ad := range env.Data {
					adNames = append(adNames, fmt.Sprintf("%s (#%s, status=%s)", sdkmcp.QuotePreviewLabel(jsonStringField(ad, "name")), jsonStringField(ad, "id"), jsonStringField(ad, "status")))
				}
				return fmt.Sprintf("IN-USE WARNING: referenced by ads [%s]", strings.Join(adNames, ", ")), nil
			}
		}
		return fmt.Sprintf("usage_check=unknown (Meta API did not report whether ads still reference this %s)", objType), nil

	default:
		return "children_deleted=[none]", nil
	}
}

// toolDeleteObject implements metaads_delete_object.
func toolDeleteObject(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_object",
		Group:               "permanent_delete",
		Description:         "Permanently delete a Meta Ads campaign, ad set, ad, ad creative, or custom audience (isolated permanent_delete group). Requires delete permission and human confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"object_id":   map[string]any{"type": "string", "description": "Numeric Meta object ID to delete permanently."},
				"object_type": map[string]any{"type": "string", "enum": []string{"CAMPAIGN", "AD_SET", "AD", "AD_CREATIVE", "CUSTOM_AUDIENCE"}, "description": "Meta object type to delete."},
			},
			"required":             []string{"object_id", "object_type"},
			"additionalProperties": false,
		}),
		Preview: makePreview(func(ctx context.Context, call sdkmcp.ToolCall) (string, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return "", err
			}
			objID, err := validateNumericID(argString(call, "object_id"), "object_id")
			if err != nil {
				return "", err
			}
			objType, err := call.RequiredString("object_type")
			if err != nil {
				return "", err
			}
			fields, err := objectFieldsForType(objType, true)
			if err != nil {
				return "", err
			}
			obj, err := fetchObjectStrict(ctx, acc.Client.metaads, objID, fields)
			if err != nil {
				return "", err
			}
			if err = verifyMetaObjectType(obj, objType); err != nil {
				return "", err
			}
			impactText, err := summarizeDeleteImpact(obj, objType)
			if err != nil {
				return "", err
			}
			status := jsonStringField(obj, "effective_status")
			if status == "" {
				status = jsonStringField(obj, "status")
			}
			activeWarn := ""
			if strings.EqualFold(status, "ACTIVE") {
				activeWarn = " ACTIVE SPEND WARNING: this object is currently ACTIVE and spending."
			}
			return fmt.Sprintf(
				"PERMANENTLY DELETE Meta Ads %s #%s (%s, status=%s) on account %s; %s.%s This action cannot be undone and is never retried automatically.",
				objType, objID, sdkmcp.QuotePreviewLabel(jsonStringField(obj, "name")), sdkmcp.QuotePreviewLabel(status), formatAccountDisplay(acc), impactText, activeWarn,
			), nil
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
			objType, err := call.RequiredString("object_type")
			if err != nil {
				return nil, err
			}
			fields, err := objectFieldsForType(objType, false)
			if err != nil {
				return nil, err
			}
			obj, err := fetchObjectStrict(ctx, acc.Client.metaads, objID, fields)
			if err != nil {
				return nil, err
			}
			if err = verifyMetaObjectType(obj, objType); err != nil {
				return nil, err
			}
			res, err := acc.Client.metaads.DeleteObject(ctx, metaads.DeleteObjectRequest{
				ObjectType:    objType,
				ObjectID:      objID,
				ConfirmDelete: true,
			})
			if err != nil {
				return nil, mapWriteError(err, "Check metaads_get_object before retrying to verify whether the object was deleted.")
			}
			return verifyWriteResult(res.Deleted, objID, res.ObjectID, "delete_object", map[string]any{
				"account":     acc.Alias,
				"object_id":   res.ObjectID,
				"object_type": res.ObjectType,
				"deleted":     res.Deleted,
			})
		},
	}
}
