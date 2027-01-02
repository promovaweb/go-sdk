package mauticmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/mautic"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

type config struct {
	enableWriteTools bool
}

// Option customizes the Mautic MCP module and server.
type Option func(*config)

// WithEnableWriteTools controls whether write/mutation tools are registered
// and enabled. By default, write tools are disabled (fail-closed read-only).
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

// Module builds an sdkmcp.Module exposing the Mautic MCP tools.
// Read-only tools are always included; write tools are included only when
// WithEnableWriteTools(true) is passed.
func Module(client *mautic.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := buildTools(client, cfg)
	perms := sdkmcp.Permissions{
		Read:  true,
		Write: cfg.enableWriteTools,
	}
	return sdkmcp.Module{
		Name:        "mautic",
		Description: "Mautic REST API v1 contacts, segments, campaigns, emails, forms, tags, and authenticated user.",
		Tools:       tools,
		Permissions: &perms,
	}
}

// NewServer constructs a ready-to-run *sdkmcp.Server exposing the Mautic MCP
// tools. Write tools are disabled by default unless WithEnableWriteTools(true)
// is provided.
func NewServer(client *mautic.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("mauticmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	perms := sdkmcp.Permissions{
		Read:  true,
		Write: cfg.enableWriteTools,
	}
	return sdkmcp.New(
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:         "mautic-mcp",
			Version:      mautic.Version,
			Instructions: "Use mautic_* tools to query Mautic resources. Write operations require explicit opt-in.",
		}),
		sdkmcp.WithPermissions(perms),
		sdkmcp.WithErrorTranslator(translateMauticError),
		sdkmcp.WithModule(Module(client, opts...)),
	)
}

// RegisterTools registers the Mautic MCP tools directly on an existing
// *sdkmcp.Server's underlying MCP server. Write tools are registered only when
// WithEnableWriteTools(true) is provided.
func RegisterTools(srv *sdkmcp.Server, client *mautic.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("mauticmcp: server must not be nil")
	}
	if client == nil {
		return errors.New("mauticmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpSrv := srv.MCPServer()
	for _, t := range buildTools(client, cfg) {
		tool := t
		fullName := "mautic_" + tool.Name
		schema := tool.InputSchema
		if len(schema) == 0 {
			schema = json.RawMessage(`{"type":"object","properties":{}}`)
		}
		mcpSrv.AddTool(&mcp.Tool{
			Name:        fullName,
			Title:       tool.Annotations.Title,
			Description: tool.Description,
			InputSchema: schema,
			Annotations: tool.Annotations,
		}, func(ctx context.Context, req *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw := req.Params.Arguments
			if len(raw) == 0 {
				raw = json.RawMessage(`{}`)
			}
			var args map[string]any
			if err := json.Unmarshal(raw, &args); err != nil {
				return errorToolResult(sdkmcp.NewToolError(
					sdkmcp.CodeInvalidArguments,
					"Invalid JSON arguments.",
					"Provide a valid JSON object matching the tool schema.",
				)), nil
			}
			out, err := tool.Handler(ctx, sdkmcp.ToolCall{
				Tool:         fullName,
				Module:       "mautic",
				RawArguments: raw,
				Arguments:    args,
			})
			if err != nil {
				return errorToolResult(translateMauticError(err)), nil
			}
			encoded, err := json.Marshal(out)
			if err != nil {
				return errorToolResult(sdkmcp.NewToolError(
					sdkmcp.CodeInternalError,
					"Failed to encode tool response.",
					"Retry the request or inspect server logs.",
				)), nil
			}
			return &mcp.CallToolResult{
				Content: []mcp.Content{&mcp.TextContent{Text: string(encoded)}},
			}, nil
		})
	}
	return nil
}

func errorToolResult(te *sdkmcp.ToolError) *mcp.CallToolResult {
	if te == nil {
		te = sdkmcp.NewToolError(sdkmcp.CodeInternalError, "Unknown error.", "Retry the request.")
	}
	payload, _ := json.Marshal(map[string]any{
		"code":    te.Code,
		"message": te.Message,
		"hint":    te.Hint,
	})
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: string(payload)}},
	}
}

func translateMauticError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var te *sdkmcp.ToolError
	if errors.As(err, &te) {
		return te
	}
	var apiErr *mautic.APIError
	if errors.As(err, &apiErr) {
		code := sdkmcp.CodeUpstreamError
		switch apiErr.StatusCode {
		case 400, 422:
			code = sdkmcp.CodeInvalidArguments
		case 401:
			code = sdkmcp.CodeUpstreamUnauthorized
		case 403:
			code = sdkmcp.CodeUpstreamForbidden
		case 404:
			code = sdkmcp.CodeNotFound
		case 429:
			code = sdkmcp.CodeRateLimited
		}
		return sdkmcp.NewToolError(
			code,
			apiErr.Error(),
			"Check Mautic API status, permissions, and input parameters.",
		)
	}
	return sdkmcp.NewToolError(
		sdkmcp.CodeUpstreamError,
		err.Error(),
		"Verify Mautic connectivity and request parameters.",
	)
}

type listArgs struct {
	Search        string `json:"search,omitempty"`
	Start         int    `json:"start,omitempty"`
	Limit         int    `json:"limit,omitempty"`
	OrderBy       string `json:"order_by,omitempty"`
	OrderByDir    string `json:"order_by_dir,omitempty"`
	PublishedOnly *bool  `json:"published_only,omitempty"`
	Minimal       *bool  `json:"minimal,omitempty"`
}

func (a listArgs) toListOptions() mautic.ListOptions {
	return mautic.ListOptions{
		Search:        strings.TrimSpace(a.Search),
		Start:         a.Start,
		Limit:         a.Limit,
		OrderBy:       strings.TrimSpace(a.OrderBy),
		OrderByDir:    strings.TrimSpace(a.OrderByDir),
		PublishedOnly: a.PublishedOnly,
		Minimal:       a.Minimal,
	}
}

type idArgs struct {
	ID int `json:"id"`
}

type contactWriteArgs struct {
	FirstName    *string        `json:"firstname,omitempty"`
	LastName     *string        `json:"lastname,omitempty"`
	Email        *string        `json:"email,omitempty"`
	Phone        *string        `json:"phone,omitempty"`
	Mobile       *string        `json:"mobile,omitempty"`
	Company      *string        `json:"company,omitempty"`
	Position     *string        `json:"position,omitempty"`
	Tags         []string       `json:"tags,omitempty"`
	CustomFields map[string]any `json:"custom_fields,omitempty"`
}

type contactUpdateArgs struct {
	ID int `json:"id"`
	contactWriteArgs
}

type segmentContactArgs struct {
	SegmentID int `json:"segment_id"`
	ContactID int `json:"contact_id"`
}

type campaignContactArgs struct {
	CampaignID int `json:"campaign_id"`
	ContactID  int `json:"contact_id"`
}

type tagCreateArgs struct {
	Tag         string  `json:"tag"`
	Description *string `json:"description,omitempty"`
}

const listInputSchema = `{
  "type": "object",
  "properties": {
    "search": {"type": "string", "description": "Mautic search expression (e.g. email:user@example.com)."},
    "start": {"type": "integer", "minimum": 0, "description": "Zero-based pagination offset."},
    "limit": {"type": "integer", "minimum": 1, "maximum": 200, "description": "Maximum number of items to return."},
    "order_by": {"type": "string", "description": "Column name to sort by."},
    "order_by_dir": {"type": "string", "enum": ["asc", "desc"], "description": "Sort direction."},
    "published_only": {"type": "boolean", "description": "Return only published records."},
    "minimal": {"type": "boolean", "description": "Return minimal entity representations."}
  }
}`

const idInputSchema = `{
  "type": "object",
  "required": ["id"],
  "properties": {
    "id": {"type": "integer", "minimum": 1, "description": "Numeric Mautic resource ID."}
  }
}`

func buildTools(client *mautic.Client, cfg config) []sdkmcp.Tool {
	tools := []sdkmcp.Tool{
		{
			Name:        "users_self",
			Description: "Get the currently authenticated Mautic API user.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get authenticated Mautic user"),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				user, _, err := client.Users.Self(ctx)
				if err != nil {
					return nil, err
				}
				return user, nil
			},
		},
		{
			Name:        "contacts_list",
			Description: "List or search Mautic contacts with pagination and filtering.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			InputSchema: json.RawMessage(listInputSchema),
			Annotations: sdkmcp.ReadOnlyAnnotations("List Mautic contacts"),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args listArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				page, _, err := client.Contacts.List(ctx, args.toListOptions())
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "contacts_get",
			Description: "Get a single Mautic contact by numeric ID.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			InputSchema: json.RawMessage(idInputSchema),
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Mautic contact"),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args idArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				contact, _, err := client.Contacts.Get(ctx, args.ID)
				if err != nil {
					return nil, err
				}
				return contact, nil
			},
		},
		{
			Name:        "segments_list",
			Description: "List Mautic segments (contact lists) with optional search and pagination.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			InputSchema: json.RawMessage(listInputSchema),
			Annotations: sdkmcp.ReadOnlyAnnotations("List Mautic segments"),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args listArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				page, _, err := client.Segments.List(ctx, args.toListOptions())
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "campaigns_list",
			Description: "List Mautic marketing campaigns with optional search and pagination.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			InputSchema: json.RawMessage(listInputSchema),
			Annotations: sdkmcp.ReadOnlyAnnotations("List Mautic campaigns"),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args listArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				page, _, err := client.Campaigns.List(ctx, args.toListOptions())
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "emails_list",
			Description: "List Mautic emails with optional search and pagination.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			InputSchema: json.RawMessage(listInputSchema),
			Annotations: sdkmcp.ReadOnlyAnnotations("List Mautic emails"),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args listArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				page, _, err := client.Emails.List(ctx, args.toListOptions())
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "forms_list",
			Description: "List Mautic forms with optional search and pagination.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			InputSchema: json.RawMessage(listInputSchema),
			Annotations: sdkmcp.ReadOnlyAnnotations("List Mautic forms"),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args listArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				page, _, err := client.Forms.List(ctx, args.toListOptions())
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
		{
			Name:        "tags_list",
			Description: "List Mautic tags with optional search and pagination.",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			InputSchema: json.RawMessage(listInputSchema),
			Annotations: sdkmcp.ReadOnlyAnnotations("List Mautic tags"),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args listArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				page, _, err := client.Tags.List(ctx, args.toListOptions())
				if err != nil {
					return nil, err
				}
				return page, nil
			},
		},
	}

	if !cfg.enableWriteTools {
		return tools
	}

	writeTools := []sdkmcp.Tool{
		{
			Name:        "contacts_create",
			Description: "Create a new Mautic contact.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			InputSchema: json.RawMessage(`{
  "type": "object",
  "properties": {
    "firstname": {"type": "string"},
    "lastname": {"type": "string"},
    "email": {"type": "string"},
    "phone": {"type": "string"},
    "mobile": {"type": "string"},
    "company": {"type": "string"},
    "position": {"type": "string"},
    "tags": {"type": "array", "items": {"type": "string"}},
    "custom_fields": {"type": "object"}
  }
}`),
			Annotations: sdkmcp.WriteAnnotations("Create Mautic contact", false),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args contactWriteArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				in := mautic.ContactInput{
					FirstName:    args.FirstName,
					LastName:     args.LastName,
					Email:        args.Email,
					Phone:        args.Phone,
					Mobile:       args.Mobile,
					Company:      args.Company,
					Position:     args.Position,
					Tags:         args.Tags,
					CustomFields: args.CustomFields,
				}
				contact, _, err := client.Contacts.Create(ctx, in)
				if err != nil {
					return nil, err
				}
				return contact, nil
			},
		},
		{
			Name:        "contacts_update",
			Description: "Partially update an existing Mautic contact by ID (PATCH).",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			InputSchema: json.RawMessage(`{
  "type": "object",
  "required": ["id"],
  "properties": {
    "id": {"type": "integer", "minimum": 1},
    "firstname": {"type": "string"},
    "lastname": {"type": "string"},
    "email": {"type": "string"},
    "phone": {"type": "string"},
    "mobile": {"type": "string"},
    "company": {"type": "string"},
    "position": {"type": "string"},
    "tags": {"type": "array", "items": {"type": "string"}},
    "custom_fields": {"type": "object"}
  }
}`),
			Annotations: sdkmcp.WriteAnnotations("Update Mautic contact", true),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args contactUpdateArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				in := mautic.ContactInput{
					FirstName:    args.FirstName,
					LastName:     args.LastName,
					Email:        args.Email,
					Phone:        args.Phone,
					Mobile:       args.Mobile,
					Company:      args.Company,
					Position:     args.Position,
					Tags:         args.Tags,
					CustomFields: args.CustomFields,
				}
				contact, _, err := client.Contacts.Update(ctx, args.ID, in)
				if err != nil {
					return nil, err
				}
				return contact, nil
			},
		},
		{
			Name:        "segments_add_contact",
			Description: "Add a Mautic contact to a segment.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			InputSchema: json.RawMessage(`{
  "type": "object",
  "required": ["segment_id", "contact_id"],
  "properties": {
    "segment_id": {"type": "integer", "minimum": 1},
    "contact_id": {"type": "integer", "minimum": 1}
  }
}`),
			Annotations: sdkmcp.WriteAnnotations("Add contact to Mautic segment", true),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args segmentContactArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				res, _, err := client.Segments.AddContact(ctx, args.SegmentID, args.ContactID)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "segments_remove_contact",
			Description: "Remove a Mautic contact from a segment.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			InputSchema: json.RawMessage(`{
  "type": "object",
  "required": ["segment_id", "contact_id"],
  "properties": {
    "segment_id": {"type": "integer", "minimum": 1},
    "contact_id": {"type": "integer", "minimum": 1}
  }
}`),
			Annotations: sdkmcp.WriteAnnotations("Remove contact from Mautic segment", true),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args segmentContactArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				res, _, err := client.Segments.RemoveContact(ctx, args.SegmentID, args.ContactID)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "campaigns_add_contact",
			Description: "Add a Mautic contact to a campaign.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			InputSchema: json.RawMessage(`{
  "type": "object",
  "required": ["campaign_id", "contact_id"],
  "properties": {
    "campaign_id": {"type": "integer", "minimum": 1},
    "contact_id": {"type": "integer", "minimum": 1}
  }
}`),
			Annotations: sdkmcp.WriteAnnotations("Add contact to Mautic campaign", true),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args campaignContactArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				res, _, err := client.Campaigns.AddContact(ctx, args.CampaignID, args.ContactID)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "tags_create",
			Description: "Create a new Mautic tag.",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			InputSchema: json.RawMessage(`{
  "type": "object",
  "required": ["tag"],
  "properties": {
    "tag": {"type": "string", "minLength": 1},
    "description": {"type": "string"}
  }
}`),
			Annotations: sdkmcp.WriteAnnotations("Create Mautic tag", false),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var args tagCreateArgs
				if err := call.Decode(&args); err != nil {
					return nil, err
				}
				tagName := strings.TrimSpace(args.Tag)
				if tagName == "" {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						"tag must not be empty",
						"Provide a non-empty tag name.",
					)
				}
				tag, _, err := client.Tags.Create(ctx, mautic.TagInput{
					Tag:         &tagName,
					Description: args.Description,
				})
				if err != nil {
					return nil, err
				}
				return tag, nil
			},
		},
	}

	return append(tools, writeTools...)
}

var _ = fmt.Sprintf
