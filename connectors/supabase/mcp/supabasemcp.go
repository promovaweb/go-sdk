package supabasemcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	supabase "github.com/promovaweb/go-sdk/connectors/supabase"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the Supabase MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the Supabase MCP server and tool registration.
type Option func(*config)

// WithEnableWriteTools enables or disables write/mutation MCP tools.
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

// Module builds an sdkmcp.Module exposing the Supabase Management API MCP tools
// backed by client. When WithEnableWriteTools(true) is not passed, only
// read-only tools are included in the module.
func Module(client *supabase.ManagementClient, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "supabase",
		Description: "Supabase Management API projects, organizations, database, branches, edge functions, storage buckets, and advisors.",
		Tools:       tools,
	}
}

// RegisterTools registers the Supabase MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *supabase.ManagementClient, opts ...Option) error {
	if srv == nil {
		return errors.New("supabasemcp: server must not be nil")
	}
	if client == nil {
		return errors.New("supabasemcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("supabasemcp: underlying MCP server must not be nil")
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
				toolErr := translateSupabaseError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Supabase request failed.", "Check arguments and try again.")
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

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the Supabase MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *supabase.ManagementClient, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("supabasemcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "supabase-mcp",
			Version: supabase.Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateSupabaseError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateSupabaseError maps Supabase SDK errors into safe, actionable
// *sdkmcp.ToolError values without leaking tokens, secrets, or SQL payloads.
func translateSupabaseError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var apiErr *supabase.APIError
	if errors.As(err, &apiErr) {
		switch {
		case errors.Is(err, supabase.ErrUnauthorized):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"Supabase rejected the credentials (HTTP 401).",
				"Verify that SUPABASE_ACCESS_TOKEN is valid and has not expired.",
			)
		case errors.Is(err, supabase.ErrForbidden):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"Supabase denied access to this resource (HTTP 403).",
				"Check token scopes and organization/project permissions.",
			)
		case errors.Is(err, supabase.ErrNotFound):
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"Requested Supabase resource was not found (HTTP 404).",
				"Verify the project ref, organization slug, or resource identifier.",
			)
		case errors.Is(err, supabase.ErrRateLimited):
			te := sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				"Supabase rate limit exceeded (HTTP 429).",
				"Wait briefly before retrying the request.",
			)
			te.Retryable = true
			return te
		case errors.Is(err, supabase.ErrBadRequest), errors.Is(err, supabase.ErrConflict):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Supabase rejected the request (HTTP %d).", apiErr.StatusCode),
				"Review the tool arguments and resource state before retrying.",
			)
		default:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("Supabase upstream service error (HTTP %d).", apiErr.StatusCode),
				"Retry the request later or check Supabase service status.",
			)
			te.Retryable = apiErr.StatusCode >= 500
			return te
		}
	}
	return nil
}

func decodeArgs[T any](call sdkmcp.ToolCall) (T, error) {
	var out T
	if err := call.Decode(&out); err != nil {
		return out, sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Invalid JSON arguments for tool call.",
			"Check the parameter types against the tool schema.",
		)
	}
	return out, nil
}

func requireNonEmpty(name, value string) (string, error) {
	v := strings.TrimSpace(value)
	if v == "" {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			fmt.Sprintf("Parameter %q is required.", name),
			fmt.Sprintf("Provide a non-empty %q value.", name),
		)
	}
	return v, nil
}

func mustSchema(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

func readTools(client *supabase.ManagementClient) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_organizations",
			Description: "List all Supabase organizations accessible by the authenticated account.",
			Group:       "organizations",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Supabase organizations"),
			InputSchema: mustSchema(map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			}),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				orgs, _, err := client.Organizations.ListOrganizations(ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"organizations": orgs, "count": len(orgs)}, nil
			},
		},
		{
			Name:        "get_organization",
			Description: "Get details for a specific Supabase organization by slug.",
			Group:       "organizations",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Supabase organization"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"slug": map[string]any{"type": "string", "description": "Organization slug."},
				},
				"required": []string{"slug"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Slug string `json:"slug"`
				}](call)
				if err != nil {
					return nil, err
				}
				slug, err := requireNonEmpty("slug", args.Slug)
				if err != nil {
					return nil, err
				}
				org, _, err := client.Organizations.GetOrganization(ctx, slug)
				if err != nil {
					return nil, err
				}
				return org, nil
			},
		},
		{
			Name:        "list_projects",
			Description: "List all Supabase projects accessible by the authenticated account.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Supabase projects"),
			InputSchema: mustSchema(map[string]any{
				"type":       "object",
				"properties": map[string]any{},
			}),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				projects, _, err := client.Projects.ListProjects(ctx)
				if err != nil {
					return nil, err
				}
				return map[string]any{"projects": projects, "count": len(projects)}, nil
			},
		},
		{
			Name:        "get_project",
			Description: "Get details for a specific Supabase project by project ref.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Supabase project"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				project, _, err := client.Projects.GetProject(ctx, ref)
				if err != nil {
					return nil, err
				}
				return project, nil
			},
		},
		{
			Name:        "get_services_health",
			Description: "Check the health status of services in a Supabase project.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get project services health"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":        map[string]any{"type": "string", "description": "Project reference ID."},
					"services":   map[string]any{"type": "string", "description": "Comma-separated list of services to check."},
					"timeout_ms": map[string]any{"type": "integer", "description": "Optional health check timeout in milliseconds."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref       string `json:"ref"`
					Services  string `json:"services"`
					TimeoutMs *int64 `json:"timeout_ms"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				var params *supabase.ProjectsGetServicesHealthParams
				if args.Services != "" || args.TimeoutMs != nil {
					params = &supabase.ProjectsGetServicesHealthParams{
						Services:  args.Services,
						TimeoutMs: args.TimeoutMs,
					}
				}
				health, _, err := client.Projects.GetServicesHealth(ctx, ref, params)
				if err != nil {
					return nil, err
				}
				return map[string]any{"services": health, "count": len(health)}, nil
			},
		},
		{
			Name:        "list_migrations",
			Description: "List applied database migrations for a Supabase project.",
			Group:       "database",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List database migrations"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				migrations, _, err := client.Database.ListMigrationHistory(ctx, ref)
				if err != nil {
					return nil, err
				}
				return map[string]any{"migrations": migrations, "count": len(migrations)}, nil
			},
		},
		{
			Name:        "list_backups",
			Description: "List database backups and PITR status for a Supabase project.",
			Group:       "database",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List database backups"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				backups, _, err := client.Database.ListBackups(ctx, ref)
				if err != nil {
					return nil, err
				}
				return backups, nil
			},
		},
		{
			Name:        "query_readonly",
			Description: "Execute a read-only SQL query against a Supabase project database.",
			Group:       "database",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Run read-only SQL query"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":   map[string]any{"type": "string", "description": "Project reference ID."},
					"query": map[string]any{"type": "string", "description": "Read-only SQL query to execute."},
				},
				"required": []string{"ref", "query"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref   string `json:"ref"`
					Query string `json:"query"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				query, err := requireNonEmpty("query", args.Query)
				if err != nil {
					return nil, err
				}
				raw, _, err := client.Database.QueryReadOnly(ctx, ref, supabase.ReadOnlyQueryBody{
					Query: query,
				})
				if err != nil {
					return nil, err
				}
				var decoded any
				if len(raw) > 0 && json.Unmarshal(raw, &decoded) == nil {
					return map[string]any{"result": decoded}, nil
				}
				return map[string]any{"result": string(raw)}, nil
			},
		},
		{
			Name:        "list_functions",
			Description: "List Edge Functions deployed in a Supabase project.",
			Group:       "functions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Edge Functions"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				fns, _, err := client.Functions.ListFunctions(ctx, ref)
				if err != nil {
					return nil, err
				}
				return map[string]any{"functions": fns, "count": len(fns)}, nil
			},
		},
		{
			Name:        "get_function",
			Description: "Get metadata for a specific Edge Function by slug.",
			Group:       "functions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Edge Function metadata"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":  map[string]any{"type": "string", "description": "Project reference ID."},
					"slug": map[string]any{"type": "string", "description": "Edge Function slug."},
				},
				"required": []string{"ref", "slug"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref  string `json:"ref"`
					Slug string `json:"slug"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				slug, err := requireNonEmpty("slug", args.Slug)
				if err != nil {
					return nil, err
				}
				fn, _, err := client.Functions.GetFunction(ctx, ref, slug)
				if err != nil {
					return nil, err
				}
				return fn, nil
			},
		},
		{
			Name:        "list_branches",
			Description: "List preview database branches for a Supabase project.",
			Group:       "branches",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List preview branches"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				branches, _, err := client.Branches.ListBranches(ctx, ref)
				if err != nil {
					return nil, err
				}
				return map[string]any{"branches": branches, "count": len(branches)}, nil
			},
		},
		{
			Name:        "list_storage_buckets",
			Description: "List Storage buckets configured in a Supabase project.",
			Group:       "storage",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Storage buckets"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				buckets, _, err := client.Storage.ListBuckets(ctx, ref)
				if err != nil {
					return nil, err
				}
				return map[string]any{"buckets": buckets, "count": len(buckets)}, nil
			},
		},
		{
			Name:        "get_security_advisors",
			Description: "Get security advisor lints for a Supabase project.",
			Group:       "advisors",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get security advisors"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":       map[string]any{"type": "string", "description": "Project reference ID."},
					"lint_type": map[string]any{"type": "string", "description": "Optional lint type filter."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref      string `json:"ref"`
					LintType string `json:"lint_type"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				var params *supabase.AdvisorsGetSecurityAdvisorsParams
				if args.LintType != "" {
					params = &supabase.AdvisorsGetSecurityAdvisorsParams{LintType: args.LintType}
				}
				advisors, _, err := client.Advisors.GetSecurityAdvisors(ctx, ref, params)
				if err != nil {
					return nil, err
				}
				return advisors, nil
			},
		},
		{
			Name:        "get_performance_advisors",
			Description: "Get performance advisor lints for a Supabase project.",
			Group:       "advisors",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get performance advisors"),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				advisors, _, err := client.Advisors.GetPerformanceAdvisors(ctx, ref)
				if err != nil {
					return nil, err
				}
				return advisors, nil
			},
		},
	}
}

func writeTools(client *supabase.ManagementClient) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "update_project",
			Description: "Rename a Supabase project.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Rename Supabase project", false),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":  map[string]any{"type": "string", "description": "Project reference ID."},
					"name": map[string]any{"type": "string", "description": "New project name."},
				},
				"required": []string{"ref", "name"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref  string `json:"ref"`
					Name string `json:"name"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				name, err := requireNonEmpty("name", args.Name)
				if err != nil {
					return nil, err
				}
				res, _, err := client.Projects.UpdateProject(ctx, ref, supabase.UpdateProjectBody{
					Name: name,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "pause_project",
			Description: "Pause a Supabase project.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Pause Supabase project", true),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				if _, err := client.Projects.PauseProject(ctx, ref); err != nil {
					return nil, err
				}
				return map[string]any{"ref": ref, "status": "paused"}, nil
			},
		},
		{
			Name:        "restore_project",
			Description: "Restore a paused Supabase project.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Restore Supabase project", false),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				if _, err := client.Projects.RestoreProject(ctx, ref); err != nil {
					return nil, err
				}
				return map[string]any{"ref": ref, "status": "restoring"}, nil
			},
		},
		{
			Name:        "restart_project",
			Description: "Restart a Supabase project.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Restart Supabase project", false),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref": map[string]any{"type": "string", "description": "Project reference ID."},
				},
				"required": []string{"ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref string `json:"ref"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				if _, err := client.Projects.RestartProject(ctx, ref); err != nil {
					return nil, err
				}
				return map[string]any{"ref": ref, "status": "restarting"}, nil
			},
		},
		{
			Name:        "apply_migration",
			Description: "Apply a SQL migration to a Supabase project database.",
			Group:       "database",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Apply SQL migration", true),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":   map[string]any{"type": "string", "description": "Project reference ID."},
					"name":  map[string]any{"type": "string", "description": "Optional migration name."},
					"query": map[string]any{"type": "string", "description": "SQL migration query to apply."},
				},
				"required": []string{"ref", "query"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref   string `json:"ref"`
					Name  string `json:"name"`
					Query string `json:"query"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				query, err := requireNonEmpty("query", args.Query)
				if err != nil {
					return nil, err
				}
				body := supabase.CreateMigrationBody{
					Query: query,
				}
				if strings.TrimSpace(args.Name) != "" {
					n := strings.TrimSpace(args.Name)
					body.Name = &n
				}
				if _, err := client.Database.ApplyMigration(ctx, ref, body); err != nil {
					return nil, err
				}
				return map[string]any{"ref": ref, "applied": true}, nil
			},
		},
		{
			Name:        "run_query",
			Description: "Execute a SQL query (including writes/DDL) against a Supabase project database.",
			Group:       "database",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Run SQL query", true),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":   map[string]any{"type": "string", "description": "Project reference ID."},
					"query": map[string]any{"type": "string", "description": "SQL query to execute."},
				},
				"required": []string{"ref", "query"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref   string `json:"ref"`
					Query string `json:"query"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				query, err := requireNonEmpty("query", args.Query)
				if err != nil {
					return nil, err
				}
				raw, _, err := client.Database.Query(ctx, ref, supabase.RunQueryBody{
					Query: query,
				})
				if err != nil {
					return nil, err
				}
				var decoded any
				if len(raw) > 0 && json.Unmarshal(raw, &decoded) == nil {
					return map[string]any{"result": decoded}, nil
				}
				return map[string]any{"result": string(raw)}, nil
			},
		},
		{
			Name:        "create_branch",
			Description: "Create a preview database branch for a Supabase project.",
			Group:       "branches",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create preview branch", false),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"ref":         map[string]any{"type": "string", "description": "Project reference ID."},
					"branch_name": map[string]any{"type": "string", "description": "Name of the preview branch to create."},
					"git_branch":  map[string]any{"type": "string", "description": "Optional linked Git branch name."},
				},
				"required": []string{"ref", "branch_name"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					Ref        string `json:"ref"`
					BranchName string `json:"branch_name"`
					GitBranch  string `json:"git_branch"`
				}](call)
				if err != nil {
					return nil, err
				}
				ref, err := requireNonEmpty("ref", args.Ref)
				if err != nil {
					return nil, err
				}
				branchName, err := requireNonEmpty("branch_name", args.BranchName)
				if err != nil {
					return nil, err
				}
				body := supabase.CreateBranchBody{
					BranchName: branchName,
				}
				if strings.TrimSpace(args.GitBranch) != "" {
					gb := strings.TrimSpace(args.GitBranch)
					body.GitBranch = &gb
				}
				branch, _, err := client.Branches.CreateBranch(ctx, ref, body)
				if err != nil {
					return nil, err
				}
				return branch, nil
			},
		},
		{
			Name:        "delete_branch",
			Description: "Delete a preview database branch by branch ID or ref.",
			Group:       "branches",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Delete preview branch", true),
			InputSchema: mustSchema(map[string]any{
				"type": "object",
				"properties": map[string]any{
					"branch_id_or_ref": map[string]any{"type": "string", "description": "Branch ID or project ref."},
					"force":            map[string]any{"type": "string", "description": "Optional force flag ('true' or 'false')."},
				},
				"required": []string{"branch_id_or_ref"},
			}),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				args, err := decodeArgs[struct {
					BranchIDOrRef string `json:"branch_id_or_ref"`
					Force         string `json:"force"`
				}](call)
				if err != nil {
					return nil, err
				}
				id, err := requireNonEmpty("branch_id_or_ref", args.BranchIDOrRef)
				if err != nil {
					return nil, err
				}
				var params *supabase.BranchesDeleteBranchParams
				if strings.TrimSpace(args.Force) != "" {
					params = &supabase.BranchesDeleteBranchParams{Force: strings.TrimSpace(args.Force)}
				}
				res, _, err := client.Branches.DeleteBranch(ctx, id, params)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
	}
}
