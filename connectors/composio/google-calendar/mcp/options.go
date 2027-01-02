package calendarmcp

import (
	"errors"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// Version is the semantic version of the google-calendar-composio-sdk-go/mcp module.
const Version = "0.1.1"

// moduleConfig holds options for the Google Calendar MCP module and registry.
type moduleConfig struct {
	// now supplies the current time; overridable in tests.
	now func() time.Time
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	allowCustomHosts bool
	// allowEventWrite enables registering the isolated "events_write" tool group.
	allowEventWrite bool
}

// Option customizes the Google Calendar MCP module, server, or AccountRegistry.
type Option func(*moduleConfig)

// WithClock overrides the clock used for today/week ranges in America/Sao_Paulo.
func WithClock(now func() time.Time) Option {
	return func(c *moduleConfig) {
		if now != nil {
			c.now = now
		}
	}
}

// WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts (and plain
// HTTP only on loopback addresses) on registered accounts.
func WithCustomHosts() Option {
	return func(c *moduleConfig) {
		c.allowCustomHosts = true
	}
}

// WithEventWrite explicitly enables the isolated "events_write" tool group
// (create_event, update_event, cancel_event, rsvp_event). Deleting or clearing
// calendars remains permanently excluded from the MCP server.
func WithEventWrite() Option {
	return func(c *moduleConfig) {
		c.allowEventWrite = true
	}
}

// Module builds the sdkmcp.Module containing the default read-only Google
// Calendar profile and any explicitly enabled isolated groups.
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
	var isolated []string
	if cfg.allowEventWrite {
		tools = append(tools, eventWriteTools(reg)...)
		isolated = append(isolated, "events_write")
	}

	return sdkmcp.Module{
		Name:           "gcal",
		Description:    "Google Calendar via Composio: read-only schedule, conflicts, free slots, and pending invites by default; isolated event mutations with attendee confirmation.",
		Tools:          tools,
		IsolatedGroups: isolated,
		Accounts:       reg,
	}
}

// NewServer creates a ready-to-run *sdkmcp.Server exposing the Google Calendar MCP module.
func NewServer(reg *AccountRegistry, mcpOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error) {
	if reg == nil {
		return nil, errors.New("calendarmcp: accounts registry must not be nil")
	}

	allOpts := make([]sdkmcp.Option, 0, len(mcpOpts)+2)
	allOpts = append(allOpts,
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "google-calendar-mcp",
			Version:      Version,
			Instructions: ServerInstructions(),
		}),
		sdkmcp.WithModule(Module(reg, opts...)),
	)
	allOpts = append(allOpts, mcpOpts...)
	return sdkmcp.New(allOpts...)
}
