package instagrammcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	instagram "github.com/promovaweb/go-sdk/connectors/composio/instagram"
)

const (
	// officialBaseHost documents officialBaseHost in the Instagram MCP module.
	officialBaseHost = "backend.composio.dev"
	// defaultAccountEnvironment documents defaultAccountEnvironment in the Instagram MCP module.
	defaultAccountEnvironment = "default"
	// instagramToolkitSlug documents instagramToolkitSlug in the Instagram MCP module.
	instagramToolkitSlug = "instagram"
)

// Account configures one Instagram connection through Composio bound to a fixed
// UserID and ConnectedAccountID for an authenticated MCP subject. Neither
// UserID nor ConnectedAccountID is ever accepted as a tool argument.
type Account struct {
	// Alias is the unique short name per subject passed in the "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in instagram_list_accounts.
	Label string
	// APIKey is the Composio project API key wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Instagram connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Instagram toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}

// accountConfig documents accountConfig in the Instagram MCP module.
type accountConfig struct {
	// APIKey documents accountConfig.APIKey in the Instagram MCP module.
	APIKey composio.Secret
	// UserID documents accountConfig.UserID in the Instagram MCP module.
	UserID string
	// ConnectedAccountID documents accountConfig.ConnectedAccountID in the Instagram MCP module.
	ConnectedAccountID string
	// ToolkitVersion documents accountConfig.ToolkitVersion in the Instagram MCP module.
	ToolkitVersion string
	// BaseURL documents accountConfig.BaseURL in the Instagram MCP module.
	BaseURL string
	// HTTPClient documents accountConfig.HTTPClient in the Instagram MCP module.
	HTTPClient *http.Client
	// AllowCustomHosts documents accountConfig.AllowCustomHosts in the Instagram MCP module.
	AllowCustomHosts bool
}

// boundClient documents boundClient in the Instagram MCP module.
type boundClient struct {
	// composio documents boundClient.composio in the Instagram MCP module.
	composio *composio.Client
	// instagram documents boundClient.instagram in the Instagram MCP module.
	instagram *instagram.Client
	// userID documents boundClient.userID in the Instagram MCP module.
	userID string
	// connectedAccountID documents boundClient.connectedAccountID in the Instagram MCP module.
	connectedAccountID string
}

// resolvedAccount documents resolvedAccount in the Instagram MCP module.
type resolvedAccount = accounts.Resolved[boundClient]

// AccountRegistry manages per-subject Instagram accounts backed by go-sdk-mcp's
// generic accounts.Registry, plus the server-configured media host allowlist.
type AccountRegistry struct {
	// inner documents AccountRegistry.inner in the Instagram MCP module.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts documents AccountRegistry.allowCustomHosts in the Instagram MCP module.
	allowCustomHosts bool

	// mu documents AccountRegistry.mu in the Instagram MCP module.
	mu sync.RWMutex
	// allowedMediaHosts documents AccountRegistry.allowedMediaHosts in the Instagram MCP module.
	allowedMediaHosts map[string]struct{}
}

// isLoopbackHost documents isLoopbackHost in the Instagram MCP module.
func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// validateComposioBaseURL documents validateComposioBaseURL in the Instagram MCP module.
func validateComposioBaseURL(rawURL string, allowCustom bool) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil
	}
	u, err := url.Parse(trimmed)
	if err != nil || !u.IsAbs() || u.Hostname() == "" {
		return fmt.Errorf("instagrammcp: invalid BaseURL %q", rawURL)
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	scheme := strings.ToLower(u.Scheme)
	if !allowCustom {
		if scheme != "https" || host != officialBaseHost {
			return fmt.Errorf("instagrammcp: BaseURL must use https://%s unless WithCustomHosts() is set", officialBaseHost)
		}
		return nil
	}
	if scheme != "https" && (scheme != "http" || !isLoopbackHost(host)) {
		return errors.New("instagrammcp: custom BaseURL must use https (or http only for loopback addresses)")
	}
	return nil
}

// buildBoundClient documents buildBoundClient in the Instagram MCP module.
func buildBoundClient(entry accounts.Entry[accountConfig]) (boundClient, error) {
	return buildBoundClientWith(entry, composio.NewClient, instagram.NewClient)
}

// buildBoundClientWith documents buildBoundClientWith in the Instagram MCP module.
func buildBoundClientWith(
	entry accounts.Entry[accountConfig],
	newComposio func(...composio.Option) (*composio.Client, error),
	newInstagram func(*composio.Client, ...instagram.Option) (*instagram.Client, error),
) (boundClient, error) {
	cfg := entry.Config
	if cfg.APIKey.IsZero() {
		return boundClient{}, errors.New("instagrammcp: account APIKey is required")
	}
	userID := strings.TrimSpace(cfg.UserID)
	if userID == "" {
		return boundClient{}, errors.New("instagrammcp: account UserID is required")
	}
	connectedID := strings.TrimSpace(cfg.ConnectedAccountID)
	if connectedID == "" {
		return boundClient{}, errors.New("instagrammcp: account ConnectedAccountID is required")
	}
	if err := validateComposioBaseURL(cfg.BaseURL, cfg.AllowCustomHosts); err != nil {
		return boundClient{}, err
	}

	cOpts := []composio.Option{composio.WithAPIKey(cfg.APIKey)}
	if baseURL := strings.TrimSpace(cfg.BaseURL); baseURL != "" {
		cOpts = append(cOpts, composio.WithBaseURL(baseURL))
	}
	if cfg.HTTPClient != nil {
		cOpts = append(cOpts, composio.WithHTTPClient(cfg.HTTPClient))
	}
	baseCli, err := newComposio(cOpts...)
	if err != nil {
		return boundClient{}, fmt.Errorf("instagrammcp: create composio client: %w", err)
	}

	igOpts := []instagram.Option{
		instagram.WithUserID(userID),
		instagram.WithConnectedAccountID(connectedID),
	}
	if v := strings.TrimSpace(cfg.ToolkitVersion); v != "" {
		igOpts = append(igOpts, instagram.WithVersion(v))
	}
	igCli, err := newInstagram(baseCli, igOpts...)
	if err != nil {
		return boundClient{}, fmt.Errorf("instagrammcp: create instagram client: %w", err)
	}
	return boundClient{
		composio:           baseCli,
		instagram:          igCli,
		userID:             userID,
		connectedAccountID: connectedID,
	}, nil
}

// NewAccountRegistry creates an empty per-subject Instagram AccountRegistry.
// By default only https://backend.composio.dev is allowed; pass
// WithCustomHosts() to allow custom HTTPS or local loopback URLs.
func NewAccountRegistry(opts ...Option) *AccountRegistry {
	var cfg moduleConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	reg := &AccountRegistry{
		inner: accounts.NewRegistry(
			buildBoundClient,
			accounts.WithServiceName("Instagram"),
			accounts.WithListToolName("instagram_list_accounts"),
			accounts.WithAllowedEnvironments(defaultAccountEnvironment),
		),
		allowCustomHosts:  cfg.allowCustomHosts,
		allowedMediaHosts: make(map[string]struct{}),
	}
	for _, h := range cfg.allowedMediaHosts {
		if norm, err := normalizeMediaHost(h); err == nil {
			reg.allowedMediaHosts[norm] = struct{}{}
		}
	}
	return reg
}

// Register validates acc and stores it under subject (use "local" for STDIO).
func (r *AccountRegistry) Register(subject string, acc Account) error {
	return r.inner.Register(subject, accounts.Entry[accountConfig]{
		Alias:       acc.Alias,
		Label:       acc.Label,
		Environment: defaultAccountEnvironment,
		Config: accountConfig{
			APIKey:             acc.APIKey,
			UserID:             acc.UserID,
			ConnectedAccountID: acc.ConnectedAccountID,
			ToolkitVersion:     acc.ToolkitVersion,
			BaseURL:            acc.BaseURL,
			HTTPClient:         acc.HTTPClient,
			AllowCustomHosts:   r.allowCustomHosts,
		},
	})
}

// List returns the sorted secret-free account summaries owned by subject.
func (r *AccountRegistry) List(subject string) []accounts.Summary {
	return r.inner.List(subject)
}

// ListAccounts implements sdkmcp.AccountLister.
func (r *AccountRegistry) ListAccounts(ctx context.Context, subject string) ([]string, error) {
	return r.inner.ListAccounts(ctx, subject)
}

// Resolve returns the resolved Instagram account for (subject, alias).
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error) {
	return r.inner.Resolve(subject, alias)
}

// addAllowedMediaHosts documents addAllowedMediaHosts in the Instagram MCP module.
func (r *AccountRegistry) addAllowedMediaHosts(hosts []string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, h := range hosts {
		norm, err := normalizeMediaHost(h)
		if err != nil {
			return err
		}
		r.allowedMediaHosts[norm] = struct{}{}
	}
	return nil
}

// isMediaHostAllowed documents isMediaHostAllowed in the Instagram MCP module.
func (r *AccountRegistry) isMediaHostAllowed(host string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	_, ok := r.allowedMediaHosts[strings.ToLower(strings.TrimSpace(host))]
	return ok
}

// hasAllowedMediaHosts documents hasAllowedMediaHosts in the Instagram MCP module.
func (r *AccountRegistry) hasAllowedMediaHosts() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.allowedMediaHosts) > 0
}
