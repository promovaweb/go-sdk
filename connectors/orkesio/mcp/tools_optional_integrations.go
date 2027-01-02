package orkesiomcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// optionalIntegrationsTools returns all tools in the isolated "integrations"
// group (webhooks, chatwoot, proxy). This group is never enabled by default.
func optionalIntegrationsTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListWebhooks(reg),
		toolGetWebhookInfo(reg),
		toolCreateWebhook(reg, cfg),
		toolUpdateWebhook(reg, cfg),
		toolResendWebhookFailures(reg),
		toolDeleteWebhook(reg),
		toolGetChatwoot(reg),
		toolUpdateChatwoot(reg, cfg),
		toolGetProxyInfo(reg),
		toolUpdateProxy(reg),
	}
}

// toolListWebhooks lists webhooks with sanitized URLs and zero secrets.
func toolListWebhooks(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_webhooks",
		Description: "List inbox webhooks with sanitized URLs (secrets and query tokens are stripped).",
		Group:       "integrations",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List webhooks"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			hooks, _, err := acc.Client.Webhooks.List(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			items := make([]map[string]any, 0, len(hooks))
			anyRedacted := false
			for _, h := range hooks {
				dispURL, red := sanitizeIntegrationURLForOutput(h.URL)
				if red {
					anyRedacted = true
				}
				events := h.Events
				if events == nil {
					events = []orkesio.EventType{}
				}
				items = append(items, map[string]any{
					"webhook_id": h.ID,
					"name":       h.Name,
					"url":        dispURL,
					"enabled":    h.Enabled,
					"events":     events,
				})
			}
			out := map[string]any{"account": acc.Alias, "webhooks": items}
			if anyRedacted {
				out["url_redaction_note"] = "Webhook URL paths, query strings, and credentials are hidden to avoid exposing embedded secrets."
			}
			return out, nil
		},
	}
}

// toolGetWebhookInfo fetches a single webhook or its delivery failures.
func toolGetWebhookInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_webhook_info",
		Description: "Fetch webhook details (kind=details) or delivery failures (kind=failures) with sanitized URLs.",
		Group:       "integrations",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind", "webhook_id"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["details", "failures"]},
				"webhook_id": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get webhook info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			wid := argString(call.Arguments, "webhook_id")
			if err = validatePathID("webhook_id", wid); err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "kind") {
			case "details":
				h, _, err := acc.Client.Webhooks.Get(ctx, wid)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				if strings.TrimSpace(h.ID) == "" || h.ID != wid {
					return nil, &sdkmcp.ToolError{
						Code:    "not_found",
						Message: fmt.Sprintf("Webhook %q was not found in this Orkesio inbox.", wid),
					}
				}
				events := h.Events
				if events == nil {
					events = []orkesio.EventType{}
				}
				dispURL, red := sanitizeIntegrationURLForOutput(h.URL)
				out := map[string]any{
					"account":    acc.Alias,
					"webhook_id": h.ID,
					"name":       h.Name,
					"url":        dispURL,
					"enabled":    h.Enabled,
					"events":     events,
				}
				if red {
					out["url_redaction_note"] = "Webhook URL path, query string, and credentials are hidden to avoid exposing embedded secrets."
				}
				return out, nil
			case "failures":
				limit := argInt(call.Arguments, "limit")
				if limit <= 0 || limit > 100 {
					limit = 20
				}
				page, _, err := acc.Client.Webhooks.ListFailures(ctx, wid, orkesio.ListOptions{
					Limit:  limit,
					Cursor: argString(call.Arguments, "cursor"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "failures": page.Items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be details or failures."}
			}
		},
	}
}

// toolCreateWebhook creates a webhook validating destination host against
// WithWebhookHosts in preview and handler and showing destination domain in preview.
func toolCreateWebhook(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_webhook",
		Description:         "Create an inbox webhook (isolated integrations group). Requires an HTTPS destination host explicitly allowed by WithWebhookHosts and confirmation showing the destination domain.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["url"],
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"url": {"type": "string"},
				"events": {"type": "array", "items": {"type": "string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create webhook", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawURL, err := validateWebhookDestinationURL(argString(call.Arguments, "url"), cfg.webhookHosts)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Create webhook",
				previewField{"Account", acc.Alias},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Destination domain", hostOfURL(rawURL)},
				previewField{"Destination URL", sanitizeURLForOutput(rawURL)},
				previewField{"Events", strings.Join(argStringSlice(call.Arguments, "events"), ", ")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			rawURL, err := validateWebhookDestinationURL(argString(call.Arguments, "url"), cfg.webhookHosts)
			if err != nil {
				return nil, err
			}
			rawEvs := argStringSlice(call.Arguments, "events")
			evs := make([]orkesio.EventType, 0, len(rawEvs))
			for _, e := range rawEvs {
				evs = append(evs, orkesio.EventType(e))
			}
			h, _, err := acc.Client.Webhooks.Create(ctx, orkesio.WebhookCreateParams{
				Name:   argString(call.Arguments, "name"),
				URL:    rawURL,
				Events: evs,
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			dispURL, _ := sanitizeIntegrationURLForOutput(h.URL)
			return map[string]any{"account": acc.Alias, "webhook_id": h.ID, "url": dispURL}, nil
		},
	}
}

// toolUpdateWebhook updates a webhook (partial PATCH) validating destination
// host against WithWebhookHosts in preview and handler and showing current
// webhook state and destination domain in preview.
func toolUpdateWebhook(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_webhook",
		Description:         "Update an inbox webhook (isolated integrations group, partial PATCH). Requires any new url to match an HTTPS host allowed by WithWebhookHosts and confirmation showing current state and destination domain.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["webhook_id"],
			"properties": {
				"account": {"type": "string"},
				"webhook_id": {"type": "string"},
				"name": {"type": "string"},
				"url": {"type": "string"},
				"enabled": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update webhook", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			wid := argString(call.Arguments, "webhook_id")
			if err = validatePathID("webhook_id", wid); err != nil {
				return sdkmcp.Preview{}, err
			}
			var rawURL string
			if argHas(call.Arguments, "url") {
				rawURL, err = validateWebhookDestinationURL(argString(call.Arguments, "url"), cfg.webhookHosts)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
			}
			cur, _, err := acc.Client.Webhooks.Get(ctx, wid)
			if err != nil {
				return sdkmcp.Preview{}, translateOrkesioError(err)
			}
			if strings.TrimSpace(cur.ID) == "" || cur.ID != wid {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{
					Code:    "not_found",
					Message: fmt.Sprintf("Webhook %q was not found in this Orkesio inbox.", wid),
				}
			}
			curURL, _ := sanitizeIntegrationURLForOutput(cur.URL)
			domain := ""
			if rawURL != "" {
				domain = hostOfURL(rawURL)
			}
			return buildPreview("Update webhook",
				previewField{"Account", acc.Alias},
				previewField{"Webhook ID", wid},
				previewField{"Current state", fmt.Sprintf("name=%s url=%s enabled=%s", quoteUntrustedPreviewLabel(cur.Name), curURL, strconv.FormatBool(cur.Enabled))},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Destination domain", domain},
				previewField{"Destination URL", sanitizeURLForOutput(rawURL)},
				previewField{"Enabled", formatBoolPtr(argBoolPtr(call.Arguments, "enabled"))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			var rawURL string
			if argHas(call.Arguments, "url") {
				rawURL, err = validateWebhookDestinationURL(argString(call.Arguments, "url"), cfg.webhookHosts)
				if err != nil {
					return nil, err
				}
			}
			params := orkesio.WebhookUpdateParams{
				WebhookID: argString(call.Arguments, "webhook_id"),
				Name:      argStringPtr(call.Arguments, "name"),
				Enabled:   argBoolPtr(call.Arguments, "enabled"),
			}
			if rawURL != "" {
				params.URL = &rawURL
			}
			h, _, err := acc.Client.Webhooks.Update(ctx, params)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			dispURL, _ := sanitizeIntegrationURLForOutput(h.URL)
			return map[string]any{"account": acc.Alias, "webhook_id": h.ID, "url": dispURL}, nil
		},
	}
}

// toolResendWebhookFailures replays failed webhook deliveries with confirmation.
func toolResendWebhookFailures(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "resend_webhook_failures",
		Description:         "Resend failed deliveries for an inbox webhook. Requires confirmation.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["webhook_id"],
			"properties": {
				"account": {"type": "string"},
				"webhook_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Resend webhook failures", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Resend failed webhook deliveries",
				previewField{"Account", acc.Alias},
				previewField{"Webhook ID", argString(call.Arguments, "webhook_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Webhooks.ResendFailures(ctx, orkesio.WebhookResendParams{
				WebhookID: argString(call.Arguments, "webhook_id"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "result": res}, nil
		},
	}
}

// toolDeleteWebhook deletes an inbox webhook with confirmation.
func toolDeleteWebhook(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_webhook",
		Description:         "Delete an inbox webhook. Requires delete permission and confirmation.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["webhook_id"],
			"properties": {
				"account": {"type": "string"},
				"webhook_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete webhook", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			wid := argString(call.Arguments, "webhook_id")
			if err = validatePathID("webhook_id", wid); err != nil {
				return sdkmcp.Preview{}, err
			}
			cur, _, err := acc.Client.Webhooks.Get(ctx, wid)
			if err != nil {
				return sdkmcp.Preview{}, translateOrkesioError(err)
			}
			if strings.TrimSpace(cur.ID) == "" || cur.ID != wid {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{
					Code:    "not_found",
					Message: fmt.Sprintf("Webhook %q was not found in this Orkesio inbox.", wid),
				}
			}
			curURL, _ := sanitizeIntegrationURLForOutput(cur.URL)
			return buildPreview("Delete 1 webhook",
				previewField{"Account", acc.Alias},
				previewField{"Webhook ID", wid},
				previewField{"Current state", fmt.Sprintf("name=%s url=%s enabled=%s", quoteUntrustedPreviewLabel(cur.Name), curURL, strconv.FormatBool(cur.Enabled))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Webhooks.Delete(ctx, argString(call.Arguments, "webhook_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// toolGetChatwoot reads Chatwoot integration settings without exposing the token.
func toolGetChatwoot(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_chatwoot",
		Description: "Inspect Chatwoot integration settings (access token is never returned).",
		Group:       "integrations",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Chatwoot config"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			cfg, _, err := acc.Client.Chatwoot.Get(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			dispURL, red := sanitizeIntegrationURLForOutput(cfg.URL)
			out := map[string]any{
				"account":                 acc.Alias,
				"enabled":                 cfg.Enabled,
				"url":                     dispURL,
				"account_id":              cfg.AccountID,
				"chatwoot_inbox_id":       cfg.ChatwootInboxID,
				"ignore_groups":           cfg.IgnoreGroups,
				"sign_messages":           cfg.SignMessages,
				"create_new_conversation": cfg.CreateNewConversation,
			}
			if red {
				out["url_redaction_note"] = "Chatwoot URL path, query string, and credentials are hidden to avoid exposing embedded secrets."
			}
			return out, nil
		},
	}
}

// mergeChatwootConfig performs a safe read-modify-write for PUT /integrations/chatwoot
// (B2 + B6): reads current config, rejects masked tokens so credentials are
// never corrupted, validates public HTTPS URL, and preserves every omitted field.
func mergeChatwootConfig(ctx context.Context, cli *orkesio.Client, args map[string]any, allowedHosts []string) (before, after orkesio.ChatwootConfig, err error) {
	before, _, err = cli.Chatwoot.Get(ctx)
	if err != nil {
		return orkesio.ChatwootConfig{}, orkesio.ChatwootConfig{}, translateOrkesioError(err)
	}
	tok := strings.TrimSpace(before.AccessToken.Reveal())
	if isMaskedSecret(tok) {
		return orkesio.ChatwootConfig{}, orkesio.ChatwootConfig{}, &sdkmcp.ToolError{
			Code:    "chatwoot_token_masked",
			Message: "Cannot safely update Chatwoot via PUT: the API returned a masked access token. Update Chatwoot in the Orkesio dashboard to avoid overwriting credentials.",
		}
	}
	configured := before.Enabled || strings.TrimSpace(before.URL) != "" || before.AccountID != 0 || before.ChatwootInboxID != 0
	if tok == "" && configured {
		return orkesio.ChatwootConfig{}, orkesio.ChatwootConfig{}, &sdkmcp.ToolError{
			Code:    "chatwoot_token_missing",
			Message: "Cannot safely update Chatwoot via PUT: the API did not return the current access token, so saving would wipe credentials. Update Chatwoot in the Orkesio dashboard.",
		}
	}
	after = before
	if b := argBoolPtr(args, "enabled"); b != nil {
		after.Enabled = *b
	}
	if argHas(args, "url") {
		cleanURL, uErr := validateWebhookDestinationURL(argString(args, "url"), allowedHosts)
		if uErr != nil {
			return orkesio.ChatwootConfig{}, orkesio.ChatwootConfig{}, uErr
		}
		after.URL = cleanURL
	} else if after.URL != "" {
		if _, uErr := validatePublicHTTPSURL("url", after.URL); uErr != nil {
			return orkesio.ChatwootConfig{}, orkesio.ChatwootConfig{}, uErr
		}
	}
	if n := argIntPtr(args, "account_id"); n != nil {
		after.AccountID = *n
	}
	if n := argIntPtr(args, "chatwoot_inbox_id"); n != nil {
		after.ChatwootInboxID = *n
	}
	if b := argBoolPtr(args, "ignore_groups"); b != nil {
		after.IgnoreGroups = *b
	}
	if b := argBoolPtr(args, "sign_messages"); b != nil {
		after.SignMessages = *b
	}
	if b := argBoolPtr(args, "create_new_conversation"); b != nil {
		after.CreateNewConversation = *b
	}
	return before, after, nil
}

// formatChatwootSummary renders a token-free one-line summary of ChatwootConfig.
func formatChatwootSummary(c orkesio.ChatwootConfig) string {
	dispURL, _ := sanitizeIntegrationURLForOutput(c.URL)
	return fmt.Sprintf("enabled=%s url=%s account_id=%d inbox_id=%d ignore_groups=%s sign_messages=%s create_new_conversation=%s",
		strconv.FormatBool(c.Enabled),
		dispURL,
		c.AccountID,
		c.ChatwootInboxID,
		strconv.FormatBool(c.IgnoreGroups),
		strconv.FormatBool(c.SignMessages),
		strconv.FormatBool(c.CreateNewConversation),
	)
}

// toolUpdateChatwoot updates Chatwoot integration via safe read-modify-write
// (B2 + B6), enforcing WithWebhookHosts on destination URL changes and showing
// before/after without token in preview.
func toolUpdateChatwoot(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_chatwoot",
		Description:         "Update Chatwoot integration (isolated integrations group). Reads current config, preserves omitted fields, refuses if API token is masked, requires any new url to match an HTTPS host in WithWebhookHosts, and shows before/after without token.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"enabled": {"type": "boolean"},
				"url": {"type": "string"},
				"account_id": {"type": "integer"},
				"chatwoot_inbox_id": {"type": "integer"},
				"ignore_groups": {"type": "boolean"},
				"sign_messages": {"type": "boolean"},
				"create_new_conversation": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update Chatwoot integration", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			before, after, err := mergeChatwootConfig(ctx, acc.Client, call.Arguments, cfg.webhookHosts)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update Chatwoot integration (token omitted)",
				previewField{"Account", acc.Alias},
				previewField{"Before", formatChatwootSummary(before)},
				previewField{"After", formatChatwootSummary(after)},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			_, after, err := mergeChatwootConfig(ctx, acc.Client, call.Arguments, cfg.webhookHosts)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Chatwoot.Update(ctx, after)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			dispURL, _ := sanitizeIntegrationURLForOutput(res.URL)
			return map[string]any{
				"account":           acc.Alias,
				"enabled":           res.Enabled,
				"url":               dispURL,
				"account_id":        res.AccountID,
				"chatwoot_inbox_id": res.ChatwootInboxID,
			}, nil
		},
	}
}

// toolGetProxyInfo reads proxy config, countries, or cities without exposing credentials.
func toolGetProxyInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_proxy_info",
		Description: "Inspect inbox proxy configuration (kind=config, without credentials), available countries (kind=countries), or cities (kind=cities).",
		Group:       "integrations",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["config", "countries", "cities"]},
				"country": {"type": "string"},
				"state": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get proxy info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			kind := argString(call.Arguments, "kind")
			if kind == "" {
				kind = "config"
			}
			switch kind {
			case "config":
				cfg, _, err := acc.Client.Proxy.Get(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{
					"account": acc.Alias,
					"mode":    cfg.Mode,
					"country": cfg.Country,
					"state":   cfg.State,
					"city":    cfg.City,
				}, nil
			case "countries":
				list, _, err := acc.Client.Proxy.ListCountries(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "countries": list}, nil
			case "cities":
				res, _, err := acc.Client.Proxy.ListCities(ctx, orkesio.ProxyRegionCitiesParams{
					Country: argString(call.Arguments, "country"),
					State:   argString(call.Arguments, "state"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "cities": res}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be config, countries, or cities."}
			}
		},
	}
}

// toolUpdateProxy updates proxy mode/region (partial PATCH) with confirmation.
func toolUpdateProxy(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_proxy",
		Description:         "Update inbox proxy routing (isolated integrations group, partial PATCH). Requires confirmation.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"mode": {"type": "string"},
				"country": {"type": "string"},
				"state": {"type": "string"},
				"city": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update proxy", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update proxy routing",
				previewField{"Account", acc.Alias},
				previewField{"Mode", argString(call.Arguments, "mode")},
				previewField{"Country", argString(call.Arguments, "country")},
				previewField{"State", argString(call.Arguments, "state")},
				previewField{"City", argString(call.Arguments, "city")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Proxy.Update(ctx, orkesio.ProxyUpdateParams{
				Mode:    argStringPtr(call.Arguments, "mode"),
				Country: argStringPtr(call.Arguments, "country"),
				State:   argStringPtr(call.Arguments, "state"),
				City:    argStringPtr(call.Arguments, "city"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "mode": res.Mode, "country": res.Country}, nil
		},
	}
}
