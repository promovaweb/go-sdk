package hotmartmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
)

// lookupProductLabel fetches a product's name and status from the Hotmart API
// for confirmation previews, refusing the preview if the product cannot be
// verified.
func lookupProductLabel(ctx context.Context, cli *hotmart.Client, productID int64) (string, error) {
	page, _, err := cli.Products.List(ctx, hotmart.ProductsListOptions{
		ListOptions: hotmart.ListOptions{MaxResults: 1},
		ID:          productID,
	})
	if err != nil {
		return "", translateReadError(err)
	}
	if len(page.Items) == 0 || page.Items[0].ID != productID {
		return "", sdkmcp.NewToolError(
			sdkmcp.CodeNotFound,
			fmt.Sprintf("Product #%d was not found in this Hotmart account.", productID),
			"Call hotmart_list_products to confirm the product_id before retrying.",
		)
	}
	return fmt.Sprintf("%s (id=%d, status=%s)", sdkmcp.QuotePreviewLabel(page.Items[0].Name), page.Items[0].ID, page.Items[0].Status), nil
}

// lookupSubscription fetches a subscriber's current record from the Hotmart API
// for confirmation previews, refusing the preview if the subscription cannot be
// verified or if its current status is not in allowed. It returns the full
// SubscriptionItem alongside a human-readable label that never truncates the
// subscriber code.
func lookupSubscription(ctx context.Context, cli *hotmart.Client, subscriberCode string, allowed ...hotmart.SubscriptionStatus) (*hotmart.SubscriptionItem, string, error) {
	page, _, err := cli.Subscriptions.List(ctx, hotmart.SubscriptionsListOptions{
		ListOptions:    hotmart.ListOptions{MaxResults: 1},
		SubscriberCode: subscriberCode,
	})
	if err != nil {
		return nil, "", translateReadError(err)
	}
	if len(page.Items) == 0 || page.Items[0].SubscriberCode != subscriberCode {
		return nil, "", sdkmcp.NewToolError(
			sdkmcp.CodeNotFound,
			fmt.Sprintf("Subscription %s was not found in this Hotmart account.", sanitizeIdentifier(subscriberCode)),
			"Call hotmart_list_subscriptions to confirm the subscriber_code before retrying.",
		)
	}
	sub := page.Items[0]
	if len(allowed) > 0 {
		ok := false
		for _, st := range allowed {
			if sub.Status == st {
				ok = true
				break
			}
		}
		if !ok {
			return nil, "", sdkmcp.NewToolError(
				sdkmcp.CodeUpstreamRejected,
				fmt.Sprintf("Subscription %s has status %s, which is not eligible for this action.", sanitizeIdentifier(sub.SubscriberCode), sub.Status),
				"Call hotmart_list_subscriptions to review the subscription status before retrying.",
			)
		}
	}
	label := fmt.Sprintf("subscriber %s (%s, plan=%s, status=%s)",
		sanitizeIdentifier(sub.SubscriberCode),
		sdkmcp.QuotePreviewLabel(sub.Subscriber.Name),
		sdkmcp.QuotePreviewLabel(sub.Plan.Name),
		sub.Status,
	)
	return &sub, label, nil
}

// lookupSubscriptionByID scans Subscriptions.List (up to maxSummaryPages) to
// verify a subscription by its numeric subscription_id for confirmation
// previews, refusing if not found or if its status is not in allowed.
func lookupSubscriptionByID(ctx context.Context, cli *hotmart.Client, subscriptionID int64, allowed ...hotmart.SubscriptionStatus) (string, error) {
	opts := hotmart.SubscriptionsListOptions{
		ListOptions: hotmart.ListOptions{MaxResults: 100},
	}
	for range maxSummaryPages {
		page, _, err := cli.Subscriptions.List(ctx, opts)
		if err != nil {
			return "", translateReadError(err)
		}
		for _, sub := range page.Items {
			if sub.SubscriptionID != subscriptionID {
				continue
			}
			if len(allowed) > 0 {
				ok := false
				for _, st := range allowed {
					if sub.Status == st {
						ok = true
						break
					}
				}
				if !ok {
					return "", sdkmcp.NewToolError(
						sdkmcp.CodeUpstreamRejected,
						fmt.Sprintf("Subscription #%d (%s) has status %s, which is not eligible for this action.", sub.SubscriptionID, sanitizeIdentifier(sub.SubscriberCode), sub.Status),
						"Call hotmart_list_subscriptions to review the subscription status before retrying.",
					)
				}
			}
			return fmt.Sprintf("subscription #%d / subscriber %s (%s, plan=%s, status=%s)",
				sub.SubscriptionID,
				sanitizeIdentifier(sub.SubscriberCode),
				sdkmcp.QuotePreviewLabel(sub.Subscriber.Name),
				sdkmcp.QuotePreviewLabel(sub.Plan.Name),
				sub.Status,
			), nil
		}
		if page.PageInfo.NextPageToken == "" {
			break
		}
		opts.PageToken = page.PageInfo.NextPageToken
	}
	return "", sdkmcp.NewToolError(
		sdkmcp.CodeNotFound,
		fmt.Sprintf("Subscription #%d was not found in this Hotmart account.", subscriptionID),
		"Call hotmart_list_subscriptions to verify the subscription_id before retrying.",
	)
}

// optionalTools returns the optional read, write, and delete tools outside the
// isolated money and subscription_cancel groups.
func optionalTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_sale_users",
			Description: "List participants (buyers, producers, affiliates) for Hotmart sales with masked emails, phones, and CPF/CNPJ documents.",
			Group:       "sales",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List sale participants"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"transaction": {
						"type": "string",
						"description": "Hotmart sale transaction code (e.g. HP1234567890)."
					},
					"buyer_email": {
						"type": "string",
						"description": "Filter or recipient buyer email address."
					},
					"start_date": {
						"type": "string",
						"description": "Start date in YYYY-MM-DD format (America/Sao_Paulo timezone).",
						"format": "date"
					},
					"end_date": {
						"type": "string",
						"description": "End date in YYYY-MM-DD format (America/Sao_Paulo timezone).",
						"format": "date"
					},
					"max_results": {
						"type": "integer",
						"description": "Maximum number of items per page (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Pagination cursor returned as next_cursor by the previous call."
					}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				productID, err := call.Int("product_id")
				if err != nil {
					return nil, err
				}
				tx, err := call.String("transaction")
				if err != nil {
					return nil, err
				}
				buyerEmail, err := call.String("buyer_email")
				if err != nil {
					return nil, err
				}
				startMS, endMS, _, _, err := defaultDateRangeSP(call, cfg.now, 0)
				if err != nil {
					return nil, err
				}
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				page, _, apiErr := acc.Client.Sales.Users(ctx, hotmart.SalesUsersOptions{
					ListOptions: hotmart.ListOptions{MaxResults: clampMaxResults(maxRes), PageToken: pageTok},
					ProductID:   int64(productID),
					Transaction: tx,
					BuyerEmail:  buyerEmail,
					StartDate:   startMS,
					EndDate:     endMS,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, it := range page.Items {
					users := make([]map[string]any, 0, len(it.Users))
					for _, u := range it.Users {
						var docs []string
						for _, d := range u.User.Documents {
							docs = append(docs, sdkmcp.MaskDocument(d.Value))
						}
						users = append(users, map[string]any{
							"role":      u.Role,
							"name":      sdkmcp.Untrusted("participant_name", u.User.Name),
							"email":     maskEmail(u.User.Email),
							"cellphone": maskPhone(u.User.Cellphone),
							"documents": docs,
						})
					}
					items = append(items, map[string]any{
						"transaction":  it.Transaction,
						"product_name": sdkmcp.Untrusted("product_name", it.Product.Name),
						"users":        users,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:        "list_sale_price_details",
			Description: "List price, fee, tax, and coupon breakdowns for Hotmart sales.",
			Group:       "sales",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List sale price details"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"transaction": {
						"type": "string",
						"description": "Hotmart sale transaction code (e.g. HP1234567890)."
					},
					"start_date": {
						"type": "string",
						"description": "Start date in YYYY-MM-DD format (America/Sao_Paulo timezone).",
						"format": "date"
					},
					"end_date": {
						"type": "string",
						"description": "End date in YYYY-MM-DD format (America/Sao_Paulo timezone).",
						"format": "date"
					},
					"max_results": {
						"type": "integer",
						"description": "Maximum number of items per page (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Pagination cursor returned as next_cursor by the previous call."
					}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				productID, err := call.Int("product_id")
				if err != nil {
					return nil, err
				}
				tx, err := call.String("transaction")
				if err != nil {
					return nil, err
				}
				startMS, endMS, _, _, err := defaultDateRangeSP(call, cfg.now, 0)
				if err != nil {
					return nil, err
				}
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				page, _, apiErr := acc.Client.Sales.PriceDetails(ctx, hotmart.SalesPriceDetailsOptions{
					ListOptions: hotmart.ListOptions{MaxResults: clampMaxResults(maxRes), PageToken: pageTok},
					ProductID:   int64(productID),
					Transaction: tx,
					StartDate:   startMS,
					EndDate:     endMS,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, it := range page.Items {
					items = append(items, map[string]any{
						"transaction":  it.Transaction,
						"product_name": sdkmcp.Untrusted("product_name", it.Product.Name),
						"base":         it.Base.Value.String(),
						"total":        it.Total.Value.String(),
						"fee":          it.Fee.Value.String(),
						"currency":     it.Total.CurrencyCode,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:        "list_subscription_transactions",
			Description: "List billing transactions associated with Hotmart subscriptions.",
			Group:       "subscriptions",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List subscription transactions"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"subscriber_code": {
						"type": "string",
						"description": "Unique Hotmart subscriber_code."
					},
					"transaction_status": {
						"type": "string",
						"description": "Filter by Hotmart transaction status.",
						"enum": [
							"APPROVED",
							"BLOCKED",
							"CANCELLED",
							"CANCELED",
							"CHARGEBACK",
							"COMPLETE",
							"EXPIRED",
							"NO_FUNDS",
							"OVERDUE",
							"PARTIALLY_REFUNDED",
							"PRE_ORDER",
							"PRINTED_BILLET",
							"PROCESSING_TRANSACTION",
							"PROTEST",
							"REFUNDED",
							"STARTED",
							"` + string(hotmart.TransactionStatusUnderAnalysis) + `",
							"WAITING_PAYMENT"
						]
					},
					"max_results": {
						"type": "integer",
						"description": "Maximum number of items per page (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Pagination cursor returned as next_cursor by the previous call."
					}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				productID, err := call.Int("product_id")
				if err != nil {
					return nil, err
				}
				subCode, err := call.String("subscriber_code")
				if err != nil {
					return nil, err
				}
				txStatus, err := call.String("transaction_status")
				if err != nil {
					return nil, err
				}
				if err = validateOptionalEnum(txStatus, "transaction_status", validTransactionStatuses); err != nil {
					return nil, err
				}
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				page, _, apiErr := acc.Client.Subscriptions.Transactions(ctx, hotmart.SubscriptionTransactionsOptions{
					ListOptions:       hotmart.ListOptions{MaxResults: clampMaxResults(maxRes), PageToken: pageTok},
					ProductID:         int64(productID),
					SubscriberCode:    subCode,
					TransactionStatus: hotmart.TransactionStatus(txStatus),
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, it := range page.Items {
					items = append(items, map[string]any{
						"transaction":       it.Transaction,
						"subscriber_code":   it.SubscriberCode,
						"status":            string(it.Status),
						"recurrency_status": it.RecurrencyStatus,
						"price":             it.Price.Value.String(),
						"currency":          it.Price.CurrencyCode,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:        "list_switch_plans",
			Description: "List eligible destination plans that a subscriber can switch to for a product.",
			Group:       "subscriptions",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List switchable subscription plans"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"subscriber_code": {
						"type": "string",
						"description": "Unique Hotmart subscriber_code."
					}
				},
				"required": [
					"product_id",
					"subscriber_code"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				productID, err := call.RequiredInt("product_id")
				if err != nil {
					return nil, err
				}
				subCode, err := call.RequiredString("subscriber_code")
				if err != nil {
					return nil, err
				}
				resp, _, apiErr := acc.Client.Subscriptions.ListSwitchPlans(ctx, hotmart.SwitchPlanListOptions{
					ProductID:      int64(productID),
					SubscriberCode: subCode,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				plans := make([]map[string]any, 0, len(resp.Plans))
				for _, pl := range resp.Plans {
					plans = append(plans, map[string]any{
						"name":              sdkmcp.Untrusted("plan_name", pl.Name),
						"offer_key":         pl.OfferKey,
						"recurrency_period": pl.RecurrencyPeriod,
						"price":             pl.Price.Value.String(),
						"currency":          pl.Price.CurrencyCode,
					})
				}
				return map[string]any{
					"environment":     acc.Environment,
					"account":         acc.Alias,
					"subscriber_code": subCode,
					"plans":           plans,
				}, nil
			},
		},
		{
			Name:                "change_subscription_due_day",
			Description:         "Change the monthly billing due day (1 to 31) of an existing Hotmart subscription. Requires human confirmation.",
			Group:               "subscriptions",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Change subscription due day", true),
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
					"due_day": {
						"type": "integer",
						"minimum": 1,
						"maximum": 31,
						"description": "New monthly billing day of the month (1 to 31)."
					}
				},
				"required": [
					"subscriber_code",
					"due_day"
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
				dueDay, err := call.RequiredInt("due_day")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				if dueDay < 1 || dueDay > 31 {
					return sdkmcp.Preview{}, sdkmcp.NewToolError(sdkmcp.CodeInvalidArguments, "due_day must be between 1 and 31.", "Provide a day of the month from 1 to 31.")
				}
				_, target, err := lookupSubscription(ctx, acc.Client, subCode, cancellableSubscriptionStatuses...)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				return makePreview(acc, fmt.Sprintf("Change subscription due day\nTarget: %s\nNew due day: %d\nCustomer email notification: controlled by Hotmart billing rules.", target, dueDay)), nil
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
				dueDay, err := call.RequiredInt("due_day")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Subscriptions.ChangeDueDay(ctx, subCode, hotmart.ChangeDueDayRequest{DueDay: dueDay})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_subscriptions with subscriber_code to verify the current due day before retrying.")
				}
				return map[string]any{
					"environment":      acc.Environment,
					"account":          acc.Alias,
					"subscriber_code":  out.SubscriberCode,
					"due_day":          out.DueDay,
					"date_next_charge": formatEpochSP(out.DateNextCharge),
				}, nil
			},
		},
		{
			Name:                "switch_subscription_plan",
			Description:         "Switch a subscriber to a different eligible subscription plan using its offer_key. Requires human confirmation.",
			Group:               "subscriptions",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Switch subscription plan", false),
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
					"offer_key": {
						"type": "string",
						"description": "Destination plan offer_key from hotmart_list_switch_plans."
					}
				},
				"required": [
					"subscriber_code",
					"offer_key"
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
				offerKey, err := call.RequiredString("offer_key")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				_, target, err := lookupSubscription(ctx, acc.Client, subCode, cancellableSubscriptionStatuses...)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				return makePreview(acc, fmt.Sprintf("Switch subscription plan\nTarget: %s\nDestination offer_key: %s\nCustomer email notification: Hotmart notifies the subscriber about the plan change.", target, sdkmcp.SanitizePreviewLine(offerKey, 60))), nil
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
				offerKey, err := call.RequiredString("offer_key")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Subscriptions.SwitchPlan(ctx, hotmart.SwitchPlanRequest{
					SubscriberCode: subCode,
					OfferKey:       offerKey,
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_subscriptions with subscriber_code to verify the active plan before retrying.")
				}
				return map[string]any{
					"environment":     acc.Environment,
					"account":         acc.Alias,
					"subscriber_code": out.SubscriberCode,
					"offer_key":       out.OfferKey,
					"status":          string(out.Status),
				}, nil
			},
		},
		{
			Name:        "list_product_offers",
			Description: "List offers configured for a Hotmart product identified by ucode.",
			Group:       "products",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List product offers"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"ucode": {
						"type": "string",
						"description": "Unique Hotmart product ucode from hotmart_list_products."
					},
					"max_results": {
						"type": "integer",
						"description": "Maximum number of items per page (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Pagination cursor returned as next_cursor by the previous call."
					}
				},
				"required": [
					"ucode"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				ucode, err := call.RequiredString("ucode")
				if err != nil {
					return nil, err
				}
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				page, _, apiErr := acc.Client.Products.Offers(ctx, ucode, hotmart.ListOptions{
					MaxResults: clampMaxResults(maxRes),
					PageToken:  pageTok,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, of := range page.Items {
					items = append(items, map[string]any{
						"code":          of.Code,
						"name":          sdkmcp.Untrusted("offer_name", of.Name),
						"payment_mode":  of.PaymentMode,
						"price":         of.Price.Value.String(),
						"currency":      of.Price.CurrencyCode,
						"is_main_offer": of.IsMainOffer,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"ucode":       ucode,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:        "list_product_plans",
			Description: "List subscription plans configured for a Hotmart product identified by ucode.",
			Group:       "products",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List product plans"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"ucode": {
						"type": "string",
						"description": "Unique Hotmart product ucode from hotmart_list_products."
					},
					"max_results": {
						"type": "integer",
						"description": "Maximum number of items per page (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Pagination cursor returned as next_cursor by the previous call."
					}
				},
				"required": [
					"ucode"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				ucode, err := call.RequiredString("ucode")
				if err != nil {
					return nil, err
				}
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				page, _, apiErr := acc.Client.Products.Plans(ctx, ucode, hotmart.ListOptions{
					MaxResults: clampMaxResults(maxRes),
					PageToken:  pageTok,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, pl := range page.Items {
					items = append(items, map[string]any{
						"code":         pl.Code,
						"name":         sdkmcp.Untrusted("plan_name", pl.Name),
						"periodicity":  pl.Periodicity,
						"trial_period": pl.TrialPeriod,
						"price":        pl.Price.Value.String(),
						"currency":     pl.Price.CurrencyCode,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"ucode":       ucode,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:                "update_product_email_config",
			Description:         "Enable or block Hotmart transactional emails sent to buyers for a specific product_id. Requires human confirmation.",
			Group:               "products",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Update product email settings", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"block_transactional_emails": {
						"type": "boolean",
						"description": "Set true to block Hotmart transactional emails to buyers, or false to allow them."
					}
				},
				"required": [
					"product_id",
					"block_transactional_emails"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				productID, err := call.RequiredInt("product_id")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				blockEmails, err := call.RequiredBool("block_transactional_emails")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				prodLabel, err := lookupProductLabel(ctx, acc.Client, int64(productID))
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				return makePreview(acc, fmt.Sprintf("Update product transactional email setting\nProduct: %s\nBlock transactional emails to buyers: %t", prodLabel, blockEmails)), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				productID, err := call.RequiredInt("product_id")
				if err != nil {
					return nil, err
				}
				blockEmails, err := call.RequiredBool("block_transactional_emails")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.Products.UpdateConfiguration(ctx, int64(productID), hotmart.ProductConfigurationRequest{
					BlockTransactionalEmails: sdkmcp.BoolPtr(blockEmails),
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Check product email settings in Hotmart before retrying.")
				}
				return map[string]any{
					"environment":                acc.Environment,
					"account":                    acc.Alias,
					"product_id":                 out.ProductID,
					"block_transactional_emails": out.BlockTransactionalEmails,
				}, nil
			},
		},
		{
			Name:                "create_coupon",
			Description:         "Create a discount coupon for a non-subscription Hotmart product. Discount is a decimal fraction (for example, 0.20 for 20% off). Requires human confirmation.",
			Group:               "coupons",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Create Hotmart coupon", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"code": {
						"type": "string",
						"description": "Discount coupon code."
					},
					"discount": {
						"type": "string",
						"description": "Discount rate as a positive decimal string (e.g. 0.20 for 20% off)."
					},
					"start_date": {
						"type": "string",
						"description": "Start date in YYYY-MM-DD format (America/Sao_Paulo timezone).",
						"format": "date"
					},
					"end_date": {
						"type": "string",
						"description": "End date in YYYY-MM-DD format (America/Sao_Paulo timezone).",
						"format": "date"
					},
					"affiliate": {
						"type": "string",
						"description": "Optional affiliate identifier to restrict the coupon."
					},
					"offer_ids": {
						"type": "array",
						"items": {
							"type": "string"
						},
						"description": "Optional list of offer codes where the coupon applies."
					}
				},
				"required": [
					"product_id",
					"code",
					"discount"
				]
			}`),
			Preview: func(ctx context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				productID, err := call.RequiredInt("product_id")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				code, err := call.RequiredString("code")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				discount, err := parsePositiveDecimal(call, "discount")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				_, _, startLabel, endLabel, err := defaultDateRangeSP(call, cfg.now, 0)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				affiliate, err := call.String("affiliate")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				offers, err := call.StringSlice("offer_ids")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				prodLabel, err := lookupProductLabel(ctx, acc.Client, int64(productID))
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				var lines []string
				lines = append(lines,
					"Create discount coupon",
					"Product: "+prodLabel,
					"Code: "+sdkmcp.SanitizePreviewLine(code, 40),
					"Discount rate: "+discount.String(),
				)
				if startLabel != "" {
					lines = append(lines, "Start date (São Paulo): "+startLabel)
				}
				if endLabel != "" {
					lines = append(lines, "End date (São Paulo): "+endLabel)
				}
				if affiliate != "" {
					lines = append(lines, "Affiliate: "+sdkmcp.SanitizePreviewLine(affiliate, 40))
				}
				if len(offers) > 0 {
					lines = append(lines, "Offer IDs: "+sdkmcp.FormatPreviewSlice(offers, 32))
				}
				lines = append(lines, "Customer email notification: none (no buyer is emailed).")
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				productID, err := call.RequiredInt("product_id")
				if err != nil {
					return nil, err
				}
				code, err := call.RequiredString("code")
				if err != nil {
					return nil, err
				}
				discount, err := parsePositiveDecimal(call, "discount")
				if err != nil {
					return nil, err
				}
				startMS, endMS, _, _, err := defaultDateRangeSP(call, cfg.now, 0)
				if err != nil {
					return nil, err
				}
				affiliate, err := call.String("affiliate")
				if err != nil {
					return nil, err
				}
				offers, err := call.StringSlice("offer_ids")
				if err != nil {
					return nil, err
				}
				req := hotmart.CreateCouponRequest{
					Code:      code,
					Discount:  discount,
					Affiliate: affiliate,
					OfferIDs:  offers,
				}
				if !startMS.IsZero() {
					req.StartDate = &startMS
				}
				if !endMS.IsZero() {
					req.EndDate = &endMS
				}
				out, _, apiErr := acc.Client.Coupons.Create(ctx, int64(productID), req)
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_coupons for this product_id before retrying.")
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"id":          out.ID,
					"code":        out.CouponCode,
					"active":      out.Active,
					"discount":    out.Discount.String(),
				}, nil
			},
		},
		{
			Name:        "delete_coupon",
			Description: "Permanently delete a discount coupon by coupon_id. Requires delete permission and human confirmation.",
			Group:       "coupons",
			Permission:  sdkmcp.PermissionDelete,
			Annotations: sdkmcp.DestructiveAnnotations("Delete Hotmart coupon", true),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"coupon_id": {
						"type": "integer",
						"description": "Numeric coupon ID from hotmart_list_coupons.",
						"minimum": 1
					}
				},
				"required": [
					"coupon_id"
				]
			}`),
			Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				couponID, err := call.RequiredInt("coupon_id")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				return makePreview(acc, fmt.Sprintf("Permanently delete coupon\nCoupon ID: %d\nCustomer email notification: none.", couponID)), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				couponID, err := call.RequiredInt("coupon_id")
				if err != nil {
					return nil, err
				}
				if _, apiErr := acc.Client.Coupons.Delete(ctx, int64(couponID)); apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_coupons to verify whether the coupon was already deleted.")
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"coupon_id":   couponID,
					"deleted":     true,
				}, nil
			},
		},
		{
			Name:        "list_payment_links",
			Description: "List Hotmart payment links optionally filtered by product_id or status.",
			Group:       "payment_links",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List payment links"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"status": {
						"type": "string",
						"description": "Filter by resource status (e.g. ACTIVE, DELAYED, OVERDUE, CANCELLED_BY_CUSTOMER, CANCELLED_BY_SELLER, CANCELLED_BY_ADMIN)."
					},
					"max_results": {
						"type": "integer",
						"description": "Maximum number of items per page (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Pagination cursor returned as next_cursor by the previous call."
					}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				productID, err := call.Int("product_id")
				if err != nil {
					return nil, err
				}
				status, err := call.String("status")
				if err != nil {
					return nil, err
				}
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				page, _, apiErr := acc.Client.PaymentLinks.List(ctx, hotmart.PaymentLinksListOptions{
					ListOptions: hotmart.ListOptions{MaxResults: clampMaxResults(maxRes), PageToken: pageTok},
					ProductID:   int64(productID),
					Status:      status,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, pl := range page.Items {
					items = append(items, map[string]any{
						"ucode":    pl.UCode,
						"name":     sdkmcp.Untrusted("payment_link_name", pl.Name),
						"status":   pl.Status,
						"url":      sdkmcp.SanitizeURLForOutput(pl.URL),
						"price":    pl.Price.Value.String(),
						"currency": pl.Price.CurrencyCode,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:                "create_payment_link",
			Description:         "Create a Hotmart checkout payment link with name, price, currency, and optional payment types. Requires human confirmation.",
			Group:               "payment_links",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Create payment link", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"name": {
						"type": "string",
						"description": "Display name for the payment link, offer, or plan."
					},
					"description": {
						"type": "string",
						"description": "Optional customer-facing description."
					},
					"value": {
						"type": "string",
						"description": "Positive monetary amount as a decimal string (e.g. 197.00)."
					},
					"currency": {
						"type": "string",
						"description": "Three-letter ISO 4217 currency code (e.g. BRL, USD, EUR)."
					},
					"payment_types": {
						"type": "array",
						"items": {
							"type": "string"
						},
						"description": "Accepted payment types (e.g. [\"PIX\", \"CREDIT_CARD\", \"BILLET\"])."
					},
					"max_installments": {
						"type": "integer",
						"description": "Maximum number of installments allowed (1 to 12).",
						"minimum": 1,
						"maximum": 12
					}
				},
				"required": [
					"name",
					"value",
					"currency"
				]
			}`),
			Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				name, err := call.RequiredString("name")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				desc, err := call.String("description")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				val, err := parsePositiveDecimal(call, "value")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				cur, err := call.RequiredString("currency")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				payTypes, err := call.StringSlice("payment_types")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				maxInst, err := call.IntPtr("max_installments")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				lines := []string{
					"Create payment link",
					"Name: " + sdkmcp.QuotePreviewLabel(name),
					fmt.Sprintf("Price: %s %s", strings.ToUpper(cur), val.String()),
				}
				if desc != "" {
					lines = append(lines, "Description: "+sdkmcp.QuotePreviewLabel(desc))
				}
				if len(payTypes) > 0 {
					lines = append(lines, "Payment types: "+sdkmcp.FormatPreviewSlice(payTypes, 24))
				}
				if maxInst != nil {
					lines = append(lines, fmt.Sprintf("Max installments: %d", *maxInst))
				}
				lines = append(lines, "Customer email notification: none (only generates a link).")
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				name, err := call.RequiredString("name")
				if err != nil {
					return nil, err
				}
				desc, err := call.String("description")
				if err != nil {
					return nil, err
				}
				val, err := parsePositiveDecimal(call, "value")
				if err != nil {
					return nil, err
				}
				cur, err := call.RequiredString("currency")
				if err != nil {
					return nil, err
				}
				rawTypes, err := call.StringSlice("payment_types")
				if err != nil {
					return nil, err
				}
				maxInst, err := call.IntPtr("max_installments")
				if err != nil {
					return nil, err
				}
				payTypes := make([]hotmart.PaymentType, 0, len(rawTypes))
				for _, pt := range rawTypes {
					payTypes = append(payTypes, hotmart.PaymentType(pt))
				}
				out, _, apiErr := acc.Client.PaymentLinks.Create(ctx, hotmart.CreatePaymentLinkRequest{
					Name:            name,
					Description:     desc,
					Price:           hotmart.Money{Value: val, CurrencyCode: strings.ToUpper(cur)},
					PaymentTypes:    payTypes,
					MaxInstallments: maxInst,
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_payment_links before retrying.")
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"ucode":       out.UCode,
					"name":        sdkmcp.Untrusted("payment_link_name", out.Name),
					"url":         sdkmcp.SanitizeURLForOutput(out.URL),
				}, nil
			},
		},
		{
			Name:                "create_payment_link_offer",
			Description:         "Add a new offer to an existing payment link identified by payment_link_ucode. Requires human confirmation.",
			Group:               "payment_links",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Create payment link offer", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"payment_link_ucode": {
						"type": "string",
						"description": "Parent payment link ucode from hotmart_list_payment_links."
					},
					"name": {
						"type": "string",
						"description": "Display name for the payment link, offer, or plan."
					},
					"description": {
						"type": "string",
						"description": "Optional customer-facing description."
					},
					"value": {
						"type": "string",
						"description": "Positive monetary amount as a decimal string (e.g. 197.00)."
					},
					"currency": {
						"type": "string",
						"description": "Three-letter ISO 4217 currency code (e.g. BRL, USD, EUR)."
					}
				},
				"required": [
					"payment_link_ucode",
					"name",
					"value",
					"currency"
				]
			}`),
			Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				ucode, err := call.RequiredString("payment_link_ucode")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				name, err := call.RequiredString("name")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				desc, err := call.String("description")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				val, err := parsePositiveDecimal(call, "value")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				cur, err := call.RequiredString("currency")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				lines := []string{
					"Create additional payment link offer",
					"Payment link UCode: " + sdkmcp.SanitizePreviewLine(ucode, 48),
					"Name: " + sdkmcp.QuotePreviewLabel(name),
					fmt.Sprintf("Price: %s %s", strings.ToUpper(cur), val.String()),
				}
				if desc != "" {
					lines = append(lines, "Description: "+sdkmcp.QuotePreviewLabel(desc))
				}
				lines = append(lines, "Customer email notification: none.")
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				ucode, err := call.RequiredString("payment_link_ucode")
				if err != nil {
					return nil, err
				}
				name, err := call.RequiredString("name")
				if err != nil {
					return nil, err
				}
				desc, err := call.String("description")
				if err != nil {
					return nil, err
				}
				val, err := parsePositiveDecimal(call, "value")
				if err != nil {
					return nil, err
				}
				cur, err := call.RequiredString("currency")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.PaymentLinks.CreateOffer(ctx, ucode, hotmart.CreatePaymentLinkOfferRequest{
					Name:        name,
					Description: desc,
					Price:       hotmart.Money{Value: val, CurrencyCode: strings.ToUpper(cur)},
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_payment_links before retrying.")
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"offer_code":  out.OfferCode,
					"name":        sdkmcp.Untrusted("offer_name", out.Name),
					"url":         sdkmcp.SanitizeURLForOutput(out.URL),
				}, nil
			},
		},
		{
			Name:                "create_payment_link_plan",
			Description:         "Add a recurring subscription plan to an existing payment link identified by payment_link_ucode. Requires human confirmation.",
			Group:               "payment_links",
			Permission:          sdkmcp.PermissionWrite,
			RequireConfirmation: true,
			Annotations:         sdkmcp.WriteAnnotations("Create payment link plan", false),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"payment_link_ucode": {
						"type": "string",
						"description": "Parent payment link ucode from hotmart_list_payment_links."
					},
					"name": {
						"type": "string",
						"description": "Display name for the payment link, offer, or plan."
					},
					"periodicity": {
						"type": "string",
						"description": "Recurring billing periodicity (e.g. WEEKLY, MONTHLY, BIMONTHLY, QUARTERLY, SEMIANNUAL, ANNUAL)."
					},
					"value": {
						"type": "string",
						"description": "Positive monetary amount as a decimal string (e.g. 197.00)."
					},
					"currency": {
						"type": "string",
						"description": "Three-letter ISO 4217 currency code (e.g. BRL, USD, EUR)."
					},
					"trial_period": {
						"type": "integer",
						"description": "Optional free trial duration in days.",
						"minimum": 0,
						"maximum": 365
					}
				},
				"required": [
					"payment_link_ucode",
					"name",
					"periodicity",
					"value",
					"currency"
				]
			}`),
			Preview: func(_ context.Context, call sdkmcp.ToolCall) (sdkmcp.Preview, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				ucode, err := call.RequiredString("payment_link_ucode")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				name, err := call.RequiredString("name")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				periodicity, err := call.RequiredString("periodicity")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				val, err := parsePositiveDecimal(call, "value")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				cur, err := call.RequiredString("currency")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				trial, err := call.IntPtr("trial_period")
				if err != nil {
					return sdkmcp.Preview{}, err
				}
				lines := []string{
					"Create recurring payment link plan",
					"Payment link UCode: " + sdkmcp.SanitizePreviewLine(ucode, 48),
					"Name: " + sdkmcp.QuotePreviewLabel(name),
					"Periodicity: " + sdkmcp.SanitizePreviewLine(periodicity, 24),
					fmt.Sprintf("Price: %s %s", strings.ToUpper(cur), val.String()),
				}
				if trial != nil {
					lines = append(lines, fmt.Sprintf("Trial days: %d", *trial))
				}
				lines = append(lines, "Customer email notification: none.")
				return makePreview(acc, strings.Join(lines, "\n")), nil
			},
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				ucode, err := call.RequiredString("payment_link_ucode")
				if err != nil {
					return nil, err
				}
				name, err := call.RequiredString("name")
				if err != nil {
					return nil, err
				}
				periodicity, err := call.RequiredString("periodicity")
				if err != nil {
					return nil, err
				}
				val, err := parsePositiveDecimal(call, "value")
				if err != nil {
					return nil, err
				}
				cur, err := call.RequiredString("currency")
				if err != nil {
					return nil, err
				}
				trial, err := call.IntPtr("trial_period")
				if err != nil {
					return nil, err
				}
				out, _, apiErr := acc.Client.PaymentLinks.CreatePlan(ctx, ucode, hotmart.CreatePaymentLinkPlanRequest{
					Name:        name,
					Periodicity: periodicity,
					Price:       hotmart.Money{Value: val, CurrencyCode: strings.ToUpper(cur)},
					TrialPeriod: trial,
				})
				if apiErr != nil {
					return nil, translateWriteError(apiErr, "Call hotmart_list_payment_links before retrying.")
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"plan_code":   out.PlanCode,
					"name":        sdkmcp.Untrusted("plan_name", out.Name),
					"periodicity": out.Periodicity,
					"url":         sdkmcp.SanitizeURLForOutput(out.URL),
				}, nil
			},
		},
		{
			Name:        "list_club_modules",
			Description: "List modules in a Hotmart Club subdomain, optionally filtering extra modules.",
			Group:       "club",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart Club modules"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"subdomain": {
						"type": "string",
						"description": "Hotmart Club subdomain name (without .club.hotmart.com)."
					},
					"is_extra": {
						"type": "boolean",
						"description": "Optional filter for extra modules (true) or main modules (false)."
					}
				},
				"required": [
					"subdomain"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				subdomain, err := call.RequiredString("subdomain")
				if err != nil {
					return nil, err
				}
				isExtra, err := call.BoolPtr("is_extra")
				if err != nil {
					return nil, err
				}
				mods, _, apiErr := acc.Client.Club.Modules(ctx, hotmart.ClubModulesOptions{
					Subdomain: subdomain,
					IsExtra:   isExtra,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(mods))
				for _, m := range mods {
					items = append(items, map[string]any{
						"module_id":   m.ModuleID,
						"name":        sdkmcp.Untrusted("module_name", m.Name),
						"sequence":    m.Sequence,
						"is_extra":    m.IsExtra,
						"pages_count": len(m.Pages),
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"subdomain":   subdomain,
					"items":       items,
				}, nil
			},
		},
		{
			Name:        "list_club_pages",
			Description: "List pages inside a Hotmart Club module using API v2 (default, requires product_id) or v1.",
			Group:       "club",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart Club pages"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"subdomain": {
						"type": "string",
						"description": "Hotmart Club subdomain name (without .club.hotmart.com)."
					},
					"module_id": {
						"type": "string",
						"description": "Hotmart Club module_id from hotmart_list_club_modules."
					},
					"product_id": {
						"type": "integer",
						"description": "Numeric Hotmart product ID.",
						"minimum": 1
					},
					"api_version": {
						"type": "string",
						"enum": [
							"v2",
							"v1"
						],
						"default": "v2",
						"description": "Hotmart Club pages API version to query (v2 default, requires product_id; v1 legacy)."
					}
				},
				"required": [
					"subdomain",
					"module_id"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				subdomain, err := call.RequiredString("subdomain")
				if err != nil {
					return nil, err
				}
				moduleID, err := call.RequiredString("module_id")
				if err != nil {
					return nil, err
				}
				ver, err := call.String("api_version")
				if err != nil {
					return nil, err
				}
				if ver == "v1" {
					pages, _, apiErr := acc.Client.Club.PagesV1(ctx, moduleID, hotmart.ClubPagesV1Options{
						Subdomain: subdomain,
					})
					if apiErr != nil {
						return nil, translateReadError(apiErr)
					}
					items := make([]map[string]any, 0, len(pages))
					for _, p := range pages {
						items = append(items, map[string]any{
							"page_id":   p.PageID,
							"name":      sdkmcp.Untrusted("page_name", p.Name),
							"type":      p.Type,
							"published": p.Published,
						})
					}
					return map[string]any{
						"environment": acc.Environment,
						"account":     acc.Alias,
						"api_version": "v1",
						"items":       items,
					}, nil
				}
				productID, err := call.RequiredInt("product_id")
				if err != nil {
					return nil, err
				}
				if productID <= 0 {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeInvalidArguments,
						"product_id must be a positive integer for Hotmart Club pages v2.",
						"Pass product_id obtained from hotmart_list_products or set api_version=\"v1\".",
					)
				}
				pages, _, apiErr := acc.Client.Club.Pages(ctx, moduleID, hotmart.ClubPagesOptions{
					Subdomain: subdomain,
					ProductID: int64(productID),
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(pages))
				for _, p := range pages {
					items = append(items, map[string]any{
						"page_id":        p.PageID,
						"name":           sdkmcp.Untrusted("page_name", p.Name),
						"type":           p.Type,
						"published":      p.Published,
						"has_media":      p.HasMedia,
						"total_comments": p.TotalComments,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"api_version": "v2",
					"items":       items,
				}, nil
			},
		},
		{
			Name:        "get_event_info",
			Description: "Retrieve metadata, dates, lots, and ticket types for a Hotmart event_id.",
			Group:       "tickets",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Hotmart event info"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"event_id": {
						"type": "integer",
						"description": "Numeric Hotmart event ID.",
						"minimum": 1
					}
				},
				"required": [
					"event_id"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				eventID, err := call.RequiredInt("event_id")
				if err != nil {
					return nil, err
				}
				info, _, apiErr := acc.Client.Tickets.EventInfo(ctx, int64(eventID))
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				return map[string]any{
					"environment":  acc.Environment,
					"account":      acc.Alias,
					"id":           info.ID,
					"name":         sdkmcp.Untrusted("event_name", info.Name),
					"start_date":   formatEpochSP(info.StartDate),
					"end_date":     formatEpochSP(info.EndDate),
					"location":     sdkmcp.Untrusted("event_location", info.Location),
					"lots":         info.Lots,
					"ticket_types": info.TicketTypes,
				}, nil
			},
		},
		{
			Name:        "list_event_participants",
			Description: "List ticket holders for a Hotmart event_id with masked attendee and buyer emails.",
			Group:       "tickets",
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List event participants"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"event_id": {
						"type": "integer",
						"description": "Numeric Hotmart event ID.",
						"minimum": 1
					},
					"ticket_status": {
						"type": "string",
						"description": "Filter by event ticket status (e.g. CONFIRMED, CANCELLED, CHECKED_IN)."
					},
					"max_results": {
						"type": "integer",
						"description": "Maximum number of items per page (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Pagination cursor returned as next_cursor by the previous call."
					}
				},
				"required": [
					"event_id"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				eventID, err := call.RequiredInt("event_id")
				if err != nil {
					return nil, err
				}
				status, err := call.String("ticket_status")
				if err != nil {
					return nil, err
				}
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				page, _, apiErr := acc.Client.Tickets.Participants(ctx, int64(eventID), hotmart.EventParticipantsOptions{
					ListOptions:  hotmart.ListOptions{MaxResults: clampMaxResults(maxRes), PageToken: pageTok},
					TicketStatus: status,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, p := range page.Items {
					items = append(items, map[string]any{
						"eticket":           p.ETicket,
						"status":            p.Status,
						"participant_name":  sdkmcp.Untrusted("participant_name", p.ParticipantName),
						"participant_email": maskEmail(p.ParticipantEmail),
						"buyer_name":        sdkmcp.Untrusted("buyer_name", p.BuyerName),
						"buyer_email":       maskEmail(p.BuyerEmail),
						"ticket_type":       p.TicketType,
						"lot":               p.Lot,
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"event_id":    eventID,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
	}
}
