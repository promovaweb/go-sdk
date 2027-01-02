package asaasmcp

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

const (
	// productionKeyPrefix is the documented Asaas prefix for production API keys.
	productionKeyPrefix = "$aact_prod_"
	// sandboxKeyPrefix is the documented Asaas prefix for sandbox API keys.
	sandboxKeyPrefix = "$aact_hmlg_"
	// officialProductionHost is the official Asaas production API hostname.
	officialProductionHost = "api.asaas.com"
	// officialSandboxHost is the official Asaas sandbox API hostname.
	officialSandboxHost = "api-sandbox.asaas.com"
)

// Account binds a human-friendly alias (such as "principal" or "sandbox") to
// credentials and an explicit Asaas environment owned by one user subject.
//
// AccountRegistry.Register builds the internal *asaas.Client itself after
// validating that APIKey, Environment, and any optional BaseURL agree, so a
// production client can never be disguised as a sandbox account.
type Account struct {
	// Alias is the short unique name passed in the tool's "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in asaas_list_accounts.
	Label string
	// Environment is the Asaas environment (asaas.Sandbox or asaas.Production).
	Environment asaas.Environment
	// APIKey is the Asaas API key wrapped in asaas.Secret. Never included in errors.
	APIKey asaas.Secret
	// BaseURL optionally overrides the Asaas API base URL (used in local tests).
	BaseURL string
	// HTTPClient optionally overrides the underlying HTTP client.
	HTTPClient *http.Client
	// ApplicationName optionally identifies the caller in the Asaas User-Agent header.
	ApplicationName string

	// Client is the validated *asaas.Client constructed internally by Register.
	client *asaas.Client
}

// AccountSummary is the secret-free account metadata returned by asaas_list_accounts.
type AccountSummary struct {
	// Alias is the short name to pass in the "account" argument of other tools.
	Alias string `json:"alias"`
	// Label is the human-readable description of this account.
	Label string `json:"label,omitempty"`
	// Environment identifies whether this account targets sandbox or production.
	Environment asaas.Environment `json:"environment"`
}

// AccountRegistry stores per-user Asaas accounts in memory so each
// authenticated user sees and accesses only their own Asaas accounts.
type AccountRegistry struct {
	// mu guards bySubject.
	mu sync.RWMutex
	// allowProduction reports whether production accounts may be registered.
	allowProduction bool
	// bySubject maps Identity.Subject -> normalized alias -> Account.
	bySubject map[string]map[string]Account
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
	return &AccountRegistry{
		allowProduction: cfg.allowProduction,
		bySubject:       make(map[string]map[string]Account),
	}
}

// validateKeyAndURLAgainstEnv ensures the API key prefix and any custom BaseURL
// never contradict the declared Environment, without ever leaking the key value.
func validateKeyAndURLAgainstEnv(env asaas.Environment, key asaas.Secret, baseURL string) error {
	raw := strings.TrimSpace(key.Reveal())
	switch {
	case env == asaas.Sandbox && strings.HasPrefix(raw, productionKeyPrefix):
		return errors.New("asaasmcp: production API key prefix cannot be registered on a sandbox account")
	case env == asaas.Production && strings.HasPrefix(raw, sandboxKeyPrefix):
		return errors.New("asaasmcp: sandbox API key prefix cannot be registered on a production account")
	}
	if trimmed := strings.TrimSpace(baseURL); trimmed != "" {
		u, err := url.Parse(trimmed)
		if err != nil || u.Host == "" {
			return errors.New("asaasmcp: account base URL is invalid")
		}
		host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
		isAsaasDomain := host == "asaas.com" || strings.HasSuffix(host, ".asaas.com")
		if isAsaasDomain {
			switch env {
			case asaas.Sandbox:
				if host != officialSandboxHost && host != "sandbox.asaas.com" {
					return errors.New("asaasmcp: non-sandbox asaas.com host cannot be used on a sandbox account")
				}
			case asaas.Production:
				if host != officialProductionHost && host != "www.asaas.com" {
					return errors.New("asaasmcp: non-production asaas.com host cannot be used on a production account")
				}
			}
		}
	}
	return nil
}

// Register validates acc, constructs its internal *asaas.Client, and stores it
// under subject (use "local" for STDIO mode). Production accounts are rejected
// unless the registry was created with WithProduction().
func (r *AccountRegistry) Register(subject string, acc Account) error {
	sub := strings.TrimSpace(subject)
	alias := strings.ToLower(strings.TrimSpace(acc.Alias))
	if sub == "" {
		return errors.New("asaasmcp: account subject must not be empty")
	}
	if alias == "" {
		return errors.New("asaasmcp: account alias must not be empty")
	}
	if acc.APIKey.IsZero() {
		return errors.New("asaasmcp: account APIKey must not be empty")
	}
	switch acc.Environment {
	case asaas.Sandbox:
	case asaas.Production:
		if !r.allowProduction {
			return errors.New("asaasmcp: production account rejected; create registry and server with WithProduction()")
		}
	default:
		return errors.New("asaasmcp: account environment must be asaas.Sandbox or asaas.Production")
	}
	if err := validateKeyAndURLAgainstEnv(acc.Environment, acc.APIKey, acc.BaseURL); err != nil {
		return err
	}

	appName := strings.TrimSpace(acc.ApplicationName)
	if appName == "" {
		appName = "asaas-mcp/0.2.0"
	}
	cliOpts := []asaas.Option{
		asaas.WithEnvironment(acc.Environment),
		asaas.WithAuth(asaas.APIKeyAuth(acc.APIKey)),
		asaas.WithApplicationName(appName),
		asaas.WithMaxConcurrentGETs(asaas.DefaultMaxConcurrentGETs),
	}
	if strings.TrimSpace(acc.BaseURL) != "" {
		cliOpts = append(cliOpts, asaas.WithBaseURL(acc.BaseURL))
	}
	if acc.HTTPClient != nil {
		cliOpts = append(cliOpts, asaas.WithHTTPClient(acc.HTTPClient))
	}
	cli, err := asaas.NewClient(cliOpts...)
	if err != nil {
		return fmt.Errorf("asaasmcp: failed to initialize Asaas client: %w", err)
	}

	acc.Alias = alias
	acc.client = cli

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.bySubject[sub] == nil {
		r.bySubject[sub] = make(map[string]Account)
	}
	r.bySubject[sub][alias] = acc
	return nil
}

// HasProduction reports whether any registered account targets production.
func (r *AccountRegistry) HasProduction() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, owned := range r.bySubject {
		for _, acc := range owned {
			if acc.Environment == asaas.Production {
				return true
			}
		}
	}
	return false
}

// List returns the sorted secret-free accounts visible to subject.
func (r *AccountRegistry) List(subject string) []AccountSummary {
	r.mu.RLock()
	defer r.mu.RUnlock()
	owned := r.bySubject[strings.TrimSpace(subject)]
	if len(owned) == 0 {
		return []AccountSummary{}
	}
	out := make([]AccountSummary, 0, len(owned))
	for _, acc := range owned {
		out = append(out, AccountSummary{
			Alias:       acc.Alias,
			Label:       acc.Label,
			Environment: acc.Environment,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Alias < out[j].Alias })
	return out
}

// Resolve returns the exact Account for (subject, alias).
//
// If alias is empty and subject owns exactly one account, that account is
// returned. If subject owns zero or multiple accounts and alias is empty, or if
// alias does not belong to subject, Resolve returns a clear ToolError listing
// the caller's own aliases without ever guessing.
func (r *AccountRegistry) Resolve(subject, alias string) (Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	owned := r.bySubject[strings.TrimSpace(subject)]
	if len(owned) == 0 {
		return Account{}, sdkmcp.NewToolError(
			"account_not_configured",
			"No Asaas account is configured for this user.",
			"Register at least one Asaas account for this user before calling Asaas tools.",
		)
	}

	clean := strings.ToLower(strings.TrimSpace(alias))
	if clean == "" {
		if len(owned) == 1 {
			for _, acc := range owned {
				return acc, nil
			}
		}
		return Account{}, sdkmcp.NewToolError(
			"account_required",
			fmt.Sprintf("Multiple accounts are configured (%s); specify the \"account\" parameter.", strings.Join(sortedAliases(owned), ", ")),
			"Pass one of your configured account aliases in the \"account\" field, or call asaas_list_accounts first.",
		)
	}

	acc, ok := owned[clean]
	if !ok {
		return Account{}, sdkmcp.NewToolError(
			"account_not_found",
			fmt.Sprintf("Account %q is not configured for this user (available: %s).", clean, strings.Join(sortedAliases(owned), ", ")),
			"Choose one of your available account aliases returned by asaas_list_accounts.",
		)
	}
	return acc, nil
}

// sortedAliases returns sorted alias names from owned.
func sortedAliases(owned map[string]Account) []string {
	aliases := make([]string, 0, len(owned))
	for a := range owned {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)
	return aliases
}
