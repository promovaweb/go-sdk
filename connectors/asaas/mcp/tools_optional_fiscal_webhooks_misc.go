package asaasmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// fiscalWebhooksAndMiscTools returns optional tools for invoices, fiscal info,
// webhooks (integrations), read-only account info, dunnings, credit bureau,
// chargebacks, and sandbox simulations.
func fiscalWebhooksAndMiscTools(accounts *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListInvoices(accounts),
		toolCreateInvoice(accounts),
		toolUpdateInvoice(accounts),
		toolAuthorizeInvoice(accounts),
		toolCancelInvoice(accounts),
		toolFiscalInfo(accounts),
		toolUpdateFiscalPreferences(accounts),
		toolListWebhooks(accounts),
		toolCreateWebhook(accounts, cfg),
		toolUpdateWebhook(accounts, cfg),
		toolRemoveWebhookBackoff(accounts),
		toolDeleteWebhook(accounts),
		toolGetAccountInfo(accounts),
		toolDunningsInfo(accounts),
		toolCancelDunning(accounts),
		toolListCreditBureauReports(accounts),
		toolCreateCreditBureauReport(accounts),
		toolListChargebacks(accounts),
		toolSandboxSimulate(accounts),
	}
}

// toolListInvoices lists or inspects fiscal invoices.
func toolListInvoices(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_invoices",
		Description: "List fiscal invoices or inspect one invoice by invoice_id.",
		Group:       "invoices",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"invoice_id":{"type":"string"},
				"customer":{"type":"string"},
				"payment":{"type":"string"},
				"status":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect invoices"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if id := argString(call.Arguments, "invoice_id"); id != "" {
				inv, _, gErr := acc.client.Invoices.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice": inv}, nil
			}
			page, _, err := acc.client.Invoices.List(ctx, asaas.InvoiceListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				Customer: argString(call.Arguments, "customer"),
				Payment:  argString(call.Arguments, "payment"),
				Status:   asaas.InvoiceStatus(strings.ToUpper(argString(call.Arguments, "status"))),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
		},
	}
}

// toolCreateInvoice schedules a fiscal invoice with confirmation.
func toolCreateInvoice(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_invoice",
		Description:         "Schedule a fiscal invoice (NFS-e) for a payment, installment, or customer.",
		Group:               "invoices",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["service_description","observations","value","effective_date","municipal_service_name"],
			"properties":{
				"account":{"type":"string"},
				"payment":{"type":"string"},
				"installment":{"type":"string"},
				"customer":{"type":"string"},
				"service_description":{"type":"string"},
				"observations":{"type":"string"},
				"value":{"type":"string"},
				"effective_date":{"type":"string"},
				"municipal_service_name":{"type":"string"},
				"municipal_service_code":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Schedule fiscal invoice", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			eff, _, err := parseDateArg(call.Arguments, "effective_date", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			svcName := argString(call.Arguments, "municipal_service_name")
			if reqErr := requireNonEmpty("municipal_service_name", svcName); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			desc := argString(call.Arguments, "service_description")
			if reqErr := requireNonEmpty("service_description", desc); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			obs := argString(call.Arguments, "observations")
			if reqErr := requireNonEmpty("observations", obs); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Schedule Asaas fiscal invoice\nEnvironment: %s\nAccount: %s\nValue: %s\nEffective date: %s\nService: %s",
				acc.Environment, acc.Alias, formatMoneyWithWords(val), eff.String(), quoteUntrustedPreviewLabel(svcName))
			if code := argString(call.Arguments, "municipal_service_code"); code != "" {
				fmt.Fprintf(&b, "\nMunicipal service code: %s", sanitizePreviewSingleLine(code, 40))
			}
			if pid := argString(call.Arguments, "payment"); pid != "" {
				fmt.Fprintf(&b, "\nPayment: %s", sanitizePreviewSingleLine(pid, 40))
			}
			if iid := argString(call.Arguments, "installment"); iid != "" {
				fmt.Fprintf(&b, "\nInstallment: %s", sanitizePreviewSingleLine(iid, 40))
			}
			if cid := argString(call.Arguments, "customer"); cid != "" {
				custLabel, _, cErr := fetchCustomerLabel(ctx, acc, cid)
				if cErr != nil {
					return sdkmcp.Preview{}, cErr
				}
				fmt.Fprintf(&b, "\nCustomer: %s", custLabel)
			}
			fmt.Fprintf(&b, "\n%s\n%s", formatQuotedPreviewBody("DESCRIPTION", desc), formatQuotedPreviewBody("OBSERVATIONS", obs))
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return nil, err
			}
			eff, _, err := parseDateArg(call.Arguments, "effective_date", true)
			if err != nil {
				return nil, err
			}
			zero, _ := asaas.NewMoney(0, asaas.BRL)
			inv, _, err := acc.client.Invoices.Create(ctx, asaas.InvoiceCreate{
				Payment:              argStringPtr(call.Arguments, "payment"),
				Installment:          argStringPtr(call.Arguments, "installment"),
				Customer:             argStringPtr(call.Arguments, "customer"),
				ServiceDescription:   argString(call.Arguments, "service_description"),
				Observations:         argString(call.Arguments, "observations"),
				Value:                val,
				Deductions:           zero,
				EffectiveDate:        eff,
				MunicipalServiceName: argString(call.Arguments, "municipal_service_name"),
				MunicipalServiceCode: argStringPtr(call.Arguments, "municipal_service_code"),
				Taxes:                asaas.InvoiceTaxesInput{RetainISS: false},
			})
			if err != nil {
				return nil, translateCreateError("fiscal invoice", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice": inv}, nil
		},
	}
}

// toolUpdateInvoice updates a scheduled invoice preserving omitted fields.
func toolUpdateInvoice(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_invoice",
		Description:         "Update a scheduled fiscal invoice, preserving omitted fields.",
		Group:               "invoices",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["invoice_id"],
			"properties":{
				"account":{"type":"string"},
				"invoice_id":{"type":"string"},
				"service_description":{"type":"string"},
				"observations":{"type":"string"},
				"value":{"type":"string"},
				"effective_date":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update fiscal invoice", true),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "invoice_id")
			if reqErr := requireNonEmpty("invoice_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Update Asaas fiscal invoice %s\nEnvironment: %s\nAccount: %s", id, acc.Environment, acc.Alias)
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return sdkmcp.Preview{}, mErr
			} else if ok {
				fmt.Fprintf(&b, "\nValue: %s", formatMoneyWithWords(v))
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "effective_date", false); dErr != nil {
				return sdkmcp.Preview{}, dErr
			} else if ok {
				fmt.Fprintf(&b, "\nEffective date: %s", d.String())
			}
			if desc := argString(call.Arguments, "service_description"); desc != "" {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("DESCRIPTION", desc))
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
			id := argString(call.Arguments, "invoice_id")
			if reqErr := requireNonEmpty("invoice_id", id); reqErr != nil {
				return nil, reqErr
			}
			cur, _, err := acc.client.Invoices.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			val := cur.Value
			eff := cur.EffectiveDate
			in := asaas.InvoiceUpdate{
				ServiceDescription: &cur.ServiceDescription,
				Observations:       &cur.Observations,
				Value:              &val,
				EffectiveDate:      &eff,
			}
			if v := argStringPtr(call.Arguments, "service_description"); v != nil {
				in.ServiceDescription = v
			}
			if v := argStringPtr(call.Arguments, "observations"); v != nil {
				in.Observations = v
			}
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return nil, mErr
			} else if ok {
				in.Value = &v
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "effective_date", false); dErr != nil {
				return nil, dErr
			} else if ok {
				in.EffectiveDate = &d
			}
			updated, _, err := acc.client.Invoices.Update(ctx, id, in)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice": updated}, nil
		},
	}
}

// toolAuthorizeInvoice issues a scheduled invoice immediately (uncertain_outcome on network/5xx).
func toolAuthorizeInvoice(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "authorize_invoice",
		Description:         "Authorize (issue) a scheduled fiscal invoice immediately. Network/5xx returns uncertain_outcome without automatic retry.",
		Group:               "invoices",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["invoice_id"],
			"properties":{
				"account":{"type":"string"},
				"invoice_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Authorize fiscal invoice", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "invoice_id")
			if reqErr := requireNonEmpty("invoice_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			inv, _, err := acc.client.Invoices.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Authorize (issue) Asaas fiscal invoice %s\nEnvironment: %s\nAccount: %s\nValue: %s\nStatus: %s",
				id, acc.Environment, acc.Alias, formatMoneyWithWords(inv.Value), inv.Status)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "invoice_id")
			if reqErr := requireNonEmpty("invoice_id", id); reqErr != nil {
				return nil, reqErr
			}
			inv, _, err := acc.client.Invoices.Authorize(ctx, id)
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice": inv}, nil
		},
	}
}

// toolCancelInvoice cancels an invoice.
func toolCancelInvoice(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_invoice",
		Description:         "Cancel a fiscal invoice by ID.",
		Group:               "invoices",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["invoice_id"],
			"properties":{
				"account":{"type":"string"},
				"invoice_id":{"type":"string"},
				"cancel_only_on_asaas":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel fiscal invoice", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "invoice_id")
			if reqErr := requireNonEmpty("invoice_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			inv, _, err := acc.client.Invoices.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Cancel Asaas fiscal invoice %s\nEnvironment: %s\nAccount: %s\nValue: %s\nStatus: %s\nCancel only on Asaas: %v",
				id, acc.Environment, acc.Alias, formatMoneyWithWords(inv.Value), inv.Status, argBool(call.Arguments, "cancel_only_on_asaas"))), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "invoice_id")
			if reqErr := requireNonEmpty("invoice_id", id); reqErr != nil {
				return nil, reqErr
			}
			inv, _, err := acc.client.Invoices.Cancel(ctx, id, asaas.InvoiceCancelRequest{
				CancelOnlyOnAsaas: argBoolPtr(call.Arguments, "cancel_only_on_asaas"),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "invoice": inv}, nil
		},
	}
}

// toolFiscalInfo reads fiscal settings and tax code catalogs without secrets.
func toolFiscalInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "fiscal_info",
		Description: "Read fiscal settings and tax catalogs: kind=info, municipal_options, preferences, services, federal_service_codes, nbs_codes, operation_indicator_codes, tax_classification_codes, or tax_situation_codes.",
		Group:       "fiscal",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["info","municipal_options","preferences","services","federal_service_codes","nbs_codes","operation_indicator_codes","tax_classification_codes","tax_situation_codes"]},
				"description":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Query fiscal info and tax codes"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			listOpts := asaas.ListOptions{
				Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
				Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
			}
			desc := argString(call.Arguments, "description")
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "info":
				info, _, err := acc.client.FiscalInfo.Get(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "fiscal_info": info}, nil
			case "municipal_options":
				opt, _, err := acc.client.FiscalInfo.GetMunicipalOptions(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "municipal_options": opt}, nil
			case "preferences":
				pref, _, err := acc.client.FiscalInfo.GetPreferences(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "preferences": pref}, nil
			case "services":
				page, _, err := acc.client.FiscalInfo.ListServices(ctx, asaas.FiscalInfoServicesListOptions{ListOptions: listOpts, Description: desc})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "federal_service_codes":
				page, _, err := acc.client.FiscalInfo.ListFederalServiceCodes(ctx, asaas.FiscalInfoCodeListOptions{ListOptions: listOpts, Description: desc})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "nbs_codes":
				page, _, err := acc.client.FiscalInfo.ListNBSCodes(ctx, asaas.FiscalInfoNBSCodeListOptions{ListOptions: listOpts, CodeDescription: desc})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "operation_indicator_codes":
				page, _, err := acc.client.FiscalInfo.ListOperationIndicatorCodes(ctx, asaas.FiscalInfoCodeListOptions{ListOptions: listOpts, Description: desc})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "tax_classification_codes":
				page, _, err := acc.client.FiscalInfo.ListTaxClassificationCodes(ctx, asaas.FiscalInfoTaxClassificationListOptions{ListOptions: listOpts, Description: desc})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "tax_situation_codes":
				page, _, err := acc.client.FiscalInfo.ListTaxSituationCodes(ctx, asaas.FiscalInfoCodeListOptions{ListOptions: listOpts, Description: desc})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind for fiscal_info.", Hint: "Choose one of the documented fiscal_info kinds."}
			}
		},
	}
}

// toolUpdateFiscalPreferences updates national portal toggle or fiscal preferences.
func toolUpdateFiscalPreferences(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_fiscal_preferences",
		Description:         "Toggle national NFSe portal (kind=\"national_portal\") or update default fiscal preferences (kind=\"preferences\").",
		Group:               "fiscal",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["national_portal","preferences"]},
				"enabled":{"type":"boolean"},
				"default_extra_observations":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update fiscal preferences", true),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			kind := strings.ToLower(argString(call.Arguments, "kind"))
			switch kind {
			case "national_portal":
				if rejErr := rejectUnusedArgs(kind, call.Arguments, "default_extra_observations"); rejErr != nil {
					return sdkmcp.Preview{}, rejErr
				}
				en := argBoolPtr(call.Arguments, "enabled")
				if en == nil {
					return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "enabled is required for national_portal.", Hint: "Pass enabled: true or false."}
				}
				return makePreview(acc, fmt.Sprintf("Update fiscal national_portal\nEnvironment: %s\nAccount: %s\nEnabled: %v", acc.Environment, acc.Alias, *en)), nil
			case "preferences":
				if rejErr := rejectUnusedArgs(kind, call.Arguments, "enabled"); rejErr != nil {
					return sdkmcp.Preview{}, rejErr
				}
				var b strings.Builder
				fmt.Fprintf(&b, "Update fiscal preferences\nEnvironment: %s\nAccount: %s", acc.Environment, acc.Alias)
				if obs := argString(call.Arguments, "default_extra_observations"); obs != "" {
					fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("OBSERVATIONS", obs))
				}
				return makePreview(acc, b.String()), nil
			default:
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "kind must be national_portal or preferences.", Hint: "Use national_portal or preferences."}
			}
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "national_portal":
				en := argBoolPtr(call.Arguments, "enabled")
				if en == nil {
					return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "enabled is required for national_portal.", Hint: "Pass enabled: true or false."}
				}
				res, _, err := acc.client.FiscalInfo.UpdateNationalPortal(ctx, asaas.FiscalInfoNationalPortalRequest{Enabled: *en})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "national_portal": res}, nil
			case "preferences":
				res, _, err := acc.client.FiscalInfo.UpdatePreferences(ctx, asaas.FiscalInfoPreferencesUpdate{
					DefaultExtraObservations: argStringPtr(call.Arguments, "default_extra_observations"),
				})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "preferences": res}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind.", Hint: "Use national_portal or preferences."}
			}
		},
	}
}

// projectWebhook sanitizes a WebhookConfig for output, hiding URL paths/queries
// and never exposing any secret token.
func projectWebhook(w asaas.WebhookConfig) map[string]any {
	displayURL, redacted := sanitizeIntegrationURLForOutput(w.URL)
	out := map[string]any{
		"id":                       w.ID,
		"name":                     untrusted("webhook.name", w.Name),
		"url":                      displayURL,
		"url_path_redacted":        redacted,
		"email":                    w.Email,
		"enabled":                  w.Enabled,
		"interrupted":              w.Interrupted,
		"has_auth_token":           w.HasAuthToken,
		"send_type":                string(w.SendType),
		"penalized_requests_count": w.PenalizedRequestsCount,
		"events":                   w.Events,
	}
	if redacted {
		out["url_redaction_notice"] = "Webhook path/query omitted from output to protect embedded secrets."
	}
	return out
}

// toolListWebhooks lists or inspects webhooks (group "integrations") with redacted URL paths.
func toolListWebhooks(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_webhooks",
		Description: "List configured webhooks or inspect one by webhook_id. URL paths/queries are redacted in output to protect embedded tokens.",
		Group:       "integrations",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"webhook_id":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect webhooks"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if id := argString(call.Arguments, "webhook_id"); id != "" {
				wh, _, gErr := acc.client.Webhooks.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{
					"account":            acc.Alias,
					"environment":        string(acc.Environment),
					"webhook":            projectWebhook(wh),
					"auth_token_warning": "This webhook has no authentication token configured. Set an auth token in the Asaas dashboard or in code; never pass secrets through chat.",
				}, nil
			}
			page, _, err := acc.client.Webhooks.List(ctx, asaas.ListOptions{
				Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
				Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			items := make([]map[string]any, 0, len(page.Data))
			for _, wh := range page.Data {
				items = append(items, projectWebhook(wh))
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": items, "has_more": page.HasMore}, nil
		},
	}
}

// toolCreateWebhook creates a webhook validating that the target is an HTTPS
// URL whose exact host is allowed via WithWebhookHosts.
func toolCreateWebhook(accounts *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_webhook",
		Description:         "Create a webhook endpoint. Destination URL must be an HTTPS URL on a host explicitly allowed via WithWebhookHosts (loopback, private, CGNAT, internal hosts, and userinfo are rejected).",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["name","url","email","events"],
			"properties":{
				"account":{"type":"string"},
				"name":{"type":"string"},
				"url":{"type":"string"},
				"email":{"type":"string"},
				"enabled":{"type":"boolean","default":true},
				"send_type":{"type":"string","enum":["SEQUENTIALLY","NON_SEQUENTIALLY"],"default":"SEQUENTIALLY"},
				"events":{"type":"array","items":{"type":"string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create webhook", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			name := argString(call.Arguments, "name")
			if reqErr := requireNonEmpty("name", name); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			rawURL, err := validateAllowedWebhookURL(cfg, argString(call.Arguments, "url"))
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			email := argString(call.Arguments, "email")
			if reqErr := requireNonEmpty("email", email); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			events := argStringSlice(call.Arguments, "events")
			if len(events) == 0 {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "events must not be empty.", Hint: "Provide at least one Asaas webhook event type."}
			}
			enabled := true
			if b := argBoolPtr(call.Arguments, "enabled"); b != nil {
				enabled = *b
			}
			sendType := "SEQUENTIALLY"
			if raw := strings.ToUpper(argString(call.Arguments, "send_type")); raw != "" {
				sendType = sanitizePreviewSingleLine(raw, 32)
			}
			return makePreview(acc, fmt.Sprintf("Create Asaas webhook\nEnvironment: %s\nAccount: %s\nName: %s\nURL: %s\nEmail: %s\nEnabled: %v\nSend type: %s\nEvents (%d): %s\nWARNING: Webhook will be created WITHOUT an authentication token. Configure the auth token in the Asaas dashboard or via code; never send tokens in chat.",
				acc.Environment, acc.Alias, quoteUntrustedPreviewLabel(name), rawURL, quoteUntrustedPreviewLabel(email), enabled, sendType, len(events), sanitizePreviewSlice(events))), nil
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
			rawURL, err := validateAllowedWebhookURL(cfg, argString(call.Arguments, "url"))
			if err != nil {
				return nil, err
			}
			email := argString(call.Arguments, "email")
			if reqErr := requireNonEmpty("email", email); reqErr != nil {
				return nil, reqErr
			}
			rawEvents := argStringSlice(call.Arguments, "events")
			if len(rawEvents) == 0 {
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "events must not be empty.", Hint: "Provide at least one Asaas webhook event type."}
			}
			events := make([]asaas.WebhookEventType, 0, len(rawEvents))
			for _, e := range rawEvents {
				events = append(events, asaas.WebhookEventType(strings.ToUpper(e)))
			}
			enabled := true
			if b := argBoolPtr(call.Arguments, "enabled"); b != nil {
				enabled = *b
			}
			st := asaas.WebhookSendTypeSequentially
			if raw := strings.ToUpper(argString(call.Arguments, "send_type")); raw != "" {
				st = asaas.WebhookSendType(raw)
			}
			wh, _, err := acc.client.Webhooks.Create(ctx, asaas.WebhookConfigCreate{
				Name:        name,
				URL:         rawURL,
				Email:       email,
				Enabled:     enabled,
				Interrupted: false,
				SendType:    st,
				Events:      events,
			})
			if err != nil {
				return nil, translateCreateError("webhook", err)
			}
			return map[string]any{
				"account":            acc.Alias,
				"environment":        string(acc.Environment),
				"webhook":            projectWebhook(wh),
				"auth_token_warning": "This webhook has no authentication token configured. Set an auth token in the Asaas dashboard or in code; never pass secrets through chat.",
			}, nil
		},
	}
}

// toolUpdateWebhook updates a webhook preserving omitted fields and validating
// any new URL against the configured WithWebhookHosts allowlist.
func toolUpdateWebhook(accounts *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_webhook",
		Description:         "Update an existing webhook preserving omitted fields. Any new URL must be an HTTPS URL on a host explicitly allowed via WithWebhookHosts.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["webhook_id"],
			"properties":{
				"account":{"type":"string"},
				"webhook_id":{"type":"string"},
				"name":{"type":"string"},
				"url":{"type":"string"},
				"enabled":{"type":"boolean"},
				"interrupted":{"type":"boolean"},
				"events":{"type":"array","items":{"type":"string"}}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update webhook", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "webhook_id")
			if reqErr := requireNonEmpty("webhook_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Webhooks.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Update Asaas webhook %s (%s)\nEnvironment: %s\nAccount: %s", id, quoteUntrustedPreviewLabel(cur.Name), acc.Environment, acc.Alias)
			if v := argString(call.Arguments, "url"); v != "" {
				validURL, uErr := validateAllowedWebhookURL(cfg, v)
				if uErr != nil {
					return sdkmcp.Preview{}, uErr
				}
				fmt.Fprintf(&b, "\nURL: %s", validURL)
			}
			if v := argString(call.Arguments, "name"); v != "" {
				fmt.Fprintf(&b, "\nName: %s -> %s", quoteUntrustedPreviewLabel(cur.Name), quoteUntrustedPreviewLabel(v))
			}
			if v := argBoolPtr(call.Arguments, "enabled"); v != nil {
				fmt.Fprintf(&b, "\nEnabled: %v -> %v", cur.Enabled, *v)
			}
			if v := argBoolPtr(call.Arguments, "interrupted"); v != nil {
				fmt.Fprintf(&b, "\nInterrupted: %v -> %v", cur.Interrupted, *v)
			}
			if evs := argStringSlice(call.Arguments, "events"); len(evs) > 0 {
				fmt.Fprintf(&b, "\nEvents (%d): %s", len(evs), sanitizePreviewSlice(evs))
			}
			if !cur.HasAuthToken {
				b.WriteString("\nWARNING: This webhook has NO authentication token configured. Set it in the Asaas dashboard or in code; never send tokens in chat.")
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "webhook_id")
			if reqErr := requireNonEmpty("webhook_id", id); reqErr != nil {
				return nil, reqErr
			}
			cur, _, err := acc.client.Webhooks.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			in := asaas.WebhookConfigUpdate{
				Name:        &cur.Name,
				URL:         &cur.URL,
				Enabled:     &cur.Enabled,
				Interrupted: &cur.Interrupted,
				SendType:    &cur.SendType,
				Events:      cur.Events,
			}
			if v := argStringPtr(call.Arguments, "name"); v != nil {
				in.Name = v
			}
			if v := argString(call.Arguments, "url"); v != "" {
				validURL, uErr := validateAllowedWebhookURL(cfg, v)
				if uErr != nil {
					return nil, uErr
				}
				in.URL = &validURL
			}
			if v := argBoolPtr(call.Arguments, "enabled"); v != nil {
				in.Enabled = v
			}
			if v := argBoolPtr(call.Arguments, "interrupted"); v != nil {
				in.Interrupted = v
			}
			if rawEvents := argStringSlice(call.Arguments, "events"); len(rawEvents) > 0 {
				events := make([]asaas.WebhookEventType, 0, len(rawEvents))
				for _, e := range rawEvents {
					events = append(events, asaas.WebhookEventType(strings.ToUpper(e)))
				}
				in.Events = events
			}
			updated, _, err := acc.client.Webhooks.Update(ctx, id, in)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			res := map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "webhook": projectWebhook(updated)}
			if !updated.HasAuthToken {
				res["auth_token_warning"] = "This webhook has no authentication token configured. Set an auth token in the Asaas dashboard or in code; never pass secrets through chat."
			}
			return res, nil
		},
	}
}

// toolRemoveWebhookBackoff removes failure backoff from a webhook.
func toolRemoveWebhookBackoff(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "remove_webhook_backoff",
		Description:         "Remove delivery backoff penalty from a webhook by ID.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["webhook_id"],
			"properties":{
				"account":{"type":"string"},
				"webhook_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Remove webhook backoff", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "webhook_id")
			if reqErr := requireNonEmpty("webhook_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Webhooks.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Remove backoff penalty on webhook %s (%s)\nEnvironment: %s\nAccount: %s",
				id, quoteUntrustedPreviewLabel(cur.Name), acc.Environment, acc.Alias)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "webhook_id")
			if reqErr := requireNonEmpty("webhook_id", id); reqErr != nil {
				return nil, reqErr
			}
			if _, err := acc.client.Webhooks.RemoveBackoff(ctx, id); err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "webhook_id": id, "backoff_removed": true}, nil
		},
	}
}

// toolDeleteWebhook deletes a webhook configuration.
func toolDeleteWebhook(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_webhook",
		Description:         "Delete a webhook configuration by ID.",
		Group:               "integrations",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["webhook_id"],
			"properties":{
				"account":{"type":"string"},
				"webhook_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete webhook", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "webhook_id")
			if reqErr := requireNonEmpty("webhook_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			cur, _, err := acc.client.Webhooks.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Delete Asaas webhook %s (%s)\nEnvironment: %s\nAccount: %s",
				id, quoteUntrustedPreviewLabel(cur.Name), acc.Environment, acc.Alias)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "webhook_id")
			if reqErr := requireNonEmpty("webhook_id", id); reqErr != nil {
				return nil, reqErr
			}
			res, _, err := acc.client.Webhooks.Delete(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "id": res.ID, "deleted": res.Deleted}, nil
		},
	}
}

// toolGetAccountInfo reads safe read-only MyAccount metadata (never walletId or documents).
func toolGetAccountInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_account_info",
		Description: "Read safe account metadata: kind=commercial_info, checkout_config, account_number, fees, status, or opening_permission. Never exposes API keys or walletId.",
		Group:       "account",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["commercial_info","checkout_config","account_number","fees","status","opening_permission"]}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Read Asaas account metadata"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "commercial_info":
				info, _, err := acc.client.MyAccount.GetCommercialInfo(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "commercial_info": info}, nil
			case "checkout_config":
				cfg, _, err := acc.client.MyAccount.GetPaymentCheckoutConfig(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "checkout_config": cfg}, nil
			case "account_number":
				num, _, err := acc.client.MyAccount.GetAccountNumber(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "account_number": num}, nil
			case "fees":
				fees, _, err := acc.client.MyAccount.GetFees(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "fees": fees}, nil
			case "status":
				st, _, err := acc.client.MyAccount.GetStatus(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "status": st}, nil
			case "opening_permission":
				perm, _, err := acc.client.MyAccount.GetAccountOpeningPermission(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "opening_permission": perm}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind for get_account_info.", Hint: "Use commercial_info, checkout_config, account_number, fees, status, or opening_permission."}
			}
		},
	}
}

// toolDunningsInfo reads payment dunning (negativação) records, simulations, and history.
func toolDunningsInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "dunnings_info",
		Description: "Query payment dunnings: kind=list, get, simulate, available_payments, history, or partial_payments.",
		Group:       "dunnings",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["list","get","simulate","available_payments","history","partial_payments"]},
				"dunning_id":{"type":"string"},
				"payment_id":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Query payment dunnings"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			opts := asaas.ListOptions{
				Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
				Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "list":
				page, _, err := acc.client.Dunnings.List(ctx, asaas.PaymentDunningListOptions{ListOptions: opts})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "get":
				id := argString(call.Arguments, "dunning_id")
				if reqErr := requireNonEmpty("dunning_id", id); reqErr != nil {
					return nil, reqErr
				}
				d, _, err := acc.client.Dunnings.Get(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "dunning": d}, nil
			case "simulate":
				pid := argString(call.Arguments, "payment_id")
				if reqErr := requireNonEmpty("payment_id", pid); reqErr != nil {
					return nil, reqErr
				}
				sim, _, err := acc.client.Dunnings.Simulate(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "simulation": sim}, nil
			case "available_payments":
				page, _, err := acc.client.Dunnings.ListAvailablePayments(ctx, opts)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "history":
				id := argString(call.Arguments, "dunning_id")
				if reqErr := requireNonEmpty("dunning_id", id); reqErr != nil {
					return nil, reqErr
				}
				page, _, err := acc.client.Dunnings.ListHistory(ctx, id, opts)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "partial_payments":
				id := argString(call.Arguments, "dunning_id")
				if reqErr := requireNonEmpty("dunning_id", id); reqErr != nil {
					return nil, reqErr
				}
				page, _, err := acc.client.Dunnings.ListPartialPayments(ctx, id, opts)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind for dunnings_info.", Hint: "Use list, get, simulate, available_payments, history, or partial_payments."}
			}
		},
	}
}

// toolCancelDunning cancels a payment dunning.
func toolCancelDunning(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_dunning",
		Description:         "Cancel an active payment dunning by ID.",
		Group:               "dunnings",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["dunning_id"],
			"properties":{
				"account":{"type":"string"},
				"dunning_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel payment dunning", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "dunning_id")
			if reqErr := requireNonEmpty("dunning_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			d, _, err := acc.client.Dunnings.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Cancel payment dunning %s\nEnvironment: %s\nAccount: %s\nPayment: %s\nStatus: %s",
				id, acc.Environment, acc.Alias, d.Payment, d.Status)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "dunning_id")
			if reqErr := requireNonEmpty("dunning_id", id); reqErr != nil {
				return nil, reqErr
			}
			d, _, err := acc.client.Dunnings.Cancel(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "dunning": d}, nil
		},
	}
}

// toolListCreditBureauReports lists or inspects Serasa credit bureau reports.
func toolListCreditBureauReports(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_credit_bureau_reports",
		Description: "List Serasa credit bureau reports or inspect one by report_id.",
		Group:       "credit_bureau",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"report_id":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect credit bureau reports"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if id := argString(call.Arguments, "report_id"); id != "" {
				rep, _, gErr := acc.client.CreditBureau.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "report": rep}, nil
			}
			page, _, err := acc.client.CreditBureau.List(ctx, asaas.CreditBureauListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
		},
	}
}

// toolCreateCreditBureauReport requests a Serasa credit bureau report (paid query).
func toolCreateCreditBureauReport(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_credit_bureau_report",
		Description:         "Request a Serasa credit bureau report for a customer_id or cpf_cnpj (incurs Asaas query fee).",
		Group:               "credit_bureau",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"},
				"cpf_cnpj":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Request Serasa credit report", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			cid := argString(call.Arguments, "customer_id")
			doc := argString(call.Arguments, "cpf_cnpj")
			if cid == "" && doc == "" {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Provide customer_id or cpf_cnpj.", Hint: "Pass customer_id or cpf_cnpj."}
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Request Serasa credit bureau report (personal credit data query — may incur Asaas fee)\nEnvironment: %s\nAccount: %s", acc.Environment, acc.Alias)
			if cid != "" {
				custLabel, _, err := fetchCustomerLabel(ctx, acc, cid)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				fmt.Fprintf(&b, "\nCustomer: %s", custLabel)
			}
			if doc != "" {
				fmt.Fprintf(&b, "\nCPF/CNPJ: %s", sanitizePreviewSingleLine(doc, 32))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			cid := argStringPtr(call.Arguments, "customer_id")
			doc := argStringPtr(call.Arguments, "cpf_cnpj")
			if cid == nil && doc == nil {
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Provide customer_id or cpf_cnpj.", Hint: "Pass customer_id or cpf_cnpj."}
			}
			rep, _, err := acc.client.CreditBureau.Create(ctx, asaas.CreditBureauReportCreate{
				Customer: cid,
				CPFCNPJ:  doc,
			})
			if err != nil {
				return nil, translateCreateError("credit bureau report", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "report": rep}, nil
		},
	}
}

// toolListChargebacks lists chargebacks or inspects one by payment_id.
func toolListChargebacks(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_chargebacks",
		Description: "List chargebacks or inspect the chargeback for a specific payment_id.",
		Group:       "chargebacks",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect chargebacks"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if pid := argString(call.Arguments, "payment_id"); pid != "" {
				cb, _, gErr := acc.client.Chargebacks.GetByPayment(ctx, pid)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "chargeback": cb}, nil
			}
			page, _, err := acc.client.Chargebacks.List(ctx, asaas.ChargebackListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
		},
	}
}

// toolSandboxSimulate runs sandbox-only payment/chargeback/refund simulations.
func toolSandboxSimulate(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "sandbox_simulate",
		Description:         "Run a sandbox-only simulation on a payment_id: action=confirm_payment, force_overdue, simulate_chargeback, simulate_chargeback_dispute, simulate_chargeback_dispute_win, simulate_chargeback_dispute_lose, confirm_refund, or fail_refund. Refused on production accounts.",
		Group:               "sandbox",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["action","payment_id"],
			"properties":{
				"account":{"type":"string"},
				"action":{"type":"string","enum":["confirm_payment","force_overdue","simulate_chargeback","simulate_chargeback_dispute","simulate_chargeback_dispute_win","simulate_chargeback_dispute_lose","confirm_refund","fail_refund"]},
				"payment_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Run sandbox simulation", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			if acc.Environment != asaas.Sandbox {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: "sandbox_only", Message: "Sandbox simulations are only allowed on sandbox accounts.", Hint: "Select a sandbox account."}
			}
			pid := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", pid); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			action := strings.ToLower(argString(call.Arguments, "action"))
			if reqErr := requireNonEmpty("action", action); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			details, err := fetchPaymentPreviewLines(ctx, acc, pid, false)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("Sandbox simulation: %s on payment %s\nEnvironment: %s\nAccount: %s\n%s",
				sanitizePreviewSingleLine(action, 48), pid, acc.Environment, acc.Alias, details)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if acc.Environment != asaas.Sandbox {
				return nil, &sdkmcp.ToolError{Code: "sandbox_only", Message: "Sandbox simulations are only allowed on sandbox accounts.", Hint: "Select a sandbox account."}
			}
			pid := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", pid); reqErr != nil {
				return nil, reqErr
			}
			switch strings.ToLower(argString(call.Arguments, "action")) {
			case "confirm_payment":
				p, _, err := acc.client.Sandbox.ConfirmPayment(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
			case "force_overdue":
				p, _, err := acc.client.Sandbox.ForceOverdue(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
			case "simulate_chargeback":
				cb, _, err := acc.client.Sandbox.SimulateChargeback(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "chargeback": cb}, nil
			case "simulate_chargeback_dispute":
				cb, _, err := acc.client.Sandbox.SimulateChargebackDispute(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "chargeback": cb}, nil
			case "simulate_chargeback_dispute_win":
				cb, _, err := acc.client.Sandbox.SimulateChargebackDisputeWin(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "chargeback": cb}, nil
			case "simulate_chargeback_dispute_lose":
				cb, _, err := acc.client.Sandbox.SimulateChargebackDisputeLose(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "chargeback": cb}, nil
			case "confirm_refund":
				p, _, err := acc.client.Sandbox.ConfirmRefund(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
			case "fail_refund":
				p, _, err := acc.client.Sandbox.FailRefund(ctx, pid)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid sandbox action.", Hint: "Choose a supported sandbox action."}
			}
		},
	}
}
