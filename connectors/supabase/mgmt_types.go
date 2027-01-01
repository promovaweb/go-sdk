package supabase

import "encoding/json"

// AcceptInviteExternalUserJITAccessBody represents the AcceptInviteExternalUserJitAccessBody payload in the Supabase Management API.
type AcceptInviteExternalUserJITAccessBody struct {
	// Email corresponds to the "email" API field.
	Email string `json:"email"`
	// Token corresponds to the "token" API field.
	Token Secret `json:"token"`
}

// ActionRun represents the ListActionRunResponse_Output payload in the Supabase Management API.
type ActionRun struct {
	// BranchID corresponds to the "branch_id" API field.
	BranchID string `json:"branch_id"`
	// CheckRunID corresponds to the "check_run_id" API field.
	CheckRunID float64 `json:"check_run_id,omitempty"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// GitConfig corresponds to the "git_config" API field.
	GitConfig json.RawMessage `json:"git_config,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// RunSteps corresponds to the "run_steps" API field.
	RunSteps []ActionRunRunStepsItem `json:"run_steps"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Workdir corresponds to the "workdir" API field.
	Workdir string `json:"workdir,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ActionRun while preserving unknown fields in Extra.
func (x *ActionRun) UnmarshalJSON(data []byte) error {
	type alias ActionRun
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ActionRun(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ActionRun merged with any unknown fields preserved in Extra.
func (x ActionRun) MarshalJSON() ([]byte, error) {
	type alias ActionRun
	return marshalWithExtra(alias(x), x.Extra)
}

// ActionRunAPIError represents the ActionRunApiError payload in the Supabase Management API.
type ActionRunAPIError struct {
	// Method corresponds to the "method" API field.
	Method string `json:"method"`
	// Path corresponds to the "path" API field.
	Path string `json:"path"`
	// StatusCode is hTTP status code of the response, or 0 if the request timed out.
	StatusCode int64 `json:"status_code"`
	// Step corresponds to the "step" API field.
	Step string `json:"step"`
}

// ActionRunResponse represents the ActionRunResponse_Output payload in the Supabase Management API.
type ActionRunResponse struct {
	// BranchID corresponds to the "branch_id" API field.
	BranchID string `json:"branch_id"`
	// CheckRunID corresponds to the "check_run_id" API field.
	CheckRunID float64 `json:"check_run_id,omitempty"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// GitConfig corresponds to the "git_config" API field.
	GitConfig json.RawMessage `json:"git_config,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// RunSteps corresponds to the "run_steps" API field.
	RunSteps []ActionRunResponseRunStepsItem `json:"run_steps"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Workdir corresponds to the "workdir" API field.
	Workdir string `json:"workdir,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ActionRunResponse while preserving unknown fields in Extra.
func (x *ActionRunResponse) UnmarshalJSON(data []byte) error {
	type alias ActionRunResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ActionRunResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ActionRunResponse merged with any unknown fields preserved in Extra.
func (x ActionRunResponse) MarshalJSON() ([]byte, error) {
	type alias ActionRunResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ActionRunResponseRunStepsItem represents the ActionRunResponse.run_stepsItem payload in the Supabase Management API.
type ActionRunResponseRunStepsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
}

// ActionRunRunStepsItem represents the ActionRun.run_stepsItem payload in the Supabase Management API.
type ActionRunRunStepsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
}

// ActivateVanitySubdomainResponse represents the ActivateVanitySubdomainResponse_Output payload in the Supabase Management API.
type ActivateVanitySubdomainResponse struct {
	// CustomDomain corresponds to the "custom_domain" API field.
	CustomDomain string `json:"custom_domain"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ActivateVanitySubdomainResponse while preserving unknown fields in Extra.
func (x *ActivateVanitySubdomainResponse) UnmarshalJSON(data []byte) error {
	type alias ActivateVanitySubdomainResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ActivateVanitySubdomainResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ActivateVanitySubdomainResponse merged with any unknown fields preserved in Extra.
func (x ActivateVanitySubdomainResponse) MarshalJSON() ([]byte, error) {
	type alias ActivateVanitySubdomainResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// AnalyticsResponse represents the AnalyticsResponse_Output payload in the Supabase Management API.
type AnalyticsResponse struct {
	// Error corresponds to the "error" API field.
	Error *AnalyticsError `json:"error,omitempty"`
	// Result corresponds to the "result" API field.
	Result []json.RawMessage `json:"result,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AnalyticsResponse while preserving unknown fields in Extra.
func (x *AnalyticsResponse) UnmarshalJSON(data []byte) error {
	type alias AnalyticsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = AnalyticsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes AnalyticsResponse merged with any unknown fields preserved in Extra.
func (x AnalyticsResponse) MarshalJSON() ([]byte, error) {
	type alias AnalyticsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// APIKeyResponse represents the ApiKeyResponse_Output payload in the Supabase Management API.
type APIKeyResponse struct {
	// APIKey corresponds to the "api_key" API field.
	APIKey Secret `json:"api_key,omitzero"`
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Hash corresponds to the "hash" API field.
	Hash string `json:"hash,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id,omitempty"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Prefix corresponds to the "prefix" API field.
	Prefix string `json:"prefix,omitempty"`
	// SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
	SecretJWTTemplate map[string]json.RawMessage `json:"secret_jwt_template,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes APIKeyResponse while preserving unknown fields in Extra.
func (x *APIKeyResponse) UnmarshalJSON(data []byte) error {
	type alias APIKeyResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = APIKeyResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes APIKeyResponse merged with any unknown fields preserved in Extra.
func (x APIKeyResponse) MarshalJSON() ([]byte, error) {
	type alias APIKeyResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ApplyProjectAddonBody represents the ApplyProjectAddonBody payload in the Supabase Management API.
type ApplyProjectAddonBody struct {
	// AddonType corresponds to the "addon_type" API field.
	AddonType string `json:"addon_type"`
	// AddonVariant corresponds to the "addon_variant" API field.
	AddonVariant json.RawMessage `json:"addon_variant"`
}

// AuthConfigResponse represents the AuthConfigResponse_Output payload in the Supabase Management API.
type AuthConfigResponse struct {
	// APIMaxRequestDuration corresponds to the "api_max_request_duration" API field.
	APIMaxRequestDuration int64 `json:"api_max_request_duration,omitempty"`
	// CustomOAUTHEnabled corresponds to the "custom_oauth_enabled" API field.
	CustomOAUTHEnabled bool `json:"custom_oauth_enabled"`
	// CustomOAUTHMaxProviders corresponds to the "custom_oauth_max_providers" API field.
	CustomOAUTHMaxProviders int64 `json:"custom_oauth_max_providers"`
	// DBMaxPoolSize corresponds to the "db_max_pool_size" API field.
	DBMaxPoolSize int64 `json:"db_max_pool_size,omitempty"`
	// DBMaxPoolSizeUnit corresponds to the "db_max_pool_size_unit" API field.
	DBMaxPoolSizeUnit string `json:"db_max_pool_size_unit,omitempty"`
	// DisableSignup corresponds to the "disable_signup" API field.
	DisableSignup bool `json:"disable_signup,omitempty"`
	// ExternalAnonymousUsersEnabled corresponds to the "external_anonymous_users_enabled" API field.
	ExternalAnonymousUsersEnabled bool `json:"external_anonymous_users_enabled,omitempty"`
	// ExternalAppleAdditionalClientIDS corresponds to the "external_apple_additional_client_ids" API field.
	ExternalAppleAdditionalClientIDS string `json:"external_apple_additional_client_ids,omitempty"`
	// ExternalAppleClientID corresponds to the "external_apple_client_id" API field.
	ExternalAppleClientID string `json:"external_apple_client_id,omitempty"`
	// ExternalAppleEmailOptional corresponds to the "external_apple_email_optional" API field.
	ExternalAppleEmailOptional bool `json:"external_apple_email_optional,omitempty"`
	// ExternalAppleEnabled corresponds to the "external_apple_enabled" API field.
	ExternalAppleEnabled bool `json:"external_apple_enabled,omitempty"`
	// ExternalAppleSecret corresponds to the "external_apple_secret" API field.
	ExternalAppleSecret Secret `json:"external_apple_secret,omitzero"`
	// ExternalAzureClientID corresponds to the "external_azure_client_id" API field.
	ExternalAzureClientID string `json:"external_azure_client_id,omitempty"`
	// ExternalAzureEmailOptional corresponds to the "external_azure_email_optional" API field.
	ExternalAzureEmailOptional bool `json:"external_azure_email_optional,omitempty"`
	// ExternalAzureEnabled corresponds to the "external_azure_enabled" API field.
	ExternalAzureEnabled bool `json:"external_azure_enabled,omitempty"`
	// ExternalAzureSecret corresponds to the "external_azure_secret" API field.
	ExternalAzureSecret Secret `json:"external_azure_secret,omitzero"`
	// ExternalAzureURL corresponds to the "external_azure_url" API field.
	ExternalAzureURL string `json:"external_azure_url,omitempty"`
	// ExternalBitbucketClientID corresponds to the "external_bitbucket_client_id" API field.
	ExternalBitbucketClientID string `json:"external_bitbucket_client_id,omitempty"`
	// ExternalBitbucketEmailOptional corresponds to the "external_bitbucket_email_optional" API field.
	ExternalBitbucketEmailOptional bool `json:"external_bitbucket_email_optional,omitempty"`
	// ExternalBitbucketEnabled corresponds to the "external_bitbucket_enabled" API field.
	ExternalBitbucketEnabled bool `json:"external_bitbucket_enabled,omitempty"`
	// ExternalBitbucketSecret corresponds to the "external_bitbucket_secret" API field.
	ExternalBitbucketSecret Secret `json:"external_bitbucket_secret,omitzero"`
	// ExternalDiscordClientID corresponds to the "external_discord_client_id" API field.
	ExternalDiscordClientID string `json:"external_discord_client_id,omitempty"`
	// ExternalDiscordEmailOptional corresponds to the "external_discord_email_optional" API field.
	ExternalDiscordEmailOptional bool `json:"external_discord_email_optional,omitempty"`
	// ExternalDiscordEnabled corresponds to the "external_discord_enabled" API field.
	ExternalDiscordEnabled bool `json:"external_discord_enabled,omitempty"`
	// ExternalDiscordSecret corresponds to the "external_discord_secret" API field.
	ExternalDiscordSecret Secret `json:"external_discord_secret,omitzero"`
	// ExternalEmailEnabled corresponds to the "external_email_enabled" API field.
	ExternalEmailEnabled bool `json:"external_email_enabled,omitempty"`
	// ExternalEmailMagicLinkDisabled corresponds to the "external_email_magic_link_disabled" API field.
	ExternalEmailMagicLinkDisabled bool `json:"external_email_magic_link_disabled,omitempty"`
	// ExternalFacebookClientID corresponds to the "external_facebook_client_id" API field.
	ExternalFacebookClientID string `json:"external_facebook_client_id,omitempty"`
	// ExternalFacebookEmailOptional corresponds to the "external_facebook_email_optional" API field.
	ExternalFacebookEmailOptional bool `json:"external_facebook_email_optional,omitempty"`
	// ExternalFacebookEnabled corresponds to the "external_facebook_enabled" API field.
	ExternalFacebookEnabled bool `json:"external_facebook_enabled,omitempty"`
	// ExternalFacebookSecret corresponds to the "external_facebook_secret" API field.
	ExternalFacebookSecret Secret `json:"external_facebook_secret,omitzero"`
	// ExternalFigmaClientID corresponds to the "external_figma_client_id" API field.
	ExternalFigmaClientID string `json:"external_figma_client_id,omitempty"`
	// ExternalFigmaEmailOptional corresponds to the "external_figma_email_optional" API field.
	ExternalFigmaEmailOptional bool `json:"external_figma_email_optional,omitempty"`
	// ExternalFigmaEnabled corresponds to the "external_figma_enabled" API field.
	ExternalFigmaEnabled bool `json:"external_figma_enabled,omitempty"`
	// ExternalFigmaSecret corresponds to the "external_figma_secret" API field.
	ExternalFigmaSecret Secret `json:"external_figma_secret,omitzero"`
	// ExternalGithubClientID corresponds to the "external_github_client_id" API field.
	ExternalGithubClientID string `json:"external_github_client_id,omitempty"`
	// ExternalGithubEmailOptional corresponds to the "external_github_email_optional" API field.
	ExternalGithubEmailOptional bool `json:"external_github_email_optional,omitempty"`
	// ExternalGithubEnabled corresponds to the "external_github_enabled" API field.
	ExternalGithubEnabled bool `json:"external_github_enabled,omitempty"`
	// ExternalGithubSecret corresponds to the "external_github_secret" API field.
	ExternalGithubSecret Secret `json:"external_github_secret,omitzero"`
	// ExternalGitlabClientID corresponds to the "external_gitlab_client_id" API field.
	ExternalGitlabClientID string `json:"external_gitlab_client_id,omitempty"`
	// ExternalGitlabEmailOptional corresponds to the "external_gitlab_email_optional" API field.
	ExternalGitlabEmailOptional bool `json:"external_gitlab_email_optional,omitempty"`
	// ExternalGitlabEnabled corresponds to the "external_gitlab_enabled" API field.
	ExternalGitlabEnabled bool `json:"external_gitlab_enabled,omitempty"`
	// ExternalGitlabSecret corresponds to the "external_gitlab_secret" API field.
	ExternalGitlabSecret Secret `json:"external_gitlab_secret,omitzero"`
	// ExternalGitlabURL corresponds to the "external_gitlab_url" API field.
	ExternalGitlabURL string `json:"external_gitlab_url,omitempty"`
	// ExternalGoogleAdditionalClientIDS corresponds to the "external_google_additional_client_ids" API field.
	ExternalGoogleAdditionalClientIDS string `json:"external_google_additional_client_ids,omitempty"`
	// ExternalGoogleClientID corresponds to the "external_google_client_id" API field.
	ExternalGoogleClientID string `json:"external_google_client_id,omitempty"`
	// ExternalGoogleEmailOptional corresponds to the "external_google_email_optional" API field.
	ExternalGoogleEmailOptional bool `json:"external_google_email_optional,omitempty"`
	// ExternalGoogleEnabled corresponds to the "external_google_enabled" API field.
	ExternalGoogleEnabled bool `json:"external_google_enabled,omitempty"`
	// ExternalGoogleSecret corresponds to the "external_google_secret" API field.
	ExternalGoogleSecret Secret `json:"external_google_secret,omitzero"`
	// ExternalGoogleSkipNonceCheck corresponds to the "external_google_skip_nonce_check" API field.
	ExternalGoogleSkipNonceCheck bool `json:"external_google_skip_nonce_check,omitempty"`
	// ExternalKakaoClientID corresponds to the "external_kakao_client_id" API field.
	ExternalKakaoClientID string `json:"external_kakao_client_id,omitempty"`
	// ExternalKakaoEmailOptional corresponds to the "external_kakao_email_optional" API field.
	ExternalKakaoEmailOptional bool `json:"external_kakao_email_optional,omitempty"`
	// ExternalKakaoEnabled corresponds to the "external_kakao_enabled" API field.
	ExternalKakaoEnabled bool `json:"external_kakao_enabled,omitempty"`
	// ExternalKakaoSecret corresponds to the "external_kakao_secret" API field.
	ExternalKakaoSecret Secret `json:"external_kakao_secret,omitzero"`
	// ExternalKeycloakClientID corresponds to the "external_keycloak_client_id" API field.
	ExternalKeycloakClientID string `json:"external_keycloak_client_id,omitempty"`
	// ExternalKeycloakEmailOptional corresponds to the "external_keycloak_email_optional" API field.
	ExternalKeycloakEmailOptional bool `json:"external_keycloak_email_optional,omitempty"`
	// ExternalKeycloakEnabled corresponds to the "external_keycloak_enabled" API field.
	ExternalKeycloakEnabled bool `json:"external_keycloak_enabled,omitempty"`
	// ExternalKeycloakSecret corresponds to the "external_keycloak_secret" API field.
	ExternalKeycloakSecret Secret `json:"external_keycloak_secret,omitzero"`
	// ExternalKeycloakURL corresponds to the "external_keycloak_url" API field.
	ExternalKeycloakURL string `json:"external_keycloak_url,omitempty"`
	// ExternalLinkedinOIDCClientID corresponds to the "external_linkedin_oidc_client_id" API field.
	ExternalLinkedinOIDCClientID string `json:"external_linkedin_oidc_client_id,omitempty"`
	// ExternalLinkedinOIDCEmailOptional corresponds to the "external_linkedin_oidc_email_optional" API field.
	ExternalLinkedinOIDCEmailOptional bool `json:"external_linkedin_oidc_email_optional,omitempty"`
	// ExternalLinkedinOIDCEnabled corresponds to the "external_linkedin_oidc_enabled" API field.
	ExternalLinkedinOIDCEnabled bool `json:"external_linkedin_oidc_enabled,omitempty"`
	// ExternalLinkedinOIDCSecret corresponds to the "external_linkedin_oidc_secret" API field.
	ExternalLinkedinOIDCSecret Secret `json:"external_linkedin_oidc_secret,omitzero"`
	// ExternalNotionClientID corresponds to the "external_notion_client_id" API field.
	ExternalNotionClientID string `json:"external_notion_client_id,omitempty"`
	// ExternalNotionEmailOptional corresponds to the "external_notion_email_optional" API field.
	ExternalNotionEmailOptional bool `json:"external_notion_email_optional,omitempty"`
	// ExternalNotionEnabled corresponds to the "external_notion_enabled" API field.
	ExternalNotionEnabled bool `json:"external_notion_enabled,omitempty"`
	// ExternalNotionSecret corresponds to the "external_notion_secret" API field.
	ExternalNotionSecret Secret `json:"external_notion_secret,omitzero"`
	// ExternalPhoneEnabled corresponds to the "external_phone_enabled" API field.
	ExternalPhoneEnabled bool `json:"external_phone_enabled,omitempty"`
	// ExternalSlackClientID corresponds to the "external_slack_client_id" API field.
	ExternalSlackClientID string `json:"external_slack_client_id,omitempty"`
	// ExternalSlackEmailOptional corresponds to the "external_slack_email_optional" API field.
	ExternalSlackEmailOptional bool `json:"external_slack_email_optional,omitempty"`
	// ExternalSlackEnabled corresponds to the "external_slack_enabled" API field.
	ExternalSlackEnabled bool `json:"external_slack_enabled,omitempty"`
	// ExternalSlackOIDCClientID corresponds to the "external_slack_oidc_client_id" API field.
	ExternalSlackOIDCClientID string `json:"external_slack_oidc_client_id,omitempty"`
	// ExternalSlackOIDCEmailOptional corresponds to the "external_slack_oidc_email_optional" API field.
	ExternalSlackOIDCEmailOptional bool `json:"external_slack_oidc_email_optional,omitempty"`
	// ExternalSlackOIDCEnabled corresponds to the "external_slack_oidc_enabled" API field.
	ExternalSlackOIDCEnabled bool `json:"external_slack_oidc_enabled,omitempty"`
	// ExternalSlackOIDCSecret corresponds to the "external_slack_oidc_secret" API field.
	ExternalSlackOIDCSecret Secret `json:"external_slack_oidc_secret,omitzero"`
	// ExternalSlackSecret corresponds to the "external_slack_secret" API field.
	ExternalSlackSecret Secret `json:"external_slack_secret,omitzero"`
	// ExternalSpotifyClientID corresponds to the "external_spotify_client_id" API field.
	ExternalSpotifyClientID string `json:"external_spotify_client_id,omitempty"`
	// ExternalSpotifyEmailOptional corresponds to the "external_spotify_email_optional" API field.
	ExternalSpotifyEmailOptional bool `json:"external_spotify_email_optional,omitempty"`
	// ExternalSpotifyEnabled corresponds to the "external_spotify_enabled" API field.
	ExternalSpotifyEnabled bool `json:"external_spotify_enabled,omitempty"`
	// ExternalSpotifySecret corresponds to the "external_spotify_secret" API field.
	ExternalSpotifySecret Secret `json:"external_spotify_secret,omitzero"`
	// ExternalTwitchClientID corresponds to the "external_twitch_client_id" API field.
	ExternalTwitchClientID string `json:"external_twitch_client_id,omitempty"`
	// ExternalTwitchEmailOptional corresponds to the "external_twitch_email_optional" API field.
	ExternalTwitchEmailOptional bool `json:"external_twitch_email_optional,omitempty"`
	// ExternalTwitchEnabled corresponds to the "external_twitch_enabled" API field.
	ExternalTwitchEnabled bool `json:"external_twitch_enabled,omitempty"`
	// ExternalTwitchSecret corresponds to the "external_twitch_secret" API field.
	ExternalTwitchSecret Secret `json:"external_twitch_secret,omitzero"`
	// ExternalTwitterClientID corresponds to the "external_twitter_client_id" API field.
	ExternalTwitterClientID string `json:"external_twitter_client_id,omitempty"`
	// ExternalTwitterEmailOptional corresponds to the "external_twitter_email_optional" API field.
	ExternalTwitterEmailOptional bool `json:"external_twitter_email_optional,omitempty"`
	// ExternalTwitterEnabled corresponds to the "external_twitter_enabled" API field.
	ExternalTwitterEnabled bool `json:"external_twitter_enabled,omitempty"`
	// ExternalTwitterSecret corresponds to the "external_twitter_secret" API field.
	ExternalTwitterSecret Secret `json:"external_twitter_secret,omitzero"`
	// ExternalWeb3EthereumEnabled corresponds to the "external_web3_ethereum_enabled" API field.
	ExternalWeb3EthereumEnabled bool `json:"external_web3_ethereum_enabled,omitempty"`
	// ExternalWeb3SolanaEnabled corresponds to the "external_web3_solana_enabled" API field.
	ExternalWeb3SolanaEnabled bool `json:"external_web3_solana_enabled,omitempty"`
	// ExternalWorkosClientID corresponds to the "external_workos_client_id" API field.
	ExternalWorkosClientID string `json:"external_workos_client_id,omitempty"`
	// ExternalWorkosEnabled corresponds to the "external_workos_enabled" API field.
	ExternalWorkosEnabled bool `json:"external_workos_enabled,omitempty"`
	// ExternalWorkosSecret corresponds to the "external_workos_secret" API field.
	ExternalWorkosSecret Secret `json:"external_workos_secret,omitzero"`
	// ExternalWorkosURL corresponds to the "external_workos_url" API field.
	ExternalWorkosURL string `json:"external_workos_url,omitempty"`
	// ExternalXClientID corresponds to the "external_x_client_id" API field.
	ExternalXClientID string `json:"external_x_client_id,omitempty"`
	// ExternalXEmailOptional corresponds to the "external_x_email_optional" API field.
	ExternalXEmailOptional bool `json:"external_x_email_optional,omitempty"`
	// ExternalXEnabled corresponds to the "external_x_enabled" API field.
	ExternalXEnabled bool `json:"external_x_enabled,omitempty"`
	// ExternalXSecret corresponds to the "external_x_secret" API field.
	ExternalXSecret Secret `json:"external_x_secret,omitzero"`
	// ExternalZoomClientID corresponds to the "external_zoom_client_id" API field.
	ExternalZoomClientID string `json:"external_zoom_client_id,omitempty"`
	// ExternalZoomEmailOptional corresponds to the "external_zoom_email_optional" API field.
	ExternalZoomEmailOptional bool `json:"external_zoom_email_optional,omitempty"`
	// ExternalZoomEnabled corresponds to the "external_zoom_enabled" API field.
	ExternalZoomEnabled bool `json:"external_zoom_enabled,omitempty"`
	// ExternalZoomSecret corresponds to the "external_zoom_secret" API field.
	ExternalZoomSecret Secret `json:"external_zoom_secret,omitzero"`
	// HookAfterUserCreatedEnabled corresponds to the "hook_after_user_created_enabled" API field.
	HookAfterUserCreatedEnabled bool `json:"hook_after_user_created_enabled,omitempty"`
	// HookAfterUserCreatedSecrets corresponds to the "hook_after_user_created_secrets" API field.
	HookAfterUserCreatedSecrets Secret `json:"hook_after_user_created_secrets,omitzero"`
	// HookAfterUserCreatedURI corresponds to the "hook_after_user_created_uri" API field.
	HookAfterUserCreatedURI string `json:"hook_after_user_created_uri,omitempty"`
	// HookBeforeUserCreatedEnabled corresponds to the "hook_before_user_created_enabled" API field.
	HookBeforeUserCreatedEnabled bool `json:"hook_before_user_created_enabled,omitempty"`
	// HookBeforeUserCreatedSecrets corresponds to the "hook_before_user_created_secrets" API field.
	HookBeforeUserCreatedSecrets Secret `json:"hook_before_user_created_secrets,omitzero"`
	// HookBeforeUserCreatedURI corresponds to the "hook_before_user_created_uri" API field.
	HookBeforeUserCreatedURI string `json:"hook_before_user_created_uri,omitempty"`
	// HookCustomAccessTokenEnabled corresponds to the "hook_custom_access_token_enabled" API field.
	HookCustomAccessTokenEnabled bool `json:"hook_custom_access_token_enabled,omitempty"`
	// HookCustomAccessTokenSecrets corresponds to the "hook_custom_access_token_secrets" API field.
	HookCustomAccessTokenSecrets Secret `json:"hook_custom_access_token_secrets,omitzero"`
	// HookCustomAccessTokenURI corresponds to the "hook_custom_access_token_uri" API field.
	HookCustomAccessTokenURI string `json:"hook_custom_access_token_uri,omitempty"`
	// HookMFAVerificationAttemptEnabled corresponds to the "hook_mfa_verification_attempt_enabled" API field.
	HookMFAVerificationAttemptEnabled bool `json:"hook_mfa_verification_attempt_enabled,omitempty"`
	// HookMFAVerificationAttemptSecrets corresponds to the "hook_mfa_verification_attempt_secrets" API field.
	HookMFAVerificationAttemptSecrets Secret `json:"hook_mfa_verification_attempt_secrets,omitzero"`
	// HookMFAVerificationAttemptURI corresponds to the "hook_mfa_verification_attempt_uri" API field.
	HookMFAVerificationAttemptURI string `json:"hook_mfa_verification_attempt_uri,omitempty"`
	// HookPasswordVerificationAttemptEnabled corresponds to the "hook_password_verification_attempt_enabled" API field.
	HookPasswordVerificationAttemptEnabled bool `json:"hook_password_verification_attempt_enabled,omitempty"`
	// HookPasswordVerificationAttemptSecrets corresponds to the "hook_password_verification_attempt_secrets" API field.
	HookPasswordVerificationAttemptSecrets Secret `json:"hook_password_verification_attempt_secrets,omitzero"`
	// HookPasswordVerificationAttemptURI corresponds to the "hook_password_verification_attempt_uri" API field.
	HookPasswordVerificationAttemptURI string `json:"hook_password_verification_attempt_uri,omitempty"`
	// HookSendEmailEnabled corresponds to the "hook_send_email_enabled" API field.
	HookSendEmailEnabled bool `json:"hook_send_email_enabled,omitempty"`
	// HookSendEmailSecrets corresponds to the "hook_send_email_secrets" API field.
	HookSendEmailSecrets Secret `json:"hook_send_email_secrets,omitzero"`
	// HookSendEmailURI corresponds to the "hook_send_email_uri" API field.
	HookSendEmailURI string `json:"hook_send_email_uri,omitempty"`
	// HookSendSMSEnabled corresponds to the "hook_send_sms_enabled" API field.
	HookSendSMSEnabled bool `json:"hook_send_sms_enabled,omitempty"`
	// HookSendSMSSecrets corresponds to the "hook_send_sms_secrets" API field.
	HookSendSMSSecrets Secret `json:"hook_send_sms_secrets,omitzero"`
	// HookSendSMSURI corresponds to the "hook_send_sms_uri" API field.
	HookSendSMSURI string `json:"hook_send_sms_uri,omitempty"`
	// JWTExp corresponds to the "jwt_exp" API field.
	JWTExp int64 `json:"jwt_exp,omitempty"`
	// MailerAllowUnverifiedEmailSignIns corresponds to the "mailer_allow_unverified_email_sign_ins" API field.
	MailerAllowUnverifiedEmailSignIns bool `json:"mailer_allow_unverified_email_sign_ins,omitempty"`
	// MailerAutoconfirm corresponds to the "mailer_autoconfirm" API field.
	MailerAutoconfirm bool `json:"mailer_autoconfirm,omitempty"`
	// MailerNotificationsEmailChangedEnabled corresponds to the "mailer_notifications_email_changed_enabled" API field.
	MailerNotificationsEmailChangedEnabled bool `json:"mailer_notifications_email_changed_enabled,omitempty"`
	// MailerNotificationsIdentityLinkedEnabled corresponds to the "mailer_notifications_identity_linked_enabled" API field.
	MailerNotificationsIdentityLinkedEnabled bool `json:"mailer_notifications_identity_linked_enabled,omitempty"`
	// MailerNotificationsIdentityUnlinkedEnabled corresponds to the "mailer_notifications_identity_unlinked_enabled" API field.
	MailerNotificationsIdentityUnlinkedEnabled bool `json:"mailer_notifications_identity_unlinked_enabled,omitempty"`
	// MailerNotificationsMFAFactorEnrolledEnabled corresponds to the "mailer_notifications_mfa_factor_enrolled_enabled" API field.
	MailerNotificationsMFAFactorEnrolledEnabled bool `json:"mailer_notifications_mfa_factor_enrolled_enabled,omitempty"`
	// MailerNotificationsMFAFactorUnenrolledEnabled corresponds to the "mailer_notifications_mfa_factor_unenrolled_enabled" API field.
	MailerNotificationsMFAFactorUnenrolledEnabled bool `json:"mailer_notifications_mfa_factor_unenrolled_enabled,omitempty"`
	// MailerNotificationsPasswordChangedEnabled corresponds to the "mailer_notifications_password_changed_enabled" API field.
	MailerNotificationsPasswordChangedEnabled bool `json:"mailer_notifications_password_changed_enabled,omitempty"`
	// MailerNotificationsPhoneChangedEnabled corresponds to the "mailer_notifications_phone_changed_enabled" API field.
	MailerNotificationsPhoneChangedEnabled bool `json:"mailer_notifications_phone_changed_enabled,omitempty"`
	// MailerOTPExp corresponds to the "mailer_otp_exp" API field.
	MailerOTPExp int64 `json:"mailer_otp_exp"`
	// MailerOTPLength corresponds to the "mailer_otp_length" API field.
	MailerOTPLength int64 `json:"mailer_otp_length,omitempty"`
	// MailerSecureEmailChangeEnabled corresponds to the "mailer_secure_email_change_enabled" API field.
	MailerSecureEmailChangeEnabled bool `json:"mailer_secure_email_change_enabled,omitempty"`
	// MailerSubjectsConfirmation corresponds to the "mailer_subjects_confirmation" API field.
	MailerSubjectsConfirmation string `json:"mailer_subjects_confirmation,omitempty"`
	// MailerSubjectsEmailChange corresponds to the "mailer_subjects_email_change" API field.
	MailerSubjectsEmailChange string `json:"mailer_subjects_email_change,omitempty"`
	// MailerSubjectsEmailChangedNotification corresponds to the "mailer_subjects_email_changed_notification" API field.
	MailerSubjectsEmailChangedNotification string `json:"mailer_subjects_email_changed_notification,omitempty"`
	// MailerSubjectsIdentityLinkedNotification corresponds to the "mailer_subjects_identity_linked_notification" API field.
	MailerSubjectsIdentityLinkedNotification string `json:"mailer_subjects_identity_linked_notification,omitempty"`
	// MailerSubjectsIdentityUnlinkedNotification corresponds to the "mailer_subjects_identity_unlinked_notification" API field.
	MailerSubjectsIdentityUnlinkedNotification string `json:"mailer_subjects_identity_unlinked_notification,omitempty"`
	// MailerSubjectsInvite corresponds to the "mailer_subjects_invite" API field.
	MailerSubjectsInvite string `json:"mailer_subjects_invite,omitempty"`
	// MailerSubjectsMagicLink corresponds to the "mailer_subjects_magic_link" API field.
	MailerSubjectsMagicLink string `json:"mailer_subjects_magic_link,omitempty"`
	// MailerSubjectsMFAFactorEnrolledNotification corresponds to the "mailer_subjects_mfa_factor_enrolled_notification" API field.
	MailerSubjectsMFAFactorEnrolledNotification string `json:"mailer_subjects_mfa_factor_enrolled_notification,omitempty"`
	// MailerSubjectsMFAFactorUnenrolledNotification corresponds to the "mailer_subjects_mfa_factor_unenrolled_notification" API field.
	MailerSubjectsMFAFactorUnenrolledNotification string `json:"mailer_subjects_mfa_factor_unenrolled_notification,omitempty"`
	// MailerSubjectsPasswordChangedNotification corresponds to the "mailer_subjects_password_changed_notification" API field.
	MailerSubjectsPasswordChangedNotification string `json:"mailer_subjects_password_changed_notification,omitempty"`
	// MailerSubjectsPhoneChangedNotification corresponds to the "mailer_subjects_phone_changed_notification" API field.
	MailerSubjectsPhoneChangedNotification string `json:"mailer_subjects_phone_changed_notification,omitempty"`
	// MailerSubjectsReauthentication corresponds to the "mailer_subjects_reauthentication" API field.
	MailerSubjectsReauthentication string `json:"mailer_subjects_reauthentication,omitempty"`
	// MailerSubjectsRecovery corresponds to the "mailer_subjects_recovery" API field.
	MailerSubjectsRecovery string `json:"mailer_subjects_recovery,omitempty"`
	// MailerTemplatesConfirmationContent corresponds to the "mailer_templates_confirmation_content" API field.
	MailerTemplatesConfirmationContent string `json:"mailer_templates_confirmation_content,omitempty"`
	// MailerTemplatesEmailChangeContent corresponds to the "mailer_templates_email_change_content" API field.
	MailerTemplatesEmailChangeContent string `json:"mailer_templates_email_change_content,omitempty"`
	// MailerTemplatesEmailChangedNotificationContent corresponds to the "mailer_templates_email_changed_notification_content" API field.
	MailerTemplatesEmailChangedNotificationContent string `json:"mailer_templates_email_changed_notification_content,omitempty"`
	// MailerTemplatesIdentityLinkedNotificationContent corresponds to the "mailer_templates_identity_linked_notification_content" API field.
	MailerTemplatesIdentityLinkedNotificationContent string `json:"mailer_templates_identity_linked_notification_content,omitempty"`
	// MailerTemplatesIdentityUnlinkedNotificationContent corresponds to the "mailer_templates_identity_unlinked_notification_content" API field.
	MailerTemplatesIdentityUnlinkedNotificationContent string `json:"mailer_templates_identity_unlinked_notification_content,omitempty"`
	// MailerTemplatesInviteContent corresponds to the "mailer_templates_invite_content" API field.
	MailerTemplatesInviteContent string `json:"mailer_templates_invite_content,omitempty"`
	// MailerTemplatesMagicLinkContent corresponds to the "mailer_templates_magic_link_content" API field.
	MailerTemplatesMagicLinkContent string `json:"mailer_templates_magic_link_content,omitempty"`
	// MailerTemplatesMFAFactorEnrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_enrolled_notification_content" API field.
	MailerTemplatesMFAFactorEnrolledNotificationContent string `json:"mailer_templates_mfa_factor_enrolled_notification_content,omitempty"`
	// MailerTemplatesMFAFactorUnenrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_unenrolled_notification_content" API field.
	MailerTemplatesMFAFactorUnenrolledNotificationContent string `json:"mailer_templates_mfa_factor_unenrolled_notification_content,omitempty"`
	// MailerTemplatesPasswordChangedNotificationContent corresponds to the "mailer_templates_password_changed_notification_content" API field.
	MailerTemplatesPasswordChangedNotificationContent string `json:"mailer_templates_password_changed_notification_content,omitempty"`
	// MailerTemplatesPhoneChangedNotificationContent corresponds to the "mailer_templates_phone_changed_notification_content" API field.
	MailerTemplatesPhoneChangedNotificationContent string `json:"mailer_templates_phone_changed_notification_content,omitempty"`
	// MailerTemplatesReauthenticationContent corresponds to the "mailer_templates_reauthentication_content" API field.
	MailerTemplatesReauthenticationContent string `json:"mailer_templates_reauthentication_content,omitempty"`
	// MailerTemplatesRecoveryContent corresponds to the "mailer_templates_recovery_content" API field.
	MailerTemplatesRecoveryContent string `json:"mailer_templates_recovery_content,omitempty"`
	// MFAMaxEnrolledFactors corresponds to the "mfa_max_enrolled_factors" API field.
	MFAMaxEnrolledFactors int64 `json:"mfa_max_enrolled_factors,omitempty"`
	// MFAPhoneEnrollEnabled corresponds to the "mfa_phone_enroll_enabled" API field.
	MFAPhoneEnrollEnabled bool `json:"mfa_phone_enroll_enabled,omitempty"`
	// MFAPhoneMaxFrequency corresponds to the "mfa_phone_max_frequency" API field.
	MFAPhoneMaxFrequency int64 `json:"mfa_phone_max_frequency,omitempty"`
	// MFAPhoneOTPLength corresponds to the "mfa_phone_otp_length" API field.
	MFAPhoneOTPLength int64 `json:"mfa_phone_otp_length"`
	// MFAPhoneTemplate corresponds to the "mfa_phone_template" API field.
	MFAPhoneTemplate string `json:"mfa_phone_template,omitempty"`
	// MFAPhoneVerifyEnabled corresponds to the "mfa_phone_verify_enabled" API field.
	MFAPhoneVerifyEnabled bool `json:"mfa_phone_verify_enabled,omitempty"`
	// MFATOTPEnrollEnabled corresponds to the "mfa_totp_enroll_enabled" API field.
	MFATOTPEnrollEnabled bool `json:"mfa_totp_enroll_enabled,omitempty"`
	// MFATOTPVerifyEnabled corresponds to the "mfa_totp_verify_enabled" API field.
	MFATOTPVerifyEnabled bool `json:"mfa_totp_verify_enabled,omitempty"`
	// MFAWebAuthnEnrollEnabled corresponds to the "mfa_web_authn_enroll_enabled" API field.
	MFAWebAuthnEnrollEnabled bool `json:"mfa_web_authn_enroll_enabled,omitempty"`
	// MFAWebAuthnVerifyEnabled corresponds to the "mfa_web_authn_verify_enabled" API field.
	MFAWebAuthnVerifyEnabled bool `json:"mfa_web_authn_verify_enabled,omitempty"`
	// NimbusOAUTHClientID corresponds to the "nimbus_oauth_client_id" API field.
	NimbusOAUTHClientID string `json:"nimbus_oauth_client_id,omitempty"`
	// NimbusOAUTHClientSecret corresponds to the "nimbus_oauth_client_secret" API field.
	NimbusOAUTHClientSecret Secret `json:"nimbus_oauth_client_secret,omitzero"`
	// NimbusOAUTHEmailOptional corresponds to the "nimbus_oauth_email_optional" API field.
	NimbusOAUTHEmailOptional bool `json:"nimbus_oauth_email_optional,omitempty"`
	// OAUTHServerAllowDynamicRegistration corresponds to the "oauth_server_allow_dynamic_registration" API field.
	OAUTHServerAllowDynamicRegistration bool `json:"oauth_server_allow_dynamic_registration"`
	// OAUTHServerAuthorizationPath corresponds to the "oauth_server_authorization_path" API field.
	OAUTHServerAuthorizationPath string `json:"oauth_server_authorization_path,omitempty"`
	// OAUTHServerEnabled corresponds to the "oauth_server_enabled" API field.
	OAUTHServerEnabled bool `json:"oauth_server_enabled"`
	// PasskeyEnabled corresponds to the "passkey_enabled" API field.
	PasskeyEnabled bool `json:"passkey_enabled"`
	// PasswordHibpEnabled corresponds to the "password_hibp_enabled" API field.
	PasswordHibpEnabled bool `json:"password_hibp_enabled,omitempty"`
	// PasswordMinLength corresponds to the "password_min_length" API field.
	PasswordMinLength int64 `json:"password_min_length,omitempty"`
	// PasswordRequiredCharacters corresponds to the "password_required_characters" API field.
	PasswordRequiredCharacters string `json:"password_required_characters,omitempty"`
	// RateLimitAnonymousUsers corresponds to the "rate_limit_anonymous_users" API field.
	RateLimitAnonymousUsers int64 `json:"rate_limit_anonymous_users,omitempty"`
	// RateLimitEmailSent corresponds to the "rate_limit_email_sent" API field.
	RateLimitEmailSent int64 `json:"rate_limit_email_sent,omitempty"`
	// RateLimitOTP corresponds to the "rate_limit_otp" API field.
	RateLimitOTP int64 `json:"rate_limit_otp,omitempty"`
	// RateLimitSMSSent corresponds to the "rate_limit_sms_sent" API field.
	RateLimitSMSSent int64 `json:"rate_limit_sms_sent,omitempty"`
	// RateLimitTokenRefresh corresponds to the "rate_limit_token_refresh" API field.
	RateLimitTokenRefresh int64 `json:"rate_limit_token_refresh,omitempty"`
	// RateLimitVerify corresponds to the "rate_limit_verify" API field.
	RateLimitVerify int64 `json:"rate_limit_verify,omitempty"`
	// RateLimitWeb3 corresponds to the "rate_limit_web3" API field.
	RateLimitWeb3 int64 `json:"rate_limit_web3,omitempty"`
	// RefreshTokenRotationEnabled corresponds to the "refresh_token_rotation_enabled" API field.
	RefreshTokenRotationEnabled bool `json:"refresh_token_rotation_enabled,omitempty"`
	// SAMLAllowEncryptedAssertions corresponds to the "saml_allow_encrypted_assertions" API field.
	SAMLAllowEncryptedAssertions bool `json:"saml_allow_encrypted_assertions,omitempty"`
	// SAMLEnabled corresponds to the "saml_enabled" API field.
	SAMLEnabled bool `json:"saml_enabled,omitempty"`
	// SAMLExternalURL corresponds to the "saml_external_url" API field.
	SAMLExternalURL string `json:"saml_external_url,omitempty"`
	// SecurityCaptchaEnabled corresponds to the "security_captcha_enabled" API field.
	SecurityCaptchaEnabled bool `json:"security_captcha_enabled,omitempty"`
	// SecurityCaptchaProvider corresponds to the "security_captcha_provider" API field.
	SecurityCaptchaProvider string `json:"security_captcha_provider,omitempty"`
	// SecurityCaptchaSecret corresponds to the "security_captcha_secret" API field.
	SecurityCaptchaSecret Secret `json:"security_captcha_secret,omitzero"`
	// SecurityManualLinkingEnabled corresponds to the "security_manual_linking_enabled" API field.
	SecurityManualLinkingEnabled bool `json:"security_manual_linking_enabled,omitempty"`
	// SecurityRefreshTokenReuseInterval corresponds to the "security_refresh_token_reuse_interval" API field.
	SecurityRefreshTokenReuseInterval int64 `json:"security_refresh_token_reuse_interval,omitempty"`
	// SecuritySbForwardedForEnabled corresponds to the "security_sb_forwarded_for_enabled" API field.
	SecuritySbForwardedForEnabled bool `json:"security_sb_forwarded_for_enabled,omitempty"`
	// SecurityUpdatePasswordRequireCurrentPassword corresponds to the "security_update_password_require_current_password" API field.
	SecurityUpdatePasswordRequireCurrentPassword bool `json:"security_update_password_require_current_password,omitempty"`
	// SecurityUpdatePasswordRequireReauthentication corresponds to the "security_update_password_require_reauthentication" API field.
	SecurityUpdatePasswordRequireReauthentication bool `json:"security_update_password_require_reauthentication,omitempty"`
	// SessionsInactivityTimeout corresponds to the "sessions_inactivity_timeout" API field.
	SessionsInactivityTimeout float64 `json:"sessions_inactivity_timeout,omitempty"`
	// SessionsSinglePerUser corresponds to the "sessions_single_per_user" API field.
	SessionsSinglePerUser bool `json:"sessions_single_per_user,omitempty"`
	// SessionsTags corresponds to the "sessions_tags" API field.
	SessionsTags string `json:"sessions_tags,omitempty"`
	// SessionsTimebox corresponds to the "sessions_timebox" API field.
	SessionsTimebox float64 `json:"sessions_timebox,omitempty"`
	// SiteURL corresponds to the "site_url" API field.
	SiteURL string `json:"site_url,omitempty"`
	// SMSAutoconfirm corresponds to the "sms_autoconfirm" API field.
	SMSAutoconfirm bool `json:"sms_autoconfirm,omitempty"`
	// SMSMaxFrequency corresponds to the "sms_max_frequency" API field.
	SMSMaxFrequency int64 `json:"sms_max_frequency,omitempty"`
	// SMSMessagebirdAccessKey corresponds to the "sms_messagebird_access_key" API field.
	SMSMessagebirdAccessKey Secret `json:"sms_messagebird_access_key,omitzero"`
	// SMSMessagebirdOriginator corresponds to the "sms_messagebird_originator" API field.
	SMSMessagebirdOriginator string `json:"sms_messagebird_originator,omitempty"`
	// SMSOTPExp corresponds to the "sms_otp_exp" API field.
	SMSOTPExp int64 `json:"sms_otp_exp,omitempty"`
	// SMSOTPLength corresponds to the "sms_otp_length" API field.
	SMSOTPLength int64 `json:"sms_otp_length"`
	// SMSProvider corresponds to the "sms_provider" API field.
	SMSProvider string `json:"sms_provider,omitempty"`
	// SMSTemplate corresponds to the "sms_template" API field.
	SMSTemplate string `json:"sms_template,omitempty"`
	// SMSTestOTP corresponds to the "sms_test_otp" API field.
	SMSTestOTP string `json:"sms_test_otp,omitempty"`
	// SMSTestOTPValidUntil corresponds to the "sms_test_otp_valid_until" API field.
	SMSTestOTPValidUntil string `json:"sms_test_otp_valid_until,omitempty"`
	// SMSTextlocalAPIKey corresponds to the "sms_textlocal_api_key" API field.
	SMSTextlocalAPIKey Secret `json:"sms_textlocal_api_key,omitzero"`
	// SMSTextlocalSender corresponds to the "sms_textlocal_sender" API field.
	SMSTextlocalSender string `json:"sms_textlocal_sender,omitempty"`
	// SMSTwilioAccountSid corresponds to the "sms_twilio_account_sid" API field.
	SMSTwilioAccountSid string `json:"sms_twilio_account_sid,omitempty"`
	// SMSTwilioAuthToken corresponds to the "sms_twilio_auth_token" API field.
	SMSTwilioAuthToken Secret `json:"sms_twilio_auth_token,omitzero"`
	// SMSTwilioContentSid corresponds to the "sms_twilio_content_sid" API field.
	SMSTwilioContentSid string `json:"sms_twilio_content_sid,omitempty"`
	// SMSTwilioMessageServiceSid corresponds to the "sms_twilio_message_service_sid" API field.
	SMSTwilioMessageServiceSid string `json:"sms_twilio_message_service_sid,omitempty"`
	// SMSTwilioVerifyAccountSid corresponds to the "sms_twilio_verify_account_sid" API field.
	SMSTwilioVerifyAccountSid string `json:"sms_twilio_verify_account_sid,omitempty"`
	// SMSTwilioVerifyAuthToken corresponds to the "sms_twilio_verify_auth_token" API field.
	SMSTwilioVerifyAuthToken Secret `json:"sms_twilio_verify_auth_token,omitzero"`
	// SMSTwilioVerifyMessageServiceSid corresponds to the "sms_twilio_verify_message_service_sid" API field.
	SMSTwilioVerifyMessageServiceSid string `json:"sms_twilio_verify_message_service_sid,omitempty"`
	// SMSVonageAPIKey corresponds to the "sms_vonage_api_key" API field.
	SMSVonageAPIKey Secret `json:"sms_vonage_api_key,omitzero"`
	// SMSVonageAPISecret corresponds to the "sms_vonage_api_secret" API field.
	SMSVonageAPISecret Secret `json:"sms_vonage_api_secret,omitzero"`
	// SMSVonageFrom corresponds to the "sms_vonage_from" API field.
	SMSVonageFrom string `json:"sms_vonage_from,omitempty"`
	// SMTPAdminEmail corresponds to the "smtp_admin_email" API field.
	SMTPAdminEmail string `json:"smtp_admin_email,omitempty"`
	// SMTPHost corresponds to the "smtp_host" API field.
	SMTPHost string `json:"smtp_host,omitempty"`
	// SMTPMaxFrequency corresponds to the "smtp_max_frequency" API field.
	SMTPMaxFrequency int64 `json:"smtp_max_frequency,omitempty"`
	// SMTPPass corresponds to the "smtp_pass" API field.
	SMTPPass Secret `json:"smtp_pass,omitzero"`
	// SMTPPort corresponds to the "smtp_port" API field.
	SMTPPort string `json:"smtp_port,omitempty"`
	// SMTPSenderName corresponds to the "smtp_sender_name" API field.
	SMTPSenderName string `json:"smtp_sender_name,omitempty"`
	// SMTPUser corresponds to the "smtp_user" API field.
	SMTPUser string `json:"smtp_user,omitempty"`
	// URIAllowList corresponds to the "uri_allow_list" API field.
	URIAllowList string `json:"uri_allow_list,omitempty"`
	// WebauthnRpDisplayName corresponds to the "webauthn_rp_display_name" API field.
	WebauthnRpDisplayName string `json:"webauthn_rp_display_name,omitempty"`
	// WebauthnRpID corresponds to the "webauthn_rp_id" API field.
	WebauthnRpID string `json:"webauthn_rp_id,omitempty"`
	// WebauthnRpOrigins corresponds to the "webauthn_rp_origins" API field.
	WebauthnRpOrigins string `json:"webauthn_rp_origins,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes AuthConfigResponse while preserving unknown fields in Extra.
func (x *AuthConfigResponse) UnmarshalJSON(data []byte) error {
	type alias AuthConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = AuthConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes AuthConfigResponse merged with any unknown fields preserved in Extra.
func (x AuthConfigResponse) MarshalJSON() ([]byte, error) {
	type alias AuthConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// AuthorizeJITAccessBody represents the AuthorizeJitAccessBody payload in the Supabase Management API.
type AuthorizeJITAccessBody struct {
	// Rhost corresponds to the "rhost" API field.
	Rhost json.RawMessage `json:"rhost"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}

// BackupScheduleResponse represents the V1BackupScheduleResponse_Output payload in the Supabase Management API.
type BackupScheduleResponse struct {
	// ScheduleFor is time of day to schedule daily backups, in UTC. Format: HH:MM:SS.
	ScheduleFor string `json:"schedule_for"`
	// UpdatedAt is timestamp of when the backup schedule was last updated.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BackupScheduleResponse while preserving unknown fields in Extra.
func (x *BackupScheduleResponse) UnmarshalJSON(data []byte) error {
	type alias BackupScheduleResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BackupScheduleResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BackupScheduleResponse merged with any unknown fields preserved in Extra.
func (x BackupScheduleResponse) MarshalJSON() ([]byte, error) {
	type alias BackupScheduleResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BackupsResponse represents the V1BackupsResponse_Output payload in the Supabase Management API.
type BackupsResponse struct {
	// Backups corresponds to the "backups" API field.
	Backups []BackupsResponseBackupsItem `json:"backups"`
	// PhysicalBackupData corresponds to the "physical_backup_data" API field.
	PhysicalBackupData BackupsResponsePhysicalBackupData `json:"physical_backup_data"`
	// PITREnabled corresponds to the "pitr_enabled" API field.
	PITREnabled bool `json:"pitr_enabled"`
	// Region corresponds to the "region" API field.
	Region string `json:"region"`
	// WalgEnabled corresponds to the "walg_enabled" API field.
	WalgEnabled bool `json:"walg_enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BackupsResponse while preserving unknown fields in Extra.
func (x *BackupsResponse) UnmarshalJSON(data []byte) error {
	type alias BackupsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BackupsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BackupsResponse merged with any unknown fields preserved in Extra.
func (x BackupsResponse) MarshalJSON() ([]byte, error) {
	type alias BackupsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BackupsResponseBackupsItem represents the BackupsResponse.backupsItem payload in the Supabase Management API.
type BackupsResponseBackupsItem struct {
	// ID corresponds to the "id" API field.
	ID int64 `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// IsPhysicalBackup corresponds to the "is_physical_backup" API field.
	IsPhysicalBackup bool `json:"is_physical_backup"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
}

// BackupsResponsePhysicalBackupData represents the BackupsResponse.physical_backup_data payload in the Supabase Management API.
type BackupsResponsePhysicalBackupData struct {
	// EarliestPhysicalBackupDateUnix corresponds to the "earliest_physical_backup_date_unix" API field.
	EarliestPhysicalBackupDateUnix int64 `json:"earliest_physical_backup_date_unix,omitempty"`
	// LatestPhysicalBackupDateUnix corresponds to the "latest_physical_backup_date_unix" API field.
	LatestPhysicalBackupDateUnix int64 `json:"latest_physical_backup_date_unix,omitempty"`
}

// BranchActionBody represents the BranchActionBody payload in the Supabase Management API.
type BranchActionBody struct {
	// MigrationVersion corresponds to the "migration_version" API field.
	MigrationVersion *string `json:"migration_version,omitempty"`
}

// BranchDeleteResponse represents the BranchDeleteResponse_Output payload in the Supabase Management API.
type BranchDeleteResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BranchDeleteResponse while preserving unknown fields in Extra.
func (x *BranchDeleteResponse) UnmarshalJSON(data []byte) error {
	type alias BranchDeleteResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BranchDeleteResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BranchDeleteResponse merged with any unknown fields preserved in Extra.
func (x BranchDeleteResponse) MarshalJSON() ([]byte, error) {
	type alias BranchDeleteResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BranchDetailResponse represents the BranchDetailResponse_Output payload in the Supabase Management API.
type BranchDetailResponse struct {
	// DBHost corresponds to the "db_host" API field.
	DBHost string `json:"db_host"`
	// DBPass corresponds to the "db_pass" API field.
	DBPass Secret `json:"db_pass,omitzero"`
	// DBPort corresponds to the "db_port" API field.
	DBPort int64 `json:"db_port"`
	// DBUser corresponds to the "db_user" API field.
	DBUser string `json:"db_user,omitempty"`
	// JWTSecret corresponds to the "jwt_secret" API field.
	JWTSecret Secret `json:"jwt_secret,omitzero"`
	// PostgresEngine corresponds to the "postgres_engine" API field.
	PostgresEngine string `json:"postgres_engine"`
	// PostgresVersion corresponds to the "postgres_version" API field.
	PostgresVersion string `json:"postgres_version"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
	// Region is region of the branch database.
	Region string `json:"region"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel string `json:"release_channel"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BranchDetailResponse while preserving unknown fields in Extra.
func (x *BranchDetailResponse) UnmarshalJSON(data []byte) error {
	type alias BranchDetailResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BranchDetailResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BranchDetailResponse merged with any unknown fields preserved in Extra.
func (x BranchDetailResponse) MarshalJSON() ([]byte, error) {
	type alias BranchDetailResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BranchResponse represents the BranchResponse_Output payload in the Supabase Management API.
type BranchResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// DeletionScheduledAt corresponds to the "deletion_scheduled_at" API field.
	DeletionScheduledAt string `json:"deletion_scheduled_at,omitempty"`
	// GitBranch corresponds to the "git_branch" API field.
	GitBranch string `json:"git_branch,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// IsDefault corresponds to the "is_default" API field.
	IsDefault bool `json:"is_default"`
	// LatestCheckRunID is this field is deprecated and will not be populated.
	LatestCheckRunID float64 `json:"latest_check_run_id,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// NotifyURL corresponds to the "notify_url" API field.
	NotifyURL string `json:"notify_url,omitempty"`
	// ParentProjectRef corresponds to the "parent_project_ref" API field.
	ParentProjectRef string `json:"parent_project_ref"`
	// Persistent corresponds to the "persistent" API field.
	Persistent bool `json:"persistent"`
	// PrNumber corresponds to the "pr_number" API field.
	PrNumber int64 `json:"pr_number,omitempty"`
	// PreviewProjectStatus corresponds to the "preview_project_status" API field.
	PreviewProjectStatus string `json:"preview_project_status,omitempty"`
	// ProjectRef corresponds to the "project_ref" API field.
	ProjectRef string `json:"project_ref"`
	// Region is region of the branch database.
	Region string `json:"region"`
	// ReviewRequestedAt corresponds to the "review_requested_at" API field.
	ReviewRequestedAt string `json:"review_requested_at,omitempty"`
	// Status is this field is deprecated. List action runs to get branch status instead.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// WithData corresponds to the "with_data" API field.
	WithData bool `json:"with_data"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BranchResponse while preserving unknown fields in Extra.
func (x *BranchResponse) UnmarshalJSON(data []byte) error {
	type alias BranchResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BranchResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BranchResponse merged with any unknown fields preserved in Extra.
func (x BranchResponse) MarshalJSON() ([]byte, error) {
	type alias BranchResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BranchRestoreResponse represents the BranchRestoreResponse_Output payload in the Supabase Management API.
type BranchRestoreResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BranchRestoreResponse while preserving unknown fields in Extra.
func (x *BranchRestoreResponse) UnmarshalJSON(data []byte) error {
	type alias BranchRestoreResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BranchRestoreResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BranchRestoreResponse merged with any unknown fields preserved in Extra.
func (x BranchRestoreResponse) MarshalJSON() ([]byte, error) {
	type alias BranchRestoreResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BranchUpdateResponse represents the BranchUpdateResponse_Output payload in the Supabase Management API.
type BranchUpdateResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// WorkflowRunID corresponds to the "workflow_run_id" API field.
	WorkflowRunID string `json:"workflow_run_id"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BranchUpdateResponse while preserving unknown fields in Extra.
func (x *BranchUpdateResponse) UnmarshalJSON(data []byte) error {
	type alias BranchUpdateResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BranchUpdateResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BranchUpdateResponse merged with any unknown fields preserved in Extra.
func (x BranchUpdateResponse) MarshalJSON() ([]byte, error) {
	type alias BranchUpdateResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BulkUpdateFunctionItem represents the BulkUpdateFunctionBody payload in the Supabase Management API.
type BulkUpdateFunctionItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt *int64 `json:"created_at,omitempty"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath *string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 *string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap *bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath *string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 *string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
}

// BulkUpdateFunctionResponse represents the BulkUpdateFunctionResponse_Output payload in the Supabase Management API.
type BulkUpdateFunctionResponse struct {
	// Functions corresponds to the "functions" API field.
	Functions []BulkUpdateFunctionResponseFunctionsItem `json:"functions"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes BulkUpdateFunctionResponse while preserving unknown fields in Extra.
func (x *BulkUpdateFunctionResponse) UnmarshalJSON(data []byte) error {
	type alias BulkUpdateFunctionResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = BulkUpdateFunctionResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes BulkUpdateFunctionResponse merged with any unknown fields preserved in Extra.
func (x BulkUpdateFunctionResponse) MarshalJSON() ([]byte, error) {
	type alias BulkUpdateFunctionResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// BulkUpdateFunctionResponseFunctionsItem represents the BulkUpdateFunctionResponse.functionsItem payload in the Supabase Management API.
type BulkUpdateFunctionResponseFunctionsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
}

// CreateAPIKeyBody represents the CreateApiKeyBody payload in the Supabase Management API.
type CreateAPIKeyBody struct {
	// Description corresponds to the "description" API field.
	Description *string `json:"description,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
	SecretJWTTemplate map[string]json.RawMessage `json:"secret_jwt_template,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// CreateBranchBody represents the CreateBranchBody payload in the Supabase Management API.
type CreateBranchBody struct {
	// BranchName corresponds to the "branch_name" API field.
	BranchName string `json:"branch_name"`
	// DesiredInstanceSize corresponds to the "desired_instance_size" API field.
	DesiredInstanceSize *string `json:"desired_instance_size,omitempty"`
	// GitBranch corresponds to the "git_branch" API field.
	GitBranch *string `json:"git_branch,omitempty"`
	// IsDefault corresponds to the "is_default" API field.
	IsDefault *bool `json:"is_default,omitempty"`
	// NotifyURL is hTTP endpoint to receive branch status updates.
	NotifyURL *string `json:"notify_url,omitempty"`
	// Persistent corresponds to the "persistent" API field.
	Persistent *bool `json:"persistent,omitempty"`
	// PostgresEngine is postgres engine version. If not provided, the latest version will be used.
	PostgresEngine *string `json:"postgres_engine,omitempty"`
	// Region corresponds to the "region" API field.
	Region *string `json:"region,omitempty"`
	// ReleaseChannel is release channel. If not provided, GA will be used.
	ReleaseChannel *string `json:"release_channel,omitempty"`
	// Secrets corresponds to the "secrets" API field.
	Secrets map[string]Secret `json:"secrets,omitempty"`
	// WithData corresponds to the "with_data" API field.
	WithData *bool `json:"with_data,omitempty"`
}

// CreateFunctionBody represents the V1CreateFunctionBody payload in the Supabase Management API.
type CreateFunctionBody struct {
	// Body corresponds to the "body" API field.
	Body string `json:"body"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
}

// CreateMigrationBody represents the V1CreateMigrationBody payload in the Supabase Management API.
type CreateMigrationBody struct {
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
	// Rollback corresponds to the "rollback" API field.
	Rollback *string `json:"rollback,omitempty"`
}

// CreateOrganizationV1 represents the CreateOrganizationV1 payload in the Supabase Management API.
type CreateOrganizationV1 struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// CreateProjectBody represents the V1CreateProjectBody payload in the Supabase Management API.
type CreateProjectBody struct {
	// AuthSiteURL is uRL of the authentication site.
	AuthSiteURL *string `json:"auth_site_url,omitempty"`
	// DataAPIExposedSchemas is schemas exposed by the data API.
	DataAPIExposedSchemas []string `json:"data_api_exposed_schemas,omitempty"`
	// DataAPIRevokeDefaultPrivileges is force revoke default privileges for the data API. This flag will be ignored if the organization enforces `true` by default, and cannot be overridden.
	DataAPIRevokeDefaultPrivileges *bool `json:"data_api_revoke_default_privileges,omitempty"`
	// DataAPIUseAPISchema is whether to use the API schema for the data API.
	DataAPIUseAPISchema *bool `json:"data_api_use_api_schema,omitempty"`
	// DBPass is database password.
	DBPass Secret `json:"db_pass"`
	// DBSQL is initial SQL to run on the database. Limited to 1024 characters (1 KiB). For complex database changes, please use migrations https://supabase.com/docs/guides/deployment/database-migrations.
	DBSQL *string `json:"db_sql,omitempty"`
	// DesiredInstanceSize is desired instance size. Omit this field to always default to the smallest possible size.
	DesiredInstanceSize *string `json:"desired_instance_size,omitempty"`
	// GithubInstallationID is gitHub installation ID for linkage. Must first grant access to the repository on the Dashboard.
	GithubInstallationID *int64 `json:"github_installation_id,omitempty"`
	// GithubRepositoryID is gitHub repository ID for linkage. Must first grant access to the repository on the Dashboard.
	GithubRepositoryID *int64 `json:"github_repository_id,omitempty"`
	// HighAvailability is [Experimental] Whether to enable high availability for the project.
	HighAvailability *bool `json:"high_availability,omitempty"`
	// KpsEnabled is this field is deprecated and is ignored in this request.
	KpsEnabled *bool `json:"kps_enabled,omitempty"`
	// Name is name of your project.
	Name string `json:"name"`
	// OrganizationID is deprecated: Use `organization_slug` instead.
	OrganizationID *string `json:"organization_id,omitempty"`
	// OrganizationSlug is organization slug.
	OrganizationSlug string `json:"organization_slug"`
	// Plan is subscription Plan is now set on organization level and is ignored in this request.
	Plan *string `json:"plan,omitempty"`
	// PostgresEngine corresponds to the "postgres_engine" API field.
	PostgresEngine json.RawMessage `json:"postgres_engine,omitempty"`
	// Region is region you want your server to reside in. Use region_selection instead.
	Region *string `json:"region,omitempty"`
	// RegionSelection is region selection. Only one of region or region_selection can be specified.
	RegionSelection *CreateProjectBodyRegionSelection `json:"region_selection,omitempty"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel json.RawMessage `json:"release_channel,omitempty"`
	// TemplateURL is template URL used to create the project from the CLI.
	TemplateURL *string `json:"template_url,omitempty"`
}

// CreateProjectBodyRegionSelection represents the CreateProjectBody.region_selection payload in the Supabase Management API.
type CreateProjectBodyRegionSelection struct {
	// Code is the Smart Region Group's code. The codes supported are not a stable API, and should be retrieved from the /available-regions endpoint.
	Code *string `json:"code,omitempty"`
	// Type corresponds to the "type" API field.
	Type *string `json:"type,omitempty"`
}

// CreateProjectClaimTokenResponse represents the CreateProjectClaimTokenResponse_Output payload in the Supabase Management API.
type CreateProjectClaimTokenResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at"`
	// Token corresponds to the "token" API field.
	Token Secret `json:"token"`
	// TokenAlias corresponds to the "token_alias" API field.
	TokenAlias string `json:"token_alias"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CreateProjectClaimTokenResponse while preserving unknown fields in Extra.
func (x *CreateProjectClaimTokenResponse) UnmarshalJSON(data []byte) error {
	type alias CreateProjectClaimTokenResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = CreateProjectClaimTokenResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes CreateProjectClaimTokenResponse merged with any unknown fields preserved in Extra.
func (x CreateProjectClaimTokenResponse) MarshalJSON() ([]byte, error) {
	type alias CreateProjectClaimTokenResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// CreateProviderBody represents the CreateProviderBody payload in the Supabase Management API.
type CreateProviderBody struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *CreateProviderBodyAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope is when `true`, the provider's SAML ACS URL and entity ID are scoped to its own provider ID instead of the ones shared by all SAML providers in the project. The same signing key is still used. This cannot be changed once the provider is created.
	DedicatedScope *bool `json:"dedicated_scope,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []string `json:"domains,omitempty"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL *string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML *string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat *string `json:"name_id_format,omitempty"`
	// Type is what type of provider will be created.
	Type string `json:"type"`
}

// CreateProviderBodyAttributeMapping represents the CreateProviderBody.attribute_mapping payload in the Supabase Management API.
type CreateProviderBodyAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]CreateProviderBodyAttributeMappingKeysValue `json:"keys"`
}

// CreateProviderBodyAttributeMappingKeysValue represents the CreateProviderBodyAttributeMapping.keysValue payload in the Supabase Management API.
type CreateProviderBodyAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array *bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}

// CreateProviderResponse represents the CreateProviderResponse_Output payload in the Supabase Management API.
type CreateProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []CreateProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *CreateProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CreateProviderResponse while preserving unknown fields in Extra.
func (x *CreateProviderResponse) UnmarshalJSON(data []byte) error {
	type alias CreateProviderResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = CreateProviderResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes CreateProviderResponse merged with any unknown fields preserved in Extra.
func (x CreateProviderResponse) MarshalJSON() ([]byte, error) {
	type alias CreateProviderResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// CreateProviderResponseDomainsItem represents the CreateProviderResponse.domainsItem payload in the Supabase Management API.
type CreateProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// CreateProviderResponseSAML represents the CreateProviderResponse.saml payload in the Supabase Management API.
type CreateProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *CreateProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}

// CreateProviderResponseSAMLAttributeMapping represents the CreateProviderResponseSAML.attribute_mapping payload in the Supabase Management API.
type CreateProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]CreateProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}

// CreateProviderResponseSAMLAttributeMappingKeysValue represents the CreateProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.
type CreateProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}

// CreateRoleBody represents the CreateRoleBody payload in the Supabase Management API.
type CreateRoleBody struct {
	// ReadOnly corresponds to the "read_only" API field.
	ReadOnly bool `json:"read_only"`
}

// CreateRoleResponse represents the CreateRoleResponse_Output payload in the Supabase Management API.
type CreateRoleResponse struct {
	// Password corresponds to the "password" API field.
	Password Secret `json:"password"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
	// TTLSeconds corresponds to the "ttl_seconds" API field.
	TTLSeconds int64 `json:"ttl_seconds"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes CreateRoleResponse while preserving unknown fields in Extra.
func (x *CreateRoleResponse) UnmarshalJSON(data []byte) error {
	type alias CreateRoleResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = CreateRoleResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes CreateRoleResponse merged with any unknown fields preserved in Extra.
func (x CreateRoleResponse) MarshalJSON() ([]byte, error) {
	type alias CreateRoleResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// CreateSigningKeyBody represents the CreateSigningKeyBody payload in the Supabase Management API.
type CreateSigningKeyBody struct {
	// Algorithm corresponds to the "algorithm" API field.
	Algorithm string `json:"algorithm"`
	// PrivateJWK corresponds to the "private_jwk" API field.
	PrivateJWK *CreateSigningKeyBodyPrivateJWK `json:"private_jwk,omitempty"`
	// Status corresponds to the "status" API field.
	Status *string `json:"status,omitempty"`
}

// CreateSigningKeyBodyPrivateJWK represents the CreateSigningKeyBody.private_jwk payload in the Supabase Management API.
type CreateSigningKeyBodyPrivateJWK struct {
	// Alg corresponds to the "alg" API field.
	Alg *string `json:"alg,omitempty"`
	// D corresponds to the "d" API field.
	D *string `json:"d,omitempty"`
	// Dp corresponds to the "dp" API field.
	Dp *string `json:"dp,omitempty"`
	// Dq corresponds to the "dq" API field.
	Dq *string `json:"dq,omitempty"`
	// E corresponds to the "e" API field.
	E *string `json:"e,omitempty"`
	// Ext corresponds to the "ext" API field.
	Ext *bool `json:"ext,omitempty"`
	// KeyOps corresponds to the "key_ops" API field.
	KeyOps []string `json:"key_ops,omitempty"`
	// Kid corresponds to the "kid" API field.
	Kid *string `json:"kid,omitempty"`
	// Kty corresponds to the "kty" API field.
	Kty *string `json:"kty,omitempty"`
	// N corresponds to the "n" API field.
	N *string `json:"n,omitempty"`
	// P corresponds to the "p" API field.
	P *string `json:"p,omitempty"`
	// Q corresponds to the "q" API field.
	Q *string `json:"q,omitempty"`
	// Qi corresponds to the "qi" API field.
	Qi *string `json:"qi,omitempty"`
	// Use corresponds to the "use" API field.
	Use *string `json:"use,omitempty"`
	// Crv corresponds to the "crv" API field.
	Crv *string `json:"crv,omitempty"`
	// X corresponds to the "x" API field.
	X *string `json:"x,omitempty"`
	// Y corresponds to the "y" API field.
	Y *string `json:"y,omitempty"`
	// K corresponds to the "k" API field.
	K *string `json:"k,omitempty"`
}

// CreateThirdPartyAuthBody represents the CreateThirdPartyAuthBody payload in the Supabase Management API.
type CreateThirdPartyAuthBody struct {
	// CustomJWKS is deprecated: has no effect. Signing keys are only resolved from `jwks_url` or `oidc_issuer_url`.
	CustomJWKS json.RawMessage `json:"custom_jwks,omitempty"`
	// JWKSURL corresponds to the "jwks_url" API field.
	JWKSURL *string `json:"jwks_url,omitempty"`
	// OIDCIssuerURL corresponds to the "oidc_issuer_url" API field.
	OIDCIssuerURL *string `json:"oidc_issuer_url,omitempty"`
}

// DatabaseUpgradeStatusResponse represents the DatabaseUpgradeStatusResponse_Output payload in the Supabase Management API.
type DatabaseUpgradeStatusResponse struct {
	// DatabaseUpgradeStatus corresponds to the "databaseUpgradeStatus" API field.
	DatabaseUpgradeStatus *DatabaseUpgradeStatusResponseDatabaseUpgradeStatus `json:"databaseUpgradeStatus,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DatabaseUpgradeStatusResponse while preserving unknown fields in Extra.
func (x *DatabaseUpgradeStatusResponse) UnmarshalJSON(data []byte) error {
	type alias DatabaseUpgradeStatusResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = DatabaseUpgradeStatusResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes DatabaseUpgradeStatusResponse merged with any unknown fields preserved in Extra.
func (x DatabaseUpgradeStatusResponse) MarshalJSON() ([]byte, error) {
	type alias DatabaseUpgradeStatusResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// DatabaseUpgradeStatusResponseDatabaseUpgradeStatus represents the DatabaseUpgradeStatusResponse.databaseUpgradeStatus payload in the Supabase Management API.
type DatabaseUpgradeStatusResponseDatabaseUpgradeStatus struct {
	// Error corresponds to the "error" API field.
	Error string `json:"error,omitempty"`
	// InitiatedAt corresponds to the "initiated_at" API field.
	InitiatedAt string `json:"initiated_at"`
	// LatestStatusAt corresponds to the "latest_status_at" API field.
	LatestStatusAt string `json:"latest_status_at"`
	// Progress corresponds to the "progress" API field.
	Progress string `json:"progress,omitempty"`
	// Status corresponds to the "status" API field.
	Status float64 `json:"status"`
	// TargetVersion corresponds to the "target_version" API field.
	TargetVersion string `json:"target_version"`
}

// DeleteProviderResponse represents the DeleteProviderResponse_Output payload in the Supabase Management API.
type DeleteProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []DeleteProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *DeleteProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DeleteProviderResponse while preserving unknown fields in Extra.
func (x *DeleteProviderResponse) UnmarshalJSON(data []byte) error {
	type alias DeleteProviderResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = DeleteProviderResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes DeleteProviderResponse merged with any unknown fields preserved in Extra.
func (x DeleteProviderResponse) MarshalJSON() ([]byte, error) {
	type alias DeleteProviderResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// DeleteProviderResponseDomainsItem represents the DeleteProviderResponse.domainsItem payload in the Supabase Management API.
type DeleteProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// DeleteProviderResponseSAML represents the DeleteProviderResponse.saml payload in the Supabase Management API.
type DeleteProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *DeleteProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}

// DeleteProviderResponseSAMLAttributeMapping represents the DeleteProviderResponseSAML.attribute_mapping payload in the Supabase Management API.
type DeleteProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]DeleteProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}

// DeleteProviderResponseSAMLAttributeMappingKeysValue represents the DeleteProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.
type DeleteProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}

// DeleteRolesResponse represents the DeleteRolesResponse_Output payload in the Supabase Management API.
type DeleteRolesResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DeleteRolesResponse while preserving unknown fields in Extra.
func (x *DeleteRolesResponse) UnmarshalJSON(data []byte) error {
	type alias DeleteRolesResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = DeleteRolesResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes DeleteRolesResponse merged with any unknown fields preserved in Extra.
func (x DeleteRolesResponse) MarshalJSON() ([]byte, error) {
	type alias DeleteRolesResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// DeployFunctionResponse represents the DeployFunctionResponse_Output payload in the Supabase Management API.
type DeployFunctionResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at,omitempty"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at,omitempty"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DeployFunctionResponse while preserving unknown fields in Extra.
func (x *DeployFunctionResponse) UnmarshalJSON(data []byte) error {
	type alias DeployFunctionResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = DeployFunctionResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes DeployFunctionResponse merged with any unknown fields preserved in Extra.
func (x DeployFunctionResponse) MarshalJSON() ([]byte, error) {
	type alias DeployFunctionResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// DiskAutoscaleConfig represents the DiskAutoscaleConfig_Output payload in the Supabase Management API.
type DiskAutoscaleConfig struct {
	// GrowthPercent is growth percentage for disk autoscaling.
	GrowthPercent int64 `json:"growth_percent,omitempty"`
	// MaxSizeGB is maximum limit the disk size will grow to in GB.
	MaxSizeGB int64 `json:"max_size_gb,omitempty"`
	// MinIncrementGB is minimum increment size for disk autoscaling in GB.
	MinIncrementGB int64 `json:"min_increment_gb,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DiskAutoscaleConfig while preserving unknown fields in Extra.
func (x *DiskAutoscaleConfig) UnmarshalJSON(data []byte) error {
	type alias DiskAutoscaleConfig
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = DiskAutoscaleConfig(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes DiskAutoscaleConfig merged with any unknown fields preserved in Extra.
func (x DiskAutoscaleConfig) MarshalJSON() ([]byte, error) {
	type alias DiskAutoscaleConfig
	return marshalWithExtra(alias(x), x.Extra)
}

// DiskRequestBody represents the DiskRequestBody payload in the Supabase Management API.
type DiskRequestBody struct {
	// Attributes corresponds to the "attributes" API field.
	Attributes DiskRequestBodyAttributes `json:"attributes"`
}

// DiskRequestBodyAttributes represents the DiskRequestBody.attributes payload in the Supabase Management API.
type DiskRequestBodyAttributes struct {
	// IOPS corresponds to the "iops" API field.
	IOPS *int64 `json:"iops,omitempty"`
	// SizeGB corresponds to the "size_gb" API field.
	SizeGB *int64 `json:"size_gb,omitempty"`
	// ThroughputMibps corresponds to the "throughput_mibps" API field.
	ThroughputMibps *int64 `json:"throughput_mibps,omitempty"`
	// Type corresponds to the "type" API field.
	Type *string `json:"type,omitempty"`
}

// DiskResponse represents the DiskResponse_Output payload in the Supabase Management API.
type DiskResponse struct {
	// Attributes corresponds to the "attributes" API field.
	Attributes DiskResponseAttributes `json:"attributes"`
	// LastModifiedAt corresponds to the "last_modified_at" API field.
	LastModifiedAt string `json:"last_modified_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DiskResponse while preserving unknown fields in Extra.
func (x *DiskResponse) UnmarshalJSON(data []byte) error {
	type alias DiskResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = DiskResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes DiskResponse merged with any unknown fields preserved in Extra.
func (x DiskResponse) MarshalJSON() ([]byte, error) {
	type alias DiskResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// DiskResponseAttributes represents the DiskResponse.attributes payload in the Supabase Management API.
type DiskResponseAttributes struct {
	// IOPS corresponds to the "iops" API field.
	IOPS int64 `json:"iops,omitempty"`
	// SizeGB corresponds to the "size_gb" API field.
	SizeGB int64 `json:"size_gb,omitempty"`
	// ThroughputMibps corresponds to the "throughput_mibps" API field.
	ThroughputMibps int64 `json:"throughput_mibps,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
}

// DiskUtilMetricsResponse represents the DiskUtilMetricsResponse_Output payload in the Supabase Management API.
type DiskUtilMetricsResponse struct {
	// Metrics corresponds to the "metrics" API field.
	Metrics DiskUtilMetricsResponseMetrics `json:"metrics"`
	// Timestamp corresponds to the "timestamp" API field.
	Timestamp string `json:"timestamp"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes DiskUtilMetricsResponse while preserving unknown fields in Extra.
func (x *DiskUtilMetricsResponse) UnmarshalJSON(data []byte) error {
	type alias DiskUtilMetricsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = DiskUtilMetricsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes DiskUtilMetricsResponse merged with any unknown fields preserved in Extra.
func (x DiskUtilMetricsResponse) MarshalJSON() ([]byte, error) {
	type alias DiskUtilMetricsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// DiskUtilMetricsResponseMetrics represents the DiskUtilMetricsResponse.metrics payload in the Supabase Management API.
type DiskUtilMetricsResponseMetrics struct {
	// FsAvailBytes corresponds to the "fs_avail_bytes" API field.
	FsAvailBytes float64 `json:"fs_avail_bytes"`
	// FsSizeBytes corresponds to the "fs_size_bytes" API field.
	FsSizeBytes float64 `json:"fs_size_bytes"`
	// FsUsedBytes corresponds to the "fs_used_bytes" API field.
	FsUsedBytes float64 `json:"fs_used_bytes"`
}

// FunctionDeployBody represents the FunctionDeployBody payload in the Supabase Management API.
type FunctionDeployBody struct {
	// File corresponds to the "file" API field.
	File []string `json:"file"`
	// Metadata corresponds to the "metadata" API field.
	Metadata FunctionDeployBodyMetadata `json:"metadata"`
}

// FunctionDeployBodyMetadata represents the FunctionDeployBody.metadata payload in the Supabase Management API.
type FunctionDeployBodyMetadata struct {
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath *string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// StaticPatterns corresponds to the "static_patterns" API field.
	StaticPatterns []string `json:"static_patterns,omitempty"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
}

// FunctionResponse represents the FunctionResponse_Output payload in the Supabase Management API.
type FunctionResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes FunctionResponse while preserving unknown fields in Extra.
func (x *FunctionResponse) UnmarshalJSON(data []byte) error {
	type alias FunctionResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = FunctionResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes FunctionResponse merged with any unknown fields preserved in Extra.
func (x FunctionResponse) MarshalJSON() ([]byte, error) {
	type alias FunctionResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// FunctionSlugResponse represents the FunctionSlugResponse_Output payload in the Supabase Management API.
type FunctionSlugResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt int64 `json:"created_at"`
	// EntrypointPath corresponds to the "entrypoint_path" API field.
	EntrypointPath string `json:"entrypoint_path,omitempty"`
	// EzbrSHA256 corresponds to the "ezbr_sha256" API field.
	EzbrSHA256 string `json:"ezbr_sha256,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// ImportMap corresponds to the "import_map" API field.
	ImportMap bool `json:"import_map,omitempty"`
	// ImportMapPath corresponds to the "import_map_path" API field.
	ImportMapPath string `json:"import_map_path,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug corresponds to the "slug" API field.
	Slug string `json:"slug"`
	// SourceSHA256 corresponds to the "source_sha256" API field.
	SourceSHA256 string `json:"source_sha256,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt int64 `json:"updated_at"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT bool `json:"verify_jwt,omitempty"`
	// Version corresponds to the "version" API field.
	Version int64 `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes FunctionSlugResponse while preserving unknown fields in Extra.
func (x *FunctionSlugResponse) UnmarshalJSON(data []byte) error {
	type alias FunctionSlugResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = FunctionSlugResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes FunctionSlugResponse merged with any unknown fields preserved in Extra.
func (x FunctionSlugResponse) MarshalJSON() ([]byte, error) {
	type alias FunctionSlugResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// GetMigrationResponse represents the V1GetMigrationResponse_Output payload in the Supabase Management API.
type GetMigrationResponse struct {
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by,omitempty"`
	// IdempotencyKey corresponds to the "idempotency_key" API field.
	IdempotencyKey string `json:"idempotency_key,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Rollback corresponds to the "rollback" API field.
	Rollback []string `json:"rollback,omitempty"`
	// Statements corresponds to the "statements" API field.
	Statements []string `json:"statements,omitempty"`
	// Version corresponds to the "version" API field.
	Version string `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes GetMigrationResponse while preserving unknown fields in Extra.
func (x *GetMigrationResponse) UnmarshalJSON(data []byte) error {
	type alias GetMigrationResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = GetMigrationResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes GetMigrationResponse merged with any unknown fields preserved in Extra.
func (x GetMigrationResponse) MarshalJSON() ([]byte, error) {
	type alias GetMigrationResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// GetProjectAvailableRestoreVersionsResponse represents the GetProjectAvailableRestoreVersionsResponse_Output payload in the Supabase Management API.
type GetProjectAvailableRestoreVersionsResponse struct {
	// AvailableVersions corresponds to the "available_versions" API field.
	AvailableVersions []GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem `json:"available_versions"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes GetProjectAvailableRestoreVersionsResponse while preserving unknown fields in Extra.
func (x *GetProjectAvailableRestoreVersionsResponse) UnmarshalJSON(data []byte) error {
	type alias GetProjectAvailableRestoreVersionsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = GetProjectAvailableRestoreVersionsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes GetProjectAvailableRestoreVersionsResponse merged with any unknown fields preserved in Extra.
func (x GetProjectAvailableRestoreVersionsResponse) MarshalJSON() ([]byte, error) {
	type alias GetProjectAvailableRestoreVersionsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem represents the GetProjectAvailableRestoreVersionsResponse.available_versionsItem payload in the Supabase Management API.
type GetProjectAvailableRestoreVersionsResponseAvailableVersionsItem struct {
	// PostgresEngine corresponds to the "postgres_engine" API field.
	PostgresEngine string `json:"postgres_engine"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel string `json:"release_channel"`
	// Version corresponds to the "version" API field.
	Version string `json:"version"`
}

// GetProjectDBMetadataResponse represents the GetProjectDbMetadataResponse_Output payload in the Supabase Management API.
type GetProjectDBMetadataResponse struct {
	// Databases corresponds to the "databases" API field.
	Databases []GetProjectDBMetadataResponseDatabasesItem `json:"databases"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes GetProjectDBMetadataResponse while preserving unknown fields in Extra.
func (x *GetProjectDBMetadataResponse) UnmarshalJSON(data []byte) error {
	type alias GetProjectDBMetadataResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = GetProjectDBMetadataResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes GetProjectDBMetadataResponse merged with any unknown fields preserved in Extra.
func (x GetProjectDBMetadataResponse) MarshalJSON() ([]byte, error) {
	type alias GetProjectDBMetadataResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// GetProjectDBMetadataResponseDatabasesItem represents the GetProjectDBMetadataResponse.databasesItem payload in the Supabase Management API.
type GetProjectDBMetadataResponseDatabasesItem struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Schemas corresponds to the "schemas" API field.
	Schemas []GetProjectDBMetadataResponseDatabasesItemSchemasItem `json:"schemas"`
}

// GetProjectDBMetadataResponseDatabasesItemSchemasItem represents the GetProjectDBMetadataResponseDatabasesItem.schemasItem payload in the Supabase Management API.
type GetProjectDBMetadataResponseDatabasesItemSchemasItem struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// GetProviderResponse represents the GetProviderResponse_Output payload in the Supabase Management API.
type GetProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []GetProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *GetProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes GetProviderResponse while preserving unknown fields in Extra.
func (x *GetProviderResponse) UnmarshalJSON(data []byte) error {
	type alias GetProviderResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = GetProviderResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes GetProviderResponse merged with any unknown fields preserved in Extra.
func (x GetProviderResponse) MarshalJSON() ([]byte, error) {
	type alias GetProviderResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// GetProviderResponseDomainsItem represents the GetProviderResponse.domainsItem payload in the Supabase Management API.
type GetProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// GetProviderResponseSAML represents the GetProviderResponse.saml payload in the Supabase Management API.
type GetProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *GetProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}

// GetProviderResponseSAMLAttributeMapping represents the GetProviderResponseSAML.attribute_mapping payload in the Supabase Management API.
type GetProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]GetProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}

// GetProviderResponseSAMLAttributeMappingKeysValue represents the GetProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.
type GetProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}

// GetUsageAPICountResponse represents the V1GetUsageApiCountResponse_Output payload in the Supabase Management API.
type GetUsageAPICountResponse struct {
	// Error corresponds to the "error" API field.
	Error *AnalyticsError `json:"error,omitempty"`
	// Result corresponds to the "result" API field.
	Result []GetUsageAPICountResponseResultItem `json:"result,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes GetUsageAPICountResponse while preserving unknown fields in Extra.
func (x *GetUsageAPICountResponse) UnmarshalJSON(data []byte) error {
	type alias GetUsageAPICountResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = GetUsageAPICountResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes GetUsageAPICountResponse merged with any unknown fields preserved in Extra.
func (x GetUsageAPICountResponse) MarshalJSON() ([]byte, error) {
	type alias GetUsageAPICountResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// GetUsageAPICountResponseResultItem represents the GetUsageAPICountResponse.resultItem payload in the Supabase Management API.
type GetUsageAPICountResponseResultItem struct {
	// Timestamp corresponds to the "timestamp" API field.
	Timestamp string `json:"timestamp"`
	// TotalAuthRequests corresponds to the "total_auth_requests" API field.
	TotalAuthRequests float64 `json:"total_auth_requests"`
	// TotalRealtimeRequests corresponds to the "total_realtime_requests" API field.
	TotalRealtimeRequests float64 `json:"total_realtime_requests"`
	// TotalRestRequests corresponds to the "total_rest_requests" API field.
	TotalRestRequests float64 `json:"total_rest_requests"`
	// TotalStorageRequests corresponds to the "total_storage_requests" API field.
	TotalStorageRequests float64 `json:"total_storage_requests"`
}

// GetUsageAPIRequestsCountResponse represents the V1GetUsageApiRequestsCountResponse_Output payload in the Supabase Management API.
type GetUsageAPIRequestsCountResponse struct {
	// Error corresponds to the "error" API field.
	Error *AnalyticsError `json:"error,omitempty"`
	// Result corresponds to the "result" API field.
	Result []GetUsageAPIRequestsCountResponseResultItem `json:"result,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes GetUsageAPIRequestsCountResponse while preserving unknown fields in Extra.
func (x *GetUsageAPIRequestsCountResponse) UnmarshalJSON(data []byte) error {
	type alias GetUsageAPIRequestsCountResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = GetUsageAPIRequestsCountResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes GetUsageAPIRequestsCountResponse merged with any unknown fields preserved in Extra.
func (x GetUsageAPIRequestsCountResponse) MarshalJSON() ([]byte, error) {
	type alias GetUsageAPIRequestsCountResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// GetUsageAPIRequestsCountResponseResultItem represents the GetUsageAPIRequestsCountResponse.resultItem payload in the Supabase Management API.
type GetUsageAPIRequestsCountResponseResultItem struct {
	// Count corresponds to the "count" API field.
	Count float64 `json:"count"`
}

// InviteExternalUserJITAccessBody represents the InviteExternalUserJitAccessBody payload in the Supabase Management API.
type InviteExternalUserJITAccessBody struct {
	// Email corresponds to the "email" API field.
	Email string `json:"email"`
	// Roles corresponds to the "roles" API field.
	Roles []InviteExternalUserJITAccessBodyRolesItem `json:"roles"`
}

// InviteExternalUserJITAccessBodyRolesItem represents the InviteExternalUserJITAccessBody.rolesItem payload in the Supabase Management API.
type InviteExternalUserJITAccessBodyRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *InviteExternalUserJITAccessBodyRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly *bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt *float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}

// InviteExternalUserJITAccessBodyRolesItemAllowedNetworks represents the InviteExternalUserJITAccessBodyRolesItem.allowed_networks payload in the Supabase Management API.
type InviteExternalUserJITAccessBodyRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}

// InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem represents the InviteExternalUserJITAccessBodyRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.
type InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item represents the InviteExternalUserJITAccessBodyRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.
type InviteExternalUserJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// InviteExternalUserJITResponse represents the InviteExternalUserJitResponse_Output payload in the Supabase Management API.
type InviteExternalUserJITResponse struct {
	// Email corresponds to the "email" API field.
	Email string `json:"email"`
	// InviteID corresponds to the "invite_id" API field.
	InviteID string `json:"invite_id"`
	// UserRoles corresponds to the "user_roles" API field.
	UserRoles []InviteExternalUserJITResponseUserRolesItem `json:"user_roles"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes InviteExternalUserJITResponse while preserving unknown fields in Extra.
func (x *InviteExternalUserJITResponse) UnmarshalJSON(data []byte) error {
	type alias InviteExternalUserJITResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = InviteExternalUserJITResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes InviteExternalUserJITResponse merged with any unknown fields preserved in Extra.
func (x InviteExternalUserJITResponse) MarshalJSON() ([]byte, error) {
	type alias InviteExternalUserJITResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// InviteExternalUserJITResponseUserRolesItem represents the InviteExternalUserJITResponse.user_rolesItem payload in the Supabase Management API.
type InviteExternalUserJITResponseUserRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *InviteExternalUserJITResponseUserRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}

// InviteExternalUserJITResponseUserRolesItemAllowedNetworks represents the InviteExternalUserJITResponseUserRolesItem.allowed_networks payload in the Supabase Management API.
type InviteExternalUserJITResponseUserRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}

// InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem represents the InviteExternalUserJITResponseUserRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.
type InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item represents the InviteExternalUserJITResponseUserRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.
type InviteExternalUserJITResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// JITAccessRequestRequest represents the JitAccessRequestRequest payload in the Supabase Management API.
type JITAccessRequestRequest struct {
	// State corresponds to the "state" API field.
	State string `json:"state"`
}

// JITAccessResponse represents the JitAccessResponse_Output payload in the Supabase Management API.
type JITAccessResponse struct {
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id,omitempty"`
	// UserRoles corresponds to the "user_roles" API field.
	UserRoles []JITAccessResponseUserRolesItem `json:"user_roles"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes JITAccessResponse while preserving unknown fields in Extra.
func (x *JITAccessResponse) UnmarshalJSON(data []byte) error {
	type alias JITAccessResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = JITAccessResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes JITAccessResponse merged with any unknown fields preserved in Extra.
func (x JITAccessResponse) MarshalJSON() ([]byte, error) {
	type alias JITAccessResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// JITAccessResponseUserRolesItem represents the JITAccessResponse.user_rolesItem payload in the Supabase Management API.
type JITAccessResponseUserRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *JITAccessResponseUserRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}

// JITAccessResponseUserRolesItemAllowedNetworks represents the JITAccessResponseUserRolesItem.allowed_networks payload in the Supabase Management API.
type JITAccessResponseUserRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}

// JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem represents the JITAccessResponseUserRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.
type JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item represents the JITAccessResponseUserRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.
type JITAccessResponseUserRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// JITAuthorizeAccessResponse represents the JitAuthorizeAccessResponse_Output payload in the Supabase Management API.
type JITAuthorizeAccessResponse struct {
	// Act corresponds to the "act" API field.
	Act string `json:"act,omitempty"`
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id,omitempty"`
	// UserRole corresponds to the "user_role" API field.
	UserRole JITAuthorizeAccessResponseUserRole `json:"user_role"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes JITAuthorizeAccessResponse while preserving unknown fields in Extra.
func (x *JITAuthorizeAccessResponse) UnmarshalJSON(data []byte) error {
	type alias JITAuthorizeAccessResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = JITAuthorizeAccessResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes JITAuthorizeAccessResponse merged with any unknown fields preserved in Extra.
func (x JITAuthorizeAccessResponse) MarshalJSON() ([]byte, error) {
	type alias JITAuthorizeAccessResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// JITAuthorizeAccessResponseUserRole represents the JITAuthorizeAccessResponse.user_role payload in the Supabase Management API.
type JITAuthorizeAccessResponseUserRole struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *JITAuthorizeAccessResponseUserRoleAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}

// JITAuthorizeAccessResponseUserRoleAllowedNetworks represents the JITAuthorizeAccessResponseUserRole.allowed_networks payload in the Supabase Management API.
type JITAuthorizeAccessResponseUserRoleAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}

// JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem represents the JITAuthorizeAccessResponseUserRoleAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.
type JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item represents the JITAuthorizeAccessResponseUserRoleAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.
type JITAuthorizeAccessResponseUserRoleAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// JITListAccessResponse represents the JitListAccessResponse_Output payload in the Supabase Management API.
type JITListAccessResponse struct {
	// Items corresponds to the "items" API field.
	Items []JITListAccessResponseItemsItem `json:"items"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes JITListAccessResponse while preserving unknown fields in Extra.
func (x *JITListAccessResponse) UnmarshalJSON(data []byte) error {
	type alias JITListAccessResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = JITListAccessResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes JITListAccessResponse merged with any unknown fields preserved in Extra.
func (x JITListAccessResponse) MarshalJSON() ([]byte, error) {
	type alias JITListAccessResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// JITListAccessResponseItemsItem represents the JITListAccessResponse.itemsItem payload in the Supabase Management API.
type JITListAccessResponseItemsItem struct {
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at,omitempty"`
	// InviteID corresponds to the "invite_id" API field.
	InviteID string `json:"invite_id,omitempty"`
	// PrimaryEmail corresponds to the "primary_email" API field.
	PrimaryEmail string `json:"primary_email,omitempty"`
	// UserID corresponds to the "user_id" API field.
	UserID json.RawMessage `json:"user_id,omitempty"`
	// UserRoles corresponds to the "user_roles" API field.
	UserRoles []JITListAccessResponseItemsItemUserRolesItem `json:"user_roles,omitempty"`
}

// JITListAccessResponseItemsItemUserRolesItem represents the JITListAccessResponseItemsItem.user_rolesItem payload in the Supabase Management API.
type JITListAccessResponseItemsItemUserRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *JITListAccessResponseItemsItemUserRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}

// JITListAccessResponseItemsItemUserRolesItemAllowedNetworks represents the JITListAccessResponseItemsItemUserRolesItem.allowed_networks payload in the Supabase Management API.
type JITListAccessResponseItemsItemUserRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}

// JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem represents the JITListAccessResponseItemsItemUserRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.
type JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item represents the JITListAccessResponseItemsItemUserRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.
type JITListAccessResponseItemsItemUserRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// LegacyAPIKeysResponse represents the LegacyApiKeysResponse_Output payload in the Supabase Management API.
type LegacyAPIKeysResponse struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes LegacyAPIKeysResponse while preserving unknown fields in Extra.
func (x *LegacyAPIKeysResponse) UnmarshalJSON(data []byte) error {
	type alias LegacyAPIKeysResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = LegacyAPIKeysResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes LegacyAPIKeysResponse merged with any unknown fields preserved in Extra.
func (x LegacyAPIKeysResponse) MarshalJSON() ([]byte, error) {
	type alias LegacyAPIKeysResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ListEntitlementsResponse represents the V1ListEntitlementsResponse_Output payload in the Supabase Management API.
type ListEntitlementsResponse struct {
	// Entitlements corresponds to the "entitlements" API field.
	Entitlements []ListEntitlementsResponseEntitlementsItem `json:"entitlements"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ListEntitlementsResponse while preserving unknown fields in Extra.
func (x *ListEntitlementsResponse) UnmarshalJSON(data []byte) error {
	type alias ListEntitlementsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ListEntitlementsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ListEntitlementsResponse merged with any unknown fields preserved in Extra.
func (x ListEntitlementsResponse) MarshalJSON() ([]byte, error) {
	type alias ListEntitlementsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ListEntitlementsResponseEntitlementsItem represents the ListEntitlementsResponse.entitlementsItem payload in the Supabase Management API.
type ListEntitlementsResponseEntitlementsItem struct {
	// Config corresponds to the "config" API field.
	Config ListEntitlementsResponseEntitlementsItemConfig `json:"config"`
	// Feature corresponds to the "feature" API field.
	Feature ListEntitlementsResponseEntitlementsItemFeature `json:"feature"`
	// HasAccess corresponds to the "hasAccess" API field.
	HasAccess bool `json:"hasAccess"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// ListEntitlementsResponseEntitlementsItemConfig represents the ListEntitlementsResponseEntitlementsItem.config payload in the Supabase Management API.
type ListEntitlementsResponseEntitlementsItemConfig struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled,omitempty"`
	// Unit corresponds to the "unit" API field.
	Unit string `json:"unit,omitempty"`
	// Unlimited corresponds to the "unlimited" API field.
	Unlimited bool `json:"unlimited,omitempty"`
	// Value corresponds to the "value" API field.
	Value float64 `json:"value,omitempty"`
	// Set corresponds to the "set" API field.
	Set []string `json:"set,omitempty"`
}

// ListEntitlementsResponseEntitlementsItemFeature represents the ListEntitlementsResponseEntitlementsItem.feature payload in the Supabase Management API.
type ListEntitlementsResponseEntitlementsItemFeature struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// ListProjectAddonsResponse represents the ListProjectAddonsResponse_Output payload in the Supabase Management API.
type ListProjectAddonsResponse struct {
	// AvailableAddons corresponds to the "available_addons" API field.
	AvailableAddons []ListProjectAddonsResponseAvailableAddonsItem `json:"available_addons"`
	// SelectedAddons corresponds to the "selected_addons" API field.
	SelectedAddons []ListProjectAddonsResponseSelectedAddonsItem `json:"selected_addons"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ListProjectAddonsResponse while preserving unknown fields in Extra.
func (x *ListProjectAddonsResponse) UnmarshalJSON(data []byte) error {
	type alias ListProjectAddonsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ListProjectAddonsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ListProjectAddonsResponse merged with any unknown fields preserved in Extra.
func (x ListProjectAddonsResponse) MarshalJSON() ([]byte, error) {
	type alias ListProjectAddonsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ListProjectAddonsResponseAvailableAddonsItem represents the ListProjectAddonsResponse.available_addonsItem payload in the Supabase Management API.
type ListProjectAddonsResponseAvailableAddonsItem struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// Variants corresponds to the "variants" API field.
	Variants []ListProjectAddonsResponseAvailableAddonsItemVariantsItem `json:"variants"`
}

// ListProjectAddonsResponseAvailableAddonsItemVariantsItem represents the ListProjectAddonsResponseAvailableAddonsItem.variantsItem payload in the Supabase Management API.
type ListProjectAddonsResponseAvailableAddonsItemVariantsItem struct {
	// ID corresponds to the "id" API field.
	ID json.RawMessage `json:"id"`
	// Meta corresponds to the "meta" API field.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Price corresponds to the "price" API field.
	Price ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice `json:"price"`
}

// ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice represents the ListProjectAddonsResponseAvailableAddonsItemVariantsItem.price payload in the Supabase Management API.
type ListProjectAddonsResponseAvailableAddonsItemVariantsItemPrice struct {
	// Amount corresponds to the "amount" API field.
	Amount float64 `json:"amount"`
	// Description corresponds to the "description" API field.
	Description string `json:"description"`
	// Interval corresponds to the "interval" API field.
	Interval string `json:"interval"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// ListProjectAddonsResponseSelectedAddonsItem represents the ListProjectAddonsResponse.selected_addonsItem payload in the Supabase Management API.
type ListProjectAddonsResponseSelectedAddonsItem struct {
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// Variant corresponds to the "variant" API field.
	Variant ListProjectAddonsResponseSelectedAddonsItemVariant `json:"variant"`
}

// ListProjectAddonsResponseSelectedAddonsItemVariant represents the ListProjectAddonsResponseSelectedAddonsItem.variant payload in the Supabase Management API.
type ListProjectAddonsResponseSelectedAddonsItemVariant struct {
	// ID corresponds to the "id" API field.
	ID json.RawMessage `json:"id"`
	// Meta corresponds to the "meta" API field.
	Meta json.RawMessage `json:"meta,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Price corresponds to the "price" API field.
	Price ListProjectAddonsResponseSelectedAddonsItemVariantPrice `json:"price"`
}

// ListProjectAddonsResponseSelectedAddonsItemVariantPrice represents the ListProjectAddonsResponseSelectedAddonsItemVariant.price payload in the Supabase Management API.
type ListProjectAddonsResponseSelectedAddonsItemVariantPrice struct {
	// Amount corresponds to the "amount" API field.
	Amount float64 `json:"amount"`
	// Description corresponds to the "description" API field.
	Description string `json:"description"`
	// Interval corresponds to the "interval" API field.
	Interval string `json:"interval"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// ListProvidersResponse represents the ListProvidersResponse_Output payload in the Supabase Management API.
type ListProvidersResponse struct {
	// Items corresponds to the "items" API field.
	Items []ListProvidersResponseItemsItem `json:"items"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ListProvidersResponse while preserving unknown fields in Extra.
func (x *ListProvidersResponse) UnmarshalJSON(data []byte) error {
	type alias ListProvidersResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ListProvidersResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ListProvidersResponse merged with any unknown fields preserved in Extra.
func (x ListProvidersResponse) MarshalJSON() ([]byte, error) {
	type alias ListProvidersResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ListProvidersResponseItemsItem represents the ListProvidersResponse.itemsItem payload in the Supabase Management API.
type ListProvidersResponseItemsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []ListProvidersResponseItemsItemDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *ListProvidersResponseItemsItemSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// ListProvidersResponseItemsItemDomainsItem represents the ListProvidersResponseItemsItem.domainsItem payload in the Supabase Management API.
type ListProvidersResponseItemsItemDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// ListProvidersResponseItemsItemSAML represents the ListProvidersResponseItemsItem.saml payload in the Supabase Management API.
type ListProvidersResponseItemsItemSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *ListProvidersResponseItemsItemSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// DedicatedScope corresponds to the "dedicated_scope" API field.
	DedicatedScope bool `json:"dedicated_scope,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}

// ListProvidersResponseItemsItemSAMLAttributeMapping represents the ListProvidersResponseItemsItemSAML.attribute_mapping payload in the Supabase Management API.
type ListProvidersResponseItemsItemSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue `json:"keys"`
}

// ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue represents the ListProvidersResponseItemsItemSAMLAttributeMapping.keysValue payload in the Supabase Management API.
type ListProvidersResponseItemsItemSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}

// Migration represents the V1ListMigrationsResponse_Output payload in the Supabase Management API.
type Migration struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Version corresponds to the "version" API field.
	Version string `json:"version"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes Migration while preserving unknown fields in Extra.
func (x *Migration) UnmarshalJSON(data []byte) error {
	type alias Migration
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = Migration(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes Migration merged with any unknown fields preserved in Extra.
func (x Migration) MarshalJSON() ([]byte, error) {
	type alias Migration
	return marshalWithExtra(alias(x), x.Extra)
}

// NetworkBanResponse represents the NetworkBanResponse_Output payload in the Supabase Management API.
type NetworkBanResponse struct {
	// BannedIpv4Addresses corresponds to the "banned_ipv4_addresses" API field.
	BannedIpv4Addresses []string `json:"banned_ipv4_addresses"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes NetworkBanResponse while preserving unknown fields in Extra.
func (x *NetworkBanResponse) UnmarshalJSON(data []byte) error {
	type alias NetworkBanResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = NetworkBanResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes NetworkBanResponse merged with any unknown fields preserved in Extra.
func (x NetworkBanResponse) MarshalJSON() ([]byte, error) {
	type alias NetworkBanResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// NetworkBanResponseEnriched represents the NetworkBanResponseEnriched_Output payload in the Supabase Management API.
type NetworkBanResponseEnriched struct {
	// BannedIpv4Addresses corresponds to the "banned_ipv4_addresses" API field.
	BannedIpv4Addresses []NetworkBanResponseEnrichedBannedIpv4AddressesItem `json:"banned_ipv4_addresses"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes NetworkBanResponseEnriched while preserving unknown fields in Extra.
func (x *NetworkBanResponseEnriched) UnmarshalJSON(data []byte) error {
	type alias NetworkBanResponseEnriched
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = NetworkBanResponseEnriched(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes NetworkBanResponseEnriched merged with any unknown fields preserved in Extra.
func (x NetworkBanResponseEnriched) MarshalJSON() ([]byte, error) {
	type alias NetworkBanResponseEnriched
	return marshalWithExtra(alias(x), x.Extra)
}

// NetworkBanResponseEnrichedBannedIpv4AddressesItem represents the NetworkBanResponseEnriched.banned_ipv4_addressesItem payload in the Supabase Management API.
type NetworkBanResponseEnrichedBannedIpv4AddressesItem struct {
	// BannedAddress corresponds to the "banned_address" API field.
	BannedAddress string `json:"banned_address"`
	// Identifier corresponds to the "identifier" API field.
	Identifier string `json:"identifier"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// NetworkRestrictionsPatchRequest represents the NetworkRestrictionsPatchRequest payload in the Supabase Management API.
type NetworkRestrictionsPatchRequest struct {
	// Add corresponds to the "add" API field.
	Add *NetworkRestrictionsPatchRequestAdd `json:"add,omitempty"`
	// Remove corresponds to the "remove" API field.
	Remove *NetworkRestrictionsPatchRequestRemove `json:"remove,omitempty"`
}

// NetworkRestrictionsPatchRequestAdd represents the NetworkRestrictionsPatchRequest.add payload in the Supabase Management API.
type NetworkRestrictionsPatchRequestAdd struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}

// NetworkRestrictionsPatchRequestRemove represents the NetworkRestrictionsPatchRequest.remove payload in the Supabase Management API.
type NetworkRestrictionsPatchRequestRemove struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}

// NetworkRestrictionsRequest represents the NetworkRestrictionsRequest payload in the Supabase Management API.
type NetworkRestrictionsRequest struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}

// NetworkRestrictionsResponse represents the NetworkRestrictionsResponse_Output payload in the Supabase Management API.
type NetworkRestrictionsResponse struct {
	// AppliedAt corresponds to the "applied_at" API field.
	AppliedAt string `json:"applied_at,omitempty"`
	// Config is at any given point in time, this is the config that the user has requested be applied to their project. The `status` field indicates if it has been applied to the project, or is pending. When an updated config is received, the applied config is moved to `old_config`.
	Config NetworkRestrictionsResponseConfig `json:"config"`
	// Entitlement corresponds to the "entitlement" API field.
	Entitlement string `json:"entitlement"`
	// OldConfig is populated when a new config has been received, but not registered as successfully applied to a project.
	OldConfig *NetworkRestrictionsResponseOldConfig `json:"old_config,omitempty"`
	// PendingConfig is present when a change that was never applied is waiting for review. `config` is the list the project enforces. Apply or reject the change with `POST /v1/projects/{ref}/network-restrictions/review`; submitting a new config also replaces it.
	PendingConfig *NetworkRestrictionsResponsePendingConfig `json:"pending_config,omitempty"`
	// PendingRequestedAt is when the change in `pending_config` was requested. Send it as `requested_at` to the review endpoint.
	PendingRequestedAt string `json:"pending_requested_at,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes NetworkRestrictionsResponse while preserving unknown fields in Extra.
func (x *NetworkRestrictionsResponse) UnmarshalJSON(data []byte) error {
	type alias NetworkRestrictionsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = NetworkRestrictionsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes NetworkRestrictionsResponse merged with any unknown fields preserved in Extra.
func (x NetworkRestrictionsResponse) MarshalJSON() ([]byte, error) {
	type alias NetworkRestrictionsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// NetworkRestrictionsResponseConfig represents the NetworkRestrictionsResponse.config payload in the Supabase Management API.
type NetworkRestrictionsResponseConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}

// NetworkRestrictionsResponseOldConfig represents the NetworkRestrictionsResponse.old_config payload in the Supabase Management API.
type NetworkRestrictionsResponseOldConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}

// NetworkRestrictionsResponsePendingConfig represents the NetworkRestrictionsResponse.pending_config payload in the Supabase Management API.
type NetworkRestrictionsResponsePendingConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []string `json:"dbAllowedCidrs,omitempty"`
	// DBAllowedCIDRSV6 corresponds to the "dbAllowedCidrsV6" API field.
	DBAllowedCIDRSV6 []string `json:"dbAllowedCidrsV6,omitempty"`
}

// NetworkRestrictionsReviewRequest represents the NetworkRestrictionsReviewRequest payload in the Supabase Management API.
type NetworkRestrictionsReviewRequest struct {
	// Action is `apply` replaces the enforced list with the pending one and applies it. `reject` discards the pending one and keeps the enforced list.
	Action string `json:"action"`
	// RequestedAt is the `pending_requested_at` of the change being reviewed. Only that change is resolved: if another one has replaced it, the request gets a 409.
	RequestedAt string `json:"requested_at"`
}

// NetworkRestrictionsV2Response represents the NetworkRestrictionsV2Response_Output payload in the Supabase Management API.
type NetworkRestrictionsV2Response struct {
	// AppliedAt corresponds to the "applied_at" API field.
	AppliedAt string `json:"applied_at,omitempty"`
	// Config is at any given point in time, this is the config that the user has requested be applied to their project. The `status` field indicates if it has been applied to the project, or is pending. When an updated config is received, the applied config is moved to `old_config`.
	Config NetworkRestrictionsV2ResponseConfig `json:"config"`
	// Entitlement corresponds to the "entitlement" API field.
	Entitlement string `json:"entitlement"`
	// OldConfig is populated when a new config has been received, but not registered as successfully applied to a project.
	OldConfig *NetworkRestrictionsV2ResponseOldConfig `json:"old_config,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes NetworkRestrictionsV2Response while preserving unknown fields in Extra.
func (x *NetworkRestrictionsV2Response) UnmarshalJSON(data []byte) error {
	type alias NetworkRestrictionsV2Response
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = NetworkRestrictionsV2Response(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes NetworkRestrictionsV2Response merged with any unknown fields preserved in Extra.
func (x NetworkRestrictionsV2Response) MarshalJSON() ([]byte, error) {
	type alias NetworkRestrictionsV2Response
	return marshalWithExtra(alias(x), x.Extra)
}

// NetworkRestrictionsV2ResponseConfig represents the NetworkRestrictionsV2Response.config payload in the Supabase Management API.
type NetworkRestrictionsV2ResponseConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem `json:"dbAllowedCidrs,omitempty"`
}

// NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem represents the NetworkRestrictionsV2ResponseConfig.dbAllowedCidrsItem payload in the Supabase Management API.
type NetworkRestrictionsV2ResponseConfigDBAllowedCIDRSItem struct {
	// Address corresponds to the "address" API field.
	Address string `json:"address"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// NetworkRestrictionsV2ResponseOldConfig represents the NetworkRestrictionsV2Response.old_config payload in the Supabase Management API.
type NetworkRestrictionsV2ResponseOldConfig struct {
	// DBAllowedCIDRS corresponds to the "dbAllowedCidrs" API field.
	DBAllowedCIDRS []NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem `json:"dbAllowedCidrs,omitempty"`
}

// NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem represents the NetworkRestrictionsV2ResponseOldConfig.dbAllowedCidrsItem payload in the Supabase Management API.
type NetworkRestrictionsV2ResponseOldConfigDBAllowedCIDRSItem struct {
	// Address corresponds to the "address" API field.
	Address string `json:"address"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// OAUTHRevokeTokenBody represents the OAuthRevokeTokenBody payload in the Supabase Management API.
type OAUTHRevokeTokenBody struct {
	// ClientID corresponds to the "client_id" API field.
	ClientID string `json:"client_id"`
	// ClientSecret corresponds to the "client_secret" API field.
	ClientSecret Secret `json:"client_secret"`
	// RefreshToken corresponds to the "refresh_token" API field.
	RefreshToken Secret `json:"refresh_token"`
}

// OAUTHTokenBody represents the OAuthTokenBody payload in the Supabase Management API.
type OAUTHTokenBody struct {
	// Assertion is iDJAG assertion JWT for grant_type=urn:ietf:params:oauth:grant-type:jwt-bearer. Beta - available on Team and Enterprise plans only.
	Assertion *string `json:"assertion,omitempty"`
	// ClientID corresponds to the "client_id" API field.
	ClientID *string `json:"client_id,omitempty"`
	// ClientSecret corresponds to the "client_secret" API field.
	ClientSecret Secret `json:"client_secret,omitzero"`
	// Code corresponds to the "code" API field.
	Code *string `json:"code,omitempty"`
	// CodeVerifier corresponds to the "code_verifier" API field.
	CodeVerifier Secret `json:"code_verifier,omitzero"`
	// GrantType corresponds to the "grant_type" API field.
	GrantType *string `json:"grant_type,omitempty"`
	// RedirectURI corresponds to the "redirect_uri" API field.
	RedirectURI *string `json:"redirect_uri,omitempty"`
	// RefreshToken corresponds to the "refresh_token" API field.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Resource is resource indicator for MCP (Model Context Protocol) clients.
	Resource *string `json:"resource,omitempty"`
	// Scope corresponds to the "scope" API field.
	Scope *string `json:"scope,omitempty"`
}

// OAUTHTokenResponse represents the OAuthTokenResponse_Output payload in the Supabase Management API.
type OAUTHTokenResponse struct {
	// AccessToken corresponds to the "access_token" API field.
	AccessToken Secret `json:"access_token"`
	// ExpiresIn corresponds to the "expires_in" API field.
	ExpiresIn int64 `json:"expires_in"`
	// ProjectRefs is project refs the token is limited to. `null` means all projects.
	ProjectRefs []string `json:"project_refs,omitempty"`
	// RefreshToken is the `urn:ietf:params:oauth:grant-type:jwt-bearer` grant type issues access tokens only, no refresh token is returned and the token cannot be revoked via `/v1/oauth/revoke`.
	RefreshToken Secret `json:"refresh_token,omitzero"`
	// Scope is space-delimited scopes granted to the token. Omitted when no scopes were granted.
	Scope string `json:"scope,omitempty"`
	// TokenType corresponds to the "token_type" API field.
	TokenType string `json:"token_type"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OAUTHTokenResponse while preserving unknown fields in Extra.
func (x *OAUTHTokenResponse) UnmarshalJSON(data []byte) error {
	type alias OAUTHTokenResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = OAUTHTokenResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes OAUTHTokenResponse merged with any unknown fields preserved in Extra.
func (x OAUTHTokenResponse) MarshalJSON() ([]byte, error) {
	type alias OAUTHTokenResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// OrganizationMemberResponse represents the V1OrganizationMemberResponse_Output payload in the Supabase Management API.
type OrganizationMemberResponse struct {
	// AvatarURL corresponds to the "avatar_url" API field.
	AvatarURL string `json:"avatar_url,omitempty"`
	// Email corresponds to the "email" API field.
	Email string `json:"email,omitempty"`
	// MFAEnabled corresponds to the "mfa_enabled" API field.
	MFAEnabled bool `json:"mfa_enabled"`
	// RoleName corresponds to the "role_name" API field.
	RoleName string `json:"role_name,omitempty"`
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id"`
	// UserName corresponds to the "user_name" API field.
	UserName string `json:"user_name"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OrganizationMemberResponse while preserving unknown fields in Extra.
func (x *OrganizationMemberResponse) UnmarshalJSON(data []byte) error {
	type alias OrganizationMemberResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = OrganizationMemberResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes OrganizationMemberResponse merged with any unknown fields preserved in Extra.
func (x OrganizationMemberResponse) MarshalJSON() ([]byte, error) {
	type alias OrganizationMemberResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// OrganizationProjectClaimResponse represents the OrganizationProjectClaimResponse_Output payload in the Supabase Management API.
type OrganizationProjectClaimResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at"`
	// Preview corresponds to the "preview" API field.
	Preview OrganizationProjectClaimResponsePreview `json:"preview"`
	// Project corresponds to the "project" API field.
	Project OrganizationProjectClaimResponseProject `json:"project"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OrganizationProjectClaimResponse while preserving unknown fields in Extra.
func (x *OrganizationProjectClaimResponse) UnmarshalJSON(data []byte) error {
	type alias OrganizationProjectClaimResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = OrganizationProjectClaimResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes OrganizationProjectClaimResponse merged with any unknown fields preserved in Extra.
func (x OrganizationProjectClaimResponse) MarshalJSON() ([]byte, error) {
	type alias OrganizationProjectClaimResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// OrganizationProjectClaimResponsePreview represents the OrganizationProjectClaimResponse.preview payload in the Supabase Management API.
type OrganizationProjectClaimResponsePreview struct {
	// Errors corresponds to the "errors" API field.
	Errors []OrganizationProjectClaimResponsePreviewErrorsItem `json:"errors"`
	// Info corresponds to the "info" API field.
	Info []OrganizationProjectClaimResponsePreviewInfoItem `json:"info"`
	// MembersExceedingFreeProjectLimit corresponds to the "members_exceeding_free_project_limit" API field.
	MembersExceedingFreeProjectLimit []OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem `json:"members_exceeding_free_project_limit"`
	// SourceSubscriptionPlan corresponds to the "source_subscription_plan" API field.
	SourceSubscriptionPlan string `json:"source_subscription_plan"`
	// TargetSubscriptionPlan corresponds to the "target_subscription_plan" API field.
	TargetSubscriptionPlan string `json:"target_subscription_plan,omitempty"`
	// Valid corresponds to the "valid" API field.
	Valid bool `json:"valid"`
	// Warnings corresponds to the "warnings" API field.
	Warnings []OrganizationProjectClaimResponsePreviewWarningsItem `json:"warnings"`
}

// OrganizationProjectClaimResponsePreviewErrorsItem represents the OrganizationProjectClaimResponsePreview.errorsItem payload in the Supabase Management API.
type OrganizationProjectClaimResponsePreviewErrorsItem struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}

// OrganizationProjectClaimResponsePreviewInfoItem represents the OrganizationProjectClaimResponsePreview.infoItem payload in the Supabase Management API.
type OrganizationProjectClaimResponsePreviewInfoItem struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}

// OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem represents the OrganizationProjectClaimResponsePreview.members_exceeding_free_project_limitItem payload in the Supabase Management API.
type OrganizationProjectClaimResponsePreviewMembersExceedingFreeProjectLimitItem struct {
	// Limit corresponds to the "limit" API field.
	Limit float64 `json:"limit"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// OrganizationProjectClaimResponsePreviewWarningsItem represents the OrganizationProjectClaimResponsePreview.warningsItem payload in the Supabase Management API.
type OrganizationProjectClaimResponsePreviewWarningsItem struct {
	// Key corresponds to the "key" API field.
	Key string `json:"key"`
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}

// OrganizationProjectClaimResponseProject represents the OrganizationProjectClaimResponse.project payload in the Supabase Management API.
type OrganizationProjectClaimResponseProject struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
}

// OrganizationProjectsResponse represents the OrganizationProjectsResponse_Output payload in the Supabase Management API.
type OrganizationProjectsResponse struct {
	// Pagination corresponds to the "pagination" API field.
	Pagination OrganizationProjectsResponsePagination `json:"pagination"`
	// Projects corresponds to the "projects" API field.
	Projects []OrganizationProjectsResponseProjectsItem `json:"projects"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OrganizationProjectsResponse while preserving unknown fields in Extra.
func (x *OrganizationProjectsResponse) UnmarshalJSON(data []byte) error {
	type alias OrganizationProjectsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = OrganizationProjectsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes OrganizationProjectsResponse merged with any unknown fields preserved in Extra.
func (x OrganizationProjectsResponse) MarshalJSON() ([]byte, error) {
	type alias OrganizationProjectsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// OrganizationProjectsResponsePagination represents the OrganizationProjectsResponse.pagination payload in the Supabase Management API.
type OrganizationProjectsResponsePagination struct {
	// Count is total number of projects. Use this to calculate the total number of pages.
	Count float64 `json:"count"`
	// Limit is maximum number of projects per page.
	Limit float64 `json:"limit"`
	// Offset is number of projects skipped in this response.
	Offset float64 `json:"offset"`
}

// OrganizationProjectsResponseProjectsItem represents the OrganizationProjectsResponse.projectsItem payload in the Supabase Management API.
type OrganizationProjectsResponseProjectsItem struct {
	// CloudProvider corresponds to the "cloud_provider" API field.
	CloudProvider string `json:"cloud_provider"`
	// Databases corresponds to the "databases" API field.
	Databases []OrganizationProjectsResponseProjectsItemDatabasesItem `json:"databases"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// IsBranch corresponds to the "is_branch" API field.
	IsBranch bool `json:"is_branch"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
	// Region corresponds to the "region" API field.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
}

// OrganizationProjectsResponseProjectsItemDatabasesItem represents the OrganizationProjectsResponseProjectsItem.databasesItem payload in the Supabase Management API.
type OrganizationProjectsResponseProjectsItemDatabasesItem struct {
	// CloudProvider corresponds to the "cloud_provider" API field.
	CloudProvider string `json:"cloud_provider"`
	// DiskLastModifiedAt corresponds to the "disk_last_modified_at" API field.
	DiskLastModifiedAt string `json:"disk_last_modified_at,omitempty"`
	// DiskThroughputMbps corresponds to the "disk_throughput_mbps" API field.
	DiskThroughputMbps float64 `json:"disk_throughput_mbps,omitempty"`
	// DiskType corresponds to the "disk_type" API field.
	DiskType string `json:"disk_type,omitempty"`
	// DiskVolumeSizeGB corresponds to the "disk_volume_size_gb" API field.
	DiskVolumeSizeGB float64 `json:"disk_volume_size_gb,omitempty"`
	// Identifier corresponds to the "identifier" API field.
	Identifier string `json:"identifier"`
	// InfraComputeSize corresponds to the "infra_compute_size" API field.
	InfraComputeSize string `json:"infra_compute_size,omitempty"`
	// Region corresponds to the "region" API field.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// OrganizationResponseV1 represents the OrganizationResponseV1_Output payload in the Supabase Management API.
type OrganizationResponseV1 struct {
	// ID is deprecated: Use `slug` instead.
	ID string `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Slug is organization slug.
	Slug string `json:"slug"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OrganizationResponseV1 while preserving unknown fields in Extra.
func (x *OrganizationResponseV1) UnmarshalJSON(data []byte) error {
	type alias OrganizationResponseV1
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = OrganizationResponseV1(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes OrganizationResponseV1 merged with any unknown fields preserved in Extra.
func (x OrganizationResponseV1) MarshalJSON() ([]byte, error) {
	type alias OrganizationResponseV1
	return marshalWithExtra(alias(x), x.Extra)
}

// OrganizationSlugResponse represents the V1OrganizationSlugResponse_Output payload in the Supabase Management API.
type OrganizationSlugResponse struct {
	// AllowedReleaseChannels corresponds to the "allowed_release_channels" API field.
	AllowedReleaseChannels []string `json:"allowed_release_channels"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// OptInTags corresponds to the "opt_in_tags" API field.
	OptInTags []json.RawMessage `json:"opt_in_tags"`
	// Plan corresponds to the "plan" API field.
	Plan string `json:"plan,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes OrganizationSlugResponse while preserving unknown fields in Extra.
func (x *OrganizationSlugResponse) UnmarshalJSON(data []byte) error {
	type alias OrganizationSlugResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = OrganizationSlugResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes OrganizationSlugResponse merged with any unknown fields preserved in Extra.
func (x OrganizationSlugResponse) MarshalJSON() ([]byte, error) {
	type alias OrganizationSlugResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// PatchMigrationBody represents the V1PatchMigrationBody payload in the Supabase Management API.
type PatchMigrationBody struct {
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Rollback corresponds to the "rollback" API field.
	Rollback *string `json:"rollback,omitempty"`
}

// PgbouncerConfigResponse represents the V1PgbouncerConfigResponse_Output payload in the Supabase Management API.
type PgbouncerConfigResponse struct {
	// ConnectionString corresponds to the "connection_string" API field.
	ConnectionString Secret `json:"connection_string,omitzero"`
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize int64 `json:"default_pool_size,omitempty"`
	// IgnoreStartupParameters corresponds to the "ignore_startup_parameters" API field.
	IgnoreStartupParameters string `json:"ignore_startup_parameters,omitempty"`
	// MaxClientConn corresponds to the "max_client_conn" API field.
	MaxClientConn int64 `json:"max_client_conn,omitempty"`
	// PoolMode corresponds to the "pool_mode" API field.
	PoolMode string `json:"pool_mode,omitempty"`
	// QueryWaitTimeout corresponds to the "query_wait_timeout" API field.
	QueryWaitTimeout int64 `json:"query_wait_timeout,omitempty"`
	// ReservePoolSize corresponds to the "reserve_pool_size" API field.
	ReservePoolSize int64 `json:"reserve_pool_size,omitempty"`
	// ServerIdleTimeout corresponds to the "server_idle_timeout" API field.
	ServerIdleTimeout int64 `json:"server_idle_timeout,omitempty"`
	// ServerLifetime corresponds to the "server_lifetime" API field.
	ServerLifetime int64 `json:"server_lifetime,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes PgbouncerConfigResponse while preserving unknown fields in Extra.
func (x *PgbouncerConfigResponse) UnmarshalJSON(data []byte) error {
	type alias PgbouncerConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = PgbouncerConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes PgbouncerConfigResponse merged with any unknown fields preserved in Extra.
func (x PgbouncerConfigResponse) MarshalJSON() ([]byte, error) {
	type alias PgbouncerConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// PgsodiumConfigResponse represents the PgsodiumConfigResponse_Output payload in the Supabase Management API.
type PgsodiumConfigResponse struct {
	// RootKey is the pgsodium root key: 32 bytes, hex-encoded (64 characters).
	RootKey Secret `json:"root_key"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes PgsodiumConfigResponse while preserving unknown fields in Extra.
func (x *PgsodiumConfigResponse) UnmarshalJSON(data []byte) error {
	type alias PgsodiumConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = PgsodiumConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes PgsodiumConfigResponse merged with any unknown fields preserved in Extra.
func (x PgsodiumConfigResponse) MarshalJSON() ([]byte, error) {
	type alias PgsodiumConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// PlanGateErrorBody represents the PlanGateErrorBody payload in the Supabase Management API.
type PlanGateErrorBody struct {
	// Error is present on entitlement denials. Other errors with this status code (validation, billing state) carry only message.
	Error *PlanGateErrorBodyError `json:"error,omitempty"`
	// Message is human-readable explanation of the plan gate.
	Message string `json:"message"`
}

// PlanGateErrorBodyError represents the PlanGateErrorBody.error payload in the Supabase Management API.
type PlanGateErrorBodyError struct {
	// Code is machine-readable marker for plan-gated denials.
	Code string `json:"code"`
	// Feature is entitlement feature key that failed the check.
	Feature string `json:"feature"`
	// UpgradeURL is dashboard URL where the feature can be unlocked: the organization billing page, or the project add-ons page when a per-project add-on is missing. Present when the organization or project is resolvable.
	UpgradeURL *string `json:"upgrade_url,omitempty"`
}

// PostgresConfigResponse represents the PostgresConfigResponse_Output payload in the Supabase Management API.
type PostgresConfigResponse struct {
	// AutovacuumMaxWorkers corresponds to the "autovacuum_max_workers" API field.
	AutovacuumMaxWorkers int64 `json:"autovacuum_max_workers,omitempty"`
	// AutovacuumWorkMem corresponds to the "autovacuum_work_mem" API field.
	AutovacuumWorkMem string `json:"autovacuum_work_mem,omitempty"`
	// CheckpointTimeout is default unit: s.
	CheckpointTimeout string `json:"checkpoint_timeout,omitempty"`
	// CronLogStatement corresponds to the "cron.log_statement" API field.
	CronLogStatement bool `json:"cron.log_statement,omitempty"`
	// EffectiveCacheSize corresponds to the "effective_cache_size" API field.
	EffectiveCacheSize string `json:"effective_cache_size,omitempty"`
	// HotStandbyFeedback corresponds to the "hot_standby_feedback" API field.
	HotStandbyFeedback bool `json:"hot_standby_feedback,omitempty"`
	// LogAutovacuumMinDuration is default unit: ms.
	LogAutovacuumMinDuration string `json:"log_autovacuum_min_duration,omitempty"`
	// LogCheckpoints corresponds to the "log_checkpoints" API field.
	LogCheckpoints bool `json:"log_checkpoints,omitempty"`
	// LogConnections corresponds to the "log_connections" API field.
	LogConnections bool `json:"log_connections,omitempty"`
	// LogDisconnections corresponds to the "log_disconnections" API field.
	LogDisconnections bool `json:"log_disconnections,omitempty"`
	// LogDuration corresponds to the "log_duration" API field.
	LogDuration bool `json:"log_duration,omitempty"`
	// LogLockWaits corresponds to the "log_lock_waits" API field.
	LogLockWaits bool `json:"log_lock_waits,omitempty"`
	// LogRecoveryConflictWaits corresponds to the "log_recovery_conflict_waits" API field.
	LogRecoveryConflictWaits bool `json:"log_recovery_conflict_waits,omitempty"`
	// LogReplicationCommands corresponds to the "log_replication_commands" API field.
	LogReplicationCommands bool `json:"log_replication_commands,omitempty"`
	// LogStartupProgressInterval is default unit: ms.
	LogStartupProgressInterval string `json:"log_startup_progress_interval,omitempty"`
	// LogTempFiles corresponds to the "log_temp_files" API field.
	LogTempFiles string `json:"log_temp_files,omitempty"`
	// LogicalDecodingWorkMem corresponds to the "logical_decoding_work_mem" API field.
	LogicalDecodingWorkMem string `json:"logical_decoding_work_mem,omitempty"`
	// MaintenanceWorkMem corresponds to the "maintenance_work_mem" API field.
	MaintenanceWorkMem string `json:"maintenance_work_mem,omitempty"`
	// MaxConnections corresponds to the "max_connections" API field.
	MaxConnections int64 `json:"max_connections,omitempty"`
	// MaxLocksPerTransaction corresponds to the "max_locks_per_transaction" API field.
	MaxLocksPerTransaction int64 `json:"max_locks_per_transaction,omitempty"`
	// MaxLogicalReplicationWorkers corresponds to the "max_logical_replication_workers" API field.
	MaxLogicalReplicationWorkers int64 `json:"max_logical_replication_workers,omitempty"`
	// MaxParallelMaintenanceWorkers corresponds to the "max_parallel_maintenance_workers" API field.
	MaxParallelMaintenanceWorkers int64 `json:"max_parallel_maintenance_workers,omitempty"`
	// MaxParallelWorkers corresponds to the "max_parallel_workers" API field.
	MaxParallelWorkers int64 `json:"max_parallel_workers,omitempty"`
	// MaxParallelWorkersPerGather corresponds to the "max_parallel_workers_per_gather" API field.
	MaxParallelWorkersPerGather int64 `json:"max_parallel_workers_per_gather,omitempty"`
	// MaxReplicationSlots corresponds to the "max_replication_slots" API field.
	MaxReplicationSlots int64 `json:"max_replication_slots,omitempty"`
	// MaxSlotWalKeepSize corresponds to the "max_slot_wal_keep_size" API field.
	MaxSlotWalKeepSize string `json:"max_slot_wal_keep_size,omitempty"`
	// MaxStandbyArchiveDelay corresponds to the "max_standby_archive_delay" API field.
	MaxStandbyArchiveDelay string `json:"max_standby_archive_delay,omitempty"`
	// MaxStandbyStreamingDelay corresponds to the "max_standby_streaming_delay" API field.
	MaxStandbyStreamingDelay string `json:"max_standby_streaming_delay,omitempty"`
	// MaxSyncWorkersPerSubscription corresponds to the "max_sync_workers_per_subscription" API field.
	MaxSyncWorkersPerSubscription int64 `json:"max_sync_workers_per_subscription,omitempty"`
	// MaxWalSenders corresponds to the "max_wal_senders" API field.
	MaxWalSenders int64 `json:"max_wal_senders,omitempty"`
	// MaxWalSize corresponds to the "max_wal_size" API field.
	MaxWalSize string `json:"max_wal_size,omitempty"`
	// MaxWorkerProcesses corresponds to the "max_worker_processes" API field.
	MaxWorkerProcesses int64 `json:"max_worker_processes,omitempty"`
	// PGNetBatchSize corresponds to the "pg_net.batch_size" API field.
	PGNetBatchSize int64 `json:"pg_net.batch_size,omitempty"`
	// PGStatStatementsMax corresponds to the "pg_stat_statements.max" API field.
	PGStatStatementsMax int64 `json:"pg_stat_statements.max,omitempty"`
	// SessionReplicationRole corresponds to the "session_replication_role" API field.
	SessionReplicationRole string `json:"session_replication_role,omitempty"`
	// SharedBuffers corresponds to the "shared_buffers" API field.
	SharedBuffers string `json:"shared_buffers,omitempty"`
	// StatementTimeout is default unit: ms.
	StatementTimeout string `json:"statement_timeout,omitempty"`
	// TrackActivityQuerySize corresponds to the "track_activity_query_size" API field.
	TrackActivityQuerySize string `json:"track_activity_query_size,omitempty"`
	// TrackCommitTimestamp corresponds to the "track_commit_timestamp" API field.
	TrackCommitTimestamp bool `json:"track_commit_timestamp,omitempty"`
	// WalKeepSize corresponds to the "wal_keep_size" API field.
	WalKeepSize string `json:"wal_keep_size,omitempty"`
	// WalSenderTimeout is default unit: ms.
	WalSenderTimeout string `json:"wal_sender_timeout,omitempty"`
	// WorkMem corresponds to the "work_mem" API field.
	WorkMem string `json:"work_mem,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes PostgresConfigResponse while preserving unknown fields in Extra.
func (x *PostgresConfigResponse) UnmarshalJSON(data []byte) error {
	type alias PostgresConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = PostgresConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes PostgresConfigResponse merged with any unknown fields preserved in Extra.
func (x PostgresConfigResponse) MarshalJSON() ([]byte, error) {
	type alias PostgresConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// PostgrestConfigResponse represents the V1PostgrestConfigResponse_Output payload in the Supabase Management API.
type PostgrestConfigResponse struct {
	// DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
	DBExtraSearchPath string `json:"db_extra_search_path"`
	// DBPool is if `null`, the value is automatically configured based on compute size.
	DBPool int64 `json:"db_pool,omitempty"`
	// DBPoolAcquisitionTimeout is if `null`, the value is automatically configured to 10.
	DBPoolAcquisitionTimeout int64 `json:"db_pool_acquisition_timeout,omitempty"`
	// DBPoolMaxIdletime is if `null`, the value is automatically configured to 30.
	DBPoolMaxIdletime int64 `json:"db_pool_max_idletime,omitempty"`
	// DBPoolMaxLifetime is if `null`, the value is automatically configured to 1800.
	DBPoolMaxLifetime int64 `json:"db_pool_max_lifetime,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema string `json:"db_schema"`
	// MaxRows corresponds to the "max_rows" API field.
	MaxRows int64 `json:"max_rows"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes PostgrestConfigResponse while preserving unknown fields in Extra.
func (x *PostgrestConfigResponse) UnmarshalJSON(data []byte) error {
	type alias PostgrestConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = PostgrestConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes PostgrestConfigResponse merged with any unknown fields preserved in Extra.
func (x PostgrestConfigResponse) MarshalJSON() ([]byte, error) {
	type alias PostgrestConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// PostgrestConfigWithJwtsecretResponse represents the PostgrestConfigWithJWTSecretResponse_Output payload in the Supabase Management API.
type PostgrestConfigWithJwtsecretResponse struct {
	// DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
	DBExtraSearchPath string `json:"db_extra_search_path"`
	// DBPool is if `null`, the value is automatically configured based on compute size.
	DBPool int64 `json:"db_pool,omitempty"`
	// DBPoolAcquisitionTimeout is if `null`, the value is automatically configured to 10.
	DBPoolAcquisitionTimeout int64 `json:"db_pool_acquisition_timeout,omitempty"`
	// DBPoolMaxIdletime is if `null`, the value is automatically configured to 30.
	DBPoolMaxIdletime int64 `json:"db_pool_max_idletime,omitempty"`
	// DBPoolMaxLifetime is if `null`, the value is automatically configured to 1800.
	DBPoolMaxLifetime int64 `json:"db_pool_max_lifetime,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema string `json:"db_schema"`
	// JWTSecret corresponds to the "jwt_secret" API field.
	JWTSecret Secret `json:"jwt_secret,omitzero"`
	// MaxRows corresponds to the "max_rows" API field.
	MaxRows int64 `json:"max_rows"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes PostgrestConfigWithJwtsecretResponse while preserving unknown fields in Extra.
func (x *PostgrestConfigWithJwtsecretResponse) UnmarshalJSON(data []byte) error {
	type alias PostgrestConfigWithJwtsecretResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = PostgrestConfigWithJwtsecretResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes PostgrestConfigWithJwtsecretResponse merged with any unknown fields preserved in Extra.
func (x PostgrestConfigWithJwtsecretResponse) MarshalJSON() ([]byte, error) {
	type alias PostgrestConfigWithJwtsecretResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// PostProjectLogsBody represents the V1PostProjectLogsBody payload in the Supabase Management API.
type PostProjectLogsBody struct {
	// IsoTimestampEnd corresponds to the "iso_timestamp_end" API field.
	IsoTimestampEnd *string `json:"iso_timestamp_end,omitempty"`
	// IsoTimestampStart corresponds to the "iso_timestamp_start" API field.
	IsoTimestampStart *string `json:"iso_timestamp_start,omitempty"`
	// Lql is custom LQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	Lql *string `json:"lql,omitempty"`
	// SQL is custom SQL query to execute on the logs. See [querying logs](https://supabase.com/docs/guides/monitoring-and-debugging/logs#querying-with-the-logs-explorer) for more details.
	SQL *string `json:"sql,omitempty"`
}

// ProfileResponse represents the V1ProfileResponse_Output payload in the Supabase Management API.
type ProfileResponse struct {
	// GotrueID corresponds to the "gotrue_id" API field.
	GotrueID string `json:"gotrue_id"`
	// PrimaryEmail corresponds to the "primary_email" API field.
	PrimaryEmail string `json:"primary_email,omitempty"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProfileResponse while preserving unknown fields in Extra.
func (x *ProfileResponse) UnmarshalJSON(data []byte) error {
	type alias ProfileResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProfileResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProfileResponse merged with any unknown fields preserved in Extra.
func (x ProfileResponse) MarshalJSON() ([]byte, error) {
	type alias ProfileResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectAdvisorsResponse represents the V1ProjectAdvisorsResponse_Output payload in the Supabase Management API.
type ProjectAdvisorsResponse struct {
	// Lints corresponds to the "lints" API field.
	Lints []ProjectAdvisorsResponseLintsItem `json:"lints"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectAdvisorsResponse while preserving unknown fields in Extra.
func (x *ProjectAdvisorsResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectAdvisorsResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectAdvisorsResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectAdvisorsResponse merged with any unknown fields preserved in Extra.
func (x ProjectAdvisorsResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectAdvisorsResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectAdvisorsResponseLintsItem represents the ProjectAdvisorsResponse.lintsItem payload in the Supabase Management API.
type ProjectAdvisorsResponseLintsItem struct {
	// CacheKey corresponds to the "cache_key" API field.
	CacheKey string `json:"cache_key"`
	// Categories corresponds to the "categories" API field.
	Categories []string `json:"categories"`
	// Description corresponds to the "description" API field.
	Description string `json:"description"`
	// Detail corresponds to the "detail" API field.
	Detail string `json:"detail"`
	// Facing corresponds to the "facing" API field.
	Facing string `json:"facing"`
	// Level corresponds to the "level" API field.
	Level string `json:"level"`
	// Metadata corresponds to the "metadata" API field.
	Metadata *ProjectAdvisorsResponseLintsItemMetadata `json:"metadata,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// ObservedAt corresponds to the "observed_at" API field.
	ObservedAt string `json:"observed_at,omitempty"`
	// Remediation corresponds to the "remediation" API field.
	Remediation string `json:"remediation"`
	// Title corresponds to the "title" API field.
	Title string `json:"title"`
}

// ProjectAdvisorsResponseLintsItemMetadata represents the ProjectAdvisorsResponseLintsItem.metadata payload in the Supabase Management API.
type ProjectAdvisorsResponseLintsItemMetadata struct {
	// Entity corresponds to the "entity" API field.
	Entity string `json:"entity,omitempty"`
	// FkeyColumns corresponds to the "fkey_columns" API field.
	FkeyColumns []float64 `json:"fkey_columns,omitempty"`
	// FkeyName corresponds to the "fkey_name" API field.
	FkeyName string `json:"fkey_name,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Schema corresponds to the "schema" API field.
	Schema string `json:"schema,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
}

// ProjectClaimTokenResponse represents the ProjectClaimTokenResponse_Output payload in the Supabase Management API.
type ProjectClaimTokenResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// CreatedBy corresponds to the "created_by" API field.
	CreatedBy string `json:"created_by"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt string `json:"expires_at"`
	// TokenAlias corresponds to the "token_alias" API field.
	TokenAlias string `json:"token_alias"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectClaimTokenResponse while preserving unknown fields in Extra.
func (x *ProjectClaimTokenResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectClaimTokenResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectClaimTokenResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectClaimTokenResponse merged with any unknown fields preserved in Extra.
func (x ProjectClaimTokenResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectClaimTokenResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectOAUTHTokenBody represents the ProjectOAuthTokenBody payload in the Supabase Management API.
type ProjectOAUTHTokenBody struct {
	// Audience is when given, must equal the project ref in the path.
	Audience *string `json:"audience,omitempty"`
	// GrantType is must be urn:ietf:params:oauth:grant-type:token-exchange.
	GrantType *string `json:"grant_type,omitempty"`
	// RequestedTokenType is only urn:ietf:params:oauth:token-type:access_token is supported.
	RequestedTokenType *string `json:"requested_token_type,omitempty"`
	// SubjectToken is token to exchange. Beta - accepts Vercel Integrations OIDC tokens.
	SubjectToken Secret `json:"subject_token,omitzero"`
	// SubjectTokenType is accepted values depend on the issuer. Vercel Integrations uses urn:ietf:params:oauth:token-type:jwt.
	SubjectTokenType *string `json:"subject_token_type,omitempty"`
}

// ProjectOAUTHTokenResponse represents the ProjectOAuthTokenResponse_Output payload in the Supabase Management API.
type ProjectOAUTHTokenResponse struct {
	// AccessToken is jWT signed with the project key.
	AccessToken Secret `json:"access_token"`
	// ExpiresIn corresponds to the "expires_in" API field.
	ExpiresIn int64 `json:"expires_in"`
	// IssuedTokenType corresponds to the "issued_token_type" API field.
	IssuedTokenType string `json:"issued_token_type"`
	// TokenType corresponds to the "token_type" API field.
	TokenType string `json:"token_type"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectOAUTHTokenResponse while preserving unknown fields in Extra.
func (x *ProjectOAUTHTokenResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectOAUTHTokenResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectOAUTHTokenResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectOAUTHTokenResponse merged with any unknown fields preserved in Extra.
func (x ProjectOAUTHTokenResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectOAUTHTokenResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectRefResponse represents the V1ProjectRefResponse_Output payload in the Supabase Management API.
type ProjectRefResponse struct {
	// ID corresponds to the "id" API field.
	ID int64 `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Ref corresponds to the "ref" API field.
	Ref string `json:"ref"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectRefResponse while preserving unknown fields in Extra.
func (x *ProjectRefResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectRefResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectRefResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectRefResponse merged with any unknown fields preserved in Extra.
func (x ProjectRefResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectRefResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectResponse represents the V1ProjectResponse_Output payload in the Supabase Management API.
type ProjectResponse struct {
	// CreatedAt is creation timestamp.
	CreatedAt string `json:"created_at"`
	// ID is deprecated: Use `ref` instead.
	ID string `json:"id"`
	// Name is name of your project.
	Name string `json:"name"`
	// OrganizationID is deprecated: Use `organization_slug` instead.
	OrganizationID string `json:"organization_id"`
	// OrganizationSlug is organization slug.
	OrganizationSlug string `json:"organization_slug"`
	// Ref is project ref.
	Ref string `json:"ref"`
	// Region is region of your project.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectResponse while preserving unknown fields in Extra.
func (x *ProjectResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectResponse merged with any unknown fields preserved in Extra.
func (x ProjectResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectUpgradeEligibilityResponse represents the ProjectUpgradeEligibilityResponse_Output payload in the Supabase Management API.
type ProjectUpgradeEligibilityResponse struct {
	// CurrentAppVersion corresponds to the "current_app_version" API field.
	CurrentAppVersion string `json:"current_app_version"`
	// CurrentAppVersionReleaseChannel corresponds to the "current_app_version_release_channel" API field.
	CurrentAppVersionReleaseChannel string `json:"current_app_version_release_channel"`
	// DurationEstimateHours corresponds to the "duration_estimate_hours" API field.
	DurationEstimateHours float64 `json:"duration_estimate_hours"`
	// Eligible corresponds to the "eligible" API field.
	Eligible bool `json:"eligible"`
	// LatestAppVersion corresponds to the "latest_app_version" API field.
	LatestAppVersion string `json:"latest_app_version"`
	// LegacyAuthCustomRoles corresponds to the "legacy_auth_custom_roles" API field.
	LegacyAuthCustomRoles []string `json:"legacy_auth_custom_roles"`
	// ObjectsToBeDropped is use validation_errors instead.
	ObjectsToBeDropped []string `json:"objects_to_be_dropped"`
	// TargetUpgradeVersions corresponds to the "target_upgrade_versions" API field.
	TargetUpgradeVersions []ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem `json:"target_upgrade_versions"`
	// UnsupportedExtensions is use validation_errors instead.
	UnsupportedExtensions []string `json:"unsupported_extensions"`
	// UserDefinedObjectsInInternalSchemas is use validation_errors instead.
	UserDefinedObjectsInInternalSchemas []string `json:"user_defined_objects_in_internal_schemas"`
	// ValidationErrors corresponds to the "validation_errors" API field.
	ValidationErrors []ProjectUpgradeEligibilityResponseValidationErrorsItem `json:"validation_errors"`
	// Warnings corresponds to the "warnings" API field.
	Warnings []ProjectUpgradeEligibilityResponseWarningsItem `json:"warnings"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectUpgradeEligibilityResponse while preserving unknown fields in Extra.
func (x *ProjectUpgradeEligibilityResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectUpgradeEligibilityResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectUpgradeEligibilityResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectUpgradeEligibilityResponse merged with any unknown fields preserved in Extra.
func (x ProjectUpgradeEligibilityResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectUpgradeEligibilityResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem represents the ProjectUpgradeEligibilityResponse.target_upgrade_versionsItem payload in the Supabase Management API.
type ProjectUpgradeEligibilityResponseTargetUpgradeVersionsItem struct {
	// AppVersion corresponds to the "app_version" API field.
	AppVersion string `json:"app_version"`
	// PostgresVersion corresponds to the "postgres_version" API field.
	PostgresVersion string `json:"postgres_version"`
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel string `json:"release_channel"`
}

// ProjectUpgradeEligibilityResponseValidationErrorsItem represents the ProjectUpgradeEligibilityResponse.validation_errorsItem payload in the Supabase Management API.
type ProjectUpgradeEligibilityResponseValidationErrorsItem struct {
	// Dependents corresponds to the "dependents" API field.
	Dependents []string `json:"dependents,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
	// IndexName corresponds to the "index_name" API field.
	IndexName string `json:"index_name,omitempty"`
	// SchemaName corresponds to the "schema_name" API field.
	SchemaName string `json:"schema_name,omitempty"`
	// TableName corresponds to the "table_name" API field.
	TableName string `json:"table_name,omitempty"`
	// FunctionName corresponds to the "function_name" API field.
	FunctionName string `json:"function_name,omitempty"`
	// LangName corresponds to the "lang_name" API field.
	LangName string `json:"lang_name,omitempty"`
	// ExtensionName corresponds to the "extension_name" API field.
	ExtensionName string `json:"extension_name,omitempty"`
	// FdwHandlerName corresponds to the "fdw_handler_name" API field.
	FdwHandlerName string `json:"fdw_handler_name,omitempty"`
	// FdwName corresponds to the "fdw_name" API field.
	FdwName string `json:"fdw_name,omitempty"`
	// SequenceName corresponds to the "sequence_name" API field.
	SequenceName string `json:"sequence_name,omitempty"`
	// ObjName corresponds to the "obj_name" API field.
	ObjName string `json:"obj_name,omitempty"`
	// ObjType corresponds to the "obj_type" API field.
	ObjType json.RawMessage `json:"obj_type,omitempty"`
	// SlotName corresponds to the "slot_name" API field.
	SlotName string `json:"slot_name,omitempty"`
	// ColumnName corresponds to the "column_name" API field.
	ColumnName string `json:"column_name,omitempty"`
	// TypeName corresponds to the "type_name" API field.
	TypeName string `json:"type_name,omitempty"`
}

// ProjectUpgradeEligibilityResponseWarningsItem represents the ProjectUpgradeEligibilityResponse.warningsItem payload in the Supabase Management API.
type ProjectUpgradeEligibilityResponseWarningsItem struct {
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
}

// ProjectUpgradeInitiateResponse represents the ProjectUpgradeInitiateResponse_Output payload in the Supabase Management API.
type ProjectUpgradeInitiateResponse struct {
	// TrackingID corresponds to the "tracking_id" API field.
	TrackingID string `json:"tracking_id"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectUpgradeInitiateResponse while preserving unknown fields in Extra.
func (x *ProjectUpgradeInitiateResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectUpgradeInitiateResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectUpgradeInitiateResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectUpgradeInitiateResponse merged with any unknown fields preserved in Extra.
func (x ProjectUpgradeInitiateResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectUpgradeInitiateResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectWithDatabaseResponse represents the V1ProjectWithDatabaseResponse_Output payload in the Supabase Management API.
type ProjectWithDatabaseResponse struct {
	// CreatedAt is creation timestamp.
	CreatedAt string `json:"created_at"`
	// Database corresponds to the "database" API field.
	Database ProjectWithDatabaseResponseDatabase `json:"database"`
	// ID is deprecated: Use `ref` instead.
	ID string `json:"id"`
	// Name is name of your project.
	Name string `json:"name"`
	// OrganizationID is deprecated: Use `organization_slug` instead.
	OrganizationID string `json:"organization_id"`
	// OrganizationSlug is organization slug.
	OrganizationSlug string `json:"organization_slug"`
	// Ref is project ref.
	Ref string `json:"ref"`
	// Region is region of your project.
	Region string `json:"region"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ProjectWithDatabaseResponse while preserving unknown fields in Extra.
func (x *ProjectWithDatabaseResponse) UnmarshalJSON(data []byte) error {
	type alias ProjectWithDatabaseResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ProjectWithDatabaseResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ProjectWithDatabaseResponse merged with any unknown fields preserved in Extra.
func (x ProjectWithDatabaseResponse) MarshalJSON() ([]byte, error) {
	type alias ProjectWithDatabaseResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ProjectWithDatabaseResponseDatabase represents the ProjectWithDatabaseResponse.database payload in the Supabase Management API.
type ProjectWithDatabaseResponseDatabase struct {
	// Host is database host.
	Host string `json:"host"`
	// PostgresEngine is database engine.
	PostgresEngine string `json:"postgres_engine"`
	// ReleaseChannel is release channel.
	ReleaseChannel string `json:"release_channel"`
	// Version is database version.
	Version string `json:"version"`
}

// ReadOnlyQueryBody represents the V1ReadOnlyQueryBody payload in the Supabase Management API.
type ReadOnlyQueryBody struct {
	// DisableStatementTimeout is disable statement timeout for the query. Role-based or global timeout still apply https://supabase.com/docs/guides/database/postgres/timeouts.
	DisableStatementTimeout *bool `json:"disable_statement_timeout,omitempty"`
	// Parameters corresponds to the "parameters" API field.
	Parameters []json.RawMessage `json:"parameters,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
}

// ReadOnlyStatusResponse represents the ReadOnlyStatusResponse_Output payload in the Supabase Management API.
type ReadOnlyStatusResponse struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// OverrideActiveUntil corresponds to the "override_active_until" API field.
	OverrideActiveUntil string `json:"override_active_until"`
	// OverrideEnabled corresponds to the "override_enabled" API field.
	OverrideEnabled bool `json:"override_enabled"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ReadOnlyStatusResponse while preserving unknown fields in Extra.
func (x *ReadOnlyStatusResponse) UnmarshalJSON(data []byte) error {
	type alias ReadOnlyStatusResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ReadOnlyStatusResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ReadOnlyStatusResponse merged with any unknown fields preserved in Extra.
func (x ReadOnlyStatusResponse) MarshalJSON() ([]byte, error) {
	type alias ReadOnlyStatusResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// RealtimeConfigResponse represents the RealtimeConfigResponse_Output payload in the Supabase Management API.
type RealtimeConfigResponse struct {
	// AdminSuspendedAt is if set, the Realtime service has been suspended by an admin.
	AdminSuspendedAt string `json:"admin_suspended_at,omitempty"`
	// ConnectionPool is sets connection pool size for Realtime Authorization.
	ConnectionPool int64 `json:"connection_pool,omitempty"`
	// MaxBytesPerSecond is sets maximum number of bytes per second rate per channel limit.
	MaxBytesPerSecond int64 `json:"max_bytes_per_second,omitempty"`
	// MaxChannelsPerClient is sets maximum number of channels per client rate limit.
	MaxChannelsPerClient int64 `json:"max_channels_per_client,omitempty"`
	// MaxConcurrentUsers is sets maximum number of concurrent users rate limit.
	MaxConcurrentUsers int64 `json:"max_concurrent_users,omitempty"`
	// MaxEventsPerSecond is sets maximum number of events per second rate per channel limit.
	MaxEventsPerSecond int64 `json:"max_events_per_second,omitempty"`
	// MaxJoinsPerSecond is sets maximum number of joins per second rate limit.
	MaxJoinsPerSecond int64 `json:"max_joins_per_second,omitempty"`
	// MaxPayloadSizeInKB is sets maximum number of payload size in KB rate limit.
	MaxPayloadSizeInKB int64 `json:"max_payload_size_in_kb,omitempty"`
	// MaxPresenceEventsPerSecond is sets maximum number of presence events per second rate limit.
	MaxPresenceEventsPerSecond int64 `json:"max_presence_events_per_second,omitempty"`
	// PostgresChangesPool is sets connection pool size used to create Postgres Changes subscriptions.
	PostgresChangesPool int64 `json:"postgres_changes_pool,omitempty"`
	// PresenceEnabled is whether to enable presence.
	PresenceEnabled bool `json:"presence_enabled"`
	// PrivateOnly is whether to only allow private channels.
	PrivateOnly bool `json:"private_only,omitempty"`
	// Suspend is disables the Realtime service for this project when true. Set to false to re-enable it.
	Suspend bool `json:"suspend,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RealtimeConfigResponse while preserving unknown fields in Extra.
func (x *RealtimeConfigResponse) UnmarshalJSON(data []byte) error {
	type alias RealtimeConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = RealtimeConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes RealtimeConfigResponse merged with any unknown fields preserved in Extra.
func (x RealtimeConfigResponse) MarshalJSON() ([]byte, error) {
	type alias RealtimeConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// RegionsInfoV1 represents the RegionsInfoV1_Output payload in the Supabase Management API.
type RegionsInfoV1 struct {
	// All corresponds to the "all" API field.
	All RegionsInfoV1All `json:"all"`
	// Recommendations corresponds to the "recommendations" API field.
	Recommendations RegionsInfoV1Recommendations `json:"recommendations"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RegionsInfoV1 while preserving unknown fields in Extra.
func (x *RegionsInfoV1) UnmarshalJSON(data []byte) error {
	type alias RegionsInfoV1
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = RegionsInfoV1(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes RegionsInfoV1 merged with any unknown fields preserved in Extra.
func (x RegionsInfoV1) MarshalJSON() ([]byte, error) {
	type alias RegionsInfoV1
	return marshalWithExtra(alias(x), x.Extra)
}

// RegionsInfoV1All represents the RegionsInfoV1.all payload in the Supabase Management API.
type RegionsInfoV1All struct {
	// SmartGroup corresponds to the "smartGroup" API field.
	SmartGroup []RegionsInfoV1AllSmartGroupItem `json:"smartGroup"`
	// Specific corresponds to the "specific" API field.
	Specific []RegionsInfoV1AllSpecificItem `json:"specific"`
}

// RegionsInfoV1AllSmartGroupItem represents the RegionsInfoV1All.smartGroupItem payload in the Supabase Management API.
type RegionsInfoV1AllSmartGroupItem struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// RegionsInfoV1AllSpecificItem represents the RegionsInfoV1All.specificItem payload in the Supabase Management API.
type RegionsInfoV1AllSpecificItem struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Provider corresponds to the "provider" API field.
	Provider string `json:"provider"`
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// RegionsInfoV1Recommendations represents the RegionsInfoV1.recommendations payload in the Supabase Management API.
type RegionsInfoV1Recommendations struct {
	// SmartGroup corresponds to the "smartGroup" API field.
	SmartGroup RegionsInfoV1RecommendationsSmartGroup `json:"smartGroup"`
	// Specific corresponds to the "specific" API field.
	Specific []RegionsInfoV1RecommendationsSpecificItem `json:"specific"`
}

// RegionsInfoV1RecommendationsSmartGroup represents the RegionsInfoV1Recommendations.smartGroup payload in the Supabase Management API.
type RegionsInfoV1RecommendationsSmartGroup struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// RegionsInfoV1RecommendationsSpecificItem represents the RegionsInfoV1Recommendations.specificItem payload in the Supabase Management API.
type RegionsInfoV1RecommendationsSpecificItem struct {
	// Code corresponds to the "code" API field.
	Code string `json:"code"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Provider corresponds to the "provider" API field.
	Provider string `json:"provider"`
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
}

// RemoveNetworkBanRequest represents the RemoveNetworkBanRequest payload in the Supabase Management API.
type RemoveNetworkBanRequest struct {
	// Identifier corresponds to the "identifier" API field.
	Identifier *string `json:"identifier,omitempty"`
	// Ipv4Addresses is list of IP addresses to unban.
	Ipv4Addresses []string `json:"ipv4_addresses"`
	// RequesterIP is include requester's public IP in the list of addresses to unban.
	RequesterIP *bool `json:"requester_ip,omitempty"`
}

// RemoveReadReplicaBody represents the RemoveReadReplicaBody payload in the Supabase Management API.
type RemoveReadReplicaBody struct {
	// DatabaseIdentifier corresponds to the "database_identifier" API field.
	DatabaseIdentifier string `json:"database_identifier"`
}

// RestoreBackupBody represents the V1RestoreBackupBody payload in the Supabase Management API.
type RestoreBackupBody struct {
	// ID corresponds to the "id" API field.
	ID int64 `json:"id"`
}

// RestorePITRBody represents the V1RestorePitrBody payload in the Supabase Management API.
type RestorePITRBody struct {
	// RecoveryTimeTargetUnix corresponds to the "recovery_time_target_unix" API field.
	RecoveryTimeTargetUnix int64 `json:"recovery_time_target_unix"`
}

// RestorePointPostBody represents the V1RestorePointPostBody payload in the Supabase Management API.
type RestorePointPostBody struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// RestorePointResponse represents the V1RestorePointResponse payload in the Supabase Management API.
type RestorePointResponse struct {
	// CompletedOn corresponds to the "completed_on" API field.
	CompletedOn string `json:"completed_on,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes RestorePointResponse while preserving unknown fields in Extra.
func (x *RestorePointResponse) UnmarshalJSON(data []byte) error {
	type alias RestorePointResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = RestorePointResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes RestorePointResponse merged with any unknown fields preserved in Extra.
func (x RestorePointResponse) MarshalJSON() ([]byte, error) {
	type alias RestorePointResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// RunQueryBody represents the V1RunQueryBody payload in the Supabase Management API.
type RunQueryBody struct {
	// DisableStatementTimeout is disable statement timeout for the query. Role-based or global timeout still apply https://supabase.com/docs/guides/database/postgres/timeouts.
	DisableStatementTimeout *bool `json:"disable_statement_timeout,omitempty"`
	// Parameters corresponds to the "parameters" API field.
	Parameters []json.RawMessage `json:"parameters,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
	// ReadOnly corresponds to the "read_only" API field.
	ReadOnly *bool `json:"read_only,omitempty"`
}

// SecretInput represents the CreateSecretBody payload in the Supabase Management API.
type SecretInput struct {
	// Name is secret name must not start with the SUPABASE_ prefix.
	Name string `json:"name"`
	// Value corresponds to the "value" API field.
	Value Secret `json:"value"`
}

// SecretResponse represents the SecretResponse_Output payload in the Supabase Management API.
type SecretResponse struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Value corresponds to the "value" API field.
	Value Secret `json:"value"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SecretResponse while preserving unknown fields in Extra.
func (x *SecretResponse) UnmarshalJSON(data []byte) error {
	type alias SecretResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SecretResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SecretResponse merged with any unknown fields preserved in Extra.
func (x SecretResponse) MarshalJSON() ([]byte, error) {
	type alias SecretResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ServiceHealthResponse represents the V1ServiceHealthResponse_Output payload in the Supabase Management API.
type ServiceHealthResponse struct {
	// Error corresponds to the "error" API field.
	Error string `json:"error,omitempty"`
	// Healthy is deprecated. Use `status` instead.
	Healthy bool `json:"healthy"`
	// Info corresponds to the "info" API field.
	Info *ServiceHealthResponseInfo `json:"info,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ServiceHealthResponse while preserving unknown fields in Extra.
func (x *ServiceHealthResponse) UnmarshalJSON(data []byte) error {
	type alias ServiceHealthResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ServiceHealthResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ServiceHealthResponse merged with any unknown fields preserved in Extra.
func (x ServiceHealthResponse) MarshalJSON() ([]byte, error) {
	type alias ServiceHealthResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ServiceHealthResponseInfo represents the ServiceHealthResponse.info payload in the Supabase Management API.
type ServiceHealthResponseInfo struct {
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Version corresponds to the "version" API field.
	Version string `json:"version,omitempty"`
	// ConnectedCluster corresponds to the "connected_cluster" API field.
	ConnectedCluster int64 `json:"connected_cluster,omitempty"`
	// DBConnected corresponds to the "db_connected" API field.
	DBConnected bool `json:"db_connected,omitempty"`
	// Healthy is deprecated. Use `status` instead.
	Healthy bool `json:"healthy,omitempty"`
	// ReplicationConnected corresponds to the "replication_connected" API field.
	ReplicationConnected bool `json:"replication_connected,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema string `json:"db_schema,omitempty"`
}

// SetUpReadReplicaBody represents the SetUpReadReplicaBody payload in the Supabase Management API.
type SetUpReadReplicaBody struct {
	// ReadReplicaRegion is region you want your read replica to reside in.
	ReadReplicaRegion string `json:"read_replica_region"`
}

// SigningKeyResponse represents the SigningKeyResponse_Output payload in the Supabase Management API.
type SigningKeyResponse struct {
	// Algorithm corresponds to the "algorithm" API field.
	Algorithm string `json:"algorithm"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// PublicJWK corresponds to the "public_jwk" API field.
	PublicJWK json.RawMessage `json:"public_jwk,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SigningKeyResponse while preserving unknown fields in Extra.
func (x *SigningKeyResponse) UnmarshalJSON(data []byte) error {
	type alias SigningKeyResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SigningKeyResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SigningKeyResponse merged with any unknown fields preserved in Extra.
func (x SigningKeyResponse) MarshalJSON() ([]byte, error) {
	type alias SigningKeyResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// SigningKeysResponse represents the SigningKeysResponse_Output payload in the Supabase Management API.
type SigningKeysResponse struct {
	// Keys corresponds to the "keys" API field.
	Keys []SigningKeysResponseKeysItem `json:"keys"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SigningKeysResponse while preserving unknown fields in Extra.
func (x *SigningKeysResponse) UnmarshalJSON(data []byte) error {
	type alias SigningKeysResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SigningKeysResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SigningKeysResponse merged with any unknown fields preserved in Extra.
func (x SigningKeysResponse) MarshalJSON() ([]byte, error) {
	type alias SigningKeysResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// SigningKeysResponseKeysItem represents the SigningKeysResponse.keysItem payload in the Supabase Management API.
type SigningKeysResponseKeysItem struct {
	// Algorithm corresponds to the "algorithm" API field.
	Algorithm string `json:"algorithm"`
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// PublicJWK corresponds to the "public_jwk" API field.
	PublicJWK json.RawMessage `json:"public_jwk,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
}

// SnippetList represents the SnippetList_Output payload in the Supabase Management API.
type SnippetList struct {
	// Cursor corresponds to the "cursor" API field.
	Cursor string `json:"cursor,omitempty"`
	// Data corresponds to the "data" API field.
	Data []SnippetListDataItem `json:"data"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SnippetList while preserving unknown fields in Extra.
func (x *SnippetList) UnmarshalJSON(data []byte) error {
	type alias SnippetList
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SnippetList(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SnippetList merged with any unknown fields preserved in Extra.
func (x SnippetList) MarshalJSON() ([]byte, error) {
	type alias SnippetList
	return marshalWithExtra(alias(x), x.Extra)
}

// SnippetListDataItem represents the SnippetList.dataItem payload in the Supabase Management API.
type SnippetListDataItem struct {
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Favorite corresponds to the "favorite" API field.
	Favorite bool `json:"favorite"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Owner corresponds to the "owner" API field.
	Owner SnippetListDataItemOwner `json:"owner"`
	// Project corresponds to the "project" API field.
	Project SnippetListDataItemProject `json:"project"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// UpdatedBy corresponds to the "updated_by" API field.
	UpdatedBy SnippetListDataItemUpdatedBy `json:"updated_by"`
	// Visibility corresponds to the "visibility" API field.
	Visibility string `json:"visibility"`
}

// SnippetListDataItemOwner represents the SnippetListDataItem.owner payload in the Supabase Management API.
type SnippetListDataItemOwner struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}

// SnippetListDataItemProject represents the SnippetListDataItem.project payload in the Supabase Management API.
type SnippetListDataItemProject struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// SnippetListDataItemUpdatedBy represents the SnippetListDataItem.updated_by payload in the Supabase Management API.
type SnippetListDataItemUpdatedBy struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}

// SnippetResponse represents the SnippetResponse_Output payload in the Supabase Management API.
type SnippetResponse struct {
	// Content corresponds to the "content" API field.
	Content SnippetResponseContent `json:"content"`
	// Description corresponds to the "description" API field.
	Description string `json:"description,omitempty"`
	// Favorite corresponds to the "favorite" API field.
	Favorite bool `json:"favorite"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Owner corresponds to the "owner" API field.
	Owner SnippetResponseOwner `json:"owner"`
	// Project corresponds to the "project" API field.
	Project SnippetResponseProject `json:"project"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// UpdatedBy corresponds to the "updated_by" API field.
	UpdatedBy SnippetResponseUpdatedBy `json:"updated_by"`
	// Visibility corresponds to the "visibility" API field.
	Visibility string `json:"visibility"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SnippetResponse while preserving unknown fields in Extra.
func (x *SnippetResponse) UnmarshalJSON(data []byte) error {
	type alias SnippetResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SnippetResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SnippetResponse merged with any unknown fields preserved in Extra.
func (x SnippetResponse) MarshalJSON() ([]byte, error) {
	type alias SnippetResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// SnippetResponseContent represents the SnippetResponse.content payload in the Supabase Management API.
type SnippetResponseContent struct {
	// Favorite is deprecated: Rely on root-level favorite property instead.
	Favorite bool `json:"favorite,omitempty"`
	// SchemaVersion corresponds to the "schema_version" API field.
	SchemaVersion string `json:"schema_version,omitempty"`
	// SQL corresponds to the "sql" API field.
	SQL string `json:"sql"`
}

// SnippetResponseOwner represents the SnippetResponse.owner payload in the Supabase Management API.
type SnippetResponseOwner struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}

// SnippetResponseProject represents the SnippetResponse.project payload in the Supabase Management API.
type SnippetResponseProject struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// SnippetResponseUpdatedBy represents the SnippetResponse.updated_by payload in the Supabase Management API.
type SnippetResponseUpdatedBy struct {
	// ID corresponds to the "id" API field.
	ID float64 `json:"id"`
	// Username corresponds to the "username" API field.
	Username string `json:"username"`
}

// SSLEnforcementRequest represents the SslEnforcementRequest payload in the Supabase Management API.
type SSLEnforcementRequest struct {
	// RequestedConfig corresponds to the "requestedConfig" API field.
	RequestedConfig SSLEnforcementRequestRequestedConfig `json:"requestedConfig"`
}

// SSLEnforcementRequestRequestedConfig represents the SSLEnforcementRequest.requestedConfig payload in the Supabase Management API.
type SSLEnforcementRequestRequestedConfig struct {
	// Database corresponds to the "database" API field.
	Database bool `json:"database"`
}

// SSLEnforcementResponse represents the SslEnforcementResponse_Output payload in the Supabase Management API.
type SSLEnforcementResponse struct {
	// AppliedSuccessfully corresponds to the "appliedSuccessfully" API field.
	AppliedSuccessfully bool `json:"appliedSuccessfully"`
	// CurrentConfig corresponds to the "currentConfig" API field.
	CurrentConfig SSLEnforcementResponseCurrentConfig `json:"currentConfig"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SSLEnforcementResponse while preserving unknown fields in Extra.
func (x *SSLEnforcementResponse) UnmarshalJSON(data []byte) error {
	type alias SSLEnforcementResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SSLEnforcementResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SSLEnforcementResponse merged with any unknown fields preserved in Extra.
func (x SSLEnforcementResponse) MarshalJSON() ([]byte, error) {
	type alias SSLEnforcementResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// SSLEnforcementResponseCurrentConfig represents the SSLEnforcementResponse.currentConfig payload in the Supabase Management API.
type SSLEnforcementResponseCurrentConfig struct {
	// Database corresponds to the "database" API field.
	Database bool `json:"database"`
}

// StorageBucketResponse represents the V1StorageBucketResponse_Output payload in the Supabase Management API.
type StorageBucketResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
	// Owner corresponds to the "owner" API field.
	Owner string `json:"owner"`
	// Public corresponds to the "public" API field.
	Public bool `json:"public"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes StorageBucketResponse while preserving unknown fields in Extra.
func (x *StorageBucketResponse) UnmarshalJSON(data []byte) error {
	type alias StorageBucketResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = StorageBucketResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes StorageBucketResponse merged with any unknown fields preserved in Extra.
func (x StorageBucketResponse) MarshalJSON() ([]byte, error) {
	type alias StorageBucketResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// StorageConfigResponse represents the StorageConfigResponse_Output payload in the Supabase Management API.
type StorageConfigResponse struct {
	// Capabilities corresponds to the "capabilities" API field.
	Capabilities StorageConfigResponseCapabilities `json:"capabilities"`
	// External corresponds to the "external" API field.
	External StorageConfigResponseExternal `json:"external"`
	// Features corresponds to the "features" API field.
	Features StorageConfigResponseFeatures `json:"features"`
	// FileSizeLimit corresponds to the "fileSizeLimit" API field.
	FileSizeLimit int64 `json:"fileSizeLimit"`
	// MigrationVersion corresponds to the "migrationVersion" API field.
	MigrationVersion string `json:"migrationVersion,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes StorageConfigResponse while preserving unknown fields in Extra.
func (x *StorageConfigResponse) UnmarshalJSON(data []byte) error {
	type alias StorageConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = StorageConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes StorageConfigResponse merged with any unknown fields preserved in Extra.
func (x StorageConfigResponse) MarshalJSON() ([]byte, error) {
	type alias StorageConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// StorageConfigResponseCapabilities represents the StorageConfigResponse.capabilities payload in the Supabase Management API.
type StorageConfigResponseCapabilities struct {
	// IcebergCatalog corresponds to the "iceberg_catalog" API field.
	IcebergCatalog bool `json:"iceberg_catalog"`
	// ListV2 corresponds to the "list_v2" API field.
	ListV2 bool `json:"list_v2"`
	// ObjectVersioning corresponds to the "object_versioning" API field.
	ObjectVersioning bool `json:"object_versioning"`
}

// StorageConfigResponseExternal represents the StorageConfigResponse.external payload in the Supabase Management API.
type StorageConfigResponseExternal struct {
	// UpstreamTarget corresponds to the "upstreamTarget" API field.
	UpstreamTarget string `json:"upstreamTarget"`
}

// StorageConfigResponseFeatures represents the StorageConfigResponse.features payload in the Supabase Management API.
type StorageConfigResponseFeatures struct {
	// IcebergCatalog corresponds to the "icebergCatalog" API field.
	IcebergCatalog StorageConfigResponseFeaturesIcebergCatalog `json:"icebergCatalog"`
	// ImageTransformation corresponds to the "imageTransformation" API field.
	ImageTransformation StorageConfigResponseFeaturesImageTransformation `json:"imageTransformation"`
	// PurgeCache corresponds to the "purgeCache" API field.
	PurgeCache StorageConfigResponseFeaturesPurgeCache `json:"purgeCache"`
	// S3Protocol corresponds to the "s3Protocol" API field.
	S3Protocol StorageConfigResponseFeaturesS3Protocol `json:"s3Protocol"`
	// VectorBuckets corresponds to the "vectorBuckets" API field.
	VectorBuckets StorageConfigResponseFeaturesVectorBuckets `json:"vectorBuckets"`
}

// StorageConfigResponseFeaturesIcebergCatalog represents the StorageConfigResponseFeatures.icebergCatalog payload in the Supabase Management API.
type StorageConfigResponseFeaturesIcebergCatalog struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxCatalogs corresponds to the "maxCatalogs" API field.
	MaxCatalogs int64 `json:"maxCatalogs"`
	// MaxNamespaces corresponds to the "maxNamespaces" API field.
	MaxNamespaces int64 `json:"maxNamespaces"`
	// MaxTables corresponds to the "maxTables" API field.
	MaxTables int64 `json:"maxTables"`
}

// StorageConfigResponseFeaturesImageTransformation represents the StorageConfigResponseFeatures.imageTransformation payload in the Supabase Management API.
type StorageConfigResponseFeaturesImageTransformation struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}

// StorageConfigResponseFeaturesPurgeCache represents the StorageConfigResponseFeatures.purgeCache payload in the Supabase Management API.
type StorageConfigResponseFeaturesPurgeCache struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}

// StorageConfigResponseFeaturesS3Protocol represents the StorageConfigResponseFeatures.s3Protocol payload in the Supabase Management API.
type StorageConfigResponseFeaturesS3Protocol struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}

// StorageConfigResponseFeaturesVectorBuckets represents the StorageConfigResponseFeatures.vectorBuckets payload in the Supabase Management API.
type StorageConfigResponseFeaturesVectorBuckets struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxBuckets corresponds to the "maxBuckets" API field.
	MaxBuckets int64 `json:"maxBuckets"`
	// MaxIndexes corresponds to the "maxIndexes" API field.
	MaxIndexes int64 `json:"maxIndexes"`
}

// StreamableFile represents the StreamableFile payload in the Supabase Management API.
type StreamableFile struct {
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes StreamableFile while preserving unknown fields in Extra.
func (x *StreamableFile) UnmarshalJSON(data []byte) error {
	type alias StreamableFile
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = StreamableFile(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes StreamableFile merged with any unknown fields preserved in Extra.
func (x StreamableFile) MarshalJSON() ([]byte, error) {
	type alias StreamableFile
	return marshalWithExtra(alias(x), x.Extra)
}

// SubdomainAvailabilityResponse represents the SubdomainAvailabilityResponse_Output payload in the Supabase Management API.
type SubdomainAvailabilityResponse struct {
	// Available corresponds to the "available" API field.
	Available bool `json:"available"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SubdomainAvailabilityResponse while preserving unknown fields in Extra.
func (x *SubdomainAvailabilityResponse) UnmarshalJSON(data []byte) error {
	type alias SubdomainAvailabilityResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SubdomainAvailabilityResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SubdomainAvailabilityResponse merged with any unknown fields preserved in Extra.
func (x SubdomainAvailabilityResponse) MarshalJSON() ([]byte, error) {
	type alias SubdomainAvailabilityResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// SupavisorConfigResponse represents the SupavisorConfigResponse_Output payload in the Supabase Management API.
type SupavisorConfigResponse struct {
	// ConnectionString is use connection_string instead.
	ConnectionString string `json:"connectionString"`
	// ConnectionString2 corresponds to the "connection_string" API field.
	ConnectionString2 Secret `json:"connection_string"`
	// DatabaseType corresponds to the "database_type" API field.
	DatabaseType string `json:"database_type"`
	// DBHost corresponds to the "db_host" API field.
	DBHost string `json:"db_host"`
	// DBName corresponds to the "db_name" API field.
	DBName string `json:"db_name"`
	// DBPort corresponds to the "db_port" API field.
	DBPort int64 `json:"db_port"`
	// DBUser corresponds to the "db_user" API field.
	DBUser string `json:"db_user"`
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize int64 `json:"default_pool_size,omitempty"`
	// Identifier corresponds to the "identifier" API field.
	Identifier string `json:"identifier"`
	// IsUsingScramAuth corresponds to the "is_using_scram_auth" API field.
	IsUsingScramAuth bool `json:"is_using_scram_auth"`
	// MaxClientConn corresponds to the "max_client_conn" API field.
	MaxClientConn int64 `json:"max_client_conn,omitempty"`
	// PoolMode corresponds to the "pool_mode" API field.
	PoolMode string `json:"pool_mode"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes SupavisorConfigResponse while preserving unknown fields in Extra.
func (x *SupavisorConfigResponse) UnmarshalJSON(data []byte) error {
	type alias SupavisorConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = SupavisorConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes SupavisorConfigResponse merged with any unknown fields preserved in Extra.
func (x SupavisorConfigResponse) MarshalJSON() ([]byte, error) {
	type alias SupavisorConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// ThirdPartyAuth represents the ThirdPartyAuth_Output payload in the Supabase Management API.
type ThirdPartyAuth struct {
	// CustomJWKS is deprecated: has no effect. Signing keys are only resolved from `jwks_url` or `oidc_issuer_url`.
	CustomJWKS json.RawMessage `json:"custom_jwks,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// InsertedAt corresponds to the "inserted_at" API field.
	InsertedAt string `json:"inserted_at"`
	// JWKSURL corresponds to the "jwks_url" API field.
	JWKSURL string `json:"jwks_url,omitempty"`
	// OIDCIssuerURL corresponds to the "oidc_issuer_url" API field.
	OIDCIssuerURL string `json:"oidc_issuer_url,omitempty"`
	// ResolvedAt corresponds to the "resolved_at" API field.
	ResolvedAt string `json:"resolved_at,omitempty"`
	// ResolvedJWKS corresponds to the "resolved_jwks" API field.
	ResolvedJWKS json.RawMessage `json:"resolved_jwks,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes ThirdPartyAuth while preserving unknown fields in Extra.
func (x *ThirdPartyAuth) UnmarshalJSON(data []byte) error {
	type alias ThirdPartyAuth
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = ThirdPartyAuth(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes ThirdPartyAuth merged with any unknown fields preserved in Extra.
func (x ThirdPartyAuth) MarshalJSON() ([]byte, error) {
	type alias ThirdPartyAuth
	return marshalWithExtra(alias(x), x.Extra)
}

// TypescriptResponse represents the TypescriptResponse_Output payload in the Supabase Management API.
type TypescriptResponse struct {
	// Types corresponds to the "types" API field.
	Types string `json:"types"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes TypescriptResponse while preserving unknown fields in Extra.
func (x *TypescriptResponse) UnmarshalJSON(data []byte) error {
	type alias TypescriptResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = TypescriptResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes TypescriptResponse merged with any unknown fields preserved in Extra.
func (x TypescriptResponse) MarshalJSON() ([]byte, error) {
	type alias TypescriptResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// UndoBody represents the V1UndoBody payload in the Supabase Management API.
type UndoBody struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// UpdateAPIKeyBody represents the UpdateApiKeyBody payload in the Supabase Management API.
type UpdateAPIKeyBody struct {
	// Description corresponds to the "description" API field.
	Description *string `json:"description,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// SecretJWTTemplate corresponds to the "secret_jwt_template" API field.
	SecretJWTTemplate map[string]json.RawMessage `json:"secret_jwt_template,omitempty"`
}

// UpdateAuthConfigBody represents the UpdateAuthConfigBody payload in the Supabase Management API.
type UpdateAuthConfigBody struct {
	// APIMaxRequestDuration corresponds to the "api_max_request_duration" API field.
	APIMaxRequestDuration *int64 `json:"api_max_request_duration,omitempty"`
	// CustomOAUTHEnabled corresponds to the "custom_oauth_enabled" API field.
	CustomOAUTHEnabled *bool `json:"custom_oauth_enabled,omitempty"`
	// DBMaxPoolSize corresponds to the "db_max_pool_size" API field.
	DBMaxPoolSize *int64 `json:"db_max_pool_size,omitempty"`
	// DBMaxPoolSizeUnit corresponds to the "db_max_pool_size_unit" API field.
	DBMaxPoolSizeUnit *string `json:"db_max_pool_size_unit,omitempty"`
	// DisableSignup corresponds to the "disable_signup" API field.
	DisableSignup *bool `json:"disable_signup,omitempty"`
	// ExternalAnonymousUsersEnabled corresponds to the "external_anonymous_users_enabled" API field.
	ExternalAnonymousUsersEnabled *bool `json:"external_anonymous_users_enabled,omitempty"`
	// ExternalAppleAdditionalClientIDS corresponds to the "external_apple_additional_client_ids" API field.
	ExternalAppleAdditionalClientIDS *string `json:"external_apple_additional_client_ids,omitempty"`
	// ExternalAppleClientID corresponds to the "external_apple_client_id" API field.
	ExternalAppleClientID *string `json:"external_apple_client_id,omitempty"`
	// ExternalAppleEmailOptional corresponds to the "external_apple_email_optional" API field.
	ExternalAppleEmailOptional *bool `json:"external_apple_email_optional,omitempty"`
	// ExternalAppleEnabled corresponds to the "external_apple_enabled" API field.
	ExternalAppleEnabled *bool `json:"external_apple_enabled,omitempty"`
	// ExternalAppleSecret corresponds to the "external_apple_secret" API field.
	ExternalAppleSecret Secret `json:"external_apple_secret,omitzero"`
	// ExternalAzureClientID corresponds to the "external_azure_client_id" API field.
	ExternalAzureClientID *string `json:"external_azure_client_id,omitempty"`
	// ExternalAzureEmailOptional corresponds to the "external_azure_email_optional" API field.
	ExternalAzureEmailOptional *bool `json:"external_azure_email_optional,omitempty"`
	// ExternalAzureEnabled corresponds to the "external_azure_enabled" API field.
	ExternalAzureEnabled *bool `json:"external_azure_enabled,omitempty"`
	// ExternalAzureSecret corresponds to the "external_azure_secret" API field.
	ExternalAzureSecret Secret `json:"external_azure_secret,omitzero"`
	// ExternalAzureURL corresponds to the "external_azure_url" API field.
	ExternalAzureURL *string `json:"external_azure_url,omitempty"`
	// ExternalBitbucketClientID corresponds to the "external_bitbucket_client_id" API field.
	ExternalBitbucketClientID *string `json:"external_bitbucket_client_id,omitempty"`
	// ExternalBitbucketEmailOptional corresponds to the "external_bitbucket_email_optional" API field.
	ExternalBitbucketEmailOptional *bool `json:"external_bitbucket_email_optional,omitempty"`
	// ExternalBitbucketEnabled corresponds to the "external_bitbucket_enabled" API field.
	ExternalBitbucketEnabled *bool `json:"external_bitbucket_enabled,omitempty"`
	// ExternalBitbucketSecret corresponds to the "external_bitbucket_secret" API field.
	ExternalBitbucketSecret Secret `json:"external_bitbucket_secret,omitzero"`
	// ExternalDiscordClientID corresponds to the "external_discord_client_id" API field.
	ExternalDiscordClientID *string `json:"external_discord_client_id,omitempty"`
	// ExternalDiscordEmailOptional corresponds to the "external_discord_email_optional" API field.
	ExternalDiscordEmailOptional *bool `json:"external_discord_email_optional,omitempty"`
	// ExternalDiscordEnabled corresponds to the "external_discord_enabled" API field.
	ExternalDiscordEnabled *bool `json:"external_discord_enabled,omitempty"`
	// ExternalDiscordSecret corresponds to the "external_discord_secret" API field.
	ExternalDiscordSecret Secret `json:"external_discord_secret,omitzero"`
	// ExternalEmailEnabled corresponds to the "external_email_enabled" API field.
	ExternalEmailEnabled *bool `json:"external_email_enabled,omitempty"`
	// ExternalEmailMagicLinkDisabled corresponds to the "external_email_magic_link_disabled" API field.
	ExternalEmailMagicLinkDisabled *bool `json:"external_email_magic_link_disabled,omitempty"`
	// ExternalFacebookClientID corresponds to the "external_facebook_client_id" API field.
	ExternalFacebookClientID *string `json:"external_facebook_client_id,omitempty"`
	// ExternalFacebookEmailOptional corresponds to the "external_facebook_email_optional" API field.
	ExternalFacebookEmailOptional *bool `json:"external_facebook_email_optional,omitempty"`
	// ExternalFacebookEnabled corresponds to the "external_facebook_enabled" API field.
	ExternalFacebookEnabled *bool `json:"external_facebook_enabled,omitempty"`
	// ExternalFacebookSecret corresponds to the "external_facebook_secret" API field.
	ExternalFacebookSecret Secret `json:"external_facebook_secret,omitzero"`
	// ExternalFigmaClientID corresponds to the "external_figma_client_id" API field.
	ExternalFigmaClientID *string `json:"external_figma_client_id,omitempty"`
	// ExternalFigmaEmailOptional corresponds to the "external_figma_email_optional" API field.
	ExternalFigmaEmailOptional *bool `json:"external_figma_email_optional,omitempty"`
	// ExternalFigmaEnabled corresponds to the "external_figma_enabled" API field.
	ExternalFigmaEnabled *bool `json:"external_figma_enabled,omitempty"`
	// ExternalFigmaSecret corresponds to the "external_figma_secret" API field.
	ExternalFigmaSecret Secret `json:"external_figma_secret,omitzero"`
	// ExternalGithubClientID corresponds to the "external_github_client_id" API field.
	ExternalGithubClientID *string `json:"external_github_client_id,omitempty"`
	// ExternalGithubEmailOptional corresponds to the "external_github_email_optional" API field.
	ExternalGithubEmailOptional *bool `json:"external_github_email_optional,omitempty"`
	// ExternalGithubEnabled corresponds to the "external_github_enabled" API field.
	ExternalGithubEnabled *bool `json:"external_github_enabled,omitempty"`
	// ExternalGithubSecret corresponds to the "external_github_secret" API field.
	ExternalGithubSecret Secret `json:"external_github_secret,omitzero"`
	// ExternalGitlabClientID corresponds to the "external_gitlab_client_id" API field.
	ExternalGitlabClientID *string `json:"external_gitlab_client_id,omitempty"`
	// ExternalGitlabEmailOptional corresponds to the "external_gitlab_email_optional" API field.
	ExternalGitlabEmailOptional *bool `json:"external_gitlab_email_optional,omitempty"`
	// ExternalGitlabEnabled corresponds to the "external_gitlab_enabled" API field.
	ExternalGitlabEnabled *bool `json:"external_gitlab_enabled,omitempty"`
	// ExternalGitlabSecret corresponds to the "external_gitlab_secret" API field.
	ExternalGitlabSecret Secret `json:"external_gitlab_secret,omitzero"`
	// ExternalGitlabURL corresponds to the "external_gitlab_url" API field.
	ExternalGitlabURL *string `json:"external_gitlab_url,omitempty"`
	// ExternalGoogleAdditionalClientIDS corresponds to the "external_google_additional_client_ids" API field.
	ExternalGoogleAdditionalClientIDS *string `json:"external_google_additional_client_ids,omitempty"`
	// ExternalGoogleClientID corresponds to the "external_google_client_id" API field.
	ExternalGoogleClientID *string `json:"external_google_client_id,omitempty"`
	// ExternalGoogleEmailOptional corresponds to the "external_google_email_optional" API field.
	ExternalGoogleEmailOptional *bool `json:"external_google_email_optional,omitempty"`
	// ExternalGoogleEnabled corresponds to the "external_google_enabled" API field.
	ExternalGoogleEnabled *bool `json:"external_google_enabled,omitempty"`
	// ExternalGoogleSecret corresponds to the "external_google_secret" API field.
	ExternalGoogleSecret Secret `json:"external_google_secret,omitzero"`
	// ExternalGoogleSkipNonceCheck corresponds to the "external_google_skip_nonce_check" API field.
	ExternalGoogleSkipNonceCheck *bool `json:"external_google_skip_nonce_check,omitempty"`
	// ExternalKakaoClientID corresponds to the "external_kakao_client_id" API field.
	ExternalKakaoClientID *string `json:"external_kakao_client_id,omitempty"`
	// ExternalKakaoEmailOptional corresponds to the "external_kakao_email_optional" API field.
	ExternalKakaoEmailOptional *bool `json:"external_kakao_email_optional,omitempty"`
	// ExternalKakaoEnabled corresponds to the "external_kakao_enabled" API field.
	ExternalKakaoEnabled *bool `json:"external_kakao_enabled,omitempty"`
	// ExternalKakaoSecret corresponds to the "external_kakao_secret" API field.
	ExternalKakaoSecret Secret `json:"external_kakao_secret,omitzero"`
	// ExternalKeycloakClientID corresponds to the "external_keycloak_client_id" API field.
	ExternalKeycloakClientID *string `json:"external_keycloak_client_id,omitempty"`
	// ExternalKeycloakEmailOptional corresponds to the "external_keycloak_email_optional" API field.
	ExternalKeycloakEmailOptional *bool `json:"external_keycloak_email_optional,omitempty"`
	// ExternalKeycloakEnabled corresponds to the "external_keycloak_enabled" API field.
	ExternalKeycloakEnabled *bool `json:"external_keycloak_enabled,omitempty"`
	// ExternalKeycloakSecret corresponds to the "external_keycloak_secret" API field.
	ExternalKeycloakSecret Secret `json:"external_keycloak_secret,omitzero"`
	// ExternalKeycloakURL corresponds to the "external_keycloak_url" API field.
	ExternalKeycloakURL *string `json:"external_keycloak_url,omitempty"`
	// ExternalLinkedinOIDCClientID corresponds to the "external_linkedin_oidc_client_id" API field.
	ExternalLinkedinOIDCClientID *string `json:"external_linkedin_oidc_client_id,omitempty"`
	// ExternalLinkedinOIDCEmailOptional corresponds to the "external_linkedin_oidc_email_optional" API field.
	ExternalLinkedinOIDCEmailOptional *bool `json:"external_linkedin_oidc_email_optional,omitempty"`
	// ExternalLinkedinOIDCEnabled corresponds to the "external_linkedin_oidc_enabled" API field.
	ExternalLinkedinOIDCEnabled *bool `json:"external_linkedin_oidc_enabled,omitempty"`
	// ExternalLinkedinOIDCSecret corresponds to the "external_linkedin_oidc_secret" API field.
	ExternalLinkedinOIDCSecret Secret `json:"external_linkedin_oidc_secret,omitzero"`
	// ExternalNotionClientID corresponds to the "external_notion_client_id" API field.
	ExternalNotionClientID *string `json:"external_notion_client_id,omitempty"`
	// ExternalNotionEmailOptional corresponds to the "external_notion_email_optional" API field.
	ExternalNotionEmailOptional *bool `json:"external_notion_email_optional,omitempty"`
	// ExternalNotionEnabled corresponds to the "external_notion_enabled" API field.
	ExternalNotionEnabled *bool `json:"external_notion_enabled,omitempty"`
	// ExternalNotionSecret corresponds to the "external_notion_secret" API field.
	ExternalNotionSecret Secret `json:"external_notion_secret,omitzero"`
	// ExternalPhoneEnabled corresponds to the "external_phone_enabled" API field.
	ExternalPhoneEnabled *bool `json:"external_phone_enabled,omitempty"`
	// ExternalSlackClientID corresponds to the "external_slack_client_id" API field.
	ExternalSlackClientID *string `json:"external_slack_client_id,omitempty"`
	// ExternalSlackEmailOptional corresponds to the "external_slack_email_optional" API field.
	ExternalSlackEmailOptional *bool `json:"external_slack_email_optional,omitempty"`
	// ExternalSlackEnabled corresponds to the "external_slack_enabled" API field.
	ExternalSlackEnabled *bool `json:"external_slack_enabled,omitempty"`
	// ExternalSlackOIDCClientID corresponds to the "external_slack_oidc_client_id" API field.
	ExternalSlackOIDCClientID *string `json:"external_slack_oidc_client_id,omitempty"`
	// ExternalSlackOIDCEmailOptional corresponds to the "external_slack_oidc_email_optional" API field.
	ExternalSlackOIDCEmailOptional *bool `json:"external_slack_oidc_email_optional,omitempty"`
	// ExternalSlackOIDCEnabled corresponds to the "external_slack_oidc_enabled" API field.
	ExternalSlackOIDCEnabled *bool `json:"external_slack_oidc_enabled,omitempty"`
	// ExternalSlackOIDCSecret corresponds to the "external_slack_oidc_secret" API field.
	ExternalSlackOIDCSecret Secret `json:"external_slack_oidc_secret,omitzero"`
	// ExternalSlackSecret corresponds to the "external_slack_secret" API field.
	ExternalSlackSecret Secret `json:"external_slack_secret,omitzero"`
	// ExternalSpotifyClientID corresponds to the "external_spotify_client_id" API field.
	ExternalSpotifyClientID *string `json:"external_spotify_client_id,omitempty"`
	// ExternalSpotifyEmailOptional corresponds to the "external_spotify_email_optional" API field.
	ExternalSpotifyEmailOptional *bool `json:"external_spotify_email_optional,omitempty"`
	// ExternalSpotifyEnabled corresponds to the "external_spotify_enabled" API field.
	ExternalSpotifyEnabled *bool `json:"external_spotify_enabled,omitempty"`
	// ExternalSpotifySecret corresponds to the "external_spotify_secret" API field.
	ExternalSpotifySecret Secret `json:"external_spotify_secret,omitzero"`
	// ExternalTwitchClientID corresponds to the "external_twitch_client_id" API field.
	ExternalTwitchClientID *string `json:"external_twitch_client_id,omitempty"`
	// ExternalTwitchEmailOptional corresponds to the "external_twitch_email_optional" API field.
	ExternalTwitchEmailOptional *bool `json:"external_twitch_email_optional,omitempty"`
	// ExternalTwitchEnabled corresponds to the "external_twitch_enabled" API field.
	ExternalTwitchEnabled *bool `json:"external_twitch_enabled,omitempty"`
	// ExternalTwitchSecret corresponds to the "external_twitch_secret" API field.
	ExternalTwitchSecret Secret `json:"external_twitch_secret,omitzero"`
	// ExternalTwitterClientID corresponds to the "external_twitter_client_id" API field.
	ExternalTwitterClientID *string `json:"external_twitter_client_id,omitempty"`
	// ExternalTwitterEmailOptional corresponds to the "external_twitter_email_optional" API field.
	ExternalTwitterEmailOptional *bool `json:"external_twitter_email_optional,omitempty"`
	// ExternalTwitterEnabled corresponds to the "external_twitter_enabled" API field.
	ExternalTwitterEnabled *bool `json:"external_twitter_enabled,omitempty"`
	// ExternalTwitterSecret corresponds to the "external_twitter_secret" API field.
	ExternalTwitterSecret Secret `json:"external_twitter_secret,omitzero"`
	// ExternalWeb3EthereumEnabled corresponds to the "external_web3_ethereum_enabled" API field.
	ExternalWeb3EthereumEnabled *bool `json:"external_web3_ethereum_enabled,omitempty"`
	// ExternalWeb3SolanaEnabled corresponds to the "external_web3_solana_enabled" API field.
	ExternalWeb3SolanaEnabled *bool `json:"external_web3_solana_enabled,omitempty"`
	// ExternalWorkosClientID corresponds to the "external_workos_client_id" API field.
	ExternalWorkosClientID *string `json:"external_workos_client_id,omitempty"`
	// ExternalWorkosEnabled corresponds to the "external_workos_enabled" API field.
	ExternalWorkosEnabled *bool `json:"external_workos_enabled,omitempty"`
	// ExternalWorkosSecret corresponds to the "external_workos_secret" API field.
	ExternalWorkosSecret Secret `json:"external_workos_secret,omitzero"`
	// ExternalWorkosURL corresponds to the "external_workos_url" API field.
	ExternalWorkosURL *string `json:"external_workos_url,omitempty"`
	// ExternalXClientID corresponds to the "external_x_client_id" API field.
	ExternalXClientID *string `json:"external_x_client_id,omitempty"`
	// ExternalXEmailOptional corresponds to the "external_x_email_optional" API field.
	ExternalXEmailOptional *bool `json:"external_x_email_optional,omitempty"`
	// ExternalXEnabled corresponds to the "external_x_enabled" API field.
	ExternalXEnabled *bool `json:"external_x_enabled,omitempty"`
	// ExternalXSecret corresponds to the "external_x_secret" API field.
	ExternalXSecret Secret `json:"external_x_secret,omitzero"`
	// ExternalZoomClientID corresponds to the "external_zoom_client_id" API field.
	ExternalZoomClientID *string `json:"external_zoom_client_id,omitempty"`
	// ExternalZoomEmailOptional corresponds to the "external_zoom_email_optional" API field.
	ExternalZoomEmailOptional *bool `json:"external_zoom_email_optional,omitempty"`
	// ExternalZoomEnabled corresponds to the "external_zoom_enabled" API field.
	ExternalZoomEnabled *bool `json:"external_zoom_enabled,omitempty"`
	// ExternalZoomSecret corresponds to the "external_zoom_secret" API field.
	ExternalZoomSecret Secret `json:"external_zoom_secret,omitzero"`
	// HookAfterUserCreatedEnabled corresponds to the "hook_after_user_created_enabled" API field.
	HookAfterUserCreatedEnabled *bool `json:"hook_after_user_created_enabled,omitempty"`
	// HookAfterUserCreatedSecrets corresponds to the "hook_after_user_created_secrets" API field.
	HookAfterUserCreatedSecrets Secret `json:"hook_after_user_created_secrets,omitzero"`
	// HookAfterUserCreatedURI corresponds to the "hook_after_user_created_uri" API field.
	HookAfterUserCreatedURI *string `json:"hook_after_user_created_uri,omitempty"`
	// HookBeforeUserCreatedEnabled corresponds to the "hook_before_user_created_enabled" API field.
	HookBeforeUserCreatedEnabled *bool `json:"hook_before_user_created_enabled,omitempty"`
	// HookBeforeUserCreatedSecrets corresponds to the "hook_before_user_created_secrets" API field.
	HookBeforeUserCreatedSecrets Secret `json:"hook_before_user_created_secrets,omitzero"`
	// HookBeforeUserCreatedURI corresponds to the "hook_before_user_created_uri" API field.
	HookBeforeUserCreatedURI *string `json:"hook_before_user_created_uri,omitempty"`
	// HookCustomAccessTokenEnabled corresponds to the "hook_custom_access_token_enabled" API field.
	HookCustomAccessTokenEnabled *bool `json:"hook_custom_access_token_enabled,omitempty"`
	// HookCustomAccessTokenSecrets corresponds to the "hook_custom_access_token_secrets" API field.
	HookCustomAccessTokenSecrets Secret `json:"hook_custom_access_token_secrets,omitzero"`
	// HookCustomAccessTokenURI corresponds to the "hook_custom_access_token_uri" API field.
	HookCustomAccessTokenURI *string `json:"hook_custom_access_token_uri,omitempty"`
	// HookMFAVerificationAttemptEnabled corresponds to the "hook_mfa_verification_attempt_enabled" API field.
	HookMFAVerificationAttemptEnabled *bool `json:"hook_mfa_verification_attempt_enabled,omitempty"`
	// HookMFAVerificationAttemptSecrets corresponds to the "hook_mfa_verification_attempt_secrets" API field.
	HookMFAVerificationAttemptSecrets Secret `json:"hook_mfa_verification_attempt_secrets,omitzero"`
	// HookMFAVerificationAttemptURI corresponds to the "hook_mfa_verification_attempt_uri" API field.
	HookMFAVerificationAttemptURI *string `json:"hook_mfa_verification_attempt_uri,omitempty"`
	// HookPasswordVerificationAttemptEnabled corresponds to the "hook_password_verification_attempt_enabled" API field.
	HookPasswordVerificationAttemptEnabled *bool `json:"hook_password_verification_attempt_enabled,omitempty"`
	// HookPasswordVerificationAttemptSecrets corresponds to the "hook_password_verification_attempt_secrets" API field.
	HookPasswordVerificationAttemptSecrets Secret `json:"hook_password_verification_attempt_secrets,omitzero"`
	// HookPasswordVerificationAttemptURI corresponds to the "hook_password_verification_attempt_uri" API field.
	HookPasswordVerificationAttemptURI *string `json:"hook_password_verification_attempt_uri,omitempty"`
	// HookSendEmailEnabled corresponds to the "hook_send_email_enabled" API field.
	HookSendEmailEnabled *bool `json:"hook_send_email_enabled,omitempty"`
	// HookSendEmailSecrets corresponds to the "hook_send_email_secrets" API field.
	HookSendEmailSecrets Secret `json:"hook_send_email_secrets,omitzero"`
	// HookSendEmailURI corresponds to the "hook_send_email_uri" API field.
	HookSendEmailURI *string `json:"hook_send_email_uri,omitempty"`
	// HookSendSMSEnabled corresponds to the "hook_send_sms_enabled" API field.
	HookSendSMSEnabled *bool `json:"hook_send_sms_enabled,omitempty"`
	// HookSendSMSSecrets corresponds to the "hook_send_sms_secrets" API field.
	HookSendSMSSecrets Secret `json:"hook_send_sms_secrets,omitzero"`
	// HookSendSMSURI corresponds to the "hook_send_sms_uri" API field.
	HookSendSMSURI *string `json:"hook_send_sms_uri,omitempty"`
	// JWTExp corresponds to the "jwt_exp" API field.
	JWTExp *int64 `json:"jwt_exp,omitempty"`
	// MailerAllowUnverifiedEmailSignIns corresponds to the "mailer_allow_unverified_email_sign_ins" API field.
	MailerAllowUnverifiedEmailSignIns *bool `json:"mailer_allow_unverified_email_sign_ins,omitempty"`
	// MailerAutoconfirm corresponds to the "mailer_autoconfirm" API field.
	MailerAutoconfirm *bool `json:"mailer_autoconfirm,omitempty"`
	// MailerNotificationsEmailChangedEnabled corresponds to the "mailer_notifications_email_changed_enabled" API field.
	MailerNotificationsEmailChangedEnabled *bool `json:"mailer_notifications_email_changed_enabled,omitempty"`
	// MailerNotificationsIdentityLinkedEnabled corresponds to the "mailer_notifications_identity_linked_enabled" API field.
	MailerNotificationsIdentityLinkedEnabled *bool `json:"mailer_notifications_identity_linked_enabled,omitempty"`
	// MailerNotificationsIdentityUnlinkedEnabled corresponds to the "mailer_notifications_identity_unlinked_enabled" API field.
	MailerNotificationsIdentityUnlinkedEnabled *bool `json:"mailer_notifications_identity_unlinked_enabled,omitempty"`
	// MailerNotificationsMFAFactorEnrolledEnabled corresponds to the "mailer_notifications_mfa_factor_enrolled_enabled" API field.
	MailerNotificationsMFAFactorEnrolledEnabled *bool `json:"mailer_notifications_mfa_factor_enrolled_enabled,omitempty"`
	// MailerNotificationsMFAFactorUnenrolledEnabled corresponds to the "mailer_notifications_mfa_factor_unenrolled_enabled" API field.
	MailerNotificationsMFAFactorUnenrolledEnabled *bool `json:"mailer_notifications_mfa_factor_unenrolled_enabled,omitempty"`
	// MailerNotificationsPasswordChangedEnabled corresponds to the "mailer_notifications_password_changed_enabled" API field.
	MailerNotificationsPasswordChangedEnabled *bool `json:"mailer_notifications_password_changed_enabled,omitempty"`
	// MailerNotificationsPhoneChangedEnabled corresponds to the "mailer_notifications_phone_changed_enabled" API field.
	MailerNotificationsPhoneChangedEnabled *bool `json:"mailer_notifications_phone_changed_enabled,omitempty"`
	// MailerOTPExp corresponds to the "mailer_otp_exp" API field.
	MailerOTPExp *int64 `json:"mailer_otp_exp,omitempty"`
	// MailerOTPLength corresponds to the "mailer_otp_length" API field.
	MailerOTPLength *int64 `json:"mailer_otp_length,omitempty"`
	// MailerSecureEmailChangeEnabled corresponds to the "mailer_secure_email_change_enabled" API field.
	MailerSecureEmailChangeEnabled *bool `json:"mailer_secure_email_change_enabled,omitempty"`
	// MailerSubjectsConfirmation corresponds to the "mailer_subjects_confirmation" API field.
	MailerSubjectsConfirmation *string `json:"mailer_subjects_confirmation,omitempty"`
	// MailerSubjectsEmailChange corresponds to the "mailer_subjects_email_change" API field.
	MailerSubjectsEmailChange *string `json:"mailer_subjects_email_change,omitempty"`
	// MailerSubjectsEmailChangedNotification corresponds to the "mailer_subjects_email_changed_notification" API field.
	MailerSubjectsEmailChangedNotification *string `json:"mailer_subjects_email_changed_notification,omitempty"`
	// MailerSubjectsIdentityLinkedNotification corresponds to the "mailer_subjects_identity_linked_notification" API field.
	MailerSubjectsIdentityLinkedNotification *string `json:"mailer_subjects_identity_linked_notification,omitempty"`
	// MailerSubjectsIdentityUnlinkedNotification corresponds to the "mailer_subjects_identity_unlinked_notification" API field.
	MailerSubjectsIdentityUnlinkedNotification *string `json:"mailer_subjects_identity_unlinked_notification,omitempty"`
	// MailerSubjectsInvite corresponds to the "mailer_subjects_invite" API field.
	MailerSubjectsInvite *string `json:"mailer_subjects_invite,omitempty"`
	// MailerSubjectsMagicLink corresponds to the "mailer_subjects_magic_link" API field.
	MailerSubjectsMagicLink *string `json:"mailer_subjects_magic_link,omitempty"`
	// MailerSubjectsMFAFactorEnrolledNotification corresponds to the "mailer_subjects_mfa_factor_enrolled_notification" API field.
	MailerSubjectsMFAFactorEnrolledNotification *string `json:"mailer_subjects_mfa_factor_enrolled_notification,omitempty"`
	// MailerSubjectsMFAFactorUnenrolledNotification corresponds to the "mailer_subjects_mfa_factor_unenrolled_notification" API field.
	MailerSubjectsMFAFactorUnenrolledNotification *string `json:"mailer_subjects_mfa_factor_unenrolled_notification,omitempty"`
	// MailerSubjectsPasswordChangedNotification corresponds to the "mailer_subjects_password_changed_notification" API field.
	MailerSubjectsPasswordChangedNotification *string `json:"mailer_subjects_password_changed_notification,omitempty"`
	// MailerSubjectsPhoneChangedNotification corresponds to the "mailer_subjects_phone_changed_notification" API field.
	MailerSubjectsPhoneChangedNotification *string `json:"mailer_subjects_phone_changed_notification,omitempty"`
	// MailerSubjectsReauthentication corresponds to the "mailer_subjects_reauthentication" API field.
	MailerSubjectsReauthentication *string `json:"mailer_subjects_reauthentication,omitempty"`
	// MailerSubjectsRecovery corresponds to the "mailer_subjects_recovery" API field.
	MailerSubjectsRecovery *string `json:"mailer_subjects_recovery,omitempty"`
	// MailerTemplatesConfirmationContent corresponds to the "mailer_templates_confirmation_content" API field.
	MailerTemplatesConfirmationContent *string `json:"mailer_templates_confirmation_content,omitempty"`
	// MailerTemplatesEmailChangeContent corresponds to the "mailer_templates_email_change_content" API field.
	MailerTemplatesEmailChangeContent *string `json:"mailer_templates_email_change_content,omitempty"`
	// MailerTemplatesEmailChangedNotificationContent corresponds to the "mailer_templates_email_changed_notification_content" API field.
	MailerTemplatesEmailChangedNotificationContent *string `json:"mailer_templates_email_changed_notification_content,omitempty"`
	// MailerTemplatesIdentityLinkedNotificationContent corresponds to the "mailer_templates_identity_linked_notification_content" API field.
	MailerTemplatesIdentityLinkedNotificationContent *string `json:"mailer_templates_identity_linked_notification_content,omitempty"`
	// MailerTemplatesIdentityUnlinkedNotificationContent corresponds to the "mailer_templates_identity_unlinked_notification_content" API field.
	MailerTemplatesIdentityUnlinkedNotificationContent *string `json:"mailer_templates_identity_unlinked_notification_content,omitempty"`
	// MailerTemplatesInviteContent corresponds to the "mailer_templates_invite_content" API field.
	MailerTemplatesInviteContent *string `json:"mailer_templates_invite_content,omitempty"`
	// MailerTemplatesMagicLinkContent corresponds to the "mailer_templates_magic_link_content" API field.
	MailerTemplatesMagicLinkContent *string `json:"mailer_templates_magic_link_content,omitempty"`
	// MailerTemplatesMFAFactorEnrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_enrolled_notification_content" API field.
	MailerTemplatesMFAFactorEnrolledNotificationContent *string `json:"mailer_templates_mfa_factor_enrolled_notification_content,omitempty"`
	// MailerTemplatesMFAFactorUnenrolledNotificationContent corresponds to the "mailer_templates_mfa_factor_unenrolled_notification_content" API field.
	MailerTemplatesMFAFactorUnenrolledNotificationContent *string `json:"mailer_templates_mfa_factor_unenrolled_notification_content,omitempty"`
	// MailerTemplatesPasswordChangedNotificationContent corresponds to the "mailer_templates_password_changed_notification_content" API field.
	MailerTemplatesPasswordChangedNotificationContent *string `json:"mailer_templates_password_changed_notification_content,omitempty"`
	// MailerTemplatesPhoneChangedNotificationContent corresponds to the "mailer_templates_phone_changed_notification_content" API field.
	MailerTemplatesPhoneChangedNotificationContent *string `json:"mailer_templates_phone_changed_notification_content,omitempty"`
	// MailerTemplatesReauthenticationContent corresponds to the "mailer_templates_reauthentication_content" API field.
	MailerTemplatesReauthenticationContent *string `json:"mailer_templates_reauthentication_content,omitempty"`
	// MailerTemplatesRecoveryContent corresponds to the "mailer_templates_recovery_content" API field.
	MailerTemplatesRecoveryContent *string `json:"mailer_templates_recovery_content,omitempty"`
	// MFAMaxEnrolledFactors corresponds to the "mfa_max_enrolled_factors" API field.
	MFAMaxEnrolledFactors *int64 `json:"mfa_max_enrolled_factors,omitempty"`
	// MFAPhoneEnrollEnabled corresponds to the "mfa_phone_enroll_enabled" API field.
	MFAPhoneEnrollEnabled *bool `json:"mfa_phone_enroll_enabled,omitempty"`
	// MFAPhoneMaxFrequency corresponds to the "mfa_phone_max_frequency" API field.
	MFAPhoneMaxFrequency *int64 `json:"mfa_phone_max_frequency,omitempty"`
	// MFAPhoneOTPLength corresponds to the "mfa_phone_otp_length" API field.
	MFAPhoneOTPLength *int64 `json:"mfa_phone_otp_length,omitempty"`
	// MFAPhoneTemplate corresponds to the "mfa_phone_template" API field.
	MFAPhoneTemplate *string `json:"mfa_phone_template,omitempty"`
	// MFAPhoneVerifyEnabled corresponds to the "mfa_phone_verify_enabled" API field.
	MFAPhoneVerifyEnabled *bool `json:"mfa_phone_verify_enabled,omitempty"`
	// MFATOTPEnrollEnabled corresponds to the "mfa_totp_enroll_enabled" API field.
	MFATOTPEnrollEnabled *bool `json:"mfa_totp_enroll_enabled,omitempty"`
	// MFATOTPVerifyEnabled corresponds to the "mfa_totp_verify_enabled" API field.
	MFATOTPVerifyEnabled *bool `json:"mfa_totp_verify_enabled,omitempty"`
	// MFAWebAuthnEnrollEnabled corresponds to the "mfa_web_authn_enroll_enabled" API field.
	MFAWebAuthnEnrollEnabled *bool `json:"mfa_web_authn_enroll_enabled,omitempty"`
	// MFAWebAuthnVerifyEnabled corresponds to the "mfa_web_authn_verify_enabled" API field.
	MFAWebAuthnVerifyEnabled *bool `json:"mfa_web_authn_verify_enabled,omitempty"`
	// NimbusOAUTHClientID corresponds to the "nimbus_oauth_client_id" API field.
	NimbusOAUTHClientID *string `json:"nimbus_oauth_client_id,omitempty"`
	// NimbusOAUTHClientSecret corresponds to the "nimbus_oauth_client_secret" API field.
	NimbusOAUTHClientSecret Secret `json:"nimbus_oauth_client_secret,omitzero"`
	// OAUTHServerAllowDynamicRegistration corresponds to the "oauth_server_allow_dynamic_registration" API field.
	OAUTHServerAllowDynamicRegistration *bool `json:"oauth_server_allow_dynamic_registration,omitempty"`
	// OAUTHServerAuthorizationPath corresponds to the "oauth_server_authorization_path" API field.
	OAUTHServerAuthorizationPath *string `json:"oauth_server_authorization_path,omitempty"`
	// OAUTHServerEnabled corresponds to the "oauth_server_enabled" API field.
	OAUTHServerEnabled *bool `json:"oauth_server_enabled,omitempty"`
	// PasskeyEnabled corresponds to the "passkey_enabled" API field.
	PasskeyEnabled *bool `json:"passkey_enabled,omitempty"`
	// PasswordHibpEnabled corresponds to the "password_hibp_enabled" API field.
	PasswordHibpEnabled *bool `json:"password_hibp_enabled,omitempty"`
	// PasswordMinLength corresponds to the "password_min_length" API field.
	PasswordMinLength *int64 `json:"password_min_length,omitempty"`
	// PasswordRequiredCharacters corresponds to the "password_required_characters" API field.
	PasswordRequiredCharacters *string `json:"password_required_characters,omitempty"`
	// RateLimitAnonymousUsers corresponds to the "rate_limit_anonymous_users" API field.
	RateLimitAnonymousUsers *int64 `json:"rate_limit_anonymous_users,omitempty"`
	// RateLimitEmailSent corresponds to the "rate_limit_email_sent" API field.
	RateLimitEmailSent *int64 `json:"rate_limit_email_sent,omitempty"`
	// RateLimitOTP corresponds to the "rate_limit_otp" API field.
	RateLimitOTP *int64 `json:"rate_limit_otp,omitempty"`
	// RateLimitSMSSent corresponds to the "rate_limit_sms_sent" API field.
	RateLimitSMSSent *int64 `json:"rate_limit_sms_sent,omitempty"`
	// RateLimitTokenRefresh corresponds to the "rate_limit_token_refresh" API field.
	RateLimitTokenRefresh *int64 `json:"rate_limit_token_refresh,omitempty"`
	// RateLimitVerify corresponds to the "rate_limit_verify" API field.
	RateLimitVerify *int64 `json:"rate_limit_verify,omitempty"`
	// RateLimitWeb3 corresponds to the "rate_limit_web3" API field.
	RateLimitWeb3 *int64 `json:"rate_limit_web3,omitempty"`
	// RefreshTokenRotationEnabled corresponds to the "refresh_token_rotation_enabled" API field.
	RefreshTokenRotationEnabled *bool `json:"refresh_token_rotation_enabled,omitempty"`
	// SAMLEnabled corresponds to the "saml_enabled" API field.
	SAMLEnabled *bool `json:"saml_enabled,omitempty"`
	// SAMLExternalURL corresponds to the "saml_external_url" API field.
	SAMLExternalURL *string `json:"saml_external_url,omitempty"`
	// SecurityCaptchaEnabled corresponds to the "security_captcha_enabled" API field.
	SecurityCaptchaEnabled *bool `json:"security_captcha_enabled,omitempty"`
	// SecurityCaptchaProvider corresponds to the "security_captcha_provider" API field.
	SecurityCaptchaProvider *string `json:"security_captcha_provider,omitempty"`
	// SecurityCaptchaSecret corresponds to the "security_captcha_secret" API field.
	SecurityCaptchaSecret Secret `json:"security_captcha_secret,omitzero"`
	// SecurityManualLinkingEnabled corresponds to the "security_manual_linking_enabled" API field.
	SecurityManualLinkingEnabled *bool `json:"security_manual_linking_enabled,omitempty"`
	// SecurityRefreshTokenReuseInterval is refresh token reuse interval in seconds. Maximum 300 seconds (5 minutes).
	SecurityRefreshTokenReuseInterval *int64 `json:"security_refresh_token_reuse_interval,omitempty"`
	// SecuritySbForwardedForEnabled corresponds to the "security_sb_forwarded_for_enabled" API field.
	SecuritySbForwardedForEnabled *bool `json:"security_sb_forwarded_for_enabled,omitempty"`
	// SecurityUpdatePasswordRequireCurrentPassword is require the user's current password when updating their password.
	SecurityUpdatePasswordRequireCurrentPassword *bool `json:"security_update_password_require_current_password,omitempty"`
	// SecurityUpdatePasswordRequireReauthentication corresponds to the "security_update_password_require_reauthentication" API field.
	SecurityUpdatePasswordRequireReauthentication *bool `json:"security_update_password_require_reauthentication,omitempty"`
	// SessionsInactivityTimeout is session inactivity timeout in hours. Maximum 8760 hours (1 year).
	SessionsInactivityTimeout *float64 `json:"sessions_inactivity_timeout,omitempty"`
	// SessionsSinglePerUser corresponds to the "sessions_single_per_user" API field.
	SessionsSinglePerUser *bool `json:"sessions_single_per_user,omitempty"`
	// SessionsTags corresponds to the "sessions_tags" API field.
	SessionsTags *string `json:"sessions_tags,omitempty"`
	// SessionsTimebox is session timebox in hours. Maximum 8760 hours (1 year).
	SessionsTimebox *float64 `json:"sessions_timebox,omitempty"`
	// SiteURL corresponds to the "site_url" API field.
	SiteURL *string `json:"site_url,omitempty"`
	// SMSAutoconfirm corresponds to the "sms_autoconfirm" API field.
	SMSAutoconfirm *bool `json:"sms_autoconfirm,omitempty"`
	// SMSMaxFrequency corresponds to the "sms_max_frequency" API field.
	SMSMaxFrequency *int64 `json:"sms_max_frequency,omitempty"`
	// SMSMessagebirdAccessKey corresponds to the "sms_messagebird_access_key" API field.
	SMSMessagebirdAccessKey Secret `json:"sms_messagebird_access_key,omitzero"`
	// SMSMessagebirdOriginator corresponds to the "sms_messagebird_originator" API field.
	SMSMessagebirdOriginator *string `json:"sms_messagebird_originator,omitempty"`
	// SMSOTPExp corresponds to the "sms_otp_exp" API field.
	SMSOTPExp *int64 `json:"sms_otp_exp,omitempty"`
	// SMSOTPLength corresponds to the "sms_otp_length" API field.
	SMSOTPLength *int64 `json:"sms_otp_length,omitempty"`
	// SMSProvider corresponds to the "sms_provider" API field.
	SMSProvider *string `json:"sms_provider,omitempty"`
	// SMSTemplate corresponds to the "sms_template" API field.
	SMSTemplate *string `json:"sms_template,omitempty"`
	// SMSTestOTP corresponds to the "sms_test_otp" API field.
	SMSTestOTP *string `json:"sms_test_otp,omitempty"`
	// SMSTestOTPValidUntil corresponds to the "sms_test_otp_valid_until" API field.
	SMSTestOTPValidUntil *string `json:"sms_test_otp_valid_until,omitempty"`
	// SMSTextlocalAPIKey corresponds to the "sms_textlocal_api_key" API field.
	SMSTextlocalAPIKey Secret `json:"sms_textlocal_api_key,omitzero"`
	// SMSTextlocalSender corresponds to the "sms_textlocal_sender" API field.
	SMSTextlocalSender *string `json:"sms_textlocal_sender,omitempty"`
	// SMSTwilioAccountSid corresponds to the "sms_twilio_account_sid" API field.
	SMSTwilioAccountSid *string `json:"sms_twilio_account_sid,omitempty"`
	// SMSTwilioAuthToken corresponds to the "sms_twilio_auth_token" API field.
	SMSTwilioAuthToken Secret `json:"sms_twilio_auth_token,omitzero"`
	// SMSTwilioContentSid corresponds to the "sms_twilio_content_sid" API field.
	SMSTwilioContentSid *string `json:"sms_twilio_content_sid,omitempty"`
	// SMSTwilioMessageServiceSid corresponds to the "sms_twilio_message_service_sid" API field.
	SMSTwilioMessageServiceSid *string `json:"sms_twilio_message_service_sid,omitempty"`
	// SMSTwilioVerifyAccountSid corresponds to the "sms_twilio_verify_account_sid" API field.
	SMSTwilioVerifyAccountSid *string `json:"sms_twilio_verify_account_sid,omitempty"`
	// SMSTwilioVerifyAuthToken corresponds to the "sms_twilio_verify_auth_token" API field.
	SMSTwilioVerifyAuthToken Secret `json:"sms_twilio_verify_auth_token,omitzero"`
	// SMSTwilioVerifyMessageServiceSid corresponds to the "sms_twilio_verify_message_service_sid" API field.
	SMSTwilioVerifyMessageServiceSid *string `json:"sms_twilio_verify_message_service_sid,omitempty"`
	// SMSVonageAPIKey corresponds to the "sms_vonage_api_key" API field.
	SMSVonageAPIKey Secret `json:"sms_vonage_api_key,omitzero"`
	// SMSVonageAPISecret corresponds to the "sms_vonage_api_secret" API field.
	SMSVonageAPISecret Secret `json:"sms_vonage_api_secret,omitzero"`
	// SMSVonageFrom corresponds to the "sms_vonage_from" API field.
	SMSVonageFrom *string `json:"sms_vonage_from,omitempty"`
	// SMTPAdminEmail corresponds to the "smtp_admin_email" API field.
	SMTPAdminEmail *string `json:"smtp_admin_email,omitempty"`
	// SMTPHost corresponds to the "smtp_host" API field.
	SMTPHost *string `json:"smtp_host,omitempty"`
	// SMTPMaxFrequency corresponds to the "smtp_max_frequency" API field.
	SMTPMaxFrequency *int64 `json:"smtp_max_frequency,omitempty"`
	// SMTPPass corresponds to the "smtp_pass" API field.
	SMTPPass Secret `json:"smtp_pass,omitzero"`
	// SMTPPort corresponds to the "smtp_port" API field.
	SMTPPort *string `json:"smtp_port,omitempty"`
	// SMTPSenderName corresponds to the "smtp_sender_name" API field.
	SMTPSenderName *string `json:"smtp_sender_name,omitempty"`
	// SMTPUser corresponds to the "smtp_user" API field.
	SMTPUser *string `json:"smtp_user,omitempty"`
	// URIAllowList corresponds to the "uri_allow_list" API field.
	URIAllowList *string `json:"uri_allow_list,omitempty"`
	// WebauthnRpDisplayName corresponds to the "webauthn_rp_display_name" API field.
	WebauthnRpDisplayName *string `json:"webauthn_rp_display_name,omitempty"`
	// WebauthnRpID corresponds to the "webauthn_rp_id" API field.
	WebauthnRpID *string `json:"webauthn_rp_id,omitempty"`
	// WebauthnRpOrigins corresponds to the "webauthn_rp_origins" API field.
	WebauthnRpOrigins *string `json:"webauthn_rp_origins,omitempty"`
}

// UpdateBackupScheduleBody represents the V1UpdateBackupScheduleBody payload in the Supabase Management API.
type UpdateBackupScheduleBody struct {
	// ScheduleFor is time of day to schedule daily backups, in UTC. Format: HH:MM:SS.
	ScheduleFor string `json:"schedule_for"`
}

// UpdateBranchBody represents the UpdateBranchBody payload in the Supabase Management API.
type UpdateBranchBody struct {
	// BranchName corresponds to the "branch_name" API field.
	BranchName *string `json:"branch_name,omitempty"`
	// GitBranch corresponds to the "git_branch" API field.
	GitBranch *string `json:"git_branch,omitempty"`
	// NotifyURL is hTTP endpoint to receive branch status updates.
	NotifyURL *string `json:"notify_url,omitempty"`
	// Persistent corresponds to the "persistent" API field.
	Persistent *bool `json:"persistent,omitempty"`
	// RequestReview corresponds to the "request_review" API field.
	RequestReview *bool `json:"request_review,omitempty"`
	// ResetOnPush is this field is deprecated and will be ignored. Use v1-reset-a-branch endpoint directly instead.
	ResetOnPush *bool `json:"reset_on_push,omitempty"`
	// Status corresponds to the "status" API field.
	Status *string `json:"status,omitempty"`
}

// UpdateCustomHostnameBody represents the UpdateCustomHostnameBody payload in the Supabase Management API.
type UpdateCustomHostnameBody struct {
	// CustomHostname corresponds to the "custom_hostname" API field.
	CustomHostname string `json:"custom_hostname"`
}

// UpdateCustomHostnameResponse represents the UpdateCustomHostnameResponse_Output payload in the Supabase Management API.
type UpdateCustomHostnameResponse struct {
	// CustomHostname corresponds to the "custom_hostname" API field.
	CustomHostname string `json:"custom_hostname,omitempty"`
	// Data corresponds to the "data" API field.
	Data UpdateCustomHostnameResponseData `json:"data"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UpdateCustomHostnameResponse while preserving unknown fields in Extra.
func (x *UpdateCustomHostnameResponse) UnmarshalJSON(data []byte) error {
	type alias UpdateCustomHostnameResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = UpdateCustomHostnameResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes UpdateCustomHostnameResponse merged with any unknown fields preserved in Extra.
func (x UpdateCustomHostnameResponse) MarshalJSON() ([]byte, error) {
	type alias UpdateCustomHostnameResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// UpdateCustomHostnameResponseData represents the UpdateCustomHostnameResponse.data payload in the Supabase Management API.
type UpdateCustomHostnameResponseData struct {
	// Errors corresponds to the "errors" API field.
	Errors []json.RawMessage `json:"errors"`
	// Messages corresponds to the "messages" API field.
	Messages []json.RawMessage `json:"messages"`
	// Result corresponds to the "result" API field.
	Result UpdateCustomHostnameResponseDataResult `json:"result"`
	// Success corresponds to the "success" API field.
	Success bool `json:"success"`
}

// UpdateCustomHostnameResponseDataResult represents the UpdateCustomHostnameResponseData.result payload in the Supabase Management API.
type UpdateCustomHostnameResponseDataResult struct {
	// CustomOriginServer corresponds to the "custom_origin_server" API field.
	CustomOriginServer string `json:"custom_origin_server,omitempty"`
	// Hostname corresponds to the "hostname" API field.
	Hostname string `json:"hostname"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// OwnershipVerification corresponds to the "ownership_verification" API field.
	OwnershipVerification *UpdateCustomHostnameResponseDataResultOwnershipVerification `json:"ownership_verification,omitempty"`
	// SSL corresponds to the "ssl" API field.
	SSL *UpdateCustomHostnameResponseDataResultSSL `json:"ssl,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// VerificationErrors corresponds to the "verification_errors" API field.
	VerificationErrors []string `json:"verification_errors,omitempty"`
}

// UpdateCustomHostnameResponseDataResultOwnershipVerification represents the UpdateCustomHostnameResponseDataResult.ownership_verification payload in the Supabase Management API.
type UpdateCustomHostnameResponseDataResultOwnershipVerification struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Type corresponds to the "type" API field.
	Type string `json:"type,omitempty"`
	// Value corresponds to the "value" API field.
	Value string `json:"value,omitempty"`
}

// UpdateCustomHostnameResponseDataResultSSL represents the UpdateCustomHostnameResponseDataResult.ssl payload in the Supabase Management API.
type UpdateCustomHostnameResponseDataResultSSL struct {
	// Status corresponds to the "status" API field.
	Status string `json:"status,omitempty"`
	// ValidationErrors corresponds to the "validation_errors" API field.
	ValidationErrors []UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem `json:"validation_errors,omitempty"`
	// ValidationRecords corresponds to the "validation_records" API field.
	ValidationRecords []UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem `json:"validation_records,omitempty"`
}

// UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem represents the UpdateCustomHostnameResponseDataResultSSL.validation_errorsItem payload in the Supabase Management API.
type UpdateCustomHostnameResponseDataResultSSLValidationErrorsItem struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
}

// UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem represents the UpdateCustomHostnameResponseDataResultSSL.validation_recordsItem payload in the Supabase Management API.
type UpdateCustomHostnameResponseDataResultSSLValidationRecordsItem struct {
	// TxtName corresponds to the "txt_name" API field.
	TxtName string `json:"txt_name,omitempty"`
	// TxtValue corresponds to the "txt_value" API field.
	TxtValue string `json:"txt_value,omitempty"`
}

// UpdateFunctionBodyJSON represents the V1UpdateFunctionBodyJson payload in the Supabase Management API.
type UpdateFunctionBodyJSON struct {
	// Body corresponds to the "body" API field.
	Body *string `json:"body,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// VerifyJWT corresponds to the "verify_jwt" API field.
	VerifyJWT *bool `json:"verify_jwt,omitempty"`
}

// UpdateJITAccessBody represents the UpdateJitAccessBody payload in the Supabase Management API.
type UpdateJITAccessBody struct {
	// Roles corresponds to the "roles" API field.
	Roles []UpdateJITAccessBodyRolesItem `json:"roles"`
	// UserID corresponds to the "user_id" API field.
	UserID string `json:"user_id"`
}

// UpdateJITAccessBodyRolesItem represents the UpdateJITAccessBody.rolesItem payload in the Supabase Management API.
type UpdateJITAccessBodyRolesItem struct {
	// AllowedNetworks corresponds to the "allowed_networks" API field.
	AllowedNetworks *UpdateJITAccessBodyRolesItemAllowedNetworks `json:"allowed_networks,omitempty"`
	// BranchesOnly corresponds to the "branches_only" API field.
	BranchesOnly *bool `json:"branches_only,omitempty"`
	// ExpiresAt corresponds to the "expires_at" API field.
	ExpiresAt *float64 `json:"expires_at,omitempty"`
	// Role corresponds to the "role" API field.
	Role string `json:"role"`
}

// UpdateJITAccessBodyRolesItemAllowedNetworks represents the UpdateJITAccessBodyRolesItem.allowed_networks payload in the Supabase Management API.
type UpdateJITAccessBodyRolesItemAllowedNetworks struct {
	// AllowedCIDRS corresponds to the "allowed_cidrs" API field.
	AllowedCIDRS []UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem `json:"allowed_cidrs,omitempty"`
	// AllowedCIDRSV6 corresponds to the "allowed_cidrs_v6" API field.
	AllowedCIDRSV6 []UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item `json:"allowed_cidrs_v6,omitempty"`
}

// UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem represents the UpdateJITAccessBodyRolesItemAllowedNetworks.allowed_cidrsItem payload in the Supabase Management API.
type UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSItem struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item represents the UpdateJITAccessBodyRolesItemAllowedNetworks.allowed_cidrs_v6Item payload in the Supabase Management API.
type UpdateJITAccessBodyRolesItemAllowedNetworksAllowedCIDRSV6Item struct {
	// CIDR corresponds to the "cidr" API field.
	CIDR string `json:"cidr"`
}

// UpdatePasswordBody represents the V1UpdatePasswordBody payload in the Supabase Management API.
type UpdatePasswordBody struct {
	// Password corresponds to the "password" API field.
	Password Secret `json:"password"`
}

// UpdatePasswordResponse represents the V1UpdatePasswordResponse_Output payload in the Supabase Management API.
type UpdatePasswordResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UpdatePasswordResponse while preserving unknown fields in Extra.
func (x *UpdatePasswordResponse) UnmarshalJSON(data []byte) error {
	type alias UpdatePasswordResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = UpdatePasswordResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes UpdatePasswordResponse merged with any unknown fields preserved in Extra.
func (x UpdatePasswordResponse) MarshalJSON() ([]byte, error) {
	type alias UpdatePasswordResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// UpdatePgsodiumConfigBody represents the UpdatePgsodiumConfigBody payload in the Supabase Management API.
type UpdatePgsodiumConfigBody struct {
	// RootKey is the pgsodium root key: 32 bytes, hex-encoded (64 characters).
	RootKey Secret `json:"root_key"`
}

// UpdatePostgresConfigBody represents the UpdatePostgresConfigBody payload in the Supabase Management API.
type UpdatePostgresConfigBody struct {
	// AutovacuumMaxWorkers corresponds to the "autovacuum_max_workers" API field.
	AutovacuumMaxWorkers *int64 `json:"autovacuum_max_workers,omitempty"`
	// AutovacuumWorkMem corresponds to the "autovacuum_work_mem" API field.
	AutovacuumWorkMem *string `json:"autovacuum_work_mem,omitempty"`
	// CheckpointTimeout is default unit: s.
	CheckpointTimeout *string `json:"checkpoint_timeout,omitempty"`
	// CronLogStatement corresponds to the "cron.log_statement" API field.
	CronLogStatement *bool `json:"cron.log_statement,omitempty"`
	// EffectiveCacheSize corresponds to the "effective_cache_size" API field.
	EffectiveCacheSize *string `json:"effective_cache_size,omitempty"`
	// HotStandbyFeedback corresponds to the "hot_standby_feedback" API field.
	HotStandbyFeedback *bool `json:"hot_standby_feedback,omitempty"`
	// LogAutovacuumMinDuration is default unit: ms.
	LogAutovacuumMinDuration *string `json:"log_autovacuum_min_duration,omitempty"`
	// LogCheckpoints corresponds to the "log_checkpoints" API field.
	LogCheckpoints *bool `json:"log_checkpoints,omitempty"`
	// LogConnections corresponds to the "log_connections" API field.
	LogConnections *bool `json:"log_connections,omitempty"`
	// LogDisconnections corresponds to the "log_disconnections" API field.
	LogDisconnections *bool `json:"log_disconnections,omitempty"`
	// LogDuration corresponds to the "log_duration" API field.
	LogDuration *bool `json:"log_duration,omitempty"`
	// LogLockWaits corresponds to the "log_lock_waits" API field.
	LogLockWaits *bool `json:"log_lock_waits,omitempty"`
	// LogRecoveryConflictWaits corresponds to the "log_recovery_conflict_waits" API field.
	LogRecoveryConflictWaits *bool `json:"log_recovery_conflict_waits,omitempty"`
	// LogReplicationCommands corresponds to the "log_replication_commands" API field.
	LogReplicationCommands *bool `json:"log_replication_commands,omitempty"`
	// LogStartupProgressInterval is default unit: ms.
	LogStartupProgressInterval *string `json:"log_startup_progress_interval,omitempty"`
	// LogTempFiles corresponds to the "log_temp_files" API field.
	LogTempFiles *string `json:"log_temp_files,omitempty"`
	// LogicalDecodingWorkMem corresponds to the "logical_decoding_work_mem" API field.
	LogicalDecodingWorkMem *string `json:"logical_decoding_work_mem,omitempty"`
	// MaintenanceWorkMem corresponds to the "maintenance_work_mem" API field.
	MaintenanceWorkMem *string `json:"maintenance_work_mem,omitempty"`
	// MaxConnections corresponds to the "max_connections" API field.
	MaxConnections *int64 `json:"max_connections,omitempty"`
	// MaxLocksPerTransaction corresponds to the "max_locks_per_transaction" API field.
	MaxLocksPerTransaction *int64 `json:"max_locks_per_transaction,omitempty"`
	// MaxLogicalReplicationWorkers corresponds to the "max_logical_replication_workers" API field.
	MaxLogicalReplicationWorkers *int64 `json:"max_logical_replication_workers,omitempty"`
	// MaxParallelMaintenanceWorkers corresponds to the "max_parallel_maintenance_workers" API field.
	MaxParallelMaintenanceWorkers *int64 `json:"max_parallel_maintenance_workers,omitempty"`
	// MaxParallelWorkers corresponds to the "max_parallel_workers" API field.
	MaxParallelWorkers *int64 `json:"max_parallel_workers,omitempty"`
	// MaxParallelWorkersPerGather corresponds to the "max_parallel_workers_per_gather" API field.
	MaxParallelWorkersPerGather *int64 `json:"max_parallel_workers_per_gather,omitempty"`
	// MaxReplicationSlots corresponds to the "max_replication_slots" API field.
	MaxReplicationSlots *int64 `json:"max_replication_slots,omitempty"`
	// MaxSlotWalKeepSize corresponds to the "max_slot_wal_keep_size" API field.
	MaxSlotWalKeepSize *string `json:"max_slot_wal_keep_size,omitempty"`
	// MaxStandbyArchiveDelay corresponds to the "max_standby_archive_delay" API field.
	MaxStandbyArchiveDelay *string `json:"max_standby_archive_delay,omitempty"`
	// MaxStandbyStreamingDelay corresponds to the "max_standby_streaming_delay" API field.
	MaxStandbyStreamingDelay *string `json:"max_standby_streaming_delay,omitempty"`
	// MaxSyncWorkersPerSubscription corresponds to the "max_sync_workers_per_subscription" API field.
	MaxSyncWorkersPerSubscription *int64 `json:"max_sync_workers_per_subscription,omitempty"`
	// MaxWalSenders corresponds to the "max_wal_senders" API field.
	MaxWalSenders *int64 `json:"max_wal_senders,omitempty"`
	// MaxWalSize corresponds to the "max_wal_size" API field.
	MaxWalSize *string `json:"max_wal_size,omitempty"`
	// MaxWorkerProcesses corresponds to the "max_worker_processes" API field.
	MaxWorkerProcesses *int64 `json:"max_worker_processes,omitempty"`
	// PGNetBatchSize corresponds to the "pg_net.batch_size" API field.
	PGNetBatchSize *int64 `json:"pg_net.batch_size,omitempty"`
	// PGStatStatementsMax corresponds to the "pg_stat_statements.max" API field.
	PGStatStatementsMax *int64 `json:"pg_stat_statements.max,omitempty"`
	// RestartDatabase corresponds to the "restart_database" API field.
	RestartDatabase *bool `json:"restart_database,omitempty"`
	// SessionReplicationRole corresponds to the "session_replication_role" API field.
	SessionReplicationRole *string `json:"session_replication_role,omitempty"`
	// SharedBuffers corresponds to the "shared_buffers" API field.
	SharedBuffers *string `json:"shared_buffers,omitempty"`
	// StatementTimeout is default unit: ms.
	StatementTimeout *string `json:"statement_timeout,omitempty"`
	// TrackActivityQuerySize corresponds to the "track_activity_query_size" API field.
	TrackActivityQuerySize *string `json:"track_activity_query_size,omitempty"`
	// TrackCommitTimestamp corresponds to the "track_commit_timestamp" API field.
	TrackCommitTimestamp *bool `json:"track_commit_timestamp,omitempty"`
	// WalKeepSize corresponds to the "wal_keep_size" API field.
	WalKeepSize *string `json:"wal_keep_size,omitempty"`
	// WalSenderTimeout is default unit: ms.
	WalSenderTimeout *string `json:"wal_sender_timeout,omitempty"`
	// WorkMem corresponds to the "work_mem" API field.
	WorkMem *string `json:"work_mem,omitempty"`
}

// UpdatePostgrestConfigBody represents the V1UpdatePostgrestConfigBody payload in the Supabase Management API.
type UpdatePostgrestConfigBody struct {
	// DBExtraSearchPath corresponds to the "db_extra_search_path" API field.
	DBExtraSearchPath *string `json:"db_extra_search_path,omitempty"`
	// DBPool corresponds to the "db_pool" API field.
	DBPool *int64 `json:"db_pool,omitempty"`
	// DBPoolAcquisitionTimeout corresponds to the "db_pool_acquisition_timeout" API field.
	DBPoolAcquisitionTimeout *int64 `json:"db_pool_acquisition_timeout,omitempty"`
	// DBPoolMaxIdletime corresponds to the "db_pool_max_idletime" API field.
	DBPoolMaxIdletime *int64 `json:"db_pool_max_idletime,omitempty"`
	// DBPoolMaxLifetime corresponds to the "db_pool_max_lifetime" API field.
	DBPoolMaxLifetime *int64 `json:"db_pool_max_lifetime,omitempty"`
	// DBSchema corresponds to the "db_schema" API field.
	DBSchema *string `json:"db_schema,omitempty"`
	// MaxRows corresponds to the "max_rows" API field.
	MaxRows *int64 `json:"max_rows,omitempty"`
}

// UpdateProjectBody represents the V1UpdateProjectBody payload in the Supabase Management API.
type UpdateProjectBody struct {
	// Name corresponds to the "name" API field.
	Name string `json:"name"`
}

// UpdateProviderBody represents the UpdateProviderBody payload in the Supabase Management API.
type UpdateProviderBody struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *UpdateProviderBodyAttributeMapping `json:"attribute_mapping,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []string `json:"domains,omitempty"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL *string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML *string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat *string `json:"name_id_format,omitempty"`
}

// UpdateProviderBodyAttributeMapping represents the UpdateProviderBody.attribute_mapping payload in the Supabase Management API.
type UpdateProviderBodyAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]UpdateProviderBodyAttributeMappingKeysValue `json:"keys"`
}

// UpdateProviderBodyAttributeMappingKeysValue represents the UpdateProviderBodyAttributeMapping.keysValue payload in the Supabase Management API.
type UpdateProviderBodyAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array *bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}

// UpdateProviderResponse represents the UpdateProviderResponse_Output payload in the Supabase Management API.
type UpdateProviderResponse struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domains corresponds to the "domains" API field.
	Domains []UpdateProviderResponseDomainsItem `json:"domains,omitempty"`
	// ID corresponds to the "id" API field.
	ID string `json:"id"`
	// SAML corresponds to the "saml" API field.
	SAML *UpdateProviderResponseSAML `json:"saml,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UpdateProviderResponse while preserving unknown fields in Extra.
func (x *UpdateProviderResponse) UnmarshalJSON(data []byte) error {
	type alias UpdateProviderResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = UpdateProviderResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes UpdateProviderResponse merged with any unknown fields preserved in Extra.
func (x UpdateProviderResponse) MarshalJSON() ([]byte, error) {
	type alias UpdateProviderResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// UpdateProviderResponseDomainsItem represents the UpdateProviderResponse.domainsItem payload in the Supabase Management API.
type UpdateProviderResponseDomainsItem struct {
	// CreatedAt corresponds to the "created_at" API field.
	CreatedAt string `json:"created_at,omitempty"`
	// Domain corresponds to the "domain" API field.
	Domain string `json:"domain,omitempty"`
	// UpdatedAt corresponds to the "updated_at" API field.
	UpdatedAt string `json:"updated_at,omitempty"`
}

// UpdateProviderResponseSAML represents the UpdateProviderResponse.saml payload in the Supabase Management API.
type UpdateProviderResponseSAML struct {
	// AttributeMapping corresponds to the "attribute_mapping" API field.
	AttributeMapping *UpdateProviderResponseSAMLAttributeMapping `json:"attribute_mapping,omitempty"`
	// EntityID corresponds to the "entity_id" API field.
	EntityID string `json:"entity_id"`
	// MetadataURL corresponds to the "metadata_url" API field.
	MetadataURL string `json:"metadata_url,omitempty"`
	// MetadataXML corresponds to the "metadata_xml" API field.
	MetadataXML string `json:"metadata_xml,omitempty"`
	// NameIDFormat corresponds to the "name_id_format" API field.
	NameIDFormat string `json:"name_id_format,omitempty"`
}

// UpdateProviderResponseSAMLAttributeMapping represents the UpdateProviderResponseSAML.attribute_mapping payload in the Supabase Management API.
type UpdateProviderResponseSAMLAttributeMapping struct {
	// Keys corresponds to the "keys" API field.
	Keys map[string]UpdateProviderResponseSAMLAttributeMappingKeysValue `json:"keys"`
}

// UpdateProviderResponseSAMLAttributeMappingKeysValue represents the UpdateProviderResponseSAMLAttributeMapping.keysValue payload in the Supabase Management API.
type UpdateProviderResponseSAMLAttributeMappingKeysValue struct {
	// Array corresponds to the "array" API field.
	Array bool `json:"array,omitempty"`
	// Default corresponds to the "default" API field.
	Default json.RawMessage `json:"default,omitempty"`
	// Name corresponds to the "name" API field.
	Name string `json:"name,omitempty"`
	// Names corresponds to the "names" API field.
	Names []string `json:"names,omitempty"`
}

// UpdateRealtimeConfigBody represents the UpdateRealtimeConfigBody payload in the Supabase Management API.
type UpdateRealtimeConfigBody struct {
	// ConnectionPool is sets connection pool size for Realtime Authorization.
	ConnectionPool *int64 `json:"connection_pool,omitempty"`
	// MaxBytesPerSecond is sets maximum number of bytes per second rate per channel limit.
	MaxBytesPerSecond *int64 `json:"max_bytes_per_second,omitempty"`
	// MaxChannelsPerClient is sets maximum number of channels per client rate limit.
	MaxChannelsPerClient *int64 `json:"max_channels_per_client,omitempty"`
	// MaxConcurrentUsers is sets maximum number of concurrent users rate limit.
	MaxConcurrentUsers *int64 `json:"max_concurrent_users,omitempty"`
	// MaxEventsPerSecond is sets maximum number of events per second rate per channel limit.
	MaxEventsPerSecond *int64 `json:"max_events_per_second,omitempty"`
	// MaxJoinsPerSecond is sets maximum number of joins per second rate limit.
	MaxJoinsPerSecond *int64 `json:"max_joins_per_second,omitempty"`
	// MaxPayloadSizeInKB is sets maximum number of payload size in KB rate limit.
	MaxPayloadSizeInKB *int64 `json:"max_payload_size_in_kb,omitempty"`
	// MaxPresenceEventsPerSecond is sets maximum number of presence events per second rate limit.
	MaxPresenceEventsPerSecond *int64 `json:"max_presence_events_per_second,omitempty"`
	// PostgresChangesPool is sets connection pool size used to create Postgres Changes subscriptions.
	PostgresChangesPool *int64 `json:"postgres_changes_pool,omitempty"`
	// PresenceEnabled is whether to enable presence.
	PresenceEnabled *bool `json:"presence_enabled,omitempty"`
	// PrivateOnly is whether to only allow private channels.
	PrivateOnly *bool `json:"private_only,omitempty"`
	// Suspend is disables the Realtime service for this project when true. Set to false to re-enable it.
	Suspend *bool `json:"suspend,omitempty"`
}

// UpdateRunStatusBody represents the UpdateRunStatusBody payload in the Supabase Management API.
type UpdateRunStatusBody struct {
	// APIErrors is management API errors of the run so far. For each step whose status is in the request, these replace its stored errors, or clear them if none are listed. Errors of a step without a status in the request are ignored.
	APIErrors []ActionRunAPIError `json:"api_errors,omitempty"`
	// Clone corresponds to the "clone" API field.
	Clone *string `json:"clone,omitempty"`
	// Configure corresponds to the "configure" API field.
	Configure *string `json:"configure,omitempty"`
	// Deploy corresponds to the "deploy" API field.
	Deploy *string `json:"deploy,omitempty"`
	// Health corresponds to the "health" API field.
	Health *string `json:"health,omitempty"`
	// Migrate corresponds to the "migrate" API field.
	Migrate *string `json:"migrate,omitempty"`
	// Pull corresponds to the "pull" API field.
	Pull *string `json:"pull,omitempty"`
	// Seed corresponds to the "seed" API field.
	Seed *string `json:"seed,omitempty"`
}

// UpdateRunStatusResponse represents the UpdateRunStatusResponse_Output payload in the Supabase Management API.
type UpdateRunStatusResponse struct {
	// Message corresponds to the "message" API field.
	Message string `json:"message"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UpdateRunStatusResponse while preserving unknown fields in Extra.
func (x *UpdateRunStatusResponse) UnmarshalJSON(data []byte) error {
	type alias UpdateRunStatusResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = UpdateRunStatusResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes UpdateRunStatusResponse merged with any unknown fields preserved in Extra.
func (x UpdateRunStatusResponse) MarshalJSON() ([]byte, error) {
	type alias UpdateRunStatusResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// UpdateSigningKeyBody represents the UpdateSigningKeyBody payload in the Supabase Management API.
type UpdateSigningKeyBody struct {
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
}

// UpdateStorageConfigBody represents the UpdateStorageConfigBody payload in the Supabase Management API.
type UpdateStorageConfigBody struct {
	// External corresponds to the "external" API field.
	External *UpdateStorageConfigBodyExternal `json:"external,omitempty"`
	// Features corresponds to the "features" API field.
	Features *UpdateStorageConfigBodyFeatures `json:"features,omitempty"`
	// FileSizeLimit corresponds to the "fileSizeLimit" API field.
	FileSizeLimit *int64 `json:"fileSizeLimit,omitempty"`
}

// UpdateStorageConfigBodyExternal represents the UpdateStorageConfigBody.external payload in the Supabase Management API.
type UpdateStorageConfigBodyExternal struct {
	// UpstreamTarget corresponds to the "upstreamTarget" API field.
	UpstreamTarget string `json:"upstreamTarget"`
}

// UpdateStorageConfigBodyFeatures represents the UpdateStorageConfigBody.features payload in the Supabase Management API.
type UpdateStorageConfigBodyFeatures struct {
	// IcebergCatalog corresponds to the "icebergCatalog" API field.
	IcebergCatalog *UpdateStorageConfigBodyFeaturesIcebergCatalog `json:"icebergCatalog,omitempty"`
	// ImageTransformation corresponds to the "imageTransformation" API field.
	ImageTransformation *UpdateStorageConfigBodyFeaturesImageTransformation `json:"imageTransformation,omitempty"`
	// PurgeCache corresponds to the "purgeCache" API field.
	PurgeCache *UpdateStorageConfigBodyFeaturesPurgeCache `json:"purgeCache,omitempty"`
	// S3Protocol corresponds to the "s3Protocol" API field.
	S3Protocol *UpdateStorageConfigBodyFeaturesS3Protocol `json:"s3Protocol,omitempty"`
	// VectorBuckets corresponds to the "vectorBuckets" API field.
	VectorBuckets *UpdateStorageConfigBodyFeaturesVectorBuckets `json:"vectorBuckets,omitempty"`
}

// UpdateStorageConfigBodyFeaturesIcebergCatalog represents the UpdateStorageConfigBodyFeatures.icebergCatalog payload in the Supabase Management API.
type UpdateStorageConfigBodyFeaturesIcebergCatalog struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxCatalogs corresponds to the "maxCatalogs" API field.
	MaxCatalogs int64 `json:"maxCatalogs"`
	// MaxNamespaces corresponds to the "maxNamespaces" API field.
	MaxNamespaces int64 `json:"maxNamespaces"`
	// MaxTables corresponds to the "maxTables" API field.
	MaxTables int64 `json:"maxTables"`
}

// UpdateStorageConfigBodyFeaturesImageTransformation represents the UpdateStorageConfigBodyFeatures.imageTransformation payload in the Supabase Management API.
type UpdateStorageConfigBodyFeaturesImageTransformation struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}

// UpdateStorageConfigBodyFeaturesPurgeCache represents the UpdateStorageConfigBodyFeatures.purgeCache payload in the Supabase Management API.
type UpdateStorageConfigBodyFeaturesPurgeCache struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}

// UpdateStorageConfigBodyFeaturesS3Protocol represents the UpdateStorageConfigBodyFeatures.s3Protocol payload in the Supabase Management API.
type UpdateStorageConfigBodyFeaturesS3Protocol struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
}

// UpdateStorageConfigBodyFeaturesVectorBuckets represents the UpdateStorageConfigBodyFeatures.vectorBuckets payload in the Supabase Management API.
type UpdateStorageConfigBodyFeaturesVectorBuckets struct {
	// Enabled corresponds to the "enabled" API field.
	Enabled bool `json:"enabled"`
	// MaxBuckets corresponds to the "maxBuckets" API field.
	MaxBuckets int64 `json:"maxBuckets"`
	// MaxIndexes corresponds to the "maxIndexes" API field.
	MaxIndexes int64 `json:"maxIndexes"`
}

// UpdateSupavisorConfigBody represents the UpdateSupavisorConfigBody payload in the Supabase Management API.
type UpdateSupavisorConfigBody struct {
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize *int64 `json:"default_pool_size,omitempty"`
	// PoolMode is dedicated pooler mode for the project.
	PoolMode *string `json:"pool_mode,omitempty"`
}

// UpdateSupavisorConfigResponse represents the UpdateSupavisorConfigResponse_Output payload in the Supabase Management API.
type UpdateSupavisorConfigResponse struct {
	// DefaultPoolSize corresponds to the "default_pool_size" API field.
	DefaultPoolSize int64 `json:"default_pool_size,omitempty"`
	// PoolMode corresponds to the "pool_mode" API field.
	PoolMode string `json:"pool_mode"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes UpdateSupavisorConfigResponse while preserving unknown fields in Extra.
func (x *UpdateSupavisorConfigResponse) UnmarshalJSON(data []byte) error {
	type alias UpdateSupavisorConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = UpdateSupavisorConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes UpdateSupavisorConfigResponse merged with any unknown fields preserved in Extra.
func (x UpdateSupavisorConfigResponse) MarshalJSON() ([]byte, error) {
	type alias UpdateSupavisorConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}

// UpgradeDatabaseBody represents the UpgradeDatabaseBody payload in the Supabase Management API.
type UpgradeDatabaseBody struct {
	// ReleaseChannel corresponds to the "release_channel" API field.
	ReleaseChannel *string `json:"release_channel,omitempty"`
	// TargetVersion corresponds to the "target_version" API field.
	TargetVersion string `json:"target_version"`
}

// UpsertMigrationBody represents the V1UpsertMigrationBody payload in the Supabase Management API.
type UpsertMigrationBody struct {
	// Name corresponds to the "name" API field.
	Name *string `json:"name,omitempty"`
	// Query corresponds to the "query" API field.
	Query string `json:"query"`
	// Rollback corresponds to the "rollback" API field.
	Rollback *string `json:"rollback,omitempty"`
}

// VanitySubdomainBody represents the VanitySubdomainBody payload in the Supabase Management API.
type VanitySubdomainBody struct {
	// VanitySubdomain corresponds to the "vanity_subdomain" API field.
	VanitySubdomain string `json:"vanity_subdomain"`
}

// VanitySubdomainConfigResponse represents the VanitySubdomainConfigResponse_Output payload in the Supabase Management API.
type VanitySubdomainConfigResponse struct {
	// CustomDomain corresponds to the "custom_domain" API field.
	CustomDomain string `json:"custom_domain,omitempty"`
	// Status corresponds to the "status" API field.
	Status string `json:"status"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes VanitySubdomainConfigResponse while preserving unknown fields in Extra.
func (x *VanitySubdomainConfigResponse) UnmarshalJSON(data []byte) error {
	type alias VanitySubdomainConfigResponse
	var a alias
	if err := unmarshalWithExtra(data, &a, &x.Extra); err != nil {
		return err
	}
	extra := x.Extra
	*x = VanitySubdomainConfigResponse(a)
	x.Extra = extra
	return nil
}

// MarshalJSON encodes VanitySubdomainConfigResponse merged with any unknown fields preserved in Extra.
func (x VanitySubdomainConfigResponse) MarshalJSON() ([]byte, error) {
	type alias VanitySubdomainConfigResponse
	return marshalWithExtra(alias(x), x.Extra)
}
