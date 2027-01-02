package asaasmcp

import (
	"errors"
	"strings"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// moduleConfig holds options for the Asaas MCP module and account registry.
type moduleConfig struct {
	// now supplies the current time; overridable in tests.
	now func() time.Time
	// allowProduction enables registering and using Asaas production accounts.
	allowProduction bool
	// allowMoneyOut enables the isolated "money_out" tool group for transfers,
	// outbound Pix payments, bill payments, mobile recharges, anticipations,
	// and refunds.
	allowMoneyOut bool
	// webhookHosts holds exact lowercased HTTPS hostnames allowed as webhook
	// destinations in create_webhook and update_webhook.
	webhookHosts map[string]struct{}
}

// Option customizes the Asaas MCP module, server, or AccountRegistry.
type Option func(*moduleConfig)

// WithClock overrides the clock used for São Paulo date presets and period summaries.
func WithClock(now func() time.Time) Option {
	return func(c *moduleConfig) {
		if now != nil {
			c.now = now
		}
	}
}

// WithProduction explicitly allows registering and calling Asaas production
// accounts. Without WithProduction, production accounts are rejected at
// registration and server startup so assistants operate against sandbox only.
func WithProduction() Option {
	return func(c *moduleConfig) {
		c.allowProduction = true
	}
}

// WithMoneyOut explicitly enables the isolated "money_out" tool group
// (transfers, outbound Pix payments, bill payments, mobile recharges,
// anticipations, and refunds). Enabling money_out still requires write
// permission on the server and explicit human confirmation for every call.
func WithMoneyOut() Option {
	return func(c *moduleConfig) {
		c.allowMoneyOut = true
	}
}

// WithWebhookHosts restricts webhook creation and URL updates to exact HTTPS
// hostnames listed here (case-insensitive, no wildcards, no userinfo). Without
// WithWebhookHosts, asaas_create_webhook and URL changes in asaas_update_webhook
// are refused with a configuration hint.
func WithWebhookHosts(hosts ...string) Option {
	return func(c *moduleConfig) {
		if c.webhookHosts == nil {
			c.webhookHosts = make(map[string]struct{}, len(hosts))
		}
		for _, h := range hosts {
			norm := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(h), "."))
			if norm != "" {
				c.webhookHosts[norm] = struct{}{}
			}
		}
	}
}

// Module builds the sdkmcp.Module containing the default read-only financial
// profile and all optional Asaas tool groups.
func Module(accounts *AccountRegistry, opts ...Option) sdkmcp.Module {
	cfg := moduleConfig{
		now: func() time.Time { return time.Now().UTC() },
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	tools := defaultTools(accounts, &cfg)
	tools = append(tools, optionalTools(accounts, &cfg)...)
	var isolated []string
	if cfg.allowMoneyOut {
		tools = append(tools, moneyOutTools(accounts, &cfg)...)
		isolated = []string{"money_out"}
	}

	return sdkmcp.Module{
		Name:           "asaas",
		IsolatedGroups: isolated,
		Tools:          tools,
	}
}

// NewServer creates a ready-to-run *sdkmcp.Server exposing the Asaas MCP module.
// If accounts contains any production account, WithProduction() must also be
// passed to NewServer.
func NewServer(accounts *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error) {
	if accounts == nil {
		return nil, errors.New("asaasmcp: accounts registry must not be nil")
	}
	cfg := moduleConfig{}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	if accounts.HasProduction() && !cfg.allowProduction {
		return nil, errors.New("asaasmcp: production account registered; pass WithProduction() to enable production")
	}

	allOpts := make([]sdkmcp.Option, 0, len(mcpOpts)+2)
	allOpts = append(allOpts,
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "asaas-mcp",
			Version:      "0.2.2",
			Instructions: ServerInstructions(),
		}),
		sdkmcp.WithModule(Module(accounts, opts...)),
	)
	allOpts = append(allOpts, mcpOpts...)
	return sdkmcp.New(allOpts...)
}
