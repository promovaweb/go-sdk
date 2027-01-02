package asaasmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// paymentAndCustomerTools returns optional tools for managing customers,
// payments, notifications, splits, payment limits, and card pre-authorization.
func paymentAndCustomerTools(accounts *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreateCustomer(accounts),
		toolUpdateCustomer(accounts),
		toolDeleteCustomer(accounts),
		toolRestoreCustomer(accounts),
		toolUpdateNotifications(accounts),
		toolCreatePayment(accounts),
		toolUpdatePayment(accounts),
		toolDeletePayment(accounts),
		toolRestorePayment(accounts),
		toolCapturePayment(accounts),
		toolReceivePaymentInCash(accounts),
		toolUndoReceiveInCash(accounts),
		toolSimulatePayment(accounts),
		toolGetPaymentDetails(accounts),
		toolListSplits(accounts),
		toolGetPaymentConfig(accounts),
		toolUpdateCardPreAuth(accounts),
	}
}

// fetchCustomerLabel retrieves a customer's name from Asaas and formats it as
// a sanitized single-line quoted label for confirmation previews.
func fetchCustomerLabel(ctx context.Context, acc Account, customerID string) (string, bool, error) {
	cust, _, err := acc.client.Customers.Get(ctx, customerID)
	if err != nil {
		return "", false, translateAsaasError(err)
	}
	name := quoteUntrustedPreviewLabel(cust.Name)
	return fmt.Sprintf("%s (%s)", customerID, name), cust.NotificationDisabled, nil
}

// fetchPaymentPreviewLines fetches a payment (standard or lean) and its
// customer name from Asaas so every payment action preview shows customer,
// value, due date, and current status instead of only a bare payment ID.
func fetchPaymentPreviewLines(ctx context.Context, acc Account, paymentID string, lean bool) (string, error) {
	if lean {
		lp, _, err := acc.client.Payments.Lean.Get(ctx, paymentID)
		if err != nil {
			return "", translateAsaasError(err)
		}
		custLabel, _, err := fetchCustomerLabel(ctx, acc, lp.CustomerID)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Customer: %s\nValue: %s\nDue date: %s\nCurrent status: %s",
			custLabel, formatMoneyWithWords(lp.Value), lp.DueDate.String(), lp.Status), nil
	}
	cur, _, err := acc.client.Payments.Get(ctx, paymentID)
	if err != nil {
		return "", translateAsaasError(err)
	}
	custLabel, _, err := fetchCustomerLabel(ctx, acc, cur.Customer)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Customer: %s\nValue: %s\nDue date: %s\nCurrent status: %s",
		custLabel, formatMoneyWithWords(cur.Value), cur.DueDate.String(), cur.Status), nil
}

// validateBillingType ensures billing_type is valid and never accepts
// raw credit card data through the assistant.
func validateBillingType(raw string) (asaas.BillingType, error) {
	bt := asaas.BillingType(strings.ToUpper(strings.TrimSpace(raw)))
	switch bt {
	case asaas.BillingTypePix, asaas.BillingTypeBoleto, asaas.BillingTypeUndefined, asaas.BillingTypeCreditCard:
		return bt, nil
	default:
		return "", &sdkmcp.ToolError{
			Code:    sdkmcp.CodeInvalidArguments,
			Message: fmt.Sprintf("Unsupported billing_type %q.", raw),
			Hint:    "Use PIX, BOLETO, CREDIT_CARD (hosted invoice only — never raw card details), or UNDEFINED.",
		}
	}
}

// toolCreateCustomer creates a customer with notifications disabled by default.
func toolCreateCustomer(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_customer",
		Description:         "Create a new Asaas customer. Customer notifications start OFF by default; pass notify_customer: true explicitly to enable Asaas billing notifications.",
		Group:               "customers",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["name","cpf_cnpj"],
			"properties":{
				"account":{"type":"string"},
				"name":{"type":"string"},
				"cpf_cnpj":{"type":"string"},
				"email":{"type":"string"},
				"phone":{"type":"string"},
				"mobile_phone":{"type":"string"},
				"external_reference":{"type":"string"},
				"observations":{"type":"string"},
				"notify_customer":{"type":"boolean","default":false,"description":"Enable Asaas notifications for this customer (default false)."}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create customer", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			name := argString(call.Arguments, "name")
			doc := argString(call.Arguments, "cpf_cnpj")
			if reqErr := requireNonEmpty("name", name); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			if reqErr := requireNonEmpty("cpf_cnpj", doc); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			notify := argBool(call.Arguments, "notify_customer")
			var b strings.Builder
			fmt.Fprintf(&b, "Create Asaas customer\nEnvironment: %s\nAccount: %s\nName: %s\nCPF/CNPJ: %s\nNotify customer: %v",
				acc.Environment, acc.Alias, quoteUntrustedPreviewLabel(name), sanitizePreviewSingleLine(doc, 32), notify)
			if email := argString(call.Arguments, "email"); email != "" {
				fmt.Fprintf(&b, "\nEmail: %s", quoteUntrustedPreviewLabel(email))
			}
			if phone := argString(call.Arguments, "phone"); phone != "" {
				fmt.Fprintf(&b, "\nPhone: %s", quoteUntrustedPreviewLabel(phone))
			}
			if mob := argString(call.Arguments, "mobile_phone"); mob != "" {
				fmt.Fprintf(&b, "\nMobile phone: %s", quoteUntrustedPreviewLabel(mob))
			}
			if ref := argString(call.Arguments, "external_reference"); ref != "" {
				fmt.Fprintf(&b, "\nExternal reference: %s", quoteUntrustedPreviewLabel(ref))
			}
			if obs := argString(call.Arguments, "observations"); obs != "" {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("OBSERVATIONS", obs))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			name := argString(call.Arguments, "name")
			doc := argString(call.Arguments, "cpf_cnpj")
			if reqErr := requireNonEmpty("name", name); reqErr != nil {
				return nil, reqErr
			}
			if reqErr := requireNonEmpty("cpf_cnpj", doc); reqErr != nil {
				return nil, reqErr
			}
			notify := argBool(call.Arguments, "notify_customer")
			disabled := !notify
			in := asaas.CustomerCreate{
				Name:                 name,
				CPFCNPJ:              doc,
				Email:                argStringPtr(call.Arguments, "email"),
				Phone:                argStringPtr(call.Arguments, "phone"),
				MobilePhone:          argStringPtr(call.Arguments, "mobile_phone"),
				ExternalReference:    argStringPtr(call.Arguments, "external_reference"),
				Observations:         argStringPtr(call.Arguments, "observations"),
				NotificationDisabled: &disabled,
			}
			cust, _, err := acc.client.Customers.Create(ctx, in)
			if err != nil {
				return nil, translateCreateError("customer", err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"customer":    projectCustomer(cust, true),
			}, nil
		},
	}
}

// toolUpdateCustomer updates only the specified fields of a customer (omitted fields preserved).
func toolUpdateCustomer(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_customer",
		Description:         "Update an existing customer. Omitted fields are preserved unchanged; only explicitly provided fields are modified.",
		Group:               "customers",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"},
				"name":{"type":"string"},
				"cpf_cnpj":{"type":"string"},
				"email":{"type":"string"},
				"phone":{"type":"string"},
				"mobile_phone":{"type":"string"},
				"external_reference":{"type":"string"},
				"observations":{"type":"string"},
				"notify_customer":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update customer", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Customers.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Update Asaas customer\nEnvironment: %s\nAccount: %s\nCustomer: %s (%s)",
				acc.Environment, acc.Alias, id, quoteUntrustedPreviewLabel(cur.Name))
			if v := argStringPtr(call.Arguments, "name"); v != nil {
				fmt.Fprintf(&b, "\nName: %s -> %s", quoteUntrustedPreviewLabel(cur.Name), quoteUntrustedPreviewLabel(*v))
			}
			if v := argStringPtr(call.Arguments, "cpf_cnpj"); v != nil {
				fmt.Fprintf(&b, "\nCPF/CNPJ: %s -> %s", sanitizePreviewSingleLine(cur.CPFCNPJ, 32), sanitizePreviewSingleLine(*v, 32))
			}
			if v := argStringPtr(call.Arguments, "email"); v != nil {
				fmt.Fprintf(&b, "\nEmail: %s -> %s", quoteUntrustedPreviewLabel(cur.Email), quoteUntrustedPreviewLabel(*v))
			}
			if v := argStringPtr(call.Arguments, "phone"); v != nil {
				fmt.Fprintf(&b, "\nPhone: %s -> %s", quoteUntrustedPreviewLabel(cur.Phone), quoteUntrustedPreviewLabel(*v))
			}
			if v := argStringPtr(call.Arguments, "mobile_phone"); v != nil {
				fmt.Fprintf(&b, "\nMobile phone: %s -> %s", quoteUntrustedPreviewLabel(cur.MobilePhone), quoteUntrustedPreviewLabel(*v))
			}
			if v := argStringPtr(call.Arguments, "external_reference"); v != nil {
				fmt.Fprintf(&b, "\nExternal reference: %s -> %s", quoteUntrustedPreviewLabel(cur.ExternalReference), quoteUntrustedPreviewLabel(*v))
			}
			if v := argBoolPtr(call.Arguments, "notify_customer"); v != nil {
				fmt.Fprintf(&b, "\nNotify customer: %v -> %v", !cur.NotificationDisabled, *v)
			}
			if v := argStringPtr(call.Arguments, "observations"); v != nil {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("OBSERVATIONS", *v))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", id); reqErr != nil {
				return nil, reqErr
			}
			cur, _, err := acc.client.Customers.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			in := asaas.CustomerUpdate{
				Name:                 &cur.Name,
				CPFCNPJ:              &cur.CPFCNPJ,
				Email:                &cur.Email,
				Phone:                &cur.Phone,
				MobilePhone:          &cur.MobilePhone,
				ExternalReference:    &cur.ExternalReference,
				Observations:         &cur.Observations,
				NotificationDisabled: &cur.NotificationDisabled,
			}
			if v := argStringPtr(call.Arguments, "name"); v != nil {
				in.Name = v
			}
			if v := argStringPtr(call.Arguments, "cpf_cnpj"); v != nil {
				in.CPFCNPJ = v
			}
			if v := argStringPtr(call.Arguments, "email"); v != nil {
				in.Email = v
			}
			if v := argStringPtr(call.Arguments, "phone"); v != nil {
				in.Phone = v
			}
			if v := argStringPtr(call.Arguments, "mobile_phone"); v != nil {
				in.MobilePhone = v
			}
			if v := argStringPtr(call.Arguments, "external_reference"); v != nil {
				in.ExternalReference = v
			}
			if v := argStringPtr(call.Arguments, "observations"); v != nil {
				in.Observations = v
			}
			if v := argBoolPtr(call.Arguments, "notify_customer"); v != nil {
				disabled := !*v
				in.NotificationDisabled = &disabled
			}
			updated, _, err := acc.client.Customers.Update(ctx, id, in)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"customer":    projectCustomer(updated, true),
			}, nil
		},
	}
}

// toolDeleteCustomer soft-deletes a customer with confirmation.
func toolDeleteCustomer(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_customer",
		Description:         "Delete (soft-delete) a customer by ID.",
		Group:               "customers",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete customer", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			label, _, err := fetchCustomerLabel(ctx, acc, id)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Delete Asaas customer\nEnvironment: %s\nAccount: %s\nCustomer: %s", acc.Environment, acc.Alias, label)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", id); reqErr != nil {
				return nil, reqErr
			}
			res, _, err := acc.client.Customers.Delete(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"id":          res.ID,
				"deleted":     res.Deleted,
			}, nil
		},
	}
}

// toolRestoreCustomer restores a soft-deleted customer.
func toolRestoreCustomer(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "restore_customer",
		Description:         "Restore a previously deleted customer by ID.",
		Group:               "customers",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Restore customer", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			label, _, err := fetchCustomerLabel(ctx, acc, id)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Restore Asaas customer\nEnvironment: %s\nAccount: %s\nCustomer: %s", acc.Environment, acc.Alias, label)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", id); reqErr != nil {
				return nil, reqErr
			}
			cust, _, err := acc.client.Customers.Restore(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"customer":    projectCustomer(cust, true),
			}, nil
		},
	}
}

// toolUpdateNotifications updates single or batch customer notification rules.
func toolUpdateNotifications(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_notifications",
		Description:         "Update one notification rule (notification_id) or batch-update notification rules for a customer (customer_id + notifications list).",
		Group:               "customers",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id","notification_id"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"},
				"notification_id":{"type":"string"},
				"batch":{"type":"boolean","default":false},
				"enabled":{"type":"boolean"},
				"email_enabled_for_customer":{"type":"boolean"},
				"sms_enabled_for_customer":{"type":"boolean"},
				"whatsapp_enabled_for_customer":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update customer notifications", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			nid := argString(call.Arguments, "notification_id")
			cid := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", cid); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			if reqErr := requireNonEmpty("notification_id", nid); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			custLabel, _, err := fetchCustomerLabel(ctx, acc, cid)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Update Asaas customer notifications\nEnvironment: %s\nAccount: %s\nCustomer: %s\nNotification ID: %s\nBatch: %v",
				acc.Environment, acc.Alias, custLabel, nid, argBool(call.Arguments, "batch"))
			if v := argBoolPtr(call.Arguments, "enabled"); v != nil {
				fmt.Fprintf(&b, "\nEnabled: %v", *v)
			}
			if v := argBoolPtr(call.Arguments, "email_enabled_for_customer"); v != nil {
				fmt.Fprintf(&b, "\nEmail to customer: %v", *v)
			}
			if v := argBoolPtr(call.Arguments, "sms_enabled_for_customer"); v != nil {
				fmt.Fprintf(&b, "\nSMS to customer: %v", *v)
			}
			if v := argBoolPtr(call.Arguments, "whatsapp_enabled_for_customer"); v != nil {
				fmt.Fprintf(&b, "\nWhatsApp to customer: %v", *v)
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			nid := argString(call.Arguments, "notification_id")
			cid := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", cid); reqErr != nil {
				return nil, reqErr
			}
			if reqErr := requireNonEmpty("notification_id", nid); reqErr != nil {
				return nil, reqErr
			}
			if argBool(call.Arguments, "batch") {
				res, _, bErr := acc.client.Notifications.UpdateBatch(ctx, asaas.NotificationBatchUpdate{
					Customer: cid,
					Notifications: []asaas.NotificationBatchItem{{
						ID:                         nid,
						Enabled:                    argBoolPtr(call.Arguments, "enabled"),
						EmailEnabledForCustomer:    argBoolPtr(call.Arguments, "email_enabled_for_customer"),
						SMSEnabledForCustomer:      argBoolPtr(call.Arguments, "sms_enabled_for_customer"),
						WhatsAppEnabledForCustomer: argBoolPtr(call.Arguments, "whatsapp_enabled_for_customer"),
					}},
				})
				if bErr != nil {
					return nil, translateAsaasError(bErr)
				}
				return map[string]any{
					"account":       acc.Alias,
					"environment":   string(acc.Environment),
					"notifications": res.Notifications,
				}, nil
			}
			updated, _, err := acc.client.Notifications.Update(ctx, nid, asaas.NotificationUpdate{
				Enabled:                    argBoolPtr(call.Arguments, "enabled"),
				EmailEnabledForCustomer:    argBoolPtr(call.Arguments, "email_enabled_for_customer"),
				SMSEnabledForCustomer:      argBoolPtr(call.Arguments, "sms_enabled_for_customer"),
				WhatsAppEnabledForCustomer: argBoolPtr(call.Arguments, "whatsapp_enabled_for_customer"),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":      acc.Alias,
				"environment":  string(acc.Environment),
				"notification": updated,
			}, nil
		},
	}
}

// toolCreatePayment creates a payment with confirmation showing customer name
// fetched from the API, value, due date, billing type, and notification state.
func toolCreatePayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_payment",
		Description:         "Create a new payment (Pix, boleto, or hosted invoice). Always requires confirmation showing customer name fetched from Asaas, value, due date, billing type, and whether the customer will be notified (notifications default to OFF).",
		Group:               "payments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id","billing_type","value","due_date"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"},
				"billing_type":{"type":"string","enum":["PIX","BOLETO","CREDIT_CARD","UNDEFINED"]},
				"value":{"type":"string","description":"Positive BRL amount string, e.g. 150.00"},
				"due_date":{"type":"string","description":"Due date YYYY-MM-DD"},
				"description":{"type":"string"},
				"external_reference":{"type":"string"},
				"notify_customer":{"type":"boolean","default":false,"description":"Must be true explicitly if the customer has Asaas notifications enabled."},
				"lean":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create payment", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cid := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", cid); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			bt, err := validateBillingType(argString(call.Arguments, "billing_type"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			due, _, err := parseDateArg(call.Arguments, "due_date", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			label, notifDisabled, err := fetchCustomerLabel(ctx, acc, cid)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			notifyArg := argBool(call.Arguments, "notify_customer")
			if !notifDisabled && !notifyArg {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{
					Code:    "customer_notifications_enabled",
					Message: "This customer has Asaas notifications enabled, so creating a payment will notify them.",
					Hint:    "Pass notify_customer: true explicitly if you want Asaas to notify the customer, or disable notifications on the customer first.",
				}
			}
			notifyText := "no (customer notifications disabled)"
			if notifyArg && !notifDisabled {
				notifyText = "YES (customer will be notified by Asaas)"
			} else if notifyArg && notifDisabled {
				notifyText = "no (notify_customer=true requested, but customer has notifications disabled in Asaas)"
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Create Asaas payment\nEnvironment: %s\nAccount: %s\nCustomer: %s\nValue: %s\nDue date: %s\nBilling type: %s\nNotify customer: %s",
				acc.Environment, acc.Alias, label, formatMoneyWithWords(val), due.String(), bt, notifyText)
			if ref := argString(call.Arguments, "external_reference"); ref != "" {
				fmt.Fprintf(&b, "\nExternal reference: %s", quoteUntrustedPreviewLabel(ref))
			}
			if argBool(call.Arguments, "lean") {
				b.WriteString("\nEndpoint: lean")
			}
			if desc := argString(call.Arguments, "description"); desc != "" {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("DESCRIPTION", desc))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			cid := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", cid); reqErr != nil {
				return nil, reqErr
			}
			bt, err := validateBillingType(argString(call.Arguments, "billing_type"))
			if err != nil {
				return nil, err
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return nil, err
			}
			due, _, err := parseDateArg(call.Arguments, "due_date", true)
			if err != nil {
				return nil, err
			}
			_, notifDisabled, err := fetchCustomerLabel(ctx, acc, cid)
			if err != nil {
				return nil, err
			}
			if !notifDisabled && !argBool(call.Arguments, "notify_customer") {
				return nil, &sdkmcp.ToolError{
					Code:    "customer_notifications_enabled",
					Message: "This customer has Asaas notifications enabled, so creating a payment will notify them.",
					Hint:    "Pass notify_customer: true explicitly if you want Asaas to notify the customer, or disable notifications on the customer first.",
				}
			}
			in := asaas.PaymentCreate{
				Customer:          cid,
				BillingType:       bt,
				Value:             val,
				DueDate:           due,
				Description:       argStringPtr(call.Arguments, "description"),
				ExternalReference: argStringPtr(call.Arguments, "external_reference"),
			}
			if argBool(call.Arguments, "lean") {
				lp, _, lErr := acc.client.Payments.Lean.Create(ctx, in)
				if lErr != nil {
					return nil, translateCreateError("payment", lErr)
				}
				return map[string]any{
					"account":     acc.Alias,
					"environment": string(acc.Environment),
					"payment":     projectLeanPayment(lp),
				}, nil
			}
			p, _, err := acc.client.Payments.Create(ctx, in)
			if err != nil {
				return nil, translateCreateError("payment", err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"payment":     projectPayment(p),
			}, nil
		},
	}
}

// toolUpdatePayment updates a payment using read-modify-write so omitted fields
// are never erased, with full confirmation preview.
func toolUpdatePayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_payment",
		Description:         "Update an existing payment. Omitted fields are preserved from the current payment. Always requires confirmation showing customer name from Asaas, value, due date, billing type, and notification state.",
		Group:               "payments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"billing_type":{"type":"string","enum":["PIX","BOLETO","CREDIT_CARD","UNDEFINED"]},
				"value":{"type":"string"},
				"due_date":{"type":"string"},
				"description":{"type":"string"},
				"external_reference":{"type":"string"},
				"notify_customer":{"type":"boolean","default":false},
				"lean":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update payment", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Payments.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			label, notifDisabled, err := fetchCustomerLabel(ctx, acc, cur.Customer)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			notifyArg := argBool(call.Arguments, "notify_customer")
			if !notifDisabled && !notifyArg {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{
					Code:    "customer_notifications_enabled",
					Message: "This customer has Asaas notifications enabled, so updating the payment will notify them.",
					Hint:    "Pass notify_customer: true explicitly if you want Asaas to notify the customer.",
				}
			}
			bt := cur.BillingType
			if raw := argString(call.Arguments, "billing_type"); raw != "" {
				var bErr error
				bt, bErr = validateBillingType(raw)
				if bErr != nil {
					return sdkmcp.Preview{}, bErr
				}
			}
			val := cur.Value
			if parsed, ok, pErr := parseMoneyArg(call.Arguments, "value", false); pErr != nil {
				return sdkmcp.Preview{}, pErr
			} else if ok {
				val = parsed
			}
			due := cur.DueDate
			if parsed, ok, dErr := parseDateArg(call.Arguments, "due_date", false); dErr != nil {
				return sdkmcp.Preview{}, dErr
			} else if ok {
				due = parsed
			}
			notifyText := "no (customer notifications disabled)"
			if notifyArg && !notifDisabled {
				notifyText = "YES (customer will be notified by Asaas)"
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Update Asaas payment %s\nEnvironment: %s\nAccount: %s\nCustomer: %s\nCurrent status: %s\nNotify customer: %s",
				id, acc.Environment, acc.Alias, label, cur.Status, notifyText)
			var unchanged []string
			if val.Minor() != cur.Value.Minor() {
				fmt.Fprintf(&b, "\nValue: %s -> %s", formatMoneyBRL(cur.Value), formatMoneyWithWords(val))
			} else {
				unchanged = append(unchanged, "value ("+formatMoneyBRL(cur.Value)+")")
			}
			if due.String() != cur.DueDate.String() {
				fmt.Fprintf(&b, "\nDue date: %s -> %s", cur.DueDate.String(), due.String())
			} else {
				unchanged = append(unchanged, "due_date ("+cur.DueDate.String()+")")
			}
			if bt != cur.BillingType {
				fmt.Fprintf(&b, "\nBilling type: %s -> %s", cur.BillingType, bt)
			} else {
				unchanged = append(unchanged, "billing_type ("+string(cur.BillingType)+")")
			}
			if len(unchanged) > 0 {
				fmt.Fprintf(&b, "\nUnchanged: %s", strings.Join(unchanged, ", "))
			}
			if ref := argStringPtr(call.Arguments, "external_reference"); ref != nil && *ref != cur.ExternalReference {
				fmt.Fprintf(&b, "\nExternal reference: %s -> %s", quoteUntrustedPreviewLabel(cur.ExternalReference), quoteUntrustedPreviewLabel(*ref))
			}
			if argBool(call.Arguments, "lean") {
				b.WriteString("\nEndpoint: lean")
			}
			if desc := argStringPtr(call.Arguments, "description"); desc != nil && *desc != cur.Description {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("DESCRIPTION", *desc))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			cur, _, err := acc.client.Payments.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			_, notifDisabled, err := fetchCustomerLabel(ctx, acc, cur.Customer)
			if err != nil {
				return nil, err
			}
			if !notifDisabled && !argBool(call.Arguments, "notify_customer") {
				return nil, &sdkmcp.ToolError{
					Code:    "customer_notifications_enabled",
					Message: "This customer has Asaas notifications enabled, so updating the payment will notify them.",
					Hint:    "Pass notify_customer: true explicitly if you want Asaas to notify the customer.",
				}
			}
			in := asaas.PaymentUpdate{
				BillingType:       cur.BillingType,
				Value:             cur.Value,
				DueDate:           cur.DueDate,
				Description:       &cur.Description,
				ExternalReference: &cur.ExternalReference,
				PostalService:     &cur.PostalService,
			}
			if raw := argString(call.Arguments, "billing_type"); raw != "" {
				bt, bErr := validateBillingType(raw)
				if bErr != nil {
					return nil, bErr
				}
				in.BillingType = bt
			}
			if parsed, ok, pErr := parseMoneyArg(call.Arguments, "value", false); pErr != nil {
				return nil, pErr
			} else if ok {
				in.Value = parsed
			}
			if parsed, ok, dErr := parseDateArg(call.Arguments, "due_date", false); dErr != nil {
				return nil, dErr
			} else if ok {
				in.DueDate = parsed
			}
			if v := argStringPtr(call.Arguments, "description"); v != nil {
				in.Description = v
			}
			if v := argStringPtr(call.Arguments, "external_reference"); v != nil {
				in.ExternalReference = v
			}
			if argBool(call.Arguments, "lean") {
				lp, _, lErr := acc.client.Payments.Lean.Update(ctx, id, in)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				return map[string]any{
					"account":     acc.Alias,
					"environment": string(acc.Environment),
					"payment":     projectLeanPayment(lp),
				}, nil
			}
			updated, _, err := acc.client.Payments.Update(ctx, id, in)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"payment":     projectPayment(updated),
			}, nil
		},
	}
}

// toolDeletePayment deletes a payment with confirmation.
func toolDeletePayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_payment",
		Description:         "Delete (soft-delete) a payment by ID.",
		Group:               "payments",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"lean":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete payment", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			lean := argBool(call.Arguments, "lean")
			details, err := fetchPaymentPreviewLines(ctx, acc, id, lean)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Delete Asaas payment %s\nEnvironment: %s\nAccount: %s\n%s\nLean: %v",
				id, acc.Environment, acc.Alias, details, lean)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			if argBool(call.Arguments, "lean") {
				res, _, lErr := acc.client.Payments.Lean.Delete(ctx, id)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
			}
			res, _, err := acc.client.Payments.Delete(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
		},
	}
}

// toolRestorePayment restores a soft-deleted payment.
func toolRestorePayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "restore_payment",
		Description:         "Restore a previously deleted payment by ID.",
		Group:               "payments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"lean":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Restore payment", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			lean := argBool(call.Arguments, "lean")
			details, err := fetchPaymentPreviewLines(ctx, acc, id, lean)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Restore Asaas payment %s\nEnvironment: %s\nAccount: %s\n%s\nLean: %v",
				id, acc.Environment, acc.Alias, details, lean)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			if argBool(call.Arguments, "lean") {
				lp, _, lErr := acc.client.Payments.Lean.Restore(ctx, id)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectLeanPayment(lp)}, nil
			}
			p, _, err := acc.client.Payments.Restore(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
		},
	}
}

// toolCapturePayment captures a pre-authorized credit card payment.
func toolCapturePayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "capture_payment",
		Description:         "Capture a previously pre-authorized payment. Network/5xx errors return uncertain_outcome without automatic retry.",
		Group:               "payments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"lean":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Capture pre-authorized payment", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			lean := argBool(call.Arguments, "lean")
			details, err := fetchPaymentPreviewLines(ctx, acc, id, lean)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Capture pre-authorized Asaas payment %s\nEnvironment: %s\nAccount: %s\n%s\nLean: %v",
				id, acc.Environment, acc.Alias, details, lean)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			if argBool(call.Arguments, "lean") {
				lp, _, lErr := acc.client.Payments.Lean.CaptureAuthorized(ctx, id)
				if lErr != nil {
					return nil, translateMoneyError(lErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectLeanPayment(lp)}, nil
			}
			p, _, err := acc.client.Payments.CaptureAuthorized(ctx, id)
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
		},
	}
}

// toolReceivePaymentInCash marks a payment as received in cash outside Asaas.
func toolReceivePaymentInCash(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "receive_payment_in_cash",
		Description:         "Mark a payment as received in cash outside Asaas. Customer notification defaults to false and must be explicitly enabled.",
		Group:               "payments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"payment_date":{"type":"string","description":"YYYY-MM-DD"},
				"value":{"type":"string"},
				"notify_customer":{"type":"boolean","default":false},
				"lean":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Mark payment received in cash", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			lean := argBool(call.Arguments, "lean")
			details, err := fetchPaymentPreviewLines(ctx, acc, id, lean)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Mark Asaas payment %s as received in cash\nEnvironment: %s\nAccount: %s\n%s\nNotify customer: %v\nLean: %v",
				id, acc.Environment, acc.Alias, details, argBool(call.Arguments, "notify_customer"), lean)
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return sdkmcp.Preview{}, mErr
			} else if ok {
				fmt.Fprintf(&b, "\nReceived amount override: %s", formatMoneyWithWords(v))
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "payment_date", false); dErr != nil {
				return sdkmcp.Preview{}, dErr
			} else if ok {
				fmt.Fprintf(&b, "\nPayment date: %s", d.String())
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			notify := argBool(call.Arguments, "notify_customer")
			in := asaas.PaymentReceiveInCash{NotifyCustomer: &notify}
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return nil, mErr
			} else if ok {
				in.Value = &v
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "payment_date", false); dErr != nil {
				return nil, dErr
			} else if ok {
				in.PaymentDate = &d
			}
			if argBool(call.Arguments, "lean") {
				lp, _, lErr := acc.client.Payments.Lean.ReceiveInCash(ctx, id, in)
				if lErr != nil {
					return nil, translateCreateError("receive-in-cash confirmation", lErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectLeanPayment(lp)}, nil
			}
			p, _, err := acc.client.Payments.ReceiveInCash(ctx, id, in)
			if err != nil {
				return nil, translateCreateError("receive-in-cash confirmation", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
		},
	}
}

// toolUndoReceiveInCash reverts a cash-received payment back to pending/overdue.
func toolUndoReceiveInCash(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "undo_receive_in_cash",
		Description:         "Undo a previous receive-in-cash confirmation on a payment.",
		Group:               "payments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"lean":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Undo payment received in cash", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			lean := argBool(call.Arguments, "lean")
			details, err := fetchPaymentPreviewLines(ctx, acc, id, lean)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Undo receive-in-cash on payment %s\nEnvironment: %s\nAccount: %s\n%s\nLean: %v",
				id, acc.Environment, acc.Alias, details, lean)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			if argBool(call.Arguments, "lean") {
				lp, _, lErr := acc.client.Payments.Lean.UndoReceivedInCash(ctx, id)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectLeanPayment(lp)}, nil
			}
			p, _, err := acc.client.Payments.UndoReceivedInCash(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
		},
	}
}

// toolSimulatePayment simulates fees and net amounts for a payment (read-only).
func toolSimulatePayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "simulate_payment",
		Description: "Simulate Asaas fees and net settlement amounts for a payment value and billing types without creating a charge.",
		Group:       "payments",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["value","billing_types"],
			"properties":{
				"account":{"type":"string"},
				"value":{"type":"string"},
				"installment_count":{"type":"integer","minimum":1},
				"billing_types":{"type":"array","items":{"type":"string"}}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Simulate payment fees"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return nil, err
			}
			rawTypes := argStringSlice(call.Arguments, "billing_types")
			if len(rawTypes) == 0 {
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "billing_types must contain at least one billing type.", Hint: "Pass e.g. [\"PIX\", \"BOLETO\"]."}
			}
			bts := make([]asaas.BillingType, 0, len(rawTypes))
			for _, rt := range rawTypes {
				bts = append(bts, asaas.BillingType(strings.ToUpper(rt)))
			}
			in := asaas.PaymentSimulateRequest{
				Value:        val,
				BillingTypes: bts,
			}
			if ic := argInt(call.Arguments, "installment_count", 0); ic > 0 {
				in.InstallmentCount = &ic
			}
			sim, _, err := acc.client.Payments.Simulate(ctx, in)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"simulation":  sim,
			}, nil
		},
	}
}

// toolGetPaymentDetails reads refunds or contractual effect restrictions for a payment.
func toolGetPaymentDetails(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_payment_details",
		Description: "Read additional details for a payment: kind=\"refunds\" or kind=\"restrictions\" (contractual effect restrictions).",
		Group:       "payments",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id","kind"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"kind":{"type":"string","enum":["refunds","restrictions"]}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get payment refunds or restrictions"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "refunds":
				page, _, err := acc.client.Payments.ListRefunds(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data}, nil
			case "restrictions":
				page, _, err := acc.client.Payments.ListContractualEffectRestrictions(ctx, id, asaas.ListOptions{Limit: 50})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind (expected refunds or restrictions).", Hint: "Use kind=\"refunds\" or kind=\"restrictions\"."}
			}
		},
	}
}

// projectSplitRecord strips walletId from split records before returning them.
func projectSplitRecord(s asaas.PaymentSplitRecord) map[string]any {
	out := map[string]any{
		"id":         s.ID,
		"status":     s.Status,
		"fixedValue": s.FixedValue,
	}
	if s.TotalValue != nil && s.TotalValue.Currency() != "" {
		out["total_value"] = s.TotalValue.String()
	}
	if s.Description != "" {
		out["description"] = untrusted("split.description", s.Description)
	}
	return out
}

// toolListSplits lists or inspects paid/received splits without exposing walletId.
func toolListSplits(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_splits",
		Description: "List or inspect paid or received payment splits (direction: paid or received). Never exposes walletId.",
		Group:       "payments",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["direction"],
			"properties":{
				"account":{"type":"string"},
				"direction":{"type":"string","enum":["paid","received"]},
				"split_id":{"type":"string"},
				"payment_id":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect payment splits"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			dir := strings.ToLower(argString(call.Arguments, "direction"))
			splitID := argString(call.Arguments, "split_id")
			opts := asaas.SplitListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				PaymentID: argString(call.Arguments, "payment_id"),
			}
			switch dir {
			case "paid":
				if splitID != "" {
					rec, _, gErr := acc.client.Payments.GetPaidSplit(ctx, splitID)
					if gErr != nil {
						return nil, translateAsaasError(gErr)
					}
					return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "split": projectSplitRecord(rec)}, nil
				}
				page, _, lErr := acc.client.Payments.ListPaidSplits(ctx, opts)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				items := make([]map[string]any, 0, len(page.Data))
				for _, rec := range page.Data {
					items = append(items, projectSplitRecord(rec))
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": items, "has_more": page.HasMore}, nil
			case "received":
				if splitID != "" {
					rec, _, gErr := acc.client.Payments.GetReceivedSplit(ctx, splitID)
					if gErr != nil {
						return nil, translateAsaasError(gErr)
					}
					return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "split": projectSplitRecord(rec)}, nil
				}
				page, _, lErr := acc.client.Payments.ListReceivedSplits(ctx, opts)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				items := make([]map[string]any, 0, len(page.Data))
				for _, rec := range page.Data {
					items = append(items, projectSplitRecord(rec))
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": items, "has_more": page.HasMore}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid direction (expected paid or received).", Hint: "Use direction=\"paid\" or direction=\"received\"."}
			}
		},
	}
}

// toolGetPaymentConfig reads payment limits or credit card pre-authorization config.
func toolGetPaymentConfig(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_payment_config",
		Description: "Read payment creation limits (kind=\"limits\") or credit card pre-authorization configuration (kind=\"card_pre_auth\").",
		Group:       "payments",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["limits","card_pre_auth"]}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get payment configuration"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "limits":
				lim, _, err := acc.client.Payments.Limits(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "limits": lim}, nil
			case "card_pre_auth":
				cfg, _, err := acc.client.CreditCards.GetPreAuthorizationConfig(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "pre_authorization": cfg}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind (expected limits or card_pre_auth).", Hint: "Use kind=\"limits\" or kind=\"card_pre_auth\"."}
			}
		},
	}
}

// toolUpdateCardPreAuth updates credit card pre-authorization expiration days.
func toolUpdateCardPreAuth(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_card_pre_auth",
		Description:         "Update credit card pre-authorization days_to_expire configuration on the account.",
		Group:               "payments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["days_to_expire"],
			"properties":{
				"account":{"type":"string"},
				"days_to_expire":{"type":"integer","minimum":1}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update card pre-authorization config", true),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			days := argInt(call.Arguments, "days_to_expire", 0)
			if days <= 0 {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "days_to_expire must be a positive integer.", Hint: "Pass a positive integer for days_to_expire."}
			}
			return makePreview(acc, fmt.Sprintf("Update credit card pre-authorization config\nEnvironment: %s\nAccount: %s\nDays to expire: %d", acc.Environment, acc.Alias, days)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			days := argInt(call.Arguments, "days_to_expire", 0)
			if days <= 0 {
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "days_to_expire must be a positive integer.", Hint: "Pass a positive integer for days_to_expire."}
			}
			updated, _, err := acc.client.CreditCards.UpdatePreAuthorizationConfig(ctx, asaas.CreditCardPreAuthorizationConfig{
				DaysToExpire: days,
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "pre_authorization": updated}, nil
		},
	}
}
