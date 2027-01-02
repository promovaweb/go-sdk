package composiomcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// accountProperty is the shared InputSchema property for choosing a configured Composio account.
var accountProperty = map[string]any{
	"type":        "string",
	"description": "Account alias configured for this user (optional when only one account is configured).",
}

// validConnectedAccountStatuses lists the documented Composio connected account statuses.
var validConnectedAccountStatuses = []string{
	"ACTIVE",
	"INITIATED",
	"INITIALIZING",
	"INACTIVE",
	"EXPIRED",
	"FAILED",
}

// validLogStatuses lists the status filter values accepted by composio_list_execution_logs.
var validLogStatuses = []string{
	"success",
	"error",
	"failed",
}

// defaultTools returns the 12 read-only tools enabled by default.
func defaultTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(reg),
		toolListConnectedAccounts(reg),
		toolGetConnectedAccount(reg),
		toolConnectionsHealth(reg),
		toolListToolkits(reg),
		toolGetToolkit(reg),
		toolListTools(reg),
		toolGetTool(reg),
		toolListExecutionLogs(reg, cfg),
		toolGetExecutionLog(reg),
		toolListActiveTriggers(reg),
		toolListTriggerTypes(reg),
	}
}

// toolListAccounts returns the composio_list_accounts tool.
func toolListAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Group:       "accounts",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Composio Accounts"),
		Description: "List the Composio accounts configured for the authenticated user (alias and label only, never API keys).",
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           map[string]any{},
			"additionalProperties": false,
		}),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			list := reg.List(call.Identity.Subject)
			items := make([]map[string]any, 0, len(list))
			for _, item := range list {
				entry := map[string]any{
					"alias": item.Alias,
				}
				if item.Label != "" {
					entry["label"] = item.Label
				}
				items = append(items, entry)
			}
			return map[string]any{
				"accounts": items,
				"count":    len(items),
			}, nil
		},
	}
}

// formatConnectedAccountSummary converts a ConnectedAccountSummary into a safe,
// secret-free map suitable for MCP tool responses.
func formatConnectedAccountSummary(item composio.ConnectedAccountSummary) map[string]any {
	out := map[string]any{
		"id":           item.ID,
		"toolkit_slug": toolkitSlugOf(item.Toolkit),
		"status":       item.Status,
		"health":       connectedAccountStatusCategory(item.Status, item.IsDisabled),
		"is_disabled":  item.IsDisabled,
		"created_at":   item.CreatedAt,
		"updated_at":   item.UpdatedAt,
	}
	if alias := untrustedIfNonEmpty("alias", item.Alias); alias != nil {
		out["alias"] = alias
	}
	if reason := untrustedIfNonEmpty("status_reason", item.StatusReason); reason != nil {
		out["status_reason"] = reason
	}
	if item.State != nil && item.State.AuthScheme != "" {
		out["auth_scheme"] = item.State.AuthScheme
	} else if item.AuthScheme != "" {
		out["auth_scheme"] = item.AuthScheme
	}
	if item.AuthConfig != nil {
		out["auth_config_id"] = item.AuthConfig.ID
		out["is_composio_managed"] = item.AuthConfig.IsComposioManaged
	}
	return out
}

// toolListConnectedAccounts returns the composio_list_connected_accounts tool.
func toolListConnectedAccounts(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_connected_accounts",
		Group:       "connections",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Connected Accounts"),
		Description: "List connected accounts belonging to the caller's registered UserID, showing service, status, and whether reconnection is needed. Never returns tokens or credentials.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slugs": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of toolkit slugs to filter by (for example, [\"gmail\", \"slack\"]).",
				},
				"statuses": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string", "enum": validConnectedAccountStatuses},
					"description": "Optional list of connection statuses to filter by.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of items per page (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			toolkits, err := call.StringSlice("toolkit_slugs")
			if err != nil {
				return nil, err
			}
			statuses, err := call.StringSlice("statuses")
			if err != nil {
				return nil, err
			}
			for _, st := range statuses {
				if !containsString(validConnectedAccountStatuses, st) {
					return nil, sdkmcp.NewToolError(
						"invalid_argument",
						fmt.Sprintf("Invalid connected account status %q.", st),
						fmt.Sprintf("Use one of: %s.", strings.Join(validConnectedAccountStatuses, ", ")),
					)
				}
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}

			page, _, err := acc.Client.client.ConnectedAccounts.List(ctx, &composio.ConnectedAccountListOptions{
				UserIDs:      []string{acc.Client.userID},
				ToolkitSlugs: toolkits,
				Statuses:     statuses,
				Limit:        float64(limit),
				Cursor:       cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(page.Items))
			activeCount := 0
			needsReauthCount := 0
			pendingCount := 0
			omittedUnverified := 0
			for _, item := range page.Items {
				if item.UserID != acc.Client.userID {
					omittedUnverified++
					continue
				}
				switch connectedAccountStatusCategory(item.Status, item.IsDisabled) {
				case "active":
					activeCount++
				case "pending":
					pendingCount++
				default:
					needsReauthCount++
				}
				items = append(items, formatConnectedAccountSummary(item))
			}

			complete := page.NextCursor == "" && omittedUnverified == 0
			res := map[string]any{
				"account":            acc.Alias,
				"items":              items,
				"count":              len(items),
				"active_count":       activeCount,
				"needs_reauth_count": needsReauthCount,
				"pending_count":      pendingCount,
				"next_cursor":        page.NextCursor,
				"complete":           complete,
			}
			if omittedUnverified > 0 {
				res["omitted_unverified_count"] = omittedUnverified
				res["notice"] = fmt.Sprintf("Omitted %d connected account(s) without verified ownership for this user.", omittedUnverified)
			} else if !complete {
				res["notice"] = "More connected accounts exist; pass next_cursor to fetch the next page."
			}
			return res, nil
		},
	}
}

// toolGetConnectedAccount returns the composio_get_connected_account tool.
func toolGetConnectedAccount(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_connected_account",
		Group:       "connections",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Connected Account"),
		Description: "Inspect safe metadata for one connected account owned by the caller's registered UserID. Never returns OAuth tokens, API keys, or raw connection parameters.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"connected_account_id": map[string]any{
					"type":        "string",
					"description": "Connected account identifier (nanoid) to inspect.",
				},
			},
			"required":             []string{"connected_account_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			id, err := call.RequiredString("connected_account_id")
			if err != nil {
				return nil, err
			}

			got, err := verifyConnectedAccountDetail(ctx, acc.Client, id)
			if err != nil {
				return nil, err
			}

			out := map[string]any{
				"account":               acc.Alias,
				"id":                    got.ID,
				"toolkit_slug":          toolkitSlugOf(got.Toolkit),
				"status":                got.Status,
				"health":                connectedAccountStatusCategory(got.Status, got.IsDisabled),
				"is_disabled":           got.IsDisabled,
				"requested_scopes":      got.RequestedScopes,
				"requested_user_scopes": got.RequestedUserScopes,
				"created_at":            got.CreatedAt,
				"updated_at":            got.UpdatedAt,
			}
			if alias := untrustedIfNonEmpty("alias", got.Alias); alias != nil {
				out["alias"] = alias
			}
			if reason := untrustedIfNonEmpty("status_reason", got.StatusReason); reason != nil {
				out["status_reason"] = reason
			}
			if got.State != nil && got.State.AuthScheme != "" {
				out["auth_scheme"] = got.State.AuthScheme
			} else if got.AuthScheme != "" {
				out["auth_scheme"] = got.AuthScheme
			}
			if got.AuthConfig != nil {
				out["auth_config_id"] = got.AuthConfig.ID
				out["is_composio_managed"] = got.AuthConfig.IsComposioManaged
			}
			return out, nil
		},
	}
}

// toolConnectionsHealth returns the composio_connections_health tool.
func toolConnectionsHealth(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "connections_health",
		Group:       "connections",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Connected Accounts Health"),
		Description: "Summarize which connected accounts of the caller's registered UserID are active, pending, or need reconnection, with complete=true only when all pages were read.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slugs": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of toolkit slugs to restrict the health check.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			toolkits, err := call.StringSlice("toolkit_slugs")
			if err != nil {
				return nil, err
			}

			seen := make(map[string]struct{})
			cursor := ""
			pagesRead := 0
			complete := true
			activeCount := 0
			needsReauth := make([]map[string]any, 0)
			pending := make([]map[string]any, 0)
			totalScanned := 0
			omittedUnverified := 0

			for pagesRead < maxHealthPages {
				page, _, listErr := acc.Client.client.ConnectedAccounts.List(ctx, &composio.ConnectedAccountListOptions{
					UserIDs:      []string{acc.Client.userID},
					ToolkitSlugs: toolkits,
					Limit:        healthPageSize,
					Cursor:       cursor,
				})
				if listErr != nil {
					return nil, mapReadError(listErr)
				}
				pagesRead++
				for _, item := range page.Items {
					if item.UserID != acc.Client.userID {
						omittedUnverified++
						complete = false
						continue
					}
					totalScanned++
					switch connectedAccountStatusCategory(item.Status, item.IsDisabled) {
					case "active":
						activeCount++
					case "pending":
						pending = append(pending, formatConnectedAccountSummary(item))
					default:
						needsReauth = append(needsReauth, formatConnectedAccountSummary(item))
					}
				}
				if page.NextCursor == "" {
					break
				}
				if _, dup := seen[page.NextCursor]; dup {
					complete = false
					break
				}
				seen[page.NextCursor] = struct{}{}
				cursor = page.NextCursor
				if pagesRead == maxHealthPages {
					complete = false
				}
			}

			res := map[string]any{
				"account":               acc.Alias,
				"total_scanned":         totalScanned,
				"active_count":          activeCount,
				"needs_reauth_count":    len(needsReauth),
				"pending_count":         len(pending),
				"needs_reauth_accounts": needsReauth,
				"pending_accounts":      pending,
				"pages_read":            pagesRead,
				"complete":              complete,
			}
			if omittedUnverified > 0 {
				res["omitted_unverified_count"] = omittedUnverified
				res["notice"] = fmt.Sprintf("Omitted %d connected account(s) without verified ownership for this user.", omittedUnverified)
			} else if !complete {
				res["notice"] = fmt.Sprintf("Stopped after %d pages (%d accounts); filter by toolkit_slugs or inspect pages with composio_list_connected_accounts.", pagesRead, totalScanned)
			}
			return res, nil
		},
	}
}

// toolListToolkits returns the composio_list_toolkits tool.
func toolListToolkits(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_toolkits",
		Group:       "toolkits",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Composio Toolkits"),
		Description: "List available Composio services (toolkits) with optional search and category filters.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"search": map[string]any{
					"type":        "string",
					"description": "Optional text search matching toolkit name or slug.",
				},
				"category": map[string]any{
					"type":        "string",
					"description": "Optional category slug to filter toolkits.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of toolkits per page (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			search, err := call.String("search")
			if err != nil {
				return nil, err
			}
			category, err := call.String("category")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}

			page, _, err := acc.Client.client.Toolkits.List(ctx, &composio.ToolkitListOptions{
				Search:   search,
				Category: category,
				UserID:   acc.Client.userID,
				Limit:    float64(limit),
				Cursor:   cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(page.Items))
			for _, tk := range page.Items {
				entry := map[string]any{
					"slug":                          tk.Slug,
					"name":                          untrustedIfNonEmpty("toolkit_name", tk.Name),
					"auth_schemes":                  tk.AuthSchemes,
					"composio_managed_auth_schemes": tk.ComposioManagedAuthSchemes,
					"no_auth":                       tk.NoAuth,
					"type":                          tk.Type,
					"toolkit_type":                  tk.ToolkitType,
				}
				if tk.Meta != nil && tk.Meta.Description != "" {
					entry["description"] = untrustedIfNonEmpty("toolkit_description", tk.Meta.Description)
				}
				items = append(items, entry)
			}

			complete := page.NextCursor == ""
			res := map[string]any{
				"account":     acc.Alias,
				"items":       items,
				"count":       len(items),
				"next_cursor": page.NextCursor,
				"complete":    complete,
			}
			if !complete {
				res["notice"] = "More toolkits exist; pass next_cursor to fetch the next page."
			}
			return res, nil
		},
	}
}

// toolGetToolkit returns the composio_get_toolkit tool.
func toolGetToolkit(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_toolkit",
		Group:       "toolkits",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Composio Toolkit"),
		Description: "Get details for a Composio toolkit (service), including supported auth schemes and documentation links without credentials.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"slug": map[string]any{
					"type":        "string",
					"description": "Toolkit slug (for example, \"gmail\" or \"slack\").",
				},
				"version": map[string]any{
					"type":        "string",
					"description": "Optional toolkit version to inspect.",
				},
			},
			"required":             []string{"slug"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			slug, err := call.RequiredString("slug")
			if err != nil {
				return nil, err
			}
			version, err := call.String("version")
			if err != nil {
				return nil, err
			}
			var opts *composio.ToolkitOptions
			if version != "" {
				opts = &composio.ToolkitOptions{Version: version}
			}

			tk, _, err := acc.Client.client.Toolkits.Get(ctx, slug, opts)
			if err != nil {
				return nil, mapReadError(err)
			}

			out := map[string]any{
				"account":                       acc.Alias,
				"slug":                          tk.Slug,
				"name":                          untrustedIfNonEmpty("toolkit_name", tk.Name),
				"enabled":                       tk.Enabled,
				"composio_managed_auth_schemes": tk.ComposioManagedAuthSchemes,
				"docs_url":                      sdkmcp.SanitizeURLForOutput(tk.DocsURL),
				"auth_guide_url":                sdkmcp.SanitizeURLForOutput(tk.AuthGuideURL),
			}
			if tk.Meta != nil && tk.Meta.Description != "" {
				out["description"] = untrustedIfNonEmpty("toolkit_description", tk.Meta.Description)
			}
			return out, nil
		},
	}
}

// toolListTools returns the composio_list_tools tool.
func toolListTools(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_tools",
		Group:       "tools",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Composio Tools"),
		Description: "List or search Composio tools, optionally filtered by toolkit_slug, search text, or tags.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slug": map[string]any{
					"type":        "string",
					"description": "Optional toolkit slug (for example, \"gmail\").",
				},
				"search": map[string]any{
					"type":        "string",
					"description": "Optional keyword search on tool name or description.",
				},
				"query": map[string]any{
					"type":        "string",
					"description": "Optional semantic search query.",
				},
				"tags": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of tags to filter tools.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of tools per page (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			toolkitSlug, err := call.String("toolkit_slug")
			if err != nil {
				return nil, err
			}
			search, err := call.String("search")
			if err != nil {
				return nil, err
			}
			query, err := call.String("query")
			if err != nil {
				return nil, err
			}
			tags, err := call.StringSlice("tags")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}

			page, _, err := acc.Client.client.Tools.List(ctx, &composio.ToolListOptions{
				ToolkitSlug: toolkitSlug,
				Search:      search,
				Query:       query,
				Tags:        tags,
				UserID:      acc.Client.userID,
				Limit:       float64(limit),
				Cursor:      cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(page.Items))
			for _, tl := range page.Items {
				tkSlug := ""
				if tl.Toolkit != nil {
					tkSlug = tl.Toolkit.Slug
				}
				items = append(items, map[string]any{
					"slug":          tl.Slug,
					"name":          untrustedIfNonEmpty("tool_name", tl.Name),
					"description":   untrustedIfNonEmpty("tool_description", tl.Description),
					"toolkit_slug":  tkSlug,
					"scopes":        tl.Scopes,
					"tags":          tl.Tags,
					"version":       tl.Version,
					"is_deprecated": tl.IsDeprecated,
					"no_auth":       tl.NoAuth,
				})
			}

			complete := page.NextCursor == ""
			res := map[string]any{
				"account":     acc.Alias,
				"items":       items,
				"count":       len(items),
				"next_cursor": page.NextCursor,
				"complete":    complete,
			}
			if !complete {
				res["notice"] = "More tools exist; pass next_cursor to fetch the next page."
			}
			return res, nil
		},
	}
}

// toolGetTool returns the composio_get_tool tool.
func toolGetTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_tool",
		Group:       "tools",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Composio Tool"),
		Description: "Inspect a single Composio tool's schema, required parameters, scopes, and available versions.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"tool_slug": map[string]any{
					"type":        "string",
					"description": "Composio tool slug (for example, \"GMAIL_FETCH_EMAILS\").",
				},
				"version": map[string]any{
					"type":        "string",
					"description": "Optional tool version to inspect.",
				},
			},
			"required":             []string{"tool_slug"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			toolSlug, err := call.RequiredString("tool_slug")
			if err != nil {
				return nil, err
			}
			version, err := call.String("version")
			if err != nil {
				return nil, err
			}
			var opts *composio.ToolOptions
			if version != "" {
				opts = &composio.ToolOptions{Version: version}
			}

			tl, _, err := acc.Client.client.Tools.Get(ctx, toolSlug, opts)
			if err != nil {
				return nil, mapReadError(err)
			}

			tkSlug := ""
			if tl.Toolkit != nil {
				tkSlug = tl.Toolkit.Slug
			}
			out := map[string]any{
				"account":            acc.Alias,
				"slug":               tl.Slug,
				"name":               untrustedIfNonEmpty("tool_name", tl.Name),
				"description":        untrustedIfNonEmpty("tool_description", tl.Description),
				"toolkit_slug":       tkSlug,
				"version":            tl.Version,
				"available_versions": tl.AvailableVersions,
				"is_deprecated":      tl.IsDeprecated,
				"no_auth":            tl.NoAuth,
				"scopes":             tl.Scopes,
				"tags":               tl.Tags,
				"input_parameters":   scrubRawJSON(tl.InputParameters),
				"output_parameters":  scrubRawJSON(tl.OutputParameters),
			}
			if hd := untrustedIfNonEmpty("tool_human_description", tl.HumanDescription); hd != nil {
				out["human_description"] = hd
			}
			return out, nil
		},
	}
}

// toolListExecutionLogs returns the composio_list_execution_logs tool.
func toolListExecutionLogs(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_execution_logs",
		Group:       "logs",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Execution Logs"),
		Description: "Query tool execution logs for the caller's registered UserID within a bounded date range (default last 7 days in America/Sao_Paulo, max 31 days) and item limit (max 50), reporting complete=true only when no further pages exist.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"start_date": map[string]any{
					"type":        "string",
					"description": "Start date in YYYY-MM-DD (America/Sao_Paulo). Defaults to 7 days ending today.",
				},
				"end_date": map[string]any{
					"type":        "string",
					"description": "End date in YYYY-MM-DD (America/Sao_Paulo). Maximum window is 31 days.",
				},
				"status": map[string]any{
					"type":        "string",
					"enum":        validLogStatuses,
					"description": "Optional execution status filter (success, error, or failed).",
				},
				"toolkit_slug": map[string]any{
					"type":        "string",
					"description": "Optional toolkit slug filter.",
				},
				"tool_slug": map[string]any{
					"type":        "string",
					"description": "Optional tool slug filter.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxLogLimit,
					"description": fmt.Sprintf("Maximum number of log entries per page (1-%d, default %d).", maxLogLimit, defaultLogLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			from, to, startLabel, endLabel, err := resolveLogPeriod(call, cfg.now())
			if err != nil {
				return nil, err
			}
			status, err := call.String("status")
			if err != nil {
				return nil, err
			}
			if status != "" && !containsString(validLogStatuses, status) {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Invalid status %q.", status),
					fmt.Sprintf("Use one of: %s.", strings.Join(validLogStatuses, ", ")),
				)
			}
			toolkitSlug, err := call.String("toolkit_slug")
			if err != nil {
				return nil, err
			}
			toolSlug, err := call.String("tool_slug")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultLogLimit, maxLogLimit)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}

			filters := []composio.ExecutionLogQueryRequestFiltersItem{
				{Field: "user_id", Operator: "eq", Value: acc.Client.userID},
			}
			if status != "" {
				filters = append(filters, composio.ExecutionLogQueryRequestFiltersItem{Field: "status", Operator: "eq", Value: status})
			}
			if toolkitSlug != "" {
				filters = append(filters, composio.ExecutionLogQueryRequestFiltersItem{Field: "toolkit_slug", Operator: "eq", Value: toolkitSlug})
			}
			if toolSlug != "" {
				filters = append(filters, composio.ExecutionLogQueryRequestFiltersItem{Field: "tool_slug", Operator: "eq", Value: toolSlug})
			}

			qCtx, owners := withLogOwnersCapture(ctx)
			res, _, err := acc.Client.client.Logs.QueryExecutions(qCtx, composio.ExecutionLogQueryRequest{
				Cursor:         cursor,
				Filters:        filters,
				Limit:          float64Ptr(float64(limit)),
				OrderDirection: "desc",
				TimeRange: &composio.ExecutionLogQueryRequestTimeRange{
					From: float64(from.UnixMilli()),
					To:   float64(to.UnixMilli()),
				},
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(res.Logs))
			succeeded := 0
			failed := 0
			omittedOtherOwner := 0
			ownerVerified := true
			for _, entry := range res.Logs {
				owner := owners[entry.ID]
				if owner != "" && owner != acc.Client.userID {
					omittedOtherOwner++
					continue
				}
				if owner == "" {
					ownerVerified = false
				}
				switch strings.ToLower(strings.TrimSpace(entry.Status)) {
				case "success", "succeeded", "ok":
					succeeded++
				case "error", "failed", "failure":
					failed++
				}
				row := map[string]any{
					"id":        entry.ID,
					"type":      entry.Type,
					"status":    entry.Status,
					"level":     entry.Level,
					"timestamp": entry.Timestamp,
				}
				if msg := untrustedIfNonEmpty("log_message", entry.Message); msg != nil {
					row["message"] = msg
				}
				if entry.Metadata != nil {
					if entry.Metadata.AuthConfigID != "" {
						row["auth_config_id"] = entry.Metadata.AuthConfigID
					}
					if entry.Metadata.SessionID != "" {
						row["session_id"] = entry.Metadata.SessionID
					}
				}
				items = append(items, row)
			}

			complete := res.NextCursor == "" && omittedOtherOwner == 0
			out := map[string]any{
				"account": acc.Alias,
				"period": map[string]any{
					"start_date": startLabel,
					"end_date":   endLabel,
					"timezone":   "America/Sao_Paulo",
				},
				"items":           items,
				"count":           len(items),
				"succeeded_count": succeeded,
				"failed_count":    failed,
				"owner_verified":  ownerVerified,
				"next_cursor":     res.NextCursor,
				"complete":        complete,
			}
			if omittedOtherOwner > 0 {
				out["omitted_other_owner_count"] = omittedOtherOwner
				out["notice"] = fmt.Sprintf("Discarded %d log entry(ies) belonging to another user.", omittedOtherOwner)
			} else if !complete {
				out["notice"] = "More execution logs exist in this period; pass next_cursor or narrow the date range."
			}
			return out, nil
		},
	}
}

// toolGetExecutionLog returns the composio_get_execution_log tool.
func toolGetExecutionLog(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_execution_log",
		Group:       "logs",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Execution Log"),
		Description: "Inspect one tool execution log by ID with secrets, tokens, and connection links redacted and external content marked as untrusted.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"log_id": map[string]any{
					"type":        "string",
					"description": "Execution log identifier returned by composio_list_execution_logs.",
				},
			},
			"required":             []string{"log_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			logID, err := call.RequiredString("log_id")
			if err != nil {
				return nil, err
			}
			if err = validatePathID("log_id", logID); err != nil {
				return nil, err
			}

			entry, _, err := acc.Client.client.Logs.GetExecution(ctx, logID)
			if err != nil {
				return nil, mapReadError(err)
			}
			if err = verifyExecutionLogOwnership(ctx, acc.Client, logID, entry); err != nil {
				return nil, err
			}

			out := map[string]any{
				"account":   acc.Alias,
				"id":        entry.ID,
				"type":      entry.Type,
				"status":    entry.Status,
				"level":     entry.Level,
				"timestamp": entry.Timestamp,
				"data":      scrubRawJSON(entry.Data),
				"metrics":   scrubRawJSON(entry.Metrics),
			}
			if msg := untrustedIfNonEmpty("log_message", entry.Message); msg != nil {
				out["message"] = msg
			}
			if entry.Metadata != nil && entry.Metadata.AuthConfigID != "" {
				out["auth_config_id"] = entry.Metadata.AuthConfigID
			}
			return out, nil
		},
	}
}

// triggerConnectedAccountID returns the connected account ID from a TriggerInstance,
// preferring the canonical snake_case field over the deprecated camelCase alias.
func triggerConnectedAccountID(t composio.TriggerInstance) string {
	if t.ConnectedAccountIDAlt != "" {
		return t.ConnectedAccountIDAlt
	}
	return t.ConnectedAccountID
}

// triggerDisplayName returns the trigger name from a TriggerInstance,
// preferring the canonical snake_case field over the deprecated camelCase alias.
func triggerDisplayName(t composio.TriggerInstance) string {
	if t.TriggerNameAlt != "" {
		return t.TriggerNameAlt
	}
	return t.TriggerName
}

// triggerDisabledAt returns the disabled timestamp from a TriggerInstance.
func triggerDisabledAt(t composio.TriggerInstance) string {
	if t.DisabledAtAlt != "" {
		return t.DisabledAtAlt
	}
	return t.DisabledAt
}

// triggerUpdatedAt returns the updated timestamp from a TriggerInstance.
func triggerUpdatedAt(t composio.TriggerInstance) string {
	if t.UpdatedAtAlt != "" {
		return t.UpdatedAtAlt
	}
	return t.UpdatedAt
}

// toolListActiveTriggers returns the composio_list_active_triggers tool.
func toolListActiveTriggers(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_active_triggers",
		Group:       "triggers",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Active Triggers"),
		Description: "List active trigger instances scoped strictly to the caller's registered UserID, without exposing internal trigger state or secrets.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"connected_account_ids": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of connected account IDs to filter triggers.",
				},
				"trigger_names": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of trigger slugs/names to filter by.",
				},
				"show_disabled": map[string]any{
					"type":        "boolean",
					"description": "When true, includes disabled trigger instances.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of trigger instances per page (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			connIDs, err := call.StringSlice("connected_account_ids")
			if err != nil {
				return nil, err
			}
			names, err := call.StringSlice("trigger_names")
			if err != nil {
				return nil, err
			}
			showDisabled, err := call.BoolPtr("show_disabled")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}

			page, _, err := acc.Client.client.Triggers.ListActive(ctx, &composio.ActiveTriggerListOptions{
				UserIDs:             []string{acc.Client.userID},
				ConnectedAccountIDs: connIDs,
				TriggerNames:        names,
				ShowDisabled:        showDisabled,
				Limit:               float64(limit),
				Cursor:              cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(page.Items))
			omittedUnverified := 0
			for _, trig := range page.Items {
				if trig.UserID != acc.Client.userID {
					omittedUnverified++
					continue
				}
				entry := map[string]any{
					"id":                   trig.ID,
					"trigger_name":         triggerDisplayName(trig),
					"connected_account_id": triggerConnectedAccountID(trig),
					"type":                 trig.Type,
					"polling_interval":     trig.PollingInterval,
					"version":              trig.Version,
					"updated_at":           triggerUpdatedAt(trig),
				}
				if da := triggerDisabledAt(trig); da != "" {
					entry["disabled_at"] = da
				}
				if dr := untrustedIfNonEmpty("disabled_reason", trig.DisabledReason); dr != nil {
					entry["disabled_reason"] = dr
				}
				if fr := untrustedIfNonEmpty("fallback_reason", trig.FallbackReason); fr != nil {
					entry["fallback_reason"] = fr
				}
				items = append(items, entry)
			}

			complete := page.NextCursor == "" && omittedUnverified == 0
			res := map[string]any{
				"account":     acc.Alias,
				"items":       items,
				"count":       len(items),
				"next_cursor": page.NextCursor,
				"complete":    complete,
			}
			if omittedUnverified > 0 {
				res["omitted_unverified_count"] = omittedUnverified
				res["notice"] = fmt.Sprintf("Omitted %d trigger instance(s) without verified ownership for this user.", omittedUnverified)
			} else if !complete {
				res["notice"] = "More trigger instances exist; pass next_cursor to fetch the next page."
			}
			return res, nil
		},
	}
}

// toolListTriggerTypes returns the composio_list_trigger_types tool.
func toolListTriggerTypes(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_trigger_types",
		Group:       "triggers",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Trigger Types"),
		Description: "List available Composio trigger types, optionally filtered by toolkit slugs.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slugs": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of toolkit slugs to filter trigger types.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of trigger types per page (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			toolkits, err := call.StringSlice("toolkit_slugs")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}

			page, _, err := acc.Client.client.Triggers.ListTypes(ctx, &composio.TriggerTypeListOptions{
				ToolkitSlugs: toolkits,
				Limit:        float64(limit),
				Cursor:       cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(page.Items))
			for _, tt := range page.Items {
				tkSlug := ""
				if tt.Toolkit != nil {
					tkSlug = tt.Toolkit.Slug
				}
				items = append(items, map[string]any{
					"slug":                            tt.Slug,
					"name":                            untrustedIfNonEmpty("trigger_name", tt.Name),
					"description":                     untrustedIfNonEmpty("trigger_description", tt.Description),
					"toolkit_slug":                    tkSlug,
					"types":                           tt.Types,
					"version":                         tt.Version,
					"requires_webhook_endpoint_setup": tt.RequiresWebhookEndpointSetup,
				})
			}

			complete := page.NextCursor == ""
			res := map[string]any{
				"account":     acc.Alias,
				"items":       items,
				"count":       len(items),
				"next_cursor": page.NextCursor,
				"complete":    complete,
			}
			if !complete {
				res["notice"] = "More trigger types exist; pass next_cursor to fetch the next page."
			}
			return res, nil
		},
	}
}

// containsString reports whether target appears in list.
func containsString(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
