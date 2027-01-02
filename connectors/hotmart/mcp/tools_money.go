package hotmartmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
)

// lookupSaleLabel fetches a sale's product, buyer, price, and current status
// from the Hotmart API for money-moving confirmation previews, refusing the
// preview when the sale cannot be verified or its status is not in allowed.
func lookupSaleLabel(ctx context.Context, cli *hotmart.Client, transaction string, allowed ...hotmart.TransactionStatus) (string, error) {
	page, _, err := cli.Sales.History(ctx, hotmart.SalesHistoryOptions{
		ListOptions: hotmart.ListOptions{MaxResults: 1},
		Transaction: transaction,
	})
	if err != nil {
		return "", translateReadError(err)
	}
	if len(page.Items) == 0 || page.Items[0].Purchase.Transaction != transaction {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeNotFound,
			fmt.Sprintf("Sale transaction %s was not found in this Hotmart account.", sanitizeIdentifier(transaction)),
			"Call hotmart_get_sale_details to verify the transaction code before retrying.",
		)
	}
	s := page.Items[0]
	if len(allowed) > 0 {
		ok := false
		for _, st := range allowed {
			if s.Purchase.Status == st {
				ok = true
				break
			}
		}
		if !ok {
			return "", sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Sale transaction %s has status %s, which is not eligible for this action.", sanitizeIdentifier(s.Purchase.Transaction), s.Purchase.Status),
				"Call hotmart_get_sale_details to review the sale status before retrying.",
			)
		}
	}
	return fmt.Sprintf("transaction %s (product=%s, buyer=%s, amount=%s %s, status=%s)",
		sanitizeIdentifier(s.Purchase.Transaction),
		sdkmcp.QuotePreviewLabel(s.Product.Name),
		sdkmcp.QuotePreviewLabel(s.Buyer.Name),
		s.Purchase.Price.CurrencyCode,
		s.Purchase.Price.Value.String(),
		s.Purchase.Status,
	), nil
}

// moneyTools returns the isolated "money" tool group: refunds, billet
// generation, installment negotiation, and subscription reactivations (single
// and batch) with explicit Charge.
func moneyTools(reg *AccountRegistry, _ *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:                "refund_sale",
			Description:         "Request a refund for a Hotmart sale transaction. Moves money and notifies the buyer by email. Isolated in group money; requires delete permission and human confirmation.",
			Group:               "money",
			Permission:          sdkmcp.PermissionDelete,
			RequireConfirmation: true,
			Annotations:         sdkmcp.DestructiveAnnotations("Refund Hotmart sale", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"transaction_code": {
						"type": "string",
						"description": "Hotmart sale transaction code to refund (e.g. HP1234567890)."
					}
				},
				"required": [
					"transaction_code"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				tx, err := call.RequiredString("transaction_code")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				target, err := lookupSaleLabel(ctx, acc.Client, tx, refundableTransactionStatuses...)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				return makePreview(acc, fmt.Sprintf("REFUND SALE (money out)\nTarget: %s\nCustomer email notification: YES, Hotmart will email the buyer about the refund.", target)), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				tx, err := call.RequiredString("transaction_code")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Sales.Refund(ctx, tx)
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_get_sale_details with this transaction code before retrying; do NOT refund twice.")
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"transaction": out.Transaction,
					"status":      string(out.Status),
				}, nil
			},
		},
		{
			Name:                "generate_billet",
			Description:         "Generate a new bank slip (boleto) for a Hotmart sale transaction, with an optional new due_date (YYYY-MM-DD in São Paulo). Isolated in group money; requires human confirmation.",
			Group:               "money",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Generate sale billet", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"transaction": {
						"type": "string",
						"description": "Hotmart sale transaction code (e.g. HP1234567890)."
					},
					"due_date": {
						"type": "string",
						"description": "Optional new billet due date in YYYY-MM-DD format (America/Sao_Paulo timezone).",
						"format": "date"
					}
				},
				"required": [
					"transaction"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				tx, err := call.RequiredString("transaction")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				dueDate, hasDue, err := call.Date("due_date")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				target, err := lookupSaleLabel(ctx, acc.Client, tx, billetGeneratableTransactionStatuses...)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				dueLine := "Due date: Hotmart default"
				if hasDue {
					dueLine = "Due date (São Paulo): " + dueDate.Format("2006-01-02")
				}
				return makePreview(acc, fmt.Sprintf("Generate bank slip (boleto)\nTarget: %s\n%s\nCustomer email notification: Hotmart may notify the buyer with the new billet.", target, dueLine)), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				tx, err := call.RequiredString("transaction")
				if err != nil {
					return nil, err
				}
				dueDate, hasDue, err := call.Date("due_date")
				if err != nil {
					return nil, err
				}
				var req hotmart.GenerateBilletRequest
				if hasDue {
					ms := parseDayEndSP(dueDate)
					req.DueDate = &ms
				}
				out, _, apiErr := acc.Client.Sales.GenerateBillet(ctx, tx, req)
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_get_sale_details with this transaction before retrying.")
				}
				return map[string]any{
					"environment":    acc.Environment,
					"account":        acc.Alias,
					"transaction":    out.Transaction,
					"billet_url":     sdkmcp.SanitizeURLForOutput(out.BilletURL),
					"billet_barcode": out.BilletBarcode,
					"due_date":       formatEpochSP(out.DueDate),
				}, nil
			},
		},
		{
			Name:                "negotiate_installments",
			Description:         "Generate a billet or Pix payment to negotiate overdue subscription recurrences, with optional discount. Isolated in group money; requires human confirmation.",
			Group:               "money",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Negotiate overdue installments", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"subscription_id": {
						"type": "integer",
						"description": "Numeric Hotmart subscription ID.",
						"minimum": 1
					},
					"recurrencies": {
						"type": "array",
						"items": {
							"type": "integer"
						},
						"description": "Non-empty list of positive billing cycle numbers to include in the negotiation.",
						"minItems": 1
					},
					"payment_type": {
						"type": "string",
						"enum": [
							"BILLET",
							"PIX"
						],
						"description": "Payment method (e.g. PIX, CREDIT_CARD, BILLET, PAYPAL)."
					},
					"discount_type": {
						"type": "string",
						"description": "Optional discount type (e.g. PERCENTAGE or FIXED)."
					},
					"discount_value": {
						"type": "string",
						"description": "Optional positive discount amount as a decimal string."
					}
				},
				"required": [
					"subscription_id",
					"recurrencies",
					"payment_type"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				subID, err := call.RequiredInt("subscription_id")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				recs, err := parseRecurrencies(call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				payType, err := call.RequiredString("payment_type")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				if err = validateOptionalEnum(payType, "payment_type", validPaymentTypes); err != nil {
					return sdkmcp.Preview{}, err
				}
				discType, err := call.String("discount_type")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				discVal, err := call.String("discount_value")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				target, err := lookupSubscriptionByID(ctx, acc.Client, int64(subID), negotiableSubscriptionStatuses...)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				lines := []string{
					"Negotiate overdue subscription installments",
					"Target: " + target,
					fmt.Sprintf("Subscription ID: %d", subID),
					fmt.Sprintf("Recurrencies: %v", recs),
					"Payment type: " + sdkmcp.SanitizePreviewLine(payType, 20),
				}
				if discType != "" {
					lines = append(lines, "Discount type: "+sdkmcp.SanitizePreviewLine(discType, 20))
				}
				if discVal != "" {
					lines = append(lines, "Discount value: "+sdkmcp.SanitizePreviewLine(discVal, 20))
				}
				lines = append(lines, "Customer email notification: generates a new payment instrument for the subscriber.")
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				subID, err := call.RequiredInt("subscription_id")
				if err != nil {
					return nil, err
				}
				recs, err := parseRecurrencies(call)
				if err != nil {
					return nil, err
				}
				payType, err := call.RequiredString("payment_type")
				if err != nil {
					return nil, err
				}
				if err = validateOptionalEnum(payType, "payment_type", validPaymentTypes); err != nil {
					return nil, err
				}
				discType, err := call.String("discount_type")
				if err != nil {
					return nil, err
				}
				discVal, err := call.String("discount_value")
				if err != nil {
					return nil, err
				}
				req := hotmart.NegotiateRequest{
					SubscriptionID: int64(subID),
					Recurrencies:   recs,
					PaymentType:    hotmart.PaymentType(payType),
				}
				if discType != "" && discVal != "" {
					dec, decErr := hotmart.NewDecimal(discVal)
					if decErr != nil {
						return nil, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "Invalid discount_value decimal.", "Pass a valid decimal string such as \"10.00\".")
					}
					req.Discount = &hotmart.NegotiateDiscount{Type: discType, Value: dec}
				}
				out, _, apiErr := acc.Client.Negotiate.Generate(ctx, req)
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_subscription_transactions before retrying.")
				}
				return map[string]any{
					"environment":     acc.Environment,
					"account":         acc.Alias,
					"transaction":     out.Transaction,
					"payment_type":    string(out.PaymentType),
					"amount":          out.Amount.Value.String(),
					"currency":        out.Amount.CurrencyCode,
					"billet_url":      sdkmcp.SanitizeURLForOutput(out.BilletURL),
					"billet_barcode":  out.BilletBarcode,
					"pix_code":        out.PixCode,
					"expiration_date": formatEpochSP(out.ExpirationDate),
				}, nil
			},
		},
		{
			Name:                "reactivate_subscription",
			Description:         "Reactivate a cancelled or delayed subscription with an explicit charge choice (true triggers immediate billing). Sends an email to the subscriber. Isolated in group money; requires human confirmation.",
			Group:               "money",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Reactivate subscription", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"subscriber_code": {
						"type": "string",
						"description": "Unique Hotmart subscriber_code."
					},
					"charge": {
						"type": "boolean",
						"description": "Whether Hotmart should immediately charge the subscriber upon reactivation."
					}
				},
				"required": [
					"subscriber_code",
					"charge"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				subCode, err := call.RequiredString("subscriber_code")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				charge, err := call.RequiredBool("charge")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				sub, target, err := lookupSubscription(ctx, acc.Client, subCode, reactivableSubscriptionStatuses...)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				lines := []string{
					"Reactivate subscription",
					"Target: " + target,
					fmt.Sprintf("Immediate charge: %t", charge),
				}
				if charge {
					if sub.Price.Value.IsZero() {
						lines = append(lines, "Immediate charge amount: not provided by Hotmart API")
					} else {
						lines = append(lines, fmt.Sprintf("Immediate charge amount: %s %s", sub.Price.CurrencyCode, sub.Price.Value.String()))
					}
				}
				lines = append(lines, "Customer email notification: YES, Hotmart emails the subscriber with reactivation details.")
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				subCode, err := call.RequiredString("subscriber_code")
				if err != nil {
					return nil, err
				}
				charge, err := call.RequiredBool("charge")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Subscriptions.Reactivate(ctx, subCode, hotmart.ReactivateSubscriptionRequest{
					Charge: sdkmcp.BoolPtr(charge),
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_subscriptions with subscriber_code before retrying.")
				}
				return map[string]any{
					"environment":     acc.Environment,
					"account":         acc.Alias,
					"subscriber_code": out.SubscriberCode,
					"status":          string(out.Status),
				}, nil
			},
		},
		{
			Name:        "reactivate_subscriptions_batch",
			Description: "Reactivate multiple subscriptions in batch with an explicit charge choice (true triggers immediate billing). Sends emails to subscribers. Isolated in group money; requires bulk_write and human confirmation.",
			Group:       "money",
			Permission:  sdkmcp.PermissionWrite,
			BulkWrite:   true,
			Annotations: sdkmcp.WriteAnnotations("Reactivate subscriptions in batch", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts."
					},
					"subscriber_codes": {
						"type": "array",
						"items": {
							"type": "string"
						},
						"minItems": 1,
						"maxItems": 20,
						"description": "Distinct subscriber_code values to reactivate (1 to 20 items)."
					},
					"charge": {
						"type": "boolean",
						"description": "Whether Hotmart should charge the subscribers immediately upon reactivation."
					}
				},
				"required": [
					"subscriber_codes",
					"charge"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				codes, err := parseSubscriberBatch(call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				charge, err := call.RequiredBool("charge")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				lines := []string{
					fmt.Sprintf("BATCH REACTIVATE SUBSCRIPTIONS (%d subscribers)", len(codes)),
				}
				chargeSums := newCurrencySum()
				missingPrice := 0
				for _, code := range codes {
					sub, label, lookupErr := lookupSubscription(ctx, acc.Client, code, reactivableSubscriptionStatuses...)
					if lookupErr != nil {
						return sdkmcp.Preview{}, lookupErr
					}
					if charge {
						if sub.Price.Value.IsZero() {
							missingPrice++
							lines = append(lines, fmt.Sprintf("- %s | charge: amount not provided by Hotmart API", label))
						} else {
							chargeSums.add(sub.Price)
							lines = append(lines, fmt.Sprintf("- %s | charge: %s %s", label, sub.Price.CurrencyCode, sub.Price.Value.String()))
						}
					} else {
						lines = append(lines, "- "+label)
					}
				}
				lines = append(lines, fmt.Sprintf("Immediate charge: %t", charge))
				if charge {
					if chargeSums.err != nil {
						return sdkmcp.Preview{}, chargeSums.err
					}
					var parts []string
					for _, t := range chargeSums.result() {
						parts = append(parts, fmt.Sprintf("%s %s", t["currency"], t["total"]))
					}
					if len(parts) > 0 {
						totalLine := "Total immediate charge by currency: " + strings.Join(parts, ", ")
						if missingPrice > 0 {
							totalLine += fmt.Sprintf(" (%d subscriber(s) had no price reported by Hotmart API)", missingPrice)
						}
						lines = append(lines, totalLine)
					} else {
						lines = append(lines, "Total immediate charge: not provided by Hotmart API")
					}
				}
				lines = append(lines, "Customer email notification: YES, Hotmart emails each reactivated subscriber.")
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				codes, err := parseSubscriberBatch(call)
				if err != nil {
					return nil, err
				}
				charge, err := call.RequiredBool("charge")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Subscriptions.ReactivateBatch(ctx, hotmart.ReactivateSubscriptionsBatchRequest{
					SubscriberCodes: codes,
					Charge:          sdkmcp.BoolPtr(charge),
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_subscriptions to check each subscriber status before retrying.")
				}
				return map[string]any{
					"environment":           acc.Environment,
					"account":               acc.Alias,
					"success_subscriptions": out.SuccessSubscriptions,
					"fail_subscriptions":    out.FailSubscriptions,
				}, nil
			},
		},
	}
}

// subscriptionCancelTools returns the isolated "subscription_cancel" tool
// group for single and batch subscription cancellations.
func subscriptionCancelTools(reg *AccountRegistry, _ *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:                "cancel_subscription",
			Description:         "Cancel a single Hotmart subscription and choose whether Hotmart sends a cancellation email to the subscriber. Isolated in group subscription_cancel; requires delete permission and human confirmation.",
			Group:               "subscription_cancel",
			Permission:          sdkmcp.PermissionDelete,
			RequireConfirmation: true,
			Annotations:         sdkmcp.DestructiveAnnotations("Cancel subscription", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"subscriber_code": {
						"type": "string",
						"description": "Unique Hotmart subscriber_code."
					},
					"send_mail": {
						"type": "boolean",
						"description": "Whether Hotmart should send a cancellation email to the subscriber."
					}
				},
				"required": [
					"subscriber_code",
					"send_mail"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				subCode, err := call.RequiredString("subscriber_code")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				sendMail, err := call.RequiredBool("send_mail")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				_, target, err := lookupSubscription(ctx, acc.Client, subCode, cancellableSubscriptionStatuses...)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				return makePreview(acc, fmt.Sprintf("Cancel subscription\nTarget: %s\nSend cancellation email to subscriber: %t", target, sendMail)), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				subCode, err := call.RequiredString("subscriber_code")
				if err != nil {
					return nil, err
				}
				sendMail, err := call.RequiredBool("send_mail")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Subscriptions.Cancel(ctx, subCode, hotmart.CancelSubscriptionRequest{
					SendMail: sdkmcp.BoolPtr(sendMail),
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_subscriptions with subscriber_code to verify whether it was cancelled.")
				}
				return map[string]any{
					"environment":     acc.Environment,
					"account":         acc.Alias,
					"subscriber_code": out.SubscriberCode,
					"status":          string(out.Status),
				}, nil
			},
		},
		{
			Name:        "cancel_subscriptions_batch",
			Description: "Cancel multiple Hotmart subscriptions in batch and choose whether Hotmart emails each subscriber. Isolated in group subscription_cancel; requires bulk_write and human confirmation.",
			Group:       "subscription_cancel",
			Permission:  sdkmcp.PermissionWrite,
			BulkWrite:   true,
			Annotations: sdkmcp.WriteAnnotations("Cancel subscriptions in batch", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts."
					},
					"subscriber_codes": {
						"type": "array",
						"items": {
							"type": "string"
						},
						"minItems": 1,
						"maxItems": 20,
						"description": "Distinct subscriber_code values to cancel (1 to 20 items)."
					},
					"send_mail": {
						"type": "boolean",
						"description": "Whether Hotmart should email each subscriber about the cancellation."
					}
				},
				"required": [
					"subscriber_codes",
					"send_mail"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				codes, err := parseSubscriberBatch(call)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				sendMail, err := call.RequiredBool("send_mail")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				lines := []string{
					fmt.Sprintf("BATCH CANCEL SUBSCRIPTIONS (%d subscribers)", len(codes)),
				}
				for _, code := range codes {
					_, label, lookupErr := lookupSubscription(ctx, acc.Client, code, cancellableSubscriptionStatuses...)
					if lookupErr != nil {
						return sdkmcp.Preview{}, lookupErr
					}
					lines = append(lines, "- "+label)
				}
				lines = append(lines, fmt.Sprintf("Send cancellation email to subscribers: %t", sendMail))
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				codes, err := parseSubscriberBatch(call)
				if err != nil {
					return nil, err
				}
				sendMail, err := call.RequiredBool("send_mail")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Subscriptions.CancelBatch(ctx, hotmart.CancelSubscriptionsBatchRequest{
					SubscriberCodes: codes,
					SendMail:        sdkmcp.BoolPtr(sendMail),
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_subscriptions to check each subscriber status before retrying.")
				}
				return map[string]any{
					"environment":           acc.Environment,
					"account":               acc.Alias,
					"success_subscriptions": out.SuccessSubscriptions,
					"fail_subscriptions":    out.FailSubscriptions,
				}, nil
			},
		},
	}
}
