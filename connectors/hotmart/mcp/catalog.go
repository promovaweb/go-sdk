package hotmartmcp

// CatalogEntry maps one exported operation of *hotmart.Client either to the
// MCP group and exposed tool name implementing it, or to the objective reason
// it is intentionally excluded from the MCP server.
type CatalogEntry struct {
	// Service is the field name on *hotmart.Client (for example, "Sales").
	Service string
	// Method is the exported method name on that service (for example, "History").
	Method string
	// Group is the MCP tool group exposing this operation (empty when excluded).
	Group string
	// Tool is the exposed MCP tool name (empty when excluded).
	Tool string
	// ExcludedReason explains why the operation is excluded (empty when exposed).
	ExcludedReason string
}

// OperationCatalog returns the complete, exhaustive catalog of all 55 exported
// HTTP operations on *hotmart.Client (excluding Go pagination iterators All*).
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		// Sales (7 exposed)
		{Service: "Sales", Method: "History", Group: "sales", Tool: "hotmart_list_sales"},
		{Service: "Sales", Method: "Summary", Group: "sales", Tool: "hotmart_sales_summary"},
		{Service: "Sales", Method: "Users", Group: "sales", Tool: "hotmart_list_sale_users"},
		{Service: "Sales", Method: "Commissions", Group: "sales", Tool: "hotmart_list_commissions"},
		{Service: "Sales", Method: "PriceDetails", Group: "sales", Tool: "hotmart_list_sale_price_details"},
		{Service: "Sales", Method: "Refund", Group: "money", Tool: "hotmart_refund_sale"},
		{Service: "Sales", Method: "GenerateBillet", Group: "money", Tool: "hotmart_generate_billet"},

		// Subscriptions (11 exposed)
		{Service: "Subscriptions", Method: "List", Group: "subscriptions", Tool: "hotmart_list_subscriptions"},
		{Service: "Subscriptions", Method: "Summary", Group: "subscriptions", Tool: "hotmart_subscription_summary"},
		{Service: "Subscriptions", Method: "Transactions", Group: "subscriptions", Tool: "hotmart_list_subscription_transactions"},
		{Service: "Subscriptions", Method: "Purchases", Group: "subscriptions", Tool: "hotmart_get_subscription_purchases"},
		{Service: "Subscriptions", Method: "Cancel", Group: "subscription_cancel", Tool: "hotmart_cancel_subscription"},
		{Service: "Subscriptions", Method: "CancelBatch", Group: "subscription_cancel", Tool: "hotmart_cancel_subscriptions_batch"},
		{Service: "Subscriptions", Method: "Reactivate", Group: "money", Tool: "hotmart_reactivate_subscription"},
		{Service: "Subscriptions", Method: "ReactivateBatch", Group: "money", Tool: "hotmart_reactivate_subscriptions_batch"},
		{Service: "Subscriptions", Method: "ChangeDueDay", Group: "subscriptions", Tool: "hotmart_change_subscription_due_day"},
		{Service: "Subscriptions", Method: "ListSwitchPlans", Group: "subscriptions", Tool: "hotmart_list_switch_plans"},
		{Service: "Subscriptions", Method: "SwitchPlan", Group: "subscriptions", Tool: "hotmart_switch_subscription_plan"},

		// Negotiate (1 exposed)
		{Service: "Negotiate", Method: "Generate", Group: "money", Tool: "hotmart_negotiate_installments"},

		// PaymentLinks (4 exposed, 2 excluded)
		{Service: "PaymentLinks", Method: "List", Group: "payment_links", Tool: "hotmart_list_payment_links"},
		{Service: "PaymentLinks", Method: "Create", Group: "payment_links", Tool: "hotmart_create_payment_link"},
		{Service: "PaymentLinks", Method: "CreateOffer", Group: "payment_links", Tool: "hotmart_create_payment_link_offer"},
		{Service: "PaymentLinks", Method: "CreatePlan", Group: "payment_links", Tool: "hotmart_create_payment_link_plan"},
		{Service: "PaymentLinks", Method: "ChargeByValue", ExcludedReason: "requires a saved payment_token (card/payment secret) as an argument, which must never pass through an AI conversation"},
		{Service: "PaymentLinks", Method: "ChargeByOffer", ExcludedReason: "requires a saved payment_token (card/payment secret) as an argument, which must never pass through an AI conversation"},

		// Products (4 exposed)
		{Service: "Products", Method: "List", Group: "products", Tool: "hotmart_list_products"},
		{Service: "Products", Method: "Offers", Group: "products", Tool: "hotmart_list_product_offers"},
		{Service: "Products", Method: "Plans", Group: "products", Tool: "hotmart_list_product_plans"},
		{Service: "Products", Method: "UpdateConfiguration", Group: "products", Tool: "hotmart_update_product_email_config"},

		// Coupons (3 exposed)
		{Service: "Coupons", Method: "List", Group: "coupons", Tool: "hotmart_list_coupons"},
		{Service: "Coupons", Method: "Create", Group: "coupons", Tool: "hotmart_create_coupon"},
		{Service: "Coupons", Method: "Delete", Group: "coupons", Tool: "hotmart_delete_coupon"},

		// Club (5 exposed)
		{Service: "Club", Method: "Modules", Group: "club", Tool: "hotmart_list_club_modules"},
		{Service: "Club", Method: "Pages", Group: "club", Tool: "hotmart_list_club_pages"},
		{Service: "Club", Method: "PagesV1", Group: "club", Tool: "hotmart_list_club_pages"},
		{Service: "Club", Method: "Users", Group: "club", Tool: "hotmart_list_club_users"},
		{Service: "Club", Method: "UserLessons", Group: "club", Tool: "hotmart_get_student_progress"},

		// Tickets (2 exposed)
		{Service: "Tickets", Method: "EventInfo", Group: "tickets", Tool: "hotmart_get_event_info"},
		{Service: "Tickets", Method: "Participants", Group: "tickets", Tool: "hotmart_list_event_participants"},

		// User (1 exposed)
		{Service: "User", Method: "Me", Group: "accounts", Tool: "hotmart_get_profile"},

		// Accounts (1 excluded)
		{Service: "Accounts", Method: "Info", ExcludedReason: "arbitrary GraphQL query endpoint excluded to prevent unguarded or free-form account queries from assistants"},

		// PhysicalProducts (14 excluded: partner-only fulfillment, credentials, and webhook admin APIs)
		{Service: "PhysicalProducts", Method: "CreateV1", ExcludedReason: "ERP/logistics partner physical-product catalog integration API, outside producer MCP scope"},
		{Service: "PhysicalProducts", Method: "CreateV2", ExcludedReason: "ERP/logistics partner physical-product catalog integration API, outside producer MCP scope"},
		{Service: "PhysicalProducts", Method: "CreateBatch", ExcludedReason: "ERP/logistics partner bulk physical-product catalog integration API, outside producer MCP scope"},
		{Service: "PhysicalProducts", Method: "Update", ExcludedReason: "ERP/logistics partner physical-product catalog integration API, outside producer MCP scope"},
		{Service: "PhysicalProducts", Method: "UpdateStatus", ExcludedReason: "ERP/logistics partner physical-product catalog integration API, outside producer MCP scope"},
		{Service: "PhysicalProducts", Method: "UpdateVariants", ExcludedReason: "ERP/logistics partner physical-product catalog integration API, outside producer MCP scope"},
		{Service: "PhysicalProducts", Method: "CreateCredential", ExcludedReason: "partner OAuth credential administration excluded for security (secrets must never pass through chat)"},
		{Service: "PhysicalProducts", Method: "UpdateCredential", ExcludedReason: "partner OAuth credential administration excluded for security (secrets must never pass through chat)"},
		{Service: "PhysicalProducts", Method: "DeleteCredential", ExcludedReason: "partner OAuth credential administration excluded for security"},
		{Service: "PhysicalProducts", Method: "CreateWebhook", ExcludedReason: "partner physical-product webhook administration excluded for security (embeds external endpoints and secrets)"},
		{Service: "PhysicalProducts", Method: "UpdateWebhook", ExcludedReason: "partner physical-product webhook administration excluded for security (embeds external endpoints and secrets)"},
		{Service: "PhysicalProducts", Method: "DeleteWebhook", ExcludedReason: "partner physical-product webhook administration excluded for security"},
		{Service: "PhysicalProducts", Method: "UpdateShipmentStatus", ExcludedReason: "ERP/logistics partner fulfillment shipment status API, outside producer MCP scope"},
		{Service: "PhysicalProducts", Method: "SendShipmentTracking", ExcludedReason: "ERP/logistics partner fulfillment shipment tracking API, outside producer MCP scope"},
	}
}
