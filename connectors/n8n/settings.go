package n8n

import (
	"context"
	"encoding/json"
	"net/http"
	"time"
)

// SettingsService provides operations on instance settings: Public API rate
// limits, security policy, LDAP, OpenTelemetry, SSO (OIDC and SAML), and log
// streaming. Most settings endpoints require a paid n8n Enterprise license.
type SettingsService struct {
	// client is the owning SDK client.
	client *Client
}

// RateLimitSettings configures Public API rate limiting.
type RateLimitSettings struct {
	// Enabled enables or disables Public API rate limiting.
	Enabled bool `json:"enabled"`
	// GlobalReadLimit is the maximum read requests per global window.
	GlobalReadLimit int `json:"globalReadLimit"`
	// GlobalReadWindowSeconds is the global read window duration in seconds.
	GlobalReadWindowSeconds int `json:"globalReadWindowSeconds"`
	// GlobalWriteLimit is the maximum write requests per global window.
	GlobalWriteLimit int `json:"globalWriteLimit"`
	// GlobalWriteWindowSeconds is the global write window duration in seconds.
	GlobalWriteWindowSeconds int `json:"globalWriteWindowSeconds"`
	// EndpointReadLimit is the maximum read requests per endpoint window.
	EndpointReadLimit int `json:"endpointReadLimit"`
	// EndpointReadWindowSeconds is the endpoint read window duration in seconds.
	EndpointReadWindowSeconds int `json:"endpointReadWindowSeconds"`
	// EndpointWriteLimit is the maximum write requests per endpoint window.
	EndpointWriteLimit int `json:"endpointWriteLimit"`
	// EndpointWriteWindowSeconds is the endpoint write window duration in seconds.
	EndpointWriteWindowSeconds int `json:"endpointWriteWindowSeconds"`
	// EnvManagedFields lists fields currently controlled by environment variables.
	EnvManagedFields []string `json:"envManagedFields,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [RateLimitSettings] and preserves unknown fields in Extra.
func (r *RateLimitSettings) UnmarshalJSON(data []byte) error {
	type alias RateLimitSettings
	return unmarshalWithExtra(data, (*alias)(r), &r.Extra)
}

// MarshalJSON encodes a [RateLimitSettings] including any unknown fields preserved in Extra.
func (r RateLimitSettings) MarshalJSON() ([]byte, error) {
	type alias RateLimitSettings
	return marshalWithExtra(alias(r), r.Extra)
}

// RedactionEnforcement configures the execution data redaction floor.
type RedactionEnforcement struct {
	// Floor is "off", "production", or "all".
	Floor string `json:"floor"`
}

// SecurityPolicy configures instance-wide personal space and redaction rules
// (Enterprise).
type SecurityPolicy struct {
	// PersonalSpacePublishing allows publishing workflows in personal spaces.
	PersonalSpacePublishing bool `json:"personalSpacePublishing"`
	// PersonalSpaceSharing allows sharing resources from personal spaces.
	PersonalSpaceSharing bool `json:"personalSpaceSharing"`
	// PublishedPersonalWorkflowsCount reports currently published personal workflows.
	PublishedPersonalWorkflowsCount int `json:"publishedPersonalWorkflowsCount,omitempty"`
	// SharedPersonalCredentialsCount reports currently shared personal credentials.
	SharedPersonalCredentialsCount int `json:"sharedPersonalCredentialsCount,omitempty"`
	// SharedPersonalWorkflowsCount reports currently shared personal workflows.
	SharedPersonalWorkflowsCount int `json:"sharedPersonalWorkflowsCount,omitempty"`
	// RedactionEnforcement sets the minimum execution data redaction policy.
	RedactionEnforcement *RedactionEnforcement `json:"redactionEnforcement,omitempty"`
	// Extra preserves unknown JSON fields returned by the API across round-trips.
	Extra map[string]json.RawMessage `json:"-"`
}

// UnmarshalJSON decodes a [SecurityPolicy] and preserves unknown fields in Extra.
func (p *SecurityPolicy) UnmarshalJSON(data []byte) error {
	type alias SecurityPolicy
	return unmarshalWithExtra(data, (*alias)(p), &p.Extra)
}

// MarshalJSON encodes a [SecurityPolicy] including any unknown fields preserved in Extra.
func (p SecurityPolicy) MarshalJSON() ([]byte, error) {
	type alias SecurityPolicy
	return marshalWithExtra(alias(p), p.Extra)
}

// LDAPConfiguration holds LDAP authentication and synchronization settings
// (Enterprise). BindingAdminPassword uses [Secret] so it is never logged or
// leaked in errors.
type LDAPConfiguration struct {
	// LoginEnabled enables LDAP login.
	LoginEnabled bool `json:"loginEnabled"`
	// LoginLabel is the custom label shown on the login button.
	LoginLabel string `json:"loginLabel,omitempty"`
	// ConnectionURL is the LDAP server URL.
	ConnectionURL string `json:"connectionUrl,omitempty"`
	// ConnectionPort is the LDAP server port.
	ConnectionPort int `json:"connectionPort,omitempty"`
	// ConnectionSecurity is "none", "tls", or "startTls".
	ConnectionSecurity string `json:"connectionSecurity,omitempty"`
	// AllowUnauthorizedCerts permits self-signed TLS certificates when true.
	AllowUnauthorizedCerts bool `json:"allowUnauthorizedCerts,omitempty"`
	// BaseDN is the LDAP search base distinguished name.
	BaseDN string `json:"baseDn,omitempty"`
	// BindingAdminDN is the bind DN for LDAP queries.
	BindingAdminDN string `json:"bindingAdminDn,omitempty"`
	// BindingAdminPassword is the bind password stored as [Secret].
	BindingAdminPassword Secret `json:"bindingAdminPassword,omitzero"`
	// EmailAttribute is the LDAP attribute holding the user email.
	EmailAttribute string `json:"emailAttribute,omitempty"`
	// FirstNameAttribute is the LDAP attribute holding the user first name.
	FirstNameAttribute string `json:"firstNameAttribute,omitempty"`
	// LastNameAttribute is the LDAP attribute holding the user last name.
	LastNameAttribute string `json:"lastNameAttribute,omitempty"`
	// LDAPIDAttribute is the LDAP attribute holding the unique LDAP ID.
	LDAPIDAttribute string `json:"ldapIdAttribute,omitempty"`
	// LoginIDAttribute is the LDAP attribute used for login.
	LoginIDAttribute string `json:"loginIdAttribute,omitempty"`
	// UserFilter is the LDAP search filter for users.
	UserFilter string `json:"userFilter,omitempty"`
	// EnforceEmailUniqueness enforces unique email addresses across LDAP users.
	EnforceEmailUniqueness bool `json:"enforceEmailUniqueness,omitempty"`
	// LinkExistingAccountsByEmail links existing n8n users by email address.
	LinkExistingAccountsByEmail bool `json:"linkExistingAccountsByEmail,omitempty"`
	// SearchPageSize sets the LDAP search page size.
	SearchPageSize int `json:"searchPageSize,omitempty"`
	// SearchTimeout sets the LDAP search timeout in seconds.
	SearchTimeout int `json:"searchTimeout,omitempty"`
	// SynchronizationEnabled enables periodic LDAP user synchronization.
	SynchronizationEnabled bool `json:"synchronizationEnabled,omitempty"`
	// SynchronizationInterval sets the synchronization interval in minutes.
	SynchronizationInterval int `json:"synchronizationInterval,omitempty"`
}

// LDAPSyncRun represents a single LDAP synchronization execution (Enterprise).
type LDAPSyncRun struct {
	// ID is the numeric sync run identifier.
	ID int `json:"id"`
	// RunMode is "dry" or "live".
	RunMode string `json:"runMode"`
	// Status is the sync run outcome status.
	Status string `json:"status"`
	// Scanned is the count of scanned directory entries.
	Scanned int `json:"scanned"`
	// Created is the count of created user accounts.
	Created int `json:"created"`
	// Updated is the count of updated user accounts.
	Updated int `json:"updated"`
	// Disabled is the count of disabled user accounts.
	Disabled int `json:"disabled"`
	// Error holds any error message from the sync run.
	Error string `json:"error,omitempty"`
	// StartedAt is the timestamp when the sync started.
	StartedAt *time.Time `json:"startedAt,omitempty"`
	// EndedAt is the timestamp when the sync finished.
	EndedAt *time.Time `json:"endedAt,omitempty"`
}

// LDAPSyncRequest holds parameters for [SettingsService.RunLDAPSync].
type LDAPSyncRequest struct {
	// Type is "live" or "dry".
	Type string `json:"type"`
}

// OTelSettings configures OpenTelemetry trace exporting (Enterprise).
// ExporterHeaders uses [Secret] because it often carries authentication tokens.
type OTelSettings struct {
	// Enabled enables or disables OpenTelemetry tracing.
	Enabled bool `json:"enabled"`
	// ExporterEndpoint is the OTLP collector endpoint URI.
	ExporterEndpoint string `json:"exporterEndpoint,omitempty"`
	// ExporterHeaders holds optional OTLP headers (stored as [Secret]).
	ExporterHeaders Secret `json:"exporterHeaders,omitzero"`
	// ExporterProtocol is "http/protobuf" or "grpc".
	ExporterProtocol string `json:"exporterProtocol,omitempty"`
	// ExporterServiceName is the OpenTelemetry service.name attribute.
	ExporterServiceName string `json:"exporterServiceName,omitempty"`
	// ExporterTracingPath is the HTTP path for OTLP trace exports.
	ExporterTracingPath string `json:"exporterTracingPath,omitempty"`
	// StartupConnectivityTimeoutMs is the startup connectivity check timeout in milliseconds.
	StartupConnectivityTimeoutMs int `json:"startupConnectivityTimeoutMs,omitempty"`
	// TracesSampleRate is the trace sampling ratio (0.0 to 1.0).
	TracesSampleRate float64 `json:"tracesSampleRate,omitempty"`
	// EmitNodeStartSpan emits a span when each node starts.
	EmitNodeStartSpan bool `json:"emitNodeStartSpan,omitempty"`
	// EmitWorkflowStartSpan emits a span when each workflow starts.
	EmitWorkflowStartSpan bool `json:"emitWorkflowStartSpan,omitempty"`
	// IncludeNodeSpans includes per-node spans in exported traces.
	IncludeNodeSpans bool `json:"includeNodeSpans,omitempty"`
	// InjectOutbound injects W3C trace context into outbound HTTP requests.
	InjectOutbound bool `json:"injectOutbound,omitempty"`
	// ProductionExecutionsOnly limits tracing to production executions.
	ProductionExecutionsOnly bool `json:"productionExecutionsOnly,omitempty"`
}

// OTelTestTraceRequest holds parameters for [SettingsService.TestOTelTrace].
type OTelTestTraceRequest struct {
	// ExporterEndpoint is the OTLP collector endpoint URI.
	ExporterEndpoint string `json:"exporterEndpoint"`
	// ExporterHeaders holds optional OTLP headers (stored as [Secret]).
	ExporterHeaders Secret `json:"exporterHeaders,omitzero"`
	// ExporterProtocol is "http/protobuf" or "grpc".
	ExporterProtocol string `json:"exporterProtocol,omitempty"`
	// ExporterServiceName is the OpenTelemetry service.name attribute.
	ExporterServiceName string `json:"exporterServiceName,omitempty"`
	// ExporterTracingPath is the HTTP path for OTLP trace exports.
	ExporterTracingPath string `json:"exporterTracingPath,omitempty"`
	// StartupConnectivityTimeoutMs is the connectivity timeout in milliseconds.
	StartupConnectivityTimeoutMs int `json:"startupConnectivityTimeoutMs,omitempty"`
}

// OTelTestTraceResult is returned by [SettingsService.TestOTelTrace].
type OTelTestTraceResult struct {
	// Success reports whether the test trace was accepted.
	Success bool `json:"success"`
	// Error holds any error detail when Success is false.
	Error string `json:"error,omitempty"`
}

// OIDCConfiguration holds OpenID Connect SSO settings (Enterprise).
// ClientSecret uses [Secret] so it is never logged or leaked in errors.
type OIDCConfiguration struct {
	// LoginEnabled enables OIDC login.
	LoginEnabled bool `json:"loginEnabled"`
	// ClientID is the OIDC client identifier.
	ClientID string `json:"clientId,omitempty"`
	// ClientSecret is the OIDC client secret stored as [Secret].
	ClientSecret Secret `json:"clientSecret,omitzero"`
	// DiscoveryEndpoint is the OIDC discovery document URI.
	DiscoveryEndpoint string `json:"discoveryEndpoint,omitempty"`
	// AdditionalScopes lists space-separated extra OIDC scopes.
	AdditionalScopes string `json:"additionalScopes,omitempty"`
	// AuthenticationContextClassReference lists requested acr_values.
	AuthenticationContextClassReference []string `json:"authenticationContextClassReference,omitempty"`
	// EmailVerifiedRequired requires the email_verified claim to be true.
	EmailVerifiedRequired bool `json:"emailVerifiedRequired,omitempty"`
	// Prompt sets the OIDC prompt parameter ("none", "login", "consent", "select_account", "create").
	Prompt string `json:"prompt,omitempty"`
	// RPInitiatedLogoutEnabled enables RP-initiated OIDC logout.
	RPInitiatedLogoutEnabled bool `json:"rpInitiatedLogoutEnabled,omitempty"`
}

// SAMLAttributeMapping maps SAML assertion attributes to n8n user fields.
type SAMLAttributeMapping struct {
	// Email is the SAML attribute name for email.
	Email string `json:"email,omitempty"`
	// EmailVerified is the SAML attribute name for email verification status.
	EmailVerified string `json:"emailVerified,omitempty"`
	// FirstName is the SAML attribute name for first name.
	FirstName string `json:"firstName,omitempty"`
	// LastName is the SAML attribute name for last name.
	LastName string `json:"lastName,omitempty"`
	// UserPrincipalName is the SAML attribute name for user principal name.
	UserPrincipalName string `json:"userPrincipalName,omitempty"`
	// N8nInstanceRole is the SAML attribute name for instance role mapping.
	N8nInstanceRole string `json:"n8nInstanceRole,omitempty"`
	// N8nProjectRoles lists SAML attribute names for project role mapping.
	N8nProjectRoles []string `json:"n8nProjectRoles,omitempty"`
}

// SAMLSignatureLocation configures XML signature placement in SAML requests.
type SAMLSignatureLocation struct {
	// Action is "before", "after", "prepend", or "append".
	Action string `json:"action,omitempty"`
	// Reference is the XPath reference expression.
	Reference string `json:"reference,omitempty"`
}

// SAMLSignatureConfig configures XML digital signatures for SAML requests.
type SAMLSignatureConfig struct {
	// Prefix is the XML namespace prefix for signatures.
	Prefix string `json:"prefix,omitempty"`
	// Location configures where the XML signature is inserted.
	Location *SAMLSignatureLocation `json:"location,omitempty"`
}

// SAMLConfiguration holds SAML 2.0 SSO settings (Enterprise).
// SigningPrivateKey uses [Secret] so it is never logged or leaked in errors.
type SAMLConfiguration struct {
	// LoginEnabled enables SAML login.
	LoginEnabled bool `json:"loginEnabled"`
	// LoginLabel is the custom label on the SAML login button.
	LoginLabel string `json:"loginLabel,omitempty"`
	// LoginBinding is "redirect" or "post".
	LoginBinding string `json:"loginBinding,omitempty"`
	// ACSBinding is "redirect" or "post".
	ACSBinding string `json:"acsBinding,omitempty"`
	// EntityID is the Service Provider entity ID.
	EntityID string `json:"entityID,omitempty"`
	// ReturnURL is the Assertion Consumer Service URL.
	ReturnURL string `json:"returnUrl,omitempty"`
	// RelayState is the default SAML RelayState value.
	RelayState string `json:"relayState,omitempty"`
	// Metadata holds raw IdP XML metadata.
	Metadata string `json:"metadata,omitempty"`
	// MetadataURL is the URL to fetch IdP XML metadata.
	MetadataURL string `json:"metadataUrl,omitempty"`
	// IgnoreSSL disables TLS certificate verification for metadata fetches.
	IgnoreSSL bool `json:"ignoreSSL,omitempty"`
	// AuthnRequestsSigned signs outgoing SAML AuthnRequests when true.
	AuthnRequestsSigned bool `json:"authnRequestsSigned,omitempty"`
	// WantAssertionsSigned requires signed SAML assertions.
	WantAssertionsSigned bool `json:"wantAssertionsSigned,omitempty"`
	// WantMessageSigned requires signed SAML response messages.
	WantMessageSigned bool `json:"wantMessageSigned,omitempty"`
	// EmailVerifiedRequired requires verified email attributes.
	EmailVerifiedRequired bool `json:"emailVerifiedRequired,omitempty"`
	// SigningCertificate is the X.509 public signing certificate PEM.
	SigningCertificate string `json:"signingCertificate,omitempty"`
	// SigningPrivateKey is the private signing key PEM stored as [Secret].
	SigningPrivateKey Secret `json:"signingPrivateKey,omitzero"`
	// Mapping maps SAML attributes to n8n user fields.
	Mapping *SAMLAttributeMapping `json:"mapping,omitempty"`
	// SignatureConfig configures XML signature placement.
	SignatureConfig *SAMLSignatureConfig `json:"signatureConfig,omitempty"`
}

// LogStreamingCircuitBreaker configures failure thresholds for a log streaming
// destination.
type LogStreamingCircuitBreaker struct {
	// MaxFailures is the failure threshold before opening the circuit.
	MaxFailures int `json:"maxFailures,omitempty"`
	// FailureWindow is the failure window duration in milliseconds.
	FailureWindow int `json:"failureWindow,omitempty"`
}

// LogStreamingParameter represents one header or query parameter entry on a
// webhook log streaming destination.
type LogStreamingParameter struct {
	// Name is the parameter name.
	Name string `json:"name"`
	// Value is the parameter value (string, number, boolean, or null).
	Value any `json:"value"`
}

// LogStreamingParameterList wraps a list of [LogStreamingParameter] entries.
type LogStreamingParameterList struct {
	// Parameters holds the parameter list.
	Parameters []LogStreamingParameter `json:"parameters,omitempty"`
}

// LogStreamingProxyConfig configures proxy settings inside
// [LogStreamingWebhookOptions].
type LogStreamingProxyConfig struct {
	// Protocol is "http" or "https".
	Protocol string `json:"protocol,omitempty"`
	// Host is the proxy hostname.
	Host string `json:"host,omitempty"`
	// Port is the proxy port number.
	Port int `json:"port,omitempty"`
}

// LogStreamingProxyWrapper wraps [LogStreamingProxyConfig] to match the n8n
// nested proxy schema.
type LogStreamingProxyWrapper struct {
	// Proxy holds the proxy configuration.
	Proxy *LogStreamingProxyConfig `json:"proxy,omitempty"`
}

// LogStreamingRedirectConfig configures redirect settings inside
// [LogStreamingWebhookOptions].
type LogStreamingRedirectConfig struct {
	// FollowRedirects enables following HTTP redirects.
	FollowRedirects bool `json:"followRedirects,omitempty"`
	// MaxRedirects sets the maximum redirect hops.
	MaxRedirects int `json:"maxRedirects,omitempty"`
}

// LogStreamingRedirectWrapper wraps [LogStreamingRedirectConfig] to match the
// n8n nested redirect schema.
type LogStreamingRedirectWrapper struct {
	// Redirect holds the redirect configuration.
	Redirect *LogStreamingRedirectConfig `json:"redirect,omitempty"`
}

// LogStreamingSocketConfig configures HTTP socket pooling for webhook log
// streaming.
type LogStreamingSocketConfig struct {
	// KeepAlive enables HTTP keep-alive connections.
	KeepAlive bool `json:"keepAlive,omitempty"`
	// MaxSockets sets the maximum concurrent sockets.
	MaxSockets int `json:"maxSockets,omitempty"`
	// MaxFreeSockets sets the maximum idle sockets kept open.
	MaxFreeSockets int `json:"maxFreeSockets,omitempty"`
}

// LogStreamingWebhookOptions configures HTTP transport options for webhook log
// streaming destinations.
type LogStreamingWebhookOptions struct {
	// AllowUnauthorizedCerts permits self-signed certificates when true.
	AllowUnauthorizedCerts bool `json:"allowUnauthorizedCerts,omitempty"`
	// Timeout sets the request timeout in milliseconds.
	Timeout int `json:"timeout,omitempty"`
	// QueryParameterArrays formats array query parameters ("indices", "brackets", "repeat").
	QueryParameterArrays string `json:"queryParameterArrays,omitempty"`
	// Proxy configures an optional HTTP proxy.
	Proxy *LogStreamingProxyWrapper `json:"proxy,omitempty"`
	// Redirect configures redirect handling.
	Redirect *LogStreamingRedirectWrapper `json:"redirect,omitempty"`
	// Socket configures HTTP socket pooling.
	Socket *LogStreamingSocketConfig `json:"socket,omitempty"`
}

// LogStreamingDestination represents a webhook, syslog, or Sentry log
// streaming destination (Enterprise). Type selects the destination kind
// ("webhook", "syslog", or "sentry").
type LogStreamingDestination struct {
	// ID is the unique destination identifier.
	ID string `json:"id,omitempty"`
	// Type is "webhook", "syslog", or "sentry".
	Type string `json:"type"`
	// Label is the human-readable destination label.
	Label string `json:"label"`
	// Enabled enables or disables event delivery to this destination.
	Enabled bool `json:"enabled"`
	// AnonymizeAuditMessages redacts sensitive audit details when true.
	AnonymizeAuditMessages bool `json:"anonymizeAuditMessages,omitempty"`
	// SubscribedEvents lists event type patterns subscribed by this destination.
	SubscribedEvents []string `json:"subscribedEvents,omitempty"`
	// CircuitBreaker configures delivery circuit breaking.
	CircuitBreaker *LogStreamingCircuitBreaker `json:"circuitBreaker,omitempty"`

	// --- Webhook destination fields ---

	// URL is the target webhook URI (when Type is "webhook").
	URL string `json:"url,omitempty"`
	// Method is the HTTP method for webhook delivery.
	Method string `json:"method,omitempty"`
	// SendHeaders enables sending custom headers.
	SendHeaders bool `json:"sendHeaders,omitempty"`
	// SpecifyHeaders selects how headers are specified.
	SpecifyHeaders string `json:"specifyHeaders,omitempty"`
	// HeaderParameters holds structured custom headers.
	HeaderParameters *LogStreamingParameterList `json:"headerParameters,omitempty"`
	// JSONHeaders holds raw JSON header definitions (stored as [Secret] because
	// headers often include Authorization tokens).
	JSONHeaders Secret `json:"jsonHeaders,omitzero"`
	// SendQuery enables sending custom query parameters.
	SendQuery bool `json:"sendQuery,omitempty"`
	// SpecifyQuery selects how query parameters are specified.
	SpecifyQuery string `json:"specifyQuery,omitempty"`
	// QueryParameters holds structured custom query parameters.
	QueryParameters *LogStreamingParameterList `json:"queryParameters,omitempty"`
	// JSONQuery holds raw JSON query parameter definitions.
	JSONQuery string `json:"jsonQuery,omitempty"`
	// Options configures HTTP transport behavior for webhook delivery.
	Options *LogStreamingWebhookOptions `json:"options,omitempty"`

	// --- Syslog destination fields ---

	// Host is the syslog server hostname (when Type is "syslog").
	Host string `json:"host,omitempty"`
	// Port is the syslog server port.
	Port int `json:"port,omitempty"`
	// Protocol is "udp", "tcp", or "tls".
	Protocol string `json:"protocol,omitempty"`
	// Facility is the numeric syslog facility code.
	Facility int `json:"facility,omitempty"`
	// AppName is the syslog application name (app_name).
	AppName string `json:"app_name,omitempty"`
	// TLSCA holds the CA certificate PEM for TLS syslog.
	TLSCA string `json:"tlsCa,omitempty"`

	// --- Sentry destination fields ---

	// DSN is the Sentry DSN URI stored as [Secret] (when Type is "sentry").
	DSN Secret `json:"dsn,omitzero"`
}

// LogStreamingDestinationsResponse wraps the list of configured log streaming
// destinations.
type LogStreamingDestinationsResponse struct {
	// Data holds the configured log streaming destinations.
	Data []LogStreamingDestination `json:"data"`
}

// LogStreamingTestResult is returned by
// [SettingsService.TestLogStreamingDestination].
type LogStreamingTestResult struct {
	// Success reports whether the test event was delivered successfully.
	Success bool `json:"success"`
}

// LogStreamingEventTypesResponse is returned by
// [SettingsService.ListLogStreamingEventTypes].
type LogStreamingEventTypesResponse struct {
	// Data holds all supported log streaming event type identifiers.
	Data []string `json:"data"`
}

// --- Rate Limits (2 ops) ---

// GetRateLimits retrieves Public API rate limit settings.
func (s *SettingsService) GetRateLimits(ctx context.Context) (*RateLimitSettings, *Response, error) {
	var out RateLimitSettings
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "rate-limits"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// rateLimitWritePayload holds only the writable fields accepted by
// PUT /settings/rate-limits (excluding readOnly envManagedFields and Extra).
type rateLimitWritePayload struct {
	// Enabled enables or disables Public API rate limiting.
	Enabled bool `json:"enabled"`
	// GlobalReadLimit is the maximum read requests per global window.
	GlobalReadLimit int `json:"globalReadLimit"`
	// GlobalReadWindowSeconds is the global read window duration in seconds.
	GlobalReadWindowSeconds int `json:"globalReadWindowSeconds"`
	// GlobalWriteLimit is the maximum write requests per global window.
	GlobalWriteLimit int `json:"globalWriteLimit"`
	// GlobalWriteWindowSeconds is the global write window duration in seconds.
	GlobalWriteWindowSeconds int `json:"globalWriteWindowSeconds"`
	// EndpointReadLimit is the maximum read requests per endpoint window.
	EndpointReadLimit int `json:"endpointReadLimit"`
	// EndpointReadWindowSeconds is the endpoint read window duration in seconds.
	EndpointReadWindowSeconds int `json:"endpointReadWindowSeconds"`
	// EndpointWriteLimit is the maximum write requests per endpoint window.
	EndpointWriteLimit int `json:"endpointWriteLimit"`
	// EndpointWriteWindowSeconds is the endpoint write window duration in seconds.
	EndpointWriteWindowSeconds int `json:"endpointWriteWindowSeconds"`
}

// UpdateRateLimits updates Public API rate limit settings. Read-only
// EnvManagedFields and Extra on in are omitted.
func (s *SettingsService) UpdateRateLimits(ctx context.Context, in RateLimitSettings, opts ...CallOption) (*RateLimitSettings, *Response, error) {
	payload := rateLimitWritePayload{
		Enabled:                    in.Enabled,
		GlobalReadLimit:            in.GlobalReadLimit,
		GlobalReadWindowSeconds:    in.GlobalReadWindowSeconds,
		GlobalWriteLimit:           in.GlobalWriteLimit,
		GlobalWriteWindowSeconds:   in.GlobalWriteWindowSeconds,
		EndpointReadLimit:          in.EndpointReadLimit,
		EndpointReadWindowSeconds:  in.EndpointReadWindowSeconds,
		EndpointWriteLimit:         in.EndpointWriteLimit,
		EndpointWriteWindowSeconds: in.EndpointWriteWindowSeconds,
	}
	var out RateLimitSettings
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"settings", "rate-limits"}, nil, payload, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- Security Policy (2 ops) ---

// GetSecurityPolicy retrieves the instance security policy (Enterprise).
func (s *SettingsService) GetSecurityPolicy(ctx context.Context) (*SecurityPolicy, *Response, error) {
	var out SecurityPolicy
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "security-policy"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateSecurityPolicy updates the instance security policy (Enterprise).
// Unknown root fields in Extra on in are omitted because the schema forbids
// additional properties.
func (s *SettingsService) UpdateSecurityPolicy(ctx context.Context, in SecurityPolicy, opts ...CallOption) (*SecurityPolicy, *Response, error) {
	type securityPolicyWrite SecurityPolicy
	var out SecurityPolicy
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"settings", "security-policy"}, nil, securityPolicyWrite(in), &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- LDAP (4 ops) ---

// GetLDAP retrieves the LDAP configuration (Enterprise).
func (s *SettingsService) GetLDAP(ctx context.Context) (*LDAPConfiguration, *Response, error) {
	var out LDAPConfiguration
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "ldap"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateLDAP updates the LDAP configuration (Enterprise).
func (s *SettingsService) UpdateLDAP(ctx context.Context, in LDAPConfiguration, opts ...CallOption) (*LDAPConfiguration, *Response, error) {
	var out LDAPConfiguration
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"settings", "ldap"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListLDAPSyncRuns returns a page of historical LDAP synchronization runs (Enterprise).
func (s *SettingsService) ListLDAPSyncRuns(ctx context.Context, opts ListOptions) (Page[LDAPSyncRun], *Response, error) {
	if err := opts.validate(); err != nil {
		return Page[LDAPSyncRun]{}, nil, err
	}
	var out Page[LDAPSyncRun]
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "ldap", "sync"}, opts.toQuery(), nil, &out)
	return out, resp, err
}

// RunLDAPSync triggers a dry or live LDAP user synchronization (Enterprise).
// Because a live sync creates, updates, and disables users, it is never retried
// automatically unless [WithIdempotencyKey] is supplied.
func (s *SettingsService) RunLDAPSync(ctx context.Context, in LDAPSyncRequest, opts ...CallOption) (*LDAPSyncRun, *Response, error) {
	var out LDAPSyncRun
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"settings", "ldap", "sync"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- OpenTelemetry (3 ops) ---

// GetOTel retrieves OpenTelemetry settings (Enterprise).
func (s *SettingsService) GetOTel(ctx context.Context) (*OTelSettings, *Response, error) {
	var out OTelSettings
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "otel"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateOTel updates OpenTelemetry settings (Enterprise).
func (s *SettingsService) UpdateOTel(ctx context.Context, in OTelSettings, opts ...CallOption) (*OTelSettings, *Response, error) {
	var out OTelSettings
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"settings", "otel"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// TestOTelTrace sends a test trace to verify OTLP collector connectivity (Enterprise).
func (s *SettingsService) TestOTelTrace(ctx context.Context, in OTelTestTraceRequest, opts ...CallOption) (*OTelTestTraceResult, *Response, error) {
	var out OTelTestTraceResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"settings", "otel", "test-trace"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- SSO OIDC & SAML (4 ops) ---

// GetOIDC retrieves OpenID Connect SSO configuration (Enterprise).
func (s *SettingsService) GetOIDC(ctx context.Context) (*OIDCConfiguration, *Response, error) {
	var out OIDCConfiguration
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "sso", "oidc"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateOIDC updates OpenID Connect SSO configuration (Enterprise).
func (s *SettingsService) UpdateOIDC(ctx context.Context, in OIDCConfiguration, opts ...CallOption) (*OIDCConfiguration, *Response, error) {
	var out OIDCConfiguration
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"settings", "sso", "oidc"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetSAML retrieves SAML 2.0 SSO configuration (Enterprise).
func (s *SettingsService) GetSAML(ctx context.Context) (*SAMLConfiguration, *Response, error) {
	var out SAMLConfiguration
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "sso", "saml"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateSAML updates SAML 2.0 SSO configuration (Enterprise).
func (s *SettingsService) UpdateSAML(ctx context.Context, in SAMLConfiguration, opts ...CallOption) (*SAMLConfiguration, *Response, error) {
	var out SAMLConfiguration
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"settings", "sso", "saml"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// --- Log Streaming (7 ops) ---

// ListLogStreamingDestinations returns all configured log streaming destinations (Enterprise).
func (s *SettingsService) ListLogStreamingDestinations(ctx context.Context) (*LogStreamingDestinationsResponse, *Response, error) {
	var out LogStreamingDestinationsResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "log-streaming", "destinations"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// CreateLogStreamingDestination creates a new log streaming destination (Enterprise).
func (s *SettingsService) CreateLogStreamingDestination(ctx context.Context, in LogStreamingDestination, opts ...CallOption) (*LogStreamingDestination, *Response, error) {
	var out LogStreamingDestination
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"settings", "log-streaming", "destinations"}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// GetLogStreamingDestination retrieves a log streaming destination by ID (Enterprise).
func (s *SettingsService) GetLogStreamingDestination(ctx context.Context, destinationID string) (*LogStreamingDestination, *Response, error) {
	var out LogStreamingDestination
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "log-streaming", "destinations", destinationID}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// UpdateLogStreamingDestination updates a log streaming destination by ID (Enterprise).
func (s *SettingsService) UpdateLogStreamingDestination(ctx context.Context, destinationID string, in LogStreamingDestination, opts ...CallOption) (*LogStreamingDestination, *Response, error) {
	var out LogStreamingDestination
	resp, err := s.client.doAPI(ctx, http.MethodPut, []string{"settings", "log-streaming", "destinations", destinationID}, nil, in, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// DeleteLogStreamingDestination permanently deletes a log streaming destination (Enterprise).
// This operation deletes configuration and is never retried automatically
// unless [WithIdempotencyKey] is supplied.
func (s *SettingsService) DeleteLogStreamingDestination(ctx context.Context, destinationID string, opts ...CallOption) (*LogStreamingDestination, *Response, error) {
	var out LogStreamingDestination
	resp, err := s.client.doAPI(ctx, http.MethodDelete, []string{"settings", "log-streaming", "destinations", destinationID}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// TestLogStreamingDestination sends a test event to a log streaming destination (Enterprise).
func (s *SettingsService) TestLogStreamingDestination(ctx context.Context, destinationID string, opts ...CallOption) (*LogStreamingTestResult, *Response, error) {
	var out LogStreamingTestResult
	resp, err := s.client.doAPI(ctx, http.MethodPost, []string{"settings", "log-streaming", "destinations", destinationID, "test"}, nil, nil, &out, opts...)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}

// ListLogStreamingEventTypes returns all event types available for log streaming (Enterprise).
func (s *SettingsService) ListLogStreamingEventTypes(ctx context.Context) (*LogStreamingEventTypesResponse, *Response, error) {
	var out LogStreamingEventTypesResponse
	resp, err := s.client.doAPI(ctx, http.MethodGet, []string{"settings", "log-streaming", "event-types"}, nil, nil, &out)
	if err != nil {
		return nil, resp, err
	}
	return &out, resp, nil
}
