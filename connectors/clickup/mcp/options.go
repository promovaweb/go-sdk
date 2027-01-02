package clickupmcp

import (
	"errors"

	"github.com/promovaweb/go-sdk/connectors/clickup"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the ClickUp MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only profile).
	enableWriteTools bool
}

// Option customizes the ClickUp MCP server and tool registration.
type Option func(*config)

// WithEnableWriteTools enables or disables ClickUp write/mutation tools.
// By default, write tools are disabled (fail-closed read-only mode).
func WithEnableWriteTools(enabled bool) Option {
	return func(c *config) {
		c.enableWriteTools = enabled
	}
}

func resolveConfig(opts []Option) config {
	var cfg config
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return cfg
}

// Module builds an [sdkmcp.Module] containing the ClickUp MCP tools.
// Read-only tools are always included; write tools are included only when
// [WithEnableWriteTools](true) is provided.
func Module(client *clickup.Client, opts ...Option) (sdkmcp.Module, error) {
	if client == nil {
		return sdkmcp.Module{}, errors.New("clickupmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)

	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}

	perms := sdkmcp.DefaultPermissions()
	if cfg.enableWriteTools {
		perms.Write = true
	}

	return sdkmcp.Module{
		Name:        "clickup",
		Description: "ClickUp workspaces, spaces, folders, lists, tasks, comments, and tags.",
		Permissions: &perms,
		Tools:       tools,
	}, nil
}

// RegisterTools validates srv and client and prepares the ClickUp toolset
// according to opts. Because [sdkmcp.Server] registers tools declaratively
// through [sdkmcp.WithModule] during [sdkmcp.New], callers composing a
// multi-module server should pass [Module] to [sdkmcp.WithModule], or use
// [NewServer] for a standalone ClickUp MCP server.
func RegisterTools(srv *sdkmcp.Server, client *clickup.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("clickupmcp: server must not be nil")
	}
	if client == nil {
		return errors.New("clickupmcp: client must not be nil")
	}
	_, err := Module(client, opts...)
	return err
}

// NewServer constructs a ready-to-run [*sdkmcp.Server] exposing the ClickUp
// MCP tools with the "clickup_" prefix. Write tools are disabled by default
// and are only registered and allowed when [WithEnableWriteTools](true) is
// passed.
func NewServer(client *clickup.Client, opts ...Option) (*sdkmcp.Server, error) {
	mod, err := Module(client, opts...)
	if err != nil {
		return nil, err
	}
	cfg := resolveConfig(opts)

	serverOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "clickup-mcp",
			Version: clickup.Version,
		}),
		sdkmcp.WithModule(mod),
	}
	if cfg.enableWriteTools {
		serverOpts = append(serverOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(serverOpts...)
}
