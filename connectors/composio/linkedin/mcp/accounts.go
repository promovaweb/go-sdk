package linkedinmcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	linkedin "github.com/promovaweb/go-sdk/connectors/composio/linkedin"
)

// officialComposioHost is the only Composio API host permitted by default.
const officialComposioHost = "backend.composio.dev"

// linkedinToolkitSlug is the required Composio toolkit slug for connected accounts.
const linkedinToolkitSlug = "linkedin"

// Account holds the fixed Composio and LinkedIn connection parameters for one
// registered account belonging to a specific authenticated user (subject).
// Neither UserID nor ConnectedAccountID is ever accepted as a tool argument.
type Account struct {
	// Alias is the short account name visible to the assistant (for example, "pessoal").
	Alias string
	// Label is an optional human-readable label shown in previews and account listings.
	Label string
	// APIKey is the Composio API key wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user identifier owning this connected account.
	UserID string
	// ConnectedAccountID is the fixed Composio LinkedIn connected account ID.
	ConnectedAccountID string
	// BaseURL overrides the Composio API base URL (requires WithCustomHosts()).
	BaseURL string
	// ToolkitVersion optionally overrides the LinkedIn toolkit version sent to Composio.
	ToolkitVersion string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}

// accountConfig is the internal typed config stored in accounts.Registry.
type accountConfig struct {
	// APIKey is the Composio API key secret.
	APIKey composio.Secret
	// UserID is the fixed Composio user identifier.
	UserID string
	// ConnectedAccountID is the fixed Composio connected account identifier.
	ConnectedAccountID string
	// BaseURL is the validated Composio API base URL.
	BaseURL string
	// ToolkitVersion is the optional LinkedIn toolkit version.
	ToolkitVersion string
	// HTTPClient is the optional custom HTTP client.
	HTTPClient *http.Client
}

// boundClient pairs a typed *linkedin.Client with its underlying *composio.Client
// and fixed ownership identifiers so every tool call can verify ownership.
type boundClient struct {
	// li is the typed LinkedIn Composio client.
	li *linkedin.Client
	// composio is the underlying Composio Platform client used for ownership checks.
	composio *composio.Client
	// userID is the fixed Composio user identifier for this account.
	userID string
	// connectedAccountID is the fixed Composio connected account ID for this account.
	connectedAccountID string
}

// resolvedAccount holds an authenticated caller's resolved account metadata and client.
type resolvedAccount = accounts.Resolved[boundClient]

// AccountRegistry manages per-user LinkedIn accounts isolated by subject.
type AccountRegistry struct {
	// inner is the generic subject-scoped go-sdk-mcp account registry.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP in tests).
	allowCustomHosts bool
}

// NewAccountRegistry creates an empty AccountRegistry enforcing the official
// Composio host unless WithCustomHosts() is passed.
func NewAccountRegistry(opts ...Option) *AccountRegistry {
	var cfg moduleConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &AccountRegistry{
		inner:            accounts.NewRegistry(buildBoundClient),
		allowCustomHosts: cfg.allowCustomHosts,
	}
}

// Register binds a LinkedIn account to subject. APIKey, UserID, and
// ConnectedAccountID are mandatory and fixed at registration time.
func (r *AccountRegistry) Register(subject string, acc Account) error {
	if r == nil || r.inner == nil {
		return errors.New("linkedinmcp: account registry is nil")
	}
	if acc.APIKey.IsZero() {
		return errors.New("linkedinmcp: account APIKey is required")
	}
	userID := strings.TrimSpace(acc.UserID)
	if userID == "" {
		return errors.New("linkedinmcp: account UserID is required")
	}
	connID := strings.TrimSpace(acc.ConnectedAccountID)
	if connID == "" {
		return errors.New("linkedinmcp: account ConnectedAccountID is required")
	}
	baseURL := strings.TrimSpace(acc.BaseURL)
	if err := validateComposioBaseURL(baseURL, r.allowCustomHosts); err != nil {
		return err
	}

	return r.inner.Register(subject, accounts.Entry[accountConfig]{
		Alias: acc.Alias,
		Label: acc.Label,
		Config: accountConfig{
			APIKey:             acc.APIKey,
			UserID:             userID,
			ConnectedAccountID: connID,
			BaseURL:            baseURL,
			ToolkitVersion:     strings.TrimSpace(acc.ToolkitVersion),
			HTTPClient:         acc.HTTPClient,
		},
	})
}

// List returns the public account summaries registered for subject without
// exposing API keys, UserID, or ConnectedAccountID.
func (r *AccountRegistry) List(subject string) []accounts.Summary {
	if r == nil || r.inner == nil {
		return nil
	}
	return r.inner.List(subject)
}

// ListAccounts implements sdkmcp.AccountLister.
func (r *AccountRegistry) ListAccounts(ctx context.Context, subject string) ([]string, error) {
	return r.inner.ListAccounts(ctx, subject)
}

// Resolve returns the bound client for subject and alias.
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error) {
	if r == nil || r.inner == nil {
		return resolvedAccount{}, sdkmcp.NewToolError(
			"not_found",
			"No LinkedIn accounts are configured on this server.",
			"Register a LinkedIn account in AccountRegistry before starting the server.",
		)
	}
	return r.inner.Resolve(subject, alias)
}

// validateComposioBaseURL ensures BaseURL points to https://backend.composio.dev
// unless allowCustom is true (in which case HTTPS or loopback HTTP is permitted).
func validateComposioBaseURL(raw string, allowCustom bool) error {
	if raw == "" {
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return fmt.Errorf("linkedinmcp: invalid BaseURL %q", raw)
	}
	if u.User != nil {
		return errors.New("linkedinmcp: BaseURL must not contain embedded credentials")
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	isLoopback := host == "127.0.0.1" || host == "::1" || host == "localhost"
	if scheme != "https" && (scheme != "http" || !allowCustom || !isLoopback) {
		return fmt.Errorf("linkedinmcp: BaseURL %q must use https:// (plain http:// is allowed only for loopback with WithCustomHosts)", raw)
	}
	if !allowCustom && host != officialComposioHost {
		return fmt.Errorf("linkedinmcp: BaseURL host %q is not allowed (only %s is permitted without WithCustomHosts)", host, officialComposioHost)
	}
	return nil
}

// buildBoundClient constructs the Composio and LinkedIn clients for a registered account.
func buildBoundClient(entry accounts.Entry[accountConfig]) (boundClient, error) {
	return buildBoundClientWith(entry, composio.NewClient, linkedin.NewClient)
}

// buildBoundClientWith constructs the bound client using injectable constructors for testing.
func buildBoundClientWith(
	entry accounts.Entry[accountConfig],
	newComposio func(...composio.Option) (*composio.Client, error),
	newLinkedIn func(*composio.Client, ...linkedin.Option) (*linkedin.Client, error),
) (boundClient, error) {
	cfg := entry.Config
	if cfg.APIKey.IsZero() {
		return boundClient{}, errors.New("linkedinmcp: account APIKey is required")
	}
	if strings.TrimSpace(cfg.UserID) == "" {
		return boundClient{}, errors.New("linkedinmcp: account UserID is required")
	}
	if strings.TrimSpace(cfg.ConnectedAccountID) == "" {
		return boundClient{}, errors.New("linkedinmcp: account ConnectedAccountID is required")
	}

	cOpts := []composio.Option{
		composio.WithAPIKey(cfg.APIKey),
	}
	if cfg.BaseURL != "" {
		cOpts = append(cOpts, composio.WithBaseURL(cfg.BaseURL))
	}
	if cfg.HTTPClient != nil {
		cOpts = append(cOpts, composio.WithHTTPClient(cfg.HTTPClient))
	}
	cCli, err := newComposio(cOpts...)
	if err != nil {
		return boundClient{}, fmt.Errorf("linkedinmcp: create composio client: %w", err)
	}

	liOpts := []linkedin.Option{
		linkedin.WithUserID(cfg.UserID),
		linkedin.WithConnectedAccountID(cfg.ConnectedAccountID),
	}
	if cfg.ToolkitVersion != "" {
		liOpts = append(liOpts, linkedin.WithVersion(cfg.ToolkitVersion))
	}
	liCli, err := newLinkedIn(cCli, liOpts...)
	if err != nil {
		return boundClient{}, fmt.Errorf("linkedinmcp: create linkedin client: %w", err)
	}

	return boundClient{
		li:                 liCli,
		composio:           cCli,
		userID:             cfg.UserID,
		connectedAccountID: cfg.ConnectedAccountID,
	}, nil
}
