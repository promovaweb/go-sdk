package metaadsmcp

import (
	"context"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	metaads "github.com/promovaweb/go-sdk/connectors/composio/meta-ads"
)

// optionalWriteTools builds non-spending operational write tools in the "write"
// group. New campaigns are strictly created PAUSED so no money is spent.
func optionalWriteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreatePausedCampaign(reg),
		toolPauseObject(reg),
		toolRenameObject(reg),
	}
}

// validCampaignObjectives lists Meta Ads ODAX campaign objectives.
var validCampaignObjectives = []string{
	"OUTCOME_AWARENESS",
	"OUTCOME_ENGAGEMENT",
	"OUTCOME_LEADS",
	"OUTCOME_SALES",
	"OUTCOME_TRAFFIC",
	"OUTCOME_APP_PROMOTION",
}

// parsePausedCampaignArgs parses and validates arguments for metaads_create_paused_campaign.
func parsePausedCampaignArgs(ctx context.Context, cli *metaads.Client, call sdkmcp.ToolCall) (metaads.CreatePausedCampaignRequest, string, string, error) {
	actID, err := validateAdAccountID(argString(call, "ad_account_id"))
	if err != nil {
		return metaads.CreatePausedCampaignRequest{}, "", "", err
	}
	name, err := call.RequiredString("name")
	if err != nil {
		return metaads.CreatePausedCampaignRequest{}, "", "", err
	}
	objective, err := call.RequiredString("objective")
	if err != nil {
		return metaads.CreatePausedCampaignRequest{}, "", "", err
	}
	accountCurrency, _, err := fetchAdAccountCurrency(ctx, cli, actID)
	if err != nil {
		return metaads.CreatePausedCampaignRequest{}, "", "", err
	}
	reqCur := strings.ToUpper(strings.TrimSpace(argString(call, "currency")))
	if reqCur != "" && reqCur != accountCurrency {
		return metaads.CreatePausedCampaignRequest{}, "", "", sdkmcp.NewToolError(
			"currency_mismatch",
			fmt.Sprintf("Requested currency %q does not match ad account %s currency %q.", reqCur, actID, accountCurrency),
			fmt.Sprintf("Use the ad account currency %q.", accountCurrency),
		)
	}
	dailyStr := strings.TrimSpace(argString(call, "daily_budget"))
	lifeStr := strings.TrimSpace(argString(call, "lifetime_budget"))
	if dailyStr != "" && lifeStr != "" {
		return metaads.CreatePausedCampaignRequest{}, "", "", sdkmcp.NewToolError("invalid_arguments", "daily_budget and lifetime_budget are mutually exclusive.", "Specify only one budget type or omit both.")
	}
	var dailyMoney, lifeMoney *metaads.Money
	budgetDesc := "(none; set at ad set level)"
	if dailyStr != "" {
		m, mErr := parseExactDecimalMoney(dailyStr, accountCurrency)
		if mErr != nil {
			return metaads.CreatePausedCampaignRequest{}, "", "", mErr
		}
		dailyMoney = &m
		budgetDesc = fmt.Sprintf("daily %s (%d minor units)", m.String(), m.MinorUnits)
	}
	if lifeStr != "" {
		m, mErr := parseExactDecimalMoney(lifeStr, accountCurrency)
		if mErr != nil {
			return metaads.CreatePausedCampaignRequest{}, "", "", mErr
		}
		lifeMoney = &m
		budgetDesc = fmt.Sprintf("lifetime %s (%d minor units)", m.String(), m.MinorUnits)
	}
	req := metaads.CreatePausedCampaignRequest{
		AccountID: actID,
		Campaign: metaads.PausedCampaignSpec{
			Name:           name,
			Objective:      objective,
			DailyBudget:    dailyMoney,
			LifetimeBudget: lifeMoney,
		},
	}
	return req, accountCurrency, budgetDesc, nil
}

// toolCreatePausedCampaign implements metaads_create_paused_campaign.
func toolCreatePausedCampaign(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_paused_campaign",
		Group:               "write",
		Description:         "Create a new Meta Ads campaign strictly in PAUSED status so no money is spent until explicitly activated in the isolated spend group.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":         map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"ad_account_id":   map[string]any{"type": "string", "description": "Meta ad account ID ('act_123' or '123')."},
				"name":            map[string]any{"type": "string", "description": "Campaign display name."},
				"objective":       map[string]any{"type": "string", "enum": validCampaignObjectives, "description": "Meta ODAX campaign objective."},
				"currency":        map[string]any{"type": "string", "description": "Optional 3-letter ISO-4217 currency code; must match the ad account currency."},
				"daily_budget":    map[string]any{"type": "string", "description": "Optional exact decimal daily budget string (e.g. '50.00' for BRL/USD, '2000' for JPY); mutually exclusive with lifetime_budget."},
				"lifetime_budget": map[string]any{"type": "string", "description": "Optional exact decimal lifetime budget string; mutually exclusive with daily_budget."},
			},
			"required":             []string{"ad_account_id", "name", "objective"},
			"additionalProperties": false,
		}),
		Preview: makePreview(func(ctx context.Context, call sdkmcp.ToolCall) (string, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return "", err
			}
			req, cur, budgetDesc, err := parsePausedCampaignArgs(ctx, acc.Client.metaads, call)
			if err != nil {
				return "", err
			}
			return fmt.Sprintf(
				"Create PAUSED campaign on Meta Ads account %s (ad_account=%s, currency=%s): name=%s, objective=%s, budget=%s. Status is strictly PAUSED (zero spend until explicitly activated via the isolated spend group).",
				formatAccountDisplay(acc), req.AccountID, cur, sdkmcp.QuotePreviewLabel(req.Campaign.Name), req.Campaign.Objective, budgetDesc,
			), nil
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			req, _, _, err := parsePausedCampaignArgs(ctx, acc.Client.metaads, call)
			if err != nil {
				return nil, err
			}
			res, err := acc.Client.metaads.CreatePausedCampaign(ctx, req)
			if err != nil {
				return nil, mapWriteError(err, "Check metaads_list_campaigns before retrying to avoid duplicate paused campaigns.")
			}
			return verifyWriteResult(true, "", res.CampaignID, "create_paused_campaign", map[string]any{
				"account":       acc.Alias,
				"ad_account_id": res.AccountID,
				"campaign_id":   res.CampaignID,
				"currency":      res.Currency,
				"timezone":      res.Timezone,
				"status":        res.Status,
			})
		},
	}
}

// toolPauseObject implements metaads_pause_object.
func toolPauseObject(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "pause_object",
		Group:               "write",
		Description:         "Pause a Meta Ads campaign, ad set, or ad (sets status to PAUSED to stop spending). Requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":   map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"object_id": map[string]any{"type": "string", "description": "Numeric Meta campaign, ad set, or ad ID to pause."},
			},
			"required":             []string{"object_id"},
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
			obj, err := fetchObjectStrict(ctx, acc.Client.metaads, objID, "id,name,status,effective_status")
			if err != nil {
				return "", err
			}
			curStatus := jsonStringField(obj, "status")
			if strings.EqualFold(curStatus, "PAUSED") {
				return "", sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Meta Ads object #%s (%s) is already PAUSED.", objID, sdkmcp.QuotePreviewLabel(jsonStringField(obj, "name"))),
					"No pause is needed.",
				)
			}
			return fmt.Sprintf(
				"Pause Meta Ads object #%s (%s) on account %s: status %s -> PAUSED.",
				objID, sdkmcp.QuotePreviewLabel(jsonStringField(obj, "name")), formatAccountDisplay(acc), curStatus,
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
			obj, err := fetchObjectStrict(ctx, acc.Client.metaads, objID, "id,name,status,effective_status")
			if err != nil {
				return nil, err
			}
			if strings.EqualFold(jsonStringField(obj, "status"), "PAUSED") {
				return nil, sdkmcp.NewToolError(
					"invalid_arguments",
					fmt.Sprintf("Meta Ads object #%s is already PAUSED.", objID),
					"No pause is needed.",
				)
			}
			res, err := acc.Client.metaads.PauseObject(ctx, metaads.PauseObjectRequest{ObjectID: objID})
			if err != nil {
				return nil, mapWriteError(err, "Check metaads_get_object to confirm whether the object is paused.")
			}
			return verifyWriteResult(strings.EqualFold(res.Status, "PAUSED"), objID, res.ObjectID, "pause_object", map[string]any{
				"account":   acc.Alias,
				"object_id": res.ObjectID,
				"status":    res.Status,
			})
		},
	}
}

// toolRenameObject implements metaads_rename_object.
func toolRenameObject(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "rename_object",
		Group:               "write",
		Description:         "Rename a Meta Ads campaign, ad set, or ad without changing its status or budget. Requires confirmation.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account":     map[string]any{"type": "string", "description": "Optional Composio Meta Ads account alias."},
				"object_id":   map[string]any{"type": "string", "description": "Numeric Meta object ID."},
				"object_type": map[string]any{"type": "string", "enum": []string{"CAMPAIGN", "AD_SET", "AD"}, "description": "Meta object type."},
				"new_name":    map[string]any{"type": "string", "description": "New display name."},
			},
			"required":             []string{"object_id", "object_type", "new_name"},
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
			newName, err := call.RequiredString("new_name")
			if err != nil {
				return "", err
			}
			fields, err := objectFieldsForType(objType, false)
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
			return fmt.Sprintf(
				"Rename Meta Ads %s #%s on account %s: %s -> %s.",
				objType, objID, formatAccountDisplay(acc), sdkmcp.QuotePreviewLabel(jsonStringField(obj, "name")), sdkmcp.QuotePreviewLabel(newName),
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
			newName, err := call.RequiredString("new_name")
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
			tr, _, err := acc.Client.metaads.RenameAdObject(ctx, metaads.RenameAdObjectParams{
				ObjectID:   objID,
				ObjectType: objType,
				Name:       newName,
			})
			if err != nil {
				return nil, mapWriteError(err, "Check metaads_get_object to confirm the updated name.")
			}
			var renameResp struct {
				Success *bool  `json:"success"`
				ID      string `json:"id"`
			}
			_ = tr.Decode(&renameResp)
			confirmed := (renameResp.Success != nil && *renameResp.Success) || (renameResp.ID != "" && renameResp.ID == objID)
			if (renameResp.Success != nil && !*renameResp.Success) || (renameResp.ID != "" && renameResp.ID != objID) || !confirmed {
				return nil, sdkmcp.NewToolError(
					"uncertain_outcome",
					fmt.Sprintf("Meta rename response did not confirm renaming object #%s.", objID),
					"Check metaads_get_object before retrying.",
				)
			}
			return map[string]any{
				"account":     acc.Alias,
				"object_id":   objID,
				"object_type": objType,
				"new_name":    sdkmcp.Untrusted("object_name", newName),
				"renamed":     true,
			}, nil
		},
	}
}
