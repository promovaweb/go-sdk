package hotmartmcp

import (
	"errors"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
)

// moduleConfig holds options for the Hotmart MCP module and account registry.
type moduleConfig struct {
	// now supplies the current time; overridable in tests.
	now func() time.Time
	// allowProduction permits registering and calling production Hotmart accounts.
	allowProduction bool
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	allowCustomHosts bool
	// allowMoney enables registering the isolated "money" tool group.
	allowMoney bool
	// allowSubscriptionCancel enables registering the isolated "subscription_cancel" tool group.
	allowSubscriptionCancel bool
}

// Option customizes the Hotmart MCP module, server, or AccountRegistry.
type Option func(*moduleConfig)

// WithClock overrides the clock used for São Paulo date range defaults.
func WithClock(now func() time.Time) Option {
	return func(c *moduleConfig) {
		if now != nil {
			c.now = now
		}
	}
}

// WithProduction explicitly allows registering and calling Hotmart production
// accounts. Without WithProduction, production accounts are rejected at
// registration and server startup so assistants operate against sandbox only.
func WithProduction() Option {
	return func(c *moduleConfig) {
		c.allowProduction = true
	}
}

// WithCustomHosts explicitly allows non-official HTTPS BaseURL and TokenURL
// hosts on registered accounts, with plain HTTP permitted only for loopback
// addresses (127.0.0.1, ::1, localhost) in automated tests. Cross-environment
// hotmart.com hosts remain rejected even when enabled.
func WithCustomHosts() Option {
	return func(c *moduleConfig) {
		c.allowCustomHosts = true
	}
}

// WithMoney explicitly enables the isolated "money" tool group (refunds,
// billet generation, installment negotiation, and subscription reactivations
// with explicit Charge). Enabling this group still requires write permission on
// the server, explicit group selection, and human confirmation on every call.
func WithMoney() Option {
	return func(c *moduleConfig) {
		c.allowMoney = true
	}
}

// WithSubscriptionCancel explicitly enables the isolated "subscription_cancel"
// tool group (single and batch subscription cancellation). Enabling this group
// still requires write/bulk_write permission, explicit group selection, and
// human confirmation stating whether the subscriber will receive email.
func WithSubscriptionCancel() Option {
	return func(c *moduleConfig) {
		c.allowSubscriptionCancel = true
	}
}

// Module builds the sdkmcp.Module containing the default read-only Hotmart
// profile and all optional tool groups.
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module {
	cfg := moduleConfig{
		now: func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	tools := defaultTools(reg, &cfg)
	tools = append(tools, optionalTools(reg, &cfg)...)
	var isolated []string
	if cfg.allowMoney {
		tools = append(tools, moneyTools(reg, &cfg)...)
		isolated = append(isolated, "money")
	}
	if cfg.allowSubscriptionCancel {
		tools = append(tools, subscriptionCancelTools(reg, &cfg)...)
		isolated = append(isolated, "subscription_cancel")
	}

	return sdkmcp.Module{
		Name:           "hotmart",
		Description:    "Hotmart sales, commissions, subscriptions, products, coupons, payment links, Club, and events.",
		Tools:          tools,
		IsolatedGroups: isolated,
		Accounts:       reg,
	}
}

// NewServer creates a ready-to-run *sdkmcp.Server exposing the Hotmart MCP
// module. If reg contains any production account, WithProduction() must also
// be passed to NewServer.
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error) {
	if reg == nil {
		return nil, errors.New("hotmartmcp: accounts registry must not be nil")
	}
	cfg := moduleConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if reg.HasProduction() && !cfg.allowProduction {
		return nil, errors.New("hotmartmcp: production account registered; pass WithProduction() to enable production")
	}

	allOpts := make([]sdkmcp.Option, 0, len(mcpOpts)+2)
	allOpts = append(allOpts,
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "hotmart-mcp",
			Version:      hotmart.Version,
			Instructions: ServerInstructions(),
		}),
		sdkmcp.WithModule(Module(reg, opts...)),
	)
	allOpts = append(allOpts, mcpOpts...)
	return sdkmcp.New(allOpts...)
}
