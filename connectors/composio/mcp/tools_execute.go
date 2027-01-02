package composiomcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// executeTools returns the isolated "tool_execute" group containing
// composio_execute_tool. It is only registered when WithAllowedTools(...) is
// passed and is never enabled by WithAllGroups().
func executeTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolExecuteTool(reg, cfg),
	}
}

// toolExecuteTool returns the composio_execute_tool write tool.
func toolExecuteTool(reg *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	checkAllowed := func(rawSlug string) (string, error) {
		slug := normalizeToolSlug(rawSlug)
		if len(cfg.allowedTools) == 0 {
			return "", sdkmcp.NewToolError(
				"tool_not_allowed",
				"No tools are enabled in WithAllowedTools; composio_execute_tool refuses all executions when the allowlist is empty.",
				"Configure WithAllowedTools(...) with explicit tool slugs when building the server.",
			)
		}
		if _, ok := cfg.allowedTools[slug]; !ok {
			return "", sdkmcp.NewToolError(
				"tool_not_allowed",
				fmt.Sprintf("Tool %q is not in the server's WithAllowedTools allowlist.", slug),
				fmt.Sprintf("Allowed tools: %s.", strings.Join(sortedKeys(cfg.allowedTools), ", ")),
			)
		}
		return slug, nil
	}

	parseArgs := func(call sdkmcp.ToolCall) (slug, connID, version string, argsRaw json.RawMessage, argsMap map[string]any, err error) {
		rawSlug, err := call.RequiredString("tool_slug")
		if err != nil {
			return "", "", "", nil, nil, err
		}
		slug, err = checkAllowed(rawSlug)
		if err != nil {
			return "", "", "", nil, nil, err
		}
		connID, err = call.RequiredString("connected_account_id")
		if err != nil {
			return "", "", "", nil, nil, err
		}
		version, err = call.String("version")
		if err != nil {
			return "", "", "", nil, nil, err
		}
		argsRaw, argsMap, err = extractRawJSONObject(call.RawArguments, call.Arguments, "arguments")
		if err != nil {
			return "", "", "", nil, nil, err
		}
		return slug, connID, version, argsRaw, argsMap, nil
	}

	// validateTarget verifies that connID belongs to the user, is ACTIVE and
	// enabled, that toolMeta reports its service (toolkit), and that both
	// belong to the same service.
	validateTarget := func(ctx context.Context, bc boundClient, slug, connID, version string) (composio.ConnectedAccountSummary, composio.ToolSummary, string, error) {
		conn, err := verifyConnectedAccountOwnership(ctx, bc, connID)
		if err != nil {
			return composio.ConnectedAccountSummary{}, composio.ToolSummary{}, "", err
		}
		if conn.IsDisabled || !strings.EqualFold(strings.TrimSpace(conn.Status), "ACTIVE") {
			return composio.ConnectedAccountSummary{}, composio.ToolSummary{}, "", sdkmcp.NewToolError(
				"account_not_active",
				fmt.Sprintf("Connected account %q is not active (status=%q, disabled=%t); execution refused.", conn.ID, conn.Status, conn.IsDisabled),
				"Reconnect or enable the account before executing tools on it.",
			)
		}
		var toolOpts *composio.ToolOptions
		if version != "" {
			toolOpts = &composio.ToolOptions{Version: version}
		}
		toolMeta, _, err := bc.client.Tools.Get(ctx, slug, toolOpts)
		if err != nil {
			return composio.ConnectedAccountSummary{}, composio.ToolSummary{}, "", mapReadError(err)
		}
		toolService := ""
		if toolMeta.Toolkit != nil {
			toolService = strings.TrimSpace(toolMeta.Toolkit.Slug)
		}
		if toolService == "" {
			return composio.ConnectedAccountSummary{}, composio.ToolSummary{}, "", sdkmcp.NewToolError(
				"unknown_tool_service",
				fmt.Sprintf("Tool %q did not report its service (toolkit); execution refused.", slug),
				"Inspect the tool with composio_get_tool before retrying.",
			)
		}
		accService := strings.TrimSpace(toolkitSlugOf(conn.Toolkit))
		if accService == "" {
			return composio.ConnectedAccountSummary{}, composio.ToolSummary{}, "", sdkmcp.NewToolError(
				"unknown_account_service",
				fmt.Sprintf("Connected account %q did not report its service (toolkit); execution refused.", conn.ID),
				"Inspect the account with composio_get_connected_account before retrying.",
			)
		}
		if !strings.EqualFold(accService, toolService) {
			return composio.ConnectedAccountSummary{}, composio.ToolSummary{}, "", sdkmcp.NewToolError(
				"service_mismatch",
				fmt.Sprintf("Tool %q belongs to service %q, but connected account %q belongs to service %q.", slug, toolService, conn.ID, accService),
				"Choose a connected account belonging to the same service as the tool.",
			)
		}
		return conn, toolMeta, toolService, nil
	}

	return sdkmcp.Tool{
		Name:                "execute_tool",
		Group:               "tool_execute",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Execute Composio Tool", false),
		Description:         "Execute an allowlisted Composio tool for an active connected account of the same service owned by the caller's registered UserID. Isolated group; refuses any tool outside WithAllowedTools and always requires confirmation displaying service, tool, account, and arguments.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"tool_slug": map[string]any{
					"type":        "string",
					"description": "Allowlisted Composio tool slug to execute (for example, \"GMAIL_FETCH_EMAILS\").",
				},
				"connected_account_id": map[string]any{
					"type":        "string",
					"description": "Active connected account identifier (nanoid) owned by this user for the same service.",
				},
				"version": map[string]any{
					"type":        "string",
					"description": "Optional tool version to pin during execution.",
				},
				"arguments": map[string]any{
					"type":        "object",
					"description": "JSON object of input arguments required by the tool.",
				},
			},
			"required":             []string{"tool_slug", "connected_account_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			slug, connID, version, _, argsMap, err := parseArgs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			conn, toolMeta, serviceName, err := validateTarget(ctx, acc.Client, slug, connID, version)
			if err != nil {
				return sdkmcp.Preview{}, err
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Execute Composio tool in %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Service (toolkit): %s\n", sdkmcp.QuotePreviewLabel(serviceName))
			fmt.Fprintf(&b, "- Tool: %s (%s)\n", slug, sdkmcp.QuotePreviewLabel(toolMeta.Name))
			fmt.Fprintf(&b, "- Connected account: %s", conn.ID)
			if conn.Alias != "" {
				fmt.Fprintf(&b, " (alias=%s)", sdkmcp.QuotePreviewLabel(conn.Alias))
			}
			fmt.Fprintf(&b, " [status=%s]\n", sdkmcp.QuotePreviewLabel(conn.Status))
			if version != "" {
				fmt.Fprintf(&b, "- Version: %s\n", version)
			}
			fmt.Fprintf(&b, "- Arguments:\n%s\n", formatSafeArguments(argsMap))
			b.WriteString("- Effect: runs the external tool against the connected service account.")
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":              acc.Alias,
					"toolkit_slug":         serviceName,
					"tool_slug":            slug,
					"connected_account_id": conn.ID,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			slug, connID, version, argsRaw, _, err := parseArgs(call)
			if err != nil {
				return nil, err
			}
			if _, _, _, err = validateTarget(ctx, acc.Client, slug, connID, version); err != nil {
				return nil, err
			}

			req := composio.ToolExecuteRequest{
				ConnectedAccountID: connID,
				UserID:             acc.Client.userID,
				Version:            version,
				Arguments:          argsRaw,
			}

			res, _, err := acc.Client.client.Tools.Execute(ctx, slug, req)
			if err != nil {
				var execErr *composio.ToolExecutionError
				if errors.As(err, &execErr) {
					return map[string]any{
						"account":                acc.Alias,
						"tool_slug":              slug,
						"connected_account_id":   connID,
						"log_id":                 execErr.LogID,
						"successful":             false,
						"status":                 "failed",
						"error":                  sdkmcp.Untrusted("tool_execution_error", scrubText(execErr.Message)),
						"partial_effect_warning": "The tool execution reported failure; the external action may have partially succeeded. Inspect the log with composio_list_execution_logs before retrying.",
					}, nil
				}
				return nil, mapWriteError(err, "composio_list_execution_logs")
			}

			scrubbed := scrubRawJSON(res.Data)
			encoded, _ := json.Marshal(scrubbed)
			return map[string]any{
				"account":              acc.Alias,
				"tool_slug":            slug,
				"connected_account_id": connID,
				"log_id":               res.LogID,
				"successful":           true,
				"status":               "succeeded",
				"result":               sdkmcp.Untrusted("tool_execution_result", string(encoded)),
			}, nil
		},
	}
}
