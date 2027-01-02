package herdrmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	herdr "github.com/promovaweb/go-sdk/connectors/herdr"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the herdr MCP module and server.
type config struct {
	// enableWriteTools controls whether write/execution tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the herdr MCP server and tool registration.
type Option func(*config)

// WithEnableWriteTools enables or disables write/execution MCP tools.
// By default write tools are disabled (fail-closed).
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

// Module builds an sdkmcp.Module exposing the herdr-core MCP tools backed by
// client. When WithEnableWriteTools(true) is not passed, only read-only tools
// are included in the module.
func Module(client *herdr.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "herdr",
		Description: "herdr-core server status, terminals, screen snapshots, templates, machines, and versioned documents.",
		Tools:       tools,
	}
}

// RegisterTools registers the herdr MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *herdr.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("herdrmcp: server must not be nil")
	}
	if client == nil {
		return errors.New("herdrmcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("herdrmcp: underlying MCP server must not be nil")
	}

	mod := Module(client, opts...)
	for _, tool := range mod.Tools {
		t := tool
		fullName := mod.Name + "_" + t.Name
		var inputSchema any
		if len(t.InputSchema) > 0 {
			_ = json.Unmarshal(t.InputSchema, &inputSchema)
		} else {
			inputSchema = map[string]any{"type": "object", "properties": map[string]any{}}
		}
		rawSrv.AddTool(&mcp.Tool{
			Name:        fullName,
			Description: t.Description,
			InputSchema: inputSchema,
			Annotations: t.Annotations,
		}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var args map[string]any
			rawArgs := json.RawMessage("{}")
			if req != nil && req.Params != nil && len(req.Params.Arguments) > 0 {
				rawArgs = req.Params.Arguments
				_ = json.Unmarshal(rawArgs, &args)
			}
			res, err := t.Handler(ctx, sdkmcp.ToolCall{
				Tool:         fullName,
				Module:       mod.Name,
				RawArguments: rawArgs,
				Arguments:    args,
			})
			if err != nil {
				toolErr := translateHerdrError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "herdr-core request failed.", "Check arguments and herdr-core availability.")
				}
				payload, _ := json.Marshal(toolErr)
				return &mcp.CallToolResult{
					IsError: true,
					Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
				}, nil
			}
			payload, err := json.Marshal(res)
			if err != nil {
				return nil, err
			}
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
			}, nil
		})
	}
	return nil
}

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the herdr MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *herdr.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("herdrmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "herdr-mcp",
			Version: herdr.Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateHerdrError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateHerdrError maps herdr-core SDK errors into safe, actionable
// *sdkmcp.ToolError values without leaking tokens, environment variables,
// or raw upstream error messages.
func translateHerdrError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	switch {
	case errors.Is(err, herdr.ErrNotFound):
		return sdkmcp.NewToolError(
			sdkmcp.CodeNotFound,
			"The requested herdr-core resource was not found.",
			"Verify the terminal address, document name, or template and try again.",
		)
	case errors.Is(err, herdr.ErrSocketPermission):
		return sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamForbidden,
			"Permission denied accessing the herdr-core socket.",
			"Verify socket ownership and permissions for the current user.",
		)
	case errors.Is(err, herdr.ErrInvalidParams),
		errors.Is(err, herdr.ErrNeedsTarget),
		errors.Is(err, herdr.ErrInvalidTemplate),
		errors.Is(err, herdr.ErrNotText):
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"herdr-core rejected the request parameters.",
			"Verify the tool arguments and try again.",
		)
	case errors.Is(err, herdr.ErrBlocked),
		errors.Is(err, herdr.ErrStatusMismatch),
		errors.Is(err, herdr.ErrFinished),
		errors.Is(err, herdr.ErrLive),
		errors.Is(err, herdr.ErrNameTaken),
		errors.Is(err, herdr.ErrAlreadyAdded),
		errors.Is(err, herdr.ErrConflict),
		errors.Is(err, herdr.ErrEditFailed):
		return sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamRejected,
			"herdr-core rejected the operation due to the current resource state.",
			"Inspect the terminal or document state before retrying.",
		)
	case errors.Is(err, herdr.ErrUnknownOutcome):
		return sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamError,
			"The write outcome on herdr-core is unknown because the connection dropped or timed out.",
			"Inspect the terminal or document state before retrying.",
		)
	case errors.Is(err, herdr.ErrCoreNotRunning),
		errors.Is(err, herdr.ErrUnavailable),
		errors.Is(err, herdr.ErrUnreachable),
		errors.Is(err, herdr.ErrConnectionLost),
		errors.Is(err, herdr.ErrClosed):
		te := sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamError,
			"herdr-core is currently unavailable or disconnected.",
			"Verify that herdr-core is running and reachable, then retry.",
		)
		te.Retryable = true
		return te
	}
	var coreErr *herdr.CoreError
	if errors.As(err, &coreErr) {
		msg := "herdr-core returned an upstream error."
		if coreErr.Kind != "" {
			msg = fmt.Sprintf("herdr-core returned an upstream error (%s).", coreErr.Kind)
		}
		te := sdkmcp.NewToolError(
			sdkmcp.CodeUpstreamError,
			msg,
			"Verify the arguments and herdr-core status before retrying.",
		)
		te.Retryable = coreErr.Kind == herdr.KindInternal || coreErr.Kind == herdr.KindUnavailable
		return te
	}
	return nil
}

func readTools(client *herdr.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "server_status",
			Description: "Get herdr-core status including core identity, version, PID, uptime, holders, and terminal counts.",
			Group:       "server",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get herdr-core server status"),
			InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				return client.Server.Status(ctx)
			},
		},
		{
			Name:        "hello",
			Description: "Run the herdr-core hello handshake to inspect protocol generation, version, supported methods, and features.",
			Group:       "server",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Inspect herdr-core handshake"),
			InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				return client.Hello(ctx, nil)
			},
		},
		{
			Name:        "list_terminals",
			Description: "List terminals managed by herdr-core with optional filters for finished terminals and labels.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List herdr-core terminals"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"all": {"type": "boolean", "description": "Include finished terminals when true."},
					"labels": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Filter by key/value labels."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					All    *bool             `json:"all"`
					Labels map[string]string `json:"labels"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_terminals.", "Provide valid JSON fields.")
				}
				return client.Terminals.List(ctx, &herdr.ListOptions{
					All:    in.All,
					Labels: in.Labels,
				})
			},
		},
		{
			Name:        "get_terminal",
			Description: "Get metadata and current state for a single herdr-core terminal by address or name.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get herdr-core terminal"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal"],
				"properties": {
					"terminal": {"type": "string", "description": "Terminal address or name (e.g. t1)."},
					"caller": {"type": "string", "description": "Optional calling terminal address."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal string  `json:"terminal"`
					Caller   *string `json:"caller"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal is required.", "Pass a non-empty terminal address or name.")
				}
				var opts *herdr.GetOptions
				if in.Caller != nil {
					opts = &herdr.GetOptions{Caller: in.Caller}
				}
				return client.Terminals.Get(ctx, strings.TrimSpace(in.Terminal), opts)
			},
		},
		{
			Name:        "read_terminal",
			Description: "Read the visible screen and optional scrollback history snapshot of a herdr-core terminal.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Read herdr-core terminal screen"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal"],
				"properties": {
					"terminal": {"type": "string", "description": "Terminal address or name."},
					"lines": {"type": "integer", "minimum": 0, "description": "Scrollback history lines above the screen (0 for screen only)."},
					"caller": {"type": "string", "description": "Optional calling terminal address."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal string  `json:"terminal"`
					Lines    *uint64 `json:"lines"`
					Caller   *string `json:"caller"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal is required.", "Pass a non-empty terminal address or name.")
				}
				return client.Terminals.Read(ctx, strings.TrimSpace(in.Terminal), &herdr.ReadOptions{
					Lines:  in.Lines,
					Caller: in.Caller,
				})
			},
		},
		{
			Name:        "list_templates",
			Description: "List launch templates configured in herdr-core.",
			Group:       "templates",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List herdr-core templates"),
			InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				return client.Templates.List(ctx)
			},
		},
		{
			Name:        "list_machines",
			Description: "List peer machines registered with herdr-core and their connection status.",
			Group:       "machines",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List herdr-core peer machines"),
			InputSchema: json.RawMessage(`{"type": "object", "properties": {}}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				return client.Machines.List(ctx)
			},
		},
		{
			Name:        "get_document",
			Description: "Read a versioned opaque JSON document stored in herdr-core by name.",
			Group:       "documents",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get herdr-core document"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["name"],
				"properties": {
					"name": {"type": "string", "description": "Document name."},
					"on": {"type": "string", "description": "Optional peer machine name."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Name string  `json:"name"`
					On   *string `json:"on"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "name is required.", "Pass a non-empty document name.")
				}
				var opts *herdr.DocGetOptions
				if in.On != nil {
					opts = &herdr.DocGetOptions{On: in.On}
				}
				return client.Documents.Get(ctx, strings.TrimSpace(in.Name), opts)
			},
		},
	}
}

func writeTools(client *herdr.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "run_terminal",
			Description: "Start a program, shell command line, or template in a new herdr-core terminal.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Run herdr-core terminal", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"argv": {"type": "array", "items": {"type": "string"}, "description": "Program and arguments, or template name and task."},
					"line": {"type": "string", "description": "Shell command line executed via the machine's shell."},
					"cwd": {"type": "string", "description": "Initial working directory."},
					"name": {"type": "string", "description": "Unique terminal name."},
					"labels": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Free-form key/value labels."},
					"on": {"type": "string", "description": "Optional peer machine name."},
					"keep": {"type": "boolean", "description": "Enable in-place recovery if lost."},
					"wait": {"type": "boolean", "description": "Wait until the program stops working."},
					"timeout_seconds": {"type": "number", "minimum": 0, "description": "Optional wait timeout in seconds."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Argv           []string          `json:"argv"`
					Line           *string           `json:"line"`
					Cwd            *string           `json:"cwd"`
					Name           *string           `json:"name"`
					Labels         map[string]string `json:"labels"`
					On             *string           `json:"on"`
					Keep           *bool             `json:"keep"`
					Wait           *bool             `json:"wait"`
					TimeoutSeconds *float64          `json:"timeout_seconds"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for run_terminal.", "Provide valid JSON fields.")
				}
				opts := &herdr.RunOptions{
					Argv:   in.Argv,
					Line:   in.Line,
					Cwd:    in.Cwd,
					Name:   in.Name,
					Labels: in.Labels,
					On:     in.On,
					Keep:   in.Keep,
					Wait:   in.Wait,
				}
				if in.TimeoutSeconds != nil {
					d := time.Duration(*in.TimeoutSeconds * float64(time.Second))
					opts.Timeout = &d
				}
				return client.Terminals.Run(ctx, opts)
			},
		},
		{
			Name:        "send_terminal",
			Description: "Send text input followed by Enter to a live herdr-core terminal.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Send text to herdr-core terminal", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal", "text"],
				"properties": {
					"terminal": {"type": "string", "description": "Target terminal address or name."},
					"text": {"type": "string", "description": "Text to paste and submit."},
					"force": {"type": "boolean", "description": "Deliver even if the terminal status is blocked."},
					"if": {"type": "string", "enum": ["idle", "working"], "description": "Require terminal status to match before sending."},
					"wait": {"type": "boolean", "description": "Wait for the turn started by this send."},
					"timeout_seconds": {"type": "number", "minimum": 0, "description": "Optional wait timeout in seconds."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal       string   `json:"terminal"`
					Text           string   `json:"text"`
					Force          *bool    `json:"force"`
					If             *string  `json:"if"`
					Wait           *bool    `json:"wait"`
					TimeoutSeconds *float64 `json:"timeout_seconds"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal and text are required.", "Pass a non-empty terminal address and text.")
				}
				opts := &herdr.SendOptions{
					Force: in.Force,
					Wait:  in.Wait,
				}
				if in.If != nil {
					cond := herdr.IdleOrWorking(*in.If)
					opts.If = &cond
				}
				if in.TimeoutSeconds != nil {
					d := time.Duration(*in.TimeoutSeconds * float64(time.Second))
					opts.Timeout = &d
				}
				return client.Terminals.Send(ctx, strings.TrimSpace(in.Terminal), in.Text, opts)
			},
		},
		{
			Name:        "send_keys",
			Description: "Press one or more named keys (such as enter, esc, ctrl+c) in a herdr-core terminal.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Send keys to herdr-core terminal", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal", "keys"],
				"properties": {
					"terminal": {"type": "string", "description": "Target terminal address or name."},
					"keys": {"type": "array", "items": {"type": "string"}, "minItems": 1, "description": "Named keys to press (e.g. enter, esc, ctrl+c)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal string   `json:"terminal"`
					Keys     []string `json:"keys"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" || len(in.Keys) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal and non-empty keys are required.", "Pass a terminal address and at least one key name.")
				}
				return client.Terminals.Keys(ctx, strings.TrimSpace(in.Terminal), in.Keys, nil)
			},
		},
		{
			Name:        "interrupt_terminal",
			Description: "Interrupt the program running in a herdr-core terminal (sends esc or ctrl+c).",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Interrupt herdr-core terminal", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal"],
				"properties": {
					"terminal": {"type": "string", "description": "Target terminal address or name."},
					"timeout_seconds": {"type": "number", "minimum": 0, "description": "Optional observation timeout in seconds."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal       string   `json:"terminal"`
					TimeoutSeconds *float64 `json:"timeout_seconds"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal is required.", "Pass a non-empty terminal address or name.")
				}
				var opts *herdr.InterruptOptions
				if in.TimeoutSeconds != nil {
					d := time.Duration(*in.TimeoutSeconds * float64(time.Second))
					opts = &herdr.InterruptOptions{Timeout: &d}
				}
				return client.Terminals.Interrupt(ctx, strings.TrimSpace(in.Terminal), opts)
			},
		},
		{
			Name:        "kill_terminal",
			Description: "Terminate a live herdr-core terminal.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Kill herdr-core terminal", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal"],
				"properties": {
					"terminal": {"type": "string", "description": "Target terminal address or name."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal string `json:"terminal"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal is required.", "Pass a non-empty terminal address or name.")
				}
				return client.Terminals.Kill(ctx, strings.TrimSpace(in.Terminal), nil)
			},
		},
		{
			Name:        "remove_terminal",
			Description: "Remove a finished herdr-core terminal record.",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Remove finished herdr-core terminal", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal"],
				"properties": {
					"terminal": {"type": "string", "description": "Finished terminal address or name."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal string `json:"terminal"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal is required.", "Pass a non-empty terminal address or name.")
				}
				return client.Terminals.Remove(ctx, strings.TrimSpace(in.Terminal), nil)
			},
		},
		{
			Name:        "label_terminal",
			Description: "Set or remove key/value labels on a herdr-core terminal (empty value removes a label).",
			Group:       "terminals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Label herdr-core terminal", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["terminal", "labels"],
				"properties": {
					"terminal": {"type": "string", "description": "Target terminal address or name."},
					"labels": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Key/value labels to set or remove."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Terminal string            `json:"terminal"`
					Labels   map[string]string `json:"labels"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Terminal) == "" || len(in.Labels) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "terminal and labels are required.", "Pass a terminal address and at least one label entry.")
				}
				return client.Terminals.Label(ctx, strings.TrimSpace(in.Terminal), in.Labels)
			},
		},
		{
			Name:        "set_document",
			Description: "Write a versioned opaque JSON document in herdr-core using optimistic concurrency.",
			Group:       "documents",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Set herdr-core document", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["name", "version"],
				"properties": {
					"name": {"type": "string", "description": "Document name."},
					"value": {"description": "JSON value to store (null deletes the value)."},
					"version": {"type": "integer", "minimum": 0, "description": "Expected current document version (0 for a new document)."},
					"on": {"type": "string", "description": "Optional peer machine name."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Name    string  `json:"name"`
					Value   any     `json:"value"`
					Version uint64  `json:"version"`
					On      *string `json:"on"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "name is required.", "Pass a non-empty document name and expected version.")
				}
				var opts *herdr.DocSetOptions
				if in.On != nil {
					opts = &herdr.DocSetOptions{On: in.On}
				}
				return client.Documents.Set(ctx, strings.TrimSpace(in.Name), in.Value, in.Version, opts)
			},
		},
	}
}
