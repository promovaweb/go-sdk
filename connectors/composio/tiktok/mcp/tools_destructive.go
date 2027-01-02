package tiktokmcp

import (
	"context"
	"fmt"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	tiktok "github.com/promovaweb/go-sdk/connectors/composio/tiktok"
)

// destructiveTools builds the isolated "destructive" group tools (disabled by
// default, enabled only via WithDestructive() and sdkmcp.AllowDelete()).
func destructiveTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolLeaveCollaboration(reg),
	}
}

// toolLeaveCollaboration irreversibly removes the connected account from an
// accepted TikTok collaboration via Client.LeaveCollab(ConfirmLeave: true).
func toolLeaveCollaboration(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "leave_collaboration",
		Group:               "destructive",
		Default:             false,
		Description:         "Irreversibly leave an accepted TikTok collaboration by exact string item_id. The video stays posted, but leaving cannot be undone. Requires confirmation.",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		Annotations:         sdkmcp.DestructiveAnnotations("Irreversibly leave TikTok collaboration", false),
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{"type": "string", "description": "Registered account alias (optional when only one account is configured)."},
				"item_id": map[string]any{"type": "string", "description": "Exact numeric collaboration post/item ID string."},
			},
			"required":             []string{"item_id"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rawID, err := call.String("item_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			itemID, err := validateDigitsID("item_id", rawID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			statusRes, _, err := acc.Client.tiktok.GetCollabInvitationStatus(ctx, tiktok.GetCollabInvitationStatusParams{ItemID: itemID})
			if err != nil {
				return sdkmcp.Preview{}, mapReadError(err)
			}
			obj := unwrapDataObject(statusRes.Data)
			if obj == nil {
				return sdkmcp.Preview{}, sdkmcp.NewToolError("upstream_error", "TikTok collaboration status response was empty or invalid.", "Retry the request.")
			}
			beforeStatus := sanitizePreviewLine(stringField(obj, "status", "invitation_status"))
			if beforeStatus == "" {
				beforeStatus = "UNKNOWN"
			}
			creator := sanitizePreviewLine(stringField(obj, "creator_username", "inviter_username"))
			if creator == "" {
				creator = "unknown_creator"
			}
			summary := fmt.Sprintf(
				"IRREVERSIBLE: Leave TikTok collaboration %s with @%s on account %s.\nBefore: status=%s -> After: removed from collaboration (cannot be undone; the video itself remains posted).",
				itemID, creator, accountDisplayName(acc), beforeStatus,
			)
			return sdkmcp.Preview{
				Summary: summary,
				Details: map[string]any{
					"account":          accountDisplayName(acc),
					"item_id":          itemID,
					"creator_username": creator,
					"before_status":    beforeStatus,
					"after_status":     "left_collaboration",
					"irreversible":     true,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			rawID, err := call.String("item_id")
			if err != nil {
				return nil, err
			}
			itemID, err := validateDigitsID("item_id", rawID)
			if err != nil {
				return nil, err
			}
			const checkHint = "Call tiktok_list_collab_posts or tiktok_get_collab_invitation_status to verify whether the account left the collaboration before retrying."
			res, err := acc.Client.tiktok.LeaveCollab(ctx, tiktok.LeaveCollabInput{
				ItemID:       itemID,
				ConfirmLeave: true,
			})
			if err != nil {
				return nil, mapWriteError(err, checkHint)
			}
			if verifyErr := verifyConfirmedWriteObject(res.Raw, "item_id", itemID, checkHint); verifyErr != nil {
				return nil, verifyErr
			}
			return map[string]any{
				"account": acc.Alias,
				"item_id": itemID,
				"left":    true,
				"status":  "left_collaboration",
			}, nil
		},
	}
}
