package sheetsmcp

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	sheets "github.com/promovaweb/go-sdk/connectors/composio/google-sheets"
)

const (
	// officialBaseHost is the official Composio Platform API v3.1 hostname.
	officialBaseHost = "backend.composio.dev"
	// defaultAccountEnvironment is the single environment label used by accounts.Registry.
	defaultAccountEnvironment = "default"
	// sheetsToolkitSlug is the expected Composio toolkit slug for Google Sheets connected accounts.
	sheetsToolkitSlug = "googlesheets"
)

// Account configures one Google Sheets connection through Composio bound to a
// fixed UserID and ConnectedAccountID for an authenticated MCP subject. Neither
// UserID nor ConnectedAccountID is ever accepted as a tool argument.
type Account struct {
	// Alias is the unique short name per subject passed in the "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in sheets_list_accounts.
	Label string
	// APIKey is the Composio project API key (x-api-key) wrapped in composio.Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID scoped to this account (required).
	UserID string
	// ConnectedAccountID is the fixed Composio Google Sheets connected account ID (required).
	ConnectedAccountID string
	// ToolkitVersion optionally overrides the pinned Google Sheets toolkit version.
	ToolkitVersion string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
}

// accountConfig holds the validated settings passed to accounts.Registry.
type accountConfig struct {
	// APIKey is the Composio project API key.
	APIKey composio.Secret
	// UserID is the fixed Composio user_id for all scoped operations.
	UserID string
	// ConnectedAccountID is the fixed Composio Google Sheets connected_account_id.
	ConnectedAccountID string
	// ToolkitVersion is the optional pinned Google Sheets toolkit version.
	ToolkitVersion string
	// BaseURL is an optional API base URL override.
	BaseURL string
	// HTTPClient is an optional HTTP client override.
	HTTPClient *http.Client
	// AllowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	AllowCustomHosts bool
}

// boundClient pairs the underlying *composio.Client and typed *sheets.Client
// with the immutable UserID and ConnectedAccountID registered for the account.
type boundClient struct {
	// composio is the base Composio Platform API v3.1 client used for ownership checks.
	composio *composio.Client
	// sheets is the typed Google Sheets toolkit client bound to userID and connectedAccountID.
	sheets *sheets.Client
	// userID is the fixed Composio user_id scoped to this registered account.
	userID string
	// connectedAccountID is the fixed Composio Google Sheets connected account ID.
	connectedAccountID string
}

// resolvedAccount is the resolved account metadata and bound Google Sheets client.
type resolvedAccount = accounts.Resolved[boundClient]

// AccountRegistry manages per-subject Google Sheets accounts backed by
// go-sdk-mcp's generic accounts.Registry.
type AccountRegistry struct {
	// inner is the generic per-subject account registry.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	allowCustomHosts bool
}

// isLoopbackHost reports whether normalized host is a local loopback address.
func isLoopbackHost(host string) bool {
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// validateComposioBaseURL ensures BaseURL points to the official Composio API
// host unless allowCustom is enabled via WithCustomHosts(). Even with
// WithCustomHosts(), plain http is allowed only for loopback addresses.
func validateComposioBaseURL(rawURL string, allowCustom bool) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil
	}
	u, err := url.Parse(trimmed)
	if err != nil || u.Host == "" {
		return errors.New("sheetsmcp: account base URL is invalid")
	}
	if u.User != nil {
		return errors.New("sheetsmcp: account base URL must not contain credentials")
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return errors.New("sheetsmcp: account base URL must use http or https")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !allowCustom {
		if scheme != "https" || host != officialBaseHost {
			return fmt.Errorf("sheetsmcp: custom base URL %q is not allowed without WithCustomHosts() (expected https://%s)", host, officialBaseHost)
		}
		return nil
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return fmt.Errorf("sheetsmcp: plain http base URL %q is allowed only for loopback hosts", host)
	}
	return nil
}

// buildBoundClient validates entry and constructs a boundClient.
func buildBoundClient(entry accounts.Entry[accountConfig]) (boundClient, error) {
	return buildBoundClientWith(entry, composio.NewClient, sheets.NewClient)
}

// buildBoundClientWith validates entry and constructs a boundClient using the
// provided Composio and Google Sheets constructors.
func buildBoundClientWith(
	entry accounts.Entry[accountConfig],
	newComposio func(...composio.Option) (*composio.Client, error),
	newSheets func(*composio.Client, ...sheets.Option) (*sheets.Client, error),
) (boundClient, error) {
	if entry.Config.APIKey.IsZero() {
		return boundClient{}, errors.New("sheetsmcp: account APIKey is required")
	}
	userID := strings.TrimSpace(entry.Config.UserID)
	if userID == "" {
		return boundClient{}, errors.New("sheetsmcp: account UserID is required")
	}
	connectedAccountID := strings.TrimSpace(entry.Config.ConnectedAccountID)
	if connectedAccountID == "" {
		return boundClient{}, errors.New("sheetsmcp: account ConnectedAccountID is required")
	}
	if err := validateComposioBaseURL(entry.Config.BaseURL, entry.Config.AllowCustomHosts); err != nil {
		return boundClient{}, err
	}

	cliOpts := []composio.Option{
		composio.WithAPIKey(entry.Config.APIKey),
	}
	if entry.Config.HTTPClient != nil {
		cliOpts = append(cliOpts, composio.WithHTTPClient(entry.Config.HTTPClient))
	}
	if strings.TrimSpace(entry.Config.BaseURL) != "" {
		cliOpts = append(cliOpts, composio.WithBaseURL(strings.TrimSpace(entry.Config.BaseURL)))
	}
	baseCli, err := newComposio(cliOpts...)
	if err != nil {
		return boundClient{}, fmt.Errorf("sheetsmcp: failed to initialize Composio client: %w", err)
	}

	sheetsOpts := []sheets.Option{
		sheets.WithUserID(userID),
		sheets.WithConnectedAccountID(connectedAccountID),
	}
	if strings.TrimSpace(entry.Config.ToolkitVersion) != "" {
		sheetsOpts = append(sheetsOpts, sheets.WithVersion(strings.TrimSpace(entry.Config.ToolkitVersion)))
	}
	sheetsCli, err := newSheets(baseCli, sheetsOpts...)
	if err != nil {
		return boundClient{}, fmt.Errorf("sheetsmcp: failed to initialize Google Sheets client: %w", err)
	}

	return boundClient{
		composio:           baseCli,
		sheets:             sheetsCli,
		userID:             userID,
		connectedAccountID: connectedAccountID,
	}, nil
}

// NewAccountRegistry creates an empty per-subject AccountRegistry. By default,
// only the official Composio API host (https://backend.composio.dev) is
// allowed; pass WithCustomHosts() to allow custom HTTPS or local loopback URLs.
func NewAccountRegistry(opts ...Option) *AccountRegistry {
	var cfg moduleConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &AccountRegistry{
		inner: accounts.NewRegistry(
			buildBoundClient,
			accounts.WithServiceName("Google Sheets"),
			accounts.WithListToolName("sheets_list_accounts"),
			accounts.WithAllowedEnvironments(defaultAccountEnvironment),
		),
		allowCustomHosts: cfg.allowCustomHosts,
	}
}

// Register validates acc, constructs its internal *composio.Client and
// *sheets.Client bound to acc.UserID and acc.ConnectedAccountID, and stores it
// under subject (use "local" for STDIO mode).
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

// Resolve returns the resolved Google Sheets account for (subject, alias).
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error) {
	return r.inner.Resolve(subject, alias)
}
