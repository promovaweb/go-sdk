package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// AccountAgentBotsService handles account-scoped Agent Bot endpoints
// (/api/v1/accounts/{account_id}/agent_bots).
type AccountAgentBotsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// AgentBot represents a Chatwoot Agent Bot returned by either the Application
// API or the Platform API.
type AgentBot struct {
	// ID is the agent bot identifier.
	ID int64 `json:"id"`
	// Name is the bot display name.
	Name string `json:"name"`
	// Description explains what the bot does.
	Description string `json:"description,omitempty"`
	// OutgoingURL is the webhook URL that receives bot events.
	OutgoingURL string `json:"outgoing_url,omitempty"`
	// AccountID is the owning account ID for account-scoped bots.
	AccountID *int64 `json:"account_id,omitempty"`
	// AccessToken is the bot API token when returned by the server.
	AccessToken Secret `json:"access_token,omitzero"`
	// BotType identifies the bot implementation type.
	BotType string `json:"bot_type,omitempty"`
	// BotConfig holds optional bot-specific configuration.
	BotConfig map[string]any `json:"bot_config,omitempty"`
	// Thumbnail is the bot avatar image URL.
	Thumbnail string `json:"thumbnail,omitempty"`
	// SystemBot reports whether this is a system-managed agent bot.
	SystemBot bool `json:"system_bot,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [AgentBot] fields and preserves unknown JSON keys in Extra.
func (a *AgentBot) UnmarshalJSON(data []byte) error {
	type alias AgentBot
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON encodes known [AgentBot] fields merged with unknown fields preserved in Extra.
func (a AgentBot) MarshalJSON() ([]byte, error) {
	type alias AgentBot
	return marshalWithExtra(alias(a), a.Extra)
}

// AgentBotCreate holds input fields for creating an Agent Bot.
type AgentBotCreate struct {
	// Name is the bot display name.
	Name string `json:"name"`
	// Description describes the bot.
	Description *string `json:"description,omitempty"`
	// OutgoingURL is the webhook URL called by Chatwoot for bot events.
	OutgoingURL *string `json:"outgoing_url,omitempty"`
	// Avatar sets an optional avatar payload.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL sets an optional avatar image URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// BotType specifies the bot implementation type.
	BotType *string `json:"bot_type,omitempty"`
	// BotConfig configures bot-specific settings.
	BotConfig map[string]any `json:"bot_config,omitempty"`
	// AccountID optionally binds the bot to an account (Platform API).
	AccountID *int64 `json:"account_id,omitempty"`
}

// AgentBotUpdate holds partial update fields for updating an Agent Bot.
type AgentBotUpdate struct {
	// Name updates the bot display name.
	Name *string `json:"name,omitempty"`
	// Description updates the bot description.
	Description *string `json:"description,omitempty"`
	// OutgoingURL updates the webhook URL.
	OutgoingURL *string `json:"outgoing_url,omitempty"`
	// Avatar updates the bot avatar payload.
	Avatar *string `json:"avatar,omitempty"`
	// AvatarURL updates the bot avatar URL.
	AvatarURL *string `json:"avatar_url,omitempty"`
	// BotType updates the bot implementation type.
	BotType *string `json:"bot_type,omitempty"`
	// BotConfig updates bot-specific settings.
	BotConfig map[string]any `json:"bot_config,omitempty"`
	// AccountID updates the bound account identifier (Platform API).
	AccountID *int64 `json:"account_id,omitempty"`
}

// List lists all account-scoped agent bots
// (GET /api/v1/accounts/{account_id}/agent_bots).
func (s *AccountAgentBotsService) List(ctx context.Context, accountID int64) ([]AgentBot, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agent_bots"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates an account-scoped agent bot
// (POST /api/v1/accounts/{account_id}/agent_bots).
// This write operation is never retried automatically on failure.
func (s *AccountAgentBotsService) Create(ctx context.Context, accountID int64, in AgentBotCreate) (AgentBot, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return AgentBot{}, nil, err
	}
	var out AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agent_bots"},
		body:         in,
	}, &out)
	if err != nil {
		return AgentBot{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves botID (GET /api/v1/accounts/{account_id}/agent_bots/{id}).
func (s *AccountAgentBotsService) Get(ctx context.Context, accountID, botID int64) (AgentBot, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return AgentBot{}, nil, err
	}
	idSeg, err := formatID("bot_id", botID)
	if err != nil {
		return AgentBot{}, nil, err
	}
	var out AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agent_bots", idSeg},
	}, &out)
	if err != nil {
		return AgentBot{}, resp, err
	}
	return out, resp, nil
}

// Update modifies botID (PATCH /api/v1/accounts/{account_id}/agent_bots/{id}).
// This write operation is never retried automatically on failure.
func (s *AccountAgentBotsService) Update(ctx context.Context, accountID, botID int64, in AgentBotUpdate) (AgentBot, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return AgentBot{}, nil, err
	}
	idSeg, err := formatID("bot_id", botID)
	if err != nil {
		return AgentBot{}, nil, err
	}
	var out AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agent_bots", idSeg},
		body:         in,
	}, &out)
	if err != nil {
		return AgentBot{}, resp, err
	}
	return out, resp, nil
}

// Delete removes botID (DELETE /api/v1/accounts/{account_id}/agent_bots/{id}).
// WARNING: This destructive operation permanently removes the agent bot and is
// never retried automatically on failure.
func (s *AccountAgentBotsService) Delete(ctx context.Context, accountID, botID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("bot_id", botID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "agent_bots", idSeg},
	}, nil)
}
