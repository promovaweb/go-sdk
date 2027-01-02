package asaasmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// moneyOutTools returns the isolated "money_out" tool group covering transfers,
// outbound Pix QR code payment, bill payments, mobile recharges, anticipations,
// and refunds. This group is only registered when WithMoneyOut() is passed.
func moneyOutTools(accounts *AccountRegistry, _ *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolCreateTransfer(accounts),
		toolCancelTransfer(accounts),
		toolPayPixQRCode(accounts),
		toolPayBill(accounts),
		toolCancelBill(accounts),
		toolCreateMobileRecharge(accounts),
		toolCancelMobileRecharge(accounts),
		toolCreateAnticipation(accounts),
		toolCancelAnticipation(accounts),
		toolRefundPayment(accounts),
		toolRefundInstallment(accounts),
	}
}

// fetchCurrentBalanceText reads the live account balance for money-out
// confirmation previews so the human always sees available funds before
// confirming outbound money movement.
func fetchCurrentBalanceText(ctx context.Context, acc Account) (string, error) {
	bal, _, err := acc.client.Finance.Balance(ctx)
	if err != nil {
		return "", translateAsaasError(err)
	}
	return formatMoneyWithWords(bal.Balance), nil
}

// toolCreateTransfer transfers funds via Pix key or external bank account.
func toolCreateTransfer(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_transfer",
		Description:         "Send an outbound Pix or TED bank transfer. Isolated in group money_out (requires WithMoneyOut + write permission + human confirmation with amount in words, full destination, and current balance). Never retried automatically; network/5xx returns uncertain_outcome.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["value"],
			"properties":{
				"account":{"type":"string"},
				"value":{"type":"string","description":"Positive BRL amount, e.g. 250.00"},
				"operation_type":{"type":"string","enum":["PIX","TED"]},
				"pix_address_key":{"type":"string"},
				"pix_address_key_type":{"type":"string","enum":["CPF","CNPJ","EMAIL","PHONE","EVP"]},
				"bank_code":{"type":"string"},
				"owner_name":{"type":"string"},
				"owner_cpf_cnpj":{"type":"string"},
				"agency":{"type":"string"},
				"bank_account":{"type":"string"},
				"bank_account_digit":{"type":"string"},
				"bank_account_type":{"type":"string","enum":["CONTA_CORRENTE","CONTA_POUPANCA"]},
				"schedule_date":{"type":"string","description":"YYYY-MM-DD"},
				"description":{"type":"string"},
				"external_reference":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create outbound transfer", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			in, dest, err := buildTransferCreate(call.Arguments)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			balText, err := fetchCurrentBalanceText(ctx, acc)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "MONEY OUT: Create Asaas transfer\nEnvironment: %s\nAccount: %s\nCurrent balance: %s\nAmount: %s\nDestination: %s",
				acc.Environment, acc.Alias, balText, formatMoneyWithWords(in.Value), dest)
			if in.OperationType != nil {
				fmt.Fprintf(&b, "\nRail: %s", *in.OperationType)
			}
			if in.ScheduleDate != nil {
				fmt.Fprintf(&b, "\nSchedule date: %s", in.ScheduleDate.String())
			}
			if in.ExternalReference != nil {
				fmt.Fprintf(&b, "\nExternal reference: %s", quoteUntrustedPreviewLabel(*in.ExternalReference))
			}
			if in.Description != nil {
				fmt.Fprintf(&b, "\n%s", formatQuotedPreviewBody("DESCRIPTION", *in.Description))
			}
			return makePreview(acc, b.String()), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			in, _, err := buildTransferCreate(call.Arguments)
			if err != nil {
				return nil, err
			}
			tr, _, err := acc.client.Transfers.Create(ctx, in)
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"transfer":    projectTransfer(tr),
			}, nil
		},
	}
}

// buildTransferCreate validates transfer arguments and returns both the SDK
// request and a full human-readable destination summary for previews.
func buildTransferCreate(args map[string]any) (asaas.TransferCreate, string, error) {
	val, _, err := parseMoneyArg(args, "value", true)
	if err != nil {
		return asaas.TransferCreate{}, "", err
	}
	in := asaas.TransferCreate{
		Value:             val,
		Description:       argStringPtr(args, "description"),
		ExternalReference: argStringPtr(args, "external_reference"),
	}
	if rawOp := strings.ToUpper(argString(args, "operation_type")); rawOp != "" {
		op := asaas.TransferType(rawOp)
		in.OperationType = &op
	}
	if d, ok, dErr := parseDateArg(args, "schedule_date", false); dErr != nil {
		return asaas.TransferCreate{}, "", dErr
	} else if ok {
		in.ScheduleDate = &d
	}

	pixKey := argString(args, "pix_address_key")
	ownerName := argString(args, "owner_name")
	switch {
	case pixKey != "" && ownerName != "":
		return asaas.TransferCreate{}, "", &sdkmcp.ToolError{
			Code:    sdkmcp.CodeInvalidArguments,
			Message: "Provide either pix_address_key or bank account fields, not both.",
			Hint:    "Choose either a Pix key destination or a bank account destination.",
		}
	case pixKey != "":
		kt := asaas.PixKeyType(strings.ToUpper(argString(args, "pix_address_key_type")))
		if kt == "" {
			return asaas.TransferCreate{}, "", &sdkmcp.ToolError{
				Code:    sdkmcp.CodeInvalidArguments,
				Message: "pix_address_key_type is required when pix_address_key is provided.",
				Hint:    "Pass CPF, CNPJ, EMAIL, PHONE, or EVP.",
			}
		}
		in.PixAddressKey = &pixKey
		in.PixAddressKeyType = &kt
		return in, fmt.Sprintf("Pix (%s): %s", kt, quoteUntrustedPreviewLabel(pixKey)), nil
	case ownerName != "":
		ownerDoc := argString(args, "owner_cpf_cnpj")
		agency := argString(args, "agency")
		bankAcc := argString(args, "bank_account")
		digit := argString(args, "bank_account_digit")
		bankCode := argString(args, "bank_code")
		if ownerDoc == "" || agency == "" || bankAcc == "" || digit == "" || bankCode == "" {
			return asaas.TransferCreate{}, "", &sdkmcp.ToolError{
				Code:    sdkmcp.CodeInvalidArguments,
				Message: "Bank transfer requires bank_code, owner_name, owner_cpf_cnpj, agency, bank_account, and bank_account_digit.",
				Hint:    "Fill all bank destination fields or use pix_address_key instead.",
			}
		}
		ba := &asaas.TransferBankAccountRequest{
			Bank:         &asaas.TransferBankInput{Code: bankCode},
			OwnerName:    ownerName,
			CPFCNPJ:      ownerDoc,
			Agency:       agency,
			Account:      bankAcc,
			AccountDigit: digit,
		}
		if rawType := strings.ToUpper(argString(args, "bank_account_type")); rawType != "" {
			bat := asaas.BankAccountType(rawType)
			ba.BankAccountType = &bat
		}
		in.BankAccount = ba
		dest := fmt.Sprintf("Bank %s · Agency %s · Account %s-%s · Holder %s (%s)",
			sanitizePreviewSingleLine(bankCode, 16),
			sanitizePreviewSingleLine(agency, 16),
			sanitizePreviewSingleLine(bankAcc, 24),
			sanitizePreviewSingleLine(digit, 8),
			quoteUntrustedPreviewLabel(ownerName),
			maskCPFCNPJ(ownerDoc))
		return in, dest, nil
	default:
		return asaas.TransferCreate{}, "", &sdkmcp.ToolError{
			Code:    sdkmcp.CodeInvalidArguments,
			Message: "Transfer destination is required (pix_address_key or bank account details).",
			Hint:    "Provide pix_address_key + pix_address_key_type, or bank_code + owner_name + owner_cpf_cnpj + agency + bank_account + bank_account_digit.",
		}
	}
}

// toolCancelTransfer cancels a scheduled transfer.
func toolCancelTransfer(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_transfer",
		Description:         "Cancel a pending or scheduled Asaas transfer by ID.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["transfer_id"],
			"properties":{
				"account":{"type":"string"},
				"transfer_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel transfer", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "transfer_id")
			if reqErr := requireNonEmpty("transfer_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			tr, _, err := acc.client.Transfers.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Cancel Asaas transfer %s\nEnvironment: %s\nAccount: %s\nValue: %s\nCurrent status: %s",
				id, acc.Environment, acc.Alias, formatMoneyWithWords(tr.Value), tr.Status)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "transfer_id")
			if reqErr := requireNonEmpty("transfer_id", id); reqErr != nil {
				return nil, reqErr
			}
			tr, _, err := acc.client.Transfers.Cancel(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "transfer": projectTransfer(tr)}, nil
		},
	}
}

// toolPayPixQRCode pays a Pix QR code payload (money_out).
func toolPayPixQRCode(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "pay_pix_qr_code",
		Description:         "Pay a Pix copy-and-paste QR code. Decodes the QR code in the confirmation preview to show recipient/destination, amount in words, and current balance. Never retried automatically.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payload","value"],
			"properties":{
				"account":{"type":"string"},
				"payload":{"type":"string"},
				"value":{"type":"string"},
				"description":{"type":"string"},
				"schedule_date":{"type":"string","description":"YYYY-MM-DD"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Pay Pix QR code", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			payload := argString(call.Arguments, "payload")
			if reqErr := requireNonEmpty("payload", payload); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			balText, err := fetchCurrentBalanceText(ctx, acc)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			dest := "Pix QR payload: " + quoteUntrustedPreviewLabel(payload)
			if decoded, _, dErr := acc.client.Pix.DecodeQRCode(ctx, asaas.PixQRCodeDecodeRequest{Payload: payload}); dErr == nil && decoded.Receiver != nil {
				dest = fmt.Sprintf("Pix receiver %s (%s) · key %s",
					quoteUntrustedPreviewLabel(decoded.Receiver.Name),
					maskCPFCNPJ(decoded.Receiver.CPFCNPJ),
					quoteUntrustedPreviewLabel(decoded.PixKey))
			}
			var b strings.Builder
			fmt.Fprintf(&b, "MONEY OUT: Pay Pix QR code\nEnvironment: %s\nAccount: %s\nCurrent balance: %s\nAmount: %s\nDestination: %s",
				acc.Environment, acc.Alias, balText, formatMoneyWithWords(val), dest)
			if d, ok, dErr := parseDateArg(call.Arguments, "schedule_date", false); dErr != nil {
				return sdkmcp.Preview{}, dErr
			} else if ok {
				fmt.Fprintf(&b, "\nSchedule date: %s", d.String())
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
			payload := argString(call.Arguments, "payload")
			if reqErr := requireNonEmpty("payload", payload); reqErr != nil {
				return nil, reqErr
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return nil, err
			}
			in := asaas.PixQRCodePayRequest{
				QRCode:      asaas.PixQRCodePayInput{Payload: payload},
				Value:       val,
				Description: argStringPtr(call.Arguments, "description"),
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "schedule_date", false); dErr != nil {
				return nil, dErr
			} else if ok {
				in.ScheduleDate = &d
			}
			tx, _, err := acc.client.Pix.PayQRCode(ctx, in)
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "transaction": tx}, nil
		},
	}
}

// toolPayBill pays a boleto/bill (money_out).
func toolPayBill(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "pay_bill",
		Description:         "Pay a boleto/bill using its digitable line (identification_field). Shows amount in words, full destination, and current balance before confirmation. Never retried automatically.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["identification_field","value"],
			"properties":{
				"account":{"type":"string"},
				"identification_field":{"type":"string"},
				"value":{"type":"string"},
				"schedule_date":{"type":"string"},
				"description":{"type":"string"},
				"external_reference":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Pay bill", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			line := argString(call.Arguments, "identification_field")
			if reqErr := requireNonEmpty("identification_field", line); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			balText, err := fetchCurrentBalanceText(ctx, acc)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var b strings.Builder
			fmt.Fprintf(&b, "MONEY OUT: Pay bill\nEnvironment: %s\nAccount: %s\nCurrent balance: %s\nAmount: %s\nDestination (digitable line): %s",
				acc.Environment, acc.Alias, balText, formatMoneyWithWords(val), quoteUntrustedPreviewLabel(line))
			if d, ok, dErr := parseDateArg(call.Arguments, "schedule_date", false); dErr != nil {
				return sdkmcp.Preview{}, dErr
			} else if ok {
				fmt.Fprintf(&b, "\nSchedule date: %s", d.String())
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
			line := argString(call.Arguments, "identification_field")
			if reqErr := requireNonEmpty("identification_field", line); reqErr != nil {
				return nil, reqErr
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return nil, err
			}
			in := asaas.BillCreate{
				IdentificationField: line,
				Value:               &val,
				Description:         argStringPtr(call.Arguments, "description"),
				ExternalReference:   argStringPtr(call.Arguments, "external_reference"),
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "schedule_date", false); dErr != nil {
				return nil, dErr
			} else if ok {
				in.ScheduleDate = &d
			}
			bill, _, err := acc.client.Bills.Create(ctx, in)
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "bill": bill}, nil
		},
	}
}

// toolCancelBill cancels a scheduled bill payment.
func toolCancelBill(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_bill",
		Description:         "Cancel a pending or scheduled bill payment by ID.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["bill_id"],
			"properties":{
				"account":{"type":"string"},
				"bill_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel bill payment", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "bill_id")
			if reqErr := requireNonEmpty("bill_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			b, _, err := acc.client.Bills.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Cancel Asaas bill payment %s\nEnvironment: %s\nAccount: %s\nValue: %s\nCurrent status: %s",
				id, acc.Environment, acc.Alias, formatMoneyWithWords(b.Value), b.Status)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "bill_id")
			if reqErr := requireNonEmpty("bill_id", id); reqErr != nil {
				return nil, reqErr
			}
			bill, _, err := acc.client.Bills.Cancel(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "bill": bill}, nil
		},
	}
}

// toolCreateMobileRecharge performs a mobile phone recharge (money_out).
func toolCreateMobileRecharge(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_mobile_recharge",
		Description:         "Request a mobile phone recharge from account balance. Shows amount in words, destination phone, and current balance before confirmation. Never retried automatically.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["phone_number","value"],
			"properties":{
				"account":{"type":"string"},
				"phone_number":{"type":"string"},
				"value":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Create mobile phone recharge", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			phone := argString(call.Arguments, "phone_number")
			if reqErr := requireNonEmpty("phone_number", phone); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			balText, err := fetchCurrentBalanceText(ctx, acc)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			return makePreview(acc, fmt.Sprintf("MONEY OUT: Mobile phone recharge\nEnvironment: %s\nAccount: %s\nCurrent balance: %s\nAmount: %s\nDestination phone: %s",
				acc.Environment, acc.Alias, balText, formatMoneyWithWords(val), quoteUntrustedPreviewLabel(phone))), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			phone := argString(call.Arguments, "phone_number")
			if reqErr := requireNonEmpty("phone_number", phone); reqErr != nil {
				return nil, reqErr
			}
			val, _, err := parseMoneyArg(call.Arguments, "value", true)
			if err != nil {
				return nil, err
			}
			rec, _, err := acc.client.MobileRecharges.Create(ctx, asaas.MobilePhoneRechargeCreate{
				PhoneNumber: phone,
				Value:       val,
			})
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "recharge": rec}, nil
		},
	}
}

// toolCancelMobileRecharge cancels a pending mobile phone recharge.
func toolCancelMobileRecharge(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_mobile_recharge",
		Description:         "Cancel a pending mobile phone recharge by ID.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["recharge_id"],
			"properties":{
				"account":{"type":"string"},
				"recharge_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel mobile recharge", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "recharge_id")
			if reqErr := requireNonEmpty("recharge_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			rec, _, err := acc.client.MobileRecharges.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Cancel Asaas mobile recharge %s\nEnvironment: %s\nAccount: %s\nValue: %s\nCurrent status: %s",
				id, acc.Environment, acc.Alias, formatMoneyWithWords(rec.Value), rec.Status)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "recharge_id")
			if reqErr := requireNonEmpty("recharge_id", id); reqErr != nil {
				return nil, reqErr
			}
			rec, _, err := acc.client.MobileRecharges.Cancel(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "recharge": rec}, nil
		},
	}
}

// toolCreateAnticipation requests a receivable anticipation (money_out).
func toolCreateAnticipation(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "create_anticipation",
		Description:         "Request receivable anticipation for a payment_id or installment_id (incurs Asaas anticipation fee). Shows simulated value in words, target, and current balance before confirmation. Never retried automatically.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"installment_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Request receivable anticipation", false),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			pid := argString(call.Arguments, "payment_id")
			iid := argString(call.Arguments, "installment_id")
			if (pid == "" && iid == "") || (pid != "" && iid != "") {
				return sdkmcp.Preview{}, &sdkmcp.ToolError{
					Code:    sdkmcp.CodeInvalidArguments,
					Message: "Provide exactly one of payment_id or installment_id.",
					Hint:    "Pass either payment_id or installment_id (not both).",
				}
			}
			balText, err := fetchCurrentBalanceText(ctx, acc)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			var simReq asaas.AnticipationSimulateRequest
			if pid != "" {
				simReq.Payment = &pid
			} else {
				simReq.Installment = &iid
			}
			sim, _, err := acc.client.Anticipations.Simulate(ctx, simReq)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			target := "payment " + pid
			if iid != "" {
				target = "installment " + iid
			}
			var netVal, feeVal asaas.Money
			if sim.NetValue != nil {
				netVal = *sim.NetValue
			}
			if sim.Fee != nil {
				feeVal = *sim.Fee
			}
			return makePreview(acc, fmt.Sprintf("MONEY OUT / FEE: Request anticipation\nEnvironment: %s\nAccount: %s\nCurrent balance: %s\nDestination (target): %s\nAnticipated net value: %s (fee: %s)",
				acc.Environment, acc.Alias, balText, target, formatMoneyWithWords(netVal), formatMoneyWithWords(feeVal))), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			pid := argString(call.Arguments, "payment_id")
			iid := argString(call.Arguments, "installment_id")
			if (pid == "" && iid == "") || (pid != "" && iid != "") {
				return nil, &sdkmcp.ToolError{
					Code:    sdkmcp.CodeInvalidArguments,
					Message: "Provide exactly one of payment_id or installment_id.",
					Hint:    "Pass either payment_id or installment_id (not both).",
				}
			}
			ant, _, err := acc.client.Anticipations.Create(ctx, asaas.AnticipationCreate{
				Payment:     pid,
				Installment: iid,
			})
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "anticipation": ant}, nil
		},
	}
}

// toolCancelAnticipation cancels a pending anticipation.
func toolCancelAnticipation(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "cancel_anticipation",
		Description:         "Cancel a pending receivable anticipation by ID.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionDelete,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["anticipation_id"],
			"properties":{
				"account":{"type":"string"},
				"anticipation_id":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.DestructiveAnnotations("Cancel anticipation", true),
		Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			id := argString(call.Arguments, "anticipation_id")
			if reqErr := requireNonEmpty("anticipation_id", id); reqErr != nil {
				return sdkmcp.Preview{}, reqErr
			}
			ant, _, err := acc.client.Anticipations.Get(ctx, id)
			if err != nil {
				return sdkmcp.Preview{}, translateAsaasError(err)
			}
			return makePreview(acc, fmt.Sprintf("Cancel Asaas anticipation %s\nEnvironment: %s\nAccount: %s\nValue: %s\nCurrent status: %s",
				id, acc.Environment, acc.Alias, formatMoneyWithWords(ant.Value), ant.Status)), nil
		},
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "anticipation_id")
			if reqErr := requireNonEmpty("anticipation_id", id); reqErr != nil {
				return nil, reqErr
			}
			ant, _, err := acc.client.Anticipations.Cancel(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "anticipation": ant}, nil
		},
	}
}

// toolRefundPayment refunds a payment (standard, bank slip, or lean) in group money_out.
func toolRefundPayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "refund_payment",
		Description:         "Refund a paid charge (full or partial, or bank slip refund). Shows amount in words, customer destination fetched from Asaas, and current balance before confirmation. Never retried automatically.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"value":{"type":"string","description":"Optional partial refund amount in BRL; omit for full refund."},
				"description":{"type":"string"},
				"bank_slip":{"type":"boolean","description":"Use bank slip refund endpoint when true."},
				"lean":{"type":"boolean","description":"Use lean refund endpoint when true."}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Refund payment", false),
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
			custLabel, _, err := fetchCustomerLabel(ctx, acc, cur.Customer)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			balText, err := fetchCurrentBalanceText(ctx, acc)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			refundAmt := cur.Value
			if partial, ok, pErr := parseMoneyArg(call.Arguments, "value", false); pErr != nil {
				return sdkmcp.Preview{}, pErr
			} else if ok {
				refundAmt = partial
			}
			var b strings.Builder
			fmt.Fprintf(&b, "MONEY OUT: Refund Asaas payment %s\nEnvironment: %s\nAccount: %s\nCurrent balance: %s\nRefund amount: %s\nDestination (customer): %s\nBank slip: %v\nLean: %v",
				id, acc.Environment, acc.Alias, balText, formatMoneyWithWords(refundAmt), custLabel, argBool(call.Arguments, "bank_slip"), argBool(call.Arguments, "lean"))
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
			id := argString(call.Arguments, "payment_id")
			if reqErr := requireNonEmpty("payment_id", id); reqErr != nil {
				return nil, reqErr
			}
			if argBool(call.Arguments, "bank_slip") {
				res, _, bErr := acc.client.Payments.RefundBankSlip(ctx, id)
				if bErr != nil {
					return nil, translateMoneyError(bErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "bank_slip_refund": res}, nil
			}
			in := asaas.PaymentRefundRequest{
				Description: argStringPtr(call.Arguments, "description"),
			}
			if partial, ok, pErr := parseMoneyArg(call.Arguments, "value", false); pErr != nil {
				return nil, pErr
			} else if ok {
				in.Value = &partial
			}
			if argBool(call.Arguments, "lean") {
				lp, _, lErr := acc.client.Payments.Lean.Refund(ctx, id, in)
				if lErr != nil {
					return nil, translateMoneyError(lErr)
				}
				return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectLeanPayment(lp)}, nil
			}
			p, _, err := acc.client.Payments.Refund(ctx, id, in)
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "payment": projectPayment(p)}, nil
		},
	}
}

// toolRefundInstallment refunds an installment plan in group money_out.
func toolRefundInstallment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:                "refund_installment",
		Description:         "Refund an installment plan (full or partial). Shows amount in words, customer destination, and current balance before confirmation. Never retried automatically.",
		Group:               "money_out",
		Permission:          sdkmcp.PermissionWrite,
		RequireConfirmation: true,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["installment_id"],
			"properties":{
				"account":{"type":"string"},
				"installment_id":{"type":"string"},
				"value":{"type":"string","description":"Optional partial refund amount in BRL; omit for full refund."}
			}
		}`),
		Annotations: sdkmcp.WriteAnnotations("Refund installment plan", false),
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
			balText, err := fetchCurrentBalanceText(ctx, acc)
			if err != nil {
				return sdkmcp.Preview{}, err
			}
			refundAmt := inst.Value
			if partial, ok, pErr := parseMoneyArg(call.Arguments, "value", false); pErr != nil {
				return sdkmcp.Preview{}, pErr
			} else if ok {
				refundAmt = partial
			}
			return makePreview(acc, fmt.Sprintf("MONEY OUT: Refund Asaas installment %s\nEnvironment: %s\nAccount: %s\nCurrent balance: %s\nRefund amount: %s\nDestination (customer): %s",
				id, acc.Environment, acc.Alias, balText, formatMoneyWithWords(refundAmt), custLabel)), nil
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
			var in asaas.InstallmentRefundRequest
			if partial, ok, pErr := parseMoneyArg(call.Arguments, "value", false); pErr != nil {
				return nil, pErr
			} else if ok {
				in.Value = &partial
			}
			inst, _, err := acc.client.Installments.Refund(ctx, id, in)
			if err != nil {
				return nil, translateMoneyError(err)
			}
			return map[string]any{"account": acc.Alias, "environment": string(acc.Environment), "installment_id": inst.ID, "value": inst.Value.String()}, nil
		},
	}
}
