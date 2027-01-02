package todoistmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the Todoist MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the Todoist MCP server and tool registration.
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

// Module builds an sdkmcp.Module exposing the Todoist MCP tools backed by client.
// When WithEnableWriteTools(true) is not passed, only read-only tools are
// included in the module.
func Module(client *todoist.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "todoist",
		Description: "Todoist projects, sections, tasks, labels, and comments.",
		Tools:       tools,
	}
}

// RegisterTools registers the Todoist MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *todoist.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("todoistmcp: server must not be nil")
	}
	if client == nil {
		return errors.New("todoistmcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("todoistmcp: underlying MCP server must not be nil")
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
				toolErr := translateTodoistError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Todoist request failed.", "Check arguments and try again.")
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

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the Todoist MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *todoist.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("todoistmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "todoist-mcp",
			Version: todoist.Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateTodoistError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateTodoistError maps Todoist SDK errors into safe, actionable
// *sdkmcp.ToolError values without leaking API tokens or sensitive headers.
func translateTodoistError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var apiErr *todoist.APIError
	if errors.As(err, &apiErr) {
		switch {
		case errors.Is(err, todoist.ErrUnauthorized):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"Todoist rejected the API credentials (HTTP 401).",
				"Verify that TODOIST_API_TOKEN is valid and has not been revoked.",
			)
		case errors.Is(err, todoist.ErrForbidden):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"Todoist refused access to this resource (HTTP 403).",
				"Verify your account permissions and OAuth scopes.",
			)
		case errors.Is(err, todoist.ErrNotFound):
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested Todoist resource was not found (HTTP 404).",
				"Check the resource ID and try again.",
			)
		case errors.Is(err, todoist.ErrRateLimited):
			te := sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				"Todoist rate limit reached (HTTP 429).",
				"Wait briefly and retry the request.",
			)
			te.Retryable = true
			return te
		case errors.Is(err, todoist.ErrBadRequest), errors.Is(err, todoist.ErrConflict), errors.Is(err, todoist.ErrUnprocessableEntity):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Todoist rejected the request (HTTP %d).", apiErr.StatusCode),
				"Verify the tool arguments and resource state before retrying.",
			)
		default:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("Todoist returned an upstream error (HTTP %d).", apiErr.StatusCode),
				"Retry later or check Todoist service status.",
			)
			te.Retryable = apiErr.StatusCode >= 500
			return te
		}
	}
	return nil
}

func readTools(client *todoist.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_projects",
			Description: "List Todoist projects with optional pagination.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Todoist projects"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit  int    `json:"limit"`
					Cursor string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_projects.", "Provide valid JSON fields.")
				}
				page, _, err := client.Projects.List(ctx, todoist.ProjectListOptions{
					ListOptions: todoist.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[todoist.Project]{
					Items:      page.Results,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "get_project",
			Description: "Get a single Todoist project by ID.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Todoist project"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["project_id"],
				"properties": {
					"project_id": {"type": "string", "description": "Project ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ProjectID string `json:"project_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ProjectID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "project_id is required.", "Pass a non-empty project_id.")
				}
				proj, _, err := client.Projects.Get(ctx, strings.TrimSpace(in.ProjectID))
				if err != nil {
					return nil, err
				}
				return proj, nil
			},
		},
		{
			Name:        "list_sections",
			Description: "List Todoist sections, optionally filtered by project_id.",
			Group:       "sections",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Todoist sections"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"project_id": {"type": "string", "description": "Filter by project ID."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ProjectID string `json:"project_id"`
					Limit     int    `json:"limit"`
					Cursor    string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_sections.", "Provide valid JSON fields.")
				}
				page, _, err := client.Sections.List(ctx, todoist.SectionListOptions{
					ListOptions: todoist.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
					ProjectID:   strings.TrimSpace(in.ProjectID),
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[todoist.Section]{
					Items:      page.Results,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "get_section",
			Description: "Get a single Todoist section by ID.",
			Group:       "sections",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Todoist section"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["section_id"],
				"properties": {
					"section_id": {"type": "string", "description": "Section ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SectionID string `json:"section_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SectionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "section_id is required.", "Pass a non-empty section_id.")
				}
				sec, _, err := client.Sections.Get(ctx, strings.TrimSpace(in.SectionID))
				if err != nil {
					return nil, err
				}
				return sec, nil
			},
		},
		{
			Name:        "list_tasks",
			Description: "List active Todoist tasks with optional filters for project, section, parent, label, and pagination.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Todoist tasks"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"project_id": {"type": "string", "description": "Filter by project ID."},
					"section_id": {"type": "string", "description": "Filter by section ID."},
					"parent_id": {"type": "string", "description": "Filter subtasks by parent task ID."},
					"label": {"type": "string", "description": "Filter by label name."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ProjectID string `json:"project_id"`
					SectionID string `json:"section_id"`
					ParentID  string `json:"parent_id"`
					Label     string `json:"label"`
					Limit     int    `json:"limit"`
					Cursor    string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_tasks.", "Provide valid JSON fields.")
				}
				page, _, err := client.Tasks.List(ctx, todoist.TaskListOptions{
					ListOptions: todoist.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
					ProjectID:   strings.TrimSpace(in.ProjectID),
					SectionID:   strings.TrimSpace(in.SectionID),
					ParentID:    strings.TrimSpace(in.ParentID),
					Label:       strings.TrimSpace(in.Label),
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[todoist.Task]{
					Items:      page.Results,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "get_task",
			Description: "Get a single Todoist task by ID.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Todoist task"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["task_id"],
				"properties": {
					"task_id": {"type": "string", "description": "Task ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID string `json:"task_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.TaskID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "task_id is required.", "Pass a non-empty task_id.")
				}
				task, _, err := client.Tasks.Get(ctx, strings.TrimSpace(in.TaskID))
				if err != nil {
					return nil, err
				}
				return task, nil
			},
		},
		{
			Name:        "filter_tasks",
			Description: "Filter Todoist tasks using a Todoist filter query expression (for example, 'today | overdue').",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Filter Todoist tasks"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["query"],
				"properties": {
					"query": {"type": "string", "description": "Todoist filter query expression."},
					"lang": {"type": "string", "description": "Optional two-letter language code."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Query  string `json:"query"`
					Lang   string `json:"lang"`
					Limit  int    `json:"limit"`
					Cursor string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Query) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "query is required.", "Pass a non-empty Todoist filter query.")
				}
				page, _, err := client.Tasks.Filter(ctx, todoist.TaskFilterOptions{
					ListOptions: todoist.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
					Query:       strings.TrimSpace(in.Query),
					Lang:        strings.TrimSpace(in.Lang),
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[todoist.Task]{
					Items:      page.Results,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "list_labels",
			Description: "List personal Todoist labels with optional pagination.",
			Group:       "labels",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Todoist labels"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit  int    `json:"limit"`
					Cursor string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_labels.", "Provide valid JSON fields.")
				}
				page, _, err := client.Labels.List(ctx, todoist.ListOptions{
					Limit:  in.Limit,
					Cursor: in.Cursor,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[todoist.Label]{
					Items:      page.Results,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "list_comments",
			Description: "List Todoist comments for a given task_id or project_id.",
			Group:       "comments",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Todoist comments"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"task_id": {"type": "string", "description": "Task ID to list comments for."},
					"project_id": {"type": "string", "description": "Project ID to list comments for."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID    string `json:"task_id"`
					ProjectID string `json:"project_id"`
					Limit     int    `json:"limit"`
					Cursor    string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_comments.", "Provide valid JSON fields.")
				}
				if strings.TrimSpace(in.TaskID) == "" && strings.TrimSpace(in.ProjectID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "task_id or project_id is required.", "Pass either task_id or project_id.")
				}
				page, _, err := client.Comments.List(ctx, todoist.CommentListOptions{
					ListOptions: todoist.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
					TaskID:      strings.TrimSpace(in.TaskID),
					ProjectID:   strings.TrimSpace(in.ProjectID),
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[todoist.Comment]{
					Items:      page.Results,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
	}
}

func writeTools(client *todoist.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "create_task",
			Description: "Create a new Todoist task.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Todoist task", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["content"],
				"properties": {
					"content": {"type": "string", "description": "Task title."},
					"description": {"type": "string", "description": "Optional task description."},
					"project_id": {"type": "string", "description": "Target project ID (defaults to Inbox)."},
					"section_id": {"type": "string", "description": "Target section ID."},
					"parent_id": {"type": "string", "description": "Parent task ID for subtasks."},
					"labels": {"type": "array", "items": {"type": "string"}, "description": "Label names to attach."},
					"priority": {"type": "integer", "minimum": 1, "maximum": 4, "description": "Task priority (1 normal to 4 urgent)."},
					"due_string": {"type": "string", "description": "Natural language due date (e.g. 'tomorrow at 10:00')."},
					"due_date": {"type": "string", "description": "Due date in YYYY-MM-DD format."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Content     string   `json:"content"`
					Description string   `json:"description"`
					ProjectID   string   `json:"project_id"`
					SectionID   string   `json:"section_id"`
					ParentID    string   `json:"parent_id"`
					Labels      []string `json:"labels"`
					Priority    *int     `json:"priority"`
					DueString   string   `json:"due_string"`
					DueDate     string   `json:"due_date"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Content) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "content is required.", "Pass a non-empty task content.")
				}
				params := todoist.TaskCreate{
					Content:     strings.TrimSpace(in.Content),
					Description: in.Description,
					ProjectID:   strings.TrimSpace(in.ProjectID),
					SectionID:   strings.TrimSpace(in.SectionID),
					ParentID:    strings.TrimSpace(in.ParentID),
					Labels:      in.Labels,
					DueString:   strings.TrimSpace(in.DueString),
					DueDate:     strings.TrimSpace(in.DueDate),
				}
				if in.Priority != nil {
					p := todoist.Priority(*in.Priority)
					params.Priority = &p
				}
				task, _, err := client.Tasks.Create(ctx, params)
				if err != nil {
					return nil, err
				}
				return task, nil
			},
		},
		{
			Name:        "update_task",
			Description: "Update an existing Todoist task.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Update Todoist task", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["task_id"],
				"properties": {
					"task_id": {"type": "string", "description": "Task ID to update."},
					"content": {"type": "string", "description": "New task title."},
					"description": {"type": "string", "description": "New task description."},
					"labels": {"type": "array", "items": {"type": "string"}, "description": "Replacement label names."},
					"priority": {"type": "integer", "minimum": 1, "maximum": 4, "description": "Task priority (1 normal to 4 urgent)."},
					"due_string": {"type": "string", "description": "Natural language due date."},
					"due_date": {"type": "string", "description": "Due date in YYYY-MM-DD format."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID      string   `json:"task_id"`
					Content     *string  `json:"content"`
					Description *string  `json:"description"`
					Labels      []string `json:"labels"`
					Priority    *int     `json:"priority"`
					DueString   *string  `json:"due_string"`
					DueDate     *string  `json:"due_date"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.TaskID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "task_id is required.", "Pass a non-empty task_id.")
				}
				var params todoist.TaskUpdate
				if in.Content != nil {
					params.Content = todoist.Some(*in.Content)
				}
				if in.Description != nil {
					params.Description = todoist.Some(*in.Description)
				}
				if in.Labels != nil {
					params.Labels = in.Labels
				}
				if in.Priority != nil {
					params.Priority = todoist.Some(todoist.Priority(*in.Priority))
				}
				if in.DueString != nil {
					params.DueString = todoist.Some(*in.DueString)
				}
				if in.DueDate != nil {
					params.DueDate = todoist.Some(*in.DueDate)
				}
				task, _, err := client.Tasks.Update(ctx, strings.TrimSpace(in.TaskID), params)
				if err != nil {
					return nil, err
				}
				return task, nil
			},
		},
		{
			Name:        "close_task",
			Description: "Mark a Todoist task as completed.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Complete Todoist task", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["task_id"],
				"properties": {
					"task_id": {"type": "string", "description": "Task ID to complete."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID string `json:"task_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.TaskID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "task_id is required.", "Pass a non-empty task_id.")
				}
				if _, err := client.Tasks.Close(ctx, strings.TrimSpace(in.TaskID)); err != nil {
					return nil, err
				}
				return map[string]any{"task_id": strings.TrimSpace(in.TaskID), "closed": true}, nil
			},
		},
		{
			Name:        "reopen_task",
			Description: "Reopen a previously completed Todoist task.",
			Group:       "tasks",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Reopen Todoist task", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["task_id"],
				"properties": {
					"task_id": {"type": "string", "description": "Task ID to reopen."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TaskID string `json:"task_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.TaskID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "task_id is required.", "Pass a non-empty task_id.")
				}
				if _, err := client.Tasks.Reopen(ctx, strings.TrimSpace(in.TaskID)); err != nil {
					return nil, err
				}
				return map[string]any{"task_id": strings.TrimSpace(in.TaskID), "reopened": true}, nil
			},
		},
		{
			Name:        "create_project",
			Description: "Create a new Todoist project.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Todoist project", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["name"],
				"properties": {
					"name": {"type": "string", "description": "Project name."},
					"description": {"type": "string", "description": "Optional project description."},
					"parent_id": {"type": "string", "description": "Optional parent project ID."},
					"is_favorite": {"type": "boolean", "description": "Mark project as favorite."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Name        string `json:"name"`
					Description string `json:"description"`
					ParentID    string `json:"parent_id"`
					IsFavorite  *bool  `json:"is_favorite"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "name is required.", "Pass a non-empty project name.")
				}
				proj, _, err := client.Projects.Create(ctx, todoist.ProjectCreate{
					Name:        strings.TrimSpace(in.Name),
					Description: in.Description,
					ParentID:    strings.TrimSpace(in.ParentID),
					IsFavorite:  in.IsFavorite,
				})
				if err != nil {
					return nil, err
				}
				return proj, nil
			},
		},
		{
			Name:        "create_comment",
			Description: "Create a new comment on a Todoist task or project.",
			Group:       "comments",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Todoist comment", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["content"],
				"properties": {
					"content": {"type": "string", "description": "Comment text."},
					"task_id": {"type": "string", "description": "Task ID to attach the comment to."},
					"project_id": {"type": "string", "description": "Project ID to attach the comment to."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Content   string `json:"content"`
					TaskID    string `json:"task_id"`
					ProjectID string `json:"project_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Content) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "content is required.", "Pass a non-empty comment content.")
				}
				if strings.TrimSpace(in.TaskID) == "" && strings.TrimSpace(in.ProjectID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "task_id or project_id is required.", "Pass either task_id or project_id.")
				}
				comment, _, err := client.Comments.Create(ctx, todoist.CommentCreate{
					Content:   strings.TrimSpace(in.Content),
					TaskID:    strings.TrimSpace(in.TaskID),
					ProjectID: strings.TrimSpace(in.ProjectID),
				})
				if err != nil {
					return nil, err
				}
				return comment, nil
			},
		},
	}
}
