package chatwootmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/chatwoot"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the Chatwoot MCP server and tool registration.
type config struct {
	// enableWriteTools controls whether write/mutation tools are exposed.
	// Disabled by default (fail-closed).
	enableWriteTools bool
}

// Option customizes the Chatwoot MCP server and module.
type Option func(*config)

// WithEnableWriteTools enables or disables Chatwoot write/mutation tools.
// By default, write tools are disabled (fail-closed) and only read-only tools
// are exposed.
func WithEnableWriteTools(enable bool) Option {
	return func(c *config) {
		c.enableWriteTools = enable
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

// Module builds a ready-to-mount sdkmcp.Module for the given Chatwoot client.
// By default, only read-only tools are included; pass WithEnableWriteTools(true)
// to also include write tools.
func Module(client *chatwoot.Client, opts ...Option) (sdkmcp.Module, error) {
	if client == nil {
		return sdkmcp.Module{}, errors.New("chatwootmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	tools := buildReadTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, buildWriteTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "chatwoot",
		Description: "Chatwoot Application API tools for profiles, accounts, inboxes, agents, teams, labels, contacts, conversations, and messages.",
		Tools:       tools,
	}, nil
}

// NewServer creates a ready-to-run *sdkmcp.Server exposing the Chatwoot MCP
// tools. Write tools are disabled by default (fail-closed) and require
// WithEnableWriteTools(true).
func NewServer(client *chatwoot.Client, opts ...Option) (*sdkmcp.Server, error) {
	mod, err := Module(client, opts...)
	if err != nil {
		return nil, err
	}
	cfg := resolveConfig(opts)

	serverOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "chatwoot-mcp",
			Version:      chatwoot.Version,
			Instructions: "Use chatwoot_* tools to inspect and, when write tools are explicitly enabled, manage Chatwoot contacts, conversations, and messages.",
		}),
		sdkmcp.WithModule(mod),
		sdkmcp.WithErrorTranslator(translateChatwootError),
	}
	if cfg.enableWriteTools {
		serverOpts = append(serverOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(serverOpts...)
}

// RegisterTools registers Chatwoot MCP tools on an existing *sdkmcp.Server's
// underlying MCP server. Prefer NewServer or Module with sdkmcp.WithModule when
// constructing a new *sdkmcp.Server so that Server.Catalog() and
// Server.CallTool() include all registered tools.
func RegisterTools(srv *sdkmcp.Server, client *chatwoot.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("chatwootmcp: server must not be nil")
	}
	mod, err := Module(client, opts...)
	if err != nil {
		return err
	}
	raw := srv.MCPServer()
	if raw == nil {
		return errors.New("chatwootmcp: underlying MCP server must not be nil")
	}
	for _, t := range mod.Tools {
		tool := t
		fullName := mod.Name + "_" + tool.Name
		var inputSchema any
		if len(tool.InputSchema) > 0 {
			_ = json.Unmarshal(tool.InputSchema, &inputSchema)
		}
		raw.AddTool(&mcp.Tool{
			Name:        fullName,
			Description: tool.Description,
			InputSchema: inputSchema,
			Annotations: tool.Annotations,
		}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			var rawArgs json.RawMessage
			if req != nil && req.Params != nil && len(req.Params.Arguments) > 0 {
				rawArgs = req.Params.Arguments
			} else {
				rawArgs = json.RawMessage(`{}`)
			}
			out, callErr := tool.Handler(ctx, sdkmcp.ToolCall{
				Tool:         fullName,
				Module:       mod.Name,
				RawArguments: rawArgs,
			})
			if callErr != nil {
				te := translateChatwootError(callErr)
				if te == nil {
					te = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Chatwoot request failed.", "Check parameters and retry.")
				}
				payload, _ := json.Marshal(te)
				return &mcp.CallToolResult{
					IsError: true,
					Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
				}, nil
			}
			payload, marshalErr := json.Marshal(out)
			if marshalErr != nil {
				return nil, marshalErr
			}
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
			}, nil
		})
	}
	return nil
}

// translateChatwootError converts Chatwoot SDK errors into safe, actionable
// *sdkmcp.ToolError values without leaking credentials or sensitive headers.
func translateChatwootError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return &sdkmcp.ToolError{
			Code:      sdkmcp.CodeUpstreamTimeout,
			Message:   "Chatwoot request timed out or was cancelled.",
			Hint:      "Retry the request or verify connectivity to the Chatwoot instance.",
			Retryable: true,
		}
	}
	var apiErr *chatwoot.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"Chatwoot rejected the API credentials (HTTP 401).",
				"Verify the configured Chatwoot token and authentication header mode.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"Chatwoot denied access to the requested resource (HTTP 403).",
				"Check account permissions for the configured Chatwoot user or bot.",
			)
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"Requested Chatwoot resource was not found (HTTP 404).",
				"Verify account_id, contact_id, or conversation_id and try again.",
			)
		case http.StatusTooManyRequests:
			return &sdkmcp.ToolError{
				Code:      sdkmcp.CodeRateLimited,
				Message:   "Chatwoot rate limit exceeded (HTTP 429).",
				Hint:      "Wait briefly before retrying the request.",
				Retryable: true,
			}
		default:
			if apiErr.StatusCode >= 500 {
				return &sdkmcp.ToolError{
					Code:      sdkmcp.CodeUpstreamError,
					Message:   fmt.Sprintf("Chatwoot server error (HTTP %d).", apiErr.StatusCode),
					Hint:      "Retry later or inspect the Chatwoot instance health.",
					Retryable: true,
				}
			}
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Chatwoot rejected the request (HTTP %d).", apiErr.StatusCode),
				"Verify the input fields against Chatwoot API requirements.",
			)
		}
	}
	return nil
}

func buildReadTools(client *chatwoot.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "profile_get",
			Description: "Get the authenticated Chatwoot user profile and available accounts.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Chatwoot profile"),
			InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				profile, _, err := client.Profile.Get(ctx)
				if err != nil {
					return nil, err
				}
				return profile, nil
			},
		},
		{
			Name:        "account_get",
			Description: "Get details and settings for a Chatwoot account.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Chatwoot account"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."}
				},
				"required": ["account_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64 `json:"account_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				account, _, err := client.Account.Get(ctx, in.AccountID)
				if err != nil {
					return nil, err
				}
				return account, nil
			},
		},
		{
			Name:        "inboxes_list",
			Description: "List inboxes configured in a Chatwoot account.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Chatwoot inboxes"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."}
				},
				"required": ["account_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64 `json:"account_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				inboxes, _, err := client.Inboxes.List(ctx, in.AccountID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"items": inboxes}, nil
			},
		},
		{
			Name:        "agents_list",
			Description: "List agents in a Chatwoot account.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Chatwoot agents"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."}
				},
				"required": ["account_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64 `json:"account_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				agents, _, err := client.Agents.List(ctx, in.AccountID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"items": agents}, nil
			},
		},
		{
			Name:        "teams_list",
			Description: "List teams in a Chatwoot account.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Chatwoot teams"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."}
				},
				"required": ["account_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64 `json:"account_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				teams, _, err := client.Teams.List(ctx, in.AccountID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"items": teams}, nil
			},
		},
		{
			Name:        "labels_list",
			Description: "List labels configured in a Chatwoot account.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Chatwoot labels"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."}
				},
				"required": ["account_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64 `json:"account_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				labels, _, err := client.Labels.List(ctx, in.AccountID)
				if err != nil {
					return nil, err
				}
				return map[string]any{"items": labels}, nil
			},
		},
		{
			Name:        "contacts_list",
			Description: "List contacts in a Chatwoot account with optional pagination and sorting.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Chatwoot contacts"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"page": {"type": "integer", "minimum": 1, "description": "1-based page number."},
					"sort": {"type": "string", "description": "Sort field, e.g. name or -last_activity_at."}
				},
				"required": ["account_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64  `json:"account_id"`
					Page      int    `json:"page"`
					Sort      string `json:"sort"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				page, _, err := client.Contacts.List(ctx, in.AccountID, chatwoot.ContactListOptions{
					Page: in.Page,
					Sort: in.Sort,
				})
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "contacts_search",
			Description: "Search contacts in a Chatwoot account by name, email, phone, or identifier.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Search Chatwoot contacts"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"query": {"type": "string", "minLength": 1, "description": "Search text."},
					"page": {"type": "integer", "minimum": 1, "description": "1-based page number."},
					"sort": {"type": "string", "description": "Sort field."}
				},
				"required": ["account_id", "query"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64  `json:"account_id"`
					Query     string `json:"query"`
					Page      int    `json:"page"`
					Sort      string `json:"sort"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				page, _, err := client.Contacts.Search(ctx, in.AccountID, chatwoot.ContactSearchOptions{
					Query: in.Query,
					Page:  in.Page,
					Sort:  in.Sort,
				})
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "contacts_get",
			Description: "Get a single Chatwoot contact by ID.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Chatwoot contact"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"contact_id": {"type": "integer", "minimum": 1, "description": "Chatwoot contact ID."}
				},
				"required": ["account_id", "contact_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64 `json:"account_id"`
					ContactID int64 `json:"contact_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				contact, _, err := client.Contacts.Get(ctx, in.AccountID, in.ContactID)
				if err != nil {
					return nil, err
				}
				return contact, nil
			},
		},
		{
			Name:        "conversations_list",
			Description: "List conversations in a Chatwoot account with optional status, assignee, inbox, team, and pagination filters.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Chatwoot conversations"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"status": {"type": "string", "description": "Filter by status (open, resolved, pending, snoozed, all)."},
					"assignee_type": {"type": "string", "description": "Filter by assignee type (me, unassigned, all, assigned)."},
					"inbox_id": {"type": "integer", "minimum": 1, "description": "Filter by inbox ID."},
					"team_id": {"type": "integer", "minimum": 1, "description": "Filter by team ID."},
					"query": {"type": "string", "description": "Search query."},
					"page": {"type": "integer", "minimum": 1, "description": "1-based page number."}
				},
				"required": ["account_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID    int64  `json:"account_id"`
					Status       string `json:"status"`
					AssigneeType string `json:"assignee_type"`
					InboxID      int64  `json:"inbox_id"`
					TeamID       int64  `json:"team_id"`
					Query        string `json:"query"`
					Page         int    `json:"page"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				page, _, err := client.Conversations.List(ctx, in.AccountID, chatwoot.ConversationListOptions{
					Status:       chatwoot.ConversationStatus(in.Status),
					AssigneeType: in.AssigneeType,
					InboxID:      in.InboxID,
					TeamID:       in.TeamID,
					Query:        in.Query,
					Page:         in.Page,
				})
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "conversations_get",
			Description: "Get details of a single Chatwoot conversation by ID.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Chatwoot conversation"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"conversation_id": {"type": "integer", "minimum": 1, "description": "Chatwoot conversation ID."}
				},
				"required": ["account_id", "conversation_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID      int64 `json:"account_id"`
					ConversationID int64 `json:"conversation_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				conv, _, err := client.Conversations.Get(ctx, in.AccountID, in.ConversationID)
				if err != nil {
					return nil, err
				}
				return conv, nil
			},
		},
		{
			Name:        "messages_list",
			Description: "List messages in a Chatwoot conversation with optional before/after cursor IDs.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Chatwoot messages"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"conversation_id": {"type": "integer", "minimum": 1, "description": "Chatwoot conversation ID."},
					"before": {"type": "integer", "minimum": 1, "description": "Return messages older than this message ID."},
					"after": {"type": "integer", "minimum": 1, "description": "Return messages newer than this message ID."}
				},
				"required": ["account_id", "conversation_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID      int64 `json:"account_id"`
					ConversationID int64 `json:"conversation_id"`
					Before         int64 `json:"before"`
					After          int64 `json:"after"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				res, _, err := client.Messages.List(ctx, in.AccountID, in.ConversationID, chatwoot.MessageListOptions{
					Before: in.Before,
					After:  in.After,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
	}
}

func buildWriteTools(client *chatwoot.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "contacts_create",
			Description: "Create a new contact in a Chatwoot account.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Chatwoot contact", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"inbox_id": {"type": "integer", "minimum": 1, "description": "Target inbox ID."},
					"name": {"type": "string", "description": "Contact display name."},
					"email": {"type": "string", "description": "Contact email address."},
					"phone_number": {"type": "string", "description": "Contact E.164 phone number."},
					"identifier": {"type": "string", "description": "Optional external identifier."}
				},
				"required": ["account_id", "inbox_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID   int64   `json:"account_id"`
					InboxID     int64   `json:"inbox_id"`
					Name        *string `json:"name"`
					Email       *string `json:"email"`
					PhoneNumber *string `json:"phone_number"`
					Identifier  *string `json:"identifier"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				contact, _, err := client.Contacts.Create(ctx, in.AccountID, chatwoot.ContactCreate{
					InboxID:     in.InboxID,
					Name:        in.Name,
					Email:       in.Email,
					PhoneNumber: in.PhoneNumber,
					Identifier:  in.Identifier,
				})
				if err != nil {
					return nil, err
				}
				return contact, nil
			},
		},
		{
			Name:        "conversations_create",
			Description: "Create a new conversation in a Chatwoot account.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Chatwoot conversation", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"inbox_id": {"type": "integer", "minimum": 1, "description": "Inbox ID."},
					"contact_id": {"type": "integer", "minimum": 1, "description": "Contact ID."},
					"source_id": {"type": "string", "description": "Contact inbox source ID."},
					"status": {"type": "string", "description": "Initial conversation status."},
					"message": {"type": "string", "description": "Optional initial message text."}
				},
				"required": ["account_id", "inbox_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID int64  `json:"account_id"`
					InboxID   int64  `json:"inbox_id"`
					ContactID int64  `json:"contact_id"`
					SourceID  string `json:"source_id"`
					Status    string `json:"status"`
					Message   string `json:"message"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				req := chatwoot.ConversationCreate{
					InboxID:   in.InboxID,
					ContactID: in.ContactID,
					SourceID:  in.SourceID,
					Status:    chatwoot.ConversationStatus(in.Status),
				}
				if in.Message != "" {
					req.Message = &chatwoot.ConversationInitialMessage{Content: in.Message}
				}
				conv, _, err := client.Conversations.Create(ctx, in.AccountID, req)
				if err != nil {
					return nil, err
				}
				return conv, nil
			},
		},
		{
			Name:        "conversations_toggle_status",
			Description: "Update the status of a Chatwoot conversation (open, resolved, pending, snoozed).",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Toggle Chatwoot conversation status", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"conversation_id": {"type": "integer", "minimum": 1, "description": "Chatwoot conversation ID."},
					"status": {"type": "string", "minLength": 1, "description": "Target status (open, resolved, pending, snoozed)."},
					"snoozed_until": {"type": "integer", "description": "Optional Unix timestamp when status is snoozed."}
				},
				"required": ["account_id", "conversation_id", "status"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID      int64  `json:"account_id"`
					ConversationID int64  `json:"conversation_id"`
					Status         string `json:"status"`
					SnoozedUntil   *int64 `json:"snoozed_until"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				res, _, err := client.Conversations.ToggleStatus(ctx, in.AccountID, in.ConversationID, chatwoot.ConversationToggleStatusRequest{
					Status:       chatwoot.ConversationStatus(in.Status),
					SnoozedUntil: in.SnoozedUntil,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "conversations_assign",
			Description: "Assign a Chatwoot conversation to an agent and/or team.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Assign Chatwoot conversation", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"conversation_id": {"type": "integer", "minimum": 1, "description": "Chatwoot conversation ID."},
					"assignee_id": {"type": "integer", "minimum": 0, "description": "Agent ID to assign (0 unassigns)."},
					"team_id": {"type": "integer", "minimum": 0, "description": "Team ID to assign (0 unassigns)."}
				},
				"required": ["account_id", "conversation_id"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID      int64  `json:"account_id"`
					ConversationID int64  `json:"conversation_id"`
					AssigneeID     *int64 `json:"assignee_id"`
					TeamID         *int64 `json:"team_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				raw, _, err := client.Conversations.Assign(ctx, in.AccountID, in.ConversationID, chatwoot.ConversationAssignment{
					AssigneeID: in.AssigneeID,
					TeamID:     in.TeamID,
				})
				if err != nil {
					return nil, err
				}
				return map[string]any{"assigned": true, "payload": raw}, nil
			},
		},
		{
			Name:        "messages_create",
			Description: "Send a message or internal private note to a Chatwoot conversation.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Chatwoot message", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account_id": {"type": "integer", "minimum": 1, "description": "Chatwoot account ID."},
					"conversation_id": {"type": "integer", "minimum": 1, "description": "Chatwoot conversation ID."},
					"content": {"type": "string", "minLength": 1, "description": "Message text content."},
					"message_type": {"type": "string", "description": "Message type (outgoing or incoming). Defaults to outgoing."},
					"private": {"type": "boolean", "description": "When true, posts as an internal note invisible to the contact."}
				},
				"required": ["account_id", "conversation_id", "content"]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					AccountID      int64  `json:"account_id"`
					ConversationID int64  `json:"conversation_id"`
					Content        string `json:"content"`
					MessageType    string `json:"message_type"`
					Private        bool   `json:"private"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, err
				}
				msgType := chatwoot.MessageTypeOutgoing
				if in.MessageType != "" {
					msgType = chatwoot.MessageType(in.MessageType)
				}
				msg, _, err := client.Messages.Create(ctx, in.AccountID, in.ConversationID, chatwoot.MessageCreate{
					Content:     in.Content,
					MessageType: msgType,
					Private:     in.Private,
				})
				if err != nil {
					return nil, err
				}
				return msg, nil
			},
		},
	}
}
