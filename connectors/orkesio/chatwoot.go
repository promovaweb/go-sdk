package orkesio

import (
	"context"
	"encoding/json"
	"net/http"
)

// ChatwootService manages the native Chatwoot integration for an inbox.
type ChatwootService struct {
	// client is the parent HTTP client.
	client *Client
}

// ChatwootIntegrationStatus describes the runtime health of the Chatwoot
// integration returned on [ChatwootConfig].
type ChatwootIntegrationStatus struct {
	// Status is the overall check state ("ok", "warning", "error", "timeout", or "disabled").
	Status string `json:"status,omitempty"`
	// ConnectionOK reports whether the Chatwoot server is reachable.
	ConnectionOK bool `json:"connection_ok,omitempty"`
	// CredentialsOK reports whether the Chatwoot API credentials are valid.
	CredentialsOK bool `json:"credentials_ok,omitempty"`
	// ChatwootInboxExists reports whether the configured Chatwoot inbox exists.
	ChatwootInboxExists bool `json:"chatwoot_inbox_exists,omitempty"`
	// ChatwootInboxName is the Chatwoot inbox name observed on the remote server.
	ChatwootInboxName string `json:"chatwoot_inbox_name,omitempty"`
	// WebhookConfigured reports whether the Chatwoot webhook is configured.
	WebhookConfigured bool `json:"webhook_configured,omitempty"`
	// WebhookURL is the currently configured Chatwoot webhook URL.
	WebhookURL string `json:"webhook_url,omitempty"`
	// ExpectedWebhookURL is the webhook URL Orkesio expects on Chatwoot.
	ExpectedWebhookURL string `json:"expected_webhook_url,omitempty"`
	// ErrorMessage holds the error returned during health check, when any.
	ErrorMessage string `json:"error_message,omitempty"`
	// Details lists diagnostic messages from the integration check.
	Details []string `json:"details,omitempty"`
	// Message is a human-readable health summary.
	Message string `json:"message,omitempty"`
}

// ChatwootConfig represents the Chatwoot integration configuration
// (GET/PUT /integrations/chatwoot).
type ChatwootConfig struct {
	// Enabled reports whether the Chatwoot integration is active.
	Enabled bool `json:"enabled"`
	// URL is the base URL of the Chatwoot instance.
	URL string `json:"url,omitempty"`
	// AccountID is the Chatwoot account identifier.
	AccountID int `json:"account_id,omitempty"`
	// ChatwootInboxID is the Chatwoot inbox identifier.
	ChatwootInboxID int `json:"chatwoot_inbox_id,omitempty"`
	// AccessToken is the Chatwoot API token (masked for non-owner tokens).
	AccessToken Secret `json:"access_token,omitzero"`
	// IgnoreGroups skips syncing group conversations when true.
	IgnoreGroups bool `json:"ignore_groups,omitempty"`
	// SignMessages prefixes outgoing messages with the agent name when true.
	SignMessages bool `json:"sign_messages,omitempty"`
	// CreateNewConversation opens a new conversation when previous is resolved.
	CreateNewConversation bool `json:"create_new_conversation,omitempty"`
	// ChatwootInboxName is the Chatwoot inbox name.
	ChatwootInboxName string `json:"chatwoot_inbox_name,omitempty"`
	// IntegrationStatus holds runtime Chatwoot integration health details.
	IntegrationStatus *ChatwootIntegrationStatus `json:"integration_status,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [ChatwootConfig] fields and preserves unknown JSON keys in Extra.
func (c *ChatwootConfig) UnmarshalJSON(data []byte) error {
	type alias ChatwootConfig
	return unmarshalWithExtra(data, (*alias)(c), &c.Extra)
}

// MarshalJSON encodes known [ChatwootConfig] fields merged with unknown fields preserved in Extra.
func (c ChatwootConfig) MarshalJSON() ([]byte, error) {
	type alias ChatwootConfig
	return marshalWithExtra(alias(c), c.Extra)
}

// Get returns the current Chatwoot integration configuration
// (GET /integrations/chatwoot).
func (s *ChatwootService) Get(ctx context.Context) (ChatwootConfig, *Response, error) {
	var out ChatwootConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"integrations", "chatwoot"},
		auth:         authInbox,
	}, &out)
	return out, resp, err
}

// chatwootConfigPayload is the wire JSON body for PUT /integrations/chatwoot,
// revealing [ChatwootConfig.AccessToken] only when sending the HTTP request.
type chatwootConfigPayload struct {
	// Enabled reports whether the Chatwoot integration is active.
	Enabled bool `json:"enabled"`
	// URL is the base URL of the Chatwoot instance.
	URL string `json:"url,omitempty"`
	// AccountID is the Chatwoot account identifier.
	AccountID int `json:"account_id,omitempty"`
	// ChatwootInboxID is the Chatwoot inbox identifier.
	ChatwootInboxID int `json:"chatwoot_inbox_id,omitempty"`
	// AccessToken is the revealed Chatwoot API token.
	AccessToken string `json:"access_token,omitempty"`
	// IgnoreGroups skips syncing group conversations when true.
	IgnoreGroups bool `json:"ignore_groups,omitempty"`
	// SignMessages prefixes outgoing messages with the agent name when true.
	SignMessages bool `json:"sign_messages,omitempty"`
	// CreateNewConversation opens a new conversation when previous is resolved.
	CreateNewConversation bool `json:"create_new_conversation,omitempty"`
	// ChatwootInboxName is the Chatwoot inbox name.
	ChatwootInboxName string `json:"chatwoot_inbox_name,omitempty"`
}

// Update replaces the Chatwoot integration configuration
// (PUT /integrations/chatwoot). This operation is never retried automatically.
func (s *ChatwootService) Update(ctx context.Context, cfg ChatwootConfig) (ChatwootConfig, *Response, error) {
	rawToken := cfg.AccessToken.Reveal()
	payload := chatwootConfigPayload{
		Enabled:               cfg.Enabled,
		URL:                   cfg.URL,
		AccountID:             cfg.AccountID,
		ChatwootInboxID:       cfg.ChatwootInboxID,
		AccessToken:           rawToken,
		IgnoreGroups:          cfg.IgnoreGroups,
		SignMessages:          cfg.SignMessages,
		CreateNewConversation: cfg.CreateNewConversation,
		ChatwootInboxName:     cfg.ChatwootInboxName,
	}
	var secrets []string
	if rawToken != "" {
		secrets = []string{rawToken}
	}
	var out ChatwootConfig
	resp, err := s.client.do(ctx, requestOptions{
		method:       http.MethodPut,
		pathSegments: []string{"integrations", "chatwoot"},
		body:         payload,
		auth:         authInbox,
		secrets:      secrets,
	}, &out)
	return out, resp, err
}
