package composio

import "encoding/json"

// RevokeAPIKeyRequest carries JSON request parameters sent to the Composio API (api_keys).
type RevokeAPIKeyRequest struct {
	// APIKeys: Composio API keys to revoke.
	APIKeys []string `json:"api_keys"`
}

// RevokeAPIKeyResponse holds structured response data returned by the Composio API (received).
type RevokeAPIKeyResponse struct {
	// Received: Always true when the request body is valid.
	Received bool `json:"received"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RevokeAPIKeyResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RevokeAPIKeyResponse) UnmarshalJSON(data []byte) error {
	type alias RevokeAPIKeyResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RevokeAPIKeyResponse, merging preserved Extra fields.
func (v RevokeAPIKeyResponse) MarshalJSON() ([]byte, error) {
	type alias RevokeAPIKeyResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// SessionInfoResponseAPIKey holds structured response data returned by the Composio API (auto_id, created_at, deleted, deleted_at, and more).
type SessionInfoResponseAPIKey struct {
	// AutoID: Internal auto-incrementing ID for the API key.
	AutoID float64 `json:"auto_id"`
	// CreatedAt: Date and time when the API key was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Flag indicating if the API key has been deleted.
	Deleted bool `json:"deleted"`
	// DeletedAt: Date and time when the API key was deleted (if applicable).
	DeletedAt string `json:"deleted_at"`
	// ID: UUID identifier for the API key.
	ID string `json:"id"`
	// Key: The actual API key value (usually only shown once during creation).
	Key string `json:"key"`
	// Name: User-defined name for the API key.
	Name string `json:"name"`
	// OrgMemberID: UUID identifier for the organization member who owns this API key.
	OrgMemberID string `json:"org_member_id"`
	// ProjectID: Short, URL-friendly unique identifier for the associated project.
	ProjectID string `json:"project_id"`
	// UpdatedAt: Date and time when the API key was last modified.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SessionInfoResponseAPIKey, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SessionInfoResponseAPIKey) UnmarshalJSON(data []byte) error {
	type alias SessionInfoResponseAPIKey
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SessionInfoResponseAPIKey, merging preserved Extra fields.
func (v SessionInfoResponseAPIKey) MarshalJSON() ([]byte, error) {
	type alias SessionInfoResponseAPIKey
	return marshalWithExtra(alias(v), v.Extra)
}

// SessionInfoResponseOrgMemberMetadata holds structured response data returned by the Composio API (onboarding_platform, onboarding_source, onboarding_source_submitted_at, prefers_old_dashboard, and more).
type SessionInfoResponseOrgMemberMetadata struct {
	// OnboardingPlatform: Platform the user onboarded on.
	OnboardingPlatform string `json:"onboarding_platform,omitzero"`
	// OnboardingSource: What the user answered to "How did you find Composio?" during onboarding.
	OnboardingSource string `json:"onboarding_source,omitzero"`
	// OnboardingSourceSubmittedAt: When `onboarding_source` was saved, as an ISO 8601 timestamp.
	OnboardingSourceSubmittedAt string `json:"onboarding_source_submitted_at,omitzero"`
	// PrefersOldDashboard: If true, the user will be redirected to the legacy dashboard at platform.composio.dev.
	PrefersOldDashboard bool `json:"prefers_old_dashboard,omitzero"`
	// RestoredAuthSource: Auth source of the session that recreated the user during a marketplace install resume.
	RestoredAuthSource string `json:"restoredAuthSource,omitzero"`
	// RestoredFromMarketplaceInstall: True when the user row was recreated while resuming a marketplace OAuth install.
	RestoredFromMarketplaceInstall bool `json:"restoredFromMarketplaceInstall,omitzero"`
	// SeenConnectAnnouncement: True once the user has dismissed the Composio For You announcement modal in the developer dashboard.
	SeenConnectAnnouncement bool `json:"seen_connect_announcement,omitzero"`
	// SeenFlowCLI: True once the user has completed the CLI onboarding flow.
	SeenFlowCLI bool `json:"seen_flow_cli,omitzero"`
	// SeenFlowConsumer: True once the user has completed the consumer onboarding flow.
	SeenFlowConsumer bool `json:"seen_flow_consumer,omitzero"`
	// SeenFlowDeveloper: True once the user has completed the developer onboarding flow.
	SeenFlowDeveloper bool `json:"seen_flow_developer,omitzero"`
	// Source: Channel that provisioned the user, set when the user is created (e.g. `stripe_projects`).
	Source string `json:"source,omitzero"`
}

// SessionInfoResponseOrgMember holds structured response data returned by the Composio API (email, id, metadata, name, and more).
type SessionInfoResponseOrgMember struct {
	// Email: Email address of the authenticated user.
	Email string `json:"email"`
	// ID: UUID identifier for the organization member.
	ID string `json:"id"`
	// Metadata: User metadata (JSONB).
	Metadata *SessionInfoResponseOrgMemberMetadata `json:"metadata"`
	// Name: Display name of the authenticated user.
	Name string `json:"name"`
	// Role: Access role of the authenticated user within the organization.
	Role string `json:"role"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SessionInfoResponseOrgMember, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SessionInfoResponseOrgMember) UnmarshalJSON(data []byte) error {
	type alias SessionInfoResponseOrgMember
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SessionInfoResponseOrgMember, merging preserved Extra fields.
func (v SessionInfoResponseOrgMember) MarshalJSON() ([]byte, error) {
	type alias SessionInfoResponseOrgMember
	return marshalWithExtra(alias(v), v.Extra)
}

// SessionInfoResponseProjectOrg holds structured response data returned by the Composio API (id, name, plan).
type SessionInfoResponseProjectOrg struct {
	// ID: Short, URL-friendly unique identifier for the organization.
	ID string `json:"id"`
	// Name: User-defined name for the organization.
	Name string `json:"name"`
	// Plan: Current subscription plan level.
	Plan string `json:"plan"`
}

// SessionInfoResponseProject holds structured response data returned by the Composio API (auto_id, created_at, deleted, email, and more).
type SessionInfoResponseProject struct {
	// AutoID: Internal auto-incrementing ID for the project.
	AutoID float64 `json:"auto_id"`
	// CreatedAt: Date and time when the project was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Flag indicating if the project has been deleted.
	Deleted bool `json:"deleted"`
	// Email: Email address used for project notifications.
	Email string `json:"email"`
	// EventWebhookURL: Endpoint URL for event webhook notifications.
	EventWebhookURL string `json:"event_webhook_url"`
	// ID: UUID identifier for the project.
	ID string `json:"id"`
	// IsNewWebhook: Deprecated: Please refer to webhook_version instead.
	IsNewWebhook bool `json:"is_new_webhook"`
	// LastSubscribedAt: Date and time when the project last subscribed to updates.
	LastSubscribedAt string `json:"last_subscribed_at"`
	// Name: User-defined name for the project.
	Name string `json:"name"`
	// NanoID: Short, URL-friendly unique identifier for the project.
	NanoID string `json:"nano_id"`
	// Org: Organization details.
	Org *SessionInfoResponseProjectOrg `json:"org"`
	// OrgID: Organization UUID that this project belongs to.
	OrgID string `json:"org_id"`
	// TriggersEnabled: Flag indicating if triggers are enabled for this project.
	TriggersEnabled bool `json:"triggers_enabled"`
	// UpdatedAt: Date and time when the project was last modified.
	UpdatedAt string `json:"updated_at"`
	// WebhookSecret: Secret used to verify webhook signatures.
	WebhookSecret Secret `json:"webhook_secret"`
	// WebhookURL: Endpoint URL for trigger webhook notifications.
	WebhookURL string `json:"webhook_url"`
	// WebhookVersion: Version of the webhook configuration.
	WebhookVersion string `json:"webhook_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SessionInfoResponseProject, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SessionInfoResponseProject) UnmarshalJSON(data []byte) error {
	type alias SessionInfoResponseProject
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SessionInfoResponseProject, merging preserved Extra fields.
func (v SessionInfoResponseProject) MarshalJSON() ([]byte, error) {
	type alias SessionInfoResponseProject
	return marshalWithExtra(alias(v), v.Extra)
}

// SessionInfoResponse holds structured response data returned by the Composio API (api_key, org_member, project).
type SessionInfoResponse struct {
	// APIKey: Details of the API key used for authentication (null if using session auth).
	APIKey *SessionInfoResponseAPIKey `json:"api_key"`
	// OrgMember: Information about the authenticated user.
	OrgMember *SessionInfoResponseOrgMember `json:"org_member"`
	// Project: Details of the current active project (null if accessing with org-level credentials).
	Project *SessionInfoResponseProject `json:"project"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SessionInfoResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SessionInfoResponse) UnmarshalJSON(data []byte) error {
	type alias SessionInfoResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SessionInfoResponse, merging preserved Extra fields.
func (v SessionInfoResponse) MarshalJSON() ([]byte, error) {
	type alias SessionInfoResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// AuthConfigSummaryExpectedInputFieldsItem holds structured response data returned by the Composio API (default, description, displayName, is_available_as_shared_credentials, and more).
type AuthConfigSummaryExpectedInputFieldsItem struct {
	// Default: Default stores the "default" field value.
	Default string `json:"default,omitzero"`
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName"`
	// IsAvailableAsSharedCredentials: IsAvailableAsSharedCredentials stores the "is_available_as_shared_credentials" field value.
	IsAvailableAsSharedCredentials bool `json:"is_available_as_shared_credentials,omitzero"`
	// IsSecret: Whether this field holds a secret/credential value.
	IsSecret bool `json:"is_secret,omitzero"`
	// LegacyTemplateName: LegacyTemplateName stores the "legacy_template_name" field value.
	LegacyTemplateName string `json:"legacy_template_name,omitzero"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// Required: Required stores the "required" field value.
	Required bool `json:"required"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
	// UserVisible: Whether this field is shown to the end user in the hosted connect flow.
	UserVisible bool `json:"user_visible"`
}

// AuthConfigSummaryProxyConfig holds structured response data returned by the Composio API (proxy_auth_key, proxy_url).
type AuthConfigSummaryProxyConfig struct {
	// ProxyAuthKey: The auth key for the auth proxy.
	ProxyAuthKey Secret `json:"proxy_auth_key,omitzero"`
	// ProxyURL: The url of the auth proxy.
	ProxyURL string `json:"proxy_url"`
}

// AuthConfigSummaryToolAccessConfig holds structured response data returned by the Composio API (tools_available_for_execution, tools_for_connected_account_creation).
type AuthConfigSummaryToolAccessConfig struct {
	// ToolsAvailableForExecution: The actions that the user can perform on the auth config.
	ToolsAvailableForExecution []string `json:"tools_available_for_execution,omitzero"`
	// ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).
	ToolsForConnectedAccountCreation []string `json:"tools_for_connected_account_creation,omitzero"`
}

// AuthConfigSummaryToolkit holds structured response data returned by the Composio API (auth_guide_url, auth_hint_url, logo, slug).
type AuthConfigSummaryToolkit struct {
	// AuthGuideURL: URL to a guide page with authentication setup instructions.
	AuthGuideURL string `json:"auth_guide_url,omitzero"`
	// AuthHintURL: URL to a page where users can obtain or configure credentials.
	AuthHintURL string `json:"auth_hint_url,omitzero"`
	// Logo: The URL to the integration app's logo image.
	Logo string `json:"logo"`
	// Slug: The unique identifier of the integration app.
	Slug string `json:"slug"`
}

// AuthConfigSummary holds structured response data returned by the Composio API (auth_scheme, created_at, created_by, credentials, and more).
type AuthConfigSummary struct {
	// AuthScheme: The authentication scheme used (e.g., OAuth2, API Key, etc.).
	AuthScheme string `json:"auth_scheme,omitzero"`
	// CreatedAt: ISO 8601 date-time when the auth config was created.
	CreatedAt string `json:"created_at,omitzero"`
	// CreatedBy: The identifier of the user who created the auth config.
	CreatedBy string `json:"created_by,omitzero"`
	// Credentials: The authentication credentials (tokens, keys, etc.) - may be partially hidden for security.
	Credentials json.RawMessage `json:"credentials,omitzero"`
	// ExpectedInputFields: Fields expected during connection initialization.
	ExpectedInputFields []AuthConfigSummaryExpectedInputFieldsItem `json:"expected_input_fields,omitzero"`
	// ID: The unique ID of the authentication configuration.
	ID string `json:"id"`
	// IsComposioManaged: Whether this authentication configuration is managed by Composio or the user.
	IsComposioManaged bool `json:"is_composio_managed,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter bool `json:"is_enabled_for_tool_router,omitzero"`
	// LastUpdatedAt: ISO 8601 date-time when the auth config was last updated.
	LastUpdatedAt string `json:"last_updated_at,omitzero"`
	// ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
	ManagedAppID string `json:"managed_app_id"`
	// Name: The display name of the authentication configuration.
	Name string `json:"name"`
	// NoOfConnections: The number of active connections using this auth config.
	NoOfConnections float64 `json:"no_of_connections"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigSummaryProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// Status: Current status of the authentication configuration.
	Status string `json:"status"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigSummaryToolAccessConfig `json:"tool_access_config"`
	// Toolkit: Information about the associated integration.
	Toolkit *AuthConfigSummaryToolkit `json:"toolkit"`
	// Type: The type of the authentication configuration (custom or default).
	Type string `json:"type"`
	// UUID: The UUID of the authentication configuration (for backward compatibility).
	UUID string `json:"uuid"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfigSummary, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AuthConfigSummary) UnmarshalJSON(data []byte) error {
	type alias AuthConfigSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AuthConfigSummary, merging preserved Extra fields.
func (v AuthConfigSummary) MarshalJSON() ([]byte, error) {
	type alias AuthConfigSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// AuthConfigCreateRequestAuthConfigCredentials carries JSON request parameters sent to the Composio API (scopes, user_scopes).
type AuthConfigCreateRequestAuthConfigCredentials struct {
	// Scopes: OAuth scopes requested for the managed auth config.
	Scopes json.RawMessage `json:"scopes,omitzero"`
	// UserScopes: OAuth user-token scopes requested for the managed auth config.
	UserScopes json.RawMessage `json:"user_scopes,omitzero"`
}

// AuthConfigCreateRequestAuthConfigProxyConfig carries JSON request parameters sent to the Composio API (proxy_auth_key, proxy_url).
type AuthConfigCreateRequestAuthConfigProxyConfig struct {
	// ProxyAuthKey: The auth key for the auth proxy.
	ProxyAuthKey Secret `json:"proxy_auth_key,omitzero"`
	// ProxyURL: The url of the auth proxy.
	ProxyURL string `json:"proxy_url"`
}

// AuthConfigCreateRequestAccessConfig carries JSON request parameters sent to the Composio API (tools_for_connected_account_creation).
type AuthConfigCreateRequestAccessConfig struct {
	// ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).
	ToolsForConnectedAccountCreation []string `json:"tools_for_connected_account_creation,omitzero"`
}

// AuthConfigCreateRequestAuthConfig carries JSON request parameters sent to the Composio API (authScheme, credentials, is_enabled_for_tool_router, managed_app_id, and more).
type AuthConfigCreateRequestAuthConfig struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// Credentials: Credentials stores the "credentials" field value.
	Credentials *AuthConfigCreateRequestAuthConfigCredentials `json:"credentials,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter *bool `json:"is_enabled_for_tool_router,omitzero"`
	// ManagedAppID: The Composio-managed app to use, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Omit to use the toolkit's.
	ManagedAppID string `json:"managed_app_id,omitzero"`
	// Name: The name of the integration.
	Name string `json:"name,omitzero"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigCreateRequestAuthConfigProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// SealedCredentials: [EXPERIMENTAL] Client-sealed secret fields to redeem through the organization keyring instance (GET /api/v3.1/keyring/transfer_keys). The.
	SealedCredentials json.RawMessage `json:"sealed_credentials,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config (for example a region or subdomain).
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigCreateRequestAccessConfig `json:"tool_access_config,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}

// AuthConfigCreateRequestToolkit carries JSON request parameters sent to the Composio API (slug).
type AuthConfigCreateRequestToolkit struct {
	// Slug: Toolkit slug to create auth config for.
	Slug string `json:"slug"`
}

// AuthConfigCreateRequest carries JSON request parameters sent to the Composio API (auth_config, toolkit).
type AuthConfigCreateRequest struct {
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *AuthConfigCreateRequestAuthConfig `json:"auth_config,omitzero"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateRequestToolkit `json:"toolkit"`
}

// AuthConfigCreateResponseAuthConfig holds structured response data returned by the Composio API (auth_scheme, id, is_composio_managed, managed_app_id, and more).
type AuthConfigCreateResponseAuthConfig struct {
	// AuthScheme: The authentication mode of the toolkit.
	AuthScheme string `json:"auth_scheme"`
	// ID: The auth config id of the toolkit (must be a valid auth config id).
	ID string `json:"id"`
	// IsComposioManaged: Whether the auth config is managed by Composio.
	IsComposioManaged bool `json:"is_composio_managed"`
	// ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
	ManagedAppID string `json:"managed_app_id"`
	// RestrictToFollowingTools: The tools that the user can use with the auth config.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfigCreateResponseAuthConfig, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AuthConfigCreateResponseAuthConfig) UnmarshalJSON(data []byte) error {
	type alias AuthConfigCreateResponseAuthConfig
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AuthConfigCreateResponseAuthConfig, merging preserved Extra fields.
func (v AuthConfigCreateResponseAuthConfig) MarshalJSON() ([]byte, error) {
	type alias AuthConfigCreateResponseAuthConfig
	return marshalWithExtra(alias(v), v.Extra)
}

// AuthConfigCreateResponseToolkit holds structured response data returned by the Composio API (slug).
type AuthConfigCreateResponseToolkit struct {
	// Slug: The unique key of the toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfigCreateResponseToolkit, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AuthConfigCreateResponseToolkit) UnmarshalJSON(data []byte) error {
	type alias AuthConfigCreateResponseToolkit
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AuthConfigCreateResponseToolkit, merging preserved Extra fields.
func (v AuthConfigCreateResponseToolkit) MarshalJSON() ([]byte, error) {
	type alias AuthConfigCreateResponseToolkit
	return marshalWithExtra(alias(v), v.Extra)
}

// AuthConfigCreateResponse holds structured response data returned by the Composio API (auth_config, toolkit).
type AuthConfigCreateResponse struct {
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *AuthConfigCreateResponseAuthConfig `json:"auth_config"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateResponseToolkit `json:"toolkit"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfigCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AuthConfigCreateResponse) UnmarshalJSON(data []byte) error {
	type alias AuthConfigCreateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AuthConfigCreateResponse, merging preserved Extra fields.
func (v AuthConfigCreateResponse) MarshalJSON() ([]byte, error) {
	type alias AuthConfigCreateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// AuthConfigDeleteResponse holds structured response data returned by the Composio API (message, revoke_job_id, success).
type AuthConfigDeleteResponse struct {
	// Message: A human-readable result message.
	Message string `json:"message"`
	// RevokeJobID: Identifier of the background revoke job started for this delete.
	RevokeJobID string `json:"revoke_job_id,omitzero"`
	// Success: Whether the auth config was deleted.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfigDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AuthConfigDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias AuthConfigDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AuthConfigDeleteResponse, merging preserved Extra fields.
func (v AuthConfigDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias AuthConfigDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// AuthConfig holds structured response data returned by the Composio API (auth_scheme, created_at, created_by, credentials, and more).
type AuthConfig struct {
	// AuthScheme: The authentication scheme used (e.g., OAuth2, API Key, etc.).
	AuthScheme string `json:"auth_scheme,omitzero"`
	// CreatedAt: ISO 8601 date-time when the auth config was created.
	CreatedAt string `json:"created_at,omitzero"`
	// CreatedBy: The identifier of the user who created the auth config.
	CreatedBy string `json:"created_by,omitzero"`
	// Credentials: The authentication credentials (tokens, keys, etc.) - may be partially hidden for security.
	Credentials json.RawMessage `json:"credentials,omitzero"`
	// ExpectedInputFields: Fields expected during connection initialization.
	ExpectedInputFields []AuthConfigSummaryExpectedInputFieldsItem `json:"expected_input_fields,omitzero"`
	// ID: The unique ID of the authentication configuration.
	ID string `json:"id"`
	// IsComposioManaged: Whether this authentication configuration is managed by Composio or the user.
	IsComposioManaged bool `json:"is_composio_managed,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter bool `json:"is_enabled_for_tool_router,omitzero"`
	// KeyringRouted: [EXPERIMENTAL] Whether the auth config is bound to a keyring encryption key, customer-hosted or Composio-operated.
	KeyringRouted bool `json:"keyring_routed"`
	// LastUpdatedAt: ISO 8601 date-time when the auth config was last updated.
	LastUpdatedAt string `json:"last_updated_at,omitzero"`
	// ManagedAppID: The Composio-managed app this auth config uses, as composio_managed_auth[].managed_app_id from GET /api/v3/toolkits/{toolkit_slug}. Null when.
	ManagedAppID string `json:"managed_app_id"`
	// Name: The display name of the authentication configuration.
	Name string `json:"name"`
	// NoOfConnections: The number of active connections using this auth config.
	NoOfConnections float64 `json:"no_of_connections"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigSummaryProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials that will be inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// Status: Current status of the authentication configuration.
	Status string `json:"status"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigSummaryToolAccessConfig `json:"tool_access_config"`
	// Toolkit: Information about the associated integration.
	Toolkit *AuthConfigSummaryToolkit `json:"toolkit"`
	// Type: The type of the authentication configuration (custom or default).
	Type string `json:"type"`
	// UUID: The UUID of the authentication configuration (for backward compatibility).
	UUID string `json:"uuid"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfig, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AuthConfig) UnmarshalJSON(data []byte) error {
	type alias AuthConfig
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AuthConfig, merging preserved Extra fields.
func (v AuthConfig) MarshalJSON() ([]byte, error) {
	type alias AuthConfig
	return marshalWithExtra(alias(v), v.Extra)
}

// AuthConfigUpdateRequestToolAccessConfig carries JSON request parameters sent to the Composio API (tools_available_for_execution, tools_for_connected_account_creation).
type AuthConfigUpdateRequestToolAccessConfig struct {
	// ToolsAvailableForExecution: The actions that the user can perform on the auth config.
	ToolsAvailableForExecution []string `json:"tools_available_for_execution,omitzero"`
	// ToolsForConnectedAccountCreation: Tools used to generate the minimum required scopes for the auth config (only valid for OAuth).
	ToolsForConnectedAccountCreation []string `json:"tools_for_connected_account_creation,omitzero"`
}

// AuthConfigUpdateRequest carries JSON request parameters sent to the Composio API (credentials, is_enabled_for_tool_router, name, proxy_config, and more).
type AuthConfigUpdateRequest struct {
	// Credentials: Credentials stores the "credentials" field value.
	Credentials *AuthConfigCreateRequestAuthConfigCredentials `json:"credentials,omitzero"`
	// IsEnabledForToolRouter: Whether this auth config is enabled for tool router.
	IsEnabledForToolRouter *bool `json:"is_enabled_for_tool_router,omitzero"`
	// Name: The display name of the authentication configuration.
	Name string `json:"name,omitzero"`
	// ProxyConfig: ProxyConfig stores the "proxy_config" field value.
	ProxyConfig *AuthConfigCreateRequestAuthConfigProxyConfig `json:"proxy_config,omitzero"`
	// RestrictToFollowingTools: List of tool slugs this auth config is restricted to use with.
	RestrictToFollowingTools []string `json:"restrict_to_following_tools,omitzero"`
	// Scopes: OAuth scopes requested for the auth config.
	Scopes json.RawMessage `json:"scopes,omitzero"`
	// SealedCredentials: [EXPERIMENTAL] Client-sealed secret fields to redeem through the organization keyring instance (GET /api/v3.1/keyring/transfer_keys). The.
	SealedCredentials json.RawMessage `json:"sealed_credentials,omitzero"`
	// SharedConnectionFields: Connection field values inherited by every connected account created under this auth config.
	SharedConnectionFields json.RawMessage `json:"shared_connection_fields,omitzero"`
	// SharedCredentials: Shared credentials inherited by all connected accounts using this auth config.
	SharedCredentials json.RawMessage `json:"shared_credentials,omitzero"`
	// ToolAccessConfig: DEPRECATED: use [Get required scopes](https://docs.composio.dev/reference/api-reference/toolkits/recommendToolkitScopes) to resolve the scopes.
	ToolAccessConfig *AuthConfigUpdateRequestToolAccessConfig `json:"tool_access_config,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
	// UserScopes: OAuth user-token scopes requested for the auth config.
	UserScopes json.RawMessage `json:"user_scopes,omitzero"`
}

// AuthConfigUpdateResponse holds structured response data returned by the Composio API (message, success).
type AuthConfigUpdateResponse struct {
	// Message: A human-readable result message.
	Message string `json:"message"`
	// Success: Whether the auth config was updated.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfigUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AuthConfigUpdateResponse) UnmarshalJSON(data []byte) error {
	type alias AuthConfigUpdateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AuthConfigUpdateResponse, merging preserved Extra fields.
func (v AuthConfigUpdateResponse) MarshalJSON() ([]byte, error) {
	type alias AuthConfigUpdateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ConnectedAccountSummaryAuthConfig holds structured response data returned by the Composio API (auth_scheme, id, is_composio_managed, is_disabled).
type ConnectedAccountSummaryAuthConfig struct {
	// AuthScheme: the authScheme is part of the connection state use it there.
	AuthScheme string `json:"auth_scheme"`
	// ID: The id of the auth config.
	ID string `json:"id"`
	// IsComposioManaged: Whether the auth config is managed by Composio.
	IsComposioManaged bool `json:"is_composio_managed"`
	// IsDisabled: Whether the auth config is disabled.
	IsDisabled bool `json:"is_disabled"`
}

// ConnectedAccountSummaryForShared holds structured response data returned by the Composio API (allow_all_users, allowed_user_ids, not_allowed_user_ids).
type ConnectedAccountSummaryForShared struct {
	// AllowAllUsers: AllowAllUsers stores the "allow_all_users" field value.
	AllowAllUsers bool `json:"allow_all_users"`
	// AllowedUserIDs: Deprecated: this list will no longer be returned in responses.
	AllowedUserIDs []string `json:"allowed_user_ids,omitzero"`
	// NotAllowedUserIDs: Deprecated: this list will no longer be returned in responses.
	NotAllowedUserIDs []string `json:"not_allowed_user_ids,omitzero"`
}

// ConnectedAccountSummaryExperimental holds structured response data returned by the Composio API (account_type, acl_config_for_shared).
type ConnectedAccountSummaryExperimental struct {
	// AccountType: Sharing model for this connected account.
	AccountType string `json:"account_type"`
	// ACLConfigForShared: Access control for SHARED connections.
	ACLConfigForShared *ConnectedAccountSummaryForShared `json:"acl_config_for_shared,omitzero"`
}

// ConnectedAccountSummaryStateVal holds structured response data returned by the Composio API (COMPANYDOMAIN, account_id, account_url, api_url, and more).
type ConnectedAccountSummaryStateVal struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// AuthURI: AuthURI stores the "authUri" field value.
	AuthURI string `json:"authUri,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callbackUrl" field value.
	CallbackURL string `json:"callbackUrl,omitzero"`
	// CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
	CallbackURLAlt string `json:"callback_url,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// Error: Error stores the "error" field value.
	Error string `json:"error,omitzero"`
	// ErrorDescription: ErrorDescription stores the "error_description" field value.
	ErrorDescription string `json:"error_description,omitzero"`
	// ExpiredAt: ExpiredAt stores the "expired_at" field value.
	ExpiredAt string `json:"expired_at,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}

// ConnectedAccountSummaryState holds structured response data returned by the Composio API (authScheme, val).
type ConnectedAccountSummaryState struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// Val: Val stores the "val" field value.
	Val *ConnectedAccountSummaryStateVal `json:"val"`
}

// ConnectedAccountSummary holds structured response data returned by the Composio API (alias, authScheme, auth_config, created_at, and more).
type ConnectedAccountSummary struct {
	// Alias: A user-defined alias for the connected account.
	Alias string `json:"alias"`
	// AuthScheme: Duplicates state.authScheme. Kept for backward compatibility with existing readers; use state.authScheme instead.
	AuthScheme string `json:"authScheme,omitzero"`
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *ConnectedAccountSummaryAuthConfig `json:"auth_config"`
	// CreatedAt: The created at of the connection.
	CreatedAt string `json:"created_at"`
	// Data: This is deprecated, use `state` instead.
	Data json.RawMessage `json:"data"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ID: The id of the connection.
	ID string `json:"id"`
	// IsDisabled: Whether the connection is disabled.
	IsDisabled bool `json:"is_disabled"`
	// State: The state of the connection.
	State *ConnectedAccountSummaryState `json:"state"`
	// Status: The status of the connection.
	Status string `json:"status"`
	// StatusReason: The reason the connection status changed.
	StatusReason string `json:"status_reason"`
	// TestRequestEndpoint: The endpoint to make test request for verification.
	TestRequestEndpoint string `json:"test_request_endpoint,omitzero"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateResponseToolkit `json:"toolkit"`
	// UpdatedAt: The updated at of the connection.
	UpdatedAt string `json:"updated_at"`
	// UserID: This is deprecated, we will not be providing userId from this api anymore, you will only be able to read via userId not get it back.
	UserID string `json:"user_id,omitzero"`
	// WordID: A short, token-friendly identifier for multi-account disambiguation, typically toolkit-prefixed with 1-2 words (e.g., "gmail_red-castle").
	WordID string `json:"word_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ConnectedAccountSummary, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ConnectedAccountSummary) UnmarshalJSON(data []byte) error {
	type alias ConnectedAccountSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ConnectedAccountSummary, merging preserved Extra fields.
func (v ConnectedAccountSummary) MarshalJSON() ([]byte, error) {
	type alias ConnectedAccountSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// ConnectedAccountCreateRequestAuthConfig carries JSON request parameters sent to the Composio API (id).
type ConnectedAccountCreateRequestAuthConfig struct {
	// ID: The auth config id of the app (must be a valid auth config id).
	ID string `json:"id"`
}

// ConnectedAccountCreateRequestForShared carries JSON request parameters sent to the Composio API (allow_all_users, allowed_user_ids, not_allowed_user_ids).
type ConnectedAccountCreateRequestForShared struct {
	// AllowAllUsers: Wildcard "any user_id in the project" allow toggle.
	AllowAllUsers *bool `json:"allow_all_users,omitzero"`
	// AllowedUserIDs: Explicit allow list of user_ids who can use this SHARED connection.
	AllowedUserIDs []string `json:"allowed_user_ids,omitzero"`
	// NotAllowedUserIDs: Explicit deny list.
	NotAllowedUserIDs []string `json:"not_allowed_user_ids,omitzero"`
}

// ConnectedAccountCreateRequestExperimental carries JSON request parameters sent to the Composio API (account_type, acl_config_for_shared).
type ConnectedAccountCreateRequestExperimental struct {
	// AccountType: Sharing model for this connected account.
	AccountType string `json:"account_type,omitzero"`
	// ACLConfigForShared: Access control for SHARED connections.
	ACLConfigForShared *ConnectedAccountCreateRequestForShared `json:"acl_config_for_shared,omitzero"`
}

// ConnectedAccountCreateRequestStateVal carries JSON request parameters sent to the Composio API (COMPANYDOMAIN, account_id, account_url, api_url, and more).
type ConnectedAccountCreateRequestStateVal struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// AuthURI: AuthURI stores the "authUri" field value.
	AuthURI string `json:"authUri,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callbackUrl" field value.
	CallbackURL string `json:"callbackUrl,omitzero"`
	// CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
	CallbackURLAlt string `json:"callback_url,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// Error: Error stores the "error" field value.
	Error string `json:"error,omitzero"`
	// ErrorDescription: ErrorDescription stores the "error_description" field value.
	ErrorDescription string `json:"error_description,omitzero"`
	// ExpiredAt: ExpiredAt stores the "expired_at" field value.
	ExpiredAt string `json:"expired_at,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}

// ConnectedAccountCreateRequestConnectionState carries JSON request parameters sent to the Composio API (authScheme, val).
type ConnectedAccountCreateRequestConnectionState struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// Val: Val stores the "val" field value.
	Val *ConnectedAccountCreateRequestStateVal `json:"val"`
}

// ConnectedAccountCreateRequestConnection carries JSON request parameters sent to the Composio API (alias, callback_url, data, deprecated_is_v1_rerouted, and more).
type ConnectedAccountCreateRequestConnection struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// CallbackURL: The URL to redirect to after connection completion.
	CallbackURL string `json:"callback_url,omitzero"`
	// Data: DEPRECATED: This parameter will be removed in a future version.
	Data json.RawMessage `json:"data,omitzero"`
	// DeprecatedIsV1Rerouted: DEPRECATED: This parameter will be removed in a future version.
	DeprecatedIsV1Rerouted *bool `json:"deprecated_is_v1_rerouted,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountCreateRequestExperimental `json:"experimental,omitzero"`
	// RedirectURI: DEPRECATED: This parameter will be removed in a future version.
	RedirectURI string `json:"redirect_uri,omitzero"`
	// State: The state of the connected account.
	State *ConnectedAccountCreateRequestConnectionState `json:"state,omitzero"`
	// UserID: The user id of the connected account.
	UserID string `json:"user_id,omitzero"`
}

// ConnectedAccountCreateRequest carries JSON request parameters sent to the Composio API (auth_config, connection).
type ConnectedAccountCreateRequest struct {
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *ConnectedAccountCreateRequestAuthConfig `json:"auth_config"`
	// Connection: Connection stores the "connection" field value.
	Connection *ConnectedAccountCreateRequestConnection `json:"connection"`
}

// ConnectedAccountCreateResponse holds structured response data returned by the Composio API (connectionData, experimental, id, redirect_uri, and more).
type ConnectedAccountCreateResponse struct {
	// ConnectionData: The connection data of the connected account.
	ConnectionData *ConnectedAccountSummaryState `json:"connectionData"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ID: The id of the connected account.
	ID string `json:"id"`
	// RedirectURI: DEPRECATED: This field will be removed in a future version.
	RedirectURI string `json:"redirect_uri"`
	// RedirectURL: DEPRECATED: This field will be removed in a future version.
	RedirectURL string `json:"redirect_url"`
	// Status: DEPRECATED: This field will be removed in a future version.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ConnectedAccountCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ConnectedAccountCreateResponse) UnmarshalJSON(data []byte) error {
	type alias ConnectedAccountCreateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ConnectedAccountCreateResponse, merging preserved Extra fields.
func (v ConnectedAccountCreateResponse) MarshalJSON() ([]byte, error) {
	type alias ConnectedAccountCreateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// CompleteAuthRequest carries JSON request parameters sent to the Composio API (session_uri, user_id).
type CompleteAuthRequest struct {
	// SessionURI: The opaque session URI received on the verifier redirect.
	SessionURI string `json:"session_uri"`
	// UserID: The user this connection was initiated for.
	UserID string `json:"user_id"`
}

// CompleteAuthResponse holds structured response data returned by the Composio API (connected_account_id, toolkit_slug).
type CompleteAuthResponse struct {
	// ConnectedAccountID: The connection that was completed.
	ConnectedAccountID string `json:"connected_account_id"`
	// ToolkitSlug: The toolkit the connection belongs to.
	ToolkitSlug string `json:"toolkit_slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CompleteAuthResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *CompleteAuthResponse) UnmarshalJSON(data []byte) error {
	type alias CompleteAuthResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CompleteAuthResponse, merging preserved Extra fields.
func (v CompleteAuthResponse) MarshalJSON() ([]byte, error) {
	type alias CompleteAuthResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ConnectLinkRequestConnectionDataAuthedUser carries JSON request parameters sent to the Composio API (access_token, scope).
type ConnectLinkRequestConnectionDataAuthedUser struct {
	// AccessToken: AccessToken stores the "access_token" field value.
	AccessToken Secret `json:"access_token,omitzero"`
	// Scope: Scope stores the "scope" field value.
	Scope string `json:"scope,omitzero"`
}

// ConnectLinkRequestConnectionData carries JSON request parameters sent to the Composio API (COMPANYDOMAIN, access_token, account_id, account_url, and more).
type ConnectLinkRequestConnectionData struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccessToken: AccessToken stores the "access_token" field value.
	AccessToken Secret `json:"access_token,omitzero"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIKey: APIKey stores the "api_key" field value.
	APIKey Secret `json:"api_key,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// ApplicationID: ApplicationID stores the "application_id" field value.
	ApplicationID string `json:"application_id,omitzero"`
	// AuthURI: AuthURI stores the "authUri" field value.
	AuthURI string `json:"authUri,omitzero"`
	// AuthedUser: for slack user scopes.
	AuthedUser *ConnectLinkRequestConnectionDataAuthedUser `json:"authed_user,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
	BasicEncoded string `json:"basic_encoded,omitzero"`
	// BearerToken: BearerToken stores the "bearer_token" field value.
	BearerToken Secret `json:"bearer_token,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callbackUrl" field value.
	CallbackURL string `json:"callbackUrl,omitzero"`
	// CallbackURLAlt: CallbackURLAlt stores the "callback_url" field value.
	CallbackURLAlt string `json:"callback_url,omitzero"`
	// ClientID: Dynamically registered client ID.
	ClientID string `json:"client_id,omitzero"`
	// ClientIDIssuedAt: ClientIDIssuedAt stores the "client_id_issued_at" field value.
	ClientIDIssuedAt *float64 `json:"client_id_issued_at,omitzero"`
	// ClientSecret: Dynamically registered client secret.
	ClientSecret Secret `json:"client_secret,omitzero"`
	// ClientSecretExpiresAt: ClientSecretExpiresAt stores the "client_secret_expires_at" field value.
	ClientSecretExpiresAt *float64 `json:"client_secret_expires_at,omitzero"`
	// CodeVerifier: CodeVerifier stores the "code_verifier" field value.
	CodeVerifier string `json:"code_verifier,omitzero"`
	// ComposioLinkRedirectURL: ComposioLinkRedirectURL stores the "composio_link_redirect_url" field value.
	ComposioLinkRedirectURL string `json:"composio_link_redirect_url,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
	CredentialsJSON string `json:"credentials_json,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DevKey: DevKey stores the "devKey" field value.
	DevKey string `json:"devKey,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// Error: Error stores the "error" field value.
	Error string `json:"error,omitzero"`
	// ErrorDescription: ErrorDescription stores the "error_description" field value.
	ErrorDescription string `json:"error_description,omitzero"`
	// ExpiredAt: ExpiredAt stores the "expired_at" field value.
	ExpiredAt string `json:"expired_at,omitzero"`
	// ExpiresAt: ExpiresAt stores the "expires_at" field value.
	ExpiresAt string `json:"expires_at,omitzero"`
	// ExpiresIn: ExpiresIn stores the "expires_in" field value.
	ExpiresIn json.RawMessage `json:"expires_in,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// ExtraTokenData: ExtraTokenData stores the "extra_token_data" field value.
	ExtraTokenData json.RawMessage `json:"extra_token_data,omitzero"`
	// FinalRedirectURI: FinalRedirectURI stores the "finalRedirectUri" field value.
	FinalRedirectURI string `json:"finalRedirectUri,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
	GenericAPIKey Secret `json:"generic_api_key,omitzero"`
	// IDToken: IDToken stores the "id_token" field value.
	IDToken Secret `json:"id_token,omitzero"`
	// InstallationID: InstallationID stores the "installation_id" field value.
	InstallationID string `json:"installation_id,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// LongRedirectURL: Whether to return the redirect url without shortening.
	LongRedirectURL *bool `json:"long_redirect_url,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// Password: Password stores the "password" field value.
	Password Secret `json:"password,omitzero"`
	// PrivateKey: PrivateKey stores the "private_key" field value.
	PrivateKey Secret `json:"private_key,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// RefreshToken: RefreshToken stores the "refresh_token" field value.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// RevokedAt: RevokedAt stores the "revoked_at" field value.
	RevokedAt string `json:"revoked_at,omitzero"`
	// Scope: Scope stores the "scope" field value.
	Scope json.RawMessage `json:"scope,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// SessionID: SessionID stores the "sessionId" field value.
	SessionID string `json:"sessionId,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// StatePrefix: The oauth2 state prefix for the connection.
	StatePrefix string `json:"state_prefix,omitzero"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Token: Token stores the "token" field value.
	Token Secret `json:"token,omitzero"`
	// TokenType: TokenType stores the "token_type" field value.
	TokenType string `json:"token_type,omitzero"`
	// Username: Username stores the "username" field value.
	Username string `json:"username,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// WebhookSignature: WebhookSignature stores the "webhook_signature" field value.
	WebhookSignature string `json:"webhook_signature,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}

// ConnectLinkRequest carries JSON request parameters sent to the Composio API (alias, auth_config_id, callback_url, connection_data, and more).
type ConnectLinkRequest struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// AuthConfigID: The auth config id to create a link for.
	AuthConfigID string `json:"auth_config_id"`
	// CallbackURL: The callback url to create a link for.
	CallbackURL string `json:"callback_url,omitzero"`
	// ConnectionData: Optional data to pre-fill connection fields with default values.
	ConnectionData *ConnectLinkRequestConnectionData `json:"connection_data,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountCreateRequestExperimental `json:"experimental,omitzero"`
	// UserID: The user id to create a link for.
	UserID string `json:"user_id"`
}

// ConnectLinkResponse holds structured response data returned by the Composio API (connected_account_id, experimental, expires_at, link_token, and more).
type ConnectLinkResponse struct {
	// ConnectedAccountID: The connected account ID that was created.
	ConnectedAccountID string `json:"connected_account_id"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ExpiresAt: ISO timestamp when the link expires.
	ExpiresAt string `json:"expires_at"`
	// LinkToken: The generated link token for the auth session.
	LinkToken Secret `json:"link_token"`
	// RedirectURL: The redirect URI to send users to for authentication.
	RedirectURL string `json:"redirect_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ConnectLinkResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ConnectLinkResponse) UnmarshalJSON(data []byte) error {
	type alias ConnectLinkResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ConnectLinkResponse, merging preserved Extra fields.
func (v ConnectLinkResponse) MarshalJSON() ([]byte, error) {
	type alias ConnectLinkResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// AccountStatusRequest carries JSON request parameters sent to the Composio API (enabled).
type AccountStatusRequest struct {
	// Enabled: Set to true to enable the account or false to disable it.
	Enabled bool `json:"enabled"`
}

// SuccessResult holds a minimal success-flag response returned by the Composio API.
type SuccessResult struct {
	// Success: Indicates whether the operation succeeded.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SuccessResult, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SuccessResult) UnmarshalJSON(data []byte) error {
	type alias SuccessResult
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SuccessResult, merging preserved Extra fields.
func (v SuccessResult) MarshalJSON() ([]byte, error) {
	type alias SuccessResult
	return marshalWithExtra(alias(v), v.Extra)
}

// ConnectedAccountDeleteResponse holds structured response data returned by the Composio API (revoke_job_id, success).
type ConnectedAccountDeleteResponse struct {
	// RevokeJobID: Identifier of the background revoke job started for this delete.
	RevokeJobID string `json:"revoke_job_id,omitzero"`
	// Success: Indicates whether the connected account was successfully deleted.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ConnectedAccountDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ConnectedAccountDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias ConnectedAccountDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ConnectedAccountDeleteResponse, merging preserved Extra fields.
func (v ConnectedAccountDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias ConnectedAccountDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ConnectedAccount holds structured response data returned by the Composio API (alias, authScheme, auth_config, created_at, and more).
type ConnectedAccount struct {
	// Alias: A user-defined alias for the connected account.
	Alias string `json:"alias"`
	// AuthScheme: Duplicates state.authScheme. Kept for backward compatibility with existing readers; use state.authScheme instead.
	AuthScheme string `json:"authScheme,omitzero"`
	// AuthConfig: AuthConfig stores the "auth_config" field value.
	AuthConfig *ConnectedAccountSummaryAuthConfig `json:"auth_config"`
	// CreatedAt: The created at of the connection.
	CreatedAt string `json:"created_at"`
	// Data: This is deprecated, use `state` instead.
	Data json.RawMessage `json:"data"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// ID: The id of the connection.
	ID string `json:"id"`
	// IsDisabled: Whether the connection is disabled.
	IsDisabled bool `json:"is_disabled"`
	// Params: The initialization data of the connection, including configuration parameters.
	Params json.RawMessage `json:"params"`
	// RequestedScopes: OAuth scopes requested when this connection was most recently initiated (create or refresh).
	RequestedScopes []string `json:"requested_scopes,omitzero"`
	// RequestedUserScopes: OAuth user-token scopes requested at the most recent initiation.
	RequestedUserScopes []string `json:"requested_user_scopes,omitzero"`
	// State: The state of the connection.
	State *ConnectedAccountSummaryState `json:"state"`
	// Status: The status of the connection.
	Status string `json:"status"`
	// StatusReason: The reason the connection status changed.
	StatusReason string `json:"status_reason"`
	// TestRequestEndpoint: The endpoint to make test request for verification.
	TestRequestEndpoint string `json:"test_request_endpoint,omitzero"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *AuthConfigCreateResponseToolkit `json:"toolkit"`
	// UpdatedAt: The updated at of the connection.
	UpdatedAt string `json:"updated_at"`
	// UserID: This is deprecated, we will not be providing userId from this api anymore, you will only be able to read via userId not get it back.
	UserID string `json:"user_id,omitzero"`
	// WordID: A short, token-friendly identifier for multi-account disambiguation, typically toolkit-prefixed with 1-2 words (e.g., "gmail_red-castle").
	WordID string `json:"word_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ConnectedAccount, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ConnectedAccount) UnmarshalJSON(data []byte) error {
	type alias ConnectedAccount
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ConnectedAccount, merging preserved Extra fields.
func (v ConnectedAccount) MarshalJSON() ([]byte, error) {
	type alias ConnectedAccount
	return marshalWithExtra(alias(v), v.Extra)
}

// ConnectedAccountUpdateRequestStateVal carries JSON request parameters sent to the Composio API (api_key, api_key_prefix, application_id, basic_encoded, and more).
type ConnectedAccountUpdateRequestStateVal struct {
	// APIKey: APIKey stores the "api_key" field value.
	APIKey Secret `json:"api_key,omitzero"`
	// APIKeyPrefix: APIKeyPrefix stores the "api_key_prefix" field value.
	APIKeyPrefix string `json:"api_key_prefix,omitzero"`
	// ApplicationID: ApplicationID stores the "application_id" field value.
	ApplicationID string `json:"application_id,omitzero"`
	// BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
	BasicEncoded string `json:"basic_encoded,omitzero"`
	// BearerToken: BearerToken stores the "bearer_token" field value.
	BearerToken Secret `json:"bearer_token,omitzero"`
	// CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
	CredentialsJSON string `json:"credentials_json,omitzero"`
	// GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
	GenericAPIKey Secret `json:"generic_api_key,omitzero"`
	// GenericID: GenericID stores the "generic_id" field value.
	GenericID string `json:"generic_id,omitzero"`
	// GenericSecret: GenericSecret stores the "generic_secret" field value.
	GenericSecret Secret `json:"generic_secret,omitzero"`
	// GenericToken: GenericToken stores the "generic_token" field value.
	GenericToken Secret `json:"generic_token,omitzero"`
	// InstallationID: InstallationID stores the "installation_id" field value.
	InstallationID string `json:"installation_id,omitzero"`
	// Password: Password stores the "password" field value.
	Password Secret `json:"password,omitzero"`
	// PrivateKey: PrivateKey stores the "private_key" field value.
	PrivateKey Secret `json:"private_key,omitzero"`
	// Token: Token stores the "token" field value.
	Token Secret `json:"token,omitzero"`
	// UserAgent: UserAgent stores the "user_agent" field value.
	UserAgent string `json:"user_agent,omitzero"`
	// Username: Username stores the "username" field value.
	Username string `json:"username,omitzero"`
}

// ConnectedAccountUpdateRequestConnectionState carries JSON request parameters sent to the Composio API (authScheme, val).
type ConnectedAccountUpdateRequestConnectionState struct {
	// AuthScheme: The auth scheme of the connected account.
	AuthScheme string `json:"authScheme"`
	// Val: Credential fields to update.
	Val *ConnectedAccountUpdateRequestStateVal `json:"val"`
}

// ConnectedAccountUpdateRequestConnection carries JSON request parameters sent to the Composio API (state).
type ConnectedAccountUpdateRequestConnection struct {
	// State: State stores the "state" field value.
	State *ConnectedAccountUpdateRequestConnectionState `json:"state"`
}

// ConnectedAccountUpdateRequestExperimental carries JSON request parameters sent to the Composio API (acl_config_for_shared).
type ConnectedAccountUpdateRequestExperimental struct {
	// ACLConfigForShared: Access control for SHARED connections.
	ACLConfigForShared *ConnectedAccountCreateRequestForShared `json:"acl_config_for_shared,omitzero"`
}

// ConnectedAccountUpdateRequest carries JSON request parameters sent to the Composio API (alias, connection, experimental).
type ConnectedAccountUpdateRequest struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// Connection: Connection stores the "connection" field value.
	Connection *ConnectedAccountUpdateRequestConnection `json:"connection,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountUpdateRequestExperimental `json:"experimental,omitzero"`
}

// ConnectedAccountUpdateResponse holds structured response data returned by the Composio API (id, status, success).
type ConnectedAccountUpdateResponse struct {
	// ID: The unique identifier of the updated connected account.
	ID string `json:"id"`
	// Status: The current status of the connected account after the update (ACTIVE, EXPIRED, INACTIVE, etc.).
	Status string `json:"status"`
	// Success: Whether the update was successful.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ConnectedAccountUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ConnectedAccountUpdateResponse) UnmarshalJSON(data []byte) error {
	type alias ConnectedAccountUpdateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ConnectedAccountUpdateResponse, merging preserved Extra fields.
func (v ConnectedAccountUpdateResponse) MarshalJSON() ([]byte, error) {
	type alias ConnectedAccountUpdateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// AccountRefreshRequest carries JSON request parameters sent to the Composio API (redirect_url).
type AccountRefreshRequest struct {
	// RedirectURL: RedirectURL stores the "redirect_url" field value.
	RedirectURL string `json:"redirect_url,omitzero"`
}

// AccountRefreshResponse holds structured response data returned by the Composio API (id, redirect_url, status).
type AccountRefreshResponse struct {
	// ID: The unique identifier of the connected account.
	ID string `json:"id"`
	// RedirectURL: The URL to which the user should be redirected to complete the authentication process (null for auth schemes that do not require redirection).
	RedirectURL string `json:"redirect_url"`
	// Status: The current status of the connected account (e.g., active, pending, failed).
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AccountRefreshResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AccountRefreshResponse) UnmarshalJSON(data []byte) error {
	type alias AccountRefreshResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AccountRefreshResponse, merging preserved Extra fields.
func (v AccountRefreshResponse) MarshalJSON() ([]byte, error) {
	type alias AccountRefreshResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// AccountRevokeResponseConnectedAccount holds structured response data returned by the Composio API (id, status).
type AccountRevokeResponseConnectedAccount struct {
	// ID: The unique identifier of the connected account.
	ID string `json:"id"`
	// Status: The connection status after this call (REVOKED on success).
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AccountRevokeResponseConnectedAccount, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AccountRevokeResponseConnectedAccount) UnmarshalJSON(data []byte) error {
	type alias AccountRevokeResponseConnectedAccount
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AccountRevokeResponseConnectedAccount, merging preserved Extra fields.
func (v AccountRevokeResponseConnectedAccount) MarshalJSON() ([]byte, error) {
	type alias AccountRevokeResponseConnectedAccount
	return marshalWithExtra(alias(v), v.Extra)
}

// AccountRevokeResponse holds structured response data returned by the Composio API (connected_account, revoked_tokens).
type AccountRevokeResponse struct {
	// ConnectedAccount: ConnectedAccount stores the "connected_account" field value.
	ConnectedAccount *AccountRevokeResponseConnectedAccount `json:"connected_account"`
	// RevokedTokens: Tokens revoked at the provider on this call.
	RevokedTokens []string `json:"revoked_tokens"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AccountRevokeResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *AccountRevokeResponse) UnmarshalJSON(data []byte) error {
	type alias AccountRevokeResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes AccountRevokeResponse, merging preserved Extra fields.
func (v AccountRevokeResponse) MarshalJSON() ([]byte, error) {
	type alias AccountRevokeResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// CustomToolkitCreateRequestGenericID carries JSON request parameters sent to the Composio API (description, display_name).
type CustomToolkitCreateRequestGenericID struct {
	// Description: Help text below the input.
	Description string `json:"description,omitzero"`
	// DisplayName: Label shown to the user connecting their account.
	DisplayName string `json:"display_name"`
}

// CustomToolkitCreateRequestAdditionalFields carries JSON request parameters sent to the Composio API (generic_id).
type CustomToolkitCreateRequestAdditionalFields struct {
	// GenericID: GenericID stores the "generic_id" field value.
	GenericID *CustomToolkitCreateRequestGenericID `json:"generic_id"`
}

// CustomToolkitCreateRequestAuthSchemesItem carries JSON request parameters sent to the Composio API (additional_fields, api_key_field, discovery_url, headers, and more).
type CustomToolkitCreateRequestAuthSchemesItem struct {
	// AdditionalFields: Additional values each user enters when connecting.
	AdditionalFields *CustomToolkitCreateRequestAdditionalFields `json:"additional_fields,omitzero"`
	// APIKeyField: Label and help text for the API key input on the connect page.
	APIKeyField *CustomToolkitCreateRequestGenericID `json:"api_key_field,omitzero"`
	// DiscoveryURL: OAuth authorization server metadata URL, for example https://<auth server host>/.well-known/oauth-authorization-server. Use the URL your.
	DiscoveryURL string `json:"discovery_url"`
	// Headers: Headers sent to the MCP server.
	Headers json.RawMessage `json:"headers"`
	// Mode: Mode stores the "mode" field value.
	Mode string `json:"mode"`
}

// CustomToolkitCreateRequestLogoFile carries JSON request parameters sent to the Composio API (content, mime_type).
type CustomToolkitCreateRequestLogoFile struct {
	// Content: Base64-encoded image, max 3MB decoded.
	Content string `json:"content"`
	// MIMEType: Image MIME type.
	MIMEType string `json:"mime_type"`
}

// CustomToolkitCreateRequest carries JSON request parameters sent to the Composio API (auth_schemes, callback_url, logo_file, mcp_url, and more).
type CustomToolkitCreateRequest struct {
	// AuthSchemes: How users authenticate to the MCP server.
	AuthSchemes []CustomToolkitCreateRequestAuthSchemesItem `json:"auth_schemes"`
	// CallbackURL: URL to send the user to after they connect.
	CallbackURL string `json:"callback_url,omitzero"`
	// LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
	LogoFile *CustomToolkitCreateRequestLogoFile `json:"logo_file,omitzero"`
	// MCPURL: MCP server URL.
	MCPURL string `json:"mcp_url"`
	// Name: Display name of the toolkit.
	Name string `json:"name"`
	// UserID: "all" to share the toolkit with every user in the project, or a user ID to make it private to that user.
	UserID string `json:"user_id"`
}

// CustomToolkitCreateResponseConnectLink holds structured response data returned by the Composio API (connected_account_id, expires_at, redirect_url).
type CustomToolkitCreateResponseConnectLink struct {
	// ConnectedAccountID: Connected account for the user.
	ConnectedAccountID string `json:"connected_account_id"`
	// ExpiresAt: When the link expires (ISO 8601).
	ExpiresAt string `json:"expires_at"`
	// RedirectURL: Hosted connect page.
	RedirectURL string `json:"redirect_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CustomToolkitCreateResponseConnectLink, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *CustomToolkitCreateResponseConnectLink) UnmarshalJSON(data []byte) error {
	type alias CustomToolkitCreateResponseConnectLink
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CustomToolkitCreateResponseConnectLink, merging preserved Extra fields.
func (v CustomToolkitCreateResponseConnectLink) MarshalJSON() ([]byte, error) {
	type alias CustomToolkitCreateResponseConnectLink
	return marshalWithExtra(alias(v), v.Extra)
}

// CustomToolkitCreateResponse holds structured response data returned by the Composio API (connect_link, slug).
type CustomToolkitCreateResponse struct {
	// ConnectLink: Link for a private toolkit's user to connect.
	ConnectLink *CustomToolkitCreateResponseConnectLink `json:"connect_link"`
	// Slug: Slug of the created toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CustomToolkitCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *CustomToolkitCreateResponse) UnmarshalJSON(data []byte) error {
	type alias CustomToolkitCreateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CustomToolkitCreateResponse, merging preserved Extra fields.
func (v CustomToolkitCreateResponse) MarshalJSON() ([]byte, error) {
	type alias CustomToolkitCreateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// CustomToolkitSyncRequest carries JSON request parameters sent to the Composio API (connected_account_id, slug).
type CustomToolkitSyncRequest struct {
	// ConnectedAccountID: The unique identifier for the connected account.
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// Slug: Toolkit slug to sync.
	Slug string `json:"slug"`
}

// CustomToolkitSyncResponse holds structured response data returned by the Composio API (slug, synced_count, version).
type CustomToolkitSyncResponse struct {
	// Slug: Synced toolkit slug.
	Slug string `json:"slug"`
	// SyncedCount: Number of tools synced for toolkit.
	SyncedCount float64 `json:"synced_count"`
	// Version: Version of the toolkit created after sync.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CustomToolkitSyncResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *CustomToolkitSyncResponse) UnmarshalJSON(data []byte) error {
	type alias CustomToolkitSyncResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CustomToolkitSyncResponse, merging preserved Extra fields.
func (v CustomToolkitSyncResponse) MarshalJSON() ([]byte, error) {
	type alias CustomToolkitSyncResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// CustomToolkitUpsertRequestToolkitConfig carries JSON request parameters sent to the Composio API (auth_schemes, logo_file, mcp_url, name).
type CustomToolkitUpsertRequestToolkitConfig struct {
	// AuthSchemes: How users authenticate to the MCP server.
	AuthSchemes []CustomToolkitCreateRequestAuthSchemesItem `json:"auth_schemes"`
	// LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
	LogoFile *CustomToolkitCreateRequestLogoFile `json:"logo_file,omitzero"`
	// MCPURL: MCP server URL.
	MCPURL string `json:"mcp_url"`
	// Name: Display name of the toolkit.
	Name string `json:"name"`
}

// CustomToolkitUpsertRequest carries JSON request parameters sent to the Composio API (slug, toolkit_config).
type CustomToolkitUpsertRequest struct {
	// Slug: Unique slug identifier for the toolkit.
	Slug string `json:"slug"`
	// ToolkitConfig: ToolkitConfig stores the "toolkit_config" field value.
	ToolkitConfig *CustomToolkitUpsertRequestToolkitConfig `json:"toolkit_config"`
}

// CustomToolkitUpsertResponse holds the result returned after upserting a custom toolkit.
type CustomToolkitUpsertResponse struct {
	// Slug: The unique key of the upserted custom toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CustomToolkitUpsertResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *CustomToolkitUpsertResponse) UnmarshalJSON(data []byte) error {
	type alias CustomToolkitUpsertResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CustomToolkitUpsertResponse, merging preserved Extra fields.
func (v CustomToolkitUpsertResponse) MarshalJSON() ([]byte, error) {
	type alias CustomToolkitUpsertResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// CustomToolkitDeleteResponse holds structured response data returned by the Composio API (auth_configs_deleted, connected_accounts_deleted, deleted, revoke_job_ids, and more).
type CustomToolkitDeleteResponse struct {
	// AuthConfigsDeleted: Number of auth configs deleted.
	AuthConfigsDeleted float64 `json:"auth_configs_deleted"`
	// ConnectedAccountsDeleted: Number of connected accounts deleted.
	ConnectedAccountsDeleted float64 `json:"connected_accounts_deleted"`
	// Deleted: Whether the toolkit was deleted.
	Deleted bool `json:"deleted"`
	// RevokeJobIDs: Background revoke jobs started for this delete, one per auth config.
	RevokeJobIDs []string `json:"revoke_job_ids"`
	// Slug: Slug of the deleted toolkit.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CustomToolkitDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *CustomToolkitDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias CustomToolkitDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes CustomToolkitDeleteResponse, merging preserved Extra fields.
func (v CustomToolkitDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias CustomToolkitDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// CustomToolkitUpdateRequest carries JSON request parameters sent to the Composio API (api_key_field, logo_file, name, user_id).
type CustomToolkitUpdateRequest struct {
	// APIKeyField: Label and help text for the API key input on the connect page.
	APIKeyField *CustomToolkitCreateRequestGenericID `json:"api_key_field,omitzero"`
	// LogoFile: Square PNG or JPEG logo, 256-1024px, max 3MB.
	LogoFile *CustomToolkitCreateRequestLogoFile `json:"logo_file,omitzero"`
	// Name: Display name of the toolkit.
	Name string `json:"name,omitzero"`
	// UserID: The user the toolkit is private to.
	UserID string `json:"user_id,omitzero"`
}

// FileEntry holds structured response data returned by the Composio API (filename, md5, mimetype, tool_slug, and more).
type FileEntry struct {
	// Filename: Name of the original file.
	Filename string `json:"filename"`
	// MD5: MD5 hash of the file for integrity verification.
	MD5 string `json:"md5"`
	// Mimetype: Mime type of the original file.
	Mimetype string `json:"mimetype"`
	// ToolSlug: Slug of the action where this file belongs to.
	ToolSlug string `json:"tool_slug"`
	// ToolkitSlug: Slug of the app where this file belongs to.
	ToolkitSlug string `json:"toolkit_slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes FileEntry, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *FileEntry) UnmarshalJSON(data []byte) error {
	type alias FileEntry
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes FileEntry, merging preserved Extra fields.
func (v FileEntry) MarshalJSON() ([]byte, error) {
	type alias FileEntry
	return marshalWithExtra(alias(v), v.Extra)
}

// FileUploadRequest carries JSON request parameters sent to the Composio API (filename, md5, mimetype, tool_slug, and more).
type FileUploadRequest struct {
	// Filename: Name of the original file.
	Filename string `json:"filename"`
	// MD5: MD5 hash of the file for integrity verification.
	MD5 string `json:"md5"`
	// Mimetype: Mime type of the original file.
	Mimetype string `json:"mimetype"`
	// ToolSlug: Slug of the action where this file belongs to.
	ToolSlug string `json:"tool_slug"`
	// ToolkitSlug: Slug of the app where this file belongs to.
	ToolkitSlug string `json:"toolkit_slug"`
}

// FileUploadResponseMetadata holds structured response data returned by the Composio API (storage_backend).
type FileUploadResponseMetadata struct {
	// StorageBackend: Storage backend used for the file.
	StorageBackend string `json:"storage_backend"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes FileUploadResponseMetadata, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *FileUploadResponseMetadata) UnmarshalJSON(data []byte) error {
	type alias FileUploadResponseMetadata
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes FileUploadResponseMetadata, merging preserved Extra fields.
func (v FileUploadResponseMetadata) MarshalJSON() ([]byte, error) {
	type alias FileUploadResponseMetadata
	return marshalWithExtra(alias(v), v.Extra)
}

// FileUploadResponse holds structured response data returned by the Composio API (id, key, metadata, newPresignedUrl, and more).
type FileUploadResponse struct {
	// ID: ID of the request file.
	ID string `json:"id"`
	// Key: Object storage upload location.
	Key string `json:"key"`
	// Metadata: Metadata stores the "metadata" field value.
	Metadata *FileUploadResponseMetadata `json:"metadata"`
	// NewPresignedURL: [DEPRECATED] Use new_presigned_url instead.
	NewPresignedURL string `json:"newPresignedUrl"`
	// NewPresignedURLAlt: Presigned URL for upload.
	NewPresignedURLAlt string `json:"new_presigned_url"`
	// Type: [DEPRECATED] Indicates this is a new file that needs to be uploaded.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes FileUploadResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *FileUploadResponse) UnmarshalJSON(data []byte) error {
	type alias FileUploadResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes FileUploadResponse, merging preserved Extra fields.
func (v FileUploadResponse) MarshalJSON() ([]byte, error) {
	type alias FileUploadResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// KeyringTransferKeysResponseKeysItem holds structured response data returned by the Composio API (alg, e, kid, kty, and more).
type KeyringTransferKeysResponseKeysItem struct {
	// Alg: Key-management algorithm for the JWE.
	Alg string `json:"alg"`
	// E: RSA public exponent, base64url-encoded.
	E string `json:"e"`
	// Kid: Key identifier.
	Kid string `json:"kid"`
	// Kty: Key type.
	Kty string `json:"kty"`
	// N: RSA modulus, base64url-encoded.
	N string `json:"n"`
	// Pub: ML-KEM-1024 public key, base64url-encoded.
	Pub string `json:"pub"`
	// Use: Key use.
	Use string `json:"use"`
}

// KeyringTransferKeysResponse holds structured response data returned by the Composio API (active_kid, keys, success).
type KeyringTransferKeysResponse struct {
	// ActiveKid: The `kid` of the key to seal new secrets to.
	ActiveKid string `json:"active_kid"`
	// Keys: Every currently accepted transfer key, newest first.
	Keys []KeyringTransferKeysResponseKeysItem `json:"keys"`
	// Success: Success stores the "success" field value.
	Success bool `json:"success"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes KeyringTransferKeysResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *KeyringTransferKeysResponse) UnmarshalJSON(data []byte) error {
	type alias KeyringTransferKeysResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes KeyringTransferKeysResponse, merging preserved Extra fields.
func (v KeyringTransferKeysResponse) MarshalJSON() ([]byte, error) {
	type alias KeyringTransferKeysResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ExecutionLogQueryRequestFiltersItem carries JSON request parameters sent to the Composio API (field, operator, value).
type ExecutionLogQueryRequestFiltersItem struct {
	// Field: Field stores the "field" field value.
	Field string `json:"field"`
	// Operator: Operator stores the "operator" field value.
	Operator string `json:"operator"`
	// Value: Value stores the "value" field value.
	Value string `json:"value"`
}

// ExecutionLogQueryRequestTimeRange carries JSON request parameters sent to the Composio API (from, to).
type ExecutionLogQueryRequestTimeRange struct {
	// From: Start time in epoch milliseconds.
	From float64 `json:"from"`
	// To: End time in epoch milliseconds.
	To float64 `json:"to"`
}

// ExecutionLogQueryRequest carries JSON request parameters sent to the Composio API (cursor, filters, limit, order_direction, and more).
type ExecutionLogQueryRequest struct {
	// Cursor: The `next_cursor` from the previous page.
	Cursor string `json:"cursor,omitzero"`
	// Filters: Filters stores the "filters" field value.
	Filters []ExecutionLogQueryRequestFiltersItem `json:"filters,omitzero"`
	// Limit: Limit stores the "limit" field value.
	Limit *float64 `json:"limit,omitzero"`
	// OrderDirection: Order by when each log was written: `desc` newest first, `asc` oldest first.
	OrderDirection string `json:"order_direction,omitzero"`
	// TimeRange: TimeRange stores the "time_range" field value.
	TimeRange *ExecutionLogQueryRequestTimeRange `json:"time_range,omitzero"`
}

// ExecutionLogQueryResponseLogsItemMetadata holds structured response data returned by the Composio API (auth_config_id, credential_source, instant_charge, session_id).
type ExecutionLogQueryResponseLogsItemMetadata struct {
	// AuthConfigID: Auth config of the connected account the execution used.
	AuthConfigID string `json:"auth_config_id,omitzero"`
	// CredentialSource: Credential used for this execution.
	CredentialSource string `json:"credential_source,omitzero"`
	// InstantCharge: Instant charge in USD for this tool, as an exact decimal string.
	InstantCharge string `json:"instant_charge,omitzero"`
	// SessionID: Tool router session the execution ran in.
	SessionID string `json:"session_id,omitzero"`
}

// ExecutionLogQueryResponseLogsItemParent holds structured response data returned by the Composio API (log_id, tool_slug).
type ExecutionLogQueryResponseLogsItemParent struct {
	// LogID: LogID stores the "log_id" field value.
	LogID string `json:"log_id"`
	// ToolSlug: ToolSlug stores the "tool_slug" field value.
	ToolSlug string `json:"tool_slug"`
}

// ExecutionLogQueryResponseLogsItemTimings holds structured response data returned by the Composio API (start_time).
type ExecutionLogQueryResponseLogsItemTimings struct {
	// StartTime: When the execution began, in epoch milliseconds.
	StartTime float64 `json:"start_time"`
}

// ExecutionLogQueryResponseLogsItem holds structured response data returned by the Composio API (id, level, message, metadata, and more).
type ExecutionLogQueryResponseLogsItem struct {
	// ID: ID stores the "id" field value.
	ID string `json:"id"`
	// Level: Level stores the "level" field value.
	Level string `json:"level"`
	// Message: Message stores the "message" field value.
	Message string `json:"message,omitzero"`
	// Metadata: Metadata stores the "metadata" field value.
	Metadata *ExecutionLogQueryResponseLogsItemMetadata `json:"metadata"`
	// Metrics: Metrics stores the "metrics" field value.
	Metrics json.RawMessage `json:"metrics"`
	// Parent: Parent stores the "parent" field value.
	Parent *ExecutionLogQueryResponseLogsItemParent `json:"parent"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Timestamp: ISO 8601 timestamp.
	Timestamp string `json:"timestamp"`
	// Timings: Timings stores the "timings" field value.
	Timings *ExecutionLogQueryResponseLogsItemTimings `json:"timings,omitzero"`
	// Type: Log event type, e.g. tool.execution, trigger.message, connected_account.activated.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ExecutionLogQueryResponseLogsItem, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ExecutionLogQueryResponseLogsItem) UnmarshalJSON(data []byte) error {
	type alias ExecutionLogQueryResponseLogsItem
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ExecutionLogQueryResponseLogsItem, merging preserved Extra fields.
func (v ExecutionLogQueryResponseLogsItem) MarshalJSON() ([]byte, error) {
	type alias ExecutionLogQueryResponseLogsItem
	return marshalWithExtra(alias(v), v.Extra)
}

// ExecutionLogQueryResponse holds structured response data returned by the Composio API (logs, next_cursor).
type ExecutionLogQueryResponse struct {
	// Logs: Logs stores the "logs" field value.
	Logs []ExecutionLogQueryResponseLogsItem `json:"logs"`
	// NextCursor: Opaque cursor for the next page; pass it back as `cursor`.
	NextCursor string `json:"next_cursor"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ExecutionLogQueryResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ExecutionLogQueryResponse) UnmarshalJSON(data []byte) error {
	type alias ExecutionLogQueryResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ExecutionLogQueryResponse, merging preserved Extra fields.
func (v ExecutionLogQueryResponse) MarshalJSON() ([]byte, error) {
	type alias ExecutionLogQueryResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ExecutionLogContext holds structured response data returned by the Composio API (request_id, session_id, trace_id).
type ExecutionLogContext struct {
	// RequestID: RequestID stores the "request_id" field value.
	RequestID string `json:"request_id,omitzero"`
	// SessionID: SessionID stores the "session_id" field value.
	SessionID string `json:"session_id,omitzero"`
	// TraceID: TraceID stores the "trace_id" field value.
	TraceID string `json:"trace_id,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ExecutionLogContext, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ExecutionLogContext) UnmarshalJSON(data []byte) error {
	type alias ExecutionLogContext
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ExecutionLogContext, merging preserved Extra fields.
func (v ExecutionLogContext) MarshalJSON() ([]byte, error) {
	type alias ExecutionLogContext
	return marshalWithExtra(alias(v), v.Extra)
}

// ExecutionLogSource holds structured response data returned by the Composio API (framework, host, language).
type ExecutionLogSource struct {
	// Framework: Framework stores the "framework" field value.
	Framework string `json:"framework,omitzero"`
	// Host: Host stores the "host" field value.
	Host string `json:"host,omitzero"`
	// Language: Language stores the "language" field value.
	Language string `json:"language,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ExecutionLogSource, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ExecutionLogSource) UnmarshalJSON(data []byte) error {
	type alias ExecutionLogSource
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ExecutionLogSource, merging preserved Extra fields.
func (v ExecutionLogSource) MarshalJSON() ([]byte, error) {
	type alias ExecutionLogSource
	return marshalWithExtra(alias(v), v.Extra)
}

// ExecutionLogTimings holds structured response data returned by the Composio API (end_time, start_time).
type ExecutionLogTimings struct {
	// EndTime: Epoch milliseconds.
	EndTime float64 `json:"end_time"`
	// StartTime: Epoch milliseconds.
	StartTime float64 `json:"start_time"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ExecutionLogTimings, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ExecutionLogTimings) UnmarshalJSON(data []byte) error {
	type alias ExecutionLogTimings
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ExecutionLogTimings, merging preserved Extra fields.
func (v ExecutionLogTimings) MarshalJSON() ([]byte, error) {
	type alias ExecutionLogTimings
	return marshalWithExtra(alias(v), v.Extra)
}

// ExecutionLog holds structured response data returned by the Composio API (context, data, id, level, and more).
type ExecutionLog struct {
	// Context: Context stores the "context" field value.
	Context *ExecutionLogContext `json:"context"`
	// Data: Data stores the "data" field value.
	Data json.RawMessage `json:"data"`
	// ID: ID stores the "id" field value.
	ID string `json:"id"`
	// Level: Level stores the "level" field value.
	Level string `json:"level"`
	// Message: Message stores the "message" field value.
	Message string `json:"message,omitzero"`
	// Metadata: Metadata stores the "metadata" field value.
	Metadata *ExecutionLogQueryResponseLogsItemMetadata `json:"metadata"`
	// Metrics: Metrics stores the "metrics" field value.
	Metrics json.RawMessage `json:"metrics"`
	// Parent: Parent stores the "parent" field value.
	Parent *ExecutionLogQueryResponseLogsItemParent `json:"parent"`
	// Source: Source stores the "source" field value.
	Source *ExecutionLogSource `json:"source"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
	// Timestamp: ISO 8601 timestamp.
	Timestamp string `json:"timestamp"`
	// Timings: Timings stores the "timings" field value.
	Timings *ExecutionLogTimings `json:"timings,omitzero"`
	// Type: Log event type, e.g. tool.execution, trigger.message, connected_account.activated.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ExecutionLog, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ExecutionLog) UnmarshalJSON(data []byte) error {
	type alias ExecutionLog
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ExecutionLog, merging preserved Extra fields.
func (v ExecutionLog) MarshalJSON() ([]byte, error) {
	type alias ExecutionLog
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPServerCommands holds structured response data returned by the Composio API (claude, cursor, windsurf).
type MCPServerCommands struct {
	// Claude: Command line instruction for Claude client setup.
	Claude string `json:"claude"`
	// Cursor: Command line instruction for Cursor client setup.
	Cursor string `json:"cursor"`
	// Windsurf: Command line instruction for Windsurf client setup.
	Windsurf string `json:"windsurf"`
}

// MCPAppListResponse holds a paginated list of MCP servers associated with an app.
type MCPAppListResponse struct {
	// CurrentPage: Current page number being returned.
	CurrentPage float64 `json:"current_page"`
	// Items: Array of MCP server configurations.
	Items []MCPServer `json:"items"`
	// TotalPages: Total number of pages in the paginated response.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPAppListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPAppListResponse) UnmarshalJSON(data []byte) error {
	type alias MCPAppListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPAppListResponse, merging preserved Extra fields.
func (v MCPAppListResponse) MarshalJSON() ([]byte, error) {
	type alias MCPAppListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPServerListResponse holds a paginated list of MCP servers in the project.
type MCPServerListResponse struct {
	// CurrentPage: Current page number being returned.
	CurrentPage float64 `json:"current_page"`
	// Items: Array of MCP server configurations.
	Items []MCPServer `json:"items"`
	// TotalPages: Total number of pages in the paginated response.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPServerListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPServerListResponse) UnmarshalJSON(data []byte) error {
	type alias MCPServerListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPServerListResponse, merging preserved Extra fields.
func (v MCPServerListResponse) MarshalJSON() ([]byte, error) {
	type alias MCPServerListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPServerCreateRequest carries JSON request parameters sent to the Composio API (allowed_tools, auth_config_ids, managed_auth_via_composio, name, and more).
type MCPServerCreateRequest struct {
	// AllowedTools: List of tool slugs that should be allowed for this server.
	AllowedTools []string `json:"allowed_tools,omitzero"`
	// AuthConfigIDs: ID references to existing authentication configurations.
	AuthConfigIDs []string `json:"auth_config_ids"`
	// ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
	ManagedAuthViaComposio *bool `json:"managed_auth_via_composio,omitzero"`
	// Name: Human-readable name to identify this MCP server instance (4-30 characters, alphanumeric, spaces, and hyphens only).
	Name string `json:"name"`
	// NoAuthApps: List of NO_AUTH apps to enable for this MCP server.
	NoAuthApps []string `json:"no_auth_apps,omitzero"`
}

// MCPCustomCreateRequest carries JSON request parameters sent to the Composio API (allowed_tools, auth_config_ids, custom_tools, managed_auth_via_composio, and more).
type MCPCustomCreateRequest struct {
	// AllowedTools: Tool identifiers to enable that aren't part of standard toolkits.
	AllowedTools []string `json:"allowed_tools,omitzero"`
	// AuthConfigIDs: ID references to existing authentication configurations.
	AuthConfigIDs []string `json:"auth_config_ids,omitzero"`
	// CustomTools: DEPRECATED: Use allowed_tools instead.
	CustomTools []string `json:"custom_tools,omitzero"`
	// ManagedAuthViaComposio: Whether to manage authentication via Composio.
	ManagedAuthViaComposio *bool `json:"managed_auth_via_composio,omitzero"`
	// Name: Human-readable name to identify this custom MCP server (4-30 characters, alphanumeric, spaces, and hyphens only).
	Name string `json:"name"`
	// Toolkits: List of application/toolkit identifiers to enable for this server.
	Toolkits []string `json:"toolkits,omitzero"`
}

// MCPCustomCreateResponse holds structured response data returned by the Composio API (allowed_tools, auth_config_ids, commands, id, and more).
type MCPCustomCreateResponse struct {
	// AllowedTools: List of tool identifiers that are enabled for this server.
	AllowedTools []string `json:"allowed_tools"`
	// AuthConfigIDs: ID references to the auth configurations used by this server.
	AuthConfigIDs []string `json:"auth_config_ids"`
	// Commands: Set of command line instructions for connecting various clients to this MCP server.
	Commands *MCPServerCommands `json:"commands"`
	// ID: Unique identifier for the newly created custom MCP server.
	ID string `json:"id"`
	// MCPURL: URL endpoint for establishing connection to this MCP server.
	MCPURL string `json:"mcp_url"`
	// Name: Human-readable name of the custom MCP server.
	Name string `json:"name"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPCustomCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPCustomCreateResponse) UnmarshalJSON(data []byte) error {
	type alias MCPCustomCreateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPCustomCreateResponse, merging preserved Extra fields.
func (v MCPCustomCreateResponse) MarshalJSON() ([]byte, error) {
	type alias MCPCustomCreateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPGenerateRequest carries JSON request parameters sent to the Composio API (connected_account_ids, managed_auth_by_composio, mcp_server_id, user_ids).
type MCPGenerateRequest struct {
	// ConnectedAccountIDs: List of connected account identifiers.
	ConnectedAccountIDs []string `json:"connected_account_ids,omitzero"`
	// ManagedAuthByComposio: Flag indicating if Composio manages authentication.
	ManagedAuthByComposio *bool `json:"managed_auth_by_composio,omitzero"`
	// MCPServerID: Unique identifier of the MCP server to generate URL for.
	MCPServerID string `json:"mcp_server_id"`
	// UserIDs: List of user identifiers for whom the URL is generated.
	UserIDs []string `json:"user_ids,omitzero"`
}

// MCPGenerateResponse holds structured response data returned by the Composio API (connected_account_urls, mcp_url, user_ids_url).
type MCPGenerateResponse struct {
	// ConnectedAccountURLs: List of URLs generated for each connected account ID.
	ConnectedAccountURLs []string `json:"connected_account_urls"`
	// MCPURL: Base MCP URL without any query parameters.
	MCPURL string `json:"mcp_url"`
	// UserIDsURL: List of URLs generated for each user ID.
	UserIDsURL []string `json:"user_ids_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPGenerateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPGenerateResponse) UnmarshalJSON(data []byte) error {
	type alias MCPGenerateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPGenerateResponse, merging preserved Extra fields.
func (v MCPGenerateResponse) MarshalJSON() ([]byte, error) {
	type alias MCPGenerateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPInstance holds structured response data returned by the Composio API (created_at, id, instance_id, mcp_server_id, and more).
type MCPInstance struct {
	// CreatedAt: Date and time when this instance was created.
	CreatedAt string `json:"created_at"`
	// ID: UUID of the instance record.
	ID string `json:"id"`
	// InstanceID: The instance identifier (same as the user_id).
	InstanceID string `json:"instance_id"`
	// MCPServerID: UUID of the parent MCP server.
	MCPServerID string `json:"mcp_server_id"`
	// UpdatedAt: Date and time when this instance was last modified.
	UpdatedAt string `json:"updated_at"`
}

// MCPInstanceListResponse holds structured response data returned by the Composio API (current_page, instances, server_id, server_name, and more).
type MCPInstanceListResponse struct {
	// CurrentPage: Current page number being returned.
	CurrentPage float64 `json:"current_page"`
	// Instances: List of instance objects associated with this MCP server for the current page.
	Instances []MCPInstance `json:"instances"`
	// ServerID: UUID of the MCP server.
	ServerID string `json:"server_id"`
	// ServerName: Name of the MCP server.
	ServerName string `json:"server_name"`
	// TotalPages: Total number of pages in the paginated response.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPInstanceListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPInstanceListResponse) UnmarshalJSON(data []byte) error {
	type alias MCPInstanceListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPInstanceListResponse, merging preserved Extra fields.
func (v MCPInstanceListResponse) MarshalJSON() ([]byte, error) {
	type alias MCPInstanceListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPInstanceCreateRequest carries JSON request parameters sent to the Composio API (user_id).
type MCPInstanceCreateRequest struct {
	// UserID: The user ID (entity ID) that will be used as both the user identifier and instance ID.
	UserID string `json:"user_id"`
}

// MCPInstanceDeleteResponse holds structured response data returned by the Composio API (deleted_connected_accounts, message).
type MCPInstanceDeleteResponse struct {
	// DeletedConnectedAccounts: DeletedConnectedAccounts stores the "deleted_connected_accounts" field value.
	DeletedConnectedAccounts float64 `json:"deleted_connected_accounts"`
	// Message: Message stores the "message" field value.
	Message string `json:"message"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPInstanceDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPInstanceDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias MCPInstanceDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPInstanceDeleteResponse, merging preserved Extra fields.
func (v MCPInstanceDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias MCPInstanceDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPServerDeleteResponse holds structured response data returned by the Composio API (deleted, id).
type MCPServerDeleteResponse struct {
	// Deleted: Indicates whether the MCP server was successfully deleted.
	Deleted bool `json:"deleted"`
	// ID: Unique identifier of the MCP server to retrieve, update, or delete.
	ID string `json:"id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPServerDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPServerDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias MCPServerDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPServerDeleteResponse, merging preserved Extra fields.
func (v MCPServerDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias MCPServerDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPServer holds structured response data returned by the Composio API (allowed_tools, auth_config_ids, commands, created_at, and more).
type MCPServer struct {
	// AllowedTools: Array of tool slugs that this MCP server is allowed to use.
	AllowedTools []string `json:"allowed_tools"`
	// AuthConfigIDs: ID references to the auth configurations used by this server.
	AuthConfigIDs []string `json:"auth_config_ids"`
	// Commands: Set of command line instructions for connecting various clients to this MCP server.
	Commands *MCPServerCommands `json:"commands"`
	// CreatedAt: Date and time when this server was initially created.
	CreatedAt string `json:"created_at"`
	// Deleted: Whether the MCP server is deleted.
	Deleted bool `json:"deleted"`
	// ID: UUID of the MCP server instance.
	ID string `json:"id"`
	// ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
	ManagedAuthViaComposio bool `json:"managed_auth_via_composio"`
	// MCPURL: [DEPRECATED] Please use the URL with user_id or connected_account_id query param.
	MCPURL string `json:"mcp_url"`
	// Name: User-defined descriptive name for this MCP server.
	Name string `json:"name"`
	// ServerInstanceCount: Total count of active user instances connected to this server.
	ServerInstanceCount float64 `json:"server_instance_count"`
	// ToolkitIcons: Object mapping each toolkit slug to its icon/logo URL for display purposes.
	ToolkitIcons json.RawMessage `json:"toolkit_icons"`
	// Toolkits: Array of toolkit slugs that this MCP server is allowed to use.
	Toolkits []string `json:"toolkits"`
	// UpdatedAt: Date and time when this server configuration was last modified.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MCPServer, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MCPServer) UnmarshalJSON(data []byte) error {
	type alias MCPServer
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MCPServer, merging preserved Extra fields.
func (v MCPServer) MarshalJSON() ([]byte, error) {
	type alias MCPServer
	return marshalWithExtra(alias(v), v.Extra)
}

// MCPServerUpdateRequest carries JSON request parameters sent to the Composio API (allowed_tools, auth_config_ids, managed_auth_via_composio, name, and more).
type MCPServerUpdateRequest struct {
	// AllowedTools: List of action identifiers that should be enabled for this server.
	AllowedTools []string `json:"allowed_tools,omitzero"`
	// AuthConfigIDs: List of auth config IDs to use for this MCP server.
	AuthConfigIDs []string `json:"auth_config_ids,omitzero"`
	// ManagedAuthViaComposio: Whether the MCP server is managed by Composio.
	ManagedAuthViaComposio *bool `json:"managed_auth_via_composio,omitzero"`
	// Name: Human-readable name to identify this MCP server instance (4-30 characters, alphanumeric, spaces, and hyphens only).
	Name string `json:"name,omitzero"`
	// Toolkits: List of toolkit slugs this server should be configured to work with.
	Toolkits []string `json:"toolkits,omitzero"`
}

// OrgListResponseOrganizationsItem holds structured response data returned by the Composio API (created_at, id, name, updated_at).
type OrgListResponseOrganizationsItem struct {
	// CreatedAt: When the organization was created.
	CreatedAt string `json:"created_at"`
	// ID: Unique identifier for the organization.
	ID string `json:"id"`
	// Name: Name of the organization.
	Name string `json:"name"`
	// UpdatedAt: When the organization was last updated.
	UpdatedAt string `json:"updated_at"`
}

// OrgListResponse holds structured response data returned by the Composio API (current_page, next_cursor, organizations, total_items, and more).
type OrgListResponse struct {
	// CurrentPage: CurrentPage stores the "current_page" field value.
	CurrentPage float64 `json:"current_page"`
	// NextCursor: NextCursor stores the "next_cursor" field value.
	NextCursor string `json:"next_cursor,omitzero"`
	// Organizations: Organizations stores the "organizations" field value.
	Organizations []OrgListResponseOrganizationsItem `json:"organizations"`
	// TotalItems: TotalItems stores the "total_items" field value.
	TotalItems float64 `json:"total_items"`
	// TotalPages: TotalPages stores the "total_pages" field value.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OrgListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *OrgListResponse) UnmarshalJSON(data []byte) error {
	type alias OrgListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes OrgListResponse, merging preserved Extra fields.
func (v OrgListResponse) MarshalJSON() ([]byte, error) {
	type alias OrgListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectSummary holds structured response data returned by the Composio API (created_at, deleted, email, event_webhook_url, and more).
type ProjectSummary struct {
	// CreatedAt: ISO timestamp when the project was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Whether this project has been deleted.
	Deleted bool `json:"deleted"`
	// Email: Email address associated with the project.
	Email string `json:"email"`
	// EventWebhookURL: DEPRECATED: No longer used.
	EventWebhookURL string `json:"event_webhook_url"`
	// ID: Unique identifier for the project.
	ID string `json:"id"`
	// IsNewWebhook: Deprecated: Please refer to webhook_version instead.
	IsNewWebhook bool `json:"is_new_webhook,omitzero"`
	// LastSubscribedAt: ISO timestamp when the project last subscribed to updates.
	LastSubscribedAt string `json:"last_subscribed_at,omitzero"`
	// Name: Name of the project.
	Name string `json:"name"`
	// OrgID: Identifier of the organization that owns this project.
	OrgID string `json:"org_id"`
	// TriggersEnabled: Whether triggers are enabled for this project.
	TriggersEnabled bool `json:"triggers_enabled,omitzero"`
	// UpdatedAt: ISO timestamp when the project was last updated.
	UpdatedAt string `json:"updated_at"`
	// WebhookSecret: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookSecret Secret `json:"webhook_secret"`
	// WebhookURL: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookURL string `json:"webhook_url"`
	// WebhookVersion: Payload format version for Pusher real-time events only.
	WebhookVersion string `json:"webhook_version"`
}

// OwnedProjectListResponse holds structured response data returned by the Composio API (current_page, data, next_cursor, total_items, and more).
type OwnedProjectListResponse struct {
	// CurrentPage: CurrentPage stores the "current_page" field value.
	CurrentPage float64 `json:"current_page"`
	// Data: Data stores the "data" field value.
	Data []ProjectSummary `json:"data"`
	// NextCursor: NextCursor stores the "next_cursor" field value.
	NextCursor string `json:"next_cursor,omitzero"`
	// TotalItems: TotalItems stores the "total_items" field value.
	TotalItems float64 `json:"total_items"`
	// TotalPages: TotalPages stores the "total_pages" field value.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OwnedProjectListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *OwnedProjectListResponse) UnmarshalJSON(data []byte) error {
	type alias OwnedProjectListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes OwnedProjectListResponse, merging preserved Extra fields.
func (v OwnedProjectListResponse) MarshalJSON() ([]byte, error) {
	type alias OwnedProjectListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectListResponse holds a paginated list of projects returned by [ProjectsService.List].
type ProjectListResponse struct {
	// CurrentPage: CurrentPage stores the "current_page" field value.
	CurrentPage float64 `json:"current_page"`
	// Data: Data stores the "data" field value.
	Data []ProjectSummary `json:"data"`
	// NextCursor: NextCursor stores the "next_cursor" field value.
	NextCursor string `json:"next_cursor,omitzero"`
	// TotalItems: TotalItems stores the "total_items" field value.
	TotalItems float64 `json:"total_items"`
	// TotalPages: TotalPages stores the "total_pages" field value.
	TotalPages float64 `json:"total_pages"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectListResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectListResponse, merging preserved Extra fields.
func (v ProjectListResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectCreateRequestAPIKeyPermissionsItem carries JSON request parameters sent to the Composio API (access, preset).
type ProjectCreateRequestAPIKeyPermissionsItem struct {
	// Access: Access stores the "access" field value.
	Access string `json:"access"`
	// Preset: Preset stores the "preset" field value.
	Preset string `json:"preset"`
}

// ProjectCreateRequestConfig carries JSON request parameters sent to the Composio API (display_name, enable_instant, is_2FA_enabled, is_composio_link_enabled_for_managed_auth, and more).
type ProjectCreateRequestConfig struct {
	// DisplayName: App name shown to end users on the hosted Connect Link page, up to 75 characters.
	DisplayName string `json:"display_name,omitzero"`
	// EnableInstant: Enable Instant Toolkits for this project.
	EnableInstant *bool `json:"enable_instant,omitzero"`
	// Is2FaEnabled: Is2FaEnabled stores the "is_2FA_enabled" field value.
	Is2FaEnabled *bool `json:"is_2FA_enabled,omitzero"`
	// IsComposioLinkEnabledForManagedAuth: Whether to enable composio link for managed authentication.
	IsComposioLinkEnabledForManagedAuth *bool `json:"is_composio_link_enabled_for_managed_auth,omitzero"`
	// LogVisibilitySetting: LogVisibilitySetting stores the "log_visibility_setting" field value.
	LogVisibilitySetting string `json:"log_visibility_setting,omitzero"`
	// LogoURL: URL of the logo shown to end users on the hosted Connect Link page.
	LogoURL string `json:"logo_url,omitzero"`
	// OAuthCallbackVerifierURL: Developer-hosted OAuth callback verifier URL.
	OAuthCallbackVerifierURL string `json:"oauth_callback_verifier_url,omitzero"`
	// SignedURLFileExpiryInSeconds: SignedURLFileExpiryInSeconds stores the "signed_url_file_expiry_in_seconds" field value.
	SignedURLFileExpiryInSeconds *float64 `json:"signed_url_file_expiry_in_seconds,omitzero"`
	// Theme: Theme of the hosted Connect Link page.
	Theme json.RawMessage `json:"theme,omitzero"`
	// ZdrEnabled: Enable Zero Data Retention for the new project.
	ZdrEnabled *bool `json:"zdr_enabled,omitzero"`
}

// ProjectCreateRequest carries JSON request parameters sent to the Composio API (api_key_allowed_ips, api_key_permissions, config, name, and more).
type ProjectCreateRequest struct {
	// APIKeyAllowedIPs: IPv4 or IPv6 addresses allowed to use the project API key, at most 1024.
	APIKeyAllowedIPs []string `json:"api_key_allowed_ips,omitzero"`
	// APIKeyPermissions: Permission levels for the project API key.
	APIKeyPermissions []ProjectCreateRequestAPIKeyPermissionsItem `json:"api_key_permissions,omitzero"`
	// Config: Configuration for the project.
	Config *ProjectCreateRequestConfig `json:"config,omitzero"`
	// Name: A unique name for your project that follows the required format rules.
	Name string `json:"name"`
	// ShouldCreateAPIKey: Whether to create an API key for the project.
	ShouldCreateAPIKey *bool `json:"should_create_api_key,omitzero"`
}

// ProjectCreateResponse holds structured response data returned by the Composio API (api_key, id, name).
type ProjectCreateResponse struct {
	// APIKey: API key for the project.
	APIKey Secret `json:"api_key"`
	// ID: Unique identifier for the project.
	ID string `json:"id"`
	// Name: Name of the project.
	Name string `json:"name,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectCreateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectCreateResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectCreateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectCreateResponse, merging preserved Extra fields.
func (v ProjectCreateResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectCreateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectKeyListResponseItemsItem holds structured response data returned by the Composio API (allowed_ip_count, created_at, created_by, id, and more).
type ProjectKeyListResponseItemsItem struct {
	// AllowedIPCount: How many addresses the key may be used from; 0 means any address.
	AllowedIPCount int64 `json:"allowed_ip_count"`
	// CreatedAt: When the key was created, ISO 8601.
	CreatedAt string `json:"created_at"`
	// CreatedBy: The email of the organization member who created the key.
	CreatedBy string `json:"created_by"`
	// ID: The API key id.
	ID string `json:"id"`
	// KeyPreview: The masked key, for example `ak_**xyz1`.
	KeyPreview string `json:"key_preview"`
	// Name: The name of the key.
	Name string `json:"name"`
	// PolicyMode: What the key may do: `full`, `scoped` or `legacy_proxy_execute`.
	PolicyMode string `json:"policy_mode"`
}

// ProjectKeyListResponse holds structured response data returned by the Composio API (items, next_cursor).
type ProjectKeyListResponse struct {
	// Items: Items stores the "items" field value.
	Items []ProjectKeyListResponseItemsItem `json:"items"`
	// NextCursor: Pass as `cursor` to read the next page; null on the last page.
	NextCursor string `json:"next_cursor"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectKeyListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectKeyListResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectKeyListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectKeyListResponse, merging preserved Extra fields.
func (v ProjectKeyListResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectKeyListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectAPIKeyPolicyPermissionsItem holds structured response data returned by the Composio API (access, preset).
type ProjectAPIKeyPolicyPermissionsItem struct {
	// Access: Access stores the "access" field value.
	Access string `json:"access"`
	// Preset: Preset stores the "preset" field value.
	Preset string `json:"preset"`
}

// ProjectAPIKeyPolicy holds structured response data returned by the Composio API (mode, permissions).
type ProjectAPIKeyPolicy struct {
	// Mode: Mode stores the "mode" field value.
	Mode string `json:"mode"`
	// Permissions: Permissions stores the "permissions" field value.
	Permissions []ProjectAPIKeyPolicyPermissionsItem `json:"permissions"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectAPIKeyPolicy, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectAPIKeyPolicy) UnmarshalJSON(data []byte) error {
	type alias ProjectAPIKeyPolicy
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectAPIKeyPolicy, merging preserved Extra fields.
func (v ProjectAPIKeyPolicy) MarshalJSON() ([]byte, error) {
	type alias ProjectAPIKeyPolicy
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectAPIKey holds structured response data returned by the Composio API (allowed_ips, created_at, created_by, id, and more).
type ProjectAPIKey struct {
	// AllowedIPs: The addresses the key may be used from; empty means any address.
	AllowedIPs []string `json:"allowed_ips"`
	// CreatedAt: When the key was created, ISO 8601.
	CreatedAt string `json:"created_at"`
	// CreatedBy: The email of the organization member who created the key.
	CreatedBy string `json:"created_by"`
	// ID: The API key id.
	ID string `json:"id"`
	// KeyPreview: The masked key, for example `ak_**xyz1`.
	KeyPreview string `json:"key_preview"`
	// Name: The name of the key.
	Name string `json:"name"`
	// Policy: What the key may do.
	Policy *ProjectAPIKeyPolicy `json:"policy"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectAPIKey, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectAPIKey) UnmarshalJSON(data []byte) error {
	type alias ProjectAPIKey
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectAPIKey, merging preserved Extra fields.
func (v ProjectAPIKey) MarshalJSON() ([]byte, error) {
	type alias ProjectAPIKey
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectKeyUpdateRequestPolicy carries JSON request parameters sent to the Composio API (mode, permissions).
type ProjectKeyUpdateRequestPolicy struct {
	// Mode: Mode stores the "mode" field value.
	Mode string `json:"mode"`
	// Permissions: Permissions stores the "permissions" field value.
	Permissions []ProjectCreateRequestAPIKeyPermissionsItem `json:"permissions"`
}

// ProjectKeyUpdateRequest carries JSON request parameters sent to the Composio API (allowed_ips, name, policy).
type ProjectKeyUpdateRequest struct {
	// AllowedIPs: The IPv4 and IPv6 addresses the key may be used from, at most 1024.
	AllowedIPs []string `json:"allowed_ips,omitzero"`
	// Name: A new name for the key.
	Name string `json:"name,omitzero"`
	// Policy: What the key may do: `{ "mode": "full" }`, or `{ "mode": "scoped", "permissions": [...] }`. Presets left out of `permissions` are set to `none`..
	Policy *ProjectKeyUpdateRequestPolicy `json:"policy,omitzero"`
}

// ProjectDeleteResponse holds structured response data returned by the Composio API (revoke_job_id, status).
type ProjectDeleteResponse struct {
	// RevokeJobID: Identifier of the background revoke job started for this delete.
	RevokeJobID string `json:"revoke_job_id,omitzero"`
	// Status: Status indicating successful deletion.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectDeleteResponse, merging preserved Extra fields.
func (v ProjectDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectAPIKeysItem holds structured response data returned by the Composio API (created_at, id, key, name).
type ProjectAPIKeysItem struct {
	// CreatedAt: ISO 8601 timestamp when the API key was created.
	CreatedAt string `json:"created_at"`
	// ID: Unique identifier for the API key.
	ID string `json:"id"`
	// Key: Masked API key value.
	Key string `json:"key"`
	// Name: User-defined name for the API key.
	Name string `json:"name"`
}

// ProjectConfig holds structured response data returned by the Composio API (display_name, enable_instant, is_2FA_enabled, logo_url, and more).
type ProjectConfig struct {
	// DisplayName: App name shown to end users on the hosted Connect Link page, or null when Composio is shown.
	DisplayName string `json:"display_name"`
	// EnableInstant: Whether Instant Toolkits are enabled for this project.
	EnableInstant bool `json:"enable_instant"`
	// Is2FaEnabled: Whether connecting an account asks the user for a second factor.
	Is2FaEnabled bool `json:"is_2FA_enabled"`
	// LogoURL: Logo shown to end users on the hosted Connect Link page, or null when the Composio logo is shown.
	LogoURL string `json:"logo_url"`
	// SignedURLFileExpiryInSeconds: How long presigned download URLs for tool-execution files stay valid, in seconds.
	SignedURLFileExpiryInSeconds float64 `json:"signed_url_file_expiry_in_seconds"`
	// Theme: Theme of the hosted Connect Link page.
	Theme json.RawMessage `json:"theme"`
	// ZdrEnabled: Whether Zero Data Retention is enabled for this project.
	ZdrEnabled bool `json:"zdr_enabled"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectConfig, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectConfig) UnmarshalJSON(data []byte) error {
	type alias ProjectConfig
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectConfig, merging preserved Extra fields.
func (v ProjectConfig) MarshalJSON() ([]byte, error) {
	type alias ProjectConfig
	return marshalWithExtra(alias(v), v.Extra)
}

// Project holds structured response data returned by the Composio API (api_keys, config, created_at, deleted, and more).
type Project struct {
	// APIKeys: Array of API keys for the project, including their properties.
	APIKeys []ProjectAPIKeysItem `json:"api_keys"`
	// Config: Config stores the "config" field value.
	Config *ProjectConfig `json:"config"`
	// CreatedAt: ISO timestamp when the project was created.
	CreatedAt string `json:"created_at"`
	// Deleted: Whether this project has been deleted.
	Deleted bool `json:"deleted"`
	// Email: Email address associated with the project.
	Email string `json:"email"`
	// EventWebhookURL: DEPRECATED: No longer used.
	EventWebhookURL string `json:"event_webhook_url"`
	// ID: Unique identifier for the project.
	ID string `json:"id"`
	// IsNewWebhook: Deprecated: Please refer to webhook_version instead.
	IsNewWebhook bool `json:"is_new_webhook,omitzero"`
	// LastSubscribedAt: ISO timestamp when the project last subscribed to updates.
	LastSubscribedAt string `json:"last_subscribed_at,omitzero"`
	// Name: Name of the project.
	Name string `json:"name"`
	// OrgID: Identifier of the organization that owns this project.
	OrgID string `json:"org_id"`
	// TriggersEnabled: Whether triggers are enabled for this project.
	TriggersEnabled bool `json:"triggers_enabled,omitzero"`
	// UpdatedAt: ISO timestamp when the project was last updated.
	UpdatedAt string `json:"updated_at"`
	// WebhookSecret: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookSecret Secret `json:"webhook_secret"`
	// WebhookURL: DEPRECATED: Use GET /api/v3/webhook_subscriptions instead.
	WebhookURL string `json:"webhook_url"`
	// WebhookVersion: Payload format version for Pusher real-time events only.
	WebhookVersion string `json:"webhook_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Project, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *Project) UnmarshalJSON(data []byte) error {
	type alias Project
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Project, merging preserved Extra fields.
func (v Project) MarshalJSON() ([]byte, error) {
	type alias Project
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectUpdateRequestFileStorage carries JSON request parameters sent to the Composio API (bucket, provider, region, role_arn).
type ProjectUpdateRequestFileStorage struct {
	// Bucket: Name of the S3 bucket, without dots.
	Bucket string `json:"bucket"`
	// Provider: Provider stores the "provider" field value.
	Provider string `json:"provider"`
	// Region: AWS region of the bucket, such as us-east-1.
	Region string `json:"region"`
	// RoleArn: ARN of a role named composio-customer-* (without a path) in the bucket owner's account.
	RoleArn string `json:"role_arn"`
}

// ProjectUpdateRequestConfig carries JSON request parameters sent to the Composio API (customer_file_storage, display_name, enable_instant, logo_url, and more).
type ProjectUpdateRequestConfig struct {
	// CustomerFileStorage: Experimental, paid plans only.
	CustomerFileStorage *ProjectUpdateRequestFileStorage `json:"customer_file_storage,omitzero"`
	// DisplayName: App name shown to end users on the hosted Connect Link page, up to 75 characters.
	DisplayName string `json:"display_name,omitzero"`
	// EnableInstant: Whether tools may use Composio instant accounts when the user has no connection of their own.
	EnableInstant *bool `json:"enable_instant,omitzero"`
	// LogoURL: Publicly reachable https URL of the logo shown to end users on the hosted Connect Link page.
	LogoURL json.RawMessage `json:"logo_url,omitzero"`
	// SignedURLFileExpiryInSeconds: How long presigned download URLs for tool-execution files stay valid, in seconds.
	SignedURLFileExpiryInSeconds *float64 `json:"signed_url_file_expiry_in_seconds,omitzero"`
	// Theme: Theme of the hosted Connect Link page.
	Theme json.RawMessage `json:"theme,omitzero"`
}

// ProjectUpdateRequest carries JSON request parameters sent to the Composio API (config).
type ProjectUpdateRequest struct {
	// Config: Config stores the "config" field value.
	Config *ProjectUpdateRequestConfig `json:"config"`
}

// ProjectUpdateResponse holds structured response data returned by the Composio API (config).
type ProjectUpdateResponse struct {
	// Config: Config stores the "config" field value.
	Config *ProjectConfig `json:"config"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectUpdateResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectUpdateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectUpdateResponse, merging preserved Extra fields.
func (v ProjectUpdateResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectUpdateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectKeyRegenResponse holds structured response data returned by the Composio API (api_key, message).
type ProjectKeyRegenResponse struct {
	// APIKey: The newly generated API key for this project.
	APIKey *ProjectAPIKeysItem `json:"api_key"`
	// Message: Success message.
	Message string `json:"message"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectKeyRegenResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ProjectKeyRegenResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectKeyRegenResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ProjectKeyRegenResponse, merging preserved Extra fields.
func (v ProjectKeyRegenResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectKeyRegenResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// OrgUsageSummaryRequestFilters carries JSON request parameters sent to the Composio API (project_id, session_id, user_id).
type OrgUsageSummaryRequestFilters struct {
	// ProjectID: Restrict aggregates to one or more projects (must belong to the authenticated organization).
	ProjectID []string `json:"project_id,omitzero"`
	// SessionID: Filter to events matching these session IDs.
	SessionID []string `json:"session_id,omitzero"`
	// UserID: Filter to events matching these external end-user IDs.
	UserID []string `json:"user_id,omitzero"`
}

// OrgUsageSummaryRequest carries JSON request parameters sent to the Composio API (entity_types, filters, from, to).
type OrgUsageSummaryRequest struct {
	// EntityTypes: Filter to these metering entity types.
	EntityTypes []string `json:"entity_types,omitzero"`
	// Filters: Filters stores the "filters" field value.
	Filters *OrgUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}

// UsageSummaryEntity holds per-entity usage totals returned in [UsageSummary].
type UsageSummaryEntity struct {
	// EventCount: EventCount stores the "event_count" field value.
	EventCount int64 `json:"event_count"`
	// TotalQuantity: TotalQuantity stores the "total_quantity" field value.
	TotalQuantity string `json:"total_quantity"`
	// Unit: Unit stores the "unit" field value.
	Unit string `json:"unit"`
}

// UsageSummary holds aggregated usage summary metrics for an organization or project.
type UsageSummary struct {
	// Entities: Entities stores the "entities" field value.
	Entities map[string]UsageSummaryEntity `json:"entities"`
	// InstantCharge: Total Instant charge over this window, as an exact USD amount.
	InstantCharge string `json:"instant_charge"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UsageSummary, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *UsageSummary) UnmarshalJSON(data []byte) error {
	type alias UsageSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes UsageSummary, merging preserved Extra fields.
func (v UsageSummary) MarshalJSON() ([]byte, error) {
	type alias UsageSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// OrgUsageEntityRequest carries JSON request parameters sent to the Composio API (filters, from, group_by, limit, and more).
type OrgUsageEntityRequest struct {
	// Filters: Filters stores the "filters" field value.
	Filters *OrgUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// GroupBy: Dimension or column to group results by.
	GroupBy string `json:"group_by,omitzero"`
	// Limit: Maximum number of groups to return.
	Limit *int64 `json:"limit,omitzero"`
	// OrderBy: Field to order groups by.
	OrderBy string `json:"order_by,omitzero"`
	// OrderDirection: Sort direction.
	OrderDirection string `json:"order_direction,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}

// UsageEntityGroup holds a single grouped breakdown bucket returned in [UsageByEntity].
type UsageEntityGroup struct {
	// EventCount: EventCount stores the "event_count" field value.
	EventCount int64 `json:"event_count"`
	// Key: Key stores the "key" field value.
	Key string `json:"key"`
	// TotalQuantity: TotalQuantity stores the "total_quantity" field value.
	TotalQuantity string `json:"total_quantity"`
}

// UsageByEntity holds entity-level usage metrics and optional group breakdowns for an organization or project.
type UsageByEntity struct {
	// EntityType: EntityType stores the "entity_type" field value.
	EntityType string `json:"entity_type"`
	// EventCount: EventCount stores the "event_count" field value.
	EventCount int64 `json:"event_count"`
	// Groups: Groups stores the "groups" field value.
	Groups []UsageEntityGroup `json:"groups"`
	// TotalQuantity: TotalQuantity stores the "total_quantity" field value.
	TotalQuantity string `json:"total_quantity"`
	// Unit: Unit stores the "unit" field value.
	Unit string `json:"unit"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UsageByEntity, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *UsageByEntity) UnmarshalJSON(data []byte) error {
	type alias UsageByEntity
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes UsageByEntity, merging preserved Extra fields.
func (v UsageByEntity) MarshalJSON() ([]byte, error) {
	type alias UsageByEntity
	return marshalWithExtra(alias(v), v.Extra)
}

// ProjectUsageSummaryRequestFilters carries JSON request parameters sent to the Composio API (session_id, user_id).
type ProjectUsageSummaryRequestFilters struct {
	// SessionID: Filter to events matching these session IDs.
	SessionID []string `json:"session_id,omitzero"`
	// UserID: Filter to events matching these external end-user IDs.
	UserID []string `json:"user_id,omitzero"`
}

// ProjectUsageSummaryRequest carries JSON request parameters sent to the Composio API (entity_types, filters, from, to).
type ProjectUsageSummaryRequest struct {
	// EntityTypes: Filter to these metering entity types.
	EntityTypes []string `json:"entity_types,omitzero"`
	// Filters: Filters stores the "filters" field value.
	Filters *ProjectUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}

// ProjectUsageEntityRequest carries JSON request parameters sent to the Composio API (filters, from, group_by, limit, and more).
type ProjectUsageEntityRequest struct {
	// Filters: Filters stores the "filters" field value.
	Filters *ProjectUsageSummaryRequestFilters `json:"filters,omitzero"`
	// From: Inclusive range start (Unix epoch milliseconds).
	From *float64 `json:"from,omitzero"`
	// GroupBy: Dimension or column to group results by.
	GroupBy string `json:"group_by,omitzero"`
	// Limit: Maximum number of groups to return.
	Limit *int64 `json:"limit,omitzero"`
	// OrderBy: Field to order groups by.
	OrderBy string `json:"order_by,omitzero"`
	// OrderDirection: Sort direction.
	OrderDirection string `json:"order_direction,omitzero"`
	// To: Exclusive range end (Unix epoch milliseconds).
	To *float64 `json:"to,omitzero"`
}

// SessionConfigListResponseToolkitScope holds structured response data returned by the Composio API (mode, toolkits).
type SessionConfigListResponseToolkitScope struct {
	// Mode: How the toolkit list defines the effective scope.
	Mode string `json:"mode"`
	// Toolkits: Selected or excluded toolkit slugs for this scope.
	Toolkits []string `json:"toolkits"`
}

// SessionConfigListResponseItemsItem holds structured response data returned by the Composio API (archived, created_at, default_access, description, and more).
type SessionConfigListResponseItemsItem struct {
	// Archived: Whether the config is archived.
	Archived bool `json:"archived"`
	// CreatedAt: Creation time in ISO 8601.
	CreatedAt string `json:"created_at"`
	// DefaultAccess: Default access level applied across the toolkit scope.
	DefaultAccess string `json:"default_access,omitzero"`
	// Description: Optional description of when the config should be used.
	Description string `json:"description,omitzero"`
	// ExceptionCount: Number of toolkit-specific access overrides.
	ExceptionCount int64 `json:"exception_count,omitzero"`
	// ID: Stable public identifier of the Session config.
	ID string `json:"id"`
	// Name: Project-unique display name.
	Name string `json:"name"`
	// ToolkitScope: Compact toolkit scope for list rendering.
	ToolkitScope *SessionConfigListResponseToolkitScope `json:"toolkit_scope,omitzero"`
	// UpdatedAt: Last update time in ISO 8601.
	UpdatedAt string `json:"updated_at"`
}

// SessionConfigListResponse holds structured response data returned by the Composio API (items, next_cursor).
type SessionConfigListResponse struct {
	// Items: Configs, newest updated first.
	Items []SessionConfigListResponseItemsItem `json:"items"`
	// NextCursor: Opaque cursor for the next page, or null when there are no more results.
	NextCursor string `json:"next_cursor"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SessionConfigListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SessionConfigListResponse) UnmarshalJSON(data []byte) error {
	type alias SessionConfigListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SessionConfigListResponse, merging preserved Extra fields.
func (v SessionConfigListResponse) MarshalJSON() ([]byte, error) {
	type alias SessionConfigListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// SessionConfigSpecToolkits carries JSON request parameters sent to the Composio API (disable, enable, require_approval).
type SessionConfigSpecToolkits struct {
	// Disable: These specific toolkits will be disabled.
	Disable []string `json:"disable"`
	// Enable: Only these specific toolkits will be enabled.
	Enable []string `json:"enable"`
	// RequireApproval: Tool calls matched here pause until the user approves them.
	RequireApproval []string `json:"require_approval"`
}

// SessionConfigSpec carries JSON request parameters sent to the Composio API (tags, toolkits, tools).
type SessionConfigSpec struct {
	// Tags: Session-wide tags for filtering tools.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
	Toolkits *SessionConfigSpecToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit: an exact list of enabled tools or a tag filter, and experimentally the tools or tags that need approval.
	Tools json.RawMessage `json:"tools,omitzero"`
}

// SessionConfigCreateRequest carries JSON request parameters sent to the Composio API (config, description, name).
type SessionConfigCreateRequest struct {
	// Config: Toolkits, tools, and tags the Session config allows.
	Config *SessionConfigSpec `json:"config"`
	// Description: Optional description of when this config should be used.
	Description string `json:"description,omitzero"`
	// Name: Project-unique display name for the Session config.
	Name string `json:"name"`
}

// SessionConfigUpdateRequest carries JSON request parameters for [ToolRouterService.UpdateSessionConfig].
type SessionConfigUpdateRequest struct {
	// Config: Toolkits, tools, and tags the Session config allows.
	Config *SessionConfigSpec `json:"config"`
	// Description: Optional description of when this config should be used.
	Description string `json:"description,omitzero"`
	// Name: Project-unique display name for the Session config.
	Name string `json:"name"`
}

// SessionConfigToolkits holds structured response data returned by the Composio API (disable, enable, require_approval).
type SessionConfigToolkits struct {
	// Disable: Disable stores the "disable" field value.
	Disable []string `json:"disable"`
	// Enable: Enable stores the "enable" field value.
	Enable []string `json:"enable"`
	// RequireApproval: What in this entry needs the user's approval before it runs.
	RequireApproval []string `json:"require_approval"`
}

// SessionConfigSettings holds structured response data returned by the Composio API (tags, toolkits, tools).
type SessionConfigSettings struct {
	// Tags: Tags stores the "tags" field value.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkits stores the "toolkits" field value.
	Toolkits *SessionConfigToolkits `json:"toolkits,omitzero"`
	// Tools: Tools stores the "tools" field value.
	Tools json.RawMessage `json:"tools,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SessionConfigSettings, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SessionConfigSettings) UnmarshalJSON(data []byte) error {
	type alias SessionConfigSettings
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SessionConfigSettings, merging preserved Extra fields.
func (v SessionConfigSettings) MarshalJSON() ([]byte, error) {
	type alias SessionConfigSettings
	return marshalWithExtra(alias(v), v.Extra)
}

// SessionConfig holds structured response data returned by the Composio API (archived, config, created_at, description, and more).
type SessionConfig struct {
	// Archived: Whether the config is archived.
	Archived bool `json:"archived"`
	// Config: Stored Session access policy using the same enable/disable wire shape accepted on create and update, with any require_approval lists.
	Config *SessionConfigSettings `json:"config"`
	// CreatedAt: Creation time in ISO 8601.
	CreatedAt string `json:"created_at"`
	// Description: Optional description of when the config should be used.
	Description string `json:"description"`
	// ID: Stable public identifier of the Session config.
	ID string `json:"id"`
	// Name: Project-unique display name.
	Name string `json:"name"`
	// UpdatedAt: Last update time in ISO 8601.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SessionConfig, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *SessionConfig) UnmarshalJSON(data []byte) error {
	type alias SessionConfig
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes SessionConfig, merging preserved Extra fields.
func (v SessionConfig) MarshalJSON() ([]byte, error) {
	type alias SessionConfig
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSessionCreateRequestExecute carries JSON request parameters sent to the Composio API (enable_multi_execute).
type RouterSessionCreateRequestExecute struct {
	// EnableMultiExecute: EnableMultiExecute stores the "enable_multi_execute" field value.
	EnableMultiExecute *bool `json:"enable_multi_execute,omitzero"`
}

// RouterSessionCreateRequestPromptConfig carries JSON request parameters sent to the Composio API (user_timezone).
type RouterSessionCreateRequestPromptConfig struct {
	// UserTimezone: IANA timezone identifier (e.g., 'America/New_York', 'Europe/London'). Used to customize the system prompt with timezone-aware instructions.
	UserTimezone string `json:"user_timezone,omitzero"`
}

// RouterSessionCreateRequestToolsItem carries JSON request parameters sent to the Composio API (description, input_schema, name, output_schema, and more).
type RouterSessionCreateRequestToolsItem struct {
	// Description: Used for BM25 search matching and shown to the LLM.
	Description string `json:"description"`
	// InputSchema: Must have type: "object" and a properties field.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Human-readable display name.
	Name string `json:"name"`
	// OutputSchema: Optional output schema for the tool response.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: SDK hint for direct custom-tool exposure.
	Preload *bool `json:"preload,omitzero"`
	// Slug: Tool slug.
	Slug string `json:"slug"`
}

// RouterSessionCreateRequestToolkitsItem carries JSON request parameters sent to the Composio API (description, name, preload, slug, and more).
type RouterSessionCreateRequestToolkitsItem struct {
	// Description: Used for BM25 search matching and shown in toolkit connection statuses.
	Description string `json:"description"`
	// Name: Display name shown to the LLM and in search results.
	Name string `json:"name"`
	// Preload: SDK hint for direct custom-tool exposure.
	Preload *bool `json:"preload,omitzero"`
	// Slug: Unique slug for the toolkit.
	Slug string `json:"slug"`
	// Tools: Tools in this custom toolkit.
	Tools []RouterSessionCreateRequestToolsItem `json:"tools"`
}

// RouterSessionCreateRequestToolsItem2 carries JSON request parameters sent to the Composio API (description, extends_toolkit, input_schema, name, and more).
type RouterSessionCreateRequestToolsItem2 struct {
	// Description: Used for BM25 search matching and shown to the LLM.
	Description string `json:"description"`
	// ExtendsToolkit: If set, must be a valid Composio toolkit slug.
	ExtendsToolkit string `json:"extends_toolkit,omitzero"`
	// InputSchema: Must have type: "object" and a properties field.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Human-readable display name.
	Name string `json:"name"`
	// OutputSchema: JSON Schema describing tool output (optional).
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: SDK hint for direct custom-tool exposure.
	Preload *bool `json:"preload,omitzero"`
	// Slug: Tool slug.
	Slug string `json:"slug"`
}

// RouterSessionCreateRequestPermissions carries JSON request parameters sent to the Composio API (default, overrides).
type RouterSessionCreateRequestPermissions struct {
	// Default: Default elicitation behavior when no override matches.
	Default string `json:"default"`
	// Overrides: Per-tool overrides keyed by `${toolSlug}:${connectedAccountId ?? "__none__"}`, plus account-wide overrides keyed by `*:${connectedAccountId ??.
	Overrides json.RawMessage `json:"overrides,omitzero"`
}

// RouterSessionCreateRequestSubmitFeedback carries JSON request parameters sent to the Composio API (enable).
type RouterSessionCreateRequestSubmitFeedback struct {
	// Enable: Set to true to expose the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session.
	Enable *bool `json:"enable,omitzero"`
}

// RouterSessionCreateRequestExperimental carries JSON request parameters sent to the Composio API (assistive_prompt_config, custom_toolkits, custom_tools, disable_plan_search, and more).
type RouterSessionCreateRequestExperimental struct {
	// AssistivePromptConfig: Customize assistive prompt generation (e.g., timezone).
	AssistivePromptConfig *RouterSessionCreateRequestPromptConfig `json:"assistive_prompt_config,omitzero"`
	// CustomToolkits: Custom toolkits with grouped tools.
	CustomToolkits []RouterSessionCreateRequestToolkitsItem `json:"custom_toolkits,omitzero"`
	// CustomTools: Custom tools to include in search.
	CustomTools []RouterSessionCreateRequestToolsItem2 `json:"custom_tools,omitzero"`
	// DisablePlanSearch: Set to true to stop tool search from returning cached plans (recommended_plan_steps, known_pitfalls, reference_workbench_snippets) in this session.
	DisablePlanSearch *bool `json:"disable_plan_search,omitzero"`
	// FastMode: Fast mode reduces search latency.
	FastMode *bool `json:"fast_mode,omitzero"`
	// LinkURLOverwrite: Experimental base URL override for connection link redirects created from this tool-router session.
	LinkURLOverwrite string `json:"link_url_overwrite,omitzero"`
	// NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
	NoElicitationSupportFallback string `json:"no_elicitation_support_fallback,omitzero"`
	// Permissions: Per-tool elicitation permission config.
	Permissions *RouterSessionCreateRequestPermissions `json:"permissions,omitzero"`
	// RestrictEgressToComposio: Set to true to confine the workbench sandbox to Composio: code running in it can reach the Composio API and its own storage volume, and no other.
	RestrictEgressToComposio *bool `json:"restrict_egress_to_composio,omitzero"`
	// SessionConfigID: Session config to use for this new Session.
	SessionConfigID string `json:"session_config_id,omitzero"`
	// SubmitFeedback: Exposes the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session so the agent can report tool executions with empty, incorrect, or failed results.
	SubmitFeedback *RouterSessionCreateRequestSubmitFeedback `json:"submit_feedback,omitzero"`
}

// RouterSessionCreateRequestHooksItemHandler carries JSON request parameters sent to the Composio API (action, condition, fallback_action, timeout_ms, and more).
type RouterSessionCreateRequestHooksItemHandler struct {
	// Action: Action stores the "action" field value.
	Action string `json:"action"`
	// Condition: What to block, written as a plain sentence.
	Condition string `json:"condition"`
	// FallbackAction: What happens to the call when your endpoint times out, can't be reached, or sends an answer that can't be read.
	FallbackAction string `json:"fallback_action"`
	// TimeoutMs: How long to wait for your endpoint to answer, in milliseconds.
	TimeoutMs *int64 `json:"timeout_ms,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}

// RouterSessionCreateRequestHooksItem carries JSON request parameters sent to the Composio API (applies_to, handler, id, name, and more).
type RouterSessionCreateRequestHooksItem struct {
	// AppliesTo: Which tools the hook covers: "all" for all of them, or only the listed toolkits.
	AppliesTo *HookAppliesTo `json:"applies_to"`
	// Handler: Handler stores the "handler" field value.
	Handler *RouterSessionCreateRequestHooksItemHandler `json:"handler"`
	// ID: Unique within the session.
	ID string `json:"id"`
	// Name: A readable name.
	Name string `json:"name,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}

// RouterSessionCreateRequestManageConnections carries JSON request parameters sent to the Composio API (callback_url, enable, enable_connection_removal, enable_wait_for_connections).
type RouterSessionCreateRequestManageConnections struct {
	// CallbackURL: The URL to redirect to after a user completes authentication for a connected account.
	CallbackURL string `json:"callback_url,omitzero"`
	// Enable: Whether to enable the connection manager for automatic connection handling.
	Enable *bool `json:"enable,omitzero"`
	// EnableConnectionRemoval: Enable the "remove" action in COMPOSIO_MANAGE_CONNECTIONS to allow deleting connected accounts.
	EnableConnectionRemoval *bool `json:"enable_connection_removal,omitzero"`
	// EnableWaitForConnections: When true, the COMPOSIO_WAIT_FOR_CONNECTIONS tool is available for agents to poll connection status after sharing auth URLs.
	EnableWaitForConnections *bool `json:"enable_wait_for_connections,omitzero"`
}

// RouterSessionCreateRequestMultiAccount carries JSON request parameters sent to the Composio API (enable, max_accounts_per_toolkit, require_explicit_selection).
type RouterSessionCreateRequestMultiAccount struct {
	// Enable: When true, enables multi-account mode for this session.
	Enable *bool `json:"enable,omitzero"`
	// MaxAccountsPerToolkit: Maximum number of connected accounts allowed per toolkit.
	MaxAccountsPerToolkit *int64 `json:"max_accounts_per_toolkit,omitzero"`
	// RequireExplicitSelection: When true, the agent must explicitly select which account to use.
	RequireExplicitSelection *bool `json:"require_explicit_selection,omitzero"`
}

// RouterSessionCreateRequestPreload carries JSON request parameters sent to the Composio API (tools).
type RouterSessionCreateRequestPreload struct {
	// Tools: Explicit tool slugs to preload, or "all" to dynamically expose all current and future app tools allowed by the positive session filters.
	Tools json.RawMessage `json:"tools,omitzero"`
}

// RouterSessionCreateRequestProxyExecute carries JSON request parameters sent to the Composio API (enable).
type RouterSessionCreateRequestProxyExecute struct {
	// Enable: When true, the agent can make authenticated HTTP requests to connected app APIs outside the workbench.
	Enable bool `json:"enable"`
}

// RouterSessionCreateRequestWorkbench carries JSON request parameters sent to the Composio API (auto_offload_threshold, enable, enable_proxy_execution, enable_tool_execution, and more).
type RouterSessionCreateRequestWorkbench struct {
	// AutoOffloadThreshold: Character threshold for automatic offloading.
	AutoOffloadThreshold *float64 `json:"auto_offload_threshold,omitzero"`
	// Enable: Set to false to disable the workbench entirely.
	Enable *bool `json:"enable,omitzero"`
	// EnableProxyExecution: Whether proxy execution is enabled.
	EnableProxyExecution *bool `json:"enable_proxy_execution,omitzero"`
	// EnableToolExecution: Whether Composio tool execution is enabled inside the workbench.
	EnableToolExecution *bool `json:"enable_tool_execution,omitzero"`
	// SandboxSize: Sandbox compute tier: standard (1 vCPU / 1 GB), medium (2 vCPU / 2 GB), large (4 vCPU / 4 GB), xlarge (8 vCPU / 8 GB).
	SandboxSize string `json:"sandbox_size,omitzero"`
}

// RouterSessionCreateRequest carries JSON request parameters sent to the Composio API (auth_configs, connected_accounts, execute, experimental, and more).
type RouterSessionCreateRequest struct {
	// AuthConfigs: The auth configs to use for the session.
	AuthConfigs json.RawMessage `json:"auth_configs,omitzero"`
	// ConnectedAccounts: Use one format for the entire session.
	ConnectedAccounts json.RawMessage `json:"connected_accounts,omitzero"`
	// Execute: Execute stores the "execute" field value.
	Execute *RouterSessionCreateRequestExecute `json:"execute,omitzero"`
	// Experimental: Experimental stores the "experimental" field value.
	Experimental *RouterSessionCreateRequestExperimental `json:"experimental,omitzero"`
	// Hooks: Hooks that run on this session's tool calls.
	Hooks []RouterSessionCreateRequestHooksItem `json:"hooks,omitzero"`
	// Instant: Controls instant usage, subject to project permission and session toolkit and tool restrictions.
	Instant *InstantConfig `json:"instant,omitzero"`
	// ManageConnections: Configuration for connection management settings.
	ManageConnections *RouterSessionCreateRequestManageConnections `json:"manage_connections,omitzero"`
	// MultiAccount: Configure multi-account behavior.
	MultiAccount *RouterSessionCreateRequestMultiAccount `json:"multi_account,omitzero"`
	// Preload: Preload configuration.
	Preload *RouterSessionCreateRequestPreload `json:"preload,omitzero"`
	// ProxyExecute: Configure proxy execute.
	ProxyExecute *RouterSessionCreateRequestProxyExecute `json:"proxy_execute,omitzero"`
	// Search: Search stores the "search" field value.
	Search *RouterSessionCreateRequestSubmitFeedback `json:"search,omitzero"`
	// Tags: Session-wide tags for filtering tools.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
	Toolkits *SessionConfigSpecToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit.
	Tools json.RawMessage `json:"tools,omitzero"`
	// UserID: The identifier of the user who is initiating the session, ideally a unique identifier from your database like a user ID or email address.
	UserID string `json:"user_id"`
	// Workbench: Configuration for workbench behavior.
	Workbench *RouterSessionCreateRequestWorkbench `json:"workbench,omitzero"`
}

// RouterSessionConfigExecute holds structured response data returned by the Composio API (enable_multi_execute).
type RouterSessionConfigExecute struct {
	// EnableMultiExecute: EnableMultiExecute stores the "enable_multi_execute" field value.
	EnableMultiExecute bool `json:"enable_multi_execute,omitzero"`
}

// RouterSessionItemHandler holds structured response data returned by the Composio API (action, condition, fallback_action, timeout_ms, and more).
type RouterSessionItemHandler struct {
	// Action: Action stores the "action" field value.
	Action string `json:"action"`
	// Condition: What to block, written as a plain sentence.
	Condition string `json:"condition"`
	// FallbackAction: What happens to the call when your endpoint times out, can't be reached, or sends an answer that can't be read.
	FallbackAction string `json:"fallback_action"`
	// TimeoutMs: How long to wait for your endpoint to answer, in milliseconds.
	TimeoutMs int64 `json:"timeout_ms,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}

// RouterSessionConfigHooksItem holds structured response data returned by the Composio API (applies_to, handler, id, name, and more).
type RouterSessionConfigHooksItem struct {
	// AppliesTo: Which tools the hook covers: "all" for all of them, or only the listed toolkits.
	AppliesTo *HookAppliesTo `json:"applies_to"`
	// Handler: Handler stores the "handler" field value.
	Handler *RouterSessionItemHandler `json:"handler"`
	// ID: Unique within the session.
	ID string `json:"id"`
	// Name: A readable name.
	Name string `json:"name,omitzero"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
}

// RouterSessionManageConnections holds structured response data returned by the Composio API (callback_url, enable_connection_removal, enable_wait_for_connections, enabled).
type RouterSessionManageConnections struct {
	// CallbackURL: Custom callback URL for connected account auth flows.
	CallbackURL string `json:"callback_url,omitzero"`
	// EnableConnectionRemoval: Enable the "remove" action in COMPOSIO_MANAGE_CONNECTIONS.
	EnableConnectionRemoval bool `json:"enable_connection_removal,omitzero"`
	// EnableWaitForConnections: Enable the COMPOSIO_WAIT_FOR_CONNECTIONS tool for polling connection status.
	EnableWaitForConnections bool `json:"enable_wait_for_connections,omitzero"`
	// Enabled: Whether to enable the connection manager for automatic connection handling.
	Enabled bool `json:"enabled,omitzero"`
}

// RouterSessionMultiAccount holds structured response data returned by the Composio API (enable, max_accounts_per_toolkit, require_explicit_selection).
type RouterSessionMultiAccount struct {
	// Enable: When true, enables multi-account mode for this session.
	Enable bool `json:"enable,omitzero"`
	// MaxAccountsPerToolkit: Maximum number of connected accounts allowed per toolkit.
	MaxAccountsPerToolkit int64 `json:"max_accounts_per_toolkit,omitzero"`
	// RequireExplicitSelection: When true, require explicit account selection when multiple accounts are connected.
	RequireExplicitSelection bool `json:"require_explicit_selection,omitzero"`
}

// RouterSessionConfigPreload holds structured response data returned by the Composio API (tools).
type RouterSessionConfigPreload struct {
	// Tools: Explicit preloaded tool slugs, or "all" when the session dynamically exposes all app tools allowed by its filters.
	Tools json.RawMessage `json:"tools"`
}

// RouterSessionProxyExecute holds structured response data returned by the Composio API (enable).
type RouterSessionProxyExecute struct {
	// Enable: When true, enables proxy execute outside the workbench.
	Enable bool `json:"enable"`
}

// RouterSessionConfigToolkits holds structured response data returned by the Composio API (disabled, enabled, require_approval).
type RouterSessionConfigToolkits struct {
	// Disabled: Disabled stores the "disabled" field value.
	Disabled []string `json:"disabled"`
	// Enabled: Enabled stores the "enabled" field value.
	Enabled []string `json:"enabled"`
	// RequireApproval: Tool calls matched here pause until the user approves them.
	RequireApproval []string `json:"require_approval"`
}

// RouterSessionConfigWorkbench holds structured response data returned by the Composio API (auto_offload_threshold, enable, proxy_execution_enabled, sandbox_size, and more).
type RouterSessionConfigWorkbench struct {
	// AutoOffloadThreshold: Character threshold after which tool execution response are saved to a file in workbench.
	AutoOffloadThreshold float64 `json:"auto_offload_threshold,omitzero"`
	// Enable: Whether the workbench (code execution sandbox) is enabled.
	Enable bool `json:"enable,omitzero"`
	// ProxyExecutionEnabled: Whether proxy execution is enabled in the workbench.
	ProxyExecutionEnabled bool `json:"proxy_execution_enabled,omitzero"`
	// SandboxSize: Sandbox compute tier: standard (1 vCPU / 1 GB), medium (2 vCPU / 2 GB), large (4 vCPU / 4 GB), xlarge (8 vCPU / 8 GB).
	SandboxSize string `json:"sandbox_size,omitzero"`
	// ToolExecutionEnabled: Whether tool execution is enabled in the workbench.
	ToolExecutionEnabled bool `json:"tool_execution_enabled,omitzero"`
}

// RouterSessionConfig holds structured response data returned by the Composio API (auth_configs, connected_accounts, execute, hooks, and more).
type RouterSessionConfig struct {
	// AuthConfigs: Auth config overrides per toolkit.
	AuthConfigs json.RawMessage `json:"auth_configs,omitzero"`
	// ConnectedAccounts: All toolkits use the same format, either pinned ID arrays or account config objects with private or shared selections.
	ConnectedAccounts json.RawMessage `json:"connected_accounts,omitzero"`
	// Execute: Execute helper configuration.
	Execute *RouterSessionConfigExecute `json:"execute"`
	// Hooks: Hooks that run on this session's tool calls.
	Hooks []RouterSessionConfigHooksItem `json:"hooks,omitzero"`
	// Instant: Instant usage settings.
	Instant *InstantConfig `json:"instant"`
	// ManageConnections: Manage connections configuration.
	ManageConnections *RouterSessionManageConnections `json:"manage_connections,omitzero"`
	// MultiAccount: Multi-account configuration for this session.
	MultiAccount *RouterSessionMultiAccount `json:"multi_account,omitzero"`
	// Preload: Preload configuration.
	Preload *RouterSessionConfigPreload `json:"preload"`
	// ProxyExecute: Proxy execute configuration for this session.
	ProxyExecute *RouterSessionProxyExecute `json:"proxy_execute,omitzero"`
	// Search: Search helper configuration.
	Search *RouterSessionProxyExecute `json:"search"`
	// Tags: MCP tool annotation hints for filtering tools with enabled/disabled support, and experimentally the tags whose tools need approval.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - either enabled list or disabled list, or toolkits whose tools need approval.
	Toolkits *RouterSessionConfigToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit: tools to enable or disable, or tools that need approval.
	Tools json.RawMessage `json:"tools,omitzero"`
	// UserID: User identifier for this session.
	UserID string `json:"user_id"`
	// Workbench: Workbench configuration.
	Workbench *RouterSessionConfigWorkbench `json:"workbench,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSessionConfig, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSessionConfig) UnmarshalJSON(data []byte) error {
	type alias RouterSessionConfig
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSessionConfig, merging preserved Extra fields.
func (v RouterSessionConfig) MarshalJSON() ([]byte, error) {
	type alias RouterSessionConfig
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSessionToolsItem holds structured response data returned by the Composio API (description, input_schema, name, original_slug, and more).
type RouterSessionToolsItem struct {
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// InputSchema: InputSchema stores the "input_schema" field value.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// OriginalSlug: Original tool slug as provided by the user.
	OriginalSlug string `json:"original_slug"`
	// OutputSchema: OutputSchema stores the "output_schema" field value.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: Echoes the SDK-local preload hint provided for this tool.
	Preload bool `json:"preload,omitzero"`
	// Slug: Prefixed tool slug (e.g. LOCAL_CRM_FIND_CUSTOMER).
	Slug string `json:"slug"`
}

// RouterSessionToolkitsItem holds structured response data returned by the Composio API (description, name, preload, slug, and more).
type RouterSessionToolkitsItem struct {
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// Preload: Echoes the SDK-local preload hint provided for this toolkit.
	Preload bool `json:"preload,omitzero"`
	// Slug: Slug stores the "slug" field value.
	Slug string `json:"slug"`
	// Tools: Tools stores the "tools" field value.
	Tools []RouterSessionToolsItem `json:"tools"`
}

// RouterSessionToolsItem2 holds structured response data returned by the Composio API (description, extends_toolkit, input_schema, name, and more).
type RouterSessionToolsItem2 struct {
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// ExtendsToolkit: ExtendsToolkit stores the "extends_toolkit" field value.
	ExtendsToolkit string `json:"extends_toolkit,omitzero"`
	// InputSchema: InputSchema stores the "input_schema" field value.
	InputSchema json.RawMessage `json:"input_schema"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// OriginalSlug: Original tool slug as provided by the user.
	OriginalSlug string `json:"original_slug"`
	// OutputSchema: OutputSchema stores the "output_schema" field value.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// Preload: Echoes the SDK-local preload hint provided for this tool.
	Preload bool `json:"preload,omitzero"`
	// Slug: Prefixed tool slug (e.g. LOCAL_GMAIL_GET_IMPORTANT_EMAILS).
	Slug string `json:"slug"`
}

// RouterSessionConfigRef holds structured response data returned by the Composio API (id).
type RouterSessionConfigRef struct {
	// ID: ID stores the "id" field value.
	ID string `json:"id"`
}

// RouterSessionExperimental holds structured response data returned by the Composio API (assistive_prompt, custom_toolkits, custom_tools, no_elicitation_support_fallback, and more).
type RouterSessionExperimental struct {
	// AssistivePrompt: The assistive system prompt for the tool router session.
	AssistivePrompt string `json:"assistive_prompt,omitzero"`
	// CustomToolkits: User-defined custom toolkits with grouped tools (no-auth).
	CustomToolkits []RouterSessionToolkitsItem `json:"custom_toolkits,omitzero"`
	// CustomTools: Custom tools — standalone or extending Composio toolkits.
	CustomTools []RouterSessionToolsItem2 `json:"custom_tools,omitzero"`
	// NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
	NoElicitationSupportFallback string `json:"no_elicitation_support_fallback,omitzero"`
	// SourceSessionConfig: Experimental provenance for the reusable Session config most recently applied to this Session.
	SourceSessionConfig *RouterSessionConfigRef `json:"source_session_config,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSessionExperimental, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSessionExperimental) UnmarshalJSON(data []byte) error {
	type alias RouterSessionExperimental
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSessionExperimental, merging preserved Extra fields.
func (v RouterSessionExperimental) MarshalJSON() ([]byte, error) {
	type alias RouterSessionExperimental
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSessionMCP holds structured response data returned by the Composio API (type, url).
type RouterSessionMCP struct {
	// Type: The type of the MCP server.
	Type string `json:"type"`
	// URL: The URL of the MCP server.
	URL string `json:"url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSessionMCP, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSessionMCP) UnmarshalJSON(data []byte) error {
	type alias RouterSessionMCP
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSessionMCP, merging preserved Extra fields.
func (v RouterSessionMCP) MarshalJSON() ([]byte, error) {
	type alias RouterSessionMCP
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSessionWarningsItem holds structured response data returned by the Composio API (code, message).
type RouterSessionWarningsItem struct {
	// Code: Stable machine code identifying the advisory.
	Code string `json:"code"`
	// Message: Human-readable description of the advisory.
	Message string `json:"message"`
}

// RouterSession holds structured response data returned by the Composio API (config, config_version, experimental, mcp, and more).
type RouterSession struct {
	// Config: The configuration used to create this session.
	Config *RouterSessionConfig `json:"config"`
	// ConfigVersion: Monotonic version of the config.
	ConfigVersion int64 `json:"config_version"`
	// Experimental: Experimental v3.1 features - may change without notice.
	Experimental *RouterSessionExperimental `json:"experimental,omitzero"`
	// MCP: MCP stores the "mcp" field value.
	MCP *RouterSessionMCP `json:"mcp"`
	// SessionID: The identifier of the session.
	SessionID string `json:"session_id"`
	// ToolRouterTools: List of available tools in this session.
	ToolRouterTools []string `json:"tool_router_tools"`
	// Warnings: Advisory list — the session exists and is usable, but the listed issues may warrant attention.
	Warnings []RouterSessionWarningsItem `json:"warnings,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSession, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSession) UnmarshalJSON(data []byte) error {
	type alias RouterSession
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSession, merging preserved Extra fields.
func (v RouterSession) MarshalJSON() ([]byte, error) {
	type alias RouterSession
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSessionDeleteResponse holds structured response data returned by the Composio API (deleted, session_id).
type RouterSessionDeleteResponse struct {
	// Deleted: Always true — present to make the outcome explicit.
	Deleted bool `json:"deleted"`
	// SessionID: The unique identifier of the deleted tool router session.
	SessionID string `json:"session_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSessionDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSessionDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias RouterSessionDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSessionDeleteResponse, merging preserved Extra fields.
func (v RouterSessionDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias RouterSessionDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSessionUpdateRequestExperimental carries JSON request parameters sent to the Composio API (disable_plan_search, fast_mode, link_url_overwrite, no_elicitation_support_fallback, and more).
type RouterSessionUpdateRequestExperimental struct {
	// DisablePlanSearch: Set to true to stop tool search from returning cached plans (recommended_plan_steps, known_pitfalls, reference_workbench_snippets) in this.
	DisablePlanSearch *bool `json:"disable_plan_search,omitzero"`
	// FastMode: Fast mode reduces search latency.
	FastMode *bool `json:"fast_mode,omitzero"`
	// LinkURLOverwrite: Experimental base URL override for connection link redirects created from this tool-router session.
	LinkURLOverwrite string `json:"link_url_overwrite,omitzero"`
	// NoElicitationSupportFallback: What session MCP does with a tool call that needs approval when the MCP client can't ask the user.
	NoElicitationSupportFallback string `json:"no_elicitation_support_fallback,omitzero"`
	// Permissions: Per-tool elicitation permission config.
	Permissions *RouterSessionCreateRequestPermissions `json:"permissions,omitzero"`
	// SessionConfigID: Session config to apply to this Session, or null to detach it.
	SessionConfigID string `json:"session_config_id,omitzero"`
	// SubmitFeedback: Exposes the COMPOSIO_SUBMIT_FEEDBACK helper tool in this session so the agent can report tool executions with empty, incorrect, or failed results.
	SubmitFeedback *RouterSessionCreateRequestProxyExecute `json:"submit_feedback,omitzero"`
}

// RouterSessionUpdateRequest carries JSON request parameters sent to the Composio API (auth_configs, connected_accounts, execute, expected_config_version, and more).
type RouterSessionUpdateRequest struct {
	// AuthConfigs: The auth configs to use for the session.
	AuthConfigs json.RawMessage `json:"auth_configs,omitzero"`
	// ConnectedAccounts: Replace the entire map using one format for all toolkits.
	ConnectedAccounts json.RawMessage `json:"connected_accounts,omitzero"`
	// Execute: Execute stores the "execute" field value.
	Execute *RouterSessionCreateRequestExecute `json:"execute,omitzero"`
	// ExpectedConfigVersion: Apply the patch only if the session's current config_version equals this value.
	ExpectedConfigVersion *int64 `json:"expected_config_version,omitzero"`
	// Experimental: Experimental stores the "experimental" field value.
	Experimental *RouterSessionUpdateRequestExperimental `json:"experimental,omitzero"`
	// Hooks: Hooks that run on this session's tool calls.
	Hooks []RouterSessionCreateRequestHooksItem `json:"hooks,omitzero"`
	// Instant: Controls instant usage, subject to project permission and session toolkit and tool restrictions.
	Instant *InstantConfig `json:"instant,omitzero"`
	// ManageConnections: ManageConnections stores the "manage_connections" field value.
	ManageConnections *RouterSessionCreateRequestManageConnections `json:"manage_connections,omitzero"`
	// MultiAccount: MultiAccount stores the "multi_account" field value.
	MultiAccount *RouterSessionCreateRequestMultiAccount `json:"multi_account,omitzero"`
	// Preload: Preload configuration.
	Preload *RouterSessionCreateRequestPreload `json:"preload,omitzero"`
	// ProxyExecute: ProxyExecute stores the "proxy_execute" field value.
	ProxyExecute *RouterSessionCreateRequestProxyExecute `json:"proxy_execute,omitzero"`
	// Search: Search stores the "search" field value.
	Search *RouterSessionCreateRequestSubmitFeedback `json:"search,omitzero"`
	// Tags: Session-wide tags for filtering tools.
	Tags *TagsFilter `json:"tags,omitzero"`
	// Toolkits: Toolkit configuration - specify either enable toolkits (allowlist) or disable toolkits (denylist).
	Toolkits *SessionConfigSpecToolkits `json:"toolkits,omitzero"`
	// Tools: Tool-level configuration per toolkit.
	Tools json.RawMessage `json:"tools,omitzero"`
	// Workbench: Workbench stores the "workbench" field value.
	Workbench *RouterSessionCreateRequestWorkbench `json:"workbench,omitzero"`
}

// RouterAttachRequestExperimental carries JSON request parameters sent to the Composio API (custom_toolkits, custom_tools).
type RouterAttachRequestExperimental struct {
	// CustomToolkits: Custom toolkits with grouped tools.
	CustomToolkits []RouterSessionCreateRequestToolkitsItem `json:"custom_toolkits,omitzero"`
	// CustomTools: Custom tools to include in search.
	CustomTools []RouterSessionCreateRequestToolsItem2 `json:"custom_tools,omitzero"`
}

// RouterAttachRequest carries JSON request parameters sent to the Composio API (experimental).
type RouterAttachRequest struct {
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
}

// RouterHistoryItem holds structured response data returned by the Composio API (config, created_at, is_current, version).
type RouterHistoryItem struct {
	// Config: The session configuration at this version.
	Config *RouterSessionConfig `json:"config"`
	// CreatedAt: ISO timestamp.
	CreatedAt string `json:"created_at"`
	// IsCurrent: True only for the live (current) session config, present on the first page.
	IsCurrent bool `json:"is_current"`
	// Version: The config version this entry represents.
	Version int64 `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterHistoryItem, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterHistoryItem) UnmarshalJSON(data []byte) error {
	type alias RouterHistoryItem
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterHistoryItem, merging preserved Extra fields.
func (v RouterHistoryItem) MarshalJSON() ([]byte, error) {
	type alias RouterHistoryItem
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterExecuteRequestInputResponsesEntry carries JSON request parameters sent to the Composio API (action, content).
type RouterExecuteRequestInputResponsesEntry struct {
	// Action: `accept` when the user submitted the form, `decline` when they said no, `cancel` when they dismissed it.
	Action string `json:"action"`
	// Content: With `accept`, the user's answer: fields matching the question's `requested_schema`.
	Content json.RawMessage `json:"content,omitzero"`
}

// RouterExecuteRequest carries JSON request parameters sent to the Composio API (account, arguments, enable_auto_workbench_offload, experimental, and more).
type RouterExecuteRequest struct {
	// Account: Account identifier to specify which connected account to use for direct tool execution.
	Account string `json:"account,omitzero"`
	// Arguments: The arguments required by the tool.
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// EnableAutoWorkbenchOffload: When true, direct non-meta tool execution may return a workbench offload preview if the response exceeds the configured threshold and the.
	EnableAutoWorkbenchOffload *bool `json:"enable_auto_workbench_offload,omitzero"`
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
	// InputResponses: The user's answers to an `input_required` response, keyed by the ids in its `input_requests`.
	InputResponses map[string]RouterExecuteRequestInputResponsesEntry `json:"input_responses,omitzero"`
	// RequestState: The `request_state` from the `input_required` response, sent back unchanged with `input_responses`.
	RequestState string `json:"request_state,omitzero"`
	// ToolSlug: The unique slug identifier of the tool to execute.
	ToolSlug string `json:"tool_slug"`
}

// RouterExecuteResponseHookResultsItem holds structured response data returned by the Composio API (detail, id, outcome, status).
type RouterExecuteResponseHookResultsItem struct {
	// Detail: The reason the hook is unavailable, for example `The webhook endpoint timed out`.
	Detail string `json:"detail,omitzero"`
	// ID: The hook id.
	ID string `json:"id"`
	// Outcome: What the hook decided.
	Outcome string `json:"outcome"`
	// Status: Status stores the "status" field value.
	Status string `json:"status"`
}

// RouterExecuteResponseInputRequestsEntry holds structured response data returned by the Composio API (message, mode, requested_schema, type).
type RouterExecuteResponseInputRequestsEntry struct {
	// Message: Text to show the user.
	Message string `json:"message"`
	// Mode: Always `form`: collect the answer with a form built from `requested_schema`.
	Mode string `json:"mode"`
	// RequestedSchema: JSON Schema for the answer.
	RequestedSchema json.RawMessage `json:"requested_schema"`
	// Type: Always `elicitation`.
	Type string `json:"type"`
}

// RouterExecuteResponseInstantCharge holds structured response data returned by the Composio API (amount, charged_by, currency).
type RouterExecuteResponseInstantCharge struct {
	// Amount: Instant charge in USD as an exact non-negative decimal string, with up to 12 fractional digits.
	Amount string `json:"amount"`
	// ChargedBy: Entity charging for instant usage.
	ChargedBy string `json:"charged_by"`
	// Currency: Currency of the instant charge.
	Currency string `json:"currency"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterExecuteResponseInstantCharge, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterExecuteResponseInstantCharge) UnmarshalJSON(data []byte) error {
	type alias RouterExecuteResponseInstantCharge
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterExecuteResponseInstantCharge, merging preserved Extra fields.
func (v RouterExecuteResponseInstantCharge) MarshalJSON() ([]byte, error) {
	type alias RouterExecuteResponseInstantCharge
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterExecuteResponseReason holds structured response data returned by the Composio API (hook_id, type).
type RouterExecuteResponseReason struct {
	// HookID: HookID stores the "hook_id" field value.
	HookID string `json:"hook_id"`
	// Type: A before_execute hook stopped the call.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterExecuteResponseReason, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterExecuteResponseReason) UnmarshalJSON(data []byte) error {
	type alias RouterExecuteResponseReason
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterExecuteResponseReason, merging preserved Extra fields.
func (v RouterExecuteResponseReason) MarshalJSON() ([]byte, error) {
	type alias RouterExecuteResponseReason
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterExecuteResponse holds structured response data returned by the Composio API (data, error, hook_results, input_requests, and more).
type RouterExecuteResponse struct {
	// Data: The data returned by the tool execution.
	Data json.RawMessage `json:"data"`
	// Error: Error message if the execution failed, null otherwise.
	Error string `json:"error"`
	// HookResults: The session hooks that ran on this call, each with its result.
	HookResults []RouterExecuteResponseHookResultsItem `json:"hook_results,omitzero"`
	// InputRequests: Questions for the user, keyed by an ID the answers must reuse.
	InputRequests map[string]RouterExecuteResponseInputRequestsEntry `json:"input_requests"`
	// InstantCharge: Returned only when the session enables instant.return_instant_charge and a charge is available. Failed individual tool calls omit it..
	InstantCharge *RouterExecuteResponseInstantCharge `json:"instant_charge,omitzero"`
	// LogID: Unique identifier for the execution log.
	LogID string `json:"log_id"`
	// Message: A message for the agent.
	Message string `json:"message"`
	// Reason: Reason stores the "reason" field value.
	Reason *RouterExecuteResponseReason `json:"reason"`
	// RequestState: Send this back unchanged in `request_state` with the answers.
	RequestState string `json:"request_state,omitzero"`
	// ResultType: The tool ran and succeeded.
	ResultType string `json:"result_type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterExecuteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterExecuteResponse) UnmarshalJSON(data []byte) error {
	type alias RouterExecuteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterExecuteResponse, merging preserved Extra fields.
func (v RouterExecuteResponse) MarshalJSON() ([]byte, error) {
	type alias RouterExecuteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterExecuteMetaRequest carries JSON request parameters sent to the Composio API (arguments, experimental, input_responses, request_state, and more).
type RouterExecuteMetaRequest struct {
	// Arguments: The arguments required by the meta tool.
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
	// InputResponses: The user's answers to an `input_required` response, keyed by the ids in its `input_requests`.
	InputResponses map[string]RouterExecuteRequestInputResponsesEntry `json:"input_responses,omitzero"`
	// RequestState: The `request_state` from the `input_required` response, sent back unchanged with `input_responses`.
	RequestState string `json:"request_state,omitzero"`
	// Slug: The unique slug identifier of the meta tool to execute.
	Slug string `json:"slug"`
}

// RouterLinkRequest carries JSON request parameters sent to the Composio API (alias, callback_url, experimental, toolkit).
type RouterLinkRequest struct {
	// Alias: A human-readable alias for this connected account.
	Alias string `json:"alias,omitzero"`
	// CallbackURL: URL where users will be redirected after completing auth.
	CallbackURL string `json:"callback_url,omitzero"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountCreateRequestExperimental `json:"experimental,omitzero"`
	// Toolkit: The unique slug identifier of the toolkit to connect.
	Toolkit string `json:"toolkit"`
}

// RouterLinkResponse holds structured response data returned by the Composio API (connected_account_id, experimental, link_token, redirect_url).
type RouterLinkResponse struct {
	// ConnectedAccountID: The unique identifier for the connected account.
	ConnectedAccountID string `json:"connected_account_id"`
	// Experimental: Experimental features - not stable, may be modified or removed in future versions.
	Experimental *ConnectedAccountSummaryExperimental `json:"experimental,omitzero"`
	// LinkToken: Token used to complete the authentication flow.
	LinkToken Secret `json:"link_token"`
	// RedirectURL: The URL where users should be redirected to complete OAuth.
	RedirectURL string `json:"redirect_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterLinkResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterLinkResponse) UnmarshalJSON(data []byte) error {
	type alias RouterLinkResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterLinkResponse, merging preserved Extra fields.
func (v RouterLinkResponse) MarshalJSON() ([]byte, error) {
	type alias RouterLinkResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MountDeleteRequest carries JSON request parameters sent to the Composio API (mount_relative_path).
type MountDeleteRequest struct {
	// MountRelativePath: Relative file path within the mount.
	MountRelativePath string `json:"mount_relative_path"`
}

// MountDownloadRequest carries JSON request parameters for [ToolRouterService.MountDownloadURL].
type MountDownloadRequest struct {
	// MountRelativePath: Relative file path within the mount to download.
	MountRelativePath string `json:"mount_relative_path"`
}

// MountDeleteResponse holds structured response data returned by the Composio API (mount_relative_path, sandbox_mount_prefix).
type MountDeleteResponse struct {
	// MountRelativePath: Relative file path that was deleted.
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MountDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MountDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias MountDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MountDeleteResponse, merging preserved Extra fields.
func (v MountDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias MountDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MountDownloadResponse holds structured response data returned by the Composio API (download_url, expires_at, mount_relative_path, sandbox_mount_prefix).
type MountDownloadResponse struct {
	// DownloadURL: Presigned download URL for the file.
	DownloadURL string `json:"download_url"`
	// ExpiresAt: ISO 8601 timestamp when the download URL expires.
	ExpiresAt string `json:"expires_at"`
	// MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MountDownloadResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MountDownloadResponse) UnmarshalJSON(data []byte) error {
	type alias MountDownloadResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MountDownloadResponse, merging preserved Extra fields.
func (v MountDownloadResponse) MarshalJSON() ([]byte, error) {
	type alias MountDownloadResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MountItemListResponseItemsItem holds structured response data returned by the Composio API (last_modified, mount_relative_path, sandbox_mount_prefix, size).
type MountItemListResponseItemsItem struct {
	// LastModified: ISO 8601 timestamp of last modification.
	LastModified string `json:"last_modified"`
	// MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// Size: File size in bytes.
	Size float64 `json:"size"`
}

// MountItemListResponse holds structured response data returned by the Composio API (items, next_cursor).
type MountItemListResponse struct {
	// Items: List of files in the mount.
	Items []MountItemListResponseItemsItem `json:"items"`
	// NextCursor: Cursor for the next page of results.
	NextCursor string `json:"next_cursor,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MountItemListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MountItemListResponse) UnmarshalJSON(data []byte) error {
	type alias MountItemListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MountItemListResponse, merging preserved Extra fields.
func (v MountItemListResponse) MarshalJSON() ([]byte, error) {
	type alias MountItemListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// MountUploadRequest carries JSON request parameters sent to the Composio API (mimetype, mount_relative_path).
type MountUploadRequest struct {
	// Mimetype: MIME type of the file being uploaded.
	Mimetype string `json:"mimetype,omitzero"`
	// MountRelativePath: Supports subdirectories (e.g. "data/output.csv", "images/charts/chart.png").
	MountRelativePath string `json:"mount_relative_path"`
}

// MountUploadResponse holds structured response data returned by the Composio API (expires_at, mount_relative_path, sandbox_mount_prefix, upload_url).
type MountUploadResponse struct {
	// ExpiresAt: ISO 8601 timestamp when the upload URL expires.
	ExpiresAt string `json:"expires_at"`
	// MountRelativePath: Relative file path within the mount (e.g. "report.pdf").
	MountRelativePath string `json:"mount_relative_path"`
	// SandboxMountPrefix: Absolute mount path inside the sandbox (e.g. /mnt/files).
	SandboxMountPrefix string `json:"sandbox_mount_prefix"`
	// UploadURL: Presigned upload URL — PUT the file content here.
	UploadURL string `json:"upload_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes MountUploadResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *MountUploadResponse) UnmarshalJSON(data []byte) error {
	type alias MountUploadResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes MountUploadResponse, merging preserved Extra fields.
func (v MountUploadResponse) MarshalJSON() ([]byte, error) {
	type alias MountUploadResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterProxyRequestBinaryBody carries JSON request parameters sent to the Composio API (base64, content_type, url).
type RouterProxyRequestBinaryBody struct {
	// Base64: Base64-encoded binary data.
	Base64 string `json:"base64"`
	// ContentType: Content-Type header to use for the request.
	ContentType string `json:"content_type,omitzero"`
	// URL: URL to fetch binary content from.
	URL string `json:"url"`
}

// RouterProxyRequestCustomConnectionDataVal carries JSON request parameters sent to the Composio API (COMPANYDOMAIN, access_token, account_id, account_url, and more).
type RouterProxyRequestCustomConnectionDataVal struct {
	// Companydomain: Companydomain stores the "COMPANYDOMAIN" field value.
	Companydomain string `json:"COMPANYDOMAIN,omitzero"`
	// AccessToken: AccessToken stores the "access_token" field value.
	AccessToken Secret `json:"access_token"`
	// AccountID: AccountID stores the "account_id" field value.
	AccountID string `json:"account_id,omitzero"`
	// AccountURL: AccountURL stores the "account_url" field value.
	AccountURL string `json:"account_url,omitzero"`
	// APIKey: APIKey stores the "api_key" field value.
	APIKey Secret `json:"api_key,omitzero"`
	// APIURL: APIURL stores the "api_url" field value.
	APIURL string `json:"api_url,omitzero"`
	// ApplicationID: ApplicationID stores the "application_id" field value.
	ApplicationID string `json:"application_id,omitzero"`
	// AuthedUser: for slack user scopes.
	AuthedUser *ConnectLinkRequestConnectionDataAuthedUser `json:"authed_user,omitzero"`
	// BaseURL: BaseURL stores the "base_url" field value.
	BaseURL string `json:"base_url,omitzero"`
	// BasicEncoded: BasicEncoded stores the "basic_encoded" field value.
	BasicEncoded string `json:"basic_encoded,omitzero"`
	// BearerToken: BearerToken stores the "bearer_token" field value.
	BearerToken Secret `json:"bearer_token,omitzero"`
	// BorneoDashboardURL: BorneoDashboardURL stores the "borneo_dashboard_url" field value.
	BorneoDashboardURL string `json:"borneo_dashboard_url,omitzero"`
	// CallbackURL: CallbackURL stores the "callback_url" field value.
	CallbackURL string `json:"callback_url,omitzero"`
	// ClientID: Dynamically registered client ID.
	ClientID string `json:"client_id,omitzero"`
	// ClientIDIssuedAt: ClientIDIssuedAt stores the "client_id_issued_at" field value.
	ClientIDIssuedAt *float64 `json:"client_id_issued_at,omitzero"`
	// ClientSecret: Dynamically registered client secret.
	ClientSecret Secret `json:"client_secret,omitzero"`
	// ClientSecretExpiresAt: ClientSecretExpiresAt stores the "client_secret_expires_at" field value.
	ClientSecretExpiresAt *float64 `json:"client_secret_expires_at,omitzero"`
	// ConsumerKey: ConsumerKey stores the "consumer_key" field value.
	ConsumerKey string `json:"consumer_key,omitzero"`
	// CredentialsJSON: CredentialsJSON stores the "credentials_json" field value.
	CredentialsJSON string `json:"credentials_json,omitzero"`
	// Dc: Dc stores the "dc" field value.
	Dc string `json:"dc,omitzero"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName,omitzero"`
	// Domain: Domain stores the "domain" field value.
	Domain string `json:"domain,omitzero"`
	// ExpiresAt: ExpiresAt stores the "expires_at" field value.
	ExpiresAt string `json:"expires_at,omitzero"`
	// ExpiresIn: ExpiresIn stores the "expires_in" field value.
	ExpiresIn json.RawMessage `json:"expires_in,omitzero"`
	// Extension: Extension stores the "extension" field value.
	Extension string `json:"extension,omitzero"`
	// ExtraTokenData: ExtraTokenData stores the "extra_token_data" field value.
	ExtraTokenData json.RawMessage `json:"extra_token_data,omitzero"`
	// FormAPIBaseURL: FormAPIBaseURL stores the "form_api_base_url" field value.
	FormAPIBaseURL string `json:"form_api_base_url,omitzero"`
	// GenericAPIKey: GenericAPIKey stores the "generic_api_key" field value.
	GenericAPIKey Secret `json:"generic_api_key,omitzero"`
	// IDToken: IDToken stores the "id_token" field value.
	IDToken Secret `json:"id_token,omitzero"`
	// InstallationID: InstallationID stores the "installation_id" field value.
	InstallationID string `json:"installation_id,omitzero"`
	// InstanceEndpoint: InstanceEndpoint stores the "instanceEndpoint" field value.
	InstanceEndpoint string `json:"instanceEndpoint,omitzero"`
	// InstanceName: InstanceName stores the "instanceName" field value.
	InstanceName string `json:"instanceName,omitzero"`
	// LongRedirectURL: Whether to return the redirect url without shortening.
	LongRedirectURL *bool `json:"long_redirect_url,omitzero"`
	// OAuthToken: OAuthToken stores the "oauth_token" field value.
	OAuthToken Secret `json:"oauth_token,omitzero"`
	// OAuthTokenSecret: OAuthTokenSecret stores the "oauth_token_secret" field value.
	OAuthTokenSecret Secret `json:"oauth_token_secret,omitzero"`
	// OAuthVerifier: OAuthVerifier stores the "oauth_verifier" field value.
	OAuthVerifier string `json:"oauth_verifier,omitzero"`
	// Password: Password stores the "password" field value.
	Password Secret `json:"password,omitzero"`
	// PrivateKey: PrivateKey stores the "private_key" field value.
	PrivateKey Secret `json:"private_key,omitzero"`
	// ProxyPassword: ProxyPassword stores the "proxy_password" field value.
	ProxyPassword Secret `json:"proxy_password,omitzero"`
	// ProxyUsername: ProxyUsername stores the "proxy_username" field value.
	ProxyUsername string `json:"proxy_username,omitzero"`
	// RedirectURL: RedirectURL stores the "redirectUrl" field value.
	RedirectURL string `json:"redirectUrl,omitzero"`
	// RefreshToken: RefreshToken stores the "refresh_token" field value.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Region: Region stores the "region" field value.
	Region string `json:"region,omitzero"`
	// Scope: Scope stores the "scope" field value.
	Scope json.RawMessage `json:"scope,omitzero"`
	// ServerLocation: ServerLocation stores the "server_location" field value.
	ServerLocation string `json:"server_location,omitzero"`
	// Shop: Shop stores the "shop" field value.
	Shop string `json:"shop,omitzero"`
	// SiteName: SiteName stores the "site_name" field value.
	SiteName string `json:"site_name,omitzero"`
	// StatePrefix: The oauth2 state prefix for the connection.
	StatePrefix string `json:"state_prefix,omitzero"`
	// Subdomain: Subdomain stores the "subdomain" field value.
	Subdomain string `json:"subdomain,omitzero"`
	// Token: Token stores the "token" field value.
	Token Secret `json:"token,omitzero"`
	// TokenType: TokenType stores the "token_type" field value.
	TokenType string `json:"token_type,omitzero"`
	// Username: Username stores the "username" field value.
	Username string `json:"username,omitzero"`
	// Version: Version stores the "version" field value.
	Version string `json:"version,omitzero"`
	// WebhookSignature: WebhookSignature stores the "webhook_signature" field value.
	WebhookSignature string `json:"webhook_signature,omitzero"`
	// YourDomain: YourDomain stores the "your-domain" field value.
	YourDomain string `json:"your-domain,omitzero"`
	// YourServer: YourServer stores the "your_server" field value.
	YourServer string `json:"your_server,omitzero"`
}

// RouterProxyRequestCustomConnectionData carries JSON request parameters sent to the Composio API (authScheme, toolkitSlug, val).
type RouterProxyRequestCustomConnectionData struct {
	// AuthScheme: AuthScheme stores the "authScheme" field value.
	AuthScheme string `json:"authScheme"`
	// ToolkitSlug: ToolkitSlug stores the "toolkitSlug" field value.
	ToolkitSlug string `json:"toolkitSlug"`
	// Val: Val stores the "val" field value.
	Val *RouterProxyRequestCustomConnectionDataVal `json:"val"`
}

// RouterProxyRequestParametersItem carries JSON request parameters sent to the Composio API (name, type, value).
type RouterProxyRequestParametersItem struct {
	// Name: Parameter name.
	Name string `json:"name"`
	// Type: Parameter type (header or query).
	Type string `json:"type"`
	// Value: Parameter value.
	Value string `json:"value"`
}

// RouterProxyRequest carries JSON request parameters sent to the Composio API (binary_body, body, custom_connection_data, endpoint, and more).
type RouterProxyRequest struct {
	// BinaryBody: Binary body to send.
	BinaryBody *RouterProxyRequestBinaryBody `json:"binary_body,omitzero"`
	// Body: The request body (for POST, PUT, and PATCH requests).
	Body json.RawMessage `json:"body,omitzero"`
	// CustomConnectionData: CustomConnectionData stores the "custom_connection_data" field value.
	CustomConnectionData *RouterProxyRequestCustomConnectionData `json:"custom_connection_data,omitzero"`
	// Endpoint: The API endpoint to call (absolute URL or path relative to base URL of the connected account).
	Endpoint string `json:"endpoint"`
	// Method: The HTTP method to use for the request.
	Method string `json:"method"`
	// Parameters: Additional HTTP headers or query parameters to include in the request.
	Parameters []RouterProxyRequestParametersItem `json:"parameters,omitzero"`
	// ToolkitSlug: The slug of the toolkit to use for the request.
	ToolkitSlug string `json:"toolkit_slug"`
}

// RouterProxyResponseBinaryData holds structured response data returned by the Composio API (content_type, expires_at, size, url).
type RouterProxyResponseBinaryData struct {
	// ContentType: Content-Type of the binary data.
	ContentType string `json:"content_type"`
	// ExpiresAt: ISO 8601 timestamp when the URL expires.
	ExpiresAt string `json:"expires_at,omitzero"`
	// Size: File size in bytes.
	Size float64 `json:"size"`
	// URL: URL to download binary content.
	URL string `json:"url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterProxyResponseBinaryData, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterProxyResponseBinaryData) UnmarshalJSON(data []byte) error {
	type alias RouterProxyResponseBinaryData
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterProxyResponseBinaryData, merging preserved Extra fields.
func (v RouterProxyResponseBinaryData) MarshalJSON() ([]byte, error) {
	type alias RouterProxyResponseBinaryData
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterProxyResponse holds structured response data returned by the Composio API (binary_data, data, headers, hook_results, and more).
type RouterProxyResponse struct {
	// BinaryData: Binary body response data.
	BinaryData *RouterProxyResponseBinaryData `json:"binary_data,omitzero"`
	// Data: The response data returned from the proxied API.
	Data json.RawMessage `json:"data,omitzero"`
	// Headers: The HTTP headers returned from the proxied API.
	Headers json.RawMessage `json:"headers,omitzero"`
	// HookResults: The session hooks that ran on this request, each with its result.
	HookResults []RouterExecuteResponseHookResultsItem `json:"hook_results,omitzero"`
	// InputRequests: Questions for the user, keyed by an ID the answers must reuse.
	InputRequests map[string]RouterExecuteResponseInputRequestsEntry `json:"input_requests"`
	// Message: A message for the agent.
	Message string `json:"message"`
	// Reason: Reason stores the "reason" field value.
	Reason *RouterExecuteResponseReason `json:"reason"`
	// RequestState: Send this back unchanged in `request_state` with the answers.
	RequestState string `json:"request_state,omitzero"`
	// ResultType: The request was sent and the proxied API responded.
	ResultType string `json:"result_type"`
	// Status: The HTTP status code returned from the proxied API.
	Status float64 `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterProxyResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterProxyResponse) UnmarshalJSON(data []byte) error {
	type alias RouterProxyResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterProxyResponse, merging preserved Extra fields.
func (v RouterProxyResponse) MarshalJSON() ([]byte, error) {
	type alias RouterProxyResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSearchRequestQueriesItem carries JSON request parameters sent to the Composio API (known_fields, use_case).
type RouterSearchRequestQueriesItem struct {
	// KnownFields: Known field hints as key:value pairs (e.g., "channel_name:general, user_email:john@example.com"). Max 500 characters.
	KnownFields string `json:"known_fields,omitzero"`
	// UseCase: The task or use case to search tools for.
	UseCase string `json:"use_case"`
}

// RouterSearchRequest carries JSON request parameters sent to the Composio API (experimental, model, queries, search_strategy).
type RouterSearchRequest struct {
	// Experimental: Inline custom tools and toolkits for this request.
	Experimental *RouterAttachRequestExperimental `json:"experimental,omitzero"`
	// Model: Optional model hint for search/planning behavior (e.g., "gpt-4o").
	Model string `json:"model,omitzero"`
	// Queries: List of search queries to execute in parallel.
	Queries []RouterSearchRequestQueriesItem `json:"queries"`
	// SearchStrategy: Search path to use.
	SearchStrategy string `json:"search_strategy,omitzero"`
}

// RouterSearchResponseSnippetsItem holds structured response data returned by the Composio API (code, description).
type RouterSearchResponseSnippetsItem struct {
	// Code: Python code snippet for the workbench.
	Code string `json:"code"`
	// Description: Description of what the code snippet does.
	Description string `json:"description"`
}

// RouterSearchResponseResultsItem holds structured response data returned by the Composio API (cached_plan_usecase, difficulty, error, execution_guidance, and more).
type RouterSearchResponseResultsItem struct {
	// CachedPlanUsecase: Use case the cached plan was originally built for, if a cached plan is available.
	CachedPlanUsecase string `json:"cached_plan_usecase,omitzero"`
	// Difficulty: Task difficulty assessment (e.g., "easy - Simple single-tool operation with known parameters").
	Difficulty string `json:"difficulty,omitzero"`
	// Error: Error message if the search for this query failed, null otherwise.
	Error string `json:"error,omitzero"`
	// ExecutionGuidance: Guidance message about the search results, particularly when a cached plan is available.
	ExecutionGuidance string `json:"execution_guidance,omitzero"`
	// Index: 1-based index of the query in the request.
	Index float64 `json:"index"`
	// KnownPitfalls: Common pitfalls and considerations (only present when cached plan is available).
	KnownPitfalls []string `json:"known_pitfalls,omitzero"`
	// Memory: Memory data relevant to this query, grouped by app.
	Memory json.RawMessage `json:"memory,omitzero"`
	// PlanID: ID of cached plan if available.
	PlanID string `json:"plan_id,omitzero"`
	// PrimaryToolSlugs: List of main tool slugs matching the search criteria.
	PrimaryToolSlugs []string `json:"primary_tool_slugs"`
	// RecommendedPlanSteps: Workflow steps from cached plan (only present when cached plan is available).
	RecommendedPlanSteps []string `json:"recommended_plan_steps,omitzero"`
	// ReferenceWorkbenchSnippets: Reference Python code snippets for processing tool responses in the workbench (only present when cached plan is available).
	ReferenceWorkbenchSnippets []RouterSearchResponseSnippetsItem `json:"reference_workbench_snippets,omitzero"`
	// RelatedToolSlugs: List of related tool slugs that might be useful.
	RelatedToolSlugs []string `json:"related_tool_slugs"`
	// Toolkits: List of unique toolkit slugs used by tools in this query.
	Toolkits []string `json:"toolkits"`
	// UseCase: The use case that was searched.
	UseCase string `json:"use_case"`
}

// RouterSearchResponseSession holds structured response data returned by the Composio API (generate_id, id, instructions).
type RouterSearchResponseSession struct {
	// GenerateID: Whether a fresh session id was generated in this call.
	GenerateID bool `json:"generate_id"`
	// ID: Session identifier to be passed to subsequent meta tool calls as session_id.
	ID string `json:"id"`
	// Instructions: LLM-facing guidance on how to reuse this session id.
	Instructions string `json:"instructions"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSearchResponseSession, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSearchResponseSession) UnmarshalJSON(data []byte) error {
	type alias RouterSearchResponseSession
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSearchResponseSession, merging preserved Extra fields.
func (v RouterSearchResponseSession) MarshalJSON() ([]byte, error) {
	type alias RouterSearchResponseSession
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSearchResponseTimeInfo holds structured response data returned by the Composio API (current_time_utc, current_time_utc_epoch_seconds, message).
type RouterSearchResponseTimeInfo struct {
	// CurrentTimeUTC: Current time in ISO format (UTC).
	CurrentTimeUTC string `json:"current_time_utc"`
	// CurrentTimeUTCEpochSeconds: Current time as Unix epoch timestamp in seconds.
	CurrentTimeUTCEpochSeconds float64 `json:"current_time_utc_epoch_seconds"`
	// Message: Important message about time handling and timezone considerations.
	Message string `json:"message"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSearchResponseTimeInfo, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSearchResponseTimeInfo) UnmarshalJSON(data []byte) error {
	type alias RouterSearchResponseTimeInfo
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSearchResponseTimeInfo, merging preserved Extra fields.
func (v RouterSearchResponseTimeInfo) MarshalJSON() ([]byte, error) {
	type alias RouterSearchResponseTimeInfo
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterSearchResponseSchemaRefArgs holds structured response data returned by the Composio API (tool_slugs).
type RouterSearchResponseSchemaRefArgs struct {
	// ToolSlugs: Tool slugs to fetch schemas for.
	ToolSlugs []string `json:"tool_slugs"`
}

// RouterSearchResponseEntrySchemaRef holds structured response data returned by the Composio API (args, message, tool).
type RouterSearchResponseEntrySchemaRef struct {
	// Args: Arguments to pass to the tool.
	Args *RouterSearchResponseSchemaRefArgs `json:"args"`
	// Message: Instruction message for the LLM.
	Message string `json:"message,omitzero"`
	// Tool: Tool to call.
	Tool string `json:"tool"`
}

// RouterSearchResponseToolSchemasEntry holds structured response data returned by the Composio API (description, hasFullSchema, input_schema, output_schema, and more).
type RouterSearchResponseToolSchemasEntry struct {
	// Description: Description of the tool.
	Description string `json:"description,omitzero"`
	// HasFullSchema: Whether the full input_schema is included in this response.
	HasFullSchema bool `json:"hasFullSchema,omitzero"`
	// InputSchema: Input schema for the tool (only present when hasFullSchema is true).
	InputSchema json.RawMessage `json:"input_schema,omitzero"`
	// OutputSchema: Output/response schema for the tool.
	OutputSchema json.RawMessage `json:"output_schema,omitzero"`
	// SchemaRef: Reference to fetch full schema when hasFullSchema is false.
	SchemaRef *RouterSearchResponseEntrySchemaRef `json:"schemaRef,omitzero"`
	// ToolSlug: The slug of the tool.
	ToolSlug string `json:"tool_slug"`
	// Toolkit: The slug of the toolkit that provides this tool.
	Toolkit string `json:"toolkit"`
}

// RouterSearchResponseAccountsItem holds structured response data returned by the Composio API (account_type, alias, created_at, id, and more).
type RouterSearchResponseAccountsItem struct {
	// AccountType: Sharing model for this connected account.
	AccountType string `json:"account_type,omitzero"`
	// Alias: User-assigned alias for this account.
	Alias string `json:"alias,omitzero"`
	// CreatedAt: ISO 8601 timestamp of when the account was connected.
	CreatedAt string `json:"created_at"`
	// ID: Unique identifier for this account.
	ID string `json:"id"`
	// IsDefault: Whether this is the default account for the toolkit.
	IsDefault bool `json:"is_default"`
	// Status: Connection status (e.g., "active").
	Status string `json:"status"`
	// UserInfo: Information about the connected user (email, name, etc.).
	UserInfo json.RawMessage `json:"user_info,omitzero"`
}

// RouterSearchResponsePricesEntry holds structured response data returned by the Composio API (description, discount).
type RouterSearchResponsePricesEntry struct {
	// Description: Human-readable pricing description.
	Description string `json:"description,omitzero"`
	// Discount: Discount on top of provider charges.
	Discount string `json:"discount,omitzero"`
}

// RouterSearchResponseInstantAccount holds structured response data returned by the Composio API (allowed_tool_slugs, prices).
type RouterSearchResponseInstantAccount struct {
	// AllowedToolSlugs: Tools of this toolkit that run on the Composio instant account.
	AllowedToolSlugs []string `json:"allowed_tool_slugs"`
	// Prices: Price of each tool, keyed by tool slug.
	Prices map[string]RouterSearchResponsePricesEntry `json:"prices,omitzero"`
}

// RouterSearchResponseStatusesItem holds structured response data returned by the Composio API (account_selection, account_type, accounts, connection_details, and more).
type RouterSearchResponseStatusesItem struct {
	// AccountSelection: When "required", the agent must specify which account to use.
	AccountSelection string `json:"account_selection,omitzero"`
	// AccountType: Sharing model for the connected account when has_active_connection is true.
	AccountType string `json:"account_type,omitzero"`
	// Accounts: List of connected accounts for this toolkit.
	Accounts []RouterSearchResponseAccountsItem `json:"accounts,omitzero"`
	// ConnectionDetails: Connection details including auth config and connected account IDs.
	ConnectionDetails json.RawMessage `json:"connection_details,omitzero"`
	// CurrentUserInfo: Information about the currently connected user (email, name, etc.).
	CurrentUserInfo json.RawMessage `json:"current_user_info,omitzero"`
	// Description: Description of what the toolkit does and its capabilities.
	Description string `json:"description"`
	// HasActiveConnection: Whether an active connection exists for this toolkit.
	HasActiveConnection bool `json:"has_active_connection"`
	// InstantAccount: Present when the toolkit is connected through the Composio instant account rather than a connected account of the user.
	InstantAccount *RouterSearchResponseInstantAccount `json:"instant_account,omitzero"`
	// StatusMessage: Human-readable message about the connection status and next steps.
	StatusMessage string `json:"status_message"`
	// Toolkit: The toolkit slug identifier (e.g., "gmail", "slack").
	Toolkit string `json:"toolkit"`
}

// RouterSearchResponse holds structured response data returned by the Composio API (error, next_steps_guidance, results, session, and more).
type RouterSearchResponse struct {
	// Error: Error message if any searches failed, null if all succeeded.
	Error string `json:"error"`
	// NextStepsGuidance: Combined workflow guidance covering connections, planner, and memory usage.
	NextStepsGuidance []string `json:"next_steps_guidance"`
	// Results: Per-query search results with tools, reasoning, and memory.
	Results []RouterSearchResponseResultsItem `json:"results"`
	// Session: Session info for correlating meta tool calls.
	Session *RouterSearchResponseSession `json:"session"`
	// Success: Whether all searches completed successfully.
	Success bool `json:"success"`
	// TimeInfo: Time information for the query.
	TimeInfo *RouterSearchResponseTimeInfo `json:"time_info"`
	// ToolSchemas: Deduplicated tool definitions keyed by tool_slug for O(1) lookup.
	ToolSchemas map[string]RouterSearchResponseToolSchemasEntry `json:"tool_schemas"`
	// ToolkitConnectionStatuses: Connection status for all toolkits mentioned across all queries, with descriptions merged in.
	ToolkitConnectionStatuses []RouterSearchResponseStatusesItem `json:"toolkit_connection_statuses"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterSearchResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterSearchResponse) UnmarshalJSON(data []byte) error {
	type alias RouterSearchResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterSearchResponse, merging preserved Extra fields.
func (v RouterSearchResponse) MarshalJSON() ([]byte, error) {
	type alias RouterSearchResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterToolkitConnectedAccountAuthConfig holds structured response data returned by the Composio API (auth_scheme, id, is_composio_managed).
type RouterToolkitConnectedAccountAuthConfig struct {
	// AuthScheme: Authentication scheme type.
	AuthScheme string `json:"auth_scheme"`
	// ID: Auth config identifier.
	ID string `json:"id"`
	// IsComposioManaged: Whether this is a Composio-managed auth config.
	IsComposioManaged bool `json:"is_composio_managed"`
}

// RouterToolkitConnectedAccount holds structured response data returned by the Composio API (auth_config, created_at, id, status, and more).
type RouterToolkitConnectedAccount struct {
	// AuthConfig: Auth config details.
	AuthConfig *RouterToolkitConnectedAccountAuthConfig `json:"auth_config"`
	// CreatedAt: Creation timestamp.
	CreatedAt string `json:"created_at"`
	// ID: Connected account identifier.
	ID string `json:"id"`
	// Status: Connection status.
	Status string `json:"status"`
	// UserID: User identifier.
	UserID string `json:"user_id"`
}

// RouterToolkitMeta holds structured response data returned by the Composio API (description, isNoAuth, logo).
type RouterToolkitMeta struct {
	// Description: Description of the toolkit.
	Description string `json:"description"`
	// IsNoAuth: Duplicates the top-level is_no_auth field.
	IsNoAuth bool `json:"isNoAuth,omitzero"`
	// Logo: URL to the toolkit logo.
	Logo string `json:"logo"`
}

// RouterToolkit holds structured response data returned by the Composio API (composio_managed_auth_schemes, connected_account, enabled, is_no_auth, and more).
type RouterToolkit struct {
	// ComposioManagedAuthSchemes: Available Composio-managed auth schemes.
	ComposioManagedAuthSchemes []string `json:"composio_managed_auth_schemes"`
	// ConnectedAccount: Connected account if available.
	ConnectedAccount *RouterToolkitConnectedAccount `json:"connected_account"`
	// Enabled: Whether the toolkit is enabled.
	Enabled bool `json:"enabled"`
	// IsNoAuth: Whether the toolkit is no-auth.
	IsNoAuth bool `json:"is_no_auth"`
	// Meta: Toolkit metadata.
	Meta *RouterToolkitMeta `json:"meta"`
	// Name: Display name of the toolkit.
	Name string `json:"name"`
	// Slug: Unique slug identifier.
	Slug string `json:"slug"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterToolkit, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterToolkit) UnmarshalJSON(data []byte) error {
	type alias RouterToolkit
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterToolkit, merging preserved Extra fields.
func (v RouterToolkit) MarshalJSON() ([]byte, error) {
	type alias RouterToolkit
	return marshalWithExtra(alias(v), v.Extra)
}

// RouterToolDeprecatedToolkit holds structured response data returned by the Composio API (logo).
type RouterToolDeprecatedToolkit struct {
	// Logo: URL to the toolkit logo image.
	Logo string `json:"logo"`
}

// RouterToolDeprecated holds structured response data returned by the Composio API (available_versions, displayName, is_deprecated, toolkit, and more).
type RouterToolDeprecated struct {
	// AvailableVersions: List of all available versions for this tool.
	AvailableVersions []string `json:"available_versions"`
	// DisplayName: The display name of the tool.
	DisplayName string `json:"displayName"`
	// IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
	IsDeprecated bool `json:"is_deprecated"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *RouterToolDeprecatedToolkit `json:"toolkit"`
	// Version: Current version identifier of the tool.
	Version string `json:"version"`
}

// RouterToolScopeRequirements holds structured response data returned by the Composio API (all_of, source).
type RouterToolScopeRequirements struct {
	// AllOf: AllOf stores the "all_of" field value.
	AllOf []ScopeRequirementItem `json:"all_of"`
	// Source: Source stores the "source" field value.
	Source []string `json:"source,omitzero"`
}

// RouterToolToolkit holds structured response data returned by the Composio API (logo, name, slug).
type RouterToolToolkit struct {
	// Logo: URL to the toolkit logo image.
	Logo string `json:"logo"`
	// Name: Human-readable name of the parent toolkit.
	Name string `json:"name"`
	// Slug: Unique identifier of the parent toolkit.
	Slug string `json:"slug"`
}

// RouterTool holds structured response data returned by the Composio API (available_versions, deprecated, description, human_description, and more).
type RouterTool struct {
	// AvailableVersions: List of all available versions for this tool.
	AvailableVersions []string `json:"available_versions"`
	// Deprecated: Deprecated stores the "deprecated" field value.
	Deprecated *RouterToolDeprecated `json:"deprecated"`
	// Description: Detailed explanation of the tool's functionality and purpose.
	Description string `json:"description"`
	// HumanDescription: Human-friendly description of the tool, if available.
	HumanDescription string `json:"human_description,omitzero"`
	// InputParameters: Schema definition of required input parameters for the tool.
	InputParameters json.RawMessage `json:"input_parameters"`
	// Instant: Present only when the tool supports an Instant account and its selected toolkit version is the latest.
	Instant *InstantConfig `json:"instant,omitzero"`
	// IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
	IsDeprecated bool `json:"is_deprecated"`
	// Name: Human-readable display name of the tool.
	Name string `json:"name"`
	// NoAuth: Indicates if the tool can be used without authentication.
	NoAuth bool `json:"no_auth"`
	// OutputParameters: Schema definition of return values from the tool.
	OutputParameters json.RawMessage `json:"output_parameters"`
	// ScopeRequirements: Structured scope requirements for the tool.
	ScopeRequirements *RouterToolScopeRequirements `json:"scope_requirements"`
	// Scopes: List of scopes associated with the tool.
	Scopes []string `json:"scopes"`
	// Slug: Unique identifier for the tool.
	Slug string `json:"slug"`
	// Tags: List of tags associated with the tool for categorization and filtering.
	Tags *TagsFilter `json:"tags"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *RouterToolToolkit `json:"toolkit"`
	// Version: Current version of the tool.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RouterTool, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RouterTool) UnmarshalJSON(data []byte) error {
	type alias RouterTool
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RouterTool, merging preserved Extra fields.
func (v RouterTool) MarshalJSON() ([]byte, error) {
	type alias RouterTool
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolkitSummaryDeprecated holds structured response data returned by the Composio API (toolkitId).
type ToolkitSummaryDeprecated struct {
	// ToolkitID: ToolkitID stores the "toolkitId" field value.
	ToolkitID string `json:"toolkitId"`
}

// ToolkitSummaryInstant holds structured response data returned by the Composio API (supported).
type ToolkitSummaryInstant struct {
	// Supported: Supported stores the "supported" field value.
	Supported bool `json:"supported"`
}

// ToolkitSummaryMetaCategoriesItem holds structured response data returned by the Composio API (id, name).
type ToolkitSummaryMetaCategoriesItem struct {
	// ID: Category identifier.
	ID string `json:"id"`
	// Name: Human-readable category name.
	Name string `json:"name"`
}

// ToolkitSummaryMeta holds structured response data returned by the Composio API (app_url, categories, created_at, description, and more).
type ToolkitSummaryMeta struct {
	// AppURL: Link to the toolkit's main application or service website.
	AppURL string `json:"app_url,omitzero"`
	// Categories: List of categories associated with this toolkit.
	Categories []ToolkitSummaryMetaCategoriesItem `json:"categories"`
	// CreatedAt: Creation date and time of the toolkit.
	CreatedAt string `json:"created_at"`
	// Description: Human-readable description explaining the toolkit's purpose and functionality.
	Description string `json:"description"`
	// Logo: Image URL for the toolkit's branding.
	Logo string `json:"logo"`
	// ToolsCount: Count of available tools in this toolkit.
	ToolsCount float64 `json:"tools_count"`
	// TriggersCount: Count of available triggers in this toolkit.
	TriggersCount float64 `json:"triggers_count"`
	// UpdatedAt: Last modification date and time of the toolkit.
	UpdatedAt string `json:"updated_at"`
	// Version: Version of the toolkit.
	Version string `json:"version"`
}

// ToolkitSummary holds structured response data returned by the Composio API (access, app, auth_guide_url, auth_schemes, and more).
type ToolkitSummary struct {
	// Access: Custom toolkits only.
	Access string `json:"access,omitzero"`
	// App: Name used to group related toolkits.
	App string `json:"app"`
	// AuthGuideURL: URL to a guide page with authentication setup instructions for this toolkit.
	AuthGuideURL string `json:"auth_guide_url,omitzero"`
	// AuthSchemes: List of authentication methods supported by this toolkit.
	AuthSchemes []string `json:"auth_schemes,omitzero"`
	// ComposioManagedAuthSchemes: List of authentication methods that Composio manages for this toolkit.
	ComposioManagedAuthSchemes []string `json:"composio_managed_auth_schemes,omitzero"`
	// Deprecated: Deprecated toolkit ID.
	Deprecated *ToolkitSummaryDeprecated `json:"deprecated"`
	// Instant: Present when the latest version of this toolkit supports Instant accounts.
	Instant *ToolkitSummaryInstant `json:"instant,omitzero"`
	// IsLocalToolkit: DEPRECATED: This field is no longer meaningful and will always return false.
	IsLocalToolkit bool `json:"is_local_toolkit"`
	// Meta: Additional metadata about the toolkit.
	Meta *ToolkitSummaryMeta `json:"meta"`
	// Name: Human-readable name of the toolkit.
	Name string `json:"name"`
	// NoAuth: When true, this toolkit can be used without authentication.
	NoAuth bool `json:"no_auth,omitzero"`
	// Slug: URL-friendly unique identifier for the toolkit.
	Slug string `json:"slug"`
	// ToolkitType: How the toolkit is implemented: "api" for an API integration, "mcp" for an MCP server.
	ToolkitType string `json:"toolkit_type"`
	// Type: Toolkit provenance: "native" for Composio-managed toolkits, "custom" for a project-registered custom (MCP) toolkit.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolkitSummary, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolkitSummary) UnmarshalJSON(data []byte) error {
	type alias ToolkitSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolkitSummary, merging preserved Extra fields.
func (v ToolkitSummary) MarshalJSON() ([]byte, error) {
	type alias ToolkitSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolkitChangelogResponseVersionsItem holds structured response data returned by the Composio API (changelog, version).
type ToolkitChangelogResponseVersionsItem struct {
	// Changelog: Changelog for this version.
	Changelog string `json:"changelog"`
	// Version: Version identifier.
	Version string `json:"version"`
}

// ToolkitChangelogResponseItemsItem holds structured response data returned by the Composio API (display_name, name, slug, versions).
type ToolkitChangelogResponseItemsItem struct {
	// DisplayName: Toolkit display name.
	DisplayName string `json:"display_name"`
	// Name: Toolkit name.
	Name string `json:"name"`
	// Slug: Toolkit slug.
	Slug string `json:"slug"`
	// Versions: Array of version changelogs.
	Versions []ToolkitChangelogResponseVersionsItem `json:"versions"`
}

// ToolkitChangelogResponse holds structured response data returned by the Composio API (items).
type ToolkitChangelogResponse struct {
	// Items: List of toolkits with their changelogs.
	Items []ToolkitChangelogResponseItemsItem `json:"items"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolkitChangelogResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolkitChangelogResponse) UnmarshalJSON(data []byte) error {
	type alias ToolkitChangelogResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolkitChangelogResponse, merging preserved Extra fields.
func (v ToolkitChangelogResponse) MarshalJSON() ([]byte, error) {
	type alias ToolkitChangelogResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolkitMultiRequest carries JSON request parameters sent to the Composio API (category, cursor, limit, managed_by, and more).
type ToolkitMultiRequest struct {
	// Category: Category ID or name to filter toolkits by.
	Category string `json:"category,omitzero"`
	// Cursor: Cursor stores the "cursor" field value.
	Cursor string `json:"cursor,omitzero"`
	// Limit: Limit stores the "limit" field value.
	Limit *float64 `json:"limit,omitzero"`
	// ManagedBy: Entity responsible for managing the toolkits.
	ManagedBy string `json:"managed_by,omitzero"`
	// SortBy: Determines how toolkits should be sorted in the response.
	SortBy string `json:"sort_by,omitzero"`
	// Toolkits: Array of toolkit slug identifiers to retrieve.
	Toolkits []string `json:"toolkits,omitzero"`
}

// ToolkitProviderDetails holds structured response data returned by the Composio API (authorization_url, token_url).
type ToolkitProviderDetails struct {
	// AuthorizationURL: AuthorizationURL stores the "authorization_url" field value.
	AuthorizationURL string `json:"authorization_url,omitzero"`
	// TokenURL: TokenURL stores the "token_url" field value.
	TokenURL string `json:"token_url,omitzero"`
}

// ToolkitOptionalItem holds structured response data returned by the Composio API (default, description, displayName, is_secret, and more).
type ToolkitOptionalItem struct {
	// Default: Default stores the "default" field value.
	Default string `json:"default,omitzero"`
	// Description: Description stores the "description" field value.
	Description string `json:"description"`
	// DisplayName: DisplayName stores the "displayName" field value.
	DisplayName string `json:"displayName"`
	// IsSecret: Whether this field holds a secret/credential value.
	IsSecret bool `json:"is_secret,omitzero"`
	// LegacyTemplateName: LegacyTemplateName stores the "legacy_template_name" field value.
	LegacyTemplateName string `json:"legacy_template_name,omitzero"`
	// Name: Name stores the "name" field value.
	Name string `json:"name"`
	// Required: Required stores the "required" field value.
	Required bool `json:"required"`
	// Type: Type stores the "type" field value.
	Type string `json:"type"`
	// UserVisible: Whether this field is shown to the end user in the hosted connect flow.
	UserVisible bool `json:"user_visible"`
}

// ToolkitConfigCreation holds structured response data returned by the Composio API (optional, required).
type ToolkitConfigCreation struct {
	// Optional: Optional stores the "optional" field value.
	Optional []ToolkitOptionalItem `json:"optional"`
	// Required: Required stores the "required" field value.
	Required []ToolkitOptionalItem `json:"required"`
}

// ToolkitAuthConfigDetailsItemFields holds structured response data returned by the Composio API (auth_config_creation, connected_account_initiation).
type ToolkitAuthConfigDetailsItemFields struct {
	// AuthConfigCreation: Form fields needed when creating an authentication configuration.
	AuthConfigCreation *ToolkitConfigCreation `json:"auth_config_creation"`
	// ConnectedAccountInitiation: Form fields needed when connecting a user account with this authentication method.
	ConnectedAccountInitiation *ToolkitConfigCreation `json:"connected_account_initiation"`
}

// ToolkitAuthConfigDetailsItemProxy holds structured response data returned by the Composio API (base_url).
type ToolkitAuthConfigDetailsItemProxy struct {
	// BaseURL: URL to which authentication requests will be proxied.
	BaseURL string `json:"base_url"`
}

// ToolkitAuthConfigDetailsItem holds structured response data returned by the Composio API (all_scopes, auth_hint_url, deprecated_auth_provider_details, fields, and more).
type ToolkitAuthConfigDetailsItem struct {
	// AllScopes: Every scope in this auth scheme's scope catalog.
	AllScopes []string `json:"all_scopes"`
	// AuthHintURL: URL to a page where users can obtain or configure credentials for this authentication method.
	AuthHintURL string `json:"auth_hint_url,omitzero"`
	// DeprecatedAuthProviderDetails: Authentication URL fields for OAuth 2.0 and OAuth 1.0. We don't recommend using this field for authentication and might break post Aug 31 2025.
	DeprecatedAuthProviderDetails *ToolkitProviderDetails `json:"deprecated_auth_provider_details,omitzero"`
	// Fields: Field groups required for different authentication stages.
	Fields *ToolkitAuthConfigDetailsItemFields `json:"fields"`
	// IsConnectionRevokeSupported: Whether a connection made with this authentication method can be revoked at the provider.
	IsConnectionRevokeSupported bool `json:"is_connection_revoke_supported"`
	// Mode: The type of authentication mode (e.g., OAUTH2, BASIC, API_KEY).
	Mode string `json:"mode"`
	// Name: Display name for this authentication method.
	Name string `json:"name"`
	// Proxy: Configuration for proxying authentication requests to external services.
	Proxy *ToolkitAuthConfigDetailsItemProxy `json:"proxy,omitzero"`
	// RequiredScopes: OAuth scopes that are always requested for this authentication method regardless of the tool-specific scopes selected, such as token-refresh.
	RequiredScopes []string `json:"required_scopes"`
}

// ToolkitComposioManagedAuthItemScopes holds structured response data returned by the Composio API (available).
type ToolkitComposioManagedAuthItemScopes struct {
	// Available: Available OAuth scopes.
	Available []string `json:"available"`
}

// ToolkitComposioManagedAuthItem holds structured response data returned by the Composio API (is_default, managed_app_id, mode, scopes, and more).
type ToolkitComposioManagedAuthItem struct {
	// IsDefault: Whether this is the toolkit's default Composio-managed app.
	IsDefault bool `json:"is_default"`
	// ManagedAppID: Unique id of this Composio-managed app.
	ManagedAppID string `json:"managed_app_id"`
	// Mode: Authentication mode for the Composio-managed auth config.
	Mode string `json:"mode"`
	// Scopes: OAuth scopes available in the Composio-managed auth config for this auth mode.
	Scopes *ToolkitComposioManagedAuthItemScopes `json:"scopes"`
	// UserScopes: OAuth user scopes available in the Composio-managed auth config for this auth mode.
	UserScopes *ToolkitComposioManagedAuthItemScopes `json:"user_scopes,omitzero"`
}

// ToolkitDeprecated holds structured response data returned by the Composio API (getCurrentUserEndpoint, rawProxyInfoByAuthSchemes, toolkitId).
type ToolkitDeprecated struct {
	// GetCurrentUserEndpoint: GetCurrentUserEndpoint stores the "getCurrentUserEndpoint" field value.
	GetCurrentUserEndpoint string `json:"getCurrentUserEndpoint,omitzero"`
	// RawProxyInfoByAuthSchemes: RawProxyInfoByAuthSchemes stores the "rawProxyInfoByAuthSchemes" field value.
	RawProxyInfoByAuthSchemes []json.RawMessage `json:"rawProxyInfoByAuthSchemes"`
	// ToolkitID: ToolkitID stores the "toolkitId" field value.
	ToolkitID string `json:"toolkitId"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolkitDeprecated, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolkitDeprecated) UnmarshalJSON(data []byte) error {
	type alias ToolkitDeprecated
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolkitDeprecated, merging preserved Extra fields.
func (v ToolkitDeprecated) MarshalJSON() ([]byte, error) {
	type alias ToolkitDeprecated
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolkitMetaCategoriesItem holds structured response data returned by the Composio API (name, slug).
type ToolkitMetaCategoriesItem struct {
	// Name: Human-readable category name.
	Name string `json:"name"`
	// Slug: URL-friendly identifier for the category.
	Slug string `json:"slug"`
}

// ToolkitMeta holds structured response data returned by the Composio API (app_url, available_versions, categories, created_at, and more).
type ToolkitMeta struct {
	// AppURL: Link to the toolkit's main application or service website.
	AppURL string `json:"app_url,omitzero"`
	// AvailableVersions: Available versions of the toolkit.
	AvailableVersions []string `json:"available_versions"`
	// Categories: List of categories associated with this toolkit.
	Categories []ToolkitMetaCategoriesItem `json:"categories"`
	// CreatedAt: Creation date and time of the toolkit.
	CreatedAt string `json:"created_at"`
	// Description: Human-readable description explaining the toolkit's purpose and functionality.
	Description string `json:"description"`
	// Logo: Image URL for the toolkit's branding.
	Logo string `json:"logo"`
	// ToolsCount: Count of available tools in this toolkit.
	ToolsCount float64 `json:"tools_count"`
	// TriggersCount: Count of available triggers in this toolkit.
	TriggersCount float64 `json:"triggers_count"`
	// UpdatedAt: Last modification date and time of the toolkit.
	UpdatedAt string `json:"updated_at"`
	// Version: Version of the toolkit.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolkitMeta, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolkitMeta) UnmarshalJSON(data []byte) error {
	type alias ToolkitMeta
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolkitMeta, merging preserved Extra fields.
func (v ToolkitMeta) MarshalJSON() ([]byte, error) {
	type alias ToolkitMeta
	return marshalWithExtra(alias(v), v.Extra)
}

// Toolkit holds structured response data returned by the Composio API (access, auth_config_details, auth_guide_url, base_url, and more).
type Toolkit struct {
	// Access: Custom toolkits only.
	Access string `json:"access,omitzero"`
	// AuthConfigDetails: Complete authentication configuration details for each supported auth method.
	AuthConfigDetails []ToolkitAuthConfigDetailsItem `json:"auth_config_details,omitzero"`
	// AuthGuideURL: URL to a guide page with authentication setup instructions for this toolkit.
	AuthGuideURL string `json:"auth_guide_url,omitzero"`
	// BaseURL: If evaluation of base URL needs some connection info (like shopify), please create the connection and get the base URL from there.
	BaseURL string `json:"base_url,omitzero"`
	// ComposioManagedAuth: One entry per Composio-managed app, the default first, each with its supported OAuth scope ceiling.
	ComposioManagedAuth []ToolkitComposioManagedAuthItem `json:"composio_managed_auth"`
	// ComposioManagedAuthSchemes: List of authentication methods that Composio manages for this toolkit.
	ComposioManagedAuthSchemes []string `json:"composio_managed_auth_schemes,omitzero"`
	// Deprecated: Deprecated stores the "deprecated" field value.
	Deprecated *ToolkitDeprecated `json:"deprecated"`
	// DocsURL: The provider's own documentation URL for this toolkit, or null when it has none.
	DocsURL string `json:"docs_url"`
	// Enabled: Indicates if this toolkit is currently enabled and available for use.
	Enabled bool `json:"enabled"`
	// GetCurrentUserEndpoint: Endpoint to get the current user.
	GetCurrentUserEndpoint string `json:"get_current_user_endpoint,omitzero"`
	// GetCurrentUserEndpointMethod: HTTP method to use when calling the get current user endpoint (e.g., GET, POST).
	GetCurrentUserEndpointMethod string `json:"get_current_user_endpoint_method,omitzero"`
	// Instant: Present when the latest version of this toolkit supports Instant accounts.
	Instant *ToolkitSummaryInstant `json:"instant,omitzero"`
	// IsLocalToolkit: DEPRECATED: This field is no longer meaningful and will always return false.
	IsLocalToolkit bool `json:"is_local_toolkit"`
	// Meta: Comprehensive metadata for the toolkit including dates, descriptions, and statistics.
	Meta *ToolkitMeta `json:"meta"`
	// Name: Human-readable name of the toolkit.
	Name string `json:"name"`
	// Slug: URL-friendly unique identifier for the toolkit.
	Slug string `json:"slug"`
	// ToolkitType: How the toolkit is implemented: "api" for an API integration, "mcp" for an MCP server.
	ToolkitType string `json:"toolkit_type"`
	// Type: Toolkit provenance: "native" for Composio-managed toolkits, "custom" for a project-registered custom (MCP) toolkit.
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Toolkit, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *Toolkit) UnmarshalJSON(data []byte) error {
	type alias Toolkit
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes Toolkit, merging preserved Extra fields.
func (v Toolkit) MarshalJSON() ([]byte, error) {
	type alias Toolkit
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolkitScopesResponseScopesItem holds structured response data returned by the Composio API (deprecated, description, grantable_when, implied_by, and more).
type ToolkitScopesResponseScopesItem struct {
	// Deprecated: Whether the provider has deprecated this scope.
	Deprecated bool `json:"deprecated"`
	// Description: What the scope grants, in the provider's wording.
	Description string `json:"description"`
	// GrantableWhen: Grant contexts in which the provider grants this scope: dimension to its allowed values, using the dimensions listed by GET.
	GrantableWhen json.RawMessage `json:"grantable_when"`
	// ImpliedBy: Scopes that directly imply this one: granting any of them also grants this scope.
	ImpliedBy []string `json:"implied_by"`
	// Scope: Scope name exactly as the provider spells it.
	Scope string `json:"scope"`
}

// ToolkitScopesResponse holds structured response data returned by the Composio API (auth_scheme, scopes, toolkit_version).
type ToolkitScopesResponse struct {
	// AuthScheme: Auth scheme whose scope catalog is listed.
	AuthScheme string `json:"auth_scheme"`
	// Scopes: Every scope in the auth scheme's catalog, in catalog order; [] only when the catalog has no scopes.
	Scopes []ToolkitScopesResponseScopesItem `json:"scopes"`
	// ToolkitVersion: Concrete toolkit version the catalog was read from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolkitScopesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolkitScopesResponse) UnmarshalJSON(data []byte) error {
	type alias ToolkitScopesResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolkitScopesResponse, merging preserved Extra fields.
func (v ToolkitScopesResponse) MarshalJSON() ([]byte, error) {
	type alias ToolkitScopesResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ScopeCoverageRequest carries JSON request parameters sent to the Composio API (auth_scheme, scopes, toolkit_version).
type ScopeCoverageRequest struct {
	// AuthScheme: Auth scheme the connection will use.
	AuthScheme string `json:"auth_scheme,omitzero"`
	// Scopes: Scopes to evaluate, matched exactly by name: a scope the toolkit does not define unlocks nothing.
	Scopes []string `json:"scopes"`
	// ToolkitVersion: Toolkit version to compute from; defaults to the latest published version.
	ToolkitVersion string `json:"toolkit_version,omitzero"`
}

// ScopeCoverageResponseMissingItem holds structured response data returned by the Composio API (any_of).
type ScopeCoverageResponseMissingItem struct {
	// AnyOf: Scopes that each satisfy this requirement; adding any one of them removes it.
	AnyOf []string `json:"any_of"`
}

// ScopeCoverageResponseLimitationsItem holds structured response data returned by the Composio API (missing, when).
type ScopeCoverageResponseLimitationsItem struct {
	// Missing: Requirements the given scopes leave unmet under this condition; each needs one of its scopes.
	Missing []ScopeCoverageResponseMissingItem `json:"missing"`
	// When: Condition under which the tool still needs more scopes: input field name to qualifying values.
	When json.RawMessage `json:"when"`
}

// ScopeCoverageResponseToolsItem holds structured response data returned by the Composio API (limitations, slug).
type ScopeCoverageResponseToolsItem struct {
	// Limitations: Conditions under which the tool does not work with the given scopes, and what each needs.
	Limitations []ScopeCoverageResponseLimitationsItem `json:"limitations"`
	// Slug: Tool slug.
	Slug string `json:"slug"`
}

// ScopeCoverageResponse holds structured response data returned by the Composio API (auth_scheme, covered_tools, partially_covered_tools, toolkit_version).
type ScopeCoverageResponse struct {
	// AuthScheme: Auth scheme the coverage was computed under.
	AuthScheme string `json:"auth_scheme"`
	// CoveredTools: Tools that work with the given scopes for every input.
	CoveredTools []string `json:"covered_tools"`
	// PartiallyCoveredTools: Tools that work with the given scopes except for some inputs, listed in limitations.
	PartiallyCoveredTools []ScopeCoverageResponseToolsItem `json:"partially_covered_tools"`
	// ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ScopeCoverageResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ScopeCoverageResponse) UnmarshalJSON(data []byte) error {
	type alias ScopeCoverageResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ScopeCoverageResponse, merging preserved Extra fields.
func (v ScopeCoverageResponse) MarshalJSON() ([]byte, error) {
	type alias ScopeCoverageResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ScopeGrantContextResponseDimensionsItem holds structured response data returned by the Composio API (description, dimension, values).
type ScopeGrantContextResponseDimensionsItem struct {
	// Description: What this dimension means and when to pass it.
	Description string `json:"description"`
	// Dimension: Context in which you could grant scopes to your user.
	Dimension string `json:"dimension"`
	// Values: Values that this dimension can take.
	Values []string `json:"values"`
}

// ScopeGrantContextResponse holds structured response data returned by the Composio API (auth_scheme, default_grant_context, grant_context_dimensions, toolkit_version).
type ScopeGrantContextResponse struct {
	// AuthScheme: Auth scheme whose scope catalog the vocabulary was read from.
	AuthScheme string `json:"auth_scheme"`
	// DefaultGrantContext: The grant_context assumed when you pass none — pass a dimension and its selected value only to override or extend it.
	DefaultGrantContext json.RawMessage `json:"default_grant_context"`
	// GrantContextDimensions: Dimensions this toolkit accepts in grant_context under the auth scheme; [] when no scope depends on grant_context.
	GrantContextDimensions []ScopeGrantContextResponseDimensionsItem `json:"grant_context_dimensions"`
	// ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ScopeGrantContextResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ScopeGrantContextResponse) UnmarshalJSON(data []byte) error {
	type alias ScopeGrantContextResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ScopeGrantContextResponse, merging preserved Extra fields.
func (v ScopeGrantContextResponse) MarshalJSON() ([]byte, error) {
	type alias ScopeGrantContextResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// RecommendScopesRequest carries JSON request parameters sent to the Composio API (auth_scheme, available_scopes, exclude, grant_context, and more).
type RecommendScopesRequest struct {
	// AuthScheme: Auth scheme the connection will use.
	AuthScheme string `json:"auth_scheme,omitzero"`
	// AvailableScopes: Scopes your OAuth app can request.
	AvailableScopes []string `json:"available_scopes,omitzero"`
	// Exclude: Scopes the recommendation must not include; the solver picks documented alternatives and fails when none exist.
	Exclude []string `json:"exclude,omitzero"`
	// GrantContext: Context in which you want to grant scopes to your user.
	GrantContext json.RawMessage `json:"grant_context,omitzero"`
	// Include: Scopes the recommendation must include, irrespective of usage.
	Include []string `json:"include,omitzero"`
	// ToolkitVersion: Toolkit version to compute from; defaults to the latest published version.
	ToolkitVersion string `json:"toolkit_version,omitzero"`
	// Tools: Tool slugs to recommend scopes for; an empty list computes the recommendation across all of the toolkit’s tools.
	Tools []string `json:"tools"`
}

// RecommendScopesResponseScopesConditionalItem holds structured response data returned by the Composio API (for, scope, when).
type RecommendScopesResponseScopesConditionalItem struct {
	// For: Tool slugs that need this scope under the guard.
	For []string `json:"for"`
	// Scope: The scope needed only under the `when` guard.
	Scope string `json:"scope"`
	// When: Condition for when this scope is needed: input field name to qualifying values (any value matches within a field; all fields must match).
	When json.RawMessage `json:"when"`
}

// RecommendScopesResponseScopes holds structured response data returned by the Composio API (conditional, fewest, least_privilege).
type RecommendScopesResponseScopes struct {
	// Conditional: Scopes needed only for particular call-time inputs; the lists above already include them worst-case, so a caller that knows its inputs may subtract the rest.
	Conditional []RecommendScopesResponseScopesConditionalItem `json:"conditional"`
	// Fewest: Smallest scope set covering all requirements.
	Fewest []string `json:"fewest"`
	// LeastPrivilege: Narrowest documented option per requirement.
	LeastPrivilege []string `json:"least_privilege"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RecommendScopesResponseScopes, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RecommendScopesResponseScopes) UnmarshalJSON(data []byte) error {
	type alias RecommendScopesResponseScopes
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RecommendScopesResponseScopes, merging preserved Extra fields.
func (v RecommendScopesResponseScopes) MarshalJSON() ([]byte, error) {
	type alias RecommendScopesResponseScopes
	return marshalWithExtra(alias(v), v.Extra)
}

// RecommendScopesResponse holds structured response data returned by the Composio API (auth_scheme, grant_context, scopes, toolkit_version).
type RecommendScopesResponse struct {
	// AuthScheme: Auth scheme the recommendation was computed under.
	AuthScheme string `json:"auth_scheme"`
	// GrantContext: The effective grant_context the recommendation was computed with - the toolkit default overlaid with your overrides; {} when none applies.
	GrantContext json.RawMessage `json:"grant_context"`
	// Scopes: Scopes stores the "scopes" field value.
	Scopes *RecommendScopesResponseScopes `json:"scopes"`
	// ToolkitVersion: Concrete toolkit version the answer was computed from; pass it back as toolkit_version to pin.
	ToolkitVersion string `json:"toolkit_version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RecommendScopesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *RecommendScopesResponse) UnmarshalJSON(data []byte) error {
	type alias RecommendScopesResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes RecommendScopesResponse, merging preserved Extra fields.
func (v RecommendScopesResponse) MarshalJSON() ([]byte, error) {
	type alias RecommendScopesResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolSummaryInstant holds structured response data returned by the Composio API (price, supported).
type ToolSummaryInstant struct {
	// Price: Published pricing for the tool.
	Price *RouterSearchResponsePricesEntry `json:"price,omitzero"`
	// Supported: Supported stores the "supported" field value.
	Supported bool `json:"supported"`
}

// ToolSummary holds structured response data returned by the Composio API (available_versions, deprecated, description, human_description, and more).
type ToolSummary struct {
	// AvailableVersions: List of all available versions for this tool.
	AvailableVersions []string `json:"available_versions"`
	// Deprecated: Deprecated stores the "deprecated" field value.
	Deprecated *RouterToolDeprecated `json:"deprecated"`
	// Description: Detailed explanation of the tool's functionality and purpose.
	Description string `json:"description"`
	// HumanDescription: Human-friendly description of the tool, if available.
	HumanDescription string `json:"human_description,omitzero"`
	// InputParameters: Schema definition of required input parameters for the tool.
	InputParameters json.RawMessage `json:"input_parameters"`
	// Instant: Present only when the tool supports an Instant account and its selected toolkit version is the latest.
	Instant *ToolSummaryInstant `json:"instant,omitzero"`
	// IsDeprecated: Indicates if this tool is deprecated and may be removed in the future.
	IsDeprecated bool `json:"is_deprecated"`
	// Name: Human-readable display name of the tool.
	Name string `json:"name"`
	// NoAuth: Indicates if the tool can be used without authentication.
	NoAuth bool `json:"no_auth"`
	// OutputParameters: Schema definition of return values from the tool.
	OutputParameters json.RawMessage `json:"output_parameters"`
	// ScopeRequirements: Structured scope requirements for the tool.
	ScopeRequirements *RouterToolScopeRequirements `json:"scope_requirements"`
	// Scopes: List of scopes associated with the tool.
	Scopes []string `json:"scopes"`
	// Slug: Unique identifier for the tool.
	Slug string `json:"slug"`
	// Tags: List of tags associated with the tool for categorization and filtering.
	Tags []string `json:"tags"`
	// Toolkit: Toolkit stores the "toolkit" field value.
	Toolkit *RouterToolToolkit `json:"toolkit"`
	// Version: Current version of the tool.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolSummary, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolSummary) UnmarshalJSON(data []byte) error {
	type alias ToolSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolSummary, merging preserved Extra fields.
func (v ToolSummary) MarshalJSON() ([]byte, error) {
	type alias ToolSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolProxyRequest carries JSON request parameters sent to the Composio API (binary_body, body, connected_account_id, custom_connection_data, and more).
type ToolProxyRequest struct {
	// BinaryBody: Binary body to send.
	BinaryBody *RouterProxyRequestBinaryBody `json:"binary_body,omitzero"`
	// Body: The request body (for POST, PUT, and PATCH requests).
	Body json.RawMessage `json:"body,omitzero"`
	// ConnectedAccountID: The ID of the connected account to use for authentication (if not provided, will use the default account for the project).
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// CustomConnectionData: CustomConnectionData stores the "custom_connection_data" field value.
	CustomConnectionData *RouterProxyRequestCustomConnectionData `json:"custom_connection_data,omitzero"`
	// Endpoint: The API endpoint to call (absolute URL or path relative to base URL of the connected account).
	Endpoint string `json:"endpoint"`
	// Method: The HTTP method to use for the request.
	Method string `json:"method"`
	// Parameters: Additional HTTP headers or query parameters to include in the request.
	Parameters []RouterProxyRequestParametersItem `json:"parameters,omitzero"`
	// UserID: The user id (entity id) acting on connected_account_id.
	UserID string `json:"user_id,omitzero"`
}

// ToolProxyResponse holds structured response data returned by the Composio API (binary_data, data, headers, status).
type ToolProxyResponse struct {
	// BinaryData: Binary body response data.
	BinaryData *RouterProxyResponseBinaryData `json:"binary_data,omitzero"`
	// Data: The response data returned from the proxied API.
	Data json.RawMessage `json:"data,omitzero"`
	// Headers: The HTTP headers returned from the proxied API.
	Headers json.RawMessage `json:"headers,omitzero"`
	// Status: The HTTP status code returned from the proxied API.
	Status float64 `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolProxyResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolProxyResponse) UnmarshalJSON(data []byte) error {
	type alias ToolProxyResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolProxyResponse, merging preserved Extra fields.
func (v ToolProxyResponse) MarshalJSON() ([]byte, error) {
	type alias ToolProxyResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolExecuteRequestParametersItem carries JSON request parameters sent to the Composio API (in, name, value).
type ToolExecuteRequestParametersItem struct {
	// In: The location of the parameter.
	In string `json:"in"`
	// Name: The name of the parameter.
	Name string `json:"name"`
	// Value: The value of the parameter.
	Value json.RawMessage `json:"value"`
}

// ToolExecuteRequestCustomAuthParams carries JSON request parameters sent to the Composio API (base_url, body, parameters).
type ToolExecuteRequestCustomAuthParams struct {
	// BaseURL: The base URL (root address) what you should use while making http requests to the connected account.
	BaseURL string `json:"base_url,omitzero"`
	// Body: The body to be sent to the endpoint for authentication.
	Body json.RawMessage `json:"body,omitzero"`
	// Parameters: Parameters stores the "parameters" field value.
	Parameters []ToolExecuteRequestParametersItem `json:"parameters,omitzero"`
}

// ToolExecuteRequest carries JSON request parameters sent to the Composio API (allow_tracing, arguments, connected_account_id, custom_auth_params, and more).
type ToolExecuteRequest struct {
	// AllowTracing: Deprecated.
	AllowTracing *bool `json:"allow_tracing,omitzero"`
	// Arguments: Key-value pairs of arguments required by the tool (mutually exclusive with text).
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// ConnectedAccountID: Unique identifier for the connected account to use for authentication.
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// CustomAuthParams: Custom authentication parameters for tools that support parameterized authentication.
	CustomAuthParams *ToolExecuteRequestCustomAuthParams `json:"custom_auth_params,omitzero"`
	// CustomConnectionData: Custom connection data for tools that support custom connection data.
	CustomConnectionData *RouterProxyRequestCustomConnectionData `json:"custom_connection_data,omitzero"`
	// EntityID: Deprecated: please use user_id instead.
	EntityID string `json:"entity_id,omitzero"`
	// Text: Natural language description of the task to perform (mutually exclusive with arguments).
	Text string `json:"text,omitzero"`
	// UserID: User id for multi-user connected accounts (e.g. multiple users, organizations).
	UserID string `json:"user_id,omitzero"`
	// Version: Tool version to execute.
	Version string `json:"version,omitzero"`
}

// ToolExecuteResponse holds structured response data returned by the Composio API (data, error, log_id, session_info, and more).
type ToolExecuteResponse struct {
	// Data: Tool execution output data that varies based on the specific tool.
	Data json.RawMessage `json:"data"`
	// Error: Error message if the tool execution was not successful (null if successful).
	Error string `json:"error"`
	// LogID: Unique identifier for the execution log (useful for debugging and support).
	LogID string `json:"log_id,omitzero"`
	// SessionInfo: Optional session information for tools that return session context.
	SessionInfo json.RawMessage `json:"session_info,omitzero"`
	// Successful: Indicates if the tool execution was successful.
	Successful bool `json:"successful"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolExecuteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolExecuteResponse) UnmarshalJSON(data []byte) error {
	type alias ToolExecuteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolExecuteResponse, merging preserved Extra fields.
func (v ToolExecuteResponse) MarshalJSON() ([]byte, error) {
	type alias ToolExecuteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolInputRequest carries JSON request parameters sent to the Composio API (custom_description, system_prompt, text, version).
type ToolInputRequest struct {
	// CustomDescription: Custom description of the tool to help guide the LLM in generating more accurate inputs.
	CustomDescription string `json:"custom_description,omitzero"`
	// SystemPrompt: System prompt to control and guide the behavior of the LLM when generating inputs.
	SystemPrompt string `json:"system_prompt,omitzero"`
	// Text: Natural language description of what you want to accomplish with this tool.
	Text string `json:"text"`
	// Version: Tool version to use when generating inputs.
	Version string `json:"version,omitzero"`
}

// ToolInputResponse holds structured response data returned by the Composio API (arguments, error).
type ToolInputResponse struct {
	// Arguments: Key-value pairs of arguments required by the tool to accomplish the described task.
	Arguments json.RawMessage `json:"arguments,omitzero"`
	// Error: Error message if the arguments could not be generated (null if successful).
	Error string `json:"error,omitzero"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolInputResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolInputResponse) UnmarshalJSON(data []byte) error {
	type alias ToolInputResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolInputResponse, merging preserved Extra fields.
func (v ToolInputResponse) MarshalJSON() ([]byte, error) {
	type alias ToolInputResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// ToolScopesRequest carries JSON request parameters sent to the Composio API (tools, version).
type ToolScopesRequest struct {
	// Tools: Tool slugs to resolve scopes for.
	Tools []string `json:"tools"`
	// Version: Toolkit version to resolve scopes against for the requested toolkit.
	Version string `json:"version,omitzero"`
}

// ToolScopesResponsePerToolRequirementsItem holds structured response data returned by the Composio API (scope_requirements, tool).
type ToolScopesResponsePerToolRequirementsItem struct {
	// ScopeRequirements: ScopeRequirements stores the "scope_requirements" field value.
	ScopeRequirements *RouterToolScopeRequirements `json:"scope_requirements"`
	// Tool: Tool stores the "tool" field value.
	Tool string `json:"tool"`
}

// ToolScopesResponse holds structured response data returned by the Composio API (per_tool_requirements, scopes_required).
type ToolScopesResponse struct {
	// PerToolRequirements: Per-tool structured scope requirements.
	PerToolRequirements []ToolScopesResponsePerToolRequirementsItem `json:"per_tool_requirements"`
	// ScopesRequired: A combined list of all unique scopes required by the specified tools.
	ScopesRequired []string `json:"scopes_required"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ToolScopesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *ToolScopesResponse) UnmarshalJSON(data []byte) error {
	type alias ToolScopesResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes ToolScopesResponse, merging preserved Extra fields.
func (v ToolScopesResponse) MarshalJSON() ([]byte, error) {
	type alias ToolScopesResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// TriggerInstanceDeprecated holds structured response data returned by the Composio API (createdAt).
type TriggerInstanceDeprecated struct {
	// CreatedAt: Deprecated created_at for the trigger instance.
	CreatedAt string `json:"createdAt"`
}

// TriggerInstance holds structured response data returned by the Composio API (connectedAccountId, connected_account_id, connected_account_uuid, deprecated, and more).
type TriggerInstance struct {
	// ConnectedAccountID: DEPRECATED: This parameter will be removed in a future version.
	ConnectedAccountID string `json:"connectedAccountId"`
	// ConnectedAccountIDAlt: ID of the connected account this trigger is associated with.
	ConnectedAccountIDAlt string `json:"connected_account_id"`
	// ConnectedAccountUUID: UUID of the connected account this trigger is associated with.
	ConnectedAccountUUID string `json:"connected_account_uuid"`
	// Deprecated: Deprecated fields for the trigger instance.
	Deprecated *TriggerInstanceDeprecated `json:"deprecated,omitzero"`
	// DisabledAt: DEPRECATED: This parameter will be removed in a future version.
	DisabledAt string `json:"disabledAt"`
	// DisabledAtAlt: ISO 8601 timestamp when the trigger instance was disabled, if applicable.
	DisabledAtAlt string `json:"disabled_at"`
	// DisabledReason: Human-readable reason the trigger instance was disabled, if applicable.
	DisabledReason string `json:"disabled_reason"`
	// EgressURL: Delivery URL override for this trigger instance: its events are sent here instead of the project webhook URL, while signing, the payload version.
	EgressURL string `json:"egress_url"`
	// FallbackReason: Set when Composio downgraded to a poll-based mechanism instead of webhooks for this trigger.
	FallbackReason string `json:"fallback_reason"`
	// ID: Nano ID of the trigger instance.
	ID string `json:"id"`
	// PollingInterval: Minutes between scheduled polls for a poll instance.
	PollingInterval int64 `json:"polling_interval"`
	// State: DEPRECATED: This field exposes internal state and will be removed in a future version.
	State json.RawMessage `json:"state"`
	// TriggerConfig: DEPRECATED: This parameter will be removed in a future version.
	TriggerConfig json.RawMessage `json:"triggerConfig"`
	// TriggerName: DEPRECATED: This parameter will be removed in a future version.
	TriggerName string `json:"triggerName"`
	// TriggerConfigAlt: Configuration for the trigger.
	TriggerConfigAlt json.RawMessage `json:"trigger_config"`
	// TriggerData: Additional data associated with the trigger instance.
	TriggerData string `json:"trigger_data,omitzero"`
	// TriggerNameAlt: Name of the trigger.
	TriggerNameAlt string `json:"trigger_name"`
	// Type: How this trigger instance gets events: webhook (the provider notifies) or poll (a scheduled check).
	Type string `json:"type"`
	// UpdatedAt: DEPRECATED: This parameter will be removed in a future version.
	UpdatedAt string `json:"updatedAt"`
	// UpdatedAtAlt: ISO 8601 timestamp when the trigger instance was updated.
	UpdatedAtAlt string `json:"updated_at"`
	// UserID: ID of the user this trigger is associated with.
	UserID string `json:"user_id"`
	// UUID: Unique identifier of the trigger instance.
	UUID string `json:"uuid,omitzero"`
	// Version: Version of the trigger instance.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TriggerInstance, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *TriggerInstance) UnmarshalJSON(data []byte) error {
	type alias TriggerInstance
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TriggerInstance, merging preserved Extra fields.
func (v TriggerInstance) MarshalJSON() ([]byte, error) {
	type alias TriggerInstance
	return marshalWithExtra(alias(v), v.Extra)
}

// TriggerDeleteResponse holds structured response data returned by the Composio API (trigger_id).
type TriggerDeleteResponse struct {
	// TriggerID: The ID of the deleted trigger instance.
	TriggerID string `json:"trigger_id"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TriggerDeleteResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *TriggerDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias TriggerDeleteResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TriggerDeleteResponse, merging preserved Extra fields.
func (v TriggerDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias TriggerDeleteResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// TriggerUpdateRequest carries JSON request parameters sent to the Composio API (egress_url, status, user_id).
type TriggerUpdateRequest struct {
	// EgressURL: Overrides the delivery URL for this trigger instance only: its events are sent to this HTTPS URL instead of the project webhook URL.
	EgressURL string `json:"egress_url,omitzero"`
	// Status: Enable or disable the trigger instance.
	Status string `json:"status,omitzero"`
	// UserID: The user id acting on the connected account behind this trigger.
	UserID string `json:"user_id,omitzero"`
}

// TriggerUpdateResponse holds structured response data returned by the Composio API (status).
type TriggerUpdateResponse struct {
	// Status: Status of the operation.
	Status string `json:"status"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TriggerUpdateResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *TriggerUpdateResponse) UnmarshalJSON(data []byte) error {
	type alias TriggerUpdateResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TriggerUpdateResponse, merging preserved Extra fields.
func (v TriggerUpdateResponse) MarshalJSON() ([]byte, error) {
	type alias TriggerUpdateResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// TriggerUpsertRequest carries JSON request parameters sent to the Composio API (connectedAuthId, connected_account_id, egress_url, polling_interval, and more).
type TriggerUpsertRequest struct {
	// ConnectedAuthID: DEPRECATED: This parameter will be removed in a future version.
	ConnectedAuthID string `json:"connectedAuthId,omitzero"`
	// ConnectedAccountID: Connected account nanoid.
	ConnectedAccountID string `json:"connected_account_id,omitzero"`
	// EgressURL: Overrides the delivery URL for this trigger instance only: its events are sent to this HTTPS URL instead of the project webhook URL.
	EgressURL string `json:"egress_url,omitzero"`
	// PollingInterval: Minutes between polls, for an instance that polls for its events.
	PollingInterval *int64 `json:"polling_interval,omitzero"`
	// ToolkitVersions: Toolkit version specification.
	ToolkitVersions json.RawMessage `json:"toolkit_versions,omitzero"`
	// TriggerConfig: DEPRECATED: This parameter will be removed in a future version.
	TriggerConfig json.RawMessage `json:"triggerConfig,omitzero"`
	// TriggerConfigAlt: Trigger configuration.
	TriggerConfigAlt json.RawMessage `json:"trigger_config,omitzero"`
	// Type: Whether this instance receives events by webhook or by polling, for a trigger that supports both.
	Type string `json:"type,omitzero"`
	// UserID: The user id (entity id) that owns the connection.
	UserID string `json:"user_id,omitzero"`
	// Version: DEPRECATED: This parameter will be removed in a future version.
	Version string `json:"version,omitzero"`
}

// TriggerUpsertResponse holds structured response data returned by the Composio API (fallback_reason, polling_interval, trigger_id, type).
type TriggerUpsertResponse struct {
	// FallbackReason: Set when Composio downgraded to a poll-based mechanism instead of webhooks for this trigger.
	FallbackReason string `json:"fallback_reason"`
	// PollingInterval: Minutes between scheduled polls for a poll instance.
	PollingInterval int64 `json:"polling_interval"`
	// TriggerID: ID of the updated trigger.
	TriggerID string `json:"trigger_id"`
	// Type: How this trigger instance gets events: webhook (the provider notifies) or poll (a scheduled check).
	Type string `json:"type"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TriggerUpsertResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *TriggerUpsertResponse) UnmarshalJSON(data []byte) error {
	type alias TriggerUpsertResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TriggerUpsertResponse, merging preserved Extra fields.
func (v TriggerUpsertResponse) MarshalJSON() ([]byte, error) {
	type alias TriggerUpsertResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// TriggerTypeSummary holds structured response data returned by the Composio API (config, description, instructions, name, and more).
type TriggerTypeSummary struct {
	// Config: Configuration schema required to set up this trigger.
	Config json.RawMessage `json:"config"`
	// Description: Detailed description of what the trigger does.
	Description string `json:"description"`
	// Instructions: Step-by-step instructions on how to set up and use this trigger.
	Instructions string `json:"instructions"`
	// Name: Human-readable name of the trigger.
	Name string `json:"name"`
	// Payload: Schema of the data payload this trigger will deliver when it fires.
	Payload json.RawMessage `json:"payload"`
	// RequiresWebhookEndpointSetup: True when the developer must register a Composio-issued webhook URL with the upstream provider (e.g. Slack Event Subscriptions, Notion.
	RequiresWebhookEndpointSetup bool `json:"requires_webhook_endpoint_setup,omitzero"`
	// Slug: Unique identifier for the trigger type.
	Slug string `json:"slug"`
	// Toolkit: Information about the toolkit that provides this trigger.
	Toolkit *RouterToolToolkit `json:"toolkit"`
	// Type: Deprecated: use types.
	Type string `json:"type"`
	// Types: The trigger mechanisms this trigger supports, in order of preference: webhook (event-based) before poll (scheduled check).
	Types []string `json:"types"`
	// Version: Version of the trigger type.
	Version string `json:"version"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TriggerTypeSummary, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *TriggerTypeSummary) UnmarshalJSON(data []byte) error {
	type alias TriggerTypeSummary
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes TriggerTypeSummary, merging preserved Extra fields.
func (v TriggerTypeSummary) MarshalJSON() ([]byte, error) {
	type alias TriggerTypeSummary
	return marshalWithExtra(alias(v), v.Extra)
}

// WebhookEndpointListResponseItemsItem holds structured response data returned by the Composio API (client_id, id, toolkit_slug).
type WebhookEndpointListResponseItemsItem struct {
	// ClientID: OAuth app client ID.
	ClientID string `json:"client_id"`
	// ID: Webhook endpoint nano ID.
	ID string `json:"id"`
	// ToolkitSlug: Toolkit this endpoint is for.
	ToolkitSlug string `json:"toolkit_slug"`
}

// WebhookEndpointListResponse holds structured response data returned by the Composio API (items).
type WebhookEndpointListResponse struct {
	// Items: Items stores the "items" field value.
	Items []WebhookEndpointListResponseItemsItem `json:"items"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes WebhookEndpointListResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *WebhookEndpointListResponse) UnmarshalJSON(data []byte) error {
	type alias WebhookEndpointListResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes WebhookEndpointListResponse, merging preserved Extra fields.
func (v WebhookEndpointListResponse) MarshalJSON() ([]byte, error) {
	type alias WebhookEndpointListResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// WebhookEndpointCreateRequest carries JSON request parameters sent to the Composio API (client_id, toolkit_slug).
type WebhookEndpointCreateRequest struct {
	// ClientID: OAuth app client ID — identifies which app this endpoint is for.
	ClientID string `json:"client_id"`
	// ToolkitSlug: Toolkit identifier (e.g., slack, discord).
	ToolkitSlug string `json:"toolkit_slug"`
}

// WebhookEndpoint holds structured response data returned by the Composio API (client_id, created_at, data, id, and more).
type WebhookEndpoint struct {
	// ClientID: OAuth app client ID.
	ClientID string `json:"client_id"`
	// CreatedAt: ISO 8601 timestamp.
	CreatedAt string `json:"created_at"`
	// Data: Configured fields with secret values masked.
	Data json.RawMessage `json:"data"`
	// ID: Webhook endpoint nano ID.
	ID string `json:"id"`
	// ToolkitSlug: Toolkit this endpoint is for.
	ToolkitSlug string `json:"toolkit_slug"`
	// WebhookURL: The webhook URL to register with the provider.
	WebhookURL string `json:"webhook_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes WebhookEndpoint, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *WebhookEndpoint) UnmarshalJSON(data []byte) error {
	type alias WebhookEndpoint
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes WebhookEndpoint, merging preserved Extra fields.
func (v WebhookEndpoint) MarshalJSON() ([]byte, error) {
	type alias WebhookEndpoint
	return marshalWithExtra(alias(v), v.Extra)
}

// WebhookEndpointUpdateRequest carries JSON request parameters sent to the Composio API (data).
type WebhookEndpointUpdateRequest struct {
	// Data: Key-value pairs matching the toolkit's setup_fields.
	Data json.RawMessage `json:"data"`
}

// WebhookEndpointRotateRequest carries JSON request parameters for [WebhookEndpointsService.Rotate].
type WebhookEndpointRotateRequest struct {
	// Data: Key-value pairs matching the toolkit's setup_fields.
	Data json.RawMessage `json:"data"`
}

// WebhookSubscription holds structured response data returned by the Composio API (created_at, enabled_events, id, secret, and more).
type WebhookSubscription struct {
	// CreatedAt: ISO 8601 timestamp.
	CreatedAt string `json:"created_at"`
	// EnabledEvents: Subscribed event types.
	EnabledEvents []string `json:"enabled_events"`
	// ID: Unique subscription ID.
	ID string `json:"id"`
	// Secret: Signing secret for HMAC verification.
	Secret Secret `json:"secret"`
	// UpdatedAt: ISO 8601 timestamp.
	UpdatedAt string `json:"updated_at"`
	// Version: Webhook payload version.
	Version string `json:"version"`
	// WebhookURL: Webhook destination URL.
	WebhookURL string `json:"webhook_url"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes WebhookSubscription, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *WebhookSubscription) UnmarshalJSON(data []byte) error {
	type alias WebhookSubscription
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes WebhookSubscription, merging preserved Extra fields.
func (v WebhookSubscription) MarshalJSON() ([]byte, error) {
	type alias WebhookSubscription
	return marshalWithExtra(alias(v), v.Extra)
}

// WebhookSubCreateRequest carries JSON request parameters sent to the Composio API (enabled_events, version, webhook_url).
type WebhookSubCreateRequest struct {
	// EnabledEvents: Array of event types to subscribe to.
	EnabledEvents []string `json:"enabled_events"`
	// Version: Webhook payload version.
	Version string `json:"version,omitzero"`
	// WebhookURL: HTTPS URL to receive webhook events.
	WebhookURL string `json:"webhook_url"`
}

// WebhookSubUpdateRequest carries JSON request parameters for [WebhookSubscriptionsService.Update].
type WebhookSubUpdateRequest struct {
	// EnabledEvents: Array of event types to subscribe to.
	EnabledEvents []string `json:"enabled_events"`
	// Version: Webhook payload version.
	Version string `json:"version,omitzero"`
	// WebhookURL: HTTPS URL to receive webhook events.
	WebhookURL string `json:"webhook_url"`
}

// WebhookEventTypesResponseItemsItem holds structured response data returned by the Composio API (description, event_type, supported_versions).
type WebhookEventTypesResponseItemsItem struct {
	// Description: Human-readable description of the event.
	Description string `json:"description"`
	// EventType: Event type identifier.
	EventType string `json:"event_type"`
	// SupportedVersions: Webhook versions that support this event.
	SupportedVersions []string `json:"supported_versions"`
}

// WebhookEventTypesResponse holds structured response data returned by the Composio API (items).
type WebhookEventTypesResponse struct {
	// Items: Items stores the "items" field value.
	Items []WebhookEventTypesResponseItemsItem `json:"items"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes WebhookEventTypesResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *WebhookEventTypesResponse) UnmarshalJSON(data []byte) error {
	type alias WebhookEventTypesResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes WebhookEventTypesResponse, merging preserved Extra fields.
func (v WebhookEventTypesResponse) MarshalJSON() ([]byte, error) {
	type alias WebhookEventTypesResponse
	return marshalWithExtra(alias(v), v.Extra)
}

// WebhookRotateSecretResponse holds structured response data returned by the Composio API (id, secret).
type WebhookRotateSecretResponse struct {
	// ID: Subscription ID.
	ID string `json:"id"`
	// Secret: New signing secret.
	Secret Secret `json:"secret"`
	// Extra preserves unknown top-level JSON fields returned by the API.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes WebhookRotateSecretResponse, preserving unknown fields in Extra and treating JSON null as a no-op.
func (v *WebhookRotateSecretResponse) UnmarshalJSON(data []byte) error {
	type alias WebhookRotateSecretResponse
	return unmarshalWithExtra(data, (*alias)(v), &v.Extra)
}

// MarshalJSON encodes WebhookRotateSecretResponse, merging preserved Extra fields.
func (v WebhookRotateSecretResponse) MarshalJSON() ([]byte, error) {
	type alias WebhookRotateSecretResponse
	return marshalWithExtra(alias(v), v.Extra)
}
