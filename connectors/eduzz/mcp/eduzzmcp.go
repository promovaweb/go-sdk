package eduzzmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	eduzz "github.com/promovaweb/go-sdk/connectors/eduzz"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// config holds options for the Eduzz MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the Eduzz MCP server and tool registration.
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

// Module builds an sdkmcp.Module exposing the Eduzz MCP tools backed by client.
// When WithEnableWriteTools(true) is not passed, only read-only tools are
// included in the module.
func Module(client *eduzz.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "eduzz",
		Description: "Eduzz account, sales, customers, subscriptions, invoices, and products.",
		Tools:       tools,
	}
}

// RegisterTools registers the Eduzz MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *eduzz.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("eduzzmcp: server must not be nil")
	}
	if client == nil {
		return errors.New("eduzzmcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("eduzzmcp: underlying MCP server must not be nil")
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
				toolErr := translateEduzzError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Eduzz request failed.", "Check arguments and try again.")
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

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the Eduzz MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *eduzz.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("eduzzmcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "eduzz-mcp",
			Version: eduzz.Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateEduzzError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateEduzzError maps Eduzz SDK errors into safe, actionable *sdkmcp.ToolError
// values without leaking API tokens or sensitive headers.
func translateEduzzError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	var apiErr *eduzz.APIError
	if errors.As(err, &apiErr) {
		switch {
		case errors.Is(err, eduzz.ErrUnauthorized):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"Eduzz rejected the API credentials (HTTP 401).",
				"Verify that your Eduzz bearer token or OAuth2 credentials are valid and not expired.",
			)
		case errors.Is(err, eduzz.ErrForbidden):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"Eduzz refused access to this resource (HTTP 403).",
				"Verify the scopes and account permissions granted to your Eduzz credentials.",
			)
		case errors.Is(err, eduzz.ErrNotFound):
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested Eduzz resource was not found (HTTP 404).",
				"Check the resource identifier and try again.",
			)
		case errors.Is(err, eduzz.ErrRateLimited):
			te := sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				"Eduzz rate limit reached (HTTP 429).",
				"Wait briefly and retry the request.",
			)
			te.Retryable = true
			return te
		case errors.Is(err, eduzz.ErrBadRequest), errors.Is(err, eduzz.ErrConflict), errors.Is(err, eduzz.ErrUnprocessableEntity):
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Eduzz rejected the request (HTTP %d).", apiErr.StatusCode),
				"Verify the tool arguments and resource state before retrying.",
			)
		default:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("Eduzz returned an upstream error (HTTP %d).", apiErr.StatusCode),
				"Retry later or inspect the Eduzz API status.",
			)
			te.Retryable = apiErr.StatusCode >= 500
			return te
		}
	}
	return nil
}

func parseOptionalTime(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, nil
	}
	if t, err := time.Parse(time.RFC3339, trimmed); err == nil {
		return t.UTC(), nil
	}
	if t, err := time.Parse("2006-01-02", trimmed); err == nil {
		return t.UTC(), nil
	}
	return time.Time{}, fmt.Errorf("invalid timestamp %q: expected RFC3339 or YYYY-MM-DD", raw)
}

func nextPageCursor(page, pages int) (bool, string) {
	if page > 0 && pages > 0 && page < pages {
		return true, strconv.Itoa(page + 1)
	}
	return false, ""
}

func readTools(client *eduzz.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "get_account",
			Description: "Get the profile of the currently authenticated Eduzz account user.",
			Group:       "account",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Eduzz account"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {}
			}`),
			Handler: func(ctx context.Context, _ sdkmcp.ToolCall) (any, error) {
				user, _, err := client.Accounts.Me(ctx)
				if err != nil {
					return nil, err
				}
				return user, nil
			},
		},
		{
			Name:        "list_sales",
			Description: "List MyEduzz sales with optional date range, status, product, buyer, and pagination filters.",
			Group:       "sales",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Eduzz sales"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"start_date": {"type": "string", "description": "Inclusive start date (RFC3339 or YYYY-MM-DD)."},
					"end_date": {"type": "string", "description": "Inclusive end date (RFC3339 or YYYY-MM-DD)."},
					"reference_date": {"type": "string", "description": "Timestamp field to filter: dueDate, paidAt, createdAt, or updatedAt."},
					"status": {"type": "string", "description": "Filter by sale status."},
					"product_id": {"type": "integer", "description": "Filter by product ID."},
					"contract_id": {"type": "integer", "description": "Filter by subscription contract ID."},
					"affiliate_id": {"type": "integer", "description": "Filter by affiliate ID."},
					"buyer_email": {"type": "string", "description": "Filter by buyer email."},
					"buyer_document": {"type": "string", "description": "Filter by buyer tax document."},
					"page": {"type": "integer", "minimum": 1, "description": "1-based page number."},
					"items_per_page": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Maximum items per page."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					StartDate     string `json:"start_date"`
					EndDate       string `json:"end_date"`
					ReferenceDate string `json:"reference_date"`
					Status        string `json:"status"`
					ProductID     int64  `json:"product_id"`
					ContractID    int64  `json:"contract_id"`
					AffiliateID   int64  `json:"affiliate_id"`
					BuyerEmail    string `json:"buyer_email"`
					BuyerDocument string `json:"buyer_document"`
					Page          int    `json:"page"`
					ItemsPerPage  int    `json:"items_per_page"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_sales.", "Provide valid JSON fields.")
				}
				startDate, err := parseOptionalTime(in.StartDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for start_date.")
				}
				endDate, err := parseOptionalTime(in.EndDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for end_date.")
				}
				page, _, err := client.MyEduzz.ListSales(ctx, eduzz.ListSalesOptions{
					PageOptions: eduzz.PageOptions{
						Page:         in.Page,
						ItemsPerPage: in.ItemsPerPage,
					},
					StartDate:     startDate,
					EndDate:       endDate,
					ReferenceDate: strings.TrimSpace(in.ReferenceDate),
					ContractID:    in.ContractID,
					Status:        eduzz.SaleStatus(strings.TrimSpace(in.Status)),
					ProductID:     in.ProductID,
					AffiliateID:   in.AffiliateID,
					BuyerEmail:    strings.TrimSpace(in.BuyerEmail),
					BuyerDocument: strings.TrimSpace(in.BuyerDocument),
				})
				if err != nil {
					return nil, err
				}
				hasMore, nextCursor := nextPageCursor(page.Page, page.Pages)
				return sdkmcp.ListResult[eduzz.Sale]{
					Items:      page.Items,
					HasMore:    hasMore,
					NextCursor: nextCursor,
				}, nil
			},
		},
		{
			Name:        "get_sale",
			Description: "Get full details of a single MyEduzz sale by ID.",
			Group:       "sales",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Eduzz sale"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["sale_id"],
				"properties": {
					"sale_id": {"type": "string", "description": "Sale ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SaleID string `json:"sale_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SaleID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "sale_id is required.", "Pass a non-empty sale_id.")
				}
				sale, _, err := client.MyEduzz.GetSale(ctx, strings.TrimSpace(in.SaleID))
				if err != nil {
					return nil, err
				}
				return sale, nil
			},
		},
		{
			Name:        "sales_summary",
			Description: "Get aggregated monetary totals for MyEduzz sales in a date range.",
			Group:       "sales",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Eduzz sales summary"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"start_date": {"type": "string", "description": "Inclusive start date (RFC3339 or YYYY-MM-DD)."},
					"end_date": {"type": "string", "description": "Inclusive end date (RFC3339 or YYYY-MM-DD)."},
					"status": {"type": "string", "description": "Filter by sale status."},
					"product_id": {"type": "integer", "description": "Filter by product ID."},
					"contract_id": {"type": "integer", "description": "Filter by subscription contract ID."},
					"affiliate_id": {"type": "integer", "description": "Filter by affiliate ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					StartDate   string `json:"start_date"`
					EndDate     string `json:"end_date"`
					Status      string `json:"status"`
					ProductID   int64  `json:"product_id"`
					ContractID  int64  `json:"contract_id"`
					AffiliateID int64  `json:"affiliate_id"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for sales_summary.", "Provide valid JSON fields.")
				}
				startDate, err := parseOptionalTime(in.StartDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for start_date.")
				}
				endDate, err := parseOptionalTime(in.EndDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for end_date.")
				}
				summary, _, err := client.MyEduzz.SalesSummary(ctx, eduzz.SalesSummaryOptions{
					StartDate:   startDate,
					EndDate:     endDate,
					ContractID:  in.ContractID,
					ProductID:   in.ProductID,
					AffiliateID: in.AffiliateID,
					Status:      eduzz.SaleStatus(strings.TrimSpace(in.Status)),
				})
				if err != nil {
					return nil, err
				}
				return summary, nil
			},
		},
		{
			Name:        "list_customers",
			Description: "List MyEduzz customers with optional date range, sort order, and pagination.",
			Group:       "customers",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Eduzz customers"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"order": {"type": "string", "description": "Sort direction: asc or desc."},
					"start_date": {"type": "string", "description": "Start date (RFC3339 or YYYY-MM-DD)."},
					"end_date": {"type": "string", "description": "End date (RFC3339 or YYYY-MM-DD)."},
					"page": {"type": "integer", "minimum": 1, "description": "1-based page number."},
					"items_per_page": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Maximum items per page."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Order        string `json:"order"`
					StartDate    string `json:"start_date"`
					EndDate      string `json:"end_date"`
					Page         int    `json:"page"`
					ItemsPerPage int    `json:"items_per_page"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_customers.", "Provide valid JSON fields.")
				}
				startDate, err := parseOptionalTime(in.StartDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for start_date.")
				}
				endDate, err := parseOptionalTime(in.EndDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for end_date.")
				}
				page, _, err := client.MyEduzz.ListCustomers(ctx, eduzz.ListCustomersOptions{
					PageOptions: eduzz.PageOptions{
						Page:         in.Page,
						ItemsPerPage: in.ItemsPerPage,
					},
					Order:     strings.TrimSpace(in.Order),
					StartDate: startDate,
					EndDate:   endDate,
				})
				if err != nil {
					return nil, err
				}
				hasMore, nextCursor := nextPageCursor(page.Page, page.Pages)
				return sdkmcp.ListResult[eduzz.Customer]{
					Items:      page.Items,
					HasMore:    hasMore,
					NextCursor: nextCursor,
				}, nil
			},
		},
		{
			Name:        "get_customer_by_email",
			Description: "Get MyEduzz customer details by email address.",
			Group:       "customers",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Eduzz customer by email"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["email"],
				"properties": {
					"email": {"type": "string", "description": "Customer email address."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Email string `json:"email"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Email) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "email is required.", "Pass a non-empty customer email.")
				}
				customer, _, err := client.MyEduzz.GetCustomerByEmail(ctx, strings.TrimSpace(in.Email))
				if err != nil {
					return nil, err
				}
				return customer, nil
			},
		},
		{
			Name:        "list_subscriptions",
			Description: "List MyEduzz subscriptions with optional date range, filter mode, and pagination.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Eduzz subscriptions"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"start_date": {"type": "string", "description": "Start date (RFC3339 or YYYY-MM-DD)."},
					"end_date": {"type": "string", "description": "End date (RFC3339 or YYYY-MM-DD)."},
					"filter_by": {"type": "string", "description": "Date filter field: creation or update."},
					"page": {"type": "integer", "minimum": 1, "description": "1-based page number."},
					"items_per_page": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Maximum items per page."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					StartDate    string `json:"start_date"`
					EndDate      string `json:"end_date"`
					FilterBy     string `json:"filter_by"`
					Page         int    `json:"page"`
					ItemsPerPage int    `json:"items_per_page"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_subscriptions.", "Provide valid JSON fields.")
				}
				startDate, err := parseOptionalTime(in.StartDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for start_date.")
				}
				endDate, err := parseOptionalTime(in.EndDate)
				if err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, err.Error(), "Use RFC3339 or YYYY-MM-DD for end_date.")
				}
				page, _, err := client.MyEduzz.ListSubscriptions(ctx, eduzz.ListSubscriptionsOptions{
					PageOptions: eduzz.PageOptions{
						Page:         in.Page,
						ItemsPerPage: in.ItemsPerPage,
					},
					StartDate: startDate,
					EndDate:   endDate,
					FilterBy:  strings.TrimSpace(in.FilterBy),
				})
				if err != nil {
					return nil, err
				}
				hasMore, nextCursor := nextPageCursor(page.Page, page.Pages)
				return sdkmcp.ListResult[eduzz.Subscription]{
					Items:      page.Items,
					HasMore:    hasMore,
					NextCursor: nextCursor,
				}, nil
			},
		},
		{
			Name:        "get_subscription",
			Description: "Get a single MyEduzz subscription by ID.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Eduzz subscription"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Subscription ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID string `json:"subscription_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SubscriptionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "subscription_id is required.", "Pass a non-empty subscription_id.")
				}
				sub, _, err := client.MyEduzz.GetSubscription(ctx, strings.TrimSpace(in.SubscriptionID))
				if err != nil {
					return nil, err
				}
				return sub, nil
			},
		},
		{
			Name:        "list_subscription_invoices",
			Description: "List invoices belonging to a MyEduzz subscription.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Eduzz subscription invoices"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Subscription ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID string `json:"subscription_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SubscriptionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "subscription_id is required.", "Pass a non-empty subscription_id.")
				}
				env, _, err := client.MyEduzz.ListSubscriptionInvoices(ctx, strings.TrimSpace(in.SubscriptionID))
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[eduzz.SubscriptionInvoice]{
					Items:   env.Items,
					HasMore: false,
				}, nil
			},
		},
		{
			Name:        "list_products",
			Description: "List MyEduzz products with optional pagination.",
			Group:       "products",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Eduzz products"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"page": {"type": "integer", "minimum": 1, "description": "1-based page number."},
					"items_per_page": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Maximum items per page."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Page         int `json:"page"`
					ItemsPerPage int `json:"items_per_page"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_products.", "Provide valid JSON fields.")
				}
				page, _, err := client.MyEduzz.ListProducts(ctx, eduzz.PageOptions{
					Page:         in.Page,
					ItemsPerPage: in.ItemsPerPage,
				})
				if err != nil {
					return nil, err
				}
				hasMore, nextCursor := nextPageCursor(page.Page, page.Pages)
				return sdkmcp.ListResult[eduzz.Product]{
					Items:      page.Items,
					HasMore:    hasMore,
					NextCursor: nextCursor,
				}, nil
			},
		},
	}
}

func writeTools(client *eduzz.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "reactivate_subscription",
			Description: "Reactivate a canceled or suspended MyEduzz subscription contract.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Reactivate Eduzz subscription", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Subscription ID to reactivate."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID string `json:"subscription_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SubscriptionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "subscription_id is required.", "Pass a non-empty subscription_id.")
				}
				res, _, err := client.MyEduzz.ReactivateSubscription(ctx, strings.TrimSpace(in.SubscriptionID))
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "change_recurring_date",
			Description: "Change the recurring billing day of a MyEduzz subscription.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Change Eduzz subscription recurring date", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id", "due_date_day", "motive"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Subscription ID."},
					"due_date_day": {"type": "string", "description": "New recurring billing day (1, 5, 10, 15, 20, or 25)."},
					"motive": {"type": "string", "description": "Reason for changing the billing day."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID string `json:"subscription_id"`
					DueDateDay     string `json:"due_date_day"`
					Motive         string `json:"motive"`
				}
				if err := call.Decode(&in); err != nil ||
					strings.TrimSpace(in.SubscriptionID) == "" ||
					strings.TrimSpace(in.DueDateDay) == "" ||
					strings.TrimSpace(in.Motive) == "" {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						"subscription_id, due_date_day, and motive are required.",
						"Pass non-empty subscription_id, due_date_day, and motive.",
					)
				}
				res, _, err := client.MyEduzz.ChangeRecurringDate(ctx, strings.TrimSpace(in.SubscriptionID), eduzz.ChangeRecurringDateInput{
					DueDateDay: strings.TrimSpace(in.DueDateDay),
					Motive:     strings.TrimSpace(in.Motive),
				})
				if err != nil {
					return nil, err
				}
				return res, nil
			},
		},
		{
			Name:        "send_card_change_email",
			Description: "Send an email to the subscriber with a link to update their payment card.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Send Eduzz card change email", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Subscription ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID string `json:"subscription_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SubscriptionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "subscription_id is required.", "Pass a non-empty subscription_id.")
				}
				id := strings.TrimSpace(in.SubscriptionID)
				if _, err := client.MyEduzz.SendCardChangeEmail(ctx, id); err != nil {
					return nil, err
				}
				return map[string]any{
					"subscription_id": id,
					"sent":            true,
				}, nil
			},
		},
		{
			Name:        "add_additional_charge",
			Description: "Add an extra charge to the next invoice of a MyEduzz subscription.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Add Eduzz additional charge", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id", "origin_key", "reference_date", "content_id", "price", "description"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Target subscription ID."},
					"origin_key": {"type": "string", "description": "Caller-defined origin reference key."},
					"reference_date": {"type": "string", "description": "Billing reference date (YYYY-MM-DD or UTC RFC3339)."},
					"payment_status_callback_url": {"type": "string", "description": "Optional webhook callback URL for status updates."},
					"content_id": {"type": "string", "description": "Associated Eduzz content/product ID."},
					"price": {
						"type": "object",
						"required": ["currency", "value"],
						"properties": {
							"currency": {"type": "string", "description": "ISO currency code (e.g. BRL)."},
							"value": {"type": "string", "description": "Exact decimal amount (e.g. 49.90)."}
						}
					},
					"description": {"type": "string", "description": "Charge description shown on the invoice."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID           string      `json:"subscription_id"`
					OriginKey                string      `json:"origin_key"`
					ReferenceDate            string      `json:"reference_date"`
					PaymentStatusCallbackURL string      `json:"payment_status_callback_url"`
					ContentID                string      `json:"content_id"`
					Price                    eduzz.Money `json:"price"`
					Description              string      `json:"description"`
				}
				if err := call.Decode(&in); err != nil ||
					strings.TrimSpace(in.SubscriptionID) == "" ||
					strings.TrimSpace(in.OriginKey) == "" ||
					strings.TrimSpace(in.ReferenceDate) == "" ||
					strings.TrimSpace(in.ContentID) == "" ||
					strings.TrimSpace(in.Description) == "" ||
					strings.TrimSpace(in.Price.Currency) == "" ||
					in.Price.Value.IsZero() {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						"subscription_id, origin_key, reference_date, content_id, price, and description are required.",
						"Pass all required fields with a valid currency and decimal price value.",
					)
				}
				charge, _, err := client.MyEduzz.AddAdditionalCharge(ctx, eduzz.AdditionalChargeInput{
					SubscriptionID:           strings.TrimSpace(in.SubscriptionID),
					OriginKey:                strings.TrimSpace(in.OriginKey),
					ReferenceDate:            strings.TrimSpace(in.ReferenceDate),
					PaymentStatusCallbackURL: strings.TrimSpace(in.PaymentStatusCallbackURL),
					ContentID:                strings.TrimSpace(in.ContentID),
					Price:                    in.Price,
					Description:              strings.TrimSpace(in.Description),
				})
				if err != nil {
					return nil, err
				}
				return charge, nil
			},
		},
	}
}
