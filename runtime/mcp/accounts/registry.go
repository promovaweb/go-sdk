package accounts

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"sync"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// Entry holds the metadata and SDK-specific configuration passed to
// Registry.Register. The registry validates the metadata and invokes Builder
// to construct the underlying SDK client.
type Entry[Cfg any] struct {
	// Alias is the unique short name per user (normalized to lowercase).
	Alias string
	// Label is an optional human-readable description shown in list_accounts.
	Label string
	// Environment is an optional environment tag (for example, "sandbox" or "production").
	Environment string
	// Config carries the SDK-specific settings consumed by Builder.
	Config Cfg
}

// Resolved holds a registered account's normalized metadata and constructed SDK client.
type Resolved[Client any] struct {
	// Alias is the normalized account alias.
	Alias string
	// Label is the optional human-readable description.
	Label string
	// Environment is the normalized optional environment tag.
	Environment string
	// Client is the SDK client constructed by the registry Builder.
	Client Client
}

// Summary holds the secret-free account metadata returned by list_accounts tools.
type Summary struct {
	// Alias is the normalized account alias to pass in the "account" argument.
	Alias string `json:"alias"`
	// Label is the optional human-readable description.
	Label string `json:"label,omitempty"`
	// Environment is the optional environment tag (omitted when unused).
	Environment string `json:"environment,omitempty"`
}

// Builder validates entry and constructs the SDK client stored by Registry.
type Builder[Cfg any, Client any] func(entry Entry[Cfg]) (Client, error)

// registryConfig holds optional settings for a Registry.
type registryConfig struct {
	// serviceName identifies the upstream service in ToolError messages.
	serviceName string
	// listToolName names the tool suggested in hints when multiple accounts exist.
	listToolName string
	// allowedEnvs restricts Entry.Environment when non-empty.
	allowedEnvs []string
}

// Option customizes a Registry created with NewRegistry.
type Option func(*registryConfig)

// WithServiceName sets the human-readable service name used in ToolError messages.
func WithServiceName(name string) Option {
	return func(c *registryConfig) {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			c.serviceName = trimmed
		}
	}
}

// WithListToolName sets the account listing tool name referenced in error hints.
func WithListToolName(name string) Option {
	return func(c *registryConfig) {
		if trimmed := strings.TrimSpace(name); trimmed != "" {
			c.listToolName = trimmed
		}
	}
}

// WithAllowedEnvironments restricts Register to the listed normalized
// environment names (for example, "sandbox" or "sandbox", "production").
// When omitted, any environment (including empty) is accepted.
func WithAllowedEnvironments(envs ...string) Option {
	return func(c *registryConfig) {
		for _, env := range envs {
			if clean := strings.ToLower(strings.TrimSpace(env)); clean != "" && !slices.Contains(c.allowedEnvs, clean) {
				c.allowedEnvs = append(c.allowedEnvs, clean)
			}
		}
	}
}

// Registry stores per-user accounts in memory so each authenticated subject
// sees and resolves only its own aliases and SDK clients.
//
// Registry implements sdkmcp.AccountLister.
type Registry[Cfg any, Client any] struct {
	// mu guards bySubject.
	mu sync.RWMutex
	// builder constructs and validates the SDK client on Register.
	builder Builder[Cfg, Client]
	// cfg holds error message and environment validation settings.
	cfg registryConfig
	// bySubject maps Identity.Subject -> normalized alias -> Resolved[Client].
	bySubject map[string]map[string]Resolved[Client]
}

// NewRegistry creates an empty per-user Registry using builder to construct
// each account's SDK client during Register.
func NewRegistry[Cfg any, Client any](builder Builder[Cfg, Client], opts ...Option) *Registry[Cfg, Client] {
	cfg := registryConfig{
		serviceName:  "service",
		listToolName: "list_accounts",
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &Registry[Cfg, Client]{
		builder:   builder,
		cfg:       cfg,
		bySubject: make(map[string]map[string]Resolved[Client]),
	}
}

// Register validates entry, checks allowed environments when configured,
// invokes the registry Builder to construct the SDK client, and stores the
// account under subject (use "local" for STDIO mode).
func (r *Registry[Cfg, Client]) Register(subject string, entry Entry[Cfg]) error {
	if r.builder == nil {
		return errors.New("accounts: registry builder must not be nil")
	}
	sub := strings.TrimSpace(subject)
	alias := strings.ToLower(strings.TrimSpace(entry.Alias))
	env := strings.ToLower(strings.TrimSpace(entry.Environment))
	if sub == "" {
		return errors.New("accounts: subject must not be empty")
	}
	if alias == "" {
		return errors.New("accounts: alias must not be empty")
	}
	if len(r.cfg.allowedEnvs) > 0 && !slices.Contains(r.cfg.allowedEnvs, env) {
		return fmt.Errorf("accounts: environment %q is not allowed (allowed: %s)", env, strings.Join(r.cfg.allowedEnvs, ", "))
	}

	entry.Alias = alias
	entry.Label = strings.TrimSpace(entry.Label)
	entry.Environment = env

	client, err := r.builder(entry)
	if err != nil {
		return err
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.bySubject[sub] == nil {
		r.bySubject[sub] = make(map[string]Resolved[Client])
	}
	r.bySubject[sub][alias] = Resolved[Client]{
		Alias:       alias,
		Label:       entry.Label,
		Environment: env,
		Client:      client,
	}
	return nil
}

// Remove deletes alias from subject and reports whether an entry was removed.
func (r *Registry[Cfg, Client]) Remove(subject, alias string) bool {
	sub := strings.TrimSpace(subject)
	clean := strings.ToLower(strings.TrimSpace(alias))

	r.mu.Lock()
	defer r.mu.Unlock()
	owned := r.bySubject[sub]
	if _, ok := owned[clean]; !ok {
		return false
	}
	delete(owned, clean)
	if len(owned) == 0 {
		delete(r.bySubject, sub)
	}
	return true
}

// HasEnvironment reports whether any registered account across all subjects
// targets env (case-insensitive).
func (r *Registry[Cfg, Client]) HasEnvironment(env string) bool {
	target := strings.ToLower(strings.TrimSpace(env))
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, owned := range r.bySubject {
		for _, acc := range owned {
			if acc.Environment == target {
				return true
			}
		}
	}
	return false
}

// List returns the sorted secret-free account summaries owned by subject.
func (r *Registry[Cfg, Client]) List(subject string) []Summary {
	r.mu.RLock()
	defer r.mu.RUnlock()
	owned := r.bySubject[strings.TrimSpace(subject)]
	if len(owned) == 0 {
		return []Summary{}
	}
	out := make([]Summary, 0, len(owned))
	for _, acc := range owned {
		out = append(out, Summary{
			Alias:       acc.Alias,
			Label:       acc.Label,
			Environment: acc.Environment,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Alias < out[j].Alias })
	return out
}

// ListAccounts implements sdkmcp.AccountLister, returning sorted account
// aliases owned by subject.
func (r *Registry[Cfg, Client]) ListAccounts(_ context.Context, subject string) ([]string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return sortedAliases(r.bySubject[strings.TrimSpace(subject)]), nil
}

// Resolve returns the exact Resolved[Client] for (subject, alias).
//
// When alias is empty and subject owns exactly one account, that account is
// returned. When subject owns zero or multiple accounts and alias is omitted,
// or when alias is not owned by subject, Resolve returns a structured
// *sdkmcp.ToolError without ever guessing or crossing user boundaries.
func (r *Registry[Cfg, Client]) Resolve(subject, alias string) (Resolved[Client], error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	owned := r.bySubject[strings.TrimSpace(subject)]
	if len(owned) == 0 {
		return Resolved[Client]{}, sdkmcp.NewToolError(
			sdkmcp.CodeAccountNotConfigured,
			fmt.Sprintf("No %s account is configured for this user.", r.cfg.serviceName),
			fmt.Sprintf("Register at least one %s account for this user before calling tools.", r.cfg.serviceName),
		)
	}

	clean := strings.ToLower(strings.TrimSpace(alias))
	if clean == "" {
		if len(owned) == 1 {
			for _, acc := range owned {
				return acc, nil
			}
		}
		return Resolved[Client]{}, sdkmcp.NewToolError(
			sdkmcp.CodeAccountRequired,
			fmt.Sprintf("Multiple accounts are configured (%s); specify the \"account\" parameter.", strings.Join(sortedAliases(owned), ", ")),
			fmt.Sprintf("Pass one of your configured account aliases in \"account\", or call %s first.", r.cfg.listToolName),
		)
	}

	acc, ok := owned[clean]
	if !ok {
		return Resolved[Client]{}, sdkmcp.NewToolError(
			sdkmcp.CodeAccountNotFound,
			fmt.Sprintf("Account %q is not configured for this user (available: %s).", clean, strings.Join(sortedAliases(owned), ", ")),
			fmt.Sprintf("Choose one of your available account aliases returned by %s.", r.cfg.listToolName),
		)
	}
	return acc, nil
}

// sortedAliases returns sorted alias keys from owned.
func sortedAliases[Client any](owned map[string]Resolved[Client]) []string {
	aliases := make([]string, 0, len(owned))
	for a := range owned {
		aliases = append(aliases, a)
	}
	sort.Strings(aliases)
	return aliases
}
