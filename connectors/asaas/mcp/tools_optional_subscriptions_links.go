package asaasmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// subscriptionAndLinkTools returns optional tools for installments,
// subscriptions, payment links, and checkouts.
func subscriptionAndLinkTools(accounts *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreateInstallment(accounts),
		toolDeleteInstallment(accounts),
		toolCreateSubscription(accounts),
		toolUpdateSubscription(accounts),
		toolDeleteSubscription(accounts),
		toolGetSubscriptionInvoiceSettings(accounts),
		toolSaveSubscriptionInvoiceSettings(accounts),
		toolDeleteSubscriptionInvoiceSettings(accounts),
		toolListPaymentLinks(accounts),
		toolCreatePaymentLink(accounts),
		toolUpdatePaymentLink(accounts),
		toolDeletePaymentLink(accounts),
		toolRestorePaymentLink(accounts),
		toolCreateCheckout(accounts),
		toolCancelCheckout(accounts),
	}
}

// toolCreateInstallment creates an installment plan with confirmation.
func toolCreateInstallment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_installment",
		Description:         "Create an installment plan for a customer. Always requires confirmation showing customer name fetched from Asaas, parcel count, value, due date, and billing type.",
		Group:               "installments",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id","installment_count","billing_type","due_date","value"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"},
				"installment_count":{"type":"integer","minimum":2},
				"billing_type":{"type":"string","enum":["PIX","BOLETO","CREDIT_CARD","UNDEFINED"]},
				"value":{"type":"string","description":"Per-parcel BRL amount."},
				"due_date":{"type":"string","description":"First due date YYYY-MM-DD."},
				"description":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create installment plan", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cid := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", cid); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			count := argInt(call.Arguments, "installment_count", 0)
			if count < 2 {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "installment_count must be at least 2.", Hint: "Provide an integer >= 2."}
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
			label, _, err := fetchCustomerLabel(ctx, acc, cid)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Create Asaas installment plan\nEnvironment: %s\nAccount: %s\nCustomer: %s\nParcels: %d x %s\nFirst due date: %s\nBilling type: %s",
				acc.Environment, acc.Alias, label, count, formatMoneyWithWords(val), due.String(), bt)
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
			count := argInt(call.Arguments, "installment_count", 0)
			if count < 2 {
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "installment_count must be at least 2.", Hint: "Provide an integer >= 2."}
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
			inst, _, err := acc.client.Installments.Create(ctx, asaas.InstallmentCreate{
				Customer:         cid,
				InstallmentCount: count,
				BillingType:      bt,
				Value:            &val,
				DueDate:          due,
				Description:      argStringPtr(call.Arguments, "description"),
			})
			if err != nil {
				return nil, translateCreateError("installment", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "installment_id": inst.ID, "value": inst.Value.String()}, nil
		},
	}
}

// toolDeleteInstallment deletes an installment plan or only its pending payments.
func toolDeleteInstallment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_installment",
		Description:         "Delete an installment plan (payments_only: false) or delete only its unpaid payments (payments_only: true).",
		Group:               "installments",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["installment_id"],
			"properties":{
				"account":{"type":"string"},
				"installment_id":{"type":"string"},
				"payments_only":{"type":"boolean","default":false}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete installment plan", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "installment_id")
			if reqErr := requireNonEmpty("installment_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			inst, _, err := acc.client.Installments.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			custLabel, _, err := fetchCustomerLabel(ctx, acc, inst.Customer)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Delete Asaas installment %s\nEnvironment: %s\nAccount: %s\nCustomer: %s\nValue: %s\nPayments only: %v",
				id, acc.Environment, acc.Alias, custLabel, formatMoneyWithWords(inst.Value), argBool(call.Arguments, "payments_only"))), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "installment_id")
			if reqErr := requireNonEmpty("installment_id", id); reqErr != nil {
				return nil, reqErr
			}
			if argBool(call.Arguments, "payments_only") {
				res, _, pErr := acc.client.Installments.DeletePayments(ctx, id)
				if pErr != nil {
					return nil, translateAsaasError(pErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "result": res}, nil
			}
			res, _, err := acc.client.Installments.Delete(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
		},
	}
}

// toolCreateSubscription creates a recurring subscription with confirmation.
func toolCreateSubscription(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_subscription",
		Description:         "Create a recurring subscription for a customer. Always requires confirmation showing customer name fetched from Asaas, recurring value, cycle, next due date, and billing type.",
		Group:               "subscriptions",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id","billing_type","value","next_due_date","cycle"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"},
				"billing_type":{"type":"string","enum":["PIX","BOLETO","CREDIT_CARD","UNDEFINED"]},
				"value":{"type":"string"},
				"next_due_date":{"type":"string","description":"YYYY-MM-DD"},
				"cycle":{"type":"string","enum":["WEEKLY","BIWEEKLY","MONTHLY","BIMONTHLY","QUARTERLY","SEMIANNUALLY","YEARLY"]},
				"description":{"type":"string"},
				"external_reference":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create subscription", false),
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
			nextDue, _, err := parseDateArg(call.Arguments, "next_due_date", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cycle := strings.ToUpper(argString(call.Arguments, "cycle"))
			if reqErr := requireNonEmpty("cycle", cycle); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			label, _, err := fetchCustomerLabel(ctx, acc, cid)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Create Asaas subscription\nEnvironment: %s\nAccount: %s\nCustomer: %s\nValue: %s\nCycle: %s\nNext due date: %s\nBilling type: %s",
				acc.Environment, acc.Alias, label, formatMoneyWithWords(val), cycle, nextDue.String(), bt)
			if ref := argString(call.Arguments, "external_reference"); ref != "" {
				fmt.Fprintf(&b, "\nExternal reference: %s", quoteUntrustedPreviewLabel(ref))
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
			nextDue, _, err := parseDateArg(call.Arguments, "next_due_date", true)
			if err != nil {
				return nil, err
			}
			cycle := strings.ToUpper(argString(call.Arguments, "cycle"))
			if reqErr := requireNonEmpty("cycle", cycle); reqErr != nil {
				return nil, reqErr
			}
			sub, _, err := acc.client.Subscriptions.Create(ctx, asaas.SubscriptionCreate{
				Customer:          cid,
				BillingType:       bt,
				Value:             val,
				NextDueDate:       nextDue,
				Cycle:             asaas.SubscriptionCycle(cycle),
				Description:       argStringPtr(call.Arguments, "description"),
				ExternalReference: argStringPtr(call.Arguments, "external_reference"),
			})
			if err != nil {
				return nil, translateCreateError("subscription", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "subscription": projectSubscription(sub)}, nil
		},
	}
}

// toolUpdateSubscription updates a subscription preserving omitted fields.
func toolUpdateSubscription(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_subscription",
		Description:         "Update an existing subscription. Omitted fields are preserved from the current subscription.",
		Group:               "subscriptions",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["subscription_id"],
			"properties":{
				"account":{"type":"string"},
				"subscription_id":{"type":"string"},
				"billing_type":{"type":"string"},
				"status":{"type":"string","enum":["ACTIVE","INACTIVE"]},
				"next_due_date":{"type":"string"},
				"cycle":{"type":"string"},
				"description":{"type":"string"},
				"external_reference":{"type":"string"},
				"update_pending_payments":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update subscription", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Subscriptions.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			custLabel, _, err := fetchCustomerLabel(ctx, acc, cur.Customer)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Update Asaas subscription %s\nEnvironment: %s\nAccount: %s\nCustomer: %s\nCurrent value: %s",
				id, acc.Environment, acc.Alias, custLabel, formatMoneyWithWords(cur.Value))
			if v := argString(call.Arguments, "status"); v != "" {
				fmt.Fprintf(&b, "\nStatus: %s -> %s", cur.Status, strings.ToUpper(v))
			}
			if v := argString(call.Arguments, "billing_type"); v != "" {
				fmt.Fprintf(&b, "\nBilling type: %s -> %s", cur.BillingType, strings.ToUpper(v))
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "next_due_date", false); dErr != nil {
				return sdkmcp.Preview{}, dErr
			} else if ok {
				fmt.Fprintf(&b, "\nNext due date: %s -> %s", cur.NextDueDate.String(), d.String())
			}
			if v := argString(call.Arguments, "cycle"); v != "" {
				fmt.Fprintf(&b, "\nCycle: %s -> %s", cur.Cycle, strings.ToUpper(v))
			}
			if v := argBoolPtr(call.Arguments, "update_pending_payments"); v != nil {
				fmt.Fprintf(&b, "\nUpdate pending payments: %v", *v)
			}
			if v := argStringPtr(call.Arguments, "external_reference"); v != nil {
				fmt.Fprintf(&b, "\nExternal reference: %s -> %s", quoteUntrustedPreviewLabel(cur.ExternalReference), quoteUntrustedPreviewLabel(*v))
			}
			if v := argStringPtr(call.Arguments, "description"); v != nil {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("DESCRIPTION", *v))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return nil, reqErr
			}
			cur, _, err := acc.client.Subscriptions.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			bt := cur.BillingType
			st := cur.Status
			cy := cur.Cycle
			nextDue := cur.NextDueDate
			in := asaas.SubscriptionUpdate{
				BillingType:           &bt,
				Status:                &st,
				Cycle:                 &cy,
				NextDueDate:           &nextDue,
				Description:           &cur.Description,
				ExternalReference:     &cur.ExternalReference,
				UpdatePendingPayments: argBoolPtr(call.Arguments, "update_pending_payments"),
			}
			if v := argString(call.Arguments, "billing_type"); v != "" {
				parsed, bErr := validateBillingType(v)
				if bErr != nil {
					return nil, bErr
				}
				in.BillingType = &parsed
			}
			if v := argString(call.Arguments, "status"); v != "" {
				s := asaas.SubscriptionStatus(strings.ToUpper(v))
				in.Status = &s
			}
			if v := argString(call.Arguments, "cycle"); v != "" {
				c := asaas.SubscriptionCycle(strings.ToUpper(v))
				in.Cycle = &c
			}
			if parsed, ok, dErr := parseDateArg(call.Arguments, "next_due_date", false); dErr != nil {
				return nil, dErr
			} else if ok {
				in.NextDueDate = &parsed
			}
			if v := argStringPtr(call.Arguments, "description"); v != nil {
				in.Description = v
			}
			if v := argStringPtr(call.Arguments, "external_reference"); v != nil {
				in.ExternalReference = v
			}
			updated, _, err := acc.client.Subscriptions.Update(ctx, id, in)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "subscription": projectSubscription(updated)}, nil
		},
	}
}

// toolDeleteSubscription deletes a subscription with confirmation.
func toolDeleteSubscription(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_subscription",
		Description:         "Delete a subscription by ID.",
		Group:               "subscriptions",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["subscription_id"],
			"properties":{
				"account":{"type":"string"},
				"subscription_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete subscription", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Subscriptions.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			custLabel, _, err := fetchCustomerLabel(ctx, acc, cur.Customer)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Delete Asaas subscription %s\nEnvironment: %s\nAccount: %s\nCustomer: %s\nValue: %s\nStatus: %s",
				id, acc.Environment, acc.Alias, custLabel, formatMoneyWithWords(cur.Value), cur.Status)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return nil, reqErr
			}
			res, _, err := acc.client.Subscriptions.Delete(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
		},
	}
}

// toolGetSubscriptionInvoiceSettings reads automatic invoice settings for a subscription.
func toolGetSubscriptionInvoiceSettings(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_subscription_invoice_settings",
		Description: "Read fiscal invoice settings configured on a subscription.",
		Group:       "subscriptions",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["subscription_id"],
			"properties":{
				"account":{"type":"string"},
				"subscription_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get subscription invoice settings"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return nil, reqErr
			}
			cfg, _, err := acc.client.Subscriptions.GetInvoiceSettings(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice_settings": cfg}, nil
		},
	}
}

// toolSaveSubscriptionInvoiceSettings creates or updates subscription invoice settings.
func toolSaveSubscriptionInvoiceSettings(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "save_subscription_invoice_settings",
		Description:         "Create (mode=\"create\") or update (mode=\"update\") fiscal invoice settings on a subscription.",
		Group:               "subscriptions",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["subscription_id","mode","effective_date_period"],
			"properties":{
				"account":{"type":"string"},
				"subscription_id":{"type":"string"},
				"mode":{"type":"string","enum":["create","update"]},
				"municipal_service_id":{"type":"string"},
				"municipal_service_code":{"type":"string"},
				"municipal_service_name":{"type":"string"},
				"effective_date_period":{"type":"string"},
				"observations":{"type":"string"},
				"received_only":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Save subscription invoice settings", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			mode := strings.ToLower(argString(call.Arguments, "mode"))
			if mode != "create" && mode != "update" {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "mode must be create or update.", Hint: "Pass mode=\"create\" or mode=\"update\"."}
			}
			if mode == "update" {
				if rejErr := rejectUnusedArgs("update", call.Arguments, "municipal_service_id", "municipal_service_code", "municipal_service_name"); rejErr != nil {
					return sdkmcp.Preview{}, rejErr
				}
			}
			period := argString(call.Arguments, "effective_date_period")
			if reqErr := requireNonEmpty("effective_date_period", period); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Subscriptions.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			custLabel, _, err := fetchCustomerLabel(ctx, acc, cur.Customer)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Save subscription invoice settings (%s) for %s\nEnvironment: %s\nAccount: %s\nCustomer: %s\nEffective date period: %s",
				mode, id, acc.Environment, acc.Alias, custLabel, sanitizePreviewSingleLine(period, 40))
			if v := argString(call.Arguments, "municipal_service_id"); v != "" {
				fmt.Fprintf(&b, "\nMunicipal service ID: %s", sanitizePreviewSingleLine(v, 40))
			}
			if v := argString(call.Arguments, "municipal_service_code"); v != "" {
				fmt.Fprintf(&b, "\nMunicipal service code: %s", sanitizePreviewSingleLine(v, 40))
			}
			if v := argString(call.Arguments, "municipal_service_name"); v != "" {
				fmt.Fprintf(&b, "\nMunicipal service name: %s", quoteUntrustedPreviewLabel(v))
			}
			if v := argBoolPtr(call.Arguments, "received_only"); v != nil {
				fmt.Fprintf(&b, "\nReceived only: %v", *v)
			}
			if v := argString(call.Arguments, "observations"); v != "" {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("OBSERVATIONS", v))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return nil, reqErr
			}
			period := argString(call.Arguments, "effective_date_period")
			if reqErr := requireNonEmpty("effective_date_period", period); reqErr != nil {
				return nil, reqErr
			}
			taxes := &asaas.SubscriptionInvoiceTaxesInput{RetainISS: false}
			switch strings.ToLower(argString(call.Arguments, "mode")) {
			case "create":
				res, _, cErr := acc.client.Subscriptions.CreateInvoiceSettings(ctx, id, asaas.SubscriptionInvoiceSettingsCreate{
					MunicipalServiceID:   argString(call.Arguments, "municipal_service_id"),
					MunicipalServiceCode: argString(call.Arguments, "municipal_service_code"),
					MunicipalServiceName: argString(call.Arguments, "municipal_service_name"),
					EffectiveDatePeriod:  period,
					ReceivedOnly:         argBoolPtr(call.Arguments, "received_only"),
					Observations:         argStringPtr(call.Arguments, "observations"),
					Taxes:                taxes,
				})
				if cErr != nil {
					return nil, translateAsaasError(cErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice_settings": res}, nil
			case "update":
				res, _, uErr := acc.client.Subscriptions.UpdateInvoiceSettings(ctx, id, asaas.SubscriptionInvoiceSettingsUpdate{
					EffectiveDatePeriod: period,
					ReceivedOnly:        argBoolPtr(call.Arguments, "received_only"),
					Observations:        argStringPtr(call.Arguments, "observations"),
					Taxes:               taxes,
				})
				if uErr != nil {
					return nil, translateAsaasError(uErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice_settings": res}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "mode must be create or update.", Hint: "Pass mode=\"create\" or mode=\"update\"."}
			}
		},
	}
}

// toolDeleteSubscriptionInvoiceSettings removes invoice settings from a subscription.
func toolDeleteSubscriptionInvoiceSettings(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_subscription_invoice_settings",
		Description:         "Delete automatic fiscal invoice settings from a subscription.",
		Group:               "subscriptions",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["subscription_id"],
			"properties":{
				"account":{"type":"string"},
				"subscription_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete subscription invoice settings", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Subscriptions.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			custLabel, _, err := fetchCustomerLabel(ctx, acc, cur.Customer)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Delete invoice settings for subscription %s\nEnvironment: %s\nAccount: %s\nCustomer: %s", id, acc.Environment, acc.Alias, custLabel)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return nil, reqErr
			}
			res, _, err := acc.client.Subscriptions.DeleteInvoiceSettings(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
		},
	}
}

// toolListPaymentLinks lists or inspects payment links and their image metadata.
func toolListPaymentLinks(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_payment_links",
		Description: "List payment links, inspect one by payment_link_id, or inspect its images (include_images: true or image_id).",
		Group:       "payment_links",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"payment_link_id":{"type":"string"},
				"image_id":{"type":"string"},
				"include_images":{"type":"boolean"},
				"name":{"type":"string"},
				"active":{"type":"boolean"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect payment links"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_link_id")
			imgID := argString(call.Arguments, "image_id")
			if id != "" && imgID != "" {
				img, _, gErr := acc.client.PaymentLinks.GetImage(ctx, id, imgID)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "image": img}, nil
			}
			if id != "" {
				link, _, gErr := acc.client.PaymentLinks.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				res := map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment_link": link}
				if argBool(call.Arguments, "include_images") {
					imgs, _, iErr := acc.client.PaymentLinks.ListImages(ctx, id)
					if iErr != nil {
						return nil, translateAsaasError(iErr)
					}
					res["images"] = imgs.Data
				}
				return res, nil
			}
			page, _, err := acc.client.PaymentLinks.List(ctx, asaas.PaymentLinkListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				Name:   argString(call.Arguments, "name"),
				Active: argBoolPtr(call.Arguments, "active"),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
		},
	}
}

// toolCreatePaymentLink creates a hosted payment link with confirmation.
func toolCreatePaymentLink(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_payment_link",
		Description:         "Create a hosted Asaas payment link.",
		Group:               "payment_links",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["name","billing_type","charge_type"],
			"properties":{
				"account":{"type":"string"},
				"name":{"type":"string"},
				"billing_type":{"type":"string","enum":["PIX","BOLETO","CREDIT_CARD","UNDEFINED"]},
				"charge_type":{"type":"string","enum":["DETACHED","RECURRENT","INSTALLMENT"]},
				"value":{"type":"string"},
				"description":{"type":"string"},
				"notification_enabled":{"type":"boolean","default":false}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create payment link", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			name := argString(call.Arguments, "name")
			if reqErr := requireNonEmpty("name", name); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			bt, err := validateBillingType(argString(call.Arguments, "billing_type"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			ct := strings.ToUpper(argString(call.Arguments, "charge_type"))
			if reqErr := requireNonEmpty("charge_type", ct); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Create Asaas payment link\nEnvironment: %s\nAccount: %s\nName: %s\nBilling type: %s\nCharge type: %s\nNotification enabled: %v",
				acc.Environment, acc.Alias, quoteUntrustedPreviewLabel(name), bt, ct, argBool(call.Arguments, "notification_enabled"))
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return sdkmcp.Preview{}, mErr
			} else if ok {
				fmt.Fprintf(&b, "\nValue: %s", formatMoneyWithWords(v))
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
			name := argString(call.Arguments, "name")
			if reqErr := requireNonEmpty("name", name); reqErr != nil {
				return nil, reqErr
			}
			bt, err := validateBillingType(argString(call.Arguments, "billing_type"))
			if err != nil {
				return nil, err
			}
			ct := strings.ToUpper(argString(call.Arguments, "charge_type"))
			if reqErr := requireNonEmpty("charge_type", ct); reqErr != nil {
				return nil, reqErr
			}
			notify := argBool(call.Arguments, "notification_enabled")
			in := asaas.PaymentLinkCreate{
				Name:                name,
				BillingType:         bt,
				ChargeType:          asaas.ChargeType(ct),
				Description:         argStringPtr(call.Arguments, "description"),
				NotificationEnabled: &notify,
			}
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return nil, mErr
			} else if ok {
				in.Value = &v
			}
			link, _, err := acc.client.PaymentLinks.Create(ctx, in)
			if err != nil {
				return nil, translateCreateError("payment link", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment_link": link}, nil
		},
	}
}

// toolUpdatePaymentLink updates a payment link (preserving omitted fields) or sets main image.
func toolUpdatePaymentLink(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_payment_link",
		Description:         "Update an existing payment link (preserving omitted fields) or set its main image (main_image_id).",
		Group:               "payment_links",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_link_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_link_id":{"type":"string"},
				"main_image_id":{"type":"string"},
				"name":{"type":"string"},
				"description":{"type":"string"},
				"value":{"type":"string"},
				"active":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update payment link", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_link_id")
			if reqErr := requireNonEmpty("payment_link_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.PaymentLinks.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Update Asaas payment link %s (%s)\nEnvironment: %s\nAccount: %s",
				id, quoteUntrustedPreviewLabel(cur.Name), acc.Environment, acc.Alias)
			if img := argString(call.Arguments, "main_image_id"); img != "" {
				if rejErr := rejectUnusedArgs("set_main_image", call.Arguments, "name", "description", "value", "active"); rejErr != nil {
					return sdkmcp.Preview{}, rejErr
				}
				fmt.Fprintf(&b, "\nSet main image: %s", sanitizePreviewSingleLine(img, 40))
				return makePreview(acc, b.String()), nil
			}
			if name := argString(call.Arguments, "name"); name != "" {
				fmt.Fprintf(&b, "\nName: %s -> %s", quoteUntrustedPreviewLabel(cur.Name), quoteUntrustedPreviewLabel(name))
			}
			if active := argBoolPtr(call.Arguments, "active"); active != nil {
				fmt.Fprintf(&b, "\nActive: %v -> %v", cur.Active, *active)
			}
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return sdkmcp.Preview{}, mErr
			} else if ok {
				fmt.Fprintf(&b, "\nValue: %s", formatMoneyWithWords(v))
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
			id := argString(call.Arguments, "payment_link_id")
			if reqErr := requireNonEmpty("payment_link_id", id); reqErr != nil {
				return nil, reqErr
			}
			if imgID := argString(call.Arguments, "main_image_id"); imgID != "" {
				img, _, iErr := acc.client.PaymentLinks.SetMainImage(ctx, id, imgID)
				if iErr != nil {
					return nil, translateAsaasError(iErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "image": img}, nil
			}
			cur, _, err := acc.client.PaymentLinks.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			in := asaas.PaymentLinkUpdate{
				Name:        &cur.Name,
				Description: &cur.Description,
				Active:      &cur.Active,
				Value:       cur.Value,
			}
			if v := argStringPtr(call.Arguments, "name"); v != nil {
				in.Name = v
			}
			if v := argStringPtr(call.Arguments, "description"); v != nil {
				in.Description = v
			}
			if v := argBoolPtr(call.Arguments, "active"); v != nil {
				in.Active = v
			}
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return nil, mErr
			} else if ok {
				in.Value = &v
			}
			updated, _, err := acc.client.PaymentLinks.Update(ctx, id, in)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment_link": updated}, nil
		},
	}
}

// toolDeletePaymentLink deletes a payment link or one of its images.
func toolDeletePaymentLink(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_payment_link",
		Description:         "Delete a payment link (or one image when image_id is provided).",
		Group:               "payment_links",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_link_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_link_id":{"type":"string"},
				"image_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete payment link or image", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_link_id")
			if reqErr := requireNonEmpty("payment_link_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.PaymentLinks.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			if img := argString(call.Arguments, "image_id"); img != "" {
				return makePreview(acc, fmt.Sprintf("Delete image %s from payment link %s (%s)\nEnvironment: %s\nAccount: %s",
					sanitizePreviewSingleLine(img, 40), id, quoteUntrustedPreviewLabel(cur.Name), acc.Environment, acc.Alias)), nil
			}
			return makePreview(acc, fmt.Sprintf("Delete Asaas payment link %s (%s)\nEnvironment: %s\nAccount: %s",
				id, quoteUntrustedPreviewLabel(cur.Name), acc.Environment, acc.Alias)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_link_id")
			if reqErr := requireNonEmpty("payment_link_id", id); reqErr != nil {
				return nil, reqErr
			}
			if img := argString(call.Arguments, "image_id"); img != "" {
				res, _, iErr := acc.client.PaymentLinks.DeleteImage(ctx, id, img)
				if iErr != nil {
					return nil, translateAsaasError(iErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
			}
			res, _, err := acc.client.PaymentLinks.Delete(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
		},
	}
}

// toolRestorePaymentLink restores a soft-deleted payment link.
func toolRestorePaymentLink(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "restore_payment_link",
		Description:         "Restore a previously deleted payment link by ID.",
		Group:               "payment_links",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_link_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_link_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Restore payment link", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "payment_link_id")
			if reqErr := requireNonEmpty("payment_link_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.PaymentLinks.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Restore Asaas payment link %s (%s)\nEnvironment: %s\nAccount: %s",
				id, quoteUntrustedPreviewLabel(cur.Name), acc.Environment, acc.Alias)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "payment_link_id")
			if reqErr := requireNonEmpty("payment_link_id", id); reqErr != nil {
				return nil, reqErr
			}
			link, _, err := acc.client.PaymentLinks.Restore(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment_link": link}, nil
		},
	}
}

// toolCreateCheckout creates a hosted checkout session with validated public HTTPS callback URLs.
func toolCreateCheckout(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_checkout",
		Description:         "Create an Asaas hosted checkout session. Callback URLs must be public HTTPS URLs.",
		Group:               "checkouts",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["item_name","value","success_url","cancel_url","expired_url"],
			"properties":{
				"account":{"type":"string"},
				"item_name":{"type":"string"},
				"value":{"type":"string"},
				"quantity":{"type":"integer","minimum":1,"default":1},
				"billing_type":{"type":"string","default":"PIX"},
				"charge_type":{"type":"string","default":"DETACHED"},
				"success_url":{"type":"string"},
				"cancel_url":{"type":"string"},
				"expired_url":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create checkout session", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, err := buildCheckoutCreate(call.Arguments)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Create Asaas checkout session\nEnvironment: %s\nAccount: %s\nItem: %s (qty %d)\nValue: %s\nBilling type: %s\nCharge type: %s\nSuccess URL: %s\nCancel URL: %s\nExpired URL: %s",
				acc.Environment, acc.Alias, quoteUntrustedPreviewLabel(in.Items[0].Name), in.Items[0].Quantity,
				formatMoneyWithWords(in.Items[0].Value), in.BillingTypes[0], in.ChargeTypes[0],
				in.Callback.SuccessURL, in.Callback.CancelURL, *in.Callback.ExpiredURL)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			in, err := buildCheckoutCreate(call.Arguments)
			if err != nil {
				return nil, err
			}
			sess, _, err := acc.client.Checkouts.Create(ctx, in)
			if err != nil {
				return nil, translateCreateError("checkout session", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "checkout": sess}, nil
		},
	}
}

// buildCheckoutCreate validates checkout arguments and callback URLs.
func buildCheckoutCreate(args map[string]any) (asaas.CheckoutSessionCreate, error) {
	itemName := argString(args, "item_name")
	if reqErr := requireNonEmpty("item_name", itemName); reqErr != nil {
		return asaas.CheckoutSessionCreate{}, reqErr
	}
	val, _, err := parseMoneyArg(args, "value", true)
	if err != nil {
		return asaas.CheckoutSessionCreate{}, err
	}
	successURL, err := validatePublicHTTPSURL("success_url", argString(args, "success_url"))
	if err != nil {
		return asaas.CheckoutSessionCreate{}, err
	}
	if reqErr := requireNonEmpty("success_url", successURL); reqErr != nil {
		return asaas.CheckoutSessionCreate{}, reqErr
	}
	cancelURL, err := validatePublicHTTPSURL("cancel_url", argString(args, "cancel_url"))
	if err != nil {
		return asaas.CheckoutSessionCreate{}, err
	}
	if reqErr := requireNonEmpty("cancel_url", cancelURL); reqErr != nil {
		return asaas.CheckoutSessionCreate{}, reqErr
	}
	expiredURL, err := validatePublicHTTPSURL("expired_url", argString(args, "expired_url"))
	if err != nil {
		return asaas.CheckoutSessionCreate{}, err
	}
	if reqErr := requireNonEmpty("expired_url", expiredURL); reqErr != nil {
		return asaas.CheckoutSessionCreate{}, reqErr
	}
	bt := asaas.BillingTypePix
	if raw := argString(args, "billing_type"); raw != "" {
		bt, err = validateBillingType(raw)
		if err != nil {
			return asaas.CheckoutSessionCreate{}, err
		}
	}
	ct := asaas.ChargeTypeDetached
	if raw := strings.ToUpper(argString(args, "charge_type")); raw != "" {
		ct = asaas.ChargeType(raw)
	}
	qty := argInt(args, "quantity", 1)
	if qty < 1 {
		qty = 1
	}
	return asaas.CheckoutSessionCreate{
		BillingTypes: []asaas.BillingType{bt},
		ChargeTypes:  []asaas.ChargeType{ct},
		Callback: asaas.CheckoutCallback{
			SuccessURL: successURL,
			CancelURL:  cancelURL,
			ExpiredURL: &expiredURL,
		},
		Items: []asaas.CheckoutItem{{
			Name:     itemName,
			Quantity: qty,
			Value:    val,
		}},
	}, nil
}

// toolCancelCheckout cancels a checkout session.
func toolCancelCheckout(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_checkout",
		Description:         "Cancel an active Asaas checkout session by ID.",
		Group:               "checkouts",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["checkout_id"],
			"properties":{
				"account":{"type":"string"},
				"checkout_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel checkout session", true),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "checkout_id")
			if reqErr := requireNonEmpty("checkout_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			return makePreview(acc, fmt.Sprintf("Cancel Asaas checkout session %s\nEnvironment: %s\nAccount: %s", id, acc.Environment, acc.Alias)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "checkout_id")
			if reqErr := requireNonEmpty("checkout_id", id); reqErr != nil {
				return nil, reqErr
			}
			sess, _, err := acc.client.Checkouts.Cancel(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "checkout": sess}, nil
		},
	}
}
