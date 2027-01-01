package asaasmcp

// CatalogEntry maps one Asaas SDK service operation to either an implemented
// MCP tool (and its group) or an explicit exclusion reason. A reflection and
// routing test enforces that every exported operation across all 26 services of
// *asaas.Client appears here and that every non-excluded entry resolves to a
// real tool hitting its expected HTTP method and route.
type CatalogEntry struct {
	// Service is the *asaas.Client service path (e.g., "Payments", "Payments.Lean", "Pix.Automatic").
	Service string
	// Method is the exported SDK method name (e.g., "List", "Create").
	Method string
	// Group is the MCP tool group name when exposed, or empty when excluded.
	Group string
	// Tool is the full MCP tool name (e.g., "asaas_list_payments") when exposed,
	// or empty when excluded.
	Tool string
	// ExcludedReason explains why the operation is intentionally omitted from MCP.
	ExcludedReason string
}

// OperationCatalog returns the complete mapping of all 224 Asaas SDK
// operations (175 implemented across MCP tools + 49 excluded with explicit
// security, PCI, account-lifecycle, or binary-file justification).
func OperationCatalog() []CatalogEntry {
	return []CatalogEntry{
		// Accounts (15) — excluded: subaccount lifecycle, API keys, and escrow account administration.
		{Service: "Accounts", Method: "Create", ExcludedReason: "creates a subaccount and returns raw API keys and walletId"},
		{Service: "Accounts", Method: "CreateAccessToken", ExcludedReason: "creates and returns a raw API access key"},
		{Service: "Accounts", Method: "Delete", ExcludedReason: "closes/disables a subaccount (account lifecycle administration)"},
		{Service: "Accounts", Method: "DeleteAccessToken", ExcludedReason: "API key administration outside assistant scope"},
		{Service: "Accounts", Method: "FinishEscrow", ExcludedReason: "subaccount escrow administration outside assistant scope"},
		{Service: "Accounts", Method: "Get", ExcludedReason: "subaccount administration exposing walletId and account registration"},
		{Service: "Accounts", Method: "GetDefaultEscrowConfig", ExcludedReason: "subaccount escrow administration outside assistant scope"},
		{Service: "Accounts", Method: "GetEscrowConfig", ExcludedReason: "subaccount escrow administration outside assistant scope"},
		{Service: "Accounts", Method: "GetPaymentEscrow", ExcludedReason: "subaccount escrow administration outside assistant scope"},
		{Service: "Accounts", Method: "List", ExcludedReason: "subaccount administration outside assistant scope"},
		{Service: "Accounts", Method: "ListAccessTokens", ExcludedReason: "API key inventory administration outside assistant scope"},
		{Service: "Accounts", Method: "ResendActivationLink", ExcludedReason: "subaccount onboarding administration outside assistant scope"},
		{Service: "Accounts", Method: "SaveDefaultEscrowConfig", ExcludedReason: "modifies subaccount escrow configuration outside assistant scope"},
		{Service: "Accounts", Method: "SaveEscrowConfig", ExcludedReason: "modifies subaccount escrow configuration outside assistant scope"},
		{Service: "Accounts", Method: "UpdateAccessToken", ExcludedReason: "API key administration outside assistant scope"},

		// Anticipations (8) — 6 in "anticipations", 2 in isolated "money_out".
		{Service: "Anticipations", Method: "Cancel", Group: "money_out", Tool: "asaas_cancel_anticipation"},
		{Service: "Anticipations", Method: "Create", Group: "money_out", Tool: "asaas_create_anticipation"},
		{Service: "Anticipations", Method: "Get", Group: "anticipations", Tool: "asaas_anticipations_info"},
		{Service: "Anticipations", Method: "GetConfiguration", Group: "anticipations", Tool: "asaas_anticipations_info"},
		{Service: "Anticipations", Method: "Limits", Group: "anticipations", Tool: "asaas_anticipations_info"},
		{Service: "Anticipations", Method: "List", Group: "anticipations", Tool: "asaas_anticipations_info"},
		{Service: "Anticipations", Method: "Simulate", Group: "anticipations", Tool: "asaas_anticipations_info"},
		{Service: "Anticipations", Method: "UpdateConfiguration", Group: "anticipations", Tool: "asaas_update_anticipation_config"},

		// Bills (5) — 3 in "bills", 2 in isolated "money_out".
		{Service: "Bills", Method: "Cancel", Group: "money_out", Tool: "asaas_cancel_bill"},
		{Service: "Bills", Method: "Create", Group: "money_out", Tool: "asaas_pay_bill"},
		{Service: "Bills", Method: "Get", Group: "bills", Tool: "asaas_bills_info"},
		{Service: "Bills", Method: "List", Group: "bills", Tool: "asaas_bills_info"},
		{Service: "Bills", Method: "Simulate", Group: "bills", Tool: "asaas_bills_info"},

		// Chargebacks (3) — 2 in "chargebacks", 1 excluded (binary document upload).
		{Service: "Chargebacks", Method: "CreateDispute", ExcludedReason: "requires uploading binary dispute document files"},
		{Service: "Chargebacks", Method: "GetByPayment", Group: "chargebacks", Tool: "asaas_list_chargebacks"},
		{Service: "Chargebacks", Method: "List", Group: "chargebacks", Tool: "asaas_list_chargebacks"},

		// Checkouts (2) — group "checkouts".
		{Service: "Checkouts", Method: "Cancel", Group: "checkouts", Tool: "asaas_cancel_checkout"},
		{Service: "Checkouts", Method: "Create", Group: "checkouts", Tool: "asaas_create_checkout"},

		// CreditBureau (3) — group "credit_bureau".
		{Service: "CreditBureau", Method: "Create", Group: "credit_bureau", Tool: "asaas_create_credit_bureau_report"},
		{Service: "CreditBureau", Method: "Get", Group: "credit_bureau", Tool: "asaas_list_credit_bureau_reports"},
		{Service: "CreditBureau", Method: "List", Group: "credit_bureau", Tool: "asaas_list_credit_bureau_reports"},

		// CreditCards (3) — 2 in "payments", 1 excluded (raw card PAN/CVV).
		{Service: "CreditCards", Method: "GetPreAuthorizationConfig", Group: "payments", Tool: "asaas_get_payment_config"},
		{Service: "CreditCards", Method: "Tokenize", ExcludedReason: "accepts raw credit card number and CVV (never request card data via assistant)"},
		{Service: "CreditCards", Method: "UpdatePreAuthorizationConfig", Group: "payments", Tool: "asaas_update_card_pre_auth"},

		// Customers (7) — group "customers".
		{Service: "Customers", Method: "Create", Group: "customers", Tool: "asaas_create_customer"},
		{Service: "Customers", Method: "Delete", Group: "customers", Tool: "asaas_delete_customer"},
		{Service: "Customers", Method: "Get", Group: "customers", Tool: "asaas_get_customer"},
		{Service: "Customers", Method: "List", Group: "customers", Tool: "asaas_list_customers"},
		{Service: "Customers", Method: "ListNotifications", Group: "customers", Tool: "asaas_get_customer"},
		{Service: "Customers", Method: "Restore", Group: "customers", Tool: "asaas_restore_customer"},
		{Service: "Customers", Method: "Update", Group: "customers", Tool: "asaas_update_customer"},

		// Dunnings (9) — 7 in "dunnings", 2 excluded (binary document uploads).
		{Service: "Dunnings", Method: "Cancel", Group: "dunnings", Tool: "asaas_cancel_dunning"},
		{Service: "Dunnings", Method: "Create", ExcludedReason: "requires uploading binary legal/identity document files"},
		{Service: "Dunnings", Method: "Get", Group: "dunnings", Tool: "asaas_dunnings_info"},
		{Service: "Dunnings", Method: "List", Group: "dunnings", Tool: "asaas_dunnings_info"},
		{Service: "Dunnings", Method: "ListAvailablePayments", Group: "dunnings", Tool: "asaas_dunnings_info"},
		{Service: "Dunnings", Method: "ListHistory", Group: "dunnings", Tool: "asaas_dunnings_info"},
		{Service: "Dunnings", Method: "ListPartialPayments", Group: "dunnings", Tool: "asaas_dunnings_info"},
		{Service: "Dunnings", Method: "ResendDocuments", ExcludedReason: "requires uploading binary document files"},
		{Service: "Dunnings", Method: "Simulate", Group: "dunnings", Tool: "asaas_dunnings_info"},

		// Finance (4) — group "finance".
		{Service: "Finance", Method: "Balance", Group: "finance", Tool: "asaas_get_balance"},
		{Service: "Finance", Method: "ListTransactions", Group: "finance", Tool: "asaas_list_transactions"},
		{Service: "Finance", Method: "PaymentStatistics", Group: "finance", Tool: "asaas_payment_statistics"},
		{Service: "Finance", Method: "SplitStatistics", Group: "finance", Tool: "asaas_get_split_statistics"},

		// FiscalInfo (12) — 11 in "fiscal", 1 excluded (passwords & digital certificate file).
		{Service: "FiscalInfo", Method: "Get", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "GetMunicipalOptions", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "GetPreferences", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "ListFederalServiceCodes", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "ListNBSCodes", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "ListOperationIndicatorCodes", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "ListServices", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "ListTaxClassificationCodes", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "ListTaxSituationCodes", Group: "fiscal", Tool: "asaas_fiscal_info"},
		{Service: "FiscalInfo", Method: "Save", ExcludedReason: "accepts municipal tax password, access token, and digital certificate file"},
		{Service: "FiscalInfo", Method: "UpdateNationalPortal", Group: "fiscal", Tool: "asaas_update_fiscal_preferences"},
		{Service: "FiscalInfo", Method: "UpdatePreferences", Group: "fiscal", Tool: "asaas_update_fiscal_preferences"},

		// Installments (10) — 6 in "installments", 1 in "money_out", 3 excluded (card PAN/CVV, PDF file, walletId).
		{Service: "Installments", Method: "Create", Group: "installments", Tool: "asaas_create_installment"},
		{Service: "Installments", Method: "CreateWithCreditCard", ExcludedReason: "accepts raw credit card number and CVV"},
		{Service: "Installments", Method: "Delete", Group: "installments", Tool: "asaas_delete_installment"},
		{Service: "Installments", Method: "DeletePayments", Group: "installments", Tool: "asaas_delete_installment"},
		{Service: "Installments", Method: "Get", Group: "installments", Tool: "asaas_list_installments"},
		{Service: "Installments", Method: "List", Group: "installments", Tool: "asaas_list_installments"},
		{Service: "Installments", Method: "ListPayments", Group: "installments", Tool: "asaas_list_installments"},
		{Service: "Installments", Method: "PaymentBook", ExcludedReason: "downloads binary PDF payment book file"},
		{Service: "Installments", Method: "Refund", Group: "money_out", Tool: "asaas_refund_installment"},
		{Service: "Installments", Method: "UpdateSplits", ExcludedReason: "requires internal walletId values which are excluded from assistant scope"},

		// Invoices (6) — group "invoices".
		{Service: "Invoices", Method: "Authorize", Group: "invoices", Tool: "asaas_authorize_invoice"},
		{Service: "Invoices", Method: "Cancel", Group: "invoices", Tool: "asaas_cancel_invoice"},
		{Service: "Invoices", Method: "Create", Group: "invoices", Tool: "asaas_create_invoice"},
		{Service: "Invoices", Method: "Get", Group: "invoices", Tool: "asaas_list_invoices"},
		{Service: "Invoices", Method: "List", Group: "invoices", Tool: "asaas_list_invoices"},
		{Service: "Invoices", Method: "Update", Group: "invoices", Tool: "asaas_update_invoice"},

		// MobileRecharges (5) — 3 in "mobile_recharges", 2 in "money_out".
		{Service: "MobileRecharges", Method: "Cancel", Group: "money_out", Tool: "asaas_cancel_mobile_recharge"},
		{Service: "MobileRecharges", Method: "Create", Group: "money_out", Tool: "asaas_create_mobile_recharge"},
		{Service: "MobileRecharges", Method: "FindProvider", Group: "mobile_recharges", Tool: "asaas_mobile_recharges_info"},
		{Service: "MobileRecharges", Method: "Get", Group: "mobile_recharges", Tool: "asaas_mobile_recharges_info"},
		{Service: "MobileRecharges", Method: "List", Group: "mobile_recharges", Tool: "asaas_mobile_recharges_info"},

		// MyAccount (16) — 6 read-only in "account", 10 excluded (close/modify account, walletId, identity document files).
		{Service: "MyAccount", Method: "Delete", ExcludedReason: "permanently closes/disables the Asaas account"},
		{Service: "MyAccount", Method: "DeleteDocumentFile", ExcludedReason: "manages sensitive account identity document files"},
		{Service: "MyAccount", Method: "GetAccountNumber", Group: "account", Tool: "asaas_get_account_info"},
		{Service: "MyAccount", Method: "GetAccountOpeningPermission", Group: "account", Tool: "asaas_get_account_info"},
		{Service: "MyAccount", Method: "GetCommercialInfo", Group: "account", Tool: "asaas_get_account_info"},
		{Service: "MyAccount", Method: "GetDocumentFile", ExcludedReason: "returns account identity document files"},
		{Service: "MyAccount", Method: "GetFees", Group: "account", Tool: "asaas_get_account_info"},
		{Service: "MyAccount", Method: "GetPaymentCheckoutConfig", Group: "account", Tool: "asaas_get_account_info"},
		{Service: "MyAccount", Method: "GetStatus", Group: "account", Tool: "asaas_get_account_info"},
		{Service: "MyAccount", Method: "ListDocuments", ExcludedReason: "account onboarding document administration outside assistant scope"},
		{Service: "MyAccount", Method: "ListWallets", ExcludedReason: "exposes internal walletId values forbidden in MCP output"},
		{Service: "MyAccount", Method: "QueryAccountOpeningPermission", ExcludedReason: "triggers account onboarding permission mutation"},
		{Service: "MyAccount", Method: "SavePaymentCheckoutConfig", ExcludedReason: "modifies account checkout configuration and uploads logo files"},
		{Service: "MyAccount", Method: "UpdateCommercialInfo", ExcludedReason: "modifies account registration and commercial profile"},
		{Service: "MyAccount", Method: "UpdateDocumentFile", ExcludedReason: "uploads/replaces sensitive account identity document files"},
		{Service: "MyAccount", Method: "UploadDocument", ExcludedReason: "uploads sensitive account identity document files"},

		// Notifications (2) — group "customers".
		{Service: "Notifications", Method: "Update", Group: "customers", Tool: "asaas_update_notifications"},
		{Service: "Notifications", Method: "UpdateBatch", Group: "customers", Tool: "asaas_update_notifications"},

		// PaymentLinks (11) — 10 in "payment_links", 1 excluded (binary image upload).
		{Service: "PaymentLinks", Method: "Create", Group: "payment_links", Tool: "asaas_create_payment_link"},
		{Service: "PaymentLinks", Method: "Delete", Group: "payment_links", Tool: "asaas_delete_payment_link"},
		{Service: "PaymentLinks", Method: "DeleteImage", Group: "payment_links", Tool: "asaas_delete_payment_link"},
		{Service: "PaymentLinks", Method: "Get", Group: "payment_links", Tool: "asaas_list_payment_links"},
		{Service: "PaymentLinks", Method: "GetImage", Group: "payment_links", Tool: "asaas_list_payment_links"},
		{Service: "PaymentLinks", Method: "List", Group: "payment_links", Tool: "asaas_list_payment_links"},
		{Service: "PaymentLinks", Method: "ListImages", Group: "payment_links", Tool: "asaas_list_payment_links"},
		{Service: "PaymentLinks", Method: "Restore", Group: "payment_links", Tool: "asaas_restore_payment_link"},
		{Service: "PaymentLinks", Method: "SetMainImage", Group: "payment_links", Tool: "asaas_update_payment_link"},
		{Service: "PaymentLinks", Method: "Update", Group: "payment_links", Tool: "asaas_update_payment_link"},
		{Service: "PaymentLinks", Method: "UploadImage", ExcludedReason: "uploads binary image files"},

		// Payments (32) — 22 in "payments", 2 in "money_out", 8 excluded (raw card PAN/CVV & binary documents).
		{Service: "Payments", Method: "BillingInfo", Group: "payments", Tool: "asaas_get_payment"},
		{Service: "Payments", Method: "CaptureAuthorized", Group: "payments", Tool: "asaas_capture_payment"},
		{Service: "Payments", Method: "Create", Group: "payments", Tool: "asaas_create_payment"},
		{Service: "Payments", Method: "CreateWithCreditCard", ExcludedReason: "accepts raw credit card number and CVV"},
		{Service: "Payments", Method: "Delete", Group: "payments", Tool: "asaas_delete_payment"},
		{Service: "Payments", Method: "DeleteDocument", ExcludedReason: "manages binary payment document files"},
		{Service: "Payments", Method: "Get", Group: "payments", Tool: "asaas_get_payment"},
		{Service: "Payments", Method: "GetDocument", ExcludedReason: "returns binary payment document files"},
		{Service: "Payments", Method: "GetPaidSplit", Group: "payments", Tool: "asaas_list_splits"},
		{Service: "Payments", Method: "GetReceivedSplit", Group: "payments", Tool: "asaas_list_splits"},
		{Service: "Payments", Method: "IdentificationField", Group: "payments", Tool: "asaas_get_payment"},
		{Service: "Payments", Method: "Limits", Group: "payments", Tool: "asaas_get_payment_config"},
		{Service: "Payments", Method: "List", Group: "payments", Tool: "asaas_list_payments"},
		{Service: "Payments", Method: "ListContractualEffectRestrictions", Group: "payments", Tool: "asaas_get_payment_details"},
		{Service: "Payments", Method: "ListDocuments", ExcludedReason: "manages binary payment document files"},
		{Service: "Payments", Method: "ListPaidSplits", Group: "payments", Tool: "asaas_list_splits"},
		{Service: "Payments", Method: "ListReceivedSplits", Group: "payments", Tool: "asaas_list_splits"},
		{Service: "Payments", Method: "ListRefunds", Group: "payments", Tool: "asaas_get_payment_details"},
		{Service: "Payments", Method: "PayWithCard", ExcludedReason: "accepts raw credit card number and CVV"},
		{Service: "Payments", Method: "PayWithCreditCard", ExcludedReason: "accepts raw credit card number and CVV"},
		{Service: "Payments", Method: "PixQRCode", Group: "payments", Tool: "asaas_get_payment"},
		{Service: "Payments", Method: "ReceiveInCash", Group: "payments", Tool: "asaas_receive_payment_in_cash"},
		{Service: "Payments", Method: "Refund", Group: "money_out", Tool: "asaas_refund_payment"},
		{Service: "Payments", Method: "RefundBankSlip", Group: "money_out", Tool: "asaas_refund_payment"},
		{Service: "Payments", Method: "Restore", Group: "payments", Tool: "asaas_restore_payment"},
		{Service: "Payments", Method: "Simulate", Group: "payments", Tool: "asaas_simulate_payment"},
		{Service: "Payments", Method: "Status", Group: "payments", Tool: "asaas_get_payment"},
		{Service: "Payments", Method: "UndoReceivedInCash", Group: "payments", Tool: "asaas_undo_receive_in_cash"},
		{Service: "Payments", Method: "Update", Group: "payments", Tool: "asaas_update_payment"},
		{Service: "Payments", Method: "UpdateDocument", ExcludedReason: "manages binary payment document files"},
		{Service: "Payments", Method: "UploadDocument", ExcludedReason: "uploads binary payment document files"},
		{Service: "Payments", Method: "ViewingInfo", Group: "payments", Tool: "asaas_get_payment"},

		// Payments.Lean (11) — 9 in "payments", 1 in "money_out", 1 excluded (raw card PAN/CVV).
		{Service: "Payments.Lean", Method: "CaptureAuthorized", Group: "payments", Tool: "asaas_capture_payment"},
		{Service: "Payments.Lean", Method: "Create", Group: "payments", Tool: "asaas_create_payment"},
		{Service: "Payments.Lean", Method: "CreateWithCreditCard", ExcludedReason: "accepts raw credit card number and CVV"},
		{Service: "Payments.Lean", Method: "Delete", Group: "payments", Tool: "asaas_delete_payment"},
		{Service: "Payments.Lean", Method: "Get", Group: "payments", Tool: "asaas_get_payment"},
		{Service: "Payments.Lean", Method: "List", Group: "payments", Tool: "asaas_list_payments"},
		{Service: "Payments.Lean", Method: "ReceiveInCash", Group: "payments", Tool: "asaas_receive_payment_in_cash"},
		{Service: "Payments.Lean", Method: "Refund", Group: "money_out", Tool: "asaas_refund_payment"},
		{Service: "Payments.Lean", Method: "Restore", Group: "payments", Tool: "asaas_restore_payment"},
		{Service: "Payments.Lean", Method: "UndoReceivedInCash", Group: "payments", Tool: "asaas_undo_receive_in_cash"},
		{Service: "Payments.Lean", Method: "Update", Group: "payments", Tool: "asaas_update_payment"},

		// Pix (12) — 11 in "pix", 1 in "money_out".
		{Service: "Pix", Method: "CancelTransaction", Group: "pix", Tool: "asaas_delete_pix_resource"},
		{Service: "Pix", Method: "CreateKey", Group: "pix", Tool: "asaas_create_pix_key"},
		{Service: "Pix", Method: "CreateStaticQRCode", Group: "pix", Tool: "asaas_create_pix_qr_code"},
		{Service: "Pix", Method: "DecodeQRCode", Group: "pix", Tool: "asaas_pix_info"},
		{Service: "Pix", Method: "DeleteKey", Group: "pix", Tool: "asaas_delete_pix_resource"},
		{Service: "Pix", Method: "DeleteStaticQRCode", Group: "pix", Tool: "asaas_delete_pix_resource"},
		{Service: "Pix", Method: "GetKey", Group: "pix", Tool: "asaas_pix_info"},
		{Service: "Pix", Method: "GetTransaction", Group: "pix", Tool: "asaas_list_pix_transactions"},
		{Service: "Pix", Method: "ListKeys", Group: "pix", Tool: "asaas_pix_info"},
		{Service: "Pix", Method: "ListTransactions", Group: "pix", Tool: "asaas_list_pix_transactions"},
		{Service: "Pix", Method: "LookupExternalKey", Group: "pix", Tool: "asaas_pix_info"},
		{Service: "Pix", Method: "PayQRCode", Group: "money_out", Tool: "asaas_pay_pix_qr_code"},
		{Service: "Pix", Method: "TokenBucket", Group: "pix", Tool: "asaas_pix_info"},

		// Pix.Automatic (7) — group "pix".
		{Service: "Pix.Automatic", Method: "CancelAuthorization", Group: "pix", Tool: "asaas_manage_pix_automatic"},
		{Service: "Pix.Automatic", Method: "CreateAuthorization", Group: "pix", Tool: "asaas_manage_pix_automatic"},
		{Service: "Pix.Automatic", Method: "GetAuthorization", Group: "pix", Tool: "asaas_pix_automatic_info"},
		{Service: "Pix.Automatic", Method: "GetPaymentInstruction", Group: "pix", Tool: "asaas_pix_automatic_info"},
		{Service: "Pix.Automatic", Method: "ListAuthorizations", Group: "pix", Tool: "asaas_pix_automatic_info"},
		{Service: "Pix.Automatic", Method: "ListPaymentInstructions", Group: "pix", Tool: "asaas_pix_automatic_info"},
		{Service: "Pix.Automatic", Method: "RetryPaymentInstruction", Group: "pix", Tool: "asaas_manage_pix_automatic"},

		// Pix.Recurring (5) — group "pix".
		{Service: "Pix.Recurring", Method: "Cancel", Group: "pix", Tool: "asaas_cancel_pix_recurring"},
		{Service: "Pix.Recurring", Method: "CancelItem", Group: "pix", Tool: "asaas_cancel_pix_recurring"},
		{Service: "Pix.Recurring", Method: "Get", Group: "pix", Tool: "asaas_pix_recurring_info"},
		{Service: "Pix.Recurring", Method: "List", Group: "pix", Tool: "asaas_pix_recurring_info"},
		{Service: "Pix.Recurring", Method: "ListItems", Group: "pix", Tool: "asaas_pix_recurring_info"},

		// Sandbox (10) — 8 in "sandbox", 2 excluded (account approval/permission administration).
		{Service: "Sandbox", Method: "ApproveAccount", ExcludedReason: "modifies account approval status (account administration)"},
		{Service: "Sandbox", Method: "ConfirmPayment", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "ConfirmRefund", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "FailRefund", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "ForceOverdue", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "SimulateChargeback", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "SimulateChargebackDispute", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "SimulateChargebackDisputeLose", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "SimulateChargebackDisputeWin", Group: "sandbox", Tool: "asaas_sandbox_simulate"},
		{Service: "Sandbox", Method: "UpdateAccountOpeningPermissionStatus", ExcludedReason: "modifies account opening permission status (account administration)"},

		// Subscriptions (14) — 11 in "subscriptions", 3 excluded (raw card PAN/CVV & PDF file).
		{Service: "Subscriptions", Method: "Create", Group: "subscriptions", Tool: "asaas_create_subscription"},
		{Service: "Subscriptions", Method: "CreateInvoiceSettings", Group: "subscriptions", Tool: "asaas_save_subscription_invoice_settings"},
		{Service: "Subscriptions", Method: "CreateWithCreditCard", ExcludedReason: "accepts raw credit card number and CVV"},
		{Service: "Subscriptions", Method: "Delete", Group: "subscriptions", Tool: "asaas_delete_subscription"},
		{Service: "Subscriptions", Method: "DeleteInvoiceSettings", Group: "subscriptions", Tool: "asaas_delete_subscription_invoice_settings"},
		{Service: "Subscriptions", Method: "Get", Group: "subscriptions", Tool: "asaas_get_subscription"},
		{Service: "Subscriptions", Method: "GetInvoiceSettings", Group: "subscriptions", Tool: "asaas_get_subscription_invoice_settings"},
		{Service: "Subscriptions", Method: "List", Group: "subscriptions", Tool: "asaas_list_subscriptions"},
		{Service: "Subscriptions", Method: "ListInvoices", Group: "subscriptions", Tool: "asaas_get_subscription"},
		{Service: "Subscriptions", Method: "ListPayments", Group: "subscriptions", Tool: "asaas_get_subscription"},
		{Service: "Subscriptions", Method: "PaymentBook", ExcludedReason: "downloads binary PDF payment book file"},
		{Service: "Subscriptions", Method: "Update", Group: "subscriptions", Tool: "asaas_update_subscription"},
		{Service: "Subscriptions", Method: "UpdateCreditCard", ExcludedReason: "accepts raw credit card number and CVV"},
		{Service: "Subscriptions", Method: "UpdateInvoiceSettings", Group: "subscriptions", Tool: "asaas_save_subscription_invoice_settings"},

		// Transfers (5) — 2 in "finance", 2 in "money_out", 1 excluded (internal walletId).
		{Service: "Transfers", Method: "Cancel", Group: "money_out", Tool: "asaas_cancel_transfer"},
		{Service: "Transfers", Method: "Create", Group: "money_out", Tool: "asaas_create_transfer"},
		{Service: "Transfers", Method: "CreateInternal", ExcludedReason: "requires internal walletId destination which is excluded from assistant scope"},
		{Service: "Transfers", Method: "Get", Group: "finance", Tool: "asaas_list_transfers"},
		{Service: "Transfers", Method: "List", Group: "finance", Tool: "asaas_list_transfers"},

		// Webhooks (6) — isolated group "integrations".
		{Service: "Webhooks", Method: "Create", Group: "integrations", Tool: "asaas_create_webhook"},
		{Service: "Webhooks", Method: "Delete", Group: "integrations", Tool: "asaas_delete_webhook"},
		{Service: "Webhooks", Method: "Get", Group: "integrations", Tool: "asaas_list_webhooks"},
		{Service: "Webhooks", Method: "List", Group: "integrations", Tool: "asaas_list_webhooks"},
		{Service: "Webhooks", Method: "RemoveBackoff", Group: "integrations", Tool: "asaas_remove_webhook_backoff"},
		{Service: "Webhooks", Method: "Update", Group: "integrations", Tool: "asaas_update_webhook"},
	}
}
