package stripemcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/promovaweb/go-sdk/connectors/stripe"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// Version is the semantic version of the Stripe MCP module.
const Version = "0.28.0"

// config holds options for the Stripe MCP module and server.
type config struct {
	// enableWriteTools controls whether write/mutation tools are registered.
	// Defaults to false (fail-closed read-only mode).
	enableWriteTools bool
}

// Option customizes the Stripe MCP server and tool registration.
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

// Module builds an sdkmcp.Module exposing the Stripe MCP tools backed by client.
// When WithEnableWriteTools(true) is not passed, only read-only tools are
// included in the module.
func Module(client *stripe.Client, opts ...Option) sdkmcp.Module {
	cfg := resolveConfig(opts)
	tools := readTools(client)
	if cfg.enableWriteTools {
		tools = append(tools, writeTools(client)...)
	}
	return sdkmcp.Module{
		Name:        "stripe",
		Description: "Stripe customers, products, prices, checkout sessions, billing portal, subscriptions, invoices, payment intents, refunds, and coupons.",
		Tools:       tools,
	}
}

// RegisterTools registers the Stripe MCP tools on srv's underlying MCP server.
// For full runtime/mcp catalog, permission, and CallTool support, prefer
// NewServer or passing Module(client, opts...) to sdkmcp.New.
func RegisterTools(srv *sdkmcp.Server, client *stripe.Client, opts ...Option) error {
	if srv == nil {
		return errors.New("stripemcp: server must not be nil")
	}
	if client == nil {
		return errors.New("stripemcp: client must not be nil")
	}
	rawSrv := srv.MCPServer()
	if rawSrv == nil {
		return errors.New("stripemcp: underlying MCP server must not be nil")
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
				toolErr := translateStripeError(err)
				if toolErr == nil {
					toolErr = sdkmcp.NewToolError(sdkmcp.CodeUpstreamError, "Stripe request failed.", "Check arguments and try again.")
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

// NewServer constructs a ready-to-use *sdkmcp.Server exposing the Stripe MCP
// tools backed by client. Write tools are disabled by default (fail-closed)
// unless WithEnableWriteTools(true) is supplied.
func NewServer(client *stripe.Client, opts ...Option) (*sdkmcp.Server, error) {
	if client == nil {
		return nil, errors.New("stripemcp: client must not be nil")
	}
	cfg := resolveConfig(opts)
	mcpOpts := []sdkmcp.Option{
		sdkmcp.WithBranding(sdkmcp.Branding{
			Name:    "stripe-mcp",
			Version: Version,
		}),
		sdkmcp.WithModule(Module(client, opts...)),
		sdkmcp.WithErrorTranslator(translateStripeError),
	}
	if cfg.enableWriteTools {
		mcpOpts = append(mcpOpts, sdkmcp.AllowWrite())
	}
	return sdkmcp.New(mcpOpts...)
}

// translateStripeError maps Stripe SDK errors into safe, actionable *sdkmcp.ToolError
// values without leaking API keys or sensitive headers.
func translateStripeError(err error) *sdkmcp.ToolError {
	if err == nil {
		return nil
	}
	var toolErr *sdkmcp.ToolError
	if errors.As(err, &toolErr) {
		return toolErr
	}
	if errors.Is(err, stripe.ErrMissingID) {
		return sdkmcp.NewToolError(
			sdkmcp.CodeInvalidArguments,
			"Resource ID is required.",
			"Provide a non-empty Stripe resource ID.",
		)
	}
	var apiErr *stripe.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.StatusCode {
		case http.StatusUnauthorized:
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamUnauthorized,
				"Stripe rejected the API credentials (HTTP 401).",
				"Verify that STRIPE_API_KEY is valid and active in your Stripe dashboard.",
			)
		case http.StatusForbidden:
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamForbidden,
				"Stripe refused access to this resource (HTTP 403).",
				"Verify the permissions of the configured Stripe API key.",
			)
		case http.StatusNotFound:
			return sdkmcp.NewToolError(
				sdkmcp.CodeNotFound,
				"The requested Stripe resource was not found (HTTP 404).",
				"Check the resource ID and try again.",
			)
		case http.StatusTooManyRequests:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeRateLimited,
				"Stripe rate limit reached (HTTP 429).",
				"Wait briefly and retry the request.",
			)
			te.Retryable = true
			return te
		case http.StatusBadRequest, http.StatusPaymentRequired, http.StatusConflict, http.StatusUnprocessableEntity:
			return sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Stripe rejected the request (HTTP %d).", apiErr.StatusCode),
				"Verify the tool arguments and resource state before retrying.",
			)
		default:
			te := sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamError,
				fmt.Sprintf("Stripe returned an upstream error (HTTP %d).", apiErr.StatusCode),
				"Retry later or inspect Stripe service status.",
			)
			te.Retryable = apiErr.StatusCode >= 500
			return te
		}
	}
	return nil
}

func withOptionalIdempotency(ctx context.Context, key string) context.Context {
	if strings.TrimSpace(key) != "" {
		return stripe.WithIdempotencyKey(ctx, key)
	}
	return ctx
}

func readTools(client *stripe.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_customers",
			Description: "List Stripe customers with optional email filter and cursor pagination.",
			Group:       "customers",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Stripe customers"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"email": {"type": "string", "description": "Filter customers by exact email address."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 100, "description": "Maximum number of items per page."},
					"starting_after": {"type": "string", "description": "Cursor ID for fetching the next page."},
					"ending_before": {"type": "string", "description": "Cursor ID for fetching the previous page."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Email         string `json:"email"`
					Limit         int64  `json:"limit"`
					StartingAfter string `json:"starting_after"`
					EndingBefore  string `json:"ending_before"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_customers.", "Provide valid JSON fields.")
				}
				page, err := client.ListCustomers(ctx, stripe.ListCustomersParams{
					ListParams: stripe.ListParams{
						Limit:         in.Limit,
						StartingAfter: in.StartingAfter,
						EndingBefore:  in.EndingBefore,
					},
					Email: in.Email,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[stripe.Customer]{
					Items:   page.Data,
					HasMore: page.HasMore,
				}, nil
			},
		},
		{
			Name:        "get_customer",
			Description: "Get a single Stripe customer by ID.",
			Group:       "customers",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe customer"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["customer_id"],
				"properties": {
					"customer_id": {"type": "string", "description": "Stripe customer ID (e.g. cus_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					CustomerID string `json:"customer_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.CustomerID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "customer_id is required.", "Pass a non-empty customer_id.")
				}
				return client.GetCustomer(ctx, strings.TrimSpace(in.CustomerID))
			},
		},
		{
			Name:        "list_products",
			Description: "List Stripe products with optional active filter and cursor pagination.",
			Group:       "products",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Stripe products"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"active": {"type": "boolean", "description": "Filter by active state."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 100},
					"starting_after": {"type": "string"},
					"ending_before": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Active        *bool  `json:"active"`
					Limit         int64  `json:"limit"`
					StartingAfter string `json:"starting_after"`
					EndingBefore  string `json:"ending_before"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_products.", "Provide valid JSON fields.")
				}
				page, err := client.ListProducts(ctx, stripe.ListProductsParams{
					ListParams: stripe.ListParams{
						Limit:         in.Limit,
						StartingAfter: in.StartingAfter,
						EndingBefore:  in.EndingBefore,
					},
					Active: in.Active,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[stripe.Product]{
					Items:   page.Data,
					HasMore: page.HasMore,
				}, nil
			},
		},
		{
			Name:        "get_product",
			Description: "Get a single Stripe product by ID.",
			Group:       "products",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe product"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["product_id"],
				"properties": {
					"product_id": {"type": "string", "description": "Stripe product ID (e.g. prod_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ProductID string `json:"product_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.ProductID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "product_id is required.", "Pass a non-empty product_id.")
				}
				return client.GetProduct(ctx, strings.TrimSpace(in.ProductID))
			},
		},
		{
			Name:        "list_prices",
			Description: "List Stripe prices with optional product/active filters and cursor pagination.",
			Group:       "prices",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Stripe prices"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"product": {"type": "string", "description": "Filter prices by product ID."},
					"active": {"type": "boolean", "description": "Filter by active state."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 100},
					"starting_after": {"type": "string"},
					"ending_before": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Product       string `json:"product"`
					Active        *bool  `json:"active"`
					Limit         int64  `json:"limit"`
					StartingAfter string `json:"starting_after"`
					EndingBefore  string `json:"ending_before"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_prices.", "Provide valid JSON fields.")
				}
				page, err := client.ListPrices(ctx, stripe.ListPricesParams{
					ListParams: stripe.ListParams{
						Limit:         in.Limit,
						StartingAfter: in.StartingAfter,
						EndingBefore:  in.EndingBefore,
					},
					Product: in.Product,
					Active:  in.Active,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[stripe.Price]{
					Items:   page.Data,
					HasMore: page.HasMore,
				}, nil
			},
		},
		{
			Name:        "get_price",
			Description: "Get a single Stripe price by ID.",
			Group:       "prices",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe price"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["price_id"],
				"properties": {
					"price_id": {"type": "string", "description": "Stripe price ID (e.g. price_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					PriceID string `json:"price_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.PriceID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "price_id is required.", "Pass a non-empty price_id.")
				}
				return client.GetPrice(ctx, strings.TrimSpace(in.PriceID))
			},
		},
		{
			Name:        "list_subscriptions",
			Description: "List Stripe subscriptions with optional customer/status filters and cursor pagination.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Stripe subscriptions"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"customer": {"type": "string", "description": "Filter by customer ID."},
					"status": {"type": "string", "description": "Filter by status (active, past_due, canceled, trialing, all, etc.)."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 100},
					"starting_after": {"type": "string"},
					"ending_before": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Customer      string `json:"customer"`
					Status        string `json:"status"`
					Limit         int64  `json:"limit"`
					StartingAfter string `json:"starting_after"`
					EndingBefore  string `json:"ending_before"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_subscriptions.", "Provide valid JSON fields.")
				}
				page, err := client.ListSubscriptions(ctx, stripe.ListSubscriptionsParams{
					ListParams: stripe.ListParams{
						Limit:         in.Limit,
						StartingAfter: in.StartingAfter,
						EndingBefore:  in.EndingBefore,
					},
					Customer: in.Customer,
					Status:   in.Status,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[stripe.Subscription]{
					Items:   page.Data,
					HasMore: page.HasMore,
				}, nil
			},
		},
		{
			Name:        "get_subscription",
			Description: "Get a single Stripe subscription by ID.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe subscription"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Stripe subscription ID (e.g. sub_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID string `json:"subscription_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SubscriptionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "subscription_id is required.", "Pass a non-empty subscription_id.")
				}
				return client.GetSubscription(ctx, strings.TrimSpace(in.SubscriptionID))
			},
		},
		{
			Name:        "list_invoices",
			Description: "List Stripe invoices with optional customer/subscription/status filters and cursor pagination.",
			Group:       "invoices",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Stripe invoices"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"customer": {"type": "string", "description": "Filter by customer ID."},
					"subscription": {"type": "string", "description": "Filter by subscription ID."},
					"status": {"type": "string", "description": "Filter by status (draft, open, paid, uncollectible, void)."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 100},
					"starting_after": {"type": "string"},
					"ending_before": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Customer      string `json:"customer"`
					Subscription  string `json:"subscription"`
					Status        string `json:"status"`
					Limit         int64  `json:"limit"`
					StartingAfter string `json:"starting_after"`
					EndingBefore  string `json:"ending_before"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_invoices.", "Provide valid JSON fields.")
				}
				page, err := client.ListInvoices(ctx, stripe.ListInvoicesParams{
					ListParams: stripe.ListParams{
						Limit:         in.Limit,
						StartingAfter: in.StartingAfter,
						EndingBefore:  in.EndingBefore,
					},
					Customer:     in.Customer,
					Subscription: in.Subscription,
					Status:       in.Status,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[stripe.Invoice]{
					Items:   page.Data,
					HasMore: page.HasMore,
				}, nil
			},
		},
		{
			Name:        "get_invoice",
			Description: "Get a single Stripe invoice by ID.",
			Group:       "invoices",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe invoice"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["invoice_id"],
				"properties": {
					"invoice_id": {"type": "string", "description": "Stripe invoice ID (e.g. in_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					InvoiceID string `json:"invoice_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.InvoiceID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "invoice_id is required.", "Pass a non-empty invoice_id.")
				}
				return client.GetInvoice(ctx, strings.TrimSpace(in.InvoiceID))
			},
		},
		{
			Name:        "list_refunds",
			Description: "List Stripe refunds with optional payment_intent/charge filters and cursor pagination.",
			Group:       "refunds",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Stripe refunds"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"payment_intent": {"type": "string", "description": "Filter by PaymentIntent ID."},
					"charge": {"type": "string", "description": "Filter by Charge ID."},
					"limit": {"type": "integer", "minimum": 1, "maximum": 100},
					"starting_after": {"type": "string"},
					"ending_before": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					PaymentIntent string `json:"payment_intent"`
					Charge        string `json:"charge"`
					Limit         int64  `json:"limit"`
					StartingAfter string `json:"starting_after"`
					EndingBefore  string `json:"ending_before"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_refunds.", "Provide valid JSON fields.")
				}
				page, err := client.ListRefunds(ctx, stripe.ListRefundsParams{
					ListParams: stripe.ListParams{
						Limit:         in.Limit,
						StartingAfter: in.StartingAfter,
						EndingBefore:  in.EndingBefore,
					},
					PaymentIntent: in.PaymentIntent,
					Charge:        in.Charge,
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[stripe.Refund]{
					Items:   page.Data,
					HasMore: page.HasMore,
				}, nil
			},
		},
		{
			Name:        "get_refund",
			Description: "Get a single Stripe refund by ID.",
			Group:       "refunds",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe refund"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["refund_id"],
				"properties": {
					"refund_id": {"type": "string", "description": "Stripe refund ID (e.g. re_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					RefundID string `json:"refund_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.RefundID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "refund_id is required.", "Pass a non-empty refund_id.")
				}
				return client.GetRefund(ctx, strings.TrimSpace(in.RefundID))
			},
		},
		{
			Name:        "list_coupons",
			Description: "List Stripe discount coupons with cursor pagination.",
			Group:       "coupons",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Stripe coupons"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"limit": {"type": "integer", "minimum": 1, "maximum": 100},
					"starting_after": {"type": "string"},
					"ending_before": {"type": "string"}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Limit         int64  `json:"limit"`
					StartingAfter string `json:"starting_after"`
					EndingBefore  string `json:"ending_before"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for list_coupons.", "Provide valid JSON fields.")
				}
				page, err := client.ListCoupons(ctx, stripe.ListCouponsParams{
					ListParams: stripe.ListParams{
						Limit:         in.Limit,
						StartingAfter: in.StartingAfter,
						EndingBefore:  in.EndingBefore,
					},
				})
				if err != nil {
					return nil, err
				}
				return sdkmcp.ListResult[stripe.Coupon]{
					Items:   page.Data,
					HasMore: page.HasMore,
				}, nil
			},
		},
		{
			Name:        "get_coupon",
			Description: "Get a single Stripe coupon by ID.",
			Group:       "coupons",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe coupon"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["coupon_id"],
				"properties": {
					"coupon_id": {"type": "string", "description": "Stripe coupon ID."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					CouponID string `json:"coupon_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.CouponID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "coupon_id is required.", "Pass a non-empty coupon_id.")
				}
				return client.GetCoupon(ctx, strings.TrimSpace(in.CouponID))
			},
		},
		{
			Name:        "get_checkout_session",
			Description: "Get a single Stripe Checkout Session by ID.",
			Group:       "checkout",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe checkout session"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["session_id"],
				"properties": {
					"session_id": {"type": "string", "description": "Stripe Checkout Session ID (e.g. cs_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SessionID string `json:"session_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SessionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "session_id is required.", "Pass a non-empty session_id.")
				}
				return client.GetCheckoutSession(ctx, strings.TrimSpace(in.SessionID))
			},
		},
		{
			Name:        "get_payment_intent",
			Description: "Get a single Stripe PaymentIntent by ID.",
			Group:       "payments",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Stripe payment intent"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["payment_intent_id"],
				"properties": {
					"payment_intent_id": {"type": "string", "description": "Stripe PaymentIntent ID (e.g. pi_...)."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					PaymentIntentID string `json:"payment_intent_id"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.PaymentIntentID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "payment_intent_id is required.", "Pass a non-empty payment_intent_id.")
				}
				return client.GetPaymentIntent(ctx, strings.TrimSpace(in.PaymentIntentID))
			},
		},
	}
}

func writeTools(client *stripe.Client) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "create_customer",
			Description: "Create a new Stripe customer.",
			Group:       "customers",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Stripe customer", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"email": {"type": "string", "description": "Customer email address."},
					"name": {"type": "string", "description": "Customer full name."},
					"phone": {"type": "string", "description": "Customer phone number."},
					"description": {"type": "string", "description": "Arbitrary description."},
					"metadata": {"type": "object", "additionalProperties": {"type": "string"}},
					"idempotency_key": {"type": "string", "description": "Optional Idempotency-Key header."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Email          string            `json:"email"`
					Name           string            `json:"name"`
					Phone          string            `json:"phone"`
					Description    string            `json:"description"`
					Metadata       map[string]string `json:"metadata"`
					IdempotencyKey string            `json:"idempotency_key"`
				}
				if err := call.Decode(&in); err != nil {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid arguments for create_customer.", "Provide valid JSON fields.")
				}
				ctx = withOptionalIdempotency(ctx, in.IdempotencyKey)
				return client.CreateCustomer(ctx, stripe.CreateCustomerParams{
					Email:       in.Email,
					Name:        in.Name,
					Phone:       in.Phone,
					Description: in.Description,
					Metadata:    in.Metadata,
				})
			},
		},
		{
			Name:        "create_checkout_session",
			Description: "Create a Stripe Checkout Session for payment or subscription.",
			Group:       "checkout",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Stripe checkout session", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["mode", "line_items", "success_url"],
				"properties": {
					"mode": {"type": "string", "enum": ["payment", "subscription"], "description": "Checkout mode."},
					"customer": {"type": "string", "description": "Existing Stripe customer ID."},
					"line_items": {
						"type": "array",
						"minItems": 1,
						"items": {
							"type": "object",
							"required": ["price", "quantity"],
							"properties": {
								"price": {"type": "string"},
								"quantity": {"type": "integer", "minimum": 1}
							}
						}
					},
					"success_url": {"type": "string", "description": "Redirect URL after successful checkout."},
					"cancel_url": {"type": "string", "description": "Redirect URL if checkout is canceled."},
					"trial_period_days": {"type": "integer", "minimum": 0},
					"metadata": {"type": "object", "additionalProperties": {"type": "string"}},
					"idempotency_key": {"type": "string", "description": "Optional Idempotency-Key header."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Mode            string `json:"mode"`
					Customer        string `json:"customer"`
					LineItems       []struct {
						Price    string `json:"price"`
						Quantity int64  `json:"quantity"`
					} `json:"line_items"`
					SuccessURL      string            `json:"success_url"`
					CancelURL       string            `json:"cancel_url"`
					TrialPeriodDays int64             `json:"trial_period_days"`
					Metadata        map[string]string `json:"metadata"`
					IdempotencyKey  string            `json:"idempotency_key"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Mode) == "" || len(in.LineItems) == 0 || strings.TrimSpace(in.SuccessURL) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "mode, line_items, and success_url are required.", "Provide mode, at least one line item, and success_url.")
				}
				items := make([]stripe.CheckoutLineItem, len(in.LineItems))
				for i, li := range in.LineItems {
					items[i] = stripe.CheckoutLineItem{
						Price:    li.Price,
						Quantity: li.Quantity,
					}
				}
				ctx = withOptionalIdempotency(ctx, in.IdempotencyKey)
				return client.CreateCheckoutSession(ctx, stripe.CreateCheckoutSessionParams{
					Mode:            in.Mode,
					Customer:        in.Customer,
					LineItems:       items,
					SuccessURL:      in.SuccessURL,
					CancelURL:       in.CancelURL,
					TrialPeriodDays: in.TrialPeriodDays,
					Metadata:        in.Metadata,
				})
			},
		},
		{
			Name:        "create_portal_session",
			Description: "Create a Stripe Billing Portal session for a customer.",
			Group:       "portal",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Stripe billing portal session", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["customer"],
				"properties": {
					"customer": {"type": "string", "description": "Stripe customer ID."},
					"return_url": {"type": "string", "description": "URL to redirect the customer back to."},
					"idempotency_key": {"type": "string", "description": "Optional Idempotency-Key header."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					Customer       string `json:"customer"`
					ReturnURL      string `json:"return_url"`
					IdempotencyKey string `json:"idempotency_key"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Customer) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "customer is required.", "Pass a non-empty customer ID.")
				}
				ctx = withOptionalIdempotency(ctx, in.IdempotencyKey)
				return client.CreatePortalSession(ctx, stripe.CreatePortalSessionParams{
					Customer:  strings.TrimSpace(in.Customer),
					ReturnURL: in.ReturnURL,
				})
			},
		},
		{
			Name:        "cancel_subscription",
			Description: "Cancel a Stripe subscription immediately or at the end of the current billing period.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Cancel Stripe subscription", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["subscription_id"],
				"properties": {
					"subscription_id": {"type": "string", "description": "Stripe subscription ID (e.g. sub_...)."},
					"cancel_at_period_end": {"type": "boolean", "description": "When true, schedules cancellation at period end instead of canceling immediately."},
					"idempotency_key": {"type": "string", "description": "Optional Idempotency-Key header."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					SubscriptionID    string `json:"subscription_id"`
					CancelAtPeriodEnd bool   `json:"cancel_at_period_end"`
					IdempotencyKey    string `json:"idempotency_key"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.SubscriptionID) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "subscription_id is required.", "Pass a non-empty subscription_id.")
				}
				ctx = withOptionalIdempotency(ctx, in.IdempotencyKey)
				return client.CancelSubscription(ctx, strings.TrimSpace(in.SubscriptionID), stripe.CancelSubscriptionParams{
					CancelAtPeriodEnd: in.CancelAtPeriodEnd,
				})
			},
		},
		{
			Name:        "create_refund",
			Description: "Create a full or partial Stripe refund for a PaymentIntent or Charge.",
			Group:       "refunds",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Stripe refund", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"payment_intent": {"type": "string", "description": "PaymentIntent ID to refund."},
					"charge": {"type": "string", "description": "Charge ID to refund."},
					"amount": {"type": "integer", "minimum": 1, "description": "Optional partial refund amount in cents (int64)."},
					"reason": {"type": "string", "enum": ["duplicate", "fraudulent", "requested_by_customer"]},
					"metadata": {"type": "object", "additionalProperties": {"type": "string"}},
					"idempotency_key": {"type": "string", "description": "Optional Idempotency-Key header."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					PaymentIntent  string            `json:"payment_intent"`
					Charge         string            `json:"charge"`
					Amount         int64             `json:"amount"`
					Reason         string            `json:"reason"`
					Metadata       map[string]string `json:"metadata"`
					IdempotencyKey string            `json:"idempotency_key"`
				}
				if err := call.Decode(&in); err != nil || (strings.TrimSpace(in.PaymentIntent) == "" && strings.TrimSpace(in.Charge) == "") {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "payment_intent or charge is required.", "Pass payment_intent or charge ID.")
				}
				ctx = withOptionalIdempotency(ctx, in.IdempotencyKey)
				return client.CreateRefund(ctx, stripe.CreateRefundParams{
					PaymentIntent: strings.TrimSpace(in.PaymentIntent),
					Charge:        strings.TrimSpace(in.Charge),
					Amount:        in.Amount,
					Reason:        in.Reason,
					Metadata:      in.Metadata,
				})
			},
		},
		{
			Name:        "create_coupon",
			Description: "Create a Stripe discount coupon.",
			Group:       "coupons",
			Default:     true,
			Permission:  sdkmcp.PermissionWrite,
			Annotations: sdkmcp.WriteAnnotations("Create Stripe coupon", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"required": ["duration"],
				"properties": {
					"id": {"type": "string", "description": "Optional custom coupon ID."},
					"name": {"type": "string", "description": "Display name of the coupon."},
					"duration": {"type": "string", "enum": ["forever", "once", "repeating"], "description": "How long the discount stays in effect."},
					"duration_in_months": {"type": "integer", "minimum": 1},
					"amount_off": {"type": "integer", "minimum": 1, "description": "Discount amount in cents (int64)."},
					"currency": {"type": "string", "description": "Three-letter ISO currency code (required when amount_off is set)."},
					"percent_off": {"type": "integer", "minimum": 1, "maximum": 100},
					"max_redemptions": {"type": "integer", "minimum": 1},
					"metadata": {"type": "object", "additionalProperties": {"type": "string"}},
					"idempotency_key": {"type": "string", "description": "Optional Idempotency-Key header."}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				var in struct {
					ID               string            `json:"id"`
					Name             string            `json:"name"`
					Duration         string            `json:"duration"`
					DurationInMonths int64             `json:"duration_in_months"`
					AmountOff        int64             `json:"amount_off"`
					Currency         string            `json:"currency"`
					PercentOff       int64             `json:"percent_off"`
					MaxRedemptions   int64             `json:"max_redemptions"`
					Metadata         map[string]string `json:"metadata"`
					IdempotencyKey   string            `json:"idempotency_key"`
				}
				if err := call.Decode(&in); err != nil || strings.TrimSpace(in.Duration) == "" {
					return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "duration is required.", "Pass duration (forever, once, or repeating).")
				}
				ctx = withOptionalIdempotency(ctx, in.IdempotencyKey)
				return client.CreateCoupon(ctx, stripe.CreateCouponParams{
					ID:               in.ID,
					Name:             in.Name,
					Duration:         in.Duration,
					DurationInMonths: in.DurationInMonths,
					AmountOff:        in.AmountOff,
					Currency:         in.Currency,
					PercentOff:       in.PercentOff,
					MaxRedemptions:   in.MaxRedemptions,
					Metadata:         in.Metadata,
				})
			},
		},
	}
}
