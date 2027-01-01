package discord

import (
	"context"
	"encoding/json"
	"errors"
	"strings"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// TriggerNewMessage is the Composio poll trigger slug for new Discord messages.
const TriggerNewMessage = "DISCORD_NEW_MESSAGE_TRIGGER"

// Tool slug constants for the Discord user OAuth2 toolkit.
const (
	// SlugUserConsumeEntitlement is the Composio tool slug for Consume Entitlement (Deprecated).
	SlugUserConsumeEntitlement = "DISCORD_CONSUME_ENTITLEMENT"
	// SlugUserDeleteTestEntitlement is the Composio tool slug for Delete Test Entitlement (Deprecated).
	SlugUserDeleteTestEntitlement = "DISCORD_DELETE_TEST_ENTITLEMENT"
	// SlugUserDeleteUserApplicationRoleConnection is the Composio tool slug for Delete User Application Role Connection.
	SlugUserDeleteUserApplicationRoleConnection = "DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION"
	// SlugUserEditApplicationCommandPermissions is the Composio tool slug for Edit Application Command Permissions.
	SlugUserEditApplicationCommandPermissions = "DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS"
	// SlugUserGetApplicationCommandPermissions is the Composio tool slug for Get Application Command Permissions.
	SlugUserGetApplicationCommandPermissions = "DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS"
	// SlugUserGetBatchApplicationCommandPermissions is the Composio tool slug for Get Batch Application Command Permissions.
	SlugUserGetBatchApplicationCommandPermissions = "DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS"
	// SlugUserGetCurrentUserApplicationEntitlements is the Composio tool slug for Get Current User Application Entitlements.
	SlugUserGetCurrentUserApplicationEntitlements = "DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS"
	// SlugUserGetGateway is the Composio tool slug for Get Gateway.
	SlugUserGetGateway = "DISCORD_GET_GATEWAY"
	// SlugUserGetGuildTemplate is the Composio tool slug for Get Guild Template.
	SlugUserGetGuildTemplate = "DISCORD_GET_GUILD_TEMPLATE"
	// SlugUserGetGuildWidget is the Composio tool slug for Get Guild Widget.
	SlugUserGetGuildWidget = "DISCORD_GET_GUILD_WIDGET"
	// SlugUserGetGuildWidgetPNG is the Composio tool slug for Get Guild Widget PNG.
	SlugUserGetGuildWidgetPNG = "DISCORD_GET_GUILD_WIDGET_PNG"
	// SlugUserGetInvite is the Composio tool slug for Get Invite (Deprecated).
	SlugUserGetInvite = "DISCORD_GET_INVITE"
	// SlugUserGetMyGuildMember is the Composio tool slug for Get my guild member.
	SlugUserGetMyGuildMember = "DISCORD_GET_MY_GUILD_MEMBER"
	// SlugUserGetMyOAuth2Authorization is the Composio tool slug for Get my OAuth2 authorization.
	SlugUserGetMyOAuth2Authorization = "DISCORD_GET_MY_OAUTH2_AUTHORIZATION"
	// SlugUserGetMyUser is the Composio tool slug for Get My User.
	SlugUserGetMyUser = "DISCORD_GET_MY_USER"
	// SlugUserGetOpenIDConnectUserInfo is the Composio tool slug for Get OpenID Connect userinfo.
	SlugUserGetOpenIDConnectUserInfo = "DISCORD_GET_OPENID_CONNECT_USERINFO"
	// SlugUserGetPublicKeys is the Composio tool slug for Get Public Keys.
	SlugUserGetPublicKeys = "DISCORD_GET_PUBLIC_KEYS"
	// SlugUserGetSKUSubscription is the Composio tool slug for Get SKU Subscription.
	SlugUserGetSKUSubscription = "DISCORD_GET_SKU_SUBSCRIPTION"
	// SlugUserGetUser is the Composio tool slug for Get User.
	SlugUserGetUser = "DISCORD_GET_USER"
	// SlugUserGetUserApplicationRoleConnection is the Composio tool slug for Get User Application Role Connection.
	SlugUserGetUserApplicationRoleConnection = "DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION"
	// SlugUserInviteResolve is the Composio tool slug for Resolve Invite.
	SlugUserInviteResolve = "DISCORD_INVITE_RESOLVE"
	// SlugUserLeaveGuild is the Composio tool slug for Leave Guild (Deprecated).
	SlugUserLeaveGuild = "DISCORD_LEAVE_GUILD"
	// SlugUserListMyConnections is the Composio tool slug for List My Connections.
	SlugUserListMyConnections = "DISCORD_LIST_MY_CONNECTIONS"
	// SlugUserListMyGuilds is the Composio tool slug for List My Guilds.
	SlugUserListMyGuilds = "DISCORD_LIST_MY_GUILDS"
	// SlugUserListSKUSubscriptions is the Composio tool slug for List SKU Subscriptions.
	SlugUserListSKUSubscriptions = "DISCORD_LIST_SKU_SUBSCRIPTIONS"
	// SlugUserListStickerPacks is the Composio tool slug for List Sticker Packs.
	SlugUserListStickerPacks = "DISCORD_LIST_STICKER_PACKS"
	// SlugUserModifyCurrentUser is the Composio tool slug for Modify Current User (Deprecated).
	SlugUserModifyCurrentUser = "DISCORD_MODIFY_CURRENT_USER"
	// SlugUserUpdateUserApplicationRoleConnection is the Composio tool slug for Update User Application Role Connection.
	SlugUserUpdateUserApplicationRoleConnection = "DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION"
)

// UserConsumeEntitlementParams holds input parameters for [UserClient.ConsumeEntitlement] (DISCORD_CONSUME_ENTITLEMENT).
type UserConsumeEntitlementParams struct {
	// ApplicationID: The ID of the application that owns the entitlement.
	ApplicationID string `json:"application_id"`
	// EntitlementID: The ID of the entitlement to mark as consumed.
	EntitlementID string `json:"entitlement_id"`
}

// ConsumeEntitlement executes DISCORD_CONSUME_ENTITLEMENT (Consume Entitlement (Deprecated)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer the non-deprecated replacement action.
func (c *UserClient) ConsumeEntitlement(ctx context.Context, in UserConsumeEntitlementParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	if strings.TrimSpace(in.EntitlementID) == "" {
		return ToolResult{}, nil, errors.New("discord: entitlement_id is required")
	}
	return c.execute(ctx, SlugUserConsumeEntitlement, in)
}

// UserDeleteTestEntitlementParams holds input parameters for [UserClient.DeleteTestEntitlement] (DISCORD_DELETE_TEST_ENTITLEMENT).
type UserDeleteTestEntitlementParams struct {
	// ApplicationID: The ID of the application that owns the test entitlement.
	ApplicationID string `json:"application_id"`
	// EntitlementID: The ID of the test entitlement to delete.
	EntitlementID string `json:"entitlement_id"`
}

// DeleteTestEntitlement executes DISCORD_DELETE_TEST_ENTITLEMENT (Delete Test Entitlement (Deprecated)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer the non-deprecated replacement action.
func (c *UserClient) DeleteTestEntitlement(ctx context.Context, in UserDeleteTestEntitlementParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	if strings.TrimSpace(in.EntitlementID) == "" {
		return ToolResult{}, nil, errors.New("discord: entitlement_id is required")
	}
	return c.execute(ctx, SlugUserDeleteTestEntitlement, in)
}

// UserDeleteUserApplicationRoleConnectionParams holds input parameters for [UserClient.DeleteUserApplicationRoleConnection] (DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION).
type UserDeleteUserApplicationRoleConnectionParams struct {
	// ApplicationID: The ID of the application to delete the role connection for.
	ApplicationID string `json:"application_id"`
}

// DeleteUserApplicationRoleConnection executes DISCORD_DELETE_USER_APPLICATION_ROLE_CONNECTION (Delete User Application Role Connection).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
func (c *UserClient) DeleteUserApplicationRoleConnection(ctx context.Context, in UserDeleteUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUserDeleteUserApplicationRoleConnection, in)
}

// UserEditApplicationCommandPermissionsParams holds input parameters for [UserClient.EditApplicationCommandPermissions] (DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS).
type UserEditApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the application command.
	CommandID string `json:"command_id"`
	// Permissions: List of permission overrides to set for the command in the guild.
	Permissions []json.RawMessage `json:"permissions"`
	// ApplicationID: The unique identifier (snowflake ID) of the application.
	ApplicationID string `json:"application_id"`
}

// EditApplicationCommandPermissions executes DISCORD_EDIT_APPLICATION_COMMAND_PERMISSIONS (Edit Application Command Permissions).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *UserClient) EditApplicationCommandPermissions(ctx context.Context, in UserEditApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if in.Permissions == nil {
		return ToolResult{}, nil, errors.New("discord: permissions is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUserEditApplicationCommandPermissions, in)
}

// UserGetApplicationCommandPermissionsParams holds input parameters for [UserClient.GetApplicationCommandPermissions] (DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS).
type UserGetApplicationCommandPermissionsParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild.
	GuildID string `json:"guild_id"`
	// CommandID: The unique identifier (snowflake ID) of the application command.
	CommandID string `json:"command_id"`
	// ApplicationID: The unique identifier (snowflake ID) of the application.
	ApplicationID string `json:"application_id"`
}

// GetApplicationCommandPermissions executes DISCORD_GET_APPLICATION_COMMAND_PERMISSIONS (Get Application Command Permissions).
func (c *UserClient) GetApplicationCommandPermissions(ctx context.Context, in UserGetApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.CommandID) == "" {
		return ToolResult{}, nil, errors.New("discord: command_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUserGetApplicationCommandPermissions, in)
}

// UserGetBatchApplicationCommandPermissionsParams holds input parameters for [UserClient.GetBatchApplicationCommandPermissions] (DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS).
type UserGetBatchApplicationCommandPermissionsParams struct {
	// GuildID: The ID of the guild.
	GuildID string `json:"guild_id"`
	// ApplicationID: The ID of the application.
	ApplicationID string `json:"application_id"`
}

// GetBatchApplicationCommandPermissions executes DISCORD_GET_BATCH_APPLICATION_COMMAND_PERMISSIONS (Get Batch Application Command Permissions).
func (c *UserClient) GetBatchApplicationCommandPermissions(ctx context.Context, in UserGetBatchApplicationCommandPermissionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUserGetBatchApplicationCommandPermissions, in)
}

// UserGetCurrentUserApplicationEntitlementsParams holds input parameters for [UserClient.GetCurrentUserApplicationEntitlements] (DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS).
type UserGetCurrentUserApplicationEntitlementsParams struct {
	// After: Retrieve entitlements after this entitlement ID (snowflake).
	After string `json:"after,omitzero"`
	// Limit: Maximum number of entitlements to return (1-100, default 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Retrieve entitlements before this entitlement ID (snowflake).
	Before string `json:"before,omitzero"`
	// SkuIDs: Optional list of SKU IDs to filter entitlements by.
	SkuIDs []string `json:"sku_ids,omitzero"`
	// GuildID: Optional guild ID to filter entitlements by; only returns entitlements granted for that guild.
	GuildID string `json:"guild_id,omitzero"`
	// ExcludeEnded: Whether ended entitlements should be omitted.
	ExcludeEnded *bool `json:"exclude_ended,omitzero"`
	// ApplicationID: The ID of the application to retrieve entitlements for.
	ApplicationID string `json:"application_id"`
	// ExcludeDeleted: Whether deleted entitlements should be omitted.
	ExcludeDeleted *bool `json:"exclude_deleted,omitzero"`
}

// GetCurrentUserApplicationEntitlements executes DISCORD_GET_CURRENT_USER_APPLICATION_ENTITLEMENTS (Get Current User Application Entitlements).
func (c *UserClient) GetCurrentUserApplicationEntitlements(ctx context.Context, in UserGetCurrentUserApplicationEntitlementsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUserGetCurrentUserApplicationEntitlements, in)
}

// UserGetGatewayParams holds input parameters for [UserClient.GetGateway] (DISCORD_GET_GATEWAY).
type UserGetGatewayParams struct {
}

// GetGateway executes DISCORD_GET_GATEWAY (Get Gateway).
func (c *UserClient) GetGateway(ctx context.Context, in UserGetGatewayParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserGetGateway, in)
}

// UserGetGuildTemplateParams holds input parameters for [UserClient.GetGuildTemplate] (DISCORD_GET_GUILD_TEMPLATE).
type UserGetGuildTemplateParams struct {
	// Code: The unique template code identifier for the guild template to retrieve.
	Code string `json:"code"`
}

// GetGuildTemplate executes DISCORD_GET_GUILD_TEMPLATE (Get Guild Template).
func (c *UserClient) GetGuildTemplate(ctx context.Context, in UserGetGuildTemplateParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Code) == "" {
		return ToolResult{}, nil, errors.New("discord: code is required")
	}
	return c.execute(ctx, SlugUserGetGuildTemplate, in)
}

// UserGetGuildWidgetParams holds input parameters for [UserClient.GetGuildWidget] (DISCORD_GET_GUILD_WIDGET).
type UserGetGuildWidgetParams struct {
	// GuildID: The unique identifier of the guild (snowflake ID).
	GuildID string `json:"guild_id"`
}

// GetGuildWidget executes DISCORD_GET_GUILD_WIDGET (Get Guild Widget).
func (c *UserClient) GetGuildWidget(ctx context.Context, in UserGetGuildWidgetParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUserGetGuildWidget, in)
}

// UserGetGuildWidgetPNGParams holds input parameters for [UserClient.GetGuildWidgetPNG] (DISCORD_GET_GUILD_WIDGET_PNG).
type UserGetGuildWidgetPNGParams struct {
	// Style: Customizes the visual appearance of the widget image.
	Style string `json:"style,omitzero"`
	// GuildID: The unique identifier of the guild (snowflake ID).
	GuildID string `json:"guild_id"`
}

// GetGuildWidgetPNG executes DISCORD_GET_GUILD_WIDGET_PNG (Get Guild Widget PNG).
func (c *UserClient) GetGuildWidgetPNG(ctx context.Context, in UserGetGuildWidgetPNGParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUserGetGuildWidgetPNG, in)
}

// UserGetInviteParams holds input parameters for [UserClient.GetInvite] (DISCORD_GET_INVITE).
type UserGetInviteParams struct {
	// InviteCode: A single Discord invite code (e.g., "0vCdhLbwjZZTWZLD").
	InviteCode string `json:"invite_code"`
	// WithCounts: Whether to include approximate member and presence counts in the response (approximate_member_count and approximate_presence_count fields).
	WithCounts *bool `json:"with_counts,omitzero"`
	// WithExpiration: Whether to include the expiration date (expires_at field) in the response.
	WithExpiration *bool `json:"with_expiration,omitzero"`
	// GuildScheduledEventID: The ID of a guild scheduled event to include with the invite.
	GuildScheduledEventID string `json:"guild_scheduled_event_id,omitzero"`
}

// GetInvite executes DISCORD_GET_INVITE (Get Invite (Deprecated)).
//
// Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer [UserClient.ResolveInvite].
func (c *UserClient) GetInvite(ctx context.Context, in UserGetInviteParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.InviteCode) == "" {
		return ToolResult{}, nil, errors.New("discord: invite_code is required")
	}
	return c.execute(ctx, SlugUserGetInvite, in)
}

// UserGetMyGuildMemberParams holds input parameters for [UserClient.GetMyGuildMember] (DISCORD_GET_MY_GUILD_MEMBER).
type UserGetMyGuildMemberParams struct {
	// GuildID: The unique identifier (snowflake ID) of the Discord guild (server) from which to fetch the member object.
	GuildID string `json:"guild_id"`
}

// GetMyGuildMember executes DISCORD_GET_MY_GUILD_MEMBER (Get my guild member).
func (c *UserClient) GetMyGuildMember(ctx context.Context, in UserGetMyGuildMemberParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUserGetMyGuildMember, in)
}

// UserGetMyOAuth2AuthorizationParams holds input parameters for [UserClient.GetMyOAuth2Authorization] (DISCORD_GET_MY_OAUTH2_AUTHORIZATION).
type UserGetMyOAuth2AuthorizationParams struct {
}

// GetMyOAuth2Authorization executes DISCORD_GET_MY_OAUTH2_AUTHORIZATION (Get my OAuth2 authorization).
func (c *UserClient) GetMyOAuth2Authorization(ctx context.Context, in UserGetMyOAuth2AuthorizationParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserGetMyOAuth2Authorization, in)
}

// UserGetMyUserParams holds input parameters for [UserClient.GetMyUser] (DISCORD_GET_MY_USER).
type UserGetMyUserParams struct {
}

// GetMyUser executes DISCORD_GET_MY_USER (Get My User).
func (c *UserClient) GetMyUser(ctx context.Context, in UserGetMyUserParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserGetMyUser, in)
}

// UserGetOpenIDConnectUserInfoParams holds input parameters for [UserClient.GetOpenIDConnectUserInfo] (DISCORD_GET_OPENID_CONNECT_USERINFO).
type UserGetOpenIDConnectUserInfoParams struct {
}

// GetOpenIDConnectUserInfo executes DISCORD_GET_OPENID_CONNECT_USERINFO (Get OpenID Connect userinfo).
func (c *UserClient) GetOpenIDConnectUserInfo(ctx context.Context, in UserGetOpenIDConnectUserInfoParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserGetOpenIDConnectUserInfo, in)
}

// UserGetPublicKeysParams holds input parameters for [UserClient.GetPublicKeys] (DISCORD_GET_PUBLIC_KEYS).
type UserGetPublicKeysParams struct {
}

// GetPublicKeys executes DISCORD_GET_PUBLIC_KEYS (Get Public Keys).
func (c *UserClient) GetPublicKeys(ctx context.Context, in UserGetPublicKeysParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserGetPublicKeys, in)
}

// UserGetSKUSubscriptionParams holds input parameters for [UserClient.GetSKUSubscription] (DISCORD_GET_SKU_SUBSCRIPTION).
type UserGetSKUSubscriptionParams struct {
	// SkuID: The ID of the SKU the subscription belongs to.
	SkuID string `json:"sku_id"`
	// SubscriptionID: The ID of the subscription to retrieve.
	SubscriptionID string `json:"subscription_id"`
}

// GetSKUSubscription executes DISCORD_GET_SKU_SUBSCRIPTION (Get SKU Subscription).
func (c *UserClient) GetSKUSubscription(ctx context.Context, in UserGetSKUSubscriptionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SkuID) == "" {
		return ToolResult{}, nil, errors.New("discord: sku_id is required")
	}
	if strings.TrimSpace(in.SubscriptionID) == "" {
		return ToolResult{}, nil, errors.New("discord: subscription_id is required")
	}
	return c.execute(ctx, SlugUserGetSKUSubscription, in)
}

// UserGetUserParams holds input parameters for [UserClient.GetUser] (DISCORD_GET_USER).
type UserGetUserParams struct {
	// UserID: The ID of the user to retrieve.
	UserID string `json:"user_id"`
}

// GetUser executes DISCORD_GET_USER (Get User).
func (c *UserClient) GetUser(ctx context.Context, in UserGetUserParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.UserID) == "" {
		return ToolResult{}, nil, errors.New("discord: user_id is required")
	}
	return c.execute(ctx, SlugUserGetUser, in)
}

// UserGetUserApplicationRoleConnectionParams holds input parameters for [UserClient.GetUserApplicationRoleConnection] (DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION).
type UserGetUserApplicationRoleConnectionParams struct {
	// ApplicationID: The unique identifier (snowflake ID) of the application to get the role connection for.
	ApplicationID string `json:"application_id"`
}

// GetUserApplicationRoleConnection executes DISCORD_GET_USER_APPLICATION_ROLE_CONNECTION (Get User Application Role Connection).
func (c *UserClient) GetUserApplicationRoleConnection(ctx context.Context, in UserGetUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUserGetUserApplicationRoleConnection, in)
}

// UserInviteResolveParams holds input parameters for [UserClient.InviteResolve] (DISCORD_INVITE_RESOLVE).
type UserInviteResolveParams struct {
	// Code: The invite code to resolve (e.g., "discord-api" for vanity URLs, "abc123xyz" for regular invite codes, or a full URL like...
	Code string `json:"code"`
	// WithCounts: Whether to include approximate member counts (approximate_member_count and approximate_presence_count) in the response.
	WithCounts *bool `json:"with_counts,omitzero"`
	// WithExpiration: Whether to include the expiration date (expires_at) in the response.
	WithExpiration *bool `json:"with_expiration,omitzero"`
	// GuildScheduledEventID: The guild scheduled event ID to include with the invite.
	GuildScheduledEventID string `json:"guild_scheduled_event_id,omitzero"`
}

// InviteResolve executes DISCORD_INVITE_RESOLVE (Resolve Invite).
func (c *UserClient) InviteResolve(ctx context.Context, in UserInviteResolveParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.Code) == "" {
		return ToolResult{}, nil, errors.New("discord: code is required")
	}
	return c.execute(ctx, SlugUserInviteResolve, in)
}

// UserLeaveGuildParams holds input parameters for [UserClient.LeaveGuild] (DISCORD_LEAVE_GUILD).
type UserLeaveGuildParams struct {
	// GuildID: The unique identifier (snowflake ID) of the guild to leave.
	GuildID string `json:"guild_id"`
}

// LeaveGuild executes DISCORD_LEAVE_GUILD (Leave Guild (Deprecated)).
//
// This action cannot be undone and is never retried automatically. If it
// returns [composio.ErrWriteResponseUnreadable], check whether the action
// succeeded before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer [UserClient.BotClient.LeaveGuild].
func (c *UserClient) LeaveGuild(ctx context.Context, in UserLeaveGuildParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.GuildID) == "" {
		return ToolResult{}, nil, errors.New("discord: guild_id is required")
	}
	return c.execute(ctx, SlugUserLeaveGuild, in)
}

// UserListMyConnectionsParams holds input parameters for [UserClient.ListMyConnections] (DISCORD_LIST_MY_CONNECTIONS).
type UserListMyConnectionsParams struct {
}

// ListMyConnections executes DISCORD_LIST_MY_CONNECTIONS (List My Connections).
func (c *UserClient) ListMyConnections(ctx context.Context, in UserListMyConnectionsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserListMyConnections, in)
}

// UserListMyGuildsParams holds input parameters for [UserClient.ListMyGuilds] (DISCORD_LIST_MY_GUILDS).
type UserListMyGuildsParams struct {
	// After: Get guilds after this guild ID.
	After string `json:"after,omitzero"`
	// Limit: Max number of guilds to return (1-200, default 200).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Get guilds before this guild ID.
	Before string `json:"before,omitzero"`
	// WithCounts: Include approximate member and presence counts for each guild.
	WithCounts *bool `json:"with_counts,omitzero"`
}

// ListMyGuilds executes DISCORD_LIST_MY_GUILDS (List My Guilds).
func (c *UserClient) ListMyGuilds(ctx context.Context, in UserListMyGuildsParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserListMyGuilds, in)
}

// UserListSKUSubscriptionsParams holds input parameters for [UserClient.ListSKUSubscriptions] (DISCORD_LIST_SKU_SUBSCRIPTIONS).
type UserListSKUSubscriptionsParams struct {
	// After: Retrieve subscriptions after this subscription ID for forward pagination.
	After string `json:"after,omitzero"`
	// Limit: Maximum number of subscriptions to return (1-100, default 100).
	Limit *int64 `json:"limit,omitzero"`
	// Before: Retrieve subscriptions before this subscription ID for backward pagination.
	Before string `json:"before,omitzero"`
	// SkuID: The ID of the SKU to list subscriptions for.
	SkuID string `json:"sku_id"`
	// UserID: The user ID to filter subscriptions for.
	UserID string `json:"user_id,omitzero"`
}

// ListSKUSubscriptions executes DISCORD_LIST_SKU_SUBSCRIPTIONS (List SKU Subscriptions).
func (c *UserClient) ListSKUSubscriptions(ctx context.Context, in UserListSKUSubscriptionsParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.SkuID) == "" {
		return ToolResult{}, nil, errors.New("discord: sku_id is required")
	}
	return c.execute(ctx, SlugUserListSKUSubscriptions, in)
}

// UserListStickerPacksParams holds input parameters for [UserClient.ListStickerPacks] (DISCORD_LIST_STICKER_PACKS).
type UserListStickerPacksParams struct {
}

// ListStickerPacks executes DISCORD_LIST_STICKER_PACKS (List Sticker Packs).
func (c *UserClient) ListStickerPacks(ctx context.Context, in UserListStickerPacksParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserListStickerPacks, in)
}

// UserModifyCurrentUserParams holds input parameters for [UserClient.ModifyCurrentUser] (DISCORD_MODIFY_CURRENT_USER).
type UserModifyCurrentUserParams struct {
	// Avatar: New avatar as a base64-encoded image data URI (e.g., 'data:image/png;base64,...').
	Avatar string `json:"avatar,omitzero"`
	// Username: New username for the user.
	Username string `json:"username,omitzero"`
	// RemoveAvatar: Set to true to remove the user's avatar (sends null to Discord API).
	RemoveAvatar *bool `json:"remove_avatar,omitzero"`
}

// ModifyCurrentUser executes DISCORD_MODIFY_CURRENT_USER (Modify Current User (Deprecated)).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
//
// Deprecated: Marked deprecated in the Composio Discord toolkit documentation. Prefer [UserClient.BotClient.UpdateMyUser].
func (c *UserClient) ModifyCurrentUser(ctx context.Context, in UserModifyCurrentUserParams) (ToolResult, *composio.Response, error) {
	return c.execute(ctx, SlugUserModifyCurrentUser, in)
}

// UserUpdateUserApplicationRoleConnectionParams holds input parameters for [UserClient.UpdateUserApplicationRoleConnection] (DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION).
type UserUpdateUserApplicationRoleConnectionParams struct {
	// Metadata: Object mapping application role connection metadata keys to their string-ified values.
	Metadata json.RawMessage `json:"metadata,omitzero"`
	// PlatformName: The vanity name of the platform a bot has connected (max 50 characters).
	PlatformName string `json:"platform_name,omitzero"`
	// ApplicationID: The unique identifier (snowflake ID) of the application to update the role connection for.
	ApplicationID string `json:"application_id"`
	// PlatformUsername: The username on the platform a bot has connected (max 100 characters).
	PlatformUsername string `json:"platform_username,omitzero"`
}

// UpdateUserApplicationRoleConnection executes DISCORD_UPDATE_USER_APPLICATION_ROLE_CONNECTION (Update User Application Role Connection).
//
// This write operation is never retried automatically. If it returns
// [composio.ErrWriteResponseUnreadable], check whether the action succeeded
// before retrying.
func (c *UserClient) UpdateUserApplicationRoleConnection(ctx context.Context, in UserUpdateUserApplicationRoleConnectionParams) (ToolResult, *composio.Response, error) {
	if strings.TrimSpace(in.ApplicationID) == "" {
		return ToolResult{}, nil, errors.New("discord: application_id is required")
	}
	return c.execute(ctx, SlugUserUpdateUserApplicationRoleConnection, in)
}
