package chatwoot

import (
	"context"
	"encoding/json"
	"net/http"
)

// PlatformAccountsService handles Platform API account provisioning endpoints
// (/platform/api/v1/accounts).
type PlatformAccountsService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}

// PlatformAccount represents a Chatwoot account managed via the Platform API.
type PlatformAccount struct {
	// ID is the account identifier.
	ID int64 `json:"id"`
	// Name is the account name.
	Name string `json:"name"`
	// Locale is the account default locale.
	Locale string `json:"locale,omitempty"`
	// Domain is the optional custom domain.
	Domain string `json:"domain,omitempty"`
	// SupportEmail is the account support email address.
	SupportEmail string `json:"support_email,omitempty"`
	// Status is the account status ("active" or "suspended").
	Status string `json:"status,omitempty"`
	// Limits holds optional account resource limits.
	Limits map[string]any `json:"limits,omitempty"`
	// CustomAttributes holds custom metadata attached to the account.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [PlatformAccount] fields and preserves unknown JSON keys in Extra.
func (p *PlatformAccount) UnmarshalJSON(data []byte) error {
	type alias PlatformAccount
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [PlatformAccount] fields merged with unknown fields preserved in Extra.
func (p PlatformAccount) MarshalJSON() ([]byte, error) {
	type alias PlatformAccount
	return marshalWithExtra(alias(p), p.Extra)
}

// PlatformAccountCreate holds input fields for [PlatformAccountsService.Create].
type PlatformAccountCreate struct {
	// Name is the account name.
	Name string `json:"name"`
	// Locale sets the account default locale.
	Locale *string `json:"locale,omitempty"`
	// Domain sets the optional domain.
	Domain *string `json:"domain,omitempty"`
	// SupportEmail sets the support email address.
	SupportEmail *string `json:"support_email,omitempty"`
	// Status sets the initial status.
	Status *string `json:"status,omitempty"`
	// Limits configures resource limits.
	Limits map[string]any `json:"limits,omitempty"`
	// CustomAttributes attaches custom metadata.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// PlatformAccountUpdate holds partial update fields for [PlatformAccountsService.Update].
type PlatformAccountUpdate struct {
	// Name updates the account name.
	Name *string `json:"name,omitempty"`
	// Locale updates the default locale.
	Locale *string `json:"locale,omitempty"`
	// Domain updates the domain.
	Domain *string `json:"domain,omitempty"`
	// SupportEmail updates the support email.
	SupportEmail *string `json:"support_email,omitempty"`
	// Status updates the account status.
	Status *string `json:"status,omitempty"`
	// Limits updates resource limits.
	Limits map[string]any `json:"limits,omitempty"`
	// CustomAttributes updates custom metadata.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// Create provisions a new account (POST /platform/api/v1/accounts).
// This write operation is never retried automatically on failure.
func (s *PlatformAccountsService) Create(ctx context.Context, in PlatformAccountCreate) (PlatformAccount, *Response, error) {
	var out PlatformAccount
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"platform", "api", "v1", "accounts"},
		body:         in,
	}, &out)
	if err != nil {
		return PlatformAccount{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves accountID (GET /platform/api/v1/accounts/{account_id}).
func (s *PlatformAccountsService) Get(ctx context.Context, accountID int64) (PlatformAccount, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return PlatformAccount{}, nil, err
	}
	var out PlatformAccount
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"platform", "api", "v1", "accounts", accSeg},
	}, &out)
	if err != nil {
		return PlatformAccount{}, resp, err
	}
	return out, resp, nil
}

// Update modifies accountID (PATCH /platform/api/v1/accounts/{account_id}).
// This write operation is never retried automatically on failure.
func (s *PlatformAccountsService) Update(ctx context.Context, accountID int64, in PlatformAccountUpdate) (PlatformAccount, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return PlatformAccount{}, nil, err
	}
	var out PlatformAccount
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"platform", "api", "v1", "accounts", accSeg},
		body:         in,
	}, &out)
	if err != nil {
		return PlatformAccount{}, resp, err
	}
	return out, resp, nil
}

// Delete permanently removes accountID (DELETE /platform/api/v1/accounts/{account_id}).
// WARNING: This destructive operation deletes the entire account and its data.
// It is never retried automatically on failure.
func (s *PlatformAccountsService) Delete(ctx context.Context, accountID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"platform", "api", "v1", "accounts", accSeg},
	}, nil)
}

// PlatformAccountUsersService handles Platform API account-user membership
// endpoints (/platform/api/v1/accounts/{account_id}/account_users).
type PlatformAccountUsersService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}

// PlatformAccountUser represents a user's membership and role in an account.
type PlatformAccountUser struct {
	// AccountID is the account identifier.
	AccountID int64 `json:"account_id"`
	// UserID is the user identifier.
	UserID int64 `json:"user_id"`
	// Role is "agent" or "administrator".
	Role AgentRole `json:"role"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [PlatformAccountUser] fields and preserves unknown JSON keys in Extra.
func (p *PlatformAccountUser) UnmarshalJSON(data []byte) error {
	type alias PlatformAccountUser
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [PlatformAccountUser] fields merged with unknown fields preserved in Extra.
func (p PlatformAccountUser) MarshalJSON() ([]byte, error) {
	type alias PlatformAccountUser
	return marshalWithExtra(alias(p), p.Extra)
}

// PlatformAccountUserCreate links a user to an account with a role.
type PlatformAccountUserCreate struct {
	// UserID is the user identifier to attach to the account.
	UserID int64 `json:"user_id"`
	// Role is "agent" or "administrator".
	Role AgentRole `json:"role"`
}

// List lists all account-user memberships for accountID
// (GET /platform/api/v1/accounts/{account_id}/account_users).
func (s *PlatformAccountUsersService) List(ctx context.Context, accountID int64) ([]PlatformAccountUser, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, nil, err
	}
	var out []PlatformAccountUser
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"platform", "api", "v1", "accounts", accSeg, "account_users"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create attaches a user to accountID
// (POST /platform/api/v1/accounts/{account_id}/account_users).
// This write operation is never retried automatically on failure.
func (s *PlatformAccountUsersService) Create(ctx context.Context, accountID int64, in PlatformAccountUserCreate) (PlatformAccountUser, *Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return PlatformAccountUser{}, nil, err
	}
	var out PlatformAccountUser
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"platform", "api", "v1", "accounts", accSeg, "account_users"},
		body:         in,
	}, &out)
	if err != nil {
		return PlatformAccountUser{}, resp, err
	}
	return out, resp, nil
}

// Delete removes userID from accountID
// (DELETE /platform/api/v1/accounts/{account_id}/account_users).
// WARNING: This destructive operation revokes account membership and is never
// retried automatically on failure.
func (s *PlatformAccountUsersService) Delete(ctx context.Context, accountID, userID int64) (*Response, error) {
	accSeg, err := formatID("account_id", accountID)
	if err != nil {
		return nil, err
	}
	if _, err := formatID("user_id", userID); err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"platform", "api", "v1", "accounts", accSeg, "account_users"},
		body:         map[string]int64{"user_id": userID},
	}, nil)
}

// PlatformUsersService handles Platform API user provisioning endpoints
// (/platform/api/v1/users).
type PlatformUsersService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}

// PlatformUser represents a Chatwoot user managed via the Platform API.
type PlatformUser struct {
	// ID is the user identifier.
	ID int64 `json:"id"`
	// AccessToken is the user's Application API token when returned by the server.
	AccessToken Secret `json:"access_token,omitzero"`
	// AccountID is the primary account identifier, if present.
	AccountID int64 `json:"account_id,omitempty"`
	// Name is the user's full name.
	Name string `json:"name"`
	// DisplayName is the user's public display name.
	DisplayName string `json:"display_name,omitempty"`
	// AvailableName is the user's public available display name.
	AvailableName string `json:"available_name,omitempty"`
	// AvatarURL is the user's avatar image URL.
	AvatarURL string `json:"avatar_url,omitempty"`
	// Email is the user's email address.
	Email string `json:"email"`
	// UID is the unique user identifier (typically the email address).
	UID string `json:"uid,omitempty"`
	// Provider is the authentication provider (for example, "email").
	Provider string `json:"provider,omitempty"`
	// Role is the user's role in the primary account.
	Role AgentRole `json:"role,omitempty"`
	// MessageSignature is the user's outgoing message signature.
	MessageSignature string `json:"message_signature,omitempty"`
	// PubSubToken is the user's Action Cable pubsub token (protected as Secret).
	PubSubToken Secret `json:"pubsub_token,omitzero"`
	// UISettings holds raw UI preference settings.
	UISettings json.RawMessage `json:"ui_settings,omitempty"`
	// Confirmed reports whether the user's email is confirmed.
	Confirmed bool `json:"confirmed,omitempty"`
	// HMACIdentifier is the user HMAC identifier (protected as Secret).
	HMACIdentifier Secret `json:"hmac_identifier,omitzero"`
	// InviterID is the identifier of the inviting user when present.
	InviterID *int64 `json:"inviter_id,omitempty"`
	// Type is the Chatwoot user type (for example, "User" or "SuperAdmin").
	Type string `json:"type,omitempty"`
	// CustomAttributes holds custom user attributes.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
	// Accounts holds account memberships returned by the server.
	Accounts []ProfileAccount `json:"accounts,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes known [PlatformUser] fields and preserves unknown JSON keys in Extra.
func (p *PlatformUser) UnmarshalJSON(data []byte) error {
	type alias PlatformUser
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes known [PlatformUser] fields merged with unknown fields preserved in Extra.
func (p PlatformUser) MarshalJSON() ([]byte, error) {
	type alias PlatformUser
	return marshalWithExtra(alias(p), p.Extra)
}

// PlatformUserCreate holds input fields for [PlatformUsersService.Create].
type PlatformUserCreate struct {
	// Name is the user's full name.
	Name string `json:"name"`
	// DisplayName is the optional public display name.
	DisplayName *string `json:"display_name,omitempty"`
	// Email is the user's email address.
	Email string `json:"email"`
	// Password is the user's password (wrapped in Secret so it never leaks in logs).
	Password Secret `json:"password"`
	// CustomAttributes attaches custom metadata to the user.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// PlatformUserUpdate holds partial update fields for [PlatformUsersService.Update].
type PlatformUserUpdate struct {
	// Name updates the user's full name.
	Name *string `json:"name,omitempty"`
	// DisplayName updates the public display name.
	DisplayName *string `json:"display_name,omitempty"`
	// Email updates the email address.
	Email *string `json:"email,omitempty"`
	// Password updates the user's password when non-nil.
	Password *Secret `json:"password,omitempty"`
	// CustomAttributes updates custom user metadata.
	CustomAttributes map[string]any `json:"custom_attributes,omitempty"`
}

// PlatformUserLogin holds the SSO login URL returned by [PlatformUsersService.LoginURL].
type PlatformUserLogin struct {
	// URL is the time-limited SSO sign-in link (treated as Secret because it
	// carries a single-use login token).
	URL Secret `json:"url"`
}

// PlatformUserToken holds the user access token returned by [PlatformUsersService.CreateToken].
type PlatformUserToken struct {
	// AccessToken is the generated or retrieved user API token.
	AccessToken Secret `json:"access_token"`
	// Expiry is the optional token expiration timestamp.
	Expiry Timestamp `json:"expiry,omitzero"`
	// User holds the user details returned alongside the token.
	User *PlatformUserTokenUser `json:"user,omitempty"`
}

// PlatformUserTokenUser represents the user summary returned inside [PlatformUserToken].
type PlatformUserTokenUser struct {
	// ID is the user identifier.
	ID int64 `json:"id"`
	// Name is the user's full name.
	Name string `json:"name,omitempty"`
	// DisplayName is the user's public display name.
	DisplayName string `json:"display_name,omitempty"`
	// Email is the user's email address.
	Email string `json:"email,omitempty"`
	// PubSubToken is the user's Action Cable pubsub token (protected as Secret).
	PubSubToken Secret `json:"pubsub_token,omitzero"`
}

// Create creates a new user (POST /platform/api/v1/users).
// This write operation is never retried automatically on failure.
func (s *PlatformUsersService) Create(ctx context.Context, in PlatformUserCreate) (PlatformUser, *Response, error) {
	rawPass := in.Password.Reveal()
	payload := map[string]any{
		"name":     in.Name,
		"email":    in.Email,
		"password": rawPass,
	}
	if in.DisplayName != nil {
		payload["display_name"] = *in.DisplayName
	}
	if in.CustomAttributes != nil {
		payload["custom_attributes"] = in.CustomAttributes
	}
	var out PlatformUser
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"platform", "api", "v1", "users"},
		body:         payload,
		secrets:      []string{rawPass},
	}, &out)
	if err != nil {
		return PlatformUser{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves userID (GET /platform/api/v1/users/{id}).
func (s *PlatformUsersService) Get(ctx context.Context, userID int64) (PlatformUser, *Response, error) {
	idSeg, err := formatID("user_id", userID)
	if err != nil {
		return PlatformUser{}, nil, err
	}
	var out PlatformUser
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"platform", "api", "v1", "users", idSeg},
	}, &out)
	if err != nil {
		return PlatformUser{}, resp, err
	}
	return out, resp, nil
}

// Update modifies userID (PATCH /platform/api/v1/users/{id}).
// This write operation is never retried automatically on failure.
func (s *PlatformUsersService) Update(ctx context.Context, userID int64, in PlatformUserUpdate) (PlatformUser, *Response, error) {
	idSeg, err := formatID("user_id", userID)
	if err != nil {
		return PlatformUser{}, nil, err
	}
	payload := map[string]any{}
	if in.Name != nil {
		payload["name"] = *in.Name
	}
	if in.DisplayName != nil {
		payload["display_name"] = *in.DisplayName
	}
	if in.Email != nil {
		payload["email"] = *in.Email
	}
	var secrets []string
	if in.Password != nil {
		rawPass := in.Password.Reveal()
		payload["password"] = rawPass
		secrets = []string{rawPass}
	}
	if in.CustomAttributes != nil {
		payload["custom_attributes"] = in.CustomAttributes
	}
	var out PlatformUser
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"platform", "api", "v1", "users", idSeg},
		body:         payload,
		secrets:      secrets,
	}, &out)
	if err != nil {
		return PlatformUser{}, resp, err
	}
	return out, resp, nil
}

// Delete permanently removes userID (DELETE /platform/api/v1/users/{id}).
// WARNING: This destructive operation deletes the user record and is never
// retried automatically on failure.
func (s *PlatformUsersService) Delete(ctx context.Context, userID int64) (*Response, error) {
	idSeg, err := formatID("user_id", userID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"platform", "api", "v1", "users", idSeg},
	}, nil)
}

// LoginURL generates an SSO login link for userID
// (GET /platform/api/v1/users/{id}/login).
func (s *PlatformUsersService) LoginURL(ctx context.Context, userID int64) (PlatformUserLogin, *Response, error) {
	idSeg, err := formatID("user_id", userID)
	if err != nil {
		return PlatformUserLogin{}, nil, err
	}
	var out PlatformUserLogin
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"platform", "api", "v1", "users", idSeg, "login"},
	}, &out)
	if err != nil {
		return PlatformUserLogin{}, resp, err
	}
	return out, resp, nil
}

// CreateToken retrieves or rotates the Application API access token for userID
// (POST /platform/api/v1/users/{id}/token).
// This write operation is never retried automatically on failure.
func (s *PlatformUsersService) CreateToken(ctx context.Context, userID int64) (PlatformUserToken, *Response, error) {
	idSeg, err := formatID("user_id", userID)
	if err != nil {
		return PlatformUserToken{}, nil, err
	}
	var out PlatformUserToken
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"platform", "api", "v1", "users", idSeg, "token"},
	}, &out)
	if err != nil {
		return PlatformUserToken{}, resp, err
	}
	return out, resp, nil
}

// PlatformAgentBotsService handles Platform API global agent bot endpoints
// (/platform/api/v1/agent_bots).
type PlatformAgentBotsService struct {
	// transport executes Platform App authenticated HTTP requests.
	transport *transport
}

// List lists all agent bots accessible to the Platform App
// (GET /platform/api/v1/agent_bots).
func (s *PlatformAgentBotsService) List(ctx context.Context) ([]AgentBot, *Response, error) {
	var out []AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"platform", "api", "v1", "agent_bots"},
	}, &out)
	if err != nil {
		return nil, resp, err
	}
	return out, resp, nil
}

// Create creates a new Platform-level agent bot (POST /platform/api/v1/agent_bots).
// This write operation is never retried automatically on failure.
func (s *PlatformAgentBotsService) Create(ctx context.Context, in AgentBotCreate) (AgentBot, *Response, error) {
	var out AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"platform", "api", "v1", "agent_bots"},
		body:         in,
	}, &out)
	if err != nil {
		return AgentBot{}, resp, err
	}
	return out, resp, nil
}

// Get retrieves botID (GET /platform/api/v1/agent_bots/{id}).
func (s *PlatformAgentBotsService) Get(ctx context.Context, botID int64) (AgentBot, *Response, error) {
	idSeg, err := formatID("bot_id", botID)
	if err != nil {
		return AgentBot{}, nil, err
	}
	var out AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"platform", "api", "v1", "agent_bots", idSeg},
	}, &out)
	if err != nil {
		return AgentBot{}, resp, err
	}
	return out, resp, nil
}

// Update modifies botID (PATCH /platform/api/v1/agent_bots/{id}).
// This write operation is never retried automatically on failure.
func (s *PlatformAgentBotsService) Update(ctx context.Context, botID int64, in AgentBotUpdate) (AgentBot, *Response, error) {
	idSeg, err := formatID("bot_id", botID)
	if err != nil {
		return AgentBot{}, nil, err
	}
	var out AgentBot
	resp, err := s.transport.do(ctx, requestOptions{
		method:       http.MethodPatch,
		pathSegments: []string{"platform", "api", "v1", "agent_bots", idSeg},
		body:         in,
	}, &out)
	if err != nil {
		return AgentBot{}, resp, err
	}
	return out, resp, nil
}

// Delete removes botID (DELETE /platform/api/v1/agent_bots/{id}).
// WARNING: This destructive operation deletes the agent bot and is never
// retried automatically on failure.
func (s *PlatformAgentBotsService) Delete(ctx context.Context, botID int64) (*Response, error) {
	idSeg, err := formatID("bot_id", botID)
	if err != nil {
		return nil, err
	}
	return s.transport.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"platform", "api", "v1", "agent_bots", idSeg},
	}, nil)
}
