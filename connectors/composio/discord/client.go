package discord

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	composio "github.com/promovaweb/go-sdk/connectors/composio"
)

// DefaultBotVersion is the pinned Composio Discord Bot ("discordbot") toolkit
// version used by [NewBotClient] when [WithBotVersion] is not supplied.
const DefaultBotVersion = "20261116_00"

// DefaultUserVersion is the pinned Composio Discord user OAuth2 ("discord")
// toolkit version used by [NewUserClient] when [WithUserVersion] is not
// supplied.
const DefaultUserVersion = "20261116_00"

// ToolResult holds the structured output returned by a Composio Discord or
// Discord Bot tool execution. Its [ToolResult.String] and [ToolResult.GoString]
// methods omit raw payloads so secrets (such as webhook tokens) returned in
// Data are never printed accidentally.
type ToolResult struct {
	// LogID is the Composio execution log identifier.
	LogID string
	// Data holds the raw JSON data returned by the tool.
	Data json.RawMessage
	// SessionInfo holds any session metadata returned alongside the execution.
	SessionInfo json.RawMessage
}

// String implements [fmt.Stringer] without printing raw payload bytes.
func (r ToolResult) String() string {
	return fmt.Sprintf("ToolResult{LogID:%q, DataBytes:%d}", r.LogID, len(r.Data))
}

// GoString implements [fmt.GoStringer] without printing raw payload bytes.
func (r ToolResult) GoString() string {
	return fmt.Sprintf("discord.ToolResult{LogID:%q, Data:%s}", r.LogID, redactedPlaceholder)
}

// Decode unmarshals r.Data (handling both JSON objects/arrays and JSON-encoded
// strings) into dst.
func (r ToolResult) Decode(dst any) error {
	raw := unwrapToolData(r.Data)
	if len(raw) == 0 {
		return errors.New("discord: empty tool result data")
	}
	return json.Unmarshal(raw, dst)
}

// unwrapToolData returns data directly when it is already a JSON object/array,
// or unquotes it when the Composio API returned JSON serialized inside a JSON
// string.
func unwrapToolData(data json.RawMessage) json.RawMessage {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil
	}
	if trimmed[0] == '"' {
		var inner string
		if err := json.Unmarshal(trimmed, &inner); err == nil {
			innerBytes := bytes.TrimSpace([]byte(inner))
			if len(innerBytes) > 0 && (innerBytes[0] == '{' || innerBytes[0] == '[') {
				return json.RawMessage(innerBytes)
			}
		}
	}
	return trimmed
}

// BotOption configures a [*BotClient] created by [NewBotClient].
type BotOption func(*BotClient) error

// WithBotVersion overrides the pinned Composio "discordbot" toolkit version
// (default [DefaultBotVersion]).
func WithBotVersion(version string) BotOption {
	return func(c *BotClient) error {
		if strings.TrimSpace(version) == "" {
			return errors.New("discord: bot version must not be empty")
		}
		c.version = strings.TrimSpace(version)
		return nil
	}
}

// WithBotConnectedAccountID sets the default Composio connected account ID
// (for example, "ca_...") sent with every "discordbot" tool execution.
func WithBotConnectedAccountID(id string) BotOption {
	return func(c *BotClient) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("discord: bot connected account id must not be empty")
		}
		c.connectedAccountID = strings.TrimSpace(id)
		return nil
	}
}

// WithBotUserID sets the default Composio end-user ID sent with every
// "discordbot" tool execution.
func WithBotUserID(id string) BotOption {
	return func(c *BotClient) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("discord: bot user id must not be empty")
		}
		c.userID = strings.TrimSpace(id)
		return nil
	}
}

// BotClient executes typed actions from the Composio "discordbot" toolkit
// (169 tools, operating as a Bot installed in a Discord server) through a
// parent [*composio.Client]. It is safe for concurrent use.
type BotClient struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned "discordbot" toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID for the bot.
	connectedAccountID string
	// userID is the optional default Composio user ID for the bot connection.
	userID string
	// now returns the current UTC time; overridable in tests.
	now func() time.Time
}

// NewBotClient constructs a typed Discord Bot [*BotClient] backed by base.
func NewBotClient(base *composio.Client, opts ...BotOption) (*BotClient, error) {
	if base == nil {
		return nil, errors.New("discord: composio client must not be nil")
	}
	c := &BotClient{
		composio: base,
		version:  DefaultBotVersion,
		now:      time.Now,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("discord: bot option must not be nil")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Version returns the active pinned "discordbot" toolkit version.
func (c *BotClient) Version() string {
	return c.version
}

// execute marshals args and invokes slug through [composio.ToolsService.Execute].
func (c *BotClient) execute(ctx context.Context, slug string, args any) (ToolResult, *composio.Response, error) {
	return executeTool(ctx, c.composio, slug, args, c.connectedAccountID, c.userID, c.version)
}

// UserOption configures a [*UserClient] created by [NewUserClient].
type UserOption func(*UserClient) error

// WithUserVersion overrides the pinned Composio "discord" user OAuth2 toolkit
// version (default [DefaultUserVersion]).
func WithUserVersion(version string) UserOption {
	return func(c *UserClient) error {
		if strings.TrimSpace(version) == "" {
			return errors.New("discord: user version must not be empty")
		}
		c.version = strings.TrimSpace(version)
		return nil
	}
}

// WithUserConnectedAccountID sets the default Composio connected account ID
// (for example, "ca_...") sent with every "discord" user OAuth2 tool execution.
func WithUserConnectedAccountID(id string) UserOption {
	return func(c *UserClient) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("discord: user connected account id must not be empty")
		}
		c.connectedAccountID = strings.TrimSpace(id)
		return nil
	}
}

// WithUserUserID sets the default Composio end-user ID sent with every
// "discord" user OAuth2 tool execution.
func WithUserUserID(id string) UserOption {
	return func(c *UserClient) error {
		if strings.TrimSpace(id) == "" {
			return errors.New("discord: user id must not be empty")
		}
		c.userID = strings.TrimSpace(id)
		return nil
	}
}

// UserClient executes typed actions from the Composio "discord" toolkit
// (28 tools, operating as the authenticated Discord user via OAuth2) through a
// parent [*composio.Client]. It is safe for concurrent use.
type UserClient struct {
	// composio is the underlying Platform API v3.1 client.
	composio *composio.Client
	// version is the pinned "discord" toolkit version.
	version string
	// connectedAccountID is the optional default connected account ID for the user.
	connectedAccountID string
	// userID is the optional default Composio user ID for the user connection.
	userID string
}

// NewUserClient constructs a typed Discord OAuth2 [*UserClient] backed by base.
func NewUserClient(base *composio.Client, opts ...UserOption) (*UserClient, error) {
	if base == nil {
		return nil, errors.New("discord: composio client must not be nil")
	}
	c := &UserClient{
		composio: base,
		version:  DefaultUserVersion,
	}
	for _, opt := range opts {
		if opt == nil {
			return nil, errors.New("discord: user option must not be nil")
		}
		if err := opt(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Version returns the active pinned "discord" toolkit version.
func (c *UserClient) Version() string {
	return c.version
}

// execute marshals args and invokes slug through [composio.ToolsService.Execute].
func (c *UserClient) execute(ctx context.Context, slug string, args any) (ToolResult, *composio.Response, error) {
	return executeTool(ctx, c.composio, slug, args, c.connectedAccountID, c.userID, c.version)
}

// webhookTokenReturningSlugs lists direct webhook-management tools whose
// documented purpose is returning webhook configuration objects (including the
// webhook token). All other tools scrub webhook tokens from returned Data too.
var webhookTokenReturningSlugs = map[string]struct{}{
	SlugCreateWebhook:        {},
	SlugGetWebhook:           {},
	SlugGetWebhookByToken:    {},
	SlugGetGuildWebhooks:     {},
	SlugListChannelWebhooks:  {},
	SlugUpdateWebhook:        {},
	SlugUpdateWebhookByToken: {},
}

// executeTool encodes args and executes slug against the Composio Tools API.
func executeTool(ctx context.Context, base *composio.Client, slug string, args any, connectedAccountID, userID, version string) (ToolResult, *composio.Response, error) {
	rawArgs, err := json.Marshal(args)
	if err != nil {
		return ToolResult{}, nil, fmt.Errorf("discord: encode %s arguments: %w", slug, err)
	}
	secrets := extractWebhookSecretsFromArgs(rawArgs)
	req := composio.ToolExecuteRequest{
		Arguments:          rawArgs,
		ConnectedAccountID: connectedAccountID,
		UserID:             userID,
		Version:            version,
	}
	execResp, resp, err := base.Tools.Execute(ctx, slug, req)
	if err != nil {
		cleanRes := ToolResult{
			LogID:       redactWebhookSecrets(execResp.LogID, secrets...),
			Data:        redactJSONRaw(execResp.Data, secrets...),
			SessionInfo: redactJSONRaw(execResp.SessionInfo, secrets...),
		}
		return cleanRes, resp, scrubErrorSecrets(classifyError(err), secrets...)
	}
	data := execResp.Data
	if _, keepToken := webhookTokenReturningSlugs[slug]; !keepToken {
		data = redactJSONRaw(data, secrets...)
	}
	return ToolResult{
		LogID:       redactWebhookSecrets(execResp.LogID, secrets...),
		Data:        data,
		SessionInfo: redactJSONRaw(execResp.SessionInfo, secrets...),
	}, resp, nil
}
