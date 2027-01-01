package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// IntegrationsService handles Application API integration app and hook
// endpoints (/api/v1/accounts/{account_id}/integrations/...).
type IntegrationsService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// IntegrationApp represents an available Chatwoot integration application.
type IntegrationApp struct {
	// ID is the integration app slug (for example, "slack", "dialogflow").
	ID string `json:"id"`
	// Name is the human-readable integration name.
	Name string `json:"name"`
	// Description summarizes the integration.
	Description string `json:"description,omitempty"`
	// HookType indicates whether the hook is account-scoped or inbox-scoped.
	HookType string `json:"hook_type,omitempty"`
	// Enabled reports whether the integration is enabled for the account.
	Enabled bool `json:"enabled"`
	// AllowMultipleHooks reports whether multiple hooks can be configured for this app.
	AllowMultipleHooks bool `json:"allow_multiple_hooks,omitempty"`
	// Hooks lists configured hooks for this integration.
	Hooks []IntegrationHook `json:"hooks,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [IntegrationApp] fields and preserves unknown JSON keys in Extra.
func (i *IntegrationApp) UnmarshalJSON(data []byte) error {
	type alias IntegrationApp
	return unmarshalWithExtra(data, (*alias)(i), &i.Extra)
}

// MarshalJSON encodes known [IntegrationApp] fields merged with unknown fields preserved in Extra.
func (i IntegrationApp) MarshalJSON() ([]byte, error) {
	type alias IntegrationApp
	return marshalWithExtra(alias(i), i.Extra)
}

// IntegrationHook represents a configured integration hook instance.
type IntegrationHook struct {
	// ID is the hook identifier.
	ID int64 `json:"id"`
	// AppID is the parent integration app slug.
	AppID string `json:"app_id,omitempty"`
	// InboxID is the inbox ID for inbox-scoped hooks.
	InboxID *int64 `json:"inbox_id,omitempty"`
	// AccountID is the owning account identifier.
	AccountID int64 `json:"account_id,omitempty"`
	// Status reports whether the hook is enabled or disabled.
	Status any `json:"status,omitempty"`
	// HookType is "account" or "inbox".
	HookType string `json:"hook_type,omitempty"`
	// Settings holds raw integration-specific settings.
	Settings json.RawMessage `json:"settings,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [IntegrationHook] fields and preserves unknown JSON keys in Extra.
func (i *IntegrationHook) UnmarshalJSON(data []byte) error {
	type alias IntegrationHook
	return unmarshalWithExtra(data, (*alias)(i), &i.Extra)
}

// MarshalJSON encodes known [IntegrationHook] fields merged with unknown fields preserved in Extra.
func (i IntegrationHook) MarshalJSON() ([]byte, error) {
	type alias IntegrationHook
	return marshalWithExtra(alias(i), i.Extra)
}

// IntegrationHookCreate holds input fields for [IntegrationsService.CreateHook].
type IntegrationHookCreate struct {
	// AppID is the integration app identifier (for example, "dialogflow").
	AppID string `json:"app_id"`
	// InboxID is required for inbox-scoped integration apps.
	InboxID *int64 `json:"inbox_id,omitempty"`
	// Status optionally enables or disables the hook on creation.
	Status *bool `json:"status,omitempty"`
	// Settings holds integration-specific configuration fields.
	Settings map[string]any `json:"settings"`
}

// IntegrationHookUpdate holds partial update fields for [IntegrationsService.UpdateHook].
type IntegrationHookUpdate struct {
	// Status optionally enables or disables the hook.
	Status *bool `json:"status,omitempty"`
	// Settings updates integration-specific configuration fields.
	Settings map[string]any `json:"settings"`
}

// ListApps lists all available integration apps and their hooks
// (GET /api/v1/accounts/{account_id}/integrations/apps).
func (s *IntegrationsService) ListApps(ctx context.Context, accountID int64) ([]IntegrationApp, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var env struct {
		// Payload holds the list of integration apps.
		Payload []IntegrationApp `json:"payload"`
	}
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "integrations", "apps"},
	}, &env)
	if err != nil {
		return nil, resp, err
	}
	return env.Payload, resp, nil
}

// CreateHook creates a new integration hook
// (POST /api/v1/accounts/{account_id}/integrations/hooks).
// This write operation is never retried automatically on failure.
func (s *IntegrationsService) CreateHook(ctx context.Context, accountID int64, in IntegrationHookCreate) (IntegrationHook, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return IntegrationHook{}, nil, err
	}
	var out IntegrationHook
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "integrations", "hooks"},
		body:         in,
	}, &out)
	if err != nil {
		return IntegrationHook{}, resp, err
	}
	return out, resp, nil
}

// UpdateHook modifies hookID
// (PATCH /api/v1/accounts/{account_id}/integrations/hooks/{hook_id}).
// This write operation is never retried automatically on failure.
func (s *IntegrationsService) UpdateHook(ctx context.Context, accountID, hookID int64, in IntegrationHookUpdate) (IntegrationHook, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return IntegrationHook{}, nil, err
	}
	idSeg, err := formatID("hook_id", hookID)
	if err != nil {
		return IntegrationHook{}, nil, err
	}
	var out IntegrationHook
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "integrations", "hooks", idSeg},
		body:         in,
	}, &out)
	if err != nil {
		return IntegrationHook{}, resp, err
	}
	return out, resp, nil
}

// DeleteHook removes hookID
// (DELETE /api/v1/accounts/{account_id}/integrations/hooks/{hook_id}).
// WARNING: This destructive operation deletes the integration hook and is never
// retried automatically on failure.
func (s *IntegrationsService) DeleteHook(ctx context.Context, accountID, hookID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	idSeg, err := formatID("hook_id", hookID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"api", "v1", "accounts", accSeg, "integrations", "hooks", idSeg},
	}, nil)
}
