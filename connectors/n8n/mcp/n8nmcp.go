package n8nmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	n8n "github.com/promovaweb/go-sdk/connectors/n8n"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the n8n MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the n8n MCP server and tool registration.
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

// Module builds an sdkmcp.Module exposing the n8n MCP tools backed by client.
// When WithEnableWriteTools(true) is not passed, only read-only tools are
// included in the module.
func Module(client *n8n.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "n8n",
		Description: "n8n workflows, executions, tags, projects, credentials metadata, and variables.",
		Tools:       tools,
	}
}

// RegisterTools registers the n8n MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *n8n.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("n8nmcp: server must not be nil")
	}
	if client == nil {
		return errors.New("n8nmcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("n8nmcp: underlying MCP server must not be nil")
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
				toolErr := translateN8NError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "n8n request failed.", "Check arguments and try again.")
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

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the n8n MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *n8n.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("n8nmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "n8n-mcp",
			Version: n8n.Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateN8NError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateN8NError maps n8n SDK errors into safe, actionable *sdkmcp.ToolError
// values without leaking API keys or sensitive headers.
func translateN8NError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var apiErr *n8n.APIError
	if errors.As(err, &apiErr) {
		switch {
		case errors.Is(err, n8n.ErrUnauthorized):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"n8n rejected the API credentials (HTTP 401).",
				"Verify that N8N_API_KEY is valid and enabled in Settings -> n8n API.",
			)
		case errors.Is(err, n8n.ErrForbidden):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"n8n refused access to this resource (HTTP 403).",
				"Verify the permissions and license tier of the configured n8n instance.",
			)
		case errors.Is(err, n8n.ErrNotFound):
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested n8n resource was not found (HTTP 404).",
				"Check the resource ID and try again.",
			)
		case errors.Is(err, n8n.ErrRateLimited):
			te := sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				"n8n rate limit reached (HTTP 429).",
				"Wait briefly and retry the request.",
			)
			te.Retryable = true
			return te
		case errors.Is(err, n8n.ErrBadRequest), errors.Is(err, n8n.ErrConflict):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("n8n rejected the request (HTTP %d).", apiErr.StatusCode),
				"Verify the tool arguments and resource state before retrying.",
			)
		default:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("n8n returned an upstream error (HTTP %d).", apiErr.StatusCode),
				"Retry later or inspect the n8n instance health.",
			)
			te.Retryable = apiErr.StatusCode >= 500
			return te
		}
	}
	return nil
}

func readTools(client *n8n.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_workflows",
			Description: "List n8n workflows with optional filters for active status, name, tags, project, and pagination.",
			Group:       "workflows",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List n8n workflows"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"active": {"type": "boolean", "description": "Filter by active/published state."},
					"name": {"type": "string", "description": "Filter by workflow name."},
					"tags": {"type": "string", "description": "Comma-separated tag names."},
					"project_id": {"type": "string", "description": "Filter by project ID."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 250, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Active    *bool  `json:"active"`
					Name      string `json:"name"`
					Tags      string `json:"tags"`
					ProjectID string `json:"project_id"`
					Limit     int    `json:"limit"`
					Cursor    string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_workflows.", "Provide valid JSON fields.")
				}
				page, _, err := client.Workflows.List(ctx, n8n.WorkflowListOptions{
					ListOptions: n8n.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
					Active:      in.Active,
					Name:        in.Name,
					Tags:        in.Tags,
					ProjectID:   in.ProjectID,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[n8n.Workflow]{
					Items:      page.Data,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "get_workflow",
			Description: "Get a single n8n workflow by ID, including nodes and connections.",
			Group:       "workflows",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get n8n workflow"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["workflow_id"],
				"properties": {
					"workflow_id": {"type": "string", "description": "Workflow ID."},
					"exclude_pinned_data": {"type": "boolean", "description": "Omit pinned test data from the response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					WorkflowID        string `json:"workflow_id"`
					ExcludePinnedData *bool  `json:"exclude_pinned_data"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.WorkflowID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "workflow_id is required.", "Pass a non-empty workflow_id.")
				}
				wf, _, err := client.Workflows.Get(ctx, strings.TrimSpace(in.WorkflowID), in.ExcludePinnedData)
				if err != nil {
					return nil, err
				}
				return wf, nil
			},
		},
		{
			Name:        "list_executions",
			Description: "List n8n workflow executions with optional filters for workflow_id, status, project_id, and pagination.",
			Group:       "executions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List n8n executions"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"workflow_id": {"type": "string", "description": "Filter by workflow ID."},
					"status": {"type": "string", "description": "Filter by status (error, success, running, waiting, canceled, crashed)."},
					"project_id": {"type": "string", "description": "Filter by project ID."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 250, "description": "Maximum number of items per page."},
					"cursor": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					WorkflowID string `json:"workflow_id"`
					Status     string `json:"status"`
					ProjectID  string `json:"project_id"`
					Limit      int    `json:"limit"`
					Cursor     string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_executions.", "Provide valid JSON fields.")
				}
				page, _, err := client.Executions.List(ctx, n8n.ExecutionListOptions{
					ListOptions: n8n.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
					WorkflowID:  in.WorkflowID,
					Status:      n8n.ExecutionStatus(in.Status),
					ProjectID:   in.ProjectID,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[n8n.Execution]{
					Items:      page.Data,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "get_execution",
			Description: "Get metadata and status for a single n8n execution by ID.",
			Group:       "executions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get n8n execution"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["execution_id"],
				"properties": {
					"execution_id": {"type": "string", "description": "Execution ID."},
					"include_data": {"type": "boolean", "description": "Include detailed execution run data (default false)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ExecutionID string `json:"execution_id"`
					IncludeData *bool  `json:"include_data"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ExecutionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "execution_id is required.", "Pass a non-empty execution_id.")
				}
				exec, _, err := client.Executions.Get(ctx, strings.TrimSpace(in.ExecutionID), n8n.ExecutionGetOptions{
					IncludeData: in.IncludeData,
				})
				if err != nil {
					return nil, err
				}
				return exec, nil
			},
		},
		{
			Name:        "list_tags",
			Description: "List tags configured in the n8n instance.",
			Group:       "tags",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List n8n tags"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 250},
					"cursor": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit  int    `json:"limit"`
					Cursor string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_tags.", "Provide valid JSON fields.")
				}
				page, _, err := client.Tags.List(ctx, n8n.ListOptions{Limit: in.Limit, Cursor: in.Cursor})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[n8n.Tag]{
					Items:      page.Data,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "list_projects",
			Description: "List projects in the n8n instance.",
			Group:       "projects",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List n8n projects"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 250},
					"cursor": {"type": "string"}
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
				page, _, err := client.Projects.List(ctx, n8n.ListOptions{Limit: in.Limit, Cursor: in.Cursor})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[n8n.Project]{
					Items:      page.Data,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "list_credentials",
			Description: "List credential metadata (ID, name, type) without exposing secret values.",
			Group:       "credentials",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List n8n credentials metadata"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 250},
					"cursor": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit  int    `json:"limit"`
					Cursor string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_credentials.", "Provide valid JSON fields.")
				}
				page, _, err := client.Credentials.List(ctx, n8n.ListOptions{Limit: in.Limit, Cursor: in.Cursor})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[n8n.Credential]{
					Items:      page.Data,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
		{
			Name:        "list_variables",
			Description: "List n8n variables with values redacted for safety.",
			Group:       "variables",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List n8n variables (redacted)"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"project_id": {"type": "string"},
					"limit": {"type": "integer", "minimum": 1, "maximum": 250},
					"cursor": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ProjectID string `json:"project_id"`
					Limit     int    `json:"limit"`
					Cursor    string `json:"cursor"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_variables.", "Provide valid JSON fields.")
				}
				page, _, err := client.Variables.List(ctx, n8n.VariableListOptions{
					ListOptions: n8n.ListOptions{Limit: in.Limit, Cursor: in.Cursor},
					ProjectID:   in.ProjectID,
				})
				if err != nil {
					return nil, err
				}
				sanitized := make([]n8n.Variable, len(page.Data))
				for i, v := range page.Data {
					if v.Value != "" {
						v.Value = "[REDACTED]"
					}
					sanitized[i] = v
				}
				return sdkmcp.ListResult[n8n.Variable]{
					Items:      sanitized,
					HasMore:    page.NextCursor != "",
					NextCursor: page.NextCursor,
				}, nil
			},
		},
	}
}

func writeTools(client *n8n.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "publish_workflow",
			Description: "Publish an n8n workflow so its triggers become active.",
			Group:       "workflows",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Publish n8n workflow", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["workflow_id"],
				"properties": {
					"workflow_id": {"type": "string", "description": "Workflow ID to publish."},
					"name": {"type": "string", "description": "Optional version label."},
					"description": {"type": "string", "description": "Optional version description."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					WorkflowID  string `json:"workflow_id"`
					Name        string `json:"name"`
					Description string `json:"description"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.WorkflowID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "workflow_id is required.", "Pass a non-empty workflow_id.")
				}
				var req *n8n.WorkflowPublishRequest
				if in.Name != "" || in.Description != "" {
					req = &n8n.WorkflowPublishRequest{
						Name:        in.Name,
						Description: in.Description,
					}
				}
				wf, _, err := client.Workflows.Publish(ctx, strings.TrimSpace(in.WorkflowID), req)
				if err != nil {
					return nil, err
				}
				return wf, nil
			},
		},
		{
			Name:        "unpublish_workflow",
			Description: "Unpublish an n8n workflow so its triggers stop firing.",
			Group:       "workflows",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Unpublish n8n workflow", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["workflow_id"],
				"properties": {
					"workflow_id": {"type": "string", "description": "Workflow ID to unpublish."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					WorkflowID string `json:"workflow_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.WorkflowID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "workflow_id is required.", "Pass a non-empty workflow_id.")
				}
				wf, _, err := client.Workflows.Unpublish(ctx, strings.TrimSpace(in.WorkflowID))
				if err != nil {
					return nil, err
				}
				return wf, nil
			},
		},
		{
			Name:        "activate_workflow",
			Description: "Activate an n8n workflow (v2-compatible endpoint).",
			Group:       "workflows",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Activate n8n workflow", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["workflow_id"],
				"properties": {
					"workflow_id": {"type": "string", "description": "Workflow ID to activate."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					WorkflowID string `json:"workflow_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.WorkflowID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "workflow_id is required.", "Pass a non-empty workflow_id.")
				}
				wf, _, err := client.Workflows.Activate(ctx, strings.TrimSpace(in.WorkflowID), nil)
				if err != nil {
					return nil, err
				}
				return wf, nil
			},
		},
		{
			Name:        "deactivate_workflow",
			Description: "Deactivate an n8n workflow (v2-compatible endpoint).",
			Group:       "workflows",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Deactivate n8n workflow", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["workflow_id"],
				"properties": {
					"workflow_id": {"type": "string", "description": "Workflow ID to deactivate."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					WorkflowID string `json:"workflow_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.WorkflowID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "workflow_id is required.", "Pass a non-empty workflow_id.")
				}
				wf, _, err := client.Workflows.Deactivate(ctx, strings.TrimSpace(in.WorkflowID))
				if err != nil {
					return nil, err
				}
				return wf, nil
			},
		},
		{
			Name:        "retry_execution",
			Description: "Retry a failed n8n workflow execution.",
			Group:       "executions",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Retry n8n execution", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["execution_id"],
				"properties": {
					"execution_id": {"type": "string", "description": "Execution ID to retry."},
					"load_workflow": {"type": "boolean", "description": "Load the latest workflow definition instead of the original snapshot."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ExecutionID  string `json:"execution_id"`
					LoadWorkflow *bool  `json:"load_workflow"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ExecutionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "execution_id is required.", "Pass a non-empty execution_id.")
				}
				var req *n8n.ExecutionRetryRequest
				if in.LoadWorkflow != nil {
					req = &n8n.ExecutionRetryRequest{LoadWorkflow: in.LoadWorkflow}
				}
				exec, _, err := client.Executions.Retry(ctx, strings.TrimSpace(in.ExecutionID), req)
				if err != nil {
					return nil, err
				}
				return exec, nil
			},
		},
		{
			Name:        "stop_execution",
			Description: "Stop a running or waiting n8n workflow execution.",
			Group:       "executions",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Stop n8n execution", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["execution_id"],
				"properties": {
					"execution_id": {"type": "string", "description": "Execution ID to stop."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ExecutionID string `json:"execution_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ExecutionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "execution_id is required.", "Pass a non-empty execution_id.")
				}
				exec, _, err := client.Executions.Stop(ctx, strings.TrimSpace(in.ExecutionID))
				if err != nil {
					return nil, err
				}
				return exec, nil
			},
		},
		{
			Name:        "create_tag",
			Description: "Create a new tag in the n8n instance.",
			Group:       "tags",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create n8n tag", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["name"],
				"properties": {
					"name": {"type": "string", "description": "Tag name."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Name string `json:"name"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "name is required.", "Pass a non-empty tag name.")
				}
				tag, _, err := client.Tags.Create(ctx, n8n.Tag{Name: strings.TrimSpace(in.Name)})
				if err != nil {
					return nil, err
				}
				return tag, nil
			},
		},
		{
			Name:        "update_tag",
			Description: "Rename an existing tag in the n8n instance.",
			Group:       "tags",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Update n8n tag", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["tag_id", "name"],
				"properties": {
					"tag_id": {"type": "string", "description": "Tag ID."},
					"name": {"type": "string", "description": "New tag name."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TagID string `json:"tag_id"`
					Name  string `json:"name"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.TagID) == "" || strings.TrimSpace(in.Name) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "tag_id and name are required.", "Pass non-empty tag_id and name.")
				}
				tag, _, err := client.Tags.Update(ctx, strings.TrimSpace(in.TagID), n8n.Tag{Name: strings.TrimSpace(in.Name)})
				if err != nil {
					return nil, err
				}
				return tag, nil
			},
		},
	}
}
