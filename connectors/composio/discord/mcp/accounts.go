package discordmcp

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/composio"
	discord "github.com/promovaweb/go-sdk/connectors/composio/discord"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
)

// officialComposioHost is the only Composio API host allowed by default.
const officialComposioHost = "backend.composio.dev"

// discordBotToolkitSlug is the expected Composio toolkit slug for Discord Bot.
const discordBotToolkitSlug = "discordbot"

// Account holds the fixed Composio credentials and Discord Bot connection
// identifiers bound to a single subject in AccountRegistry.
type Account struct {
	// Alias is the short caller-facing name of this account (for example, "comunidade").
	Alias string
	// Label is an optional human-readable display name shown in previews.
	Label string
	// APIKey is the Composio Platform API key wrapped in a Secret.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user identifier for this connection.
	UserID string
	// ConnectedAccountID is the fixed Composio connected account ID for Discord Bot.
	ConnectedAccountID string
	// BaseURL optionally overrides the Composio API base URL (requires WithCustomHosts for non-official hosts).
	BaseURL string
	// ToolkitVersion optionally overrides the pinned discordbot toolkit version.
	ToolkitVersion string
	// HTTPClient optionally overrides the HTTP client used by composio-sdk-go.
	HTTPClient *http.Client
}

// accountConfig is the internal immutable configuration stored in accounts.Registry.
type accountConfig struct {
	// APIKey is the Composio API key.
	APIKey composio.Secret
	// UserID is the fixed Composio end-user ID.
	UserID string
	// ConnectedAccountID is the fixed Composio connected account ID.
	ConnectedAccountID string
	// BaseURL is the optional Composio API base URL.
	BaseURL string
	// ToolkitVersion is the optional pinned toolkit version.
	ToolkitVersion string
	// HTTPClient is the optional HTTP client.
	HTTPClient *http.Client
	// AllowCustomHosts indicates whether non-official hosts are permitted.
	AllowCustomHosts bool
}

// boundClient holds the initialized Composio and Discord Bot SDK clients bound
// to a fixed UserID and ConnectedAccountID.
type boundClient struct {
	// composio is the underlying Composio Platform API client.
	composio *composio.Client
	// bot is the typed Discord Bot client bound to UserID and ConnectedAccountID.
	bot *discord.BotClient
	// userID is the fixed Composio end-user ID.
	userID string
	// connectedAccountID is the fixed Composio connected account ID.
	connectedAccountID string
}

// resolvedAccount pairs account metadata with its initialized boundClient.
type resolvedAccount struct {
	// Alias is the registered account alias.
	Alias string
	// Label is the optional display label.
	Label string
	// Client is the initialized boundClient for this account.
	Client boundClient
}

// AccountRegistry stores Discord Bot Composio accounts isolated per subject.
type AccountRegistry struct {
	// inner is the shared go-sdk-mcp accounts registry.
	inner *accounts.Registry[accountConfig, boundClient]
	// allowCustomHosts permits non-official HTTPS hosts and loopback HTTP in tests.
	allowCustomHosts bool
}

// isLoopbackHost reports whether host resolves to a loopback address or localhost.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// validateComposioBaseURL enforces HTTPS and the official Composio host unless
// allowCustom is explicitly enabled.
func validateComposioBaseURL(rawURL string, allowCustom bool) error {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return nil
	}
	u, err := url.Parse(trimmed)
	if err != nil {
		return fmt.Errorf("discordmcp: invalid BaseURL: %w", err)
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "https" && scheme != "http" {
		return fmt.Errorf("discordmcp: unsupported BaseURL scheme %q", u.Scheme)
	}
	if u.User != nil {
		return errors.New("discordmcp: BaseURL must not contain embedded credentials")
	}
	host := u.Hostname()
	if host == "" {
		return errors.New("discordmcp: BaseURL host is required")
	}
	if !allowCustom {
		if scheme != "https" || !strings.EqualFold(host, officialComposioHost) {
			return fmt.Errorf("discordmcp: BaseURL host %q is not the official Composio host %q", host, officialComposioHost)
		}
		return nil
	}
	if scheme == "http" && !isLoopbackHost(host) {
		return fmt.Errorf("discordmcp: plain http BaseURL %q is allowed only for loopback hosts", host)
	}
	return nil
}

// buildBoundClient validates entry and constructs a boundClient.
func buildBoundClient(entry accounts.Entry[accountConfig]) (boundClient, error) {
	return buildBoundClientWith(entry, composio.NewClient, discord.NewBotClient)
}

// buildBoundClientWith validates entry and constructs a boundClient using the
// provided Composio and Discord Bot constructors.
func buildBoundClientWith(
	entry accounts.Entry[accountConfig],
	newComposio func(...composio.Option) (*composio.Client, error),
	newBot func(*composio.Client, ...discord.BotOption) (*discord.BotClient, error),
) (boundClient, error) {
	if entry.Config.APIKey.IsZero() {
		return boundClient{}, errors.New("discordmcp: account APIKey is required")
	}
	userID := strings.TrimSpace(entry.Config.UserID)
	if userID == "" {
		return boundClient{}, errors.New("discordmcp: account UserID is required")
	}
	connectedAccountID := strings.TrimSpace(entry.Config.ConnectedAccountID)
	if connectedAccountID == "" {
		return boundClient{}, errors.New("discordmcp: account ConnectedAccountID is required")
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
		return boundClient{}, fmt.Errorf("discordmcp: failed to initialize Composio client: %w", err)
	}

	botOpts := []discord.BotOption{
		discord.WithBotUserID(userID),
		discord.WithBotConnectedAccountID(connectedAccountID),
	}
	if strings.TrimSpace(entry.Config.ToolkitVersion) != "" {
		botOpts = append(botOpts, discord.WithBotVersion(strings.TrimSpace(entry.Config.ToolkitVersion)))
	}
	botCli, err := newBot(baseCli, botOpts...)
	if err != nil {
		return boundClient{}, fmt.Errorf("discordmcp: failed to initialize Discord Bot client: %w", err)
	}

	return boundClient{
		composio:           baseCli,
		bot:                botCli,
		userID:             userID,
		connectedAccountID: connectedAccountID,
	}, nil
}

// NewAccountRegistry creates an AccountRegistry isolated per authenticated subject.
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

// Register binds a Discord Bot Composio account to subject.
func (r *AccountRegistry) Register(subject string, acc Account) error {
	return r.inner.Register(subject, accounts.Entry[accountConfig]{
		Alias: acc.Alias,
		Label: acc.Label,
		Config: accountConfig{
			APIKey:             acc.APIKey,
			UserID:             acc.UserID,
			ConnectedAccountID: acc.ConnectedAccountID,
			BaseURL:            acc.BaseURL,
			ToolkitVersion:     acc.ToolkitVersion,
			HTTPClient:         acc.HTTPClient,
			AllowCustomHosts:   r.allowCustomHosts,
		},
	})
}

// List returns non-secret summaries of accounts registered for subject.
func (r *AccountRegistry) List(subject string) []accounts.Summary {
	return r.inner.List(subject)
}

// ListAccounts implements sdkmcp.AccountLister for subject.
func (r *AccountRegistry) ListAccounts(ctx context.Context, subject string) ([]string, error) {
	return r.inner.ListAccounts(ctx, subject)
}

// Resolve looks up the account for subject and alias.
func (r *AccountRegistry) Resolve(subject, alias string) (resolvedAccount, error) {
	res, err := r.inner.Resolve(subject, alias)
	if err != nil {
		return resolvedAccount{}, err
	}
	return resolvedAccount{
		Alias:  res.Alias,
		Label:  res.Label,
		Client: res.Client,
	}, nil
}
