package hotmartmcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
)

const (
	// officialProductionHost is the official Hotmart production API hostname.
	officialProductionHost = "developers.hotmart.com"
	// officialSandboxHost is the official Hotmart sandbox API hostname.
	officialSandboxHost = "sandbox.hotmart.com"
	// officialTokenHost is the official Hotmart OAuth 2.0 token hostname.
	officialTokenHost = "api-sec-vlc.hotmart.com" //nolint:gosec // public OAuth endpoint hostname, not a credential
)

// Account configures one Hotmart account owned by an authenticated user.
// AccountRegistry builds and validates the underlying *hotmart.Client itself
// so a production client can never be disguised as a sandbox account.
type Account struct {
	// Alias is the unique short name per user passed in the "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in hotmart_list_accounts.
	Label string
	// Environment is the Hotmart environment (hotmart.Sandbox or hotmart.Production).
	Environment hotmart.Environment
	// ClientID is the Hotmart OAuth 2.0 client ID (paired with ClientSecret).
	ClientID string
	// ClientSecret is the Hotmart OAuth 2.0 client secret wrapped in hotmart.Secret.
	ClientSecret hotmart.Secret
	// Basic is an optional precomputed Base64 Basic header token.
	Basic hotmart.Secret
	// AccessToken is an alternative external Bearer token instead of ClientID/ClientSecret.
	AccessToken hotmart.Secret
	// TokenURL optionally overrides the Hotmart OAuth 2.0 token endpoint URL.
	TokenURL string
	// BaseURL optionally overrides the Hotmart API base URL (used in tests).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}

// accountConfig holds the credential and client settings passed to accounts.Registry.
type accountConfig struct {
	// ClientID is the Hotmart OAuth 2.0 client ID.
	ClientID string
	// ClientSecret is the Hotmart OAuth 2.0 client secret.
	ClientSecret hotmart.Secret
	// Basic is an optional precomputed Basic token.
	Basic hotmart.Secret
	// AccessToken is an optional external Bearer token.
	AccessToken hotmart.Secret
	// TokenURL is an optional OAuth 2.0 token endpoint URL.
	TokenURL string
	// BaseURL is an optional API base URL override.
	BaseURL string
	// HTTPClient is an optional HTTP client override.
	HTTPClient *http.Client
	// AllowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	AllowCustomHosts bool
}

// resolvedAccount pairs a resolved account's metadata with its constructed *hotmart.Client.
type resolvedAccount = accounts.Resolved[*hotmart.Client]

// AccountRegistry manages per-user Hotmart accounts backed by go-sdk-mcp's
// generic accounts.Registry.
type AccountRegistry struct {
	// inner is the generic per-user account registry.
	inner *accounts.Registry[accountConfig, *hotmart.Client]
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	allowCustomHosts bool
}

// isLoopbackHost reports whether normalized host is a local loopback address.
func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// validateHotmartURL ensures a custom BaseURL or TokenURL never disguises a
// production host as sandbox (or vice versa) and rejects non-official hosts
// unless allowCustom is explicitly enabled via WithCustomHosts(). Even with
// WithCustomHosts(), non-loopback hosts must use https and hotmart.com hosts
// must match the declared environment.
func validateHotmartURL(env hotmart.Environment, rawURL, kind string, allowCustom bool) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return fmt.Errorf("hotmartmcp: account %s URL is invalid", kind)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return fmt.Errorf("hotmartmcp: account %s URL must use http or https", kind)
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	expectedHost := officialTokenHost
	if kind == "base" {
		if env == hotmart.Production {
			expectedHost = officialProductionHost
		} else {
			expectedHost = officialSandboxHost
		}
	}
	if !allowCustom {
		if scheme != "https" || host != expectedHost {
			return fmt.Errorf("hotmartmcp: custom %s URL %q is not allowed without WithCustomHosts() (expected https://%s)", kind, host, expectedHost)
		}
		return nil
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return fmt.Errorf("hotmartmcp: plain http %s URL %q is allowed only for loopback hosts", kind, host)
	}
	if host == "hotmart.com" || strings.HasSuffix(host, ".hotmart.com") {
		if host != expectedHost {
			return fmt.Errorf("hotmartmcp: hotmart.com host %q is not allowed for %s URL in %s environment", host, kind, env)
		}
	}
	return nil
}

// buildHotmartClient validates entry and constructs a *hotmart.Client.
func buildHotmartClient(entry accounts.Entry[accountConfig]) (*hotmart.Client, error) {
	env, err := hotmart.ParseEnvironment(entry.Environment)
	if err != nil {
		return nil, errors.New("hotmartmcp: account environment must be hotmart.Sandbox or hotmart.Production")
	}
	if err = validateHotmartURL(env, entry.Config.BaseURL, "base", entry.Config.AllowCustomHosts); err != nil {
		return nil, err
	}
	if err = validateHotmartURL(env, entry.Config.TokenURL, "token", entry.Config.AllowCustomHosts); err != nil {
		return nil, err
	}

	var authenticator hotmart.Authenticator
	switch {
	case !entry.Config.AccessToken.IsZero():
		authenticator = hotmart.BearerAuth(entry.Config.AccessToken)
	case strings.TrimSpace(entry.Config.ClientID) != "" && !entry.Config.ClientSecret.IsZero():
		ccCfg := hotmart.ClientCredentialsConfig{
			ClientID:     strings.TrimSpace(entry.Config.ClientID),
			ClientSecret: entry.Config.ClientSecret,
			Basic:        entry.Config.Basic,
			TokenURL:     strings.TrimSpace(entry.Config.TokenURL),
			HTTPClient:   entry.Config.HTTPClient,
		}
		src, ccErr := hotmart.ClientCredentials(ccCfg)
		if ccErr != nil {
			return nil, fmt.Errorf("hotmartmcp: invalid OAuth2 credentials configuration: %w", ccErr)
		}
		authenticator = hotmart.TokenAuth(src)
	default:
		return nil, errors.New("hotmartmcp: account requires AccessToken or ClientID + ClientSecret")
	}

	cliOpts := []hotmart.Option{
		hotmart.WithEnvironment(env),
		hotmart.WithAuth(authenticator),
	}
	if strings.TrimSpace(entry.Config.BaseURL) != "" {
		cliOpts = append(cliOpts, hotmart.WithBaseURL(entry.Config.BaseURL))
	}
	if entry.Config.HTTPClient != nil {
		cliOpts = append(cliOpts, hotmart.WithHTTPClient(entry.Config.HTTPClient))
	}
	cli, err := hotmart.NewClient(cliOpts...)
	if err != nil {
		return nil, fmt.Errorf("hotmartmcp: failed to initialize Hotmart client: %w", err)
	}
	return cli, nil
}

// NewAccountRegistry creates an empty per-user AccountRegistry. By default,
// only sandbox accounts may be registered; pass WithProduction() to allow
// registering production accounts.
func NewAccountRegistry(opts ...Option) *AccountRegistry {
	var cfg moduleConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	allowed := []string{string(hotmart.Sandbox)}
	if cfg.allowProduction {
		allowed = append(allowed, string(hotmart.Production))
	}
	return &AccountRegistry{
		inner: accounts.NewRegistry(
			buildHotmartClient,
			accounts.WithServiceName("Hotmart"),
			accounts.WithListToolName("hotmart_list_accounts"),
			accounts.WithAllowedEnvironments(allowed...),
		),
		allowCustomHosts: cfg.allowCustomHosts,
	}
}

// Register validates acc, constructs its internal *hotmart.Client, and stores
// it under subject (use "local" for STDIO mode).
func (r *AccountRegistry) Register(subject string, acc Account) error {
	return r.inner.Register(subject, accounts.Entry[accountConfig]{
		Alias:       acc.Alias,
		Label:       acc.Label,
		Environment: string(acc.Environment),
		Config: accountConfig{
			ClientID:         acc.ClientID,
			ClientSecret:     acc.ClientSecret,
			Basic:            acc.Basic,
			AccessToken:      acc.AccessToken,
			TokenURL:         acc.TokenURL,
			BaseURL:          acc.BaseURL,
			HTTPClient:       acc.HTTPClient,
			AllowCustomHosts: r.allowCustomHosts,
		},
	})
}

// HasProduction reports whether any registered account targets production.
func (r *AccountRegistry) HasProduction() bool {
	return r.inner.HasEnvironment(string(hotmart.Production))
}

// List returns the sorted secret-free account summaries owned by subject.
func (r *AccountRegistry) List(subject string) []accounts.Summary {
	return r.inner.List(subject)
}

// ListAccounts implements sdkmcp.AccountLister.
func (r *AccountRegistry) ListAccounts(ctx context.Context, subject string) ([]string, error) {
	return r.inner.ListAccounts(ctx, subject)
}

// Resolve returns the resolved Hotmart account for (subject, alias).
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error) {
	return r.inner.Resolve(subject, alias)
}
