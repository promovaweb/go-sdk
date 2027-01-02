package brevomcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	brevo "github.com/promovaweb/go-sdk/connectors/brevo"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the Brevo MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the Brevo MCP server and tool registration.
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

// Module builds an sdkmcp.Module exposing the Brevo MCP tools backed by client.
// When WithEnableWriteTools(true) is not passed, only read-only tools are
// included in the module.
func Module(client *brevo.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "brevo",
		Description: "Brevo account, contacts, lists, folders, templates, email campaigns, senders, and transactional emails.",
		Tools:       tools,
	}
}

// RegisterTools registers the Brevo MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *brevo.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("brevomcp: server must not be nil")
	}
	if client == nil {
		return errors.New("brevomcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("brevomcp: underlying MCP server must not be nil")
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
				toolErr := translateBrevoError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Brevo request failed.", "Check arguments and try again.")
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

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the Brevo MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *brevo.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("brevomcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "brevo-mcp",
			Version: brevo.Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateBrevoError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateBrevoError maps Brevo SDK errors into safe, actionable *sdkmcp.ToolError
// values without leaking API keys or sensitive headers.
func translateBrevoError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var apiErr *brevo.APIError
	if errors.As(err, &apiErr) {
		switch {
		case errors.Is(err, brevo.ErrUnauthorized):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"Brevo rejected the API credentials (HTTP 401).",
				"Verify that BREVO_API_KEY is valid and active in your Brevo account.",
			)
		case errors.Is(err, brevo.ErrPaymentRequired):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				"Brevo rejected the request due to plan or credit limits (HTTP 402).",
				"Check your Brevo plan limits and available credits.",
			)
		case errors.Is(err, brevo.ErrForbidden):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"Brevo refused access to this resource (HTTP 403).",
				"Verify the permissions and IP allowlist configured for the Brevo API key.",
			)
		case errors.Is(err, brevo.ErrNotFound):
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested Brevo resource was not found (HTTP 404).",
				"Check the resource identifier and try again.",
			)
		case errors.Is(err, brevo.ErrRateLimited):
			te := sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				"Brevo rate limit reached (HTTP 429).",
				"Wait briefly and retry the request.",
			)
			te.Retryable = true
			return te
		case errors.Is(err, brevo.ErrBadRequest), errors.Is(err, brevo.ErrConflict), errors.Is(err, brevo.ErrUnprocessableEntity):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Brevo rejected the request (HTTP %d).", apiErr.StatusCode),
				"Verify the tool arguments and resource state before retrying.",
			)
		default:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("Brevo returned an upstream error (HTTP %d).", apiErr.StatusCode),
				"Retry later or inspect the Brevo service status.",
			)
			te.Retryable = apiErr.StatusCode >= 500
			return te
		}
	}
	return nil
}

func readTools(client *brevo.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "get_account",
			Description: "Get Brevo account details, plan information, and relay configuration.",
			Group:       "account",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Brevo account details"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, _, err := client.Account.Get(ctx)
				if err != nil {
					return nil, err
				}
				return acc, nil
			},
		},
		{
			Name:        "list_contacts",
			Description: "List Brevo contacts with optional pagination, sort, and date filters.",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Brevo contacts"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 1000, "description": "Maximum number of contacts to return."},
					"offset": {"type": "integer", "minimum": 0, "description": "Index of the first contact in the page."},
					"modified_since": {"type": "string", "description": "Filter contacts modified after this UTC date-time."},
					"created_since": {"type": "string", "description": "Filter contacts created after this UTC date-time."},
					"sort": {"type": "string", "enum": ["asc", "desc"], "description": "Sort order by creation date."},
					"segment_id": {"type": "integer", "description": "Filter contacts belonging to a segment ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit         *int64 `json:"limit"`
					Offset        *int64 `json:"offset"`
					ModifiedSince string `json:"modified_since"`
					CreatedSince  string `json:"created_since"`
					Sort          string `json:"sort"`
					SegmentID     *int64 `json:"segment_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_contacts.", "Provide valid JSON fields.")
				}
				res, _, err := client.Contacts.List(ctx, &brevo.ContactsListOptions{
					Limit:         in.Limit,
					Offset:        in.Offset,
					ModifiedSince: in.ModifiedSince,
					CreatedSince:  in.CreatedSince,
					Sort:          in.Sort,
					SegmentID:     in.SegmentID,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "get_contact",
			Description: "Get a single Brevo contact by email, numeric ID, ext_id, or phone identifier.",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Brevo contact"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["identifier"],
				"properties": {
					"identifier": {"type": "string", "description": "Contact email, numeric ID, ext_id, or phone number."},
					"identifier_type": {"type": "string", "enum": ["email_id", "contact_id", "ext_id", "phone_id", "whatsapp_id", "landline_number_id"], "description": "Optional identifier type."},
					"start_date": {"type": "string", "description": "Optional start date for contact statistics."},
					"end_date": {"type": "string", "description": "Optional end date for contact statistics."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Identifier     string `json:"identifier"`
					IdentifierType string `json:"identifier_type"`
					StartDate      string `json:"start_date"`
					EndDate        string `json:"end_date"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Identifier) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "identifier is required.", "Pass a non-empty contact email, ID, or ext_id.")
				}
				id := brevo.ContactIdentifier{
					Value: strings.TrimSpace(in.Identifier),
					Type:  brevo.ContactIdentifierType(strings.TrimSpace(in.IdentifierType)),
				}
				var opts *brevo.ContactsGetOptions
				if in.StartDate != "" || in.EndDate != "" {
					opts = &brevo.ContactsGetOptions{
						StartDate: in.StartDate,
						EndDate:   in.EndDate,
					}
				}
				contact, _, err := client.Contacts.Get(ctx, id, opts)
				if err != nil {
					return nil, err
				}
				return contact, nil
			},
		},
		{
			Name:        "list_lists",
			Description: "List Brevo contact lists with optional pagination and sort order.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Brevo contact lists"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 50, "description": "Maximum number of lists to return."},
					"offset": {"type": "integer", "minimum": 0, "description": "Index of the first list in the page."},
					"sort": {"type": "string", "enum": ["asc", "desc"], "description": "Sort order."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit  *int64 `json:"limit"`
					Offset *int64 `json:"offset"`
					Sort   string `json:"sort"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_lists.", "Provide valid JSON fields.")
				}
				res, _, err := client.Contacts.ListLists(ctx, &brevo.ContactsListListsOptions{
					Limit:  in.Limit,
					Offset: in.Offset,
					Sort:   in.Sort,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "get_list",
			Description: "Get details and subscriber counts for a single Brevo contact list by ID.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Brevo contact list"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["list_id"],
				"properties": {
					"list_id": {"type": "integer", "minimum": 1, "description": "Numeric Brevo list ID."},
					"start_date": {"type": "string", "description": "Optional start date for list campaign stats."},
					"end_date": {"type": "string", "description": "Optional end date for list campaign stats."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ListID    int64  `json:"list_id"`
					StartDate string `json:"start_date"`
					EndDate   string `json:"end_date"`
				}
				if err := call.Decode(&in); err != nil || in.ListID <= 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "list_id must be a positive integer.", "Pass a valid positive list_id.")
				}
				var opts *brevo.ContactsGetListOptions
				if in.StartDate != "" || in.EndDate != "" {
					opts = &brevo.ContactsGetListOptions{
						StartDate: in.StartDate,
						EndDate:   in.EndDate,
					}
				}
				res, _, err := client.Contacts.GetList(ctx, in.ListID, opts)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "list_folders",
			Description: "List Brevo contact folders with optional pagination and sort order.",
			Group:       "folders",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Brevo folders"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 50, "description": "Maximum number of folders to return."},
					"offset": {"type": "integer", "minimum": 0, "description": "Index of the first folder in the page."},
					"sort": {"type": "string", "enum": ["asc", "desc"], "description": "Sort order."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit  *int64 `json:"limit"`
					Offset *int64 `json:"offset"`
					Sort   string `json:"sort"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_folders.", "Provide valid JSON fields.")
				}
				res, _, err := client.Contacts.ListFolders(ctx, &brevo.ContactsListFoldersOptions{
					Limit:  in.Limit,
					Offset: in.Offset,
					Sort:   in.Sort,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "list_templates",
			Description: "List Brevo transactional email templates with optional status and pagination filters.",
			Group:       "templates",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Brevo email templates"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"template_status": {"type": "boolean", "description": "Filter by active (true) or inactive (false) status."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 1000, "description": "Maximum number of templates to return."},
					"offset": {"type": "integer", "minimum": 0, "description": "Index of the first template in the page."},
					"sort": {"type": "string", "enum": ["asc", "desc"], "description": "Sort order."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TemplateStatus *bool  `json:"template_status"`
					Limit          *int64 `json:"limit"`
					Offset         *int64 `json:"offset"`
					Sort           string `json:"sort"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_templates.", "Provide valid JSON fields.")
				}
				res, _, err := client.TransactionalEmails.ListTemplates(ctx, &brevo.EmailListTemplatesOptions{
					TemplateStatus: in.TemplateStatus,
					Limit:          in.Limit,
					Offset:         in.Offset,
					Sort:           in.Sort,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "get_template",
			Description: "Get a single Brevo transactional email template by ID.",
			Group:       "templates",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Brevo email template"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["template_id"],
				"properties": {
					"template_id": {"type": "string", "description": "Template ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					TemplateID string `json:"template_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.TemplateID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "template_id is required.", "Pass a non-empty template_id.")
				}
				tpl, _, err := client.TransactionalEmails.GetTemplate(ctx, strings.TrimSpace(in.TemplateID))
				if err != nil {
					return nil, err
				}
				return tpl, nil
			},
		},
		{
			Name:        "list_email_campaigns",
			Description: "List Brevo email marketing campaigns with optional type, status, date, and pagination filters.",
			Group:       "campaigns",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Brevo email campaigns"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"type": {"type": "string", "description": "Campaign type (e.g. classic, trigger)."},
					"status": {"type": "string", "description": "Campaign status (e.g. draft, sent, archive, queued, suspended, in_process)."},
					"statistics": {"type": "string", "description": "Statistics scope (e.g. globalStats, linksStats, statsByDomain)."},
					"start_date": {"type": "string", "description": "Filter campaigns modified after this UTC date-time."},
					"end_date": {"type": "string", "description": "Filter campaigns modified before this UTC date-time."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 1000, "description": "Maximum number of campaigns to return."},
					"offset": {"type": "integer", "minimum": 0, "description": "Index of the first campaign in the page."},
					"sort": {"type": "string", "enum": ["asc", "desc"], "description": "Sort order."},
					"exclude_html_content": {"type": "boolean", "description": "Omit HTML content from campaign items."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Type               string `json:"type"`
					Status             string `json:"status"`
					Statistics         string `json:"statistics"`
					StartDate          string `json:"start_date"`
					EndDate            string `json:"end_date"`
					Limit              *int64 `json:"limit"`
					Offset             *int64 `json:"offset"`
					Sort               string `json:"sort"`
					ExcludeHTMLContent *bool  `json:"exclude_html_content"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_email_campaigns.", "Provide valid JSON fields.")
				}
				res, _, err := client.EmailCampaigns.List(ctx, &brevo.EmailCampaignListOptions{
					Type:               in.Type,
					Status:             in.Status,
					Statistics:         in.Statistics,
					StartDate:          in.StartDate,
					EndDate:            in.EndDate,
					Limit:              in.Limit,
					Offset:             in.Offset,
					Sort:               in.Sort,
					ExcludeHTMLContent: in.ExcludeHTMLContent,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "get_email_campaign",
			Description: "Get details and optional statistics for a single Brevo email campaign by ID.",
			Group:       "campaigns",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Brevo email campaign"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["campaign_id"],
				"properties": {
					"campaign_id": {"type": "integer", "minimum": 1, "description": "Numeric Brevo email campaign ID."},
					"statistics": {"type": "string", "description": "Statistics scope (e.g. globalStats, linksStats, statsByDomain)."},
					"exclude_html_content": {"type": "boolean", "description": "Omit HTML content from the response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					CampaignID         int64  `json:"campaign_id"`
					Statistics         string `json:"statistics"`
					ExcludeHTMLContent *bool  `json:"exclude_html_content"`
				}
				if err := call.Decode(&in); err != nil || in.CampaignID <= 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "campaign_id must be a positive integer.", "Pass a valid positive campaign_id.")
				}
				var opts *brevo.EmailCampaignGetOptions
				if in.Statistics != "" || in.ExcludeHTMLContent != nil {
					opts = &brevo.EmailCampaignGetOptions{
						Statistics:         in.Statistics,
						ExcludeHTMLContent: in.ExcludeHTMLContent,
					}
				}
				res, _, err := client.EmailCampaigns.Get(ctx, in.CampaignID, opts)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "list_senders",
			Description: "List verified email senders configured in the Brevo account.",
			Group:       "senders",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Brevo email senders"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"ip": {"type": "string", "description": "Filter senders by dedicated IP address."},
					"domain": {"type": "string", "description": "Filter senders by domain name."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					IP     string `json:"ip"`
					Domain string `json:"domain"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_senders.", "Provide valid JSON fields.")
				}
				res, _, err := client.Senders.List(ctx, &brevo.SendersListOptions{
					IP:     in.IP,
					Domain: in.Domain,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
	}
}

func writeTools(client *brevo.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "create_contact",
			Description: "Create a new contact in Brevo (optionally updating an existing contact when update_enabled is true).",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Brevo contact", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"email": {"type": "string", "description": "Contact email address."},
					"ext_id": {"type": "string", "description": "External contact identifier."},
					"attributes": {"type": "object", "description": "Map of Brevo contact attribute names to values."},
					"list_ids": {"type": "array", "items": {"type": "integer"}, "description": "List IDs to add the contact to."},
					"email_blacklisted": {"type": "boolean", "description": "Blacklist the contact for emails."},
					"sms_blacklisted": {"type": "boolean", "description": "Blacklist the contact for SMS."},
					"update_enabled": {"type": "boolean", "description": "Update existing contact if it already exists."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Email            string                     `json:"email"`
					ExtID            string                     `json:"ext_id"`
					Attributes       map[string]json.RawMessage `json:"attributes"`
					ListIDs          []int64                    `json:"list_ids"`
					EmailBlacklisted *bool                      `json:"email_blacklisted"`
					SMSBlacklisted   *bool                      `json:"sms_blacklisted"`
					UpdateEnabled    *bool                      `json:"update_enabled"`
				}
				if err := call.Decode(&in); err != nil || (strings.TrimSpace(in.Email) == "" && strings.TrimSpace(in.ExtID) == "") {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "email or ext_id is required.", "Provide at least email or ext_id.")
				}
				res, _, err := client.Contacts.Create(ctx, brevo.CreateContactParams{
					Email:            strings.TrimSpace(in.Email),
					ExtID:            strings.TrimSpace(in.ExtID),
					Attributes:       in.Attributes,
					ListIDs:          in.ListIDs,
					EmailBlacklisted: in.EmailBlacklisted,
					SMSBlacklisted:   in.SMSBlacklisted,
					UpdateEnabled:    in.UpdateEnabled,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "update_contact",
			Description: "Update an existing Brevo contact's attributes, blacklist flags, or list memberships.",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Update Brevo contact", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["identifier"],
				"properties": {
					"identifier": {"type": "string", "description": "Contact email, numeric ID, ext_id, or phone number."},
					"identifier_type": {"type": "string", "enum": ["email_id", "contact_id", "ext_id", "phone_id", "whatsapp_id", "landline_number_id"], "description": "Optional identifier type."},
					"ext_id": {"type": "string", "description": "Updated external ID."},
					"attributes": {"type": "object", "description": "Contact attributes to update."},
					"list_ids": {"type": "array", "items": {"type": "integer"}, "description": "List IDs to add the contact to."},
					"unlink_list_ids": {"type": "array", "items": {"type": "integer"}, "description": "List IDs to remove the contact from."},
					"email_blacklisted": {"type": "boolean", "description": "Blacklist or allow the contact for emails."},
					"sms_blacklisted": {"type": "boolean", "description": "Blacklist or allow the contact for SMS."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Identifier       string                     `json:"identifier"`
					IdentifierType   string                     `json:"identifier_type"`
					ExtID            string                     `json:"ext_id"`
					Attributes       map[string]json.RawMessage `json:"attributes"`
					ListIDs          []int64                    `json:"list_ids"`
					UnlinkListIDs    []int64                    `json:"unlink_list_ids"`
					EmailBlacklisted *bool                      `json:"email_blacklisted"`
					SMSBlacklisted   *bool                      `json:"sms_blacklisted"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Identifier) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "identifier is required.", "Pass a non-empty contact identifier.")
				}
				id := brevo.ContactIdentifier{
					Value: strings.TrimSpace(in.Identifier),
					Type:  brevo.ContactIdentifierType(strings.TrimSpace(in.IdentifierType)),
				}
				_, err := client.Contacts.Update(ctx, id, brevo.UpdateContactParams{
					ExtID:            strings.TrimSpace(in.ExtID),
					Attributes:       in.Attributes,
					ListIDs:          in.ListIDs,
					UnlinkListIDs:    in.UnlinkListIDs,
					EmailBlacklisted: in.EmailBlacklisted,
					SMSBlacklisted:   in.SMSBlacklisted,
				}, nil)
				if err != nil {
					return nil, err
				}
				return map[string]any{"updated": true, "identifier": id.Value}, nil
			},
		},
		{
			Name:        "add_contacts_to_list",
			Description: "Add existing Brevo contacts (by emails, IDs, or ext_ids) to a contact list.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Add contacts to Brevo list", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["list_id"],
				"properties": {
					"list_id": {"type": "integer", "minimum": 1, "description": "Numeric Brevo list ID."},
					"emails": {"type": "array", "items": {"type": "string"}, "description": "Contact email addresses to add."},
					"ids": {"type": "array", "items": {"type": "integer"}, "description": "Numeric contact IDs to add."},
					"ext_ids": {"type": "array", "items": {"type": "string"}, "description": "External contact IDs to add."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ListID int64    `json:"list_id"`
					Emails []string `json:"emails"`
					IDs    []int64  `json:"ids"`
					ExtIDs []string `json:"ext_ids"`
				}
				if err := call.Decode(&in); err != nil || in.ListID <= 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "list_id must be a positive integer.", "Pass a valid positive list_id.")
				}
				if len(in.Emails) == 0 && len(in.IDs) == 0 && len(in.ExtIDs) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "At least one of emails, ids, or ext_ids is required.", "Provide contacts to add to the list.")
				}
				res, _, err := client.Contacts.AddContactsToList(ctx, in.ListID, brevo.ContactsAddContactsToListParams{
					Emails: in.Emails,
					IDs:    in.IDs,
					ExtIDs: in.ExtIDs,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "remove_contacts_from_list",
			Description: "Remove Brevo contacts (by emails, IDs, or ext_ids) from a contact list.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Remove contacts from Brevo list", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["list_id"],
				"properties": {
					"list_id": {"type": "integer", "minimum": 1, "description": "Numeric Brevo list ID."},
					"emails": {"type": "array", "items": {"type": "string"}, "description": "Contact email addresses to remove."},
					"ids": {"type": "array", "items": {"type": "integer"}, "description": "Numeric contact IDs to remove."},
					"ext_ids": {"type": "array", "items": {"type": "string"}, "description": "External contact IDs to remove."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ListID int64    `json:"list_id"`
					Emails []string `json:"emails"`
					IDs    []int64  `json:"ids"`
					ExtIDs []string `json:"ext_ids"`
				}
				if err := call.Decode(&in); err != nil || in.ListID <= 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "list_id must be a positive integer.", "Pass a valid positive list_id.")
				}
				if len(in.Emails) == 0 && len(in.IDs) == 0 && len(in.ExtIDs) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "At least one of emails, ids, or ext_ids is required.", "Provide contacts to remove from the list.")
				}
				res, _, err := client.Contacts.RemoveContactsFromList(ctx, in.ListID, brevo.ContactsRemoveContactsFromListParams{
					Emails: in.Emails,
					IDs:    in.IDs,
					ExtIDs: in.ExtIDs,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "create_list",
			Description: "Create a new contact list inside a Brevo folder.",
			Group:       "lists",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Brevo contact list", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["name", "folder_id"],
				"properties": {
					"name": {"type": "string", "description": "Name of the new list."},
					"folder_id": {"type": "integer", "minimum": 1, "description": "Parent folder ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Name     string `json:"name"`
					FolderID int64  `json:"folder_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Name) == "" || in.FolderID <= 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "name and positive folder_id are required.", "Pass a non-empty name and positive folder_id.")
				}
				res, _, err := client.Contacts.CreateList(ctx, brevo.ContactsCreateListParams{
					Name:     strings.TrimSpace(in.Name),
					FolderID: in.FolderID,
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "send_transactional_email",
			Description: "Send a transactional email via Brevo using either HTML/text content or a template_id.",
			Group:       "transactional",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Send Brevo transactional email", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["to"],
				"properties": {
					"sender_email": {"type": "string", "description": "Verified sender email address."},
					"sender_name": {"type": "string", "description": "Sender display name."},
					"to": {
						"type": "array",
						"minItems": 1,
						"items": {
							"type": "object",
							"required": ["email"],
							"properties": {
								"email": {"type": "string"},
								"name": {"type": "string"}
							}
						},
						"description": "List of recipients."
					},
					"subject": {"type": "string", "description": "Email subject line."},
					"html_content": {"type": "string", "description": "HTML body content."},
					"text_content": {"type": "string", "description": "Plain text body content."},
					"template_id": {"type": "integer", "minimum": 1, "description": "Transactional email template ID."},
					"params": {"type": "object", "description": "Template substitution parameters."},
					"tags": {"type": "array", "items": {"type": "string"}, "description": "Tags to categorize the email."},
					"idempotency_key": {"type": "string", "description": "Optional idempotency key for safe retries."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SenderEmail    string                 `json:"sender_email"`
					SenderName     string                 `json:"sender_name"`
					To             []brevo.EmailRecipient `json:"to"`
					Subject        string                 `json:"subject"`
					HTMLContent    string                 `json:"html_content"`
					TextContent    string                 `json:"text_content"`
					TemplateID     *int64                 `json:"template_id"`
					Params         map[string]any         `json:"params"`
					Tags           []string               `json:"tags"`
					IdempotencyKey string                 `json:"idempotency_key"`
				}
				if err := call.Decode(&in); err != nil || len(in.To) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "to must contain at least one recipient.", "Pass a non-empty to array with recipient email addresses.")
				}
				req := brevo.SendEmailParams{
					IdempotencyKey: strings.TrimSpace(in.IdempotencyKey),
					To:             in.To,
					Subject:        in.Subject,
					HTMLContent:    in.HTMLContent,
					TextContent:    in.TextContent,
					TemplateID:     in.TemplateID,
					Params:         in.Params,
					Tags:           in.Tags,
				}
				if strings.TrimSpace(in.SenderEmail) != "" || strings.TrimSpace(in.SenderName) != "" {
					req.Sender = &brevo.EmailSender{
						Email: strings.TrimSpace(in.SenderEmail),
						Name:  strings.TrimSpace(in.SenderName),
					}
				}
				res, _, err := client.TransactionalEmails.Send(ctx, req)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
	}
}
