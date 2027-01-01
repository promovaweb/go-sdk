package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// AccountService handles Application API account endpoints
// (/api/v1/accounts/{account_id}).
type AccountService struct {
	// transport executes authenticated Application API HTTP requests.
	transport *transport
}

// AccountSettings represents structured auto-resolve settings on an [Account].
type AccountSettings struct {
	// AutoResolveAfter is the auto-resolve inactivity duration in minutes.
	AutoResolveAfter *int `json:"auto_resolve_after,omitempty"`
	// AutoResolveIgnoreWaiting skips auto-resolve for waiting conversations when true.
	AutoResolveIgnoreWaiting bool `json:"auto_resolve_ignore_waiting,omitempty"`
	// AutoResolveMessage is the message sent when auto-resolving a conversation.
	AutoResolveMessage string `json:"auto_resolve_message,omitempty"`
}

// AccountCustomAttributes represents structured custom attributes returned on
// an [Account].
type AccountCustomAttributes struct {
	// CompanySize is the reported company size bracket.
	CompanySize string `json:"company_size,omitempty"`
	// Industry is the account industry category.
	Industry string `json:"industry,omitempty"`
	// Logo is the account logo URL.
	Logo string `json:"logo,omitempty"`
	// MarkedForDeletionAt is when the account was scheduled for deletion.
	MarkedForDeletionAt Timestamp `json:"marked_for_deletion_at,omitzero"`
	// MarkedForDeletionReason is the reason recorded for scheduled deletion.
	MarkedForDeletionReason string `json:"marked_for_deletion_reason,omitempty"`
	// OnboardingStep is the current onboarding step name.
	OnboardingStep string `json:"onboarding_step,omitempty"`
	// PlanName is the subscription plan name when present.
	PlanName string `json:"plan_name,omitempty"`
	// SubscribedQuantity is the subscribed seat or unit quantity when present.
	SubscribedQuantity *int `json:"subscribed_quantity,omitempty"`
	// SubscriptionEndsOn is the subscription end date string when present.
	SubscriptionEndsOn string `json:"subscription_ends_on,omitempty"`
	// SubscriptionStatus is the subscription lifecycle status when present.
	SubscriptionStatus string `json:"subscription_status,omitempty"`
	// Timezone is the account timezone identifier.
	Timezone string `json:"timezone,omitempty"`
}

// Account represents a Chatwoot account returned by the Application API.
type Account struct {
	// ID is the account identifier.
	ID int64 `json:"id"`
	// Name is the account name.
	Name string `json:"name"`
	// Locale is the account default locale (for example, "pt_BR" or "en").
	Locale string `json:"locale,omitempty"`
	// Domain is the optional account domain.
	Domain string `json:"domain,omitempty"`
	// SupportEmail is the account support email address.
	SupportEmail string `json:"support_email,omitempty"`
	// Status is the account lifecycle status.
	Status string `json:"status,omitempty"`
	// AutoResolveDuration is the auto-resolve inactivity duration in days, if set.
	AutoResolveDuration *int `json:"auto_resolve_duration,omitempty"`
	// Features holds free-form feature flags enabled on the account.
	Features json.RawMessage `json:"features,omitempty"`
	// Settings holds structured auto-resolve account settings.
	Settings *AccountSettings `json:"settings,omitempty"`
	// CustomAttributes holds structured account metadata and subscription fields.
	CustomAttributes *AccountCustomAttributes `json:"custom_attributes,omitempty"`
	// CacheKeys holds free-form cache invalidation timestamps returned by the server.
	CacheKeys json.RawMessage `json:"cache_keys,omitempty"`
	// LatestChatwootVersion is the latest available Chatwoot version string.
	LatestChatwootVersion string `json:"latest_chatwoot_version,omitempty"`
	// SubscribedFeatures lists enabled enterprise/plan features.
	SubscribedFeatures json.RawMessage `json:"subscribed_features,omitempty"`
	// CreatedAt is when the account was created.
	CreatedAt Timestamp `json:"created_at,omitzero"`
	// UpdatedAt is when the account was last updated.
	UpdatedAt Timestamp `json:"updated_at,omitzero"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [Account] fields and preserves unknown JSON keys in Extra.
func (a *Account) UnmarshalJSON(data []byte) error {
	type alias Account
	return unmarshalWithExtra(data, (*alias)(a), &a.Extra)
}

// MarshalJSON encodes known [Account] fields merged with unknown fields preserved in Extra.
func (a Account) MarshalJSON() ([]byte, error) {
	type alias Account
	return marshalWithExtra(alias(a), a.Extra)
}

// AccountUpdate holds partial update fields for [AccountService.Update].
type AccountUpdate struct {
	// Name updates the account name.
	Name *string `json:"name,omitempty"`
	// Locale updates the default account locale.
	Locale *string `json:"locale,omitempty"`
	// Domain updates the account domain.
	Domain *string `json:"domain,omitempty"`
	// SupportEmail updates the account support email.
	SupportEmail *string `json:"support_email,omitempty"`
	// AutoResolveDuration updates the auto-resolve inactivity duration in days.
	AutoResolveDuration *int `json:"auto_resolve_duration,omitempty"`
	// AutoResolveAfter updates auto-resolve inactivity duration in minutes.
	AutoResolveAfter *int `json:"auto_resolve_after,omitempty"`
	// AutoResolveIgnoreWaiting skips auto-resolve for waiting conversations when true.
	AutoResolveIgnoreWaiting *bool `json:"auto_resolve_ignore_waiting,omitempty"`
	// AutoResolveMessage sets the message sent when auto-resolving a conversation.
	AutoResolveMessage *string `json:"auto_resolve_message,omitempty"`
	// CompanySize updates the company size metadata.
	CompanySize *string `json:"company_size,omitempty"`
	// Industry updates the account industry metadata.
	Industry *string `json:"industry,omitempty"`
	// Timezone updates the account timezone.
	Timezone *string `json:"timezone,omitempty"`
	// Settings updates account settings fields.
	Settings map[string]any `json:"settings,omitempty"`
}

// Get retrieves details of accountID (GET /api/v1/accounts/{account_id}).
func (s *AccountService) Get(ctx context.Context, accountID int64) (Account, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Account{}, nil, err
	}
	var out Account
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"api", "v1", "accounts", accSeg},
	}, &out)
	if err != nil {
		return Account{}, resp, err
	}
	return out, resp, nil
}

// Update modifies accountID (PATCH /api/v1/accounts/{account_id}).
// This write operation is never retried automatically on failure.
func (s *AccountService) Update(ctx context.Context, accountID int64, in AccountUpdate) (Account, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return Account{}, nil, err
	}
	var out Account
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"api", "v1", "accounts", accSeg},
		body:         in,
	}, &out)
	if err != nil {
		return Account{}, resp, err
	}
	return out, resp, nil
}
