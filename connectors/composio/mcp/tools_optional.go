package composiomcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// validTriggerUpdateStatuses lists the status values accepted by composio_update_trigger.
var validTriggerUpdateStatuses = []string{
	"enable",
	"disable",
}

// validTriggerDeliveryTypes lists the delivery mechanisms accepted by composio_upsert_trigger.
var validTriggerDeliveryTypes = []string{
	"webhook",
	"poll",
}

// optionalTools returns the non-default read and write tools for toolkits,
// tools, triggers, auth_configs, and connections.
func optionalTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		// Toolkits optional read tools
		toolListToolkitCategories(reg),
		toolGetToolkitChangelog(reg),
		toolListToolkitScopes(reg),
		toolGetScopeGrantContext(reg),
		toolCheckScopeCoverage(reg),
		toolRecommendScopes(reg),
		toolListToolkitsMulti(reg),
		// Tools optional read tools
		toolListToolSlugs(reg),
		// Triggers optional read tools
		toolGetTriggerType(reg),
		toolListTriggerTypeSlugs(reg),
		// Auth configs optional secret-free read tools
		toolListAuthConfigs(reg),
		toolGetAuthConfig(reg),
		// Connections optional write tools
		toolCreateConnectLink(reg),
		toolUpdateConnectedAccount(reg),
		// Triggers optional write tools
		toolUpsertTrigger(reg, cfg),
		toolUpdateTrigger(reg, cfg),
	}
}

// toolListToolkitCategories returns the composio_list_toolkit_categories tool.
func toolListToolkitCategories(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_toolkit_categories",
		Group:       "toolkits",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Toolkit Categories"),
		Description: "List toolkit categories available in Composio.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			page, _, err := acc.Client.client.Toolkits.Categories(ctx)
			if err != nil {
				return nil, mapReadError(err)
			}
			items := make([]map[string]any, 0, len(page.Items))
			for _, cat := range page.Items {
				items = append(items, map[string]any{
					"id":   cat.ID,
					"name": untrustedIfNonEmpty("category_name", cat.Name),
				})
			}
			return map[string]any{
				"account":  acc.Alias,
				"items":    items,
				"count":    len(items),
				"complete": page.NextCursor == "",
			}, nil
		},
	}
}

// toolGetToolkitChangelog returns the composio_get_toolkit_changelog tool.
func toolGetToolkitChangelog(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_toolkit_changelog",
		Group:       "toolkits",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Toolkit Changelog"),
		Description: "Get recent version changelogs across Composio toolkits.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.Toolkits.Changelog(ctx, &composio.ToolkitChangelogOptions{
				UserID: acc.Client.userID,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			items := make([]map[string]any, 0, len(res.Items))
			for _, item := range res.Items {
				items = append(items, map[string]any{
					"slug":         item.Slug,
					"display_name": untrustedIfNonEmpty("toolkit_name", item.DisplayName),
					"versions":     len(item.Versions),
				})
			}
			return map[string]any{
				"account": acc.Alias,
				"items":   items,
				"count":   len(items),
			}, nil
		},
	}
}

// toolListToolkitScopes returns the composio_list_toolkit_scopes tool.
func toolListToolkitScopes(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_toolkit_scopes",
		Group:       "toolkits",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Toolkit Scopes"),
		Description: "List the OAuth scopes documented for a Composio toolkit.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slug": map[string]any{
					"type":        "string",
					"description": "Toolkit slug (for example, \"gmail\").",
				},
				"auth_scheme": map[string]any{
					"type":        "string",
					"description": "Optional auth scheme filter (for example, \"OAUTH2\").",
				},
				"toolkit_version": map[string]any{
					"type":        "string",
					"description": "Optional toolkit version to inspect.",
				},
			},
			"required":             []string{"toolkit_slug"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			slug, err := call.RequiredString("toolkit_slug")
			if err != nil {
				return nil, err
			}
			authScheme, err := call.String("auth_scheme")
			if err != nil {
				return nil, err
			}
			version, err := call.String("toolkit_version")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.Toolkits.ListScopes(ctx, slug, &composio.ToolkitScopesOptions{
				AuthScheme:     authScheme,
				ToolkitVersion: version,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			return map[string]any{
				"account":         acc.Alias,
				"toolkit_slug":    slug,
				"auth_scheme":     res.AuthScheme,
				"toolkit_version": res.ToolkitVersion,
				"scopes":          res.Scopes,
				"count":           len(res.Scopes),
			}, nil
		},
	}
}

// toolGetScopeGrantContext returns the composio_get_scope_grant_context tool.
func toolGetScopeGrantContext(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_scope_grant_context",
		Group:       "toolkits",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Scope Grant Context"),
		Description: "Get the scope grant context options supported by a Composio toolkit.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slug": map[string]any{
					"type":        "string",
					"description": "Toolkit slug (for example, \"gmail\").",
				},
				"auth_scheme": map[string]any{
					"type":        "string",
					"description": "Optional auth scheme filter.",
				},
				"toolkit_version": map[string]any{
					"type":        "string",
					"description": "Optional toolkit version to inspect.",
				},
			},
			"required":             []string{"toolkit_slug"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			slug, err := call.RequiredString("toolkit_slug")
			if err != nil {
				return nil, err
			}
			authScheme, err := call.String("auth_scheme")
			if err != nil {
				return nil, err
			}
			version, err := call.String("toolkit_version")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.Toolkits.ScopeGrantContext(ctx, slug, &composio.ScopeGrantContextOptions{
				AuthScheme:     authScheme,
				ToolkitVersion: version,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			return map[string]any{
				"account":                  acc.Alias,
				"toolkit_slug":             slug,
				"auth_scheme":              res.AuthScheme,
				"toolkit_version":          res.ToolkitVersion,
				"default_grant_context":    scrubRawJSON(res.DefaultGrantContext),
				"grant_context_dimensions": res.GrantContextDimensions,
			}, nil
		},
	}
}

// toolCheckScopeCoverage returns the composio_check_scope_coverage tool.
func toolCheckScopeCoverage(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "check_scope_coverage",
		Group:       "toolkits",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Check Scope Coverage"),
		Description: "Evaluate which tools of a Composio toolkit are covered by a given list of OAuth scopes.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slug": map[string]any{
					"type":        "string",
					"description": "Toolkit slug (for example, \"gmail\").",
				},
				"scopes": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "List of OAuth scope names to evaluate.",
				},
				"auth_scheme": map[string]any{
					"type":        "string",
					"description": "Optional auth scheme.",
				},
				"toolkit_version": map[string]any{
					"type":        "string",
					"description": "Optional toolkit version.",
				},
			},
			"required":             []string{"toolkit_slug", "scopes"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			slug, err := call.RequiredString("toolkit_slug")
			if err != nil {
				return nil, err
			}
			scopes, err := call.StringSlice("scopes")
			if err != nil {
				return nil, err
			}
			if len(scopes) == 0 {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"At least one scope must be provided in \"scopes\".",
					"Pass one or more OAuth scope strings.",
				)
			}
			authScheme, err := call.String("auth_scheme")
			if err != nil {
				return nil, err
			}
			version, err := call.String("toolkit_version")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.Toolkits.ScopeCoverage(ctx, slug, composio.ScopeCoverageRequest{
				Scopes:         scopes,
				AuthScheme:     authScheme,
				ToolkitVersion: version,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			return map[string]any{
				"account":                 acc.Alias,
				"toolkit_slug":            slug,
				"auth_scheme":             res.AuthScheme,
				"toolkit_version":         res.ToolkitVersion,
				"covered_tools":           res.CoveredTools,
				"partially_covered_tools": res.PartiallyCoveredTools,
			}, nil
		},
	}
}

// toolRecommendScopes returns the composio_recommend_scopes tool.
func toolRecommendScopes(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "recommend_scopes",
		Group:       "toolkits",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Recommend Toolkit Scopes"),
		Description: "Compute the recommended minimal OAuth scopes for a set of tools in a Composio toolkit.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slug": map[string]any{
					"type":        "string",
					"description": "Toolkit slug (for example, \"gmail\").",
				},
				"tools": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "Optional list of tool slugs to compute scopes for (empty evaluates all tools in the toolkit).",
				},
				"auth_scheme": map[string]any{
					"type":        "string",
					"description": "Optional auth scheme.",
				},
				"toolkit_version": map[string]any{
					"type":        "string",
					"description": "Optional toolkit version.",
				},
			},
			"required":             []string{"toolkit_slug"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			slug, err := call.RequiredString("toolkit_slug")
			if err != nil {
				return nil, err
			}
			tools, err := call.StringSlice("tools")
			if err != nil {
				return nil, err
			}
			if tools == nil {
				tools = []string{}
			}
			authScheme, err := call.String("auth_scheme")
			if err != nil {
				return nil, err
			}
			version, err := call.String("toolkit_version")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.Toolkits.RecommendScopes(ctx, slug, composio.RecommendScopesRequest{
				Tools:          tools,
				AuthScheme:     authScheme,
				ToolkitVersion: version,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			return map[string]any{
				"account":         acc.Alias,
				"toolkit_slug":    slug,
				"auth_scheme":     res.AuthScheme,
				"toolkit_version": res.ToolkitVersion,
				"scopes":          res.Scopes,
			}, nil
		},
	}
}

// toolListToolkitsMulti returns the composio_list_toolkits_multi tool.
func toolListToolkitsMulti(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_toolkits_multi",
		Group:       "toolkits",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Multiple Toolkits"),
		Description: "Fetch metadata for a specific list of Composio toolkit slugs in a single call.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkits": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": "List of toolkit slugs to fetch (for example, [\"gmail\", \"slack\"]).",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of toolkits to return (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
				"cursor": map[string]any{
					"type":        "string",
					"description": "Pagination cursor returned by a previous call.",
				},
			},
			"required":             []string{"toolkits"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			toolkits, err := call.StringSlice("toolkits")
			if err != nil {
				return nil, err
			}
			if len(toolkits) == 0 {
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					"At least one toolkit slug must be provided in \"toolkits\".",
					"Pass one or more toolkit slugs such as [\"gmail\", \"slack\"].",
				)
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			cursor, err := call.String("cursor")
			if err != nil {
				return nil, err
			}
			page, _, err := acc.Client.client.Toolkits.ListMulti(ctx, composio.ToolkitMultiRequest{
				Toolkits: toolkits,
				Limit:    float64Ptr(float64(limit)),
				Cursor:   cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}
			items := make([]map[string]any, 0, len(page.Items))
			for _, tk := range page.Items {
				items = append(items, map[string]any{
					"slug":                          tk.Slug,
					"name":                          untrustedIfNonEmpty("toolkit_name", tk.Name),
					"auth_schemes":                  tk.AuthSchemes,
					"composio_managed_auth_schemes": tk.ComposioManagedAuthSchemes,
					"no_auth":                       tk.NoAuth,
				})
			}
			return map[string]any{
				"account":     acc.Alias,
				"items":       items,
				"count":       len(items),
				"next_cursor": page.NextCursor,
				"complete":    page.NextCursor == "",
			}, nil
		},
	}
}

// toolListToolSlugs returns the composio_list_tool_slugs tool.
func toolListToolSlugs(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_tool_slugs",
		Group:       "tools",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Tool Slugs"),
		Description: "List tool slugs from the Composio catalog (bounded by limit, reporting complete=true only when all slugs fit).",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"prefix": map[string]any{
					"type":        "string",
					"description": "Optional case-insensitive prefix filter (for example, \"GMAIL_\").",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of slugs returned (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			prefix, err := call.String("prefix")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			all, _, err := acc.Client.client.Tools.Enum(ctx)
			if err != nil {
				return nil, mapReadError(err)
			}
			normPrefix := strings.ToUpper(strings.TrimSpace(prefix))
			matched := make([]string, 0, min(limit, len(all)))
			totalMatched := 0
			for _, slug := range all {
				if normPrefix != "" && !strings.HasPrefix(strings.ToUpper(slug), normPrefix) {
					continue
				}
				totalMatched++
				if len(matched) < limit {
					matched = append(matched, slug)
				}
			}
			complete := len(matched) == totalMatched
			out := map[string]any{
				"account":       acc.Alias,
				"slugs":         matched,
				"count":         len(matched),
				"total_matched": totalMatched,
				"complete":      complete,
			}
			if !complete {
				out["notice"] = fmt.Sprintf("Showing %d of %d matching slugs; pass a more specific prefix.", len(matched), totalMatched)
			}
			return out, nil
		},
	}
}

// toolGetTriggerType returns the composio_get_trigger_type tool.
func toolGetTriggerType(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_trigger_type",
		Group:       "triggers",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Trigger Type"),
		Description: "Inspect configuration schema, payload schema, and setup instructions for one Composio trigger type.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"slug": map[string]any{
					"type":        "string",
					"description": "Trigger type slug (for example, \"GMAIL_NEW_GMAIL_MESSAGE\").",
				},
				"toolkit_versions": map[string]any{
					"type":        "string",
					"description": "Optional toolkit version specification.",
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
			versions, err := call.String("toolkit_versions")
			if err != nil {
				return nil, err
			}
			var opts *composio.TriggerTypeOptions
			if versions != "" {
				opts = &composio.TriggerTypeOptions{ToolkitVersions: versions}
			}
			tt, _, err := acc.Client.client.Triggers.GetType(ctx, slug, opts)
			if err != nil {
				return nil, mapReadError(err)
			}
			tkSlug := ""
			if tt.Toolkit != nil {
				tkSlug = tt.Toolkit.Slug
			}
			out := map[string]any{
				"account":                         acc.Alias,
				"slug":                            tt.Slug,
				"name":                            untrustedIfNonEmpty("trigger_name", tt.Name),
				"description":                     untrustedIfNonEmpty("trigger_description", tt.Description),
				"toolkit_slug":                    tkSlug,
				"types":                           tt.Types,
				"version":                         tt.Version,
				"requires_webhook_endpoint_setup": tt.RequiresWebhookEndpointSetup,
				"config_schema":                   scrubRawJSON(tt.Config),
				"payload_schema":                  scrubRawJSON(tt.Payload),
			}
			if instr := untrustedIfNonEmpty("trigger_instructions", tt.Instructions); instr != nil {
				out["instructions"] = instr
			}
			return out, nil
		},
	}
}

// toolListTriggerTypeSlugs returns the composio_list_trigger_type_slugs tool.
func toolListTriggerTypeSlugs(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_trigger_type_slugs",
		Group:       "triggers",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Trigger Type Slugs"),
		Description: "List trigger type slugs from the Composio catalog (bounded by limit, reporting complete=true only when all slugs fit).",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"prefix": map[string]any{
					"type":        "string",
					"description": "Optional case-insensitive prefix filter (for example, \"GMAIL_\").",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of trigger slugs returned (1-%d, default %d).", maxListLimit, defaultListLimit),
				},
			},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			prefix, err := call.String("prefix")
			if err != nil {
				return nil, err
			}
			limit, err := resolveBoundedLimit(call, defaultListLimit, maxListLimit)
			if err != nil {
				return nil, err
			}
			all, _, err := acc.Client.client.Triggers.EnumTypes(ctx)
			if err != nil {
				return nil, mapReadError(err)
			}
			normPrefix := strings.ToUpper(strings.TrimSpace(prefix))
			matched := make([]string, 0, min(limit, len(all)))
			totalMatched := 0
			for _, slug := range all {
				if normPrefix != "" && !strings.HasPrefix(strings.ToUpper(slug), normPrefix) {
					continue
				}
				totalMatched++
				if len(matched) < limit {
					matched = append(matched, slug)
				}
			}
			complete := len(matched) == totalMatched
			out := map[string]any{
				"account":       acc.Alias,
				"slugs":         matched,
				"count":         len(matched),
				"total_matched": totalMatched,
				"complete":      complete,
			}
			if !complete {
				out["notice"] = fmt.Sprintf("Showing %d of %d matching trigger slugs; pass a more specific prefix.", len(matched), totalMatched)
			}
			return out, nil
		},
	}
}

// formatAuthConfigSafe returns a strictly secret-free representation of an
// auth config summary (Credentials, SharedCredentials, SharedConnectionFields,
// and ProxyConfig are deliberately omitted).
func formatAuthConfigSafe(id, name, toolkitSlug, authScheme, status, kind string, managed, routerEnabled bool, connections float64, restricted []string, createdAt, updatedAt string) map[string]any {
	return map[string]any{
		"id":                         id,
		"name":                       untrustedIfNonEmpty("auth_config_name", name),
		"toolkit_slug":               toolkitSlug,
		"auth_scheme":                authScheme,
		"status":                     status,
		"type":                       kind,
		"is_composio_managed":        managed,
		"is_enabled_for_tool_router": routerEnabled,
		"connections_count":          int(connections),
		"restrict_to_tools":          restricted,
		"created_at":                 createdAt,
		"last_updated_at":            updatedAt,
	}
}

// toolListAuthConfigs returns the composio_list_auth_configs tool.
func toolListAuthConfigs(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_auth_configs",
		Group:       "auth_configs",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("List Auth Configs"),
		Description: "List authentication configurations in the Composio project without ever returning credentials, client secrets, or proxy secrets.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"toolkit_slug": map[string]any{
					"type":        "string",
					"description": "Optional toolkit slug filter (for example, \"gmail\").",
				},
				"search": map[string]any{
					"type":        "string",
					"description": "Optional search text matching auth config name.",
				},
				"show_disabled": map[string]any{
					"type":        "boolean",
					"description": "When true, includes disabled auth configs.",
				},
				"limit": map[string]any{
					"type":        "integer",
					"minimum":     1,
					"maximum":     maxListLimit,
					"description": fmt.Sprintf("Maximum number of auth configs per page (1-%d, default %d).", maxListLimit, defaultListLimit),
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

			page, _, err := acc.Client.client.AuthConfigs.List(ctx, &composio.AuthConfigListOptions{
				ToolkitSlug:  toolkitSlug,
				Search:       search,
				ShowDisabled: showDisabled,
				Limit:        float64(limit),
				Cursor:       cursor,
			})
			if err != nil {
				return nil, mapReadError(err)
			}

			items := make([]map[string]any, 0, len(page.Items))
			for _, cfg := range page.Items {
				tkSlug := ""
				if cfg.Toolkit != nil {
					tkSlug = cfg.Toolkit.Slug
				}
				items = append(items, formatAuthConfigSafe(
					cfg.ID, cfg.Name, tkSlug, cfg.AuthScheme, cfg.Status, cfg.Type,
					cfg.IsComposioManaged, cfg.IsEnabledForToolRouter, cfg.NoOfConnections,
					cfg.RestrictToFollowingTools, cfg.CreatedAt, cfg.LastUpdatedAt,
				))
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
				res["notice"] = "More auth configs exist; pass next_cursor to fetch the next page."
			}
			return res, nil
		},
	}
}

// toolGetAuthConfig returns the composio_get_auth_config tool.
func toolGetAuthConfig(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_auth_config",
		Group:       "auth_configs",
		Permission:  sdkmcp.PermissionRead,
		Annotations: sdkmcp.ReadOnlyAnnotations("Get Auth Config"),
		Description: "Inspect metadata for one authentication configuration without ever returning credentials, client secrets, or shared secrets.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"auth_config_id": map[string]any{
					"type":        "string",
					"description": "Authentication configuration identifier (nanoid).",
				},
			},
			"required":             []string{"auth_config_id"},
			"additionalProperties": false,
		}),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			id, err := call.RequiredString("auth_config_id")
			if err != nil {
				return nil, err
			}
			cfg, _, err := acc.Client.client.AuthConfigs.Get(ctx, id)
			if err != nil {
				return nil, mapReadError(err)
			}
			tkSlug := ""
			if cfg.Toolkit != nil {
				tkSlug = cfg.Toolkit.Slug
			}
			out := formatAuthConfigSafe(
				cfg.ID, cfg.Name, tkSlug, cfg.AuthScheme, cfg.Status, cfg.Type,
				cfg.IsComposioManaged, cfg.IsEnabledForToolRouter, cfg.NoOfConnections,
				cfg.RestrictToFollowingTools, cfg.CreatedAt, cfg.LastUpdatedAt,
			)
			out["account"] = acc.Alias
			return out, nil
		},
	}
}

// toolCreateConnectLink returns the composio_create_connect_link write tool.
func toolCreateConnectLink(reg *AccountRegistry) sdkmcp.Tool {
	parseArgs := func(call sdkmcp.ToolCall) (authConfigID, alias, callbackURL string, err error) {
		authConfigID, err = call.RequiredString("auth_config_id")
		if err != nil {
			return "", "", "", err
		}
		alias, err = call.String("alias")
		if err != nil {
			return "", "", "", err
		}
		callbackURL, err = call.String("callback_url")
		if err != nil {
			return "", "", "", err
		}
		if callbackURL != "" {
			if _, urlErr := sdkmcp.ValidatePublicHTTPSURL("callback_url", callbackURL); urlErr != nil {
				return "", "", "", urlErr
			}
		}
		return authConfigID, alias, callbackURL, nil
	}

	return sdkmcp.Tool{
		Name:                "create_connect_link",
		Group:               "connections",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create Connect Link", false),
		Description:         "Generate a hosted Composio connection link for the authenticated caller's registered UserID. Requires confirmation and returns the link only to the requester (never returns link_token).",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"auth_config_id": map[string]any{
					"type":        "string",
					"description": "Authentication configuration identifier (nanoid) for the service to connect.",
				},
				"alias": map[string]any{
					"type":        "string",
					"description": "Optional human-readable alias for the new connected account.",
				},
				"callback_url": map[string]any{
					"type":        "string",
					"description": "Optional public HTTPS URL to redirect to after completing authorization.",
				},
			},
			"required":             []string{"auth_config_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			authConfigID, alias, callbackURL, err := parseArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cfg, _, err := acc.Client.client.AuthConfigs.Get(ctx, authConfigID)
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			if cfg.ID != authConfigID {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"not_found",
					fmt.Sprintf("Auth config %q was not found.", authConfigID),
					"Verify auth_config_id with composio_list_auth_configs.",
				)
			}
			tkSlug := "unknown"
			if cfg.Toolkit != nil && cfg.Toolkit.Slug != "" {
				tkSlug = cfg.Toolkit.Slug
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Create Composio connect link for account %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Auth config: %s (%s)\n", authConfigID, sdkmcp.QuotePreviewLabel(cfg.Name))
			fmt.Fprintf(&b, "- Service (toolkit): %s\n", sdkmcp.QuotePreviewLabel(tkSlug))
			if alias != "" {
				fmt.Fprintf(&b, "- New connection alias: %s\n", sdkmcp.QuotePreviewLabel(alias))
			}
			if callbackURL != "" {
				fmt.Fprintf(&b, "- Callback URL: %s\n", callbackURL)
			}
			fmt.Fprintf(&b, "- Recipient: link will be returned only to the requesting user (%s).\n", sdkmcp.QuotePreviewLabel(call.Identity.Subject))
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":        acc.Alias,
					"auth_config_id": authConfigID,
					"toolkit_slug":   tkSlug,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			authConfigID, alias, callbackURL, err := parseArgs(call)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.ConnectedAccounts.Link(ctx, composio.ConnectLinkRequest{
				AuthConfigID: authConfigID,
				UserID:       acc.Client.userID,
				Alias:        alias,
				CallbackURL:  callbackURL,
			})
			if err != nil {
				return nil, mapWriteError(err, "composio_list_connected_accounts")
			}
			// Never return res.LinkToken; return redirect_url exclusively to the caller.
			return map[string]any{
				"account":              acc.Alias,
				"connected_account_id": res.ConnectedAccountID,
				"redirect_url":         res.RedirectURL,
				"expires_at":           res.ExpiresAt,
				"for_subject":          call.Identity.Subject,
				"notice":               "Share this connection link only with the requesting user; do not log or forward it to third parties.",
			}, nil
		},
	}
}

// toolUpdateConnectedAccount returns the composio_update_connected_account write tool.
func toolUpdateConnectedAccount(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_connected_account",
		Group:               "connections",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Connected Account", true),
		Description:         "Update the human-readable alias of a connected account owned by the caller's registered UserID. Requires confirmation and never modifies credentials.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"connected_account_id": map[string]any{
					"type":        "string",
					"description": "Connected account identifier (nanoid) to update.",
				},
				"alias": map[string]any{
					"type":        "string",
					"description": "New human-readable alias for the connected account.",
				},
			},
			"required":             []string{"connected_account_id", "alias"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id, err := call.RequiredString("connected_account_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			alias, err := call.RequiredString("alias")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			current, err := verifyConnectedAccountDetail(ctx, acc.Client, id)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			changed, unchanged := sdkmcp.FormatPreviewChanges([]sdkmcp.PreviewChange{
				{Field: "Alias", Before: current.Alias, After: alias},
			})

			var b strings.Builder
			fmt.Fprintf(&b, "Update connected account in %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Connected account ID: %s\n", current.ID)
			fmt.Fprintf(&b, "- Service (toolkit): %s\n", sdkmcp.QuotePreviewLabel(toolkitSlugOf(current.Toolkit)))
			fmt.Fprintf(&b, "- Current status: %s\n", sdkmcp.QuotePreviewLabel(current.Status))
			if len(changed) > 0 {
				fmt.Fprintf(&b, "- Changes: %s\n", strings.Join(changed, "; "))
			}
			if len(unchanged) > 0 {
				fmt.Fprintf(&b, "- Unchanged: %s\n", strings.Join(unchanged, "; "))
			}
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":              acc.Alias,
					"connected_account_id": current.ID,
					"toolkit_slug":         toolkitSlugOf(current.Toolkit),
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			id, err := call.RequiredString("connected_account_id")
			if err != nil {
				return nil, err
			}
			alias, err := call.RequiredString("alias")
			if err != nil {
				return nil, err
			}
			if _, err = verifyConnectedAccountOwnership(ctx, acc.Client, id); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.ConnectedAccounts.Update(ctx, id, composio.ConnectedAccountUpdateRequest{
				Alias: alias,
			})
			if err != nil {
				return nil, mapWriteError(err, "composio_get_connected_account")
			}
			return map[string]any{
				"account":              acc.Alias,
				"connected_account_id": res.ID,
				"status":               res.Status,
				"success":              res.Success,
			}, nil
		},
	}
}

// toolUpsertTrigger returns the composio_upsert_trigger write tool.
func toolUpsertTrigger(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	parseArgs := func(call sdkmcp.ToolCall) (slug, connID, deliveryType, egressURL string, pollingInterval *int64, triggerCfgRaw json.RawMessage, triggerCfg map[string]any, err error) {
		slug, err = call.RequiredString("trigger_slug")
		if err != nil {
			return
		}
		connID, err = call.RequiredString("connected_account_id")
		if err != nil {
			return
		}
		deliveryType, err = call.String("type")
		if err != nil {
			return
		}
		if deliveryType != "" && !containsString(validTriggerDeliveryTypes, deliveryType) {
			err = sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Invalid trigger type %q.", deliveryType),
				"Use \"webhook\" or \"poll\".",
			)
			return
		}
		egressURL, err = call.String("egress_url")
		if err != nil {
			return
		}
		if egressURL != "" {
			if urlErr := validateAllowedEgressURL(egressURL, cfg.allowedEgressHosts); urlErr != nil {
				err = urlErr
				return
			}
		}
		pollPtr, pErr := call.IntPtr("polling_interval")
		if pErr != nil {
			err = pErr
			return
		}
		if pollPtr != nil {
			if *pollPtr < 1 {
				err = sdkmcp.NewToolError("invalid_argument", "polling_interval must be >= 1 minute.", "Pass a positive integer in minutes.")
				return
			}
			v := int64(*pollPtr)
			pollingInterval = &v
		}
		triggerCfgRaw, triggerCfg, err = extractRawJSONObject(call.RawArguments, call.Arguments, "trigger_config")
		return
	}

	props := map[string]any{
		"account": accountProperty,
		"trigger_slug": map[string]any{
			"type":        "string",
			"description": "Trigger type slug (for example, \"GMAIL_NEW_GMAIL_MESSAGE\").",
		},
		"connected_account_id": map[string]any{
			"type":        "string",
			"description": "Connected account identifier owned by this user.",
		},
		"type": map[string]any{
			"type":        "string",
			"enum":        validTriggerDeliveryTypes,
			"description": "Optional delivery mechanism (\"webhook\" or \"poll\").",
		},
		"polling_interval": map[string]any{
			"type":        "integer",
			"minimum":     1,
			"description": "Optional polling interval in minutes for poll-based triggers.",
		},
		"trigger_config": map[string]any{
			"type":        "object",
			"description": "Optional configuration object matching the trigger type schema.",
		},
	}
	if len(cfg.allowedEgressHosts) > 0 {
		props["egress_url"] = map[string]any{
			"type":        "string",
			"description": fmt.Sprintf("Optional HTTPS delivery URL restricted to allowed egress hosts (%s).", strings.Join(sortedKeys(cfg.allowedEgressHosts), ", ")),
		}
	}

	return sdkmcp.Tool{
		Name:                "upsert_trigger",
		Group:               "triggers",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Create or Update Trigger", false),
		Description:         "Create or update a trigger instance for a connected account owned by the caller's registered UserID. Requires confirmation.",
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           props,
			"required":             []string{"trigger_slug", "connected_account_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			slug, connID, deliveryType, egressURL, pollingInterval, _, triggerCfg, err := parseArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			conn, err := verifyConnectedAccountOwnership(ctx, acc.Client, connID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			tt, _, err := acc.Client.client.Triggers.GetType(ctx, slug, nil)
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Create or update trigger in %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Trigger: %s (%s)\n", slug, sdkmcp.QuotePreviewLabel(tt.Name))
			fmt.Fprintf(&b, "- Service (toolkit): %s\n", sdkmcp.QuotePreviewLabel(toolkitSlugOf(conn.Toolkit)))
			fmt.Fprintf(&b, "- Connected account: %s (alias=%s, status=%s)\n", conn.ID, sdkmcp.QuotePreviewLabel(conn.Alias), sdkmcp.QuotePreviewLabel(conn.Status))
			if deliveryType != "" {
				fmt.Fprintf(&b, "- Delivery type: %s\n", deliveryType)
			}
			if pollingInterval != nil {
				fmt.Fprintf(&b, "- Polling interval: %d min\n", *pollingInterval)
			}
			if egressURL != "" {
				fmt.Fprintf(&b, "- Egress URL: %s\n", egressURL)
			}
			if len(triggerCfg) > 0 {
				fmt.Fprintf(&b, "- Trigger config:\n%s\n", formatSafeArguments(triggerCfg))
			}
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":              acc.Alias,
					"trigger_slug":         slug,
					"connected_account_id": conn.ID,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			slug, connID, deliveryType, egressURL, pollingInterval, triggerCfgRaw, _, err := parseArgs(call)
			if err != nil {
				return nil, err
			}
			if _, err = verifyConnectedAccountOwnership(ctx, acc.Client, connID); err != nil {
				return nil, err
			}
			req := composio.TriggerUpsertRequest{
				ConnectedAccountID: connID,
				UserID:             acc.Client.userID,
				Type:               deliveryType,
				PollingInterval:    pollingInterval,
				EgressURL:          egressURL,
				TriggerConfigAlt:   triggerCfgRaw,
			}
			res, _, err := acc.Client.client.Triggers.UpsertInstance(ctx, slug, req)
			if err != nil {
				return nil, mapWriteError(err, "composio_list_active_triggers")
			}
			out := map[string]any{
				"account":          acc.Alias,
				"trigger_id":       res.TriggerID,
				"type":             res.Type,
				"polling_interval": res.PollingInterval,
			}
			if fr := untrustedIfNonEmpty("fallback_reason", res.FallbackReason); fr != nil {
				out["fallback_reason"] = fr
			}
			return out, nil
		},
	}
}

// toolUpdateTrigger returns the composio_update_trigger write tool.
func toolUpdateTrigger(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	parseArgs := func(call sdkmcp.ToolCall) (triggerID, status, egressURL string, err error) {
		triggerID, err = call.RequiredString("trigger_id")
		if err != nil {
			return "", "", "", err
		}
		status, err = call.String("status")
		if err != nil {
			return "", "", "", err
		}
		if status != "" && !containsString(validTriggerUpdateStatuses, status) {
			return "", "", "", sdkmcp.NewToolError(
				"invalid_argument",
				fmt.Sprintf("Invalid trigger status %q.", status),
				"Use \"enable\" or \"disable\".",
			)
		}
		egressURL, err = call.String("egress_url")
		if err != nil {
			return "", "", "", err
		}
		if egressURL != "" {
			if urlErr := validateAllowedEgressURL(egressURL, cfg.allowedEgressHosts); urlErr != nil {
				return "", "", "", urlErr
			}
		}
		if status == "" && egressURL == "" {
			return "", "", "", sdkmcp.NewToolError(
				"invalid_argument",
				"Specify \"status\" (\"enable\" or \"disable\") to update the trigger.",
				"Pass status (\"enable\"/\"disable\").",
			)
		}
		return triggerID, status, egressURL, nil
	}

	props := map[string]any{
		"account": accountProperty,
		"trigger_id": map[string]any{
			"type":        "string",
			"description": "Trigger instance identifier (nanoid) to update.",
		},
		"status": map[string]any{
			"type":        "string",
			"enum":        validTriggerUpdateStatuses,
			"description": "Target status (\"enable\" or \"disable\").",
		},
	}
	required := []string{"trigger_id", "status"}
	if len(cfg.allowedEgressHosts) > 0 {
		props["egress_url"] = map[string]any{
			"type":        "string",
			"description": fmt.Sprintf("Optional HTTPS delivery URL restricted to allowed egress hosts (%s).", strings.Join(sortedKeys(cfg.allowedEgressHosts), ", ")),
		}
		required = []string{"trigger_id"}
	}

	return sdkmcp.Tool{
		Name:                "update_trigger",
		Group:               "triggers",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Update Trigger", true),
		Description:         "Enable or disable an existing trigger instance owned by the caller's registered UserID (and optionally override egress_url only when WithEgressHosts is configured). Requires confirmation.",
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"properties":           props,
			"required":             required,
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			triggerID, status, egressURL, err := parseArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			trig, err := verifyTriggerOwnership(ctx, acc.Client, triggerID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			currentStatus := "enabled"
			if triggerDisabledAt(trig) != "" {
				currentStatus = "disabled"
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Update trigger in %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Trigger ID: %s\n", trig.ID)
			fmt.Fprintf(&b, "- Trigger name: %s\n", sdkmcp.QuotePreviewLabel(triggerDisplayName(trig)))
			fmt.Fprintf(&b, "- Connected account: %s\n", triggerConnectedAccountID(trig))
			fmt.Fprintf(&b, "- Current status: %s\n", currentStatus)
			if status != "" {
				fmt.Fprintf(&b, "- New status: %s\n", status)
			}
			if egressURL != "" {
				fmt.Fprintf(&b, "- New egress URL: %s\n", egressURL)
			}
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":    acc.Alias,
					"trigger_id": trig.ID,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			triggerID, status, egressURL, err := parseArgs(call)
			if err != nil {
				return nil, err
			}
			if _, err = verifyTriggerOwnership(ctx, acc.Client, triggerID); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.Triggers.UpdateInstance(ctx, triggerID, composio.TriggerUpdateRequest{
				Status:    status,
				EgressURL: egressURL,
				UserID:    acc.Client.userID,
			})
			if err != nil {
				return nil, mapWriteError(err, "composio_list_active_triggers")
			}
			return map[string]any{
				"account":    acc.Alias,
				"trigger_id": triggerID,
				"status":     res.Status,
			}, nil
		},
	}
}
