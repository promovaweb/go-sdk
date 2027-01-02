package asaasmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// pixAndFinanceTools returns optional tools for Pix, Pix Automatic,
// Pix Recurring, split statistics, bills info, anticipations info/config,
// and mobile recharge info.
func pixAndFinanceTools(accounts *AccountRegistry) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolPixInfo(accounts),
		toolListPixTransactions(accounts),
		toolCreatePixKey(accounts),
		toolCreatePixQRCode(accounts),
		toolDeletePixResource(accounts),
		toolPixAutomaticInfo(accounts),
		toolManagePixAutomatic(accounts),
		toolPixRecurringInfo(accounts),
		toolCancelPixRecurring(accounts),
		toolGetSplitStatistics(accounts),
		toolBillsInfo(accounts),
		toolAnticipationsInfo(accounts),
		toolUpdateAnticipationConfig(accounts),
		toolMobileRechargesInfo(accounts),
	}
}

// toolPixInfo reads Pix keys, external key lookup, token bucket, or decodes a QR code.
func toolPixInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "pix_info",
		Description: "Read Pix information: kind=list_keys, get_key, lookup_external_key, token_bucket, or decode_qr_code.",
		Group:       "pix",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["list_keys","get_key","lookup_external_key","token_bucket","decode_qr_code"]},
				"key_id":{"type":"string"},
				"key_type":{"type":"string"},
				"key":{"type":"string"},
				"payload":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Query Pix keys or decode QR code"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "list_keys":
				page, _, err := acc.client.Pix.ListKeys(ctx, asaas.PixAddressKeyListOptions{
					ListOptions: asaas.ListOptions{
						Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
						Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
					},
				})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "get_key":
				id := argString(call.Arguments, "key_id")
				if reqErr := requireNonEmpty("key_id", id); reqErr != nil {
					return nil, reqErr
				}
				k, _, err := acc.client.Pix.GetKey(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "key": k}, nil
			case "lookup_external_key":
				kt := asaas.PixKeyType(strings.ToUpper(argString(call.Arguments, "key_type")))
				kv := argString(call.Arguments, "key")
				if err := requireNonEmpty("key_type", string(kt)); err != nil {
					return nil, err
				}
				if reqErr := requireNonEmpty("key", kv); reqErr != nil {
					return nil, reqErr
				}
				ext, _, err := acc.client.Pix.LookupExternalKey(ctx, kt, kv)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "external_key": ext}, nil
			case "token_bucket":
				tb, _, err := acc.client.Pix.TokenBucket(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "token_bucket": tb}, nil
			case "decode_qr_code":
				payload := argString(call.Arguments, "payload")
				if reqErr := requireNonEmpty("payload", payload); reqErr != nil {
					return nil, reqErr
				}
				dec, _, err := acc.client.Pix.DecodeQRCode(ctx, asaas.PixQRCodeDecodeRequest{Payload: payload})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "decoded": dec}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind for pix_info.", Hint: "Use list_keys, get_key, lookup_external_key, token_bucket, or decode_qr_code."}
			}
		},
	}
}

// toolListPixTransactions lists or inspects Pix transactions.
func toolListPixTransactions(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_pix_transactions",
		Description: "List Pix transactions or inspect one transaction by transaction_id.",
		Group:       "pix",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"transaction_id":{"type":"string"},
				"status":{"type":"string"},
				"type":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect Pix transactions"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if id := argString(call.Arguments, "transaction_id"); id != "" {
				tx, _, gErr := acc.client.Pix.GetTransaction(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "transaction": tx}, nil
			}
			page, _, err := acc.client.Pix.ListTransactions(ctx, asaas.PixTransactionListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				Status: asaas.PixTransactionStatus(strings.ToUpper(argString(call.Arguments, "status"))),
				Type:   asaas.PixTransactionType(strings.ToUpper(argString(call.Arguments, "type"))),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
		},
	}
}

// toolCreatePixKey registers a new Pix EVP key on the account.
func toolCreatePixKey(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_pix_key",
		Description:         "Create a new Pix key on the Asaas account (typically EVP).",
		Group:               "pix",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"type":{"type":"string","default":"EVP"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create Pix key", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			kt := strings.ToUpper(argString(call.Arguments, "type"))
			if kt == "" {
				kt = string(asaas.PixKeyTypeEVP)
			}
			return makePreview(acc, fmt.Sprintf("Create Pix key (%s)\nEnvironment: %s\nAccount: %s", kt, acc.Environment, acc.Alias)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			kt := strings.ToUpper(argString(call.Arguments, "type"))
			if kt == "" {
				kt = string(asaas.PixKeyTypeEVP)
			}
			k, _, err := acc.client.Pix.CreateKey(ctx, asaas.PixAddressKeyCreate{Type: asaas.PixKeyType(kt)})
			if err != nil {
				return nil, translateCreateError("Pix key", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "key": k}, nil
		},
	}
}

// toolCreatePixQRCode creates a static Pix QR code for receiving payments.
func toolCreatePixQRCode(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_pix_qr_code",
		Description:         "Create a static Pix QR code for receiving payments.",
		Group:               "pix",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"address_key":{"type":"string"},
				"value":{"type":"string"},
				"description":{"type":"string"},
				"external_reference":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create static Pix QR code", false),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "Create static Pix QR code\nEnvironment: %s\nAccount: %s", acc.Environment, acc.Alias)
			if k := argString(call.Arguments, "address_key"); k != "" {
				fmt.Fprintf(&b, "\nAddress key: %s", quoteUntrustedPreviewLabel(k))
			}
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return sdkmcp.Preview{}, mErr
			} else if ok {
				fmt.Fprintf(&b, "\nValue: %s", formatMoneyWithWords(v))
			}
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
			in := asaas.PixStaticQRCodeCreate{
				AddressKey:        argStringPtr(call.Arguments, "address_key"),
				Description:       argStringPtr(call.Arguments, "description"),
				ExternalReference: argStringPtr(call.Arguments, "external_reference"),
			}
			if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
				return nil, mErr
			} else if ok {
				in.Value = &v
			}
			qr, _, err := acc.client.Pix.CreateStaticQRCode(ctx, in)
			if err != nil {
				return nil, translateCreateError("static Pix QR code", err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "qr_code": qr}, nil
		},
	}
}

// toolDeletePixResource deletes a Pix key, static QR code, or cancels a Pix transaction.
func toolDeletePixResource(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "delete_pix_resource",
		Description:         "Delete a Pix key (kind=\"key\"), delete a static QR code (kind=\"static_qr\"), or cancel a scheduled Pix transaction (kind=\"transaction\").",
		Group:               "pix",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind","id"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["key","static_qr","transaction"]},
				"id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Delete Pix resource", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			kind := strings.ToLower(argString(call.Arguments, "kind"))
			id := argString(call.Arguments, "id")
			if reqErr := requireNonEmpty("id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			switch kind {
			case "key":
				k, _, err := acc.client.Pix.GetKey(ctx, id)
				if err != nil {
					return sdkmcp.Preview{}, translateAsaasError(err)
				}
				return makePreview(acc, fmt.Sprintf("Delete Pix key %s (%s: %s)\nEnvironment: %s\nAccount: %s",
					id, k.Type, quoteUntrustedPreviewLabel(k.Key), acc.Environment, acc.Alias)), nil
			case "static_qr":
				return makePreview(acc, fmt.Sprintf("Delete static Pix QR code %s\nEnvironment: %s\nAccount: %s",
					id, acc.Environment, acc.Alias)), nil
			case "transaction":
				tx, _, err := acc.client.Pix.GetTransaction(ctx, id)
				if err != nil {
					return sdkmcp.Preview{}, translateAsaasError(err)
				}
				return makePreview(acc, fmt.Sprintf("Cancel Pix transaction %s\nEnvironment: %s\nAccount: %s\nValue: %s\nStatus: %s",
					id, acc.Environment, acc.Alias, formatMoneyWithWords(tx.Value), tx.Status)), nil
			default:
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind (expected key, static_qr, or transaction).", Hint: "Use kind=key, static_qr, or transaction."}
			}
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "id")
			if reqErr := requireNonEmpty("id", id); reqErr != nil {
				return nil, reqErr
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "key":
				res, _, err := acc.client.Pix.DeleteKey(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "key": res}, nil
			case "static_qr":
				res, _, err := acc.client.Pix.DeleteStaticQRCode(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "result": res}, nil
			case "transaction":
				res, _, err := acc.client.Pix.CancelTransaction(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "transaction": res}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind.", Hint: "Use key, static_qr, or transaction."}
			}
		},
	}
}

// toolPixAutomaticInfo reads Pix Automático authorizations and payment instructions.
func toolPixAutomaticInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "pix_automatic_info",
		Description: "Read Pix Automático data: kind=list_authorizations, get_authorization, list_instructions, or get_instruction.",
		Group:       "pix",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["list_authorizations","get_authorization","list_instructions","get_instruction"]},
				"id":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Query Pix Automático"),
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
			case "list_authorizations":
				page, _, err := acc.client.Pix.Automatic.ListAuthorizations(ctx, asaas.PixAutomaticAuthorizationListOptions{ListOptions: opts})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "get_authorization":
				id := argString(call.Arguments, "id")
				if reqErr := requireNonEmpty("id", id); reqErr != nil {
					return nil, reqErr
				}
				res, _, err := acc.client.Pix.Automatic.GetAuthorization(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "authorization": res}, nil
			case "list_instructions":
				page, _, err := acc.client.Pix.Automatic.ListPaymentInstructions(ctx, asaas.PixAutomaticInstructionListOptions{ListOptions: opts})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "get_instruction":
				id := argString(call.Arguments, "id")
				if reqErr := requireNonEmpty("id", id); reqErr != nil {
					return nil, reqErr
				}
				res, _, err := acc.client.Pix.Automatic.GetPaymentInstruction(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "instruction": res}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind.", Hint: "Use list_authorizations, get_authorization, list_instructions, or get_instruction."}
			}
		},
	}
}

// toolManagePixAutomatic creates/cancels Pix Automático authorizations or retries payment instructions.
func toolManagePixAutomatic(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "manage_pix_automatic",
		Description:         "Manage Pix Automático: action=create_authorization, cancel_authorization, or retry_instruction.",
		Group:               "pix",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["action"],
			"properties":{
				"account":{"type":"string"},
				"action":{"type":"string","enum":["create_authorization","cancel_authorization","retry_instruction"]},
				"id":{"type":"string"},
				"customer_id":{"type":"string"},
				"contract_id":{"type":"string"},
				"frequency":{"type":"string"},
				"start_date":{"type":"string"},
				"due_date":{"type":"string"},
				"value":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Manage Pix Automático", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			action := strings.ToLower(argString(call.Arguments, "action"))
			switch action {
			case "create_authorization":
				if rejErr := rejectUnusedArgs(action, call.Arguments, "id", "due_date"); rejErr != nil {
					return sdkmcp.Preview{}, rejErr
				}
				cid := argString(call.Arguments, "customer_id")
				contract := argString(call.Arguments, "contract_id")
				freq := strings.ToUpper(argString(call.Arguments, "frequency"))
				if reqErr := requireNonEmpty("customer_id", cid); reqErr != nil {
					return sdkmcp.Preview{}, reqErr
				}
				if reqErr := requireNonEmpty("contract_id", contract); reqErr != nil {
					return sdkmcp.Preview{}, reqErr
				}
				if reqErr := requireNonEmpty("frequency", freq); reqErr != nil {
					return sdkmcp.Preview{}, reqErr
				}
				sd, _, err := parseDateArg(call.Arguments, "start_date", true)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				custLabel, _, err := fetchCustomerLabel(ctx, acc, cid)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				var b strings.Builder
				fmt.Fprintf(&b, "Pix Automático: create_authorization\nEnvironment: %s\nAccount: %s\nCustomer: %s\nContract ID: %s\nFrequency: %s\nStart date: %s",
					acc.Environment, acc.Alias, custLabel, quoteUntrustedPreviewLabel(contract), freq, sd.String())
				if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
					return sdkmcp.Preview{}, mErr
				} else if ok {
					fmt.Fprintf(&b, "\nValue: %s", formatMoneyWithWords(v))
				}
				return makePreview(acc, b.String()), nil
			case "cancel_authorization":
				if rejErr := rejectUnusedArgs(action, call.Arguments, "customer_id", "contract_id", "frequency", "start_date", "due_date", "value"); rejErr != nil {
					return sdkmcp.Preview{}, rejErr
				}
				id := argString(call.Arguments, "id")
				if reqErr := requireNonEmpty("id", id); reqErr != nil {
					return sdkmcp.Preview{}, reqErr
				}
				authRec, _, err := acc.client.Pix.Automatic.GetAuthorization(ctx, id)
				if err != nil {
					return sdkmcp.Preview{}, translateAsaasError(err)
				}
				return makePreview(acc, fmt.Sprintf("Pix Automático: cancel_authorization %s\nEnvironment: %s\nAccount: %s\nContract: %s\nStatus: %s",
					id, acc.Environment, acc.Alias, quoteUntrustedPreviewLabel(authRec.ContractID), authRec.Status)), nil
			case "retry_instruction":
				if rejErr := rejectUnusedArgs(action, call.Arguments, "customer_id", "contract_id", "frequency", "start_date", "value"); rejErr != nil {
					return sdkmcp.Preview{}, rejErr
				}
				id := argString(call.Arguments, "id")
				if reqErr := requireNonEmpty("id", id); reqErr != nil {
					return sdkmcp.Preview{}, reqErr
				}
				dd, _, err := parseDateArg(call.Arguments, "due_date", true)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				inst, _, err := acc.client.Pix.Automatic.GetPaymentInstruction(ctx, id)
				if err != nil {
					return sdkmcp.Preview{}, translateAsaasError(err)
				}
				return makePreview(acc, fmt.Sprintf("Pix Automático: retry_instruction %s\nEnvironment: %s\nAccount: %s\nPayment ID: %s\nCurrent status: %s\nNew due date: %s",
					id, acc.Environment, acc.Alias, inst.PaymentID, inst.Status, dd.String())), nil
			default:
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid action.", Hint: "Use create_authorization, cancel_authorization, or retry_instruction."}
			}
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			switch strings.ToLower(argString(call.Arguments, "action")) {
			case "create_authorization":
				cid := argString(call.Arguments, "customer_id")
				contract := argString(call.Arguments, "contract_id")
				freq := strings.ToUpper(argString(call.Arguments, "frequency"))
				if reqErr := requireNonEmpty("customer_id", cid); reqErr != nil {
					return nil, reqErr
				}
				if reqErr := requireNonEmpty("contract_id", contract); reqErr != nil {
					return nil, reqErr
				}
				if reqErr := requireNonEmpty("frequency", freq); reqErr != nil {
					return nil, reqErr
				}
				sd, _, err := parseDateArg(call.Arguments, "start_date", true)
				if err != nil {
					return nil, err
				}
				in := asaas.PixAutomaticAuthorizationCreate{
					CustomerID: cid,
					ContractID: contract,
					Frequency:  freq,
					StartDate:  sd,
				}
				if v, ok, mErr := parseMoneyArg(call.Arguments, "value", false); mErr != nil {
					return nil, mErr
				} else if ok {
					in.Value = &v
				}
				res, _, err := acc.client.Pix.Automatic.CreateAuthorization(ctx, in)
				if err != nil {
					return nil, translateCreateError("Pix Automatic authorization", err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "authorization": res}, nil
			case "cancel_authorization":
				id := argString(call.Arguments, "id")
				if reqErr := requireNonEmpty("id", id); reqErr != nil {
					return nil, reqErr
				}
				res, _, err := acc.client.Pix.Automatic.CancelAuthorization(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "authorization": res}, nil
			case "retry_instruction":
				id := argString(call.Arguments, "id")
				if reqErr := requireNonEmpty("id", id); reqErr != nil {
					return nil, reqErr
				}
				dd, _, err := parseDateArg(call.Arguments, "due_date", true)
				if err != nil {
					return nil, err
				}
				if _, err := acc.client.Pix.Automatic.RetryPaymentInstruction(ctx, id, asaas.PixAutomaticInstructionRetryRequest{DueDate: dd}); err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "retried": true, "id": id}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid action.", Hint: "Use create_authorization, cancel_authorization, or retry_instruction."}
			}
		},
	}
}

// toolPixRecurringInfo reads recurring Pix transactions and their scheduled items.
func toolPixRecurringInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "pix_recurring_info",
		Description: "List recurring Pix transactions, inspect one by recurring_id, or list its items (include_items: true).",
		Group:       "pix",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"recurring_id":{"type":"string"},
				"include_items":{"type":"boolean"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Query recurring Pix"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if id := argString(call.Arguments, "recurring_id"); id != "" {
				rec, _, gErr := acc.client.Pix.Recurring.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				res := map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "recurring": rec}
				if argBool(call.Arguments, "include_items") {
					page, _, iErr := acc.client.Pix.Recurring.ListItems(ctx, id, asaas.ListOptions{Limit: 50})
					if iErr != nil {
						return nil, translateAsaasError(iErr)
					}
					res["items"] = page.Data
				}
				return res, nil
			}
			page, _, err := acc.client.Pix.Recurring.List(ctx, asaas.PixRecurringListOptions{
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

// toolCancelPixRecurring cancels a recurring Pix schedule or a single scheduled item.
func toolCancelPixRecurring(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_pix_recurring",
		Description:         "Cancel a recurring Pix transaction (recurring_id) or one scheduled item (item_id).",
		Group:               "pix",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"recurring_id":{"type":"string"},
				"item_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel recurring Pix", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			rid := argString(call.Arguments, "recurring_id")
			iid := argString(call.Arguments, "item_id")
			if (rid == "" && iid == "") || (rid != "" && iid != "") {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Provide exactly one of recurring_id or item_id.", Hint: "Pass recurring_id or item_id (not both)."}
			}
			if rid != "" {
				rec, _, err := acc.client.Pix.Recurring.Get(ctx, rid)
				if err != nil {
					return sdkmcp.Preview{}, translateAsaasError(err)
				}
				return makePreview(acc, fmt.Sprintf("Cancel recurring Pix %s\nEnvironment: %s\nAccount: %s\nValue: %s\nStatus: %s",
					rid, acc.Environment, acc.Alias, formatMoneyWithWords(rec.Value), rec.Status)), nil
			}
			return makePreview(acc, fmt.Sprintf("Cancel recurring Pix item %s\nEnvironment: %s\nAccount: %s", iid, acc.Environment, acc.Alias)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if iid := argString(call.Arguments, "item_id"); iid != "" {
				item, _, iErr := acc.client.Pix.Recurring.CancelItem(ctx, iid)
				if iErr != nil {
					return nil, translateAsaasError(iErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "item": item}, nil
			}
			rid := argString(call.Arguments, "recurring_id")
			if reqErr := requireNonEmpty("recurring_id", rid); reqErr != nil {
				return nil, reqErr
			}
			rec, _, err := acc.client.Pix.Recurring.Cancel(ctx, rid)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "recurring": rec}, nil
		},
	}
}

// toolGetSplitStatistics reads aggregated split income/value statistics.
func toolGetSplitStatistics(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_split_statistics",
		Description: "Get aggregated split statistics (income and outgoing split values) for the account.",
		Group:       "finance",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string"}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get split statistics"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			st, _, err := acc.client.Finance.SplitStatistics(ctx)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "split_statistics": st}, nil
		},
	}
}

// toolBillsInfo lists, inspects, or simulates bill payments (read-only).
func toolBillsInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "bills_info",
		Description: "List bill payments, inspect one by bill_id, or simulate a boleto payment by identification_field.",
		Group:       "bills",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"bill_id":{"type":"string"},
				"identification_field":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List, inspect, or simulate bills"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if line := argString(call.Arguments, "identification_field"); line != "" {
				sim, _, sErr := acc.client.Bills.Simulate(ctx, asaas.BillSimulateRequest{IdentificationField: &line})
				if sErr != nil {
					return nil, translateAsaasError(sErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "simulation": sim}, nil
			}
			if id := argString(call.Arguments, "bill_id"); id != "" {
				b, _, gErr := acc.client.Bills.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "bill": b}, nil
			}
			page, _, err := acc.client.Bills.List(ctx, asaas.BillListOptions{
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

// toolAnticipationsInfo lists, inspects, simulates, or checks limits/config for anticipations.
func toolAnticipationsInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "anticipations_info",
		Description: "Query anticipations: kind=list, get, simulate, limits, or configuration.",
		Group:       "anticipations",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["kind"],
			"properties":{
				"account":{"type":"string"},
				"kind":{"type":"string","enum":["list","get","simulate","limits","configuration"]},
				"anticipation_id":{"type":"string"},
				"payment_id":{"type":"string"},
				"installment_id":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Query anticipations"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			switch strings.ToLower(argString(call.Arguments, "kind")) {
			case "list":
				page, _, err := acc.client.Anticipations.List(ctx, asaas.AnticipationListOptions{
					ListOptions: asaas.ListOptions{
						Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
						Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
					},
				})
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
			case "get":
				id := argString(call.Arguments, "anticipation_id")
				if reqErr := requireNonEmpty("anticipation_id", id); reqErr != nil {
					return nil, reqErr
				}
				ant, _, err := acc.client.Anticipations.Get(ctx, id)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "anticipation": ant}, nil
			case "simulate":
				pid := argString(call.Arguments, "payment_id")
				iid := argString(call.Arguments, "installment_id")
				if pid == "" && iid == "" {
					return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Provide payment_id or installment_id.", Hint: "Pass payment_id or installment_id."}
				}
				var req asaas.AnticipationSimulateRequest
				if pid != "" {
					req.Payment = &pid
				} else {
					req.Installment = &iid
				}
				sim, _, err := acc.client.Anticipations.Simulate(ctx, req)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "simulation": sim}, nil
			case "limits":
				lim, _, err := acc.client.Anticipations.Limits(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "limits": lim}, nil
			case "configuration":
				cfg, _, err := acc.client.Anticipations.GetConfiguration(ctx)
				if err != nil {
					return nil, translateAsaasError(err)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "configuration": cfg}, nil
			default:
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Invalid kind.", Hint: "Use list, get, simulate, limits, or configuration."}
			}
		},
	}
}

// toolUpdateAnticipationConfig toggles automatic credit card anticipation.
func toolUpdateAnticipationConfig(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "update_anticipation_config",
		Description:         "Enable or disable automatic credit card anticipation on the account.",
		Group:               "anticipations",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["credit_card_automatic_enabled"],
			"properties":{
				"account":{"type":"string"},
				"credit_card_automatic_enabled":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Update anticipation configuration", true),
		Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			en := argBoolPtr(call.Arguments, "credit_card_automatic_enabled")
			if en == nil {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Missing credit_card_automatic_enabled.", Hint: "Pass true or false."}
			}
			return makePreview(acc, fmt.Sprintf("Update automatic anticipation config\nEnvironment: %s\nAccount: %s\nCredit card automatic enabled: %v", acc.Environment, acc.Alias, *en)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			en := argBoolPtr(call.Arguments, "credit_card_automatic_enabled")
			if en == nil {
				return nil, &sdkmcp.ToolError{Code: sdkmcp.CodeInvalidArguments, Message: "Missing credit_card_automatic_enabled.", Hint: "Pass true or false."}
			}
			cfg, _, err := acc.client.Anticipations.UpdateConfiguration(ctx, asaas.AnticipationConfiguration{
				CreditCardAutomaticEnabled: *en,
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "configuration": cfg}, nil
		},
	}
}

// toolMobileRechargesInfo lists, inspects, or looks up mobile recharge providers.
func toolMobileRechargesInfo(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "mobile_recharges_info",
		Description: "List mobile recharges, inspect one by recharge_id, or find carrier values by phone_number.",
		Group:       "mobile_recharges",
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"recharge_id":{"type":"string"},
				"phone_number":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Query mobile recharges"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if phone := argString(call.Arguments, "phone_number"); phone != "" {
				prov, _, pErr := acc.client.MobileRecharges.FindProvider(ctx, phone)
				if pErr != nil {
					return nil, translateAsaasError(pErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "provider": prov}, nil
			}
			if id := argString(call.Arguments, "recharge_id"); id != "" {
				rec, _, gErr := acc.client.MobileRecharges.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "recharge": rec}, nil
			}
			page, _, err := acc.client.MobileRecharges.List(ctx, asaas.ListOptions{
				Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
				Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "items": page.Data, "has_more": page.HasMore}, nil
		},
	}
}
