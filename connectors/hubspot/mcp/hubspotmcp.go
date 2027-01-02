package hubspotmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	hubspot "github.com/promovaweb/go-sdk/connectors/hubspot"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the HubSpot MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the HubSpot MCP server and tool registration.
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

// Module builds an sdkmcp.Module exposing the HubSpot MCP tools backed by client.
// When WithEnableWriteTools(true) is not passed, only read-only tools are
// included in the module.
func Module(client *hubspot.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "hubspot",
		Description: "HubSpot CRM contacts, companies, deals, pipelines, owners, properties, and associations.",
		Tools:       tools,
	}
}

// RegisterTools registers the HubSpot MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *hubspot.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("hubspotmcp: server must not be nil")
	}
	if client == nil {
		return errors.New("hubspotmcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("hubspotmcp: underlying MCP server must not be nil")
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
				toolErr := translateHubSpotError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "HubSpot request failed.", "Check arguments and try again.")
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

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the HubSpot MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *hubspot.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("hubspotmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "hubspot-mcp",
			Version: hubspot.Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateHubSpotError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateHubSpotError maps HubSpot SDK errors into safe, actionable
// *sdkmcp.ToolError values without leaking access tokens or sensitive headers.
func translateHubSpotError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var apiErr *hubspot.APIError
	if errors.As(err, &apiErr) {
		switch {
		case errors.Is(err, hubspot.ErrUnauthorized):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"HubSpot rejected the API credentials (HTTP 401).",
				"Verify that HUBSPOT_ACCESS_TOKEN is valid and has not expired.",
			)
		case errors.Is(err, hubspot.ErrForbidden):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"HubSpot refused access to this resource (HTTP 403).",
				"Verify the Private App or OAuth scopes configured for this HubSpot portal.",
			)
		case errors.Is(err, hubspot.ErrNotFound):
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested HubSpot resource was not found (HTTP 404).",
				"Check the object type and record ID and try again.",
			)
		case errors.Is(err, hubspot.ErrRateLimited):
			te := sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				"HubSpot rate limit reached (HTTP 429).",
				"Wait briefly and retry the request.",
			)
			te.Retryable = true
			return te
		case errors.Is(err, hubspot.ErrBadRequest), errors.Is(err, hubspot.ErrConflict):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("HubSpot rejected the request (HTTP %d).", apiErr.StatusCode),
				"Verify the tool arguments, property names, and record state before retrying.",
			)
		default:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("HubSpot returned an upstream error (HTTP %d).", apiErr.StatusCode),
				"Retry later or inspect HubSpot API status.",
			)
			te.Retryable = apiErr.StatusCode >= 500
			return te
		}
	}
	return nil
}

func objectListSchema() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"limit": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Maximum number of records per page."},
			"after": {"type": "string", "description": "Pagination cursor from a previous response."},
			"properties": {"type": "array", "items": {"type": "string"}, "description": "CRM property names to include."},
			"associations": {"type": "array", "items": {"type": "string"}, "description": "Associated object types to include."},
			"archived": {"type": "boolean", "description": "Return only archived records when true."}
		}
	}`)
}

func objectGetSchema(idField, idDesc string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{
		"type": "object",
		"required": [%q],
		"properties": {
			%q: {"type": "string", "description": %q},
			"id_property": {"type": "string", "description": "Optional unique property name (e.g. email) instead of numeric ID."},
			"properties": {"type": "array", "items": {"type": "string"}, "description": "CRM property names to include."},
			"associations": {"type": "array", "items": {"type": "string"}, "description": "Associated object types to include."},
			"archived": {"type": "boolean", "description": "Return the record even if archived."}
		}
	}`, idField, idField, idDesc))
}

func listObjectPage(ctx context.Context, svc *hubspot.ObjectTypeService, call sdkmcp.ToolCall, toolName string) (any, error) {
	var in struct {
		Limit        int      `json:"limit"`
		After        string   `json:"after"`
		Properties   []string `json:"properties"`
		Associations []string `json:"associations"`
		Archived     bool     `json:"archived"`
	}
	if err := call.Decode(&in); err != nil {
		return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, fmt.Sprintf("Invalid arguments for %s.", toolName), "Provide valid JSON fields.")
	}
	page, _, err := svc.List(ctx, hubspot.ObjectListParams{
		Limit:        in.Limit,
		After:        in.After,
		Properties:   in.Properties,
		Associations: in.Associations,
		Archived:     in.Archived,
	})
	if err != nil {
		return nil, err
	}
	next := page.NextCursor()
	return sdkmcp.ListResult[hubspot.Object]{
		Items:      page.Results,
		HasMore:    next != "",
		NextCursor: next,
	}, nil
}

func readTools(client *hubspot.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_contacts",
			Description: "List HubSpot CRM contacts with optional properties, associations, and cursor pagination.",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List HubSpot contacts"),
			InputSchema: objectListSchema(),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				return listObjectPage(ctx, client.Contacts, call, "list_contacts")
			},
		},
		{
			Name:        "get_contact",
			Description: "Get a single HubSpot CRM contact by ID or unique property.",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get HubSpot contact"),
			InputSchema: objectGetSchema("contact_id", "Contact ID or unique property value."),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ContactID    string   `json:"contact_id"`
					IDProperty   string   `json:"id_property"`
					Properties   []string `json:"properties"`
					Associations []string `json:"associations"`
					Archived     bool     `json:"archived"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ContactID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "contact_id is required.", "Pass a non-empty contact_id.")
				}
				obj, _, err := client.Contacts.Get(ctx, strings.TrimSpace(in.ContactID), hubspot.ObjectGetParams{
					IDProperty:   strings.TrimSpace(in.IDProperty),
					Properties:   in.Properties,
					Associations: in.Associations,
					Archived:     in.Archived,
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "list_companies",
			Description: "List HubSpot CRM companies with optional properties, associations, and cursor pagination.",
			Group:       "companies",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List HubSpot companies"),
			InputSchema: objectListSchema(),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				return listObjectPage(ctx, client.Companies, call, "list_companies")
			},
		},
		{
			Name:        "get_company",
			Description: "Get a single HubSpot CRM company by ID or unique property.",
			Group:       "companies",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get HubSpot company"),
			InputSchema: objectGetSchema("company_id", "Company ID or unique property value."),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					CompanyID    string   `json:"company_id"`
					IDProperty   string   `json:"id_property"`
					Properties   []string `json:"properties"`
					Associations []string `json:"associations"`
					Archived     bool     `json:"archived"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.CompanyID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "company_id is required.", "Pass a non-empty company_id.")
				}
				obj, _, err := client.Companies.Get(ctx, strings.TrimSpace(in.CompanyID), hubspot.ObjectGetParams{
					IDProperty:   strings.TrimSpace(in.IDProperty),
					Properties:   in.Properties,
					Associations: in.Associations,
					Archived:     in.Archived,
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "list_deals",
			Description: "List HubSpot CRM deals with optional properties, associations, and cursor pagination.",
			Group:       "deals",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List HubSpot deals"),
			InputSchema: objectListSchema(),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				return listObjectPage(ctx, client.Deals, call, "list_deals")
			},
		},
		{
			Name:        "get_deal",
			Description: "Get a single HubSpot CRM deal by ID or unique property.",
			Group:       "deals",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get HubSpot deal"),
			InputSchema: objectGetSchema("deal_id", "Deal ID or unique property value."),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					DealID       string   `json:"deal_id"`
					IDProperty   string   `json:"id_property"`
					Properties   []string `json:"properties"`
					Associations []string `json:"associations"`
					Archived     bool     `json:"archived"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.DealID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "deal_id is required.", "Pass a non-empty deal_id.")
				}
				obj, _, err := client.Deals.Get(ctx, strings.TrimSpace(in.DealID), hubspot.ObjectGetParams{
					IDProperty:   strings.TrimSpace(in.IDProperty),
					Properties:   in.Properties,
					Associations: in.Associations,
					Archived:     in.Archived,
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "list_pipelines",
			Description: "List HubSpot CRM pipelines and stages for an object type (such as deals or tickets).",
			Group:       "pipelines",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List HubSpot pipelines"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["object_type"],
				"properties": {
					"object_type": {"type": "string", "description": "CRM object type (e.g. deals, tickets)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ObjectType string `json:"object_type"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ObjectType) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "object_type is required.", "Pass a non-empty object_type such as deals or tickets.")
				}
				items, _, err := client.Pipelines.List(ctx, strings.TrimSpace(in.ObjectType))
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[hubspot.Pipeline]{
					Items: items,
				}, nil
			},
		},
		{
			Name:        "list_owners",
			Description: "List HubSpot CRM owners with optional email filter and cursor pagination.",
			Group:       "owners",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List HubSpot owners"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"email": {"type": "string", "description": "Filter owners by exact email address."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 500, "description": "Maximum number of owners per page."},
					"after": {"type": "string", "description": "Pagination cursor from a previous response."},
					"archived": {"type": "boolean", "description": "Return only archived owners when true."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Email    string `json:"email"`
					Limit    int    `json:"limit"`
					After    string `json:"after"`
					Archived bool   `json:"archived"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_owners.", "Provide valid JSON fields.")
				}
				page, _, err := client.Owners.List(ctx, hubspot.OwnerListParams{
					Email:    strings.TrimSpace(in.Email),
					Limit:    in.Limit,
					After:    in.After,
					Archived: in.Archived,
				})
				if err != nil {
					return nil, err
				}
				next := page.NextCursor()
				return sdkmcp.ListResult[hubspot.Owner]{
					Items:      page.Results,
					HasMore:    next != "",
					NextCursor: next,
				}, nil
			},
		},
		{
			Name:        "list_properties",
			Description: "List HubSpot CRM property schema definitions for an object type.",
			Group:       "properties",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List HubSpot properties"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["object_type"],
				"properties": {
					"object_type": {"type": "string", "description": "CRM object type (e.g. contacts, companies, deals)."},
					"archived": {"type": "boolean", "description": "Return only archived properties when true."},
					"locale": {"type": "string", "description": "Optional locale for translated labels."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ObjectType string `json:"object_type"`
					Archived   bool   `json:"archived"`
					Locale     string `json:"locale"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ObjectType) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "object_type is required.", "Pass a non-empty object_type such as contacts, companies, or deals.")
				}
				items, _, err := client.Properties.List(ctx, strings.TrimSpace(in.ObjectType), hubspot.PropertyListParams{
					Archived: in.Archived,
					Locale:   strings.TrimSpace(in.Locale),
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[hubspot.Property]{
					Items: items,
				}, nil
			},
		},
		{
			Name:        "list_associations",
			Description: "List HubSpot CRM associations from one record to a target object type.",
			Group:       "associations",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List HubSpot associations"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["object_type", "object_id", "to_object_type"],
				"properties": {
					"object_type": {"type": "string", "description": "Source CRM object type (e.g. contacts)."},
					"object_id": {"type": "string", "description": "Source CRM record ID."},
					"to_object_type": {"type": "string", "description": "Target CRM object type (e.g. companies, deals)."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 500, "description": "Maximum number of associations per page."},
					"after": {"type": "string", "description": "Pagination cursor from a previous response."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ObjectType   string `json:"object_type"`
					ObjectID     string `json:"object_id"`
					ToObjectType string `json:"to_object_type"`
					Limit        int    `json:"limit"`
					After        string `json:"after"`
				}
				if err := call.Decode(&in); err != nil ||
					strings.TrimSpace(in.ObjectType) == "" ||
					strings.TrimSpace(in.ObjectID) == "" ||
					strings.TrimSpace(in.ToObjectType) == "" {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						"object_type, object_id, and to_object_type are required.",
						"Pass non-empty object_type, object_id, and to_object_type.",
					)
				}
				page, _, err := client.Associations.List(
					ctx,
					strings.TrimSpace(in.ObjectType),
					strings.TrimSpace(in.ObjectID),
					strings.TrimSpace(in.ToObjectType),
					hubspot.ListOptions{Limit: in.Limit, After: in.After},
				)
				if err != nil {
					return nil, err
				}
				next := page.NextCursor()
				return sdkmcp.ListResult[hubspot.AssociationTarget]{
					Items:      page.Results,
					HasMore:    next != "",
					NextCursor: next,
				}, nil
			},
		},
	}
}

func writeTools(client *hubspot.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "create_contact",
			Description: "Create a new HubSpot CRM contact with the supplied properties.",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create HubSpot contact", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["properties"],
				"properties": {
					"properties": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Contact properties map (e.g. email, firstname, lastname)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Properties map[string]string `json:"properties"`
				}
				if err := call.Decode(&in); err != nil || len(in.Properties) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "properties is required.", "Pass a non-empty properties object.")
				}
				obj, _, err := client.Contacts.Create(ctx, hubspot.CreateObjectParams{
					Properties: hubspot.NewProperties(in.Properties),
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "update_contact",
			Description: "Update properties on an existing HubSpot CRM contact.",
			Group:       "contacts",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Update HubSpot contact", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["contact_id", "properties"],
				"properties": {
					"contact_id": {"type": "string", "description": "Contact ID or unique property value."},
					"id_property": {"type": "string", "description": "Optional unique property name (e.g. email) instead of numeric ID."},
					"properties": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Contact properties to update."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ContactID  string            `json:"contact_id"`
					IDProperty string            `json:"id_property"`
					Properties map[string]string `json:"properties"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ContactID) == "" || len(in.Properties) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "contact_id and properties are required.", "Pass a non-empty contact_id and properties object.")
				}
				obj, _, err := client.Contacts.Update(ctx, strings.TrimSpace(in.ContactID), hubspot.UpdateObjectParams{
					IDProperty: strings.TrimSpace(in.IDProperty),
					Properties: hubspot.NewProperties(in.Properties),
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "create_company",
			Description: "Create a new HubSpot CRM company with the supplied properties.",
			Group:       "companies",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create HubSpot company", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["properties"],
				"properties": {
					"properties": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Company properties map (e.g. name, domain)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Properties map[string]string `json:"properties"`
				}
				if err := call.Decode(&in); err != nil || len(in.Properties) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "properties is required.", "Pass a non-empty properties object.")
				}
				obj, _, err := client.Companies.Create(ctx, hubspot.CreateObjectParams{
					Properties: hubspot.NewProperties(in.Properties),
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "create_deal",
			Description: "Create a new HubSpot CRM deal with the supplied properties.",
			Group:       "deals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create HubSpot deal", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["properties"],
				"properties": {
					"properties": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Deal properties map (e.g. dealname, amount, pipeline, dealstage)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Properties map[string]string `json:"properties"`
				}
				if err := call.Decode(&in); err != nil || len(in.Properties) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "properties is required.", "Pass a non-empty properties object.")
				}
				obj, _, err := client.Deals.Create(ctx, hubspot.CreateObjectParams{
					Properties: hubspot.NewProperties(in.Properties),
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "update_deal",
			Description: "Update properties on an existing HubSpot CRM deal.",
			Group:       "deals",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Update HubSpot deal", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["deal_id", "properties"],
				"properties": {
					"deal_id": {"type": "string", "description": "Deal ID or unique property value."},
					"id_property": {"type": "string", "description": "Optional unique property name instead of numeric ID."},
					"properties": {"type": "object", "additionalProperties": {"type": "string"}, "description": "Deal properties to update."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					DealID     string            `json:"deal_id"`
					IDProperty string            `json:"id_property"`
					Properties map[string]string `json:"properties"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.DealID) == "" || len(in.Properties) == 0 {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "deal_id and properties are required.", "Pass a non-empty deal_id and properties object.")
				}
				obj, _, err := client.Deals.Update(ctx, strings.TrimSpace(in.DealID), hubspot.UpdateObjectParams{
					IDProperty: strings.TrimSpace(in.IDProperty),
					Properties: hubspot.NewProperties(in.Properties),
				})
				if err != nil {
					return nil, err
				}
				return obj, nil
			},
		},
		{
			Name:        "create_association",
			Description: "Create a default association between two HubSpot CRM records.",
			Group:       "associations",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create HubSpot association", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["from_object_type", "from_object_id", "to_object_type", "to_object_id"],
				"properties": {
					"from_object_type": {"type": "string", "description": "Source CRM object type (e.g. contacts)."},
					"from_object_id": {"type": "string", "description": "Source CRM record ID."},
					"to_object_type": {"type": "string", "description": "Target CRM object type (e.g. companies, deals)."},
					"to_object_id": {"type": "string", "description": "Target CRM record ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					FromObjectType string `json:"from_object_type"`
					FromObjectID   string `json:"from_object_id"`
					ToObjectType   string `json:"to_object_type"`
					ToObjectID     string `json:"to_object_id"`
				}
				if err := call.Decode(&in); err != nil ||
					strings.TrimSpace(in.FromObjectType) == "" ||
					strings.TrimSpace(in.FromObjectID) == "" ||
					strings.TrimSpace(in.ToObjectType) == "" ||
					strings.TrimSpace(in.ToObjectID) == "" {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						"from_object_type, from_object_id, to_object_type, and to_object_id are required.",
						"Pass non-empty source and target object types and IDs.",
					)
				}
				res, _, err := client.Associations.CreateDefault(
					ctx,
					strings.TrimSpace(in.FromObjectType),
					strings.TrimSpace(in.FromObjectID),
					strings.TrimSpace(in.ToObjectType),
					strings.TrimSpace(in.ToObjectID),
				)
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
	}
}
