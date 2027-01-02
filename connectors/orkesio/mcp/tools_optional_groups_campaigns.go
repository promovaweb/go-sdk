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

// optionalGroupsAndCampaignsTools returns optional tools for the groups, inbox,
// and campaigns groups.
func optionalGroupsAndCampaignsTools(reg *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		// Groups (10 ops)
		toolListGroups(reg),
		toolGetGroupInfo(reg),
		toolCreateGroup(reg),
		toolUpdateGroup(reg),
		toolAcceptGroupInvite(reg),
		toolUpdateGroupParticipants(reg),
		toolLeaveGroup(reg),
		// Inbox optional (7 ops; JoinGroup excluded per B3)
		toolGetInboxGroup(reg),
		toolUpdateInbox(reg),
		toolManageInboxGroup(reg),
		toolDisconnectInbox(reg),
		// Campaigns (8 ops)
		toolListCampaigns(reg),
		toolGetCampaignInfo(reg),
		toolCreateCampaign(reg),
		toolUpdateCampaign(reg),
		toolDeleteCampaign(reg),
		toolDeleteManyCampaigns(reg),
	}
}

// toolListGroups lists WhatsApp groups with pagination cursor support (B9).
func toolListGroups(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_groups",
		Description: "List WhatsApp groups on an account. Group names and descriptions are returned as untrusted_content.",
		Group:       "groups",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"search": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string", "description": "Pagination cursor from next_cursor."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List WhatsApp groups"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			page, _, err := acc.Client.Groups.List(ctx, orkesio.GroupListParams{
				ListOptions: orkesio.ListOptions{
					Limit:  limit,
					Cursor: argString(call.Arguments, "cursor"),
				},
				Search: argString(call.Arguments, "search"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			groups := make([]map[string]any, 0, len(page.Items))
			for _, g := range page.Items {
				groups = append(groups, map[string]any{
					"group_id":    g.ID,
					"name":        untrusted("group_name", g.Name),
					"description": untrusted("group_description", g.Description),
				})
			}
			return map[string]any{"account": acc.Alias, "groups": groups, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
		},
	}
}

// toolGetGroupInfo reads group details or invite info.
func toolGetGroupInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_group_info",
		Description: "Fetch group details (kind=details) or invite link info (kind=invite).",
		Group:       "groups",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["details", "invite"]},
				"group_id": {"type": "string"},
				"invite_code": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get group info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "kind") {
			case "details":
				g, _, err := acc.Client.Groups.Get(ctx, argString(call.Arguments, "group_id"), orkesio.GroupGetParams{})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{
					"account":     acc.Alias,
					"group_id":    g.ID,
					"name":        untrusted("group_name", g.Name),
					"description": untrusted("group_description", g.Description),
				}, nil
			case "invite":
				inv, _, err := acc.Client.Groups.GetInvite(ctx, argString(call.Arguments, "invite_code"))
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{
					"account":  acc.Alias,
					"group_id": inv.ID,
					"name":     untrusted("group_name", inv.Name),
				}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be details or invite."}
			}
		},
	}
}

// toolCreateGroup creates a WhatsApp group with confirmation.
func toolCreateGroup(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_group",
		Description:         "Create a new WhatsApp group or community. Requires confirmation.",
		Group:               "groups",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["name"],
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"participants": {"type": "array", "items": {"type": "string"}},
				"community": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create WhatsApp group", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parts := argStringSlice(call.Arguments, "participants")
			return buildPreview("Create WhatsApp group",
				previewField{"Account", acc.Alias},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Community", formatBoolPtr(argBoolPtr(call.Arguments, "community"))},
				previewField{"Participants", fmt.Sprintf("%d (%s)", len(parts), strings.Join(parts, ", "))},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Groups.Create(ctx, orkesio.GroupCreateParams{
				Name:         argString(call.Arguments, "name"),
				Participants: argStringSlice(call.Arguments, "participants"),
				Community:    argBoolPtr(call.Arguments, "community"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "group_id": res.Group.ID, "failed": len(res.Failed)}, nil
		},
	}
}

// toolUpdateGroup updates group settings, resets invite link, or updates
// community subgroups (all with confirmation).
func toolUpdateGroup(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_group",
		Description:         "Update group settings (action=update), reset invite link (action=reset_invite), or update community subgroups (action=subgroups). Requires confirmation.",
		Group:               "groups",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action", "group_id"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["update", "reset_invite", "subgroups"]},
				"group_id": {"type": "string"},
				"name": {"type": "string"},
				"description": {"type": "string"},
				"announce": {"type": "boolean"},
				"locked": {"type": "boolean"},
				"subgroup_action": {"type": "string"},
				"subgroup_ids": {"type": "array", "items": {"type": "string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update WhatsApp group", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update WhatsApp group",
				previewField{"Account", acc.Alias},
				previewField{"Action", argString(call.Arguments, "action")},
				previewField{"Group ID", argString(call.Arguments, "group_id")},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Description", argString(call.Arguments, "description")},
				previewField{"Announce", formatBoolPtr(argBoolPtr(call.Arguments, "announce"))},
				previewField{"Locked", formatBoolPtr(argBoolPtr(call.Arguments, "locked"))},
				previewField{"Subgroup action", argString(call.Arguments, "subgroup_action")},
				previewField{"Subgroup IDs", strings.Join(argStringSlice(call.Arguments, "subgroup_ids"), ", ")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			gid := argString(call.Arguments, "group_id")
			switch argString(call.Arguments, "action") {
			case "update":
				g, _, err := acc.Client.Groups.Update(ctx, orkesio.GroupUpdateParams{
					GroupID:     gid,
					Name:        argStringPtr(call.Arguments, "name"),
					Description: argStringPtr(call.Arguments, "description"),
					Announce:    argBoolPtr(call.Arguments, "announce"),
					Locked:      argBoolPtr(call.Arguments, "locked"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "group_id": g.ID}, nil
			case "reset_invite":
				res, _, err := acc.Client.Groups.ResetInviteLink(ctx, gid)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "group_id": gid, "invite_link": sanitizeURLForOutput(res.InviteLink)}, nil
			case "subgroups":
				res, _, err := acc.Client.Groups.UpdateSubgroups(ctx, orkesio.CommunitySubgroupsParams{
					GroupID:  gid,
					Action:   argString(call.Arguments, "subgroup_action"),
					GroupIDs: argStringSlice(call.Arguments, "subgroup_ids"),
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "result": res}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be update, reset_invite, or subgroups."}
			}
		},
	}
}

// toolAcceptGroupInvite joins a WhatsApp group by invite code (requires confirmation).
func toolAcceptGroupInvite(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "accept_group_invite",
		Description:         "Accept a WhatsApp group invite code. Requires confirmation.",
		Group:               "groups",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["invite_code"],
			"properties": {
				"account": {"type": "string"},
				"invite_code": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Accept group invite", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Join WhatsApp group via invite",
				previewField{"Account", acc.Alias},
				previewField{"Invite code", argString(call.Arguments, "invite_code")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			g, _, err := acc.Client.Groups.AcceptInvite(ctx, argString(call.Arguments, "invite_code"))
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "group_id": g.ID, "name": untrusted("group_name", g.Name)}, nil
		},
	}
}

// toolUpdateGroupParticipants adds, removes, promotes, or demotes group members
// (requires confirmation).
func toolUpdateGroupParticipants(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_group_participants",
		Description:         "Add, remove, promote, or demote WhatsApp group participants. Always requires confirmation.",
		Group:               "groups",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["group_id", "action", "participants"],
			"properties": {
				"account": {"type": "string"},
				"group_id": {"type": "string"},
				"action": {"type": "string", "enum": ["add", "remove", "promote", "demote"]},
				"participants": {"type": "array", "items": {"type": "string"}, "minItems": 1}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update group participants", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			parts := argStringSlice(call.Arguments, "participants")
			return buildPreview(fmt.Sprintf("%s %d participant(s) in group", strings.ToUpper(argString(call.Arguments, "action")), len(parts)),
				previewField{"Account", acc.Alias},
				previewField{"Action", argString(call.Arguments, "action")},
				previewField{"Group ID", argString(call.Arguments, "group_id")},
				previewField{"Participants", strings.Join(parts, ", ")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Groups.UpdateParticipants(ctx, orkesio.GroupParticipantsParams{
				GroupID:      argString(call.Arguments, "group_id"),
				Action:       argString(call.Arguments, "action"),
				Participants: argStringSlice(call.Arguments, "participants"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "results": len(res.Results)}, nil
		},
	}
}

// toolLeaveGroup leaves a WhatsApp group (requires delete + confirmation).
func toolLeaveGroup(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "leave_group",
		Description:         "Leave a WhatsApp group. Requires delete permission and confirmation.",
		Group:               "groups",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["group_id"],
			"properties": {
				"account": {"type": "string"},
				"group_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Leave WhatsApp group", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Leave 1 group",
				previewField{"Account", acc.Alias},
				previewField{"Group ID", argString(call.Arguments, "group_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Groups.Leave(ctx, argString(call.Arguments, "group_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "left": true}, nil
		},
	}
}

// toolGetInboxGroup reads inbox group membership.
func toolGetInboxGroup(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_inbox_group",
		Description: "Inspect the inbox group membership for an account.",
		Group:       "inbox",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get inbox group"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			grp, _, err := acc.Client.Inbox.Group(ctx)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "group": grp}, nil
		},
	}
}

// toolUpdateInbox updates inbox name or presence with confirmation.
func toolUpdateInbox(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_inbox",
		Description:         "Update inbox display name or presence (partial PATCH). Requires confirmation.",
		Group:               "inbox",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"presence": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update inbox", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update inbox configuration",
				previewField{"Account", acc.Alias},
				previewField{"Name", argString(call.Arguments, "name")},
				previewField{"Presence", argString(call.Arguments, "presence")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Inbox.Update(ctx, orkesio.InboxUpdateParams{
				Name:     argStringPtr(call.Arguments, "name"),
				Presence: argStringPtr(call.Arguments, "presence"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "name": res.Name}, nil
		},
	}
}

// toolManageInboxGroup leaves an inbox group or removes a member (requires confirmation).
func toolManageInboxGroup(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "manage_inbox_group",
		Description:         "Leave an inbox group (action=leave) or remove a member inbox (action=remove_member). Requires delete permission and confirmation.",
		Group:               "inbox",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["action"],
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["leave", "remove_member"]},
				"member_inbox_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Manage inbox group", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Modify inbox group membership",
				previewField{"Account", acc.Alias},
				previewField{"Action", argString(call.Arguments, "action")},
				previewField{"Member inbox ID", argString(call.Arguments, "member_inbox_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			switch argString(call.Arguments, "action") {
			case "leave":
				if _, _, err := acc.Client.Inbox.LeaveGroup(ctx); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "left": true}, nil
			case "remove_member":
				if _, _, err := acc.Client.Inbox.RemoveGroupMember(ctx, argString(call.Arguments, "member_inbox_id")); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "removed": true}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be leave or remove_member."}
			}
		},
	}
}

// toolDisconnectInbox disconnects, resets, or deletes an inbox (requires delete + confirmation).
func toolDisconnectInbox(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "disconnect_inbox",
		Description:         "Disconnect (default), reset, or delete a WhatsApp inbox session. Requires delete permission and confirmation.",
		Group:               "inbox",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"action": {"type": "string", "enum": ["disconnect", "reset", "delete"], "description": "Defaults to disconnect."}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Disconnect, reset, or delete inbox", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			action := argString(call.Arguments, "action")
			if action == "" {
				action = "disconnect"
			}
			return buildPreview(fmt.Sprintf("%s 1 inbox", strings.ToUpper(action)),
				previewField{"Account", acc.Alias},
				previewField{"Action", action},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			action := argString(call.Arguments, "action")
			if action == "" {
				action = "disconnect"
			}
			switch action {
			case "disconnect":
				if _, _, err := acc.Client.Inbox.Disconnect(ctx); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "disconnected": true}, nil
			case "reset":
				if _, _, err := acc.Client.Inbox.Reset(ctx); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "reset": true}, nil
			case "delete":
				if _, _, err := acc.Client.Inbox.Delete(ctx); err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "deleted": true}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "action must be disconnect, reset, or delete."}
			}
		},
	}
}

// toolListCampaigns lists campaigns on an account.
func toolListCampaigns(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_campaigns",
		Description: "List WhatsApp messaging campaigns on an account.",
		Group:       "campaigns",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"status": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List campaigns"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			limit := argInt(call.Arguments, "limit")
			if limit <= 0 || limit > 100 {
				limit = 20
			}
			page, _, err := acc.Client.Campaigns.List(ctx, orkesio.CampaignListParams{
				ListOptions: orkesio.ListOptions{Limit: limit, Cursor: argString(call.Arguments, "cursor")},
				Status:      argString(call.Arguments, "status"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "campaigns": page.Items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
		},
	}
}

// toolGetCampaignInfo reads campaign details, messages, or stats.
func toolGetCampaignInfo(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_campaign_info",
		Description: "Fetch campaign details (kind=details), queued/sent messages (kind=messages), or delivery stats (kind=stats).",
		Group:       "campaigns",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["kind", "campaign_id"],
			"properties": {
				"account": {"type": "string"},
				"kind": {"type": "string", "enum": ["details", "messages", "stats"]},
				"campaign_id": {"type": "string"},
				"limit": {"type": "integer", "minimum": 1, "maximum": 100},
				"cursor": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get campaign info"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			cid := argString(call.Arguments, "campaign_id")
			switch argString(call.Arguments, "kind") {
			case "details":
				c, _, err := acc.Client.Campaigns.Get(ctx, cid)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "campaign": c}, nil
			case "messages":
				limit := argInt(call.Arguments, "limit")
				if limit <= 0 || limit > 100 {
					limit = 20
				}
				page, _, err := acc.Client.Campaigns.ListMessages(ctx, cid, orkesio.CampaignMessagesParams{
					ListOptions: orkesio.ListOptions{Limit: limit, Cursor: argString(call.Arguments, "cursor")},
				})
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "messages": page.Items, "next_cursor": page.NextCursor, "has_more": page.NextCursor != ""}, nil
			case "stats":
				st, _, err := acc.Client.Campaigns.Stats(ctx)
				if err != nil {
					return nil, translateOrkesioError(err)
				}
				return map[string]any{"account": acc.Alias, "stats": st}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: "invalid_argument", Message: "kind must be details, messages, or stats."}
			}
		},
	}
}

// toolCreateCampaign creates a bulk messaging campaign (requires
// BulkDestructive + confirmation showing total count and sample note per B5,
// and uses translateSendError for uncertain_outcome per B4).
func toolCreateCampaign(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_campaign",
		Description:         "Create a bulk WhatsApp messaging campaign. Requires bulk_delete permission (AllowBulkDestructive) and confirmation; network/5xx errors return uncertain_outcome without retrying.",
		Group:               "campaigns",
		Permission:          sdkmcp.PermissionDelete,
		BulkDestructive:     true,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["name", "recipients", "text"],
			"properties": {
				"account": {"type": "string"},
				"name": {"type": "string"},
				"recipients": {"type": "array", "items": {"type": "string"}, "minItems": 1},
				"text": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Create bulk campaign", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			recips := argStringSlice(call.Arguments, "recipients")
			sample := recips
			sampleNote := fmt.Sprintf("%d recipient(s): %s", len(recips), strings.Join(recips, ", "))
			if len(recips) > 5 {
				sample = recips[:5]
				sampleNote = fmt.Sprintf("total %d recipient(s) (showing first 5 of %d): %s", len(recips), len(recips), strings.Join(sample, ", "))
			}
			return buildPreviewWithBody("Create bulk campaign", argString(call.Arguments, "text"),
				previewField{"Account", acc.Alias},
				previewField{"Name", quoteUntrustedPreviewLabel(argString(call.Arguments, "name"))},
				previewField{"Recipients", sampleNote},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			camp, _, err := acc.Client.Campaigns.Create(ctx, orkesio.CampaignCreateParams{
				Name:       argString(call.Arguments, "name"),
				Recipients: argStringSlice(call.Arguments, "recipients"),
				Message:    &orkesio.CampaignMessage{Type: "text", Text: argString(call.Arguments, "text")},
			})
			if err != nil {
				return nil, translateSendError(err)
			}
			return map[string]any{"account": acc.Alias, "campaign_id": camp.ID, "status": camp.Status}, nil
		},
	}
}

// toolUpdateCampaign updates campaign status (pause/resume/cancel) with confirmation.
func toolUpdateCampaign(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_campaign",
		Description:         "Update a campaign status (partial PATCH). Requires confirmation.",
		Group:               "campaigns",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["campaign_id"],
			"properties": {
				"account": {"type": "string"},
				"campaign_id": {"type": "string"},
				"status": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update campaign", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Update campaign",
				previewField{"Account", acc.Alias},
				previewField{"Campaign ID", argString(call.Arguments, "campaign_id")},
				previewField{"Status", argString(call.Arguments, "status")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			c, _, err := acc.Client.Campaigns.Update(ctx, orkesio.CampaignUpdateParams{
				CampaignID: argString(call.Arguments, "campaign_id"),
				Status:     argStringPtr(call.Arguments, "status"),
			})
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "campaign_id": c.ID, "status": c.Status}, nil
		},
	}
}

// toolDeleteCampaign deletes a single campaign with confirmation.
func toolDeleteCampaign(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_campaign",
		Description:         "Delete a single campaign. Requires delete permission and confirmation.",
		Group:               "campaigns",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"required": ["campaign_id"],
			"properties": {
				"account": {"type": "string"},
				"campaign_id": {"type": "string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete campaign", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return buildPreview("Delete 1 campaign",
				previewField{"Account", acc.Alias},
				previewField{"Campaign ID", argString(call.Arguments, "campaign_id")},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			if _, err := acc.Client.Campaigns.Delete(ctx, argString(call.Arguments, "campaign_id")); err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted": true}, nil
		},
	}
}

// parseDeleteManyCampaignsParams validates that at least one filter is provided (B5).
func parseDeleteManyCampaignsParams(args map[string]any) (orkesio.CampaignDeleteManyParams, error) {
	status := argString(args, "status")
	older := argIntPtr(args, "older_than_hours")
	allFlag := argBoolPtr(args, "all")
	if status == "" && older == nil && (allFlag == nil || !*allFlag) {
		return orkesio.CampaignDeleteManyParams{}, &sdkmcp.ToolError{
			Code:    "invalid_argument",
			Message: "Provide at least one filter (status, older_than_hours, or all=true) before deleting campaigns.",
		}
	}
	return orkesio.CampaignDeleteManyParams{
		Status:         status,
		OlderThanHours: older,
		All:            allFlag,
	}, nil
}

// toolDeleteManyCampaigns bulk-deletes campaigns with filter guard, live count
// from Campaigns.List, and complete preview including older_than_hours (B5).
func toolDeleteManyCampaigns(reg *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_many_campaigns",
		Description:         "Bulk-delete campaigns matching status/age filters. Requires bulk_delete permission, at least one filter, and confirmation showing the affected count.",
		Group:               "campaigns",
		Permission:          sdkmcp.PermissionDelete,
		BulkDestructive:     true,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type": "object",
			"properties": {
				"account": {"type": "string"},
				"status": {"type": "string"},
				"older_than_hours": {"type": "integer", "minimum": 1},
				"all": {"type": "boolean"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Bulk delete campaigns", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			params, err := parseDeleteManyCampaignsParams(call.Arguments)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			matchedCount := "unknown"
			if page, _, lErr := acc.Client.Campaigns.List(ctx, orkesio.CampaignListParams{
				ListOptions: orkesio.ListOptions{Limit: 100},
				Status:      params.Status,
			}); lErr == nil {
				countStr := strconv.Itoa(len(page.Items))
				if page.NextCursor != "" {
					countStr += "+"
				}
				matchedCount = countStr
			}
			return buildPreview("Bulk delete campaigns",
				previewField{"Account", acc.Alias},
				previewField{"Estimated campaigns matching filter", matchedCount},
				previewField{"Status filter", params.Status},
				previewField{"Older than hours", formatIntPtr(params.OlderThanHours)},
				previewField{"All", formatBoolPtr(params.All)},
			), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := reg.Resolve(call.Identity.Subject, argString(call.Arguments, "account"))
			if err != nil {
				return nil, err
			}
			params, err := parseDeleteManyCampaignsParams(call.Arguments)
			if err != nil {
				return nil, err
			}
			res, _, err := acc.Client.Campaigns.DeleteMany(ctx, params)
			if err != nil {
				return nil, translateOrkesioError(err)
			}
			return map[string]any{"account": acc.Alias, "deleted_campaigns": res.DeletedCampaigns, "deleted_messages": res.DeletedMessages}, nil
		},
	}
}
