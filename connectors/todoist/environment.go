package todoist

// Default Todoist service URLs. Todoist is SaaS-only and has no separate
// sandbox environment; use [WithBaseURL] to target a local test server.
const (
	// defaultBaseURL is the production Todoist API v1 base URL.
	defaultBaseURL = "https://api.todoist.com"
	// defaultAuthorizeURL is the Todoist OAuth 2.0 browser authorization URL.
	defaultAuthorizeURL = "https://app.todoist.com/oauth/authorize"
	// defaultTokenURL is the Todoist OAuth 2.0 token exchange and refresh URL.
	defaultTokenURL = "https://api.todoist.com/oauth/access_token" //nolint:gosec // public OAuth token endpoint URL, not a credential
)
