package orkesiomcp

import (
	"errors"
	"strings"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

const (
	// defaultCheckNumbersHourlyLimit caps how many check_numbers calls one
	// (subject, account) pair may perform per hour to prevent phone harvesting.
	defaultCheckNumbersHourlyLimit = 60
	// maxCheckNumbersBatch caps how many phone numbers may be checked per call.
	maxCheckNumbersBatch = 25
)

// moduleConfig holds options for the Orkesio MCP module.
type moduleConfig struct {
	// now supplies the current UTC time; overridable in tests.
	now func() time.Time
	// checkNumbersHourlyLimit caps check_numbers calls per (subject, account) per hour.
	checkNumbersHourlyLimit int
	// skipConfirmForExistingChatReplies enables the optional unconfirmed reply_chat
	// tool restricted strictly to existing chat_ids (never new phone numbers).
	skipConfirmForExistingChatReplies bool
	// webhookHosts is the exact allowlist of HTTPS hostnames permitted for
	// webhook and Chatwoot destination URLs. Empty refuses destination URL writes.
	webhookHosts []string
}

// Option customizes the Orkesio MCP module built by Module or NewServer.
type Option func(*moduleConfig)

// WithClock overrides the UTC clock used for waiting-time calculations and rate limiting.
func WithClock(now func() time.Time) Option {
	return func(c *moduleConfig) {
		if now != nil {
			c.now = now
		}
	}
}

// WithCheckNumbersHourlyLimit overrides the per-(user, account) hourly rate limit
// on orkesio_check_numbers (default 60/hour).
func WithCheckNumbersHourlyLimit(limit int) Option {
	return func(c *moduleConfig) {
		if limit > 0 {
			c.checkNumbersHourlyLimit = limit
		}
	}
}

// WithSkipConfirmForExistingChatReplies allows unconfirmed replies ONLY to
// existing conversations via orkesio_reply_chat (requiring an explicit chat_id).
// Sending to new phone numbers via orkesio_send_message ALWAYS requires confirmation.
func WithSkipConfirmForExistingChatReplies() Option {
	return func(c *moduleConfig) {
		c.skipConfirmForExistingChatReplies = true
	}
}

// WithWebhookHosts configures the exact allowlist of public HTTPS hostnames
// accepted by destination-URL tools (create_webhook, update_webhook, and
// update_chatwoot). Without this option, setting a webhook or integration
// destination URL is refused.
func WithWebhookHosts(hosts ...string) Option {
	return func(c *moduleConfig) {
		for _, h := range hosts {
			clean := strings.ToLower(strings.TrimSuffix(strings.TrimSpace(h), "."))
			if clean != "" {
				c.webhookHosts = append(c.webhookHosts, clean)
			}
		}
	}
}

// Module builds the sdkmcp.Module containing the default attendance tools and
// all optional Orkesio tool groups.
func Module(accounts *AccountRegistry, opts ...Option) sdkmcp.Module {
	cfg := moduleConfig{
		now:                     func() time.Time { return time.Now().UTC() },
		checkNumbersHourlyLimit: defaultCheckNumbersHourlyLimit,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	tools := defaultTools(accounts, &cfg)
	tools = append(tools, optionalTools(accounts, &cfg)...)

	return sdkmcp.Module{
		Name:  "orkesio",
		Tools: tools,
	}
}

// NewServer creates a ready-to-run *sdkmcp.Server exposing the Orkesio MCP module.
func NewServer(accounts *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error) {
	if accounts == nil {
		return nil, errors.New("orkesiomcp: accounts registry must not be nil")
	}
	allOpts := make([]sdkmcp.Option, 0, len(mcpOpts)+2)
	allOpts = append(allOpts,
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "orkesio-mcp",
			Version:      "0.1.2",
			Instructions: ServerInstructions(),
		}),
		sdkmcp.WithModule(Module(accounts, opts...)),
	)
	allOpts = append(allOpts, mcpOpts...)
	return sdkmcp.New(allOpts...)
}
