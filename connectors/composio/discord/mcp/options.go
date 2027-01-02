package discordmcp

import (
	"errors"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// Version is the semantic version of the discord-composio-sdk-go/mcp module.
const Version = "0.1.0"

// moduleConfig holds options for the Discord Bot MCP module and registry.
type moduleConfig struct {
	// allowCustomHosts permits non-official HTTPS hosts (and loopback HTTP for tests).
	allowCustomHosts bool
	// allowMessagesWrite enables registering the isolated "messages_write" tool group.
	allowMessagesWrite bool
	// allowPermanentDelete enables registering the isolated "permanent_delete" tool group.
	allowPermanentDelete bool
	// allowMassMentions permits @everyone, @here, and role mentions (<@&id>) in send_message and edit_message.
	allowMassMentions bool
}

// Option customizes the Discord Bot MCP module, server, or AccountRegistry.
type Option func(*moduleConfig)

// WithCustomHosts explicitly allows non-official HTTPS BaseURL hosts (and plain
// HTTP only for loopback test hosts) in AccountRegistry.
func WithCustomHosts() Option {
	return func(c *moduleConfig) {
		c.allowCustomHosts = true
	}
}

// WithMessagesWrite enables registering the isolated "messages_write" group
// (send_message, edit_message, create_thread, add_reaction). The group remains
// off by default and still requires server-side AllowWrite and WithGroups.
func WithMessagesWrite() Option {
	return func(c *moduleConfig) {
		c.allowMessagesWrite = true
	}
}

// WithPermanentDelete enables registering the isolated "permanent_delete"
// group (delete_message). The group remains off by default and still requires
// server-side AllowDelete and WithGroups.
func WithPermanentDelete() Option {
	return func(c *moduleConfig) {
		c.allowPermanentDelete = true
	}
}

// WithMassMentions explicitly allows @everyone, @here, and role mentions
// (<@&id>) in send_message and edit_message. Disabled by default so assistants
// cannot accidentally ping entire servers or roles.
func WithMassMentions() Option {
	return func(c *moduleConfig) {
		c.allowMassMentions = true
	}
}

// Module builds the go-sdk-mcp Module exposing the Discord Bot read-only
// default tools.
func Module(reg *AccountRegistry, opts ...Option) sdkmcp.Module {
	var cfg moduleConfig
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	tools := []sdkmcp.Tool{
		listAccountsTool(reg),
		getConnectedGuildTool(reg),
		getGuildTool(reg),
		listChannelsTool(reg),
		getChannelTool(reg),
		listMessagesTool(reg),
		getMessageTool(reg),
		listActiveThreadsTool(reg),
		listMembersTool(reg),
		listRolesTool(reg),
	}

	var isolated []string
	if cfg.allowMessagesWrite {
		tools = append(tools, messagesWriteTools(reg, cfg.allowMassMentions)...)
		isolated = append(isolated, "messages_write")
	}
	if cfg.allowPermanentDelete {
		tools = append(tools, permanentDeleteTools(reg)...)
		isolated = append(isolated, "permanent_delete")
	}

	return sdkmcp.Module{
		Name:           "discord",
		Description:    "Discord Bot MCP module via Composio with read-only default profile and isolated confirmed write/delete groups.",
		Tools:          tools,
		IsolatedGroups: isolated,
		Accounts:       reg,
	}
}

// NewServer constructs a ready-to-run *sdkmcp.Server for Discord Bot MCP using
// reg for per-subject account isolation.
func NewServer(reg *AccountRegistry, serverOpts []sdkmcp.Option, opts ...Option) (*sdkmcp.Server, error) {
	if reg == nil {
		return nil, errors.New("discordmcp: account registry is required")
	}
	baseOpts := make([]sdkmcp.Option, 0, len(serverOpts)+2)
	baseOpts = append(baseOpts,
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "discord-mcp",
			Version:      Version,
			Instructions: ServerInstructions(),
		}),
		sdkmcp.WithModule(Module(reg, opts...)),
	)
	baseOpts = append(baseOpts, serverOpts...)
	return sdkmcp.New(baseOpts...)
}
