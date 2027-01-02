package slackmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	slack "github.com/promovaweb/go-sdk/connectors/composio/slack"
)

// inviteTools returns the isolated "invite" group tools (disabled by default;
// enabled via WithInviteUsers).
func inviteTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		newInviteUsersTool(reg),
	}
}

// parseInviteUserIDs validates and deduplicates the "users" parameter.
func parseInviteUserIDs(call sdkmcp.ToolCall) ([]string, error) {
	raw, err := call.StringSlice("users")
	if err != nil {
		return nil, err
	}
	seen := make(map[string]struct{}, len(raw))
	out := make([]string, 0, len(raw))
	for _, id := range raw {
		trimmed := strings.TrimSpace(id)
		if _, ok := seen[trimmed]; ok {
			continue
		}
		seen[trimmed] = struct{}{}
		out = append(out, trimmed)
	}
	if len(out) == 0 {
		return nil, sdkmcp.NewToolError("invalid_argument", "Parameter \"users\" requires at least one Slack user ID.", "Pass 1 to 30 Slack user IDs from slack_list_users.")
	}
	if len(out) > maxInviteUsers {
		return nil, sdkmcp.NewToolError("invalid_argument", fmt.Sprintf("Parameter \"users\" accepts at most %d users per call (got %d).", maxInviteUsers, len(out)), "Split the invitation into smaller batches.")
	}
	return out, nil
}

// newInviteUsersTool creates slack_invite_users.
func newInviteUsersTool(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "invite_users",
		Description:         "Invite one or more Slack users to a public or private channel. Disabled by default (requires WithInviteUsers) and requires human confirmation.",
		Group:               GroupInvite,
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		Annotations:         sdkmcp.WriteAnnotations("Invite Users to Slack Channel", true),
		InputSchema: mustSchema(map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"required":             []string{"channel", "users"},
			"properties": map[string]any{
				"account": map[string]any{
					"type":        "string",
					"description": "Account alias (optional when only one account is configured).",
				},
				"channel": map[string]any{
					"type":        "string",
					"description": "Slack channel ID to invite users into.",
				},
				"users": map[string]any{
					"type":        "array",
					"items":       map[string]any{"type": "string"},
					"description": fmt.Sprintf("List of Slack user IDs to invite (1-%d).", maxInviteUsers),
				},
				"force": map[string]any{
					"type":        "boolean",
					"description": "When true, continue inviting valid users if some IDs fail.",
				},
			},
		}),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			channelID, err := call.RequiredString("channel")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			userIDs, err := parseInviteUserIDs(call)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			force, err := call.Bool("force")
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ch, err := fetchChannelForPreview(ctx, acc.Client.slack, channelID)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			memberSet := fetchChannelMemberSet(ctx, acc.Client.slack, ch.ID)
			resolved := make([]string, 0, len(userIDs))
			resolvedNames := make([]string, 0, len(userIDs))
			for _, uid := range userIDs {
				u, uErr := fetchUserForPreview(ctx, acc.Client.slack, uid)
				if uErr != nil {
					return sdkmcp.Preview{}, uErr
				}
				var flags []string
				if u.IsGuest {
					flags = append(flags, "external/guest user")
				}
				if u.IsBot {
					flags = append(flags, "bot")
				}
				if u.Deleted {
					flags = append(flags, "deactivated account")
				}
				if memberSet[u.ID] {
					flags = append(flags, "already in channel")
				}
				line := formatUserDisplay(u)
				if len(flags) > 0 {
					line = fmt.Sprintf("%s [WARNING: %s]", line, strings.Join(flags, ", "))
				}
				resolved = append(resolved, line)
				resolvedNames = append(resolvedNames, u.RealName)
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Invite users to Slack channel\nAccount: %s\nChannel: %s\n%s\nForce partial invite: %t\nUsers to invite (%d):\n",
				formatAccountDisplay(acc),
				formatChannelAudience(ch),
				formatExternalSharingLine(ch),
				force,
				len(resolved),
			)
			for _, line := range resolved {
				fmt.Fprintf(&b, "- %s\n", line)
			}
			return sdkmcp.Preview{
				Summary: strings.TrimRight(b.String(), "\n"),
				Details: map[string]any{
					"account":        acc.Alias,
					"channel":        ch.ID,
					"users":          userIDs,
					"resolved_users": resolved,
					"resolved_names": resolvedNames,
					"force":          force,
				},
			}, nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := resolveAccountAndVerify(ctx, reg, call)
			if err != nil {
				return nil, err
			}
			channelID, err := call.RequiredString("channel")
			if err != nil {
				return nil, err
			}
			userIDs, err := parseInviteUserIDs(call)
			if err != nil {
				return nil, err
			}
			forcePtr, err := call.BoolPtr("force")
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.slack.InviteUsersToChannel(ctx, slack.InviteUsersToChannelParams{
				Channel: strings.TrimSpace(channelID),
				Users:   strings.Join(userIDs, ","),
				Force:   forcePtr,
			})
			if err != nil {
				return nil, mapWriteError(err, "slack_get_channel_info")
			}
			root := decodeJSONObject(res.Data)
			if root == nil {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Slack returned an unreadable invite response; cannot confirm who was invited.",
					Hint:      "Check channel membership with slack_get_channel_info before retrying.",
					Retryable: false,
				}
			}
			okVal, hasOK := firstJSONBoolWithPresence(root, "ok")
			if hasOK && !okVal {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Slack reported ok=false for the invite request; cannot confirm who was invited.",
					Hint:      "Check channel membership with slack_get_channel_info before retrying.",
					Retryable: false,
				}
			}
			failedMap := make(map[string]string)
			failedList := make([]map[string]any, 0)
			if rawErrs, ok := root["errors"]; ok {
				var errItems []json.RawMessage
				if json.Unmarshal(rawErrs, &errItems) == nil {
					for _, rawItem := range errItems {
						itemObj := decodeJSONObject(rawItem)
						if itemObj == nil {
							continue
						}
						uid := firstJSONString(itemObj, "user")
						reason := firstJSONString(itemObj, "error")
						if uid != "" {
							failedMap[uid] = reason
							failedList = append(failedList, map[string]any{
								"user":   uid,
								"reason": sanitizeErrText(reason),
							})
						}
					}
				}
			}
			if !hasOK && root["channel"] == nil && len(failedList) == 0 {
				return nil, &sdkmcp.ToolError{
					Code:      "uncertain_outcome",
					Message:   "Slack did not return confirmation metadata for the invite request; cannot determine who joined.",
					Hint:      "Check channel membership with slack_get_channel_info before retrying.",
					Retryable: false,
				}
			}
			invitedList := make([]string, 0, len(userIDs))
			for _, uid := range userIDs {
				if _, failed := failedMap[uid]; !failed {
					invitedList = append(invitedList, uid)
				}
			}
			return map[string]any{
				"account":       acc.Alias,
				"channel":       strings.TrimSpace(channelID),
				"invited_users": invitedList,
				"failed_users":  failedList,
				"invited":       len(failedList) == 0,
				"partial":       len(invitedList) > 0 && len(failedList) > 0,
				"log_id":        res.LogID,
			}, nil
		},
	}
}
