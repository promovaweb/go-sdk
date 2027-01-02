package instagrammcp

import (
	"context"
	"fmt"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

// optionalWriteTools documents optionalWriteTools in the Instagram MCP module.
func optionalWriteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolSetCommentHidden(reg),
	}
}

// toolSetCommentHidden documents toolSetCommentHidden in the Instagram MCP module.
func toolSetCommentHidden(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "set_comment_hidden",
		Group:               GroupWrite,
		Description:         "Hide or unhide an Instagram comment on media owned by the account.",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: mustSchema(map[string]any{
			"type": "object",
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias from instagram_list_accounts.",
				},
				"comment_id": map[string]any{
					"type":        "string",
					"description": "Numeric Instagram comment ID.",
				},
				"hide": map[string]any{
					"type":        "boolean",
					"description": "True to hide the comment from other users; false to make it visible again.",
				},
			},
			"required":             []string{"comment_id", "hide"},
			"additionalProperties": false,
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			commentID, err := validateNumericID(argString(call, "comment_id"), "comment_id")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			hide := argBool(call, "hide")
			c, err := fetchCommentStrict(ctx, acc.Client.instagram, commentID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			currentVis := "visible"
			if c.Hidden {
				currentVis = "hidden"
			}
			if c.Hidden == hide {
				return sdkmcp.Preview{}, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Comment %s is already %s.", commentID, currentVis),
					"No visibility change is needed.",
				)
			}
			action := "Unhide comment (make publicly visible)"
			if hide {
				action = "Hide comment from other users"
			}
			return sdkmcp.Preview{
				Summary: fmt.Sprintf(
					"%s %s on %s.\nAccount: %s\nComment ID: %s\nAuthor: %s\n%s\nCurrent visibility: %s\nNew visibility (hide=%t): %s",
					action, commentID, formatAccountDisplay(acc),
					formatAccountDisplay(acc),
					commentID,
					sdkmcp.QuotePreviewLabel(c.Username),
					formatCommentTextPreview("Comment text", c.Text),
					currentVis,
					hide,
					action,
				),
				Details: map[string]any{
					"account":            acc.Alias,
					"comment_id":         commentID,
					"author":             c.Username,
					"current_visibility": currentVis,
					"hide":               hide,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveVerifiedAccount(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			commentID, err := validateNumericID(argString(call, "comment_id"), "comment_id")
			if err != nil {
				return nil, err
			}
			hide := argBool(call, "hide")
			c, err := fetchCommentStrict(ctx, acc.Client.instagram, commentID)
			if err != nil {
				return nil, err
			}
			if c.Hidden == hide {
				state := "visible"
				if c.Hidden {
					state = "hidden"
				}
				return nil, sdkmcp.NewToolError(
					"invalid_argument",
					fmt.Sprintf("Comment %s is already %s.", commentID, state),
					"No visibility change is needed.",
				)
			}
			tr, _, err := acc.Client.instagram.SetCommentHidden(ctx, instagram.SetCommentHiddenParams{
				IGCommentID: commentID,
				Hide:        hide,
			})
			if err != nil {
				return nil, mapWriteError(err)
			}
			if err = verifySuccessResponse(tr, commentID, "set_comment_hidden"); err != nil {
				return nil, err
			}
			return map[string]any{
				"account":    acc.Alias,
				"comment_id": commentID,
				"hidden":     hide,
			}, nil
		},
	}
}
