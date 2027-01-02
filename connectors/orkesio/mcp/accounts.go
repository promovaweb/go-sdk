package orkesiomcp

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/orkesio"
)

// Account binds a human-friendly alias (such as "comercial" or "suporte") to an
// already-configured Orkesio SDK client owned by one user subject.
type Account struct {
	// Alias is the short unique name passed in the tool's "account" parameter.
	Alias string
	// Label is an optional human-readable description shown in list_accounts.
	Label string
	// Client is the Orkesio SDK client configured for this inbox.
	Client *orkesio.Client
}

// AccountSummary is the secret-free account metadata returned by list_accounts.
type AccountSummary struct {
	// Alias is the short name to pass in the "account" argument of other tools.
	Alias string `json:"alias"`
	// Label is the human-readable description of this inbox.
	Label string `json:"label,omitempty"`
}

// AccountRegistry stores per-user Orkesio accounts in memory so each
// authenticated user sees and accesses only their own WhatsApp inboxes.
type AccountRegistry struct {
	// mu guards bySubject.
	mu sync.RWMutex
	// bySubject maps Identity.Subject -> normalized alias -> Account.
	bySubject map[string]map[string]Account
}

// NewAccountRegistry creates an empty per-user AccountRegistry.
func NewAccountRegistry() *AccountRegistry {
	return &AccountRegistry{
		bySubject: make(map[string]map[string]Account),
	}
}

// Register adds or replaces an Orkesio account owned by subject (use "local"
// for STDIO mode). Alias and Client must be non-empty.
func (r *AccountRegistry) Register(subject string, acc Account) error {
	sub := strings.TrimSpace(subject)
	alias := strings.ToLower(strings.TrimSpace(acc.Alias))
	if sub == "" {
		return errors.New("orkesiomcp: account subject must not be empty")
	}
	if alias == "" {
		return errors.New("orkesiomcp: account alias must not be empty")
	}
	if acc.Client == nil {
		return errors.New("orkesiomcp: account client must not be nil")
	}
	acc.Alias = alias

	r.mu.Lock()
	defer r.mu.Unlock()
	if r.bySubject[sub] == nil {
		r.bySubject[sub] = make(map[string]Account)
	}
	r.bySubject[sub][alias] = acc
	return nil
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
			Alias: acc.Alias,
			Label: acc.Label,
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
			"No Orkesio WhatsApp account is configured for this user.",
			"Register at least one inbox account for this user before calling Orkesio tools.",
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
			"Pass one of your configured account aliases in the \"account\" field, or call orkesio_list_accounts first.",
		)
	}

	acc, ok := owned[clean]
	if !ok {
		return Account{}, sdkmcp.NewToolError(
			"account_not_found",
			fmt.Sprintf("Account %q is not configured for this user (available: %s).", clean, strings.Join(sortedAliases(owned), ", ")),
			"Choose one of your available account aliases returned by orkesio_list_accounts.",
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
