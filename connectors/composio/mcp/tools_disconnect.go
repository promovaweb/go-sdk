package composiomcp

import (
	"context"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// disconnectTools returns the tools in the isolated "disconnect" group.
// These tools are only registered when WithDisconnect() is passed and are
// never enabled by WithAllGroups().
func disconnectTools(reg *AccountRegistry, _ *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolRevokeConnectedAccount(reg),
		toolDeleteConnectedAccount(reg),
		toolDeleteTrigger(reg),
	}
}

// toolRevokeConnectedAccount returns the composio_revoke_connected_account tool.
func toolRevokeConnectedAccount(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "revoke_connected_account",
		Group:       "disconnect",
		Permission:  sdkmcp.PermissionDelete,
		Annotations: sdkmcp.DestructiveAnnotations("Revoke Connected Account", true),
		Description: "Revoke tokens and disconnect a connected account owned by the caller's registered UserID. Isolated group; requires confirmation showing service and account names.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"connected_account_id": map[string]any{
					"type":        "string",
					"description": "Connected account identifier (nanoid) to revoke.",
				},
			},
			"required":             []string{"connected_account_id"},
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
			current, err := verifyConnectedAccountDetail(ctx, acc.Client, id)
			if err != nil {
				return sdkmcp.Preview{}, err
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Revoke connected account in %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Service (toolkit): %s\n", sdkmcp.QuotePreviewLabel(toolkitSlugOf(current.Toolkit)))
			fmt.Fprintf(&b, "- Connected account ID: %s\n", current.ID)
			if current.Alias != "" {
				fmt.Fprintf(&b, "- Account alias: %s\n", sdkmcp.QuotePreviewLabel(current.Alias))
			}
			fmt.Fprintf(&b, "- Current status: %s\n", sdkmcp.QuotePreviewLabel(current.Status))
			b.WriteString("- Effect: revokes provider OAuth tokens; the account will require reconnection.")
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
			if _, err = verifyConnectedAccountOwnership(ctx, acc.Client, id); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.ConnectedAccounts.Revoke(ctx, id)
			if err != nil {
				return nil, mapWriteError(err, "composio_get_connected_account")
			}
			status := ""
			if res.ConnectedAccount != nil {
				status = res.ConnectedAccount.Status
			}
			return map[string]any{
				"account":              acc.Alias,
				"connected_account_id": id,
				"status":               status,
				"revoked_token_count":  len(res.RevokedTokens),
			}, nil
		},
	}
}

// toolDeleteConnectedAccount returns the composio_delete_connected_account tool.
func toolDeleteConnectedAccount(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "delete_connected_account",
		Group:       "disconnect",
		Permission:  sdkmcp.PermissionDelete,
		Annotations: sdkmcp.DestructiveAnnotations("Delete Connected Account", false),
		Description: "Permanently delete a connected account owned by the caller's registered UserID. Isolated group; requires confirmation showing service and account names.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"connected_account_id": map[string]any{
					"type":        "string",
					"description": "Connected account identifier (nanoid) to delete permanently.",
				},
				"revoke_on_delete": map[string]any{
					"type":        "boolean",
					"description": "When true, also revokes provider tokens during deletion.",
				},
			},
			"required":             []string{"connected_account_id"},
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
			revokeOnDelete, err := call.BoolPtr("revoke_on_delete")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			current, err := verifyConnectedAccountDetail(ctx, acc.Client, id)
			if err != nil {
				return sdkmcp.Preview{}, err
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Permanently delete connected account in %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Service (toolkit): %s\n", sdkmcp.QuotePreviewLabel(toolkitSlugOf(current.Toolkit)))
			fmt.Fprintf(&b, "- Connected account ID: %s\n", current.ID)
			if current.Alias != "" {
				fmt.Fprintf(&b, "- Account alias: %s\n", sdkmcp.QuotePreviewLabel(current.Alias))
			}
			fmt.Fprintf(&b, "- Current status: %s\n", sdkmcp.QuotePreviewLabel(current.Status))
			if revokeOnDelete != nil {
				fmt.Fprintf(&b, "- Revoke tokens on delete: %t\n", *revokeOnDelete)
			}
			b.WriteString("- Effect: permanently deletes this connected account; this action cannot be undone.")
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
			revokeOnDelete, err := call.BoolPtr("revoke_on_delete")
			if err != nil {
				return nil, err
			}
			if _, err = verifyConnectedAccountOwnership(ctx, acc.Client, id); err != nil {
				return nil, err
			}
			var opts *composio.ConnectedAccountDeleteOptions
			if revokeOnDelete != nil {
				opts = &composio.ConnectedAccountDeleteOptions{RevokeOnDelete: revokeOnDelete}
			}
			res, _, err := acc.Client.client.ConnectedAccounts.Delete(ctx, id, opts)
			if err != nil {
				return nil, mapWriteError(err, "composio_list_connected_accounts")
			}
			out := map[string]any{
				"account":              acc.Alias,
				"connected_account_id": id,
				"success":              res.Success,
			}
			if res.RevokeJobID != "" {
				out["revoke_job_id"] = res.RevokeJobID
			}
			return out, nil
		},
	}
}

// toolDeleteTrigger returns the composio_delete_trigger tool.
func toolDeleteTrigger(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "delete_trigger",
		Group:       "disconnect",
		Permission:  sdkmcp.PermissionDelete,
		Annotations: sdkmcp.DestructiveAnnotations("Delete Trigger", false),
		Description: "Permanently delete an active trigger instance owned by the caller's registered UserID. Isolated group; requires confirmation showing service, trigger, and connected account.",
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": accountProperty,
				"trigger_id": map[string]any{
					"type":        "string",
					"description": "Trigger instance identifier (nanoid) to delete permanently.",
				},
			},
			"required":             []string{"trigger_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			triggerID, err := call.RequiredString("trigger_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			trig, err := verifyTriggerOwnership(ctx, acc.Client, triggerID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			connID := triggerConnectedAccountID(trig)
			if connID == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"unverified_target",
					fmt.Sprintf("Trigger %q did not report its connected account; deletion refused.", trig.ID),
					"Inspect the trigger with composio_list_active_triggers before retrying.",
				)
			}
			conn, cErr := verifyConnectedAccountOwnership(ctx, acc.Client, connID)
			if cErr != nil {
				return sdkmcp.Preview{}, cErr
			}
			serviceName := toolkitSlugOf(conn.Toolkit)
			if serviceName == "" {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"unverified_target",
					fmt.Sprintf("Connected account %q did not report its service (toolkit); deletion refused.", conn.ID),
					"Inspect the account with composio_get_connected_account before retrying.",
				)
			}
			accountLabel := conn.ID
			if conn.Alias != "" {
				accountLabel = fmt.Sprintf("%s (%s)", conn.ID, sdkmcp.QuotePreviewLabel(conn.Alias))
			}

			state := "active"
			if strings.TrimSpace(trig.DisabledAt) != "" || strings.TrimSpace(trig.DisabledAtAlt) != "" {
				state = "disabled"
			}

			var b strings.Builder
			fmt.Fprintf(&b, "Permanently delete trigger in %s:\n", sdkmcp.QuotePreviewLabel(acc.Alias))
			fmt.Fprintf(&b, "- Trigger ID: %s\n", trig.ID)
			fmt.Fprintf(&b, "- Current state: %s\n", state)
			fmt.Fprintf(&b, "- Trigger name: %s\n", sdkmcp.QuotePreviewLabel(triggerDisplayName(trig)))
			fmt.Fprintf(&b, "- Service (toolkit): %s\n", sdkmcp.QuotePreviewLabel(serviceName))
			fmt.Fprintf(&b, "- Connected account: %s\n", accountLabel)
			b.WriteString("- Effect: permanently deletes this trigger instance and stops future events.")
			return sdkmcp.Preview{
				Summary: strings.TrimSpace(b.String()),
				Details: map[string]any{
					"account":              acc.Alias,
					"trigger_id":           trig.ID,
					"toolkit_slug":         serviceName,
					"connected_account_id": connID,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccount(reg, call)
			if err != nil {
				return nil, err
			}
			triggerID, err := call.RequiredString("trigger_id")
			if err != nil {
				return nil, err
			}
			if _, err = verifyTriggerOwnership(ctx, acc.Client, triggerID); err != nil {
				return nil, err
			}
			res, _, err := acc.Client.client.Triggers.DeleteInstance(ctx, triggerID)
			if err != nil {
				return nil, mapWriteError(err, "composio_list_active_triggers")
			}
			return map[string]any{
				"account":    acc.Alias,
				"trigger_id": res.TriggerID,
				"deleted":    true,
			}, nil
		},
	}
}
