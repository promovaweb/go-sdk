package hotmartmcp

import (
	"context"
	"encoding/json"
	"fmt"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
)

// sumSalesSummaryStatus paginates Sales.Summary for a single TransactionStatus
// (up to maxSummaryPages) and accumulates exact totals into sums.
func sumSalesSummaryStatus(ctx context.Context, cli *hotmart.Client, base hotmart.SalesSummaryOptions, status hotmart.TransactionStatus, sums *currencySum) (totalItems, pagesRead int, complete bool, err error) {
	opts := base
	opts.TransactionStatus = status
	opts.PageToken = ""
	complete = true
	fetched := 0
	apiTotalResults := 0
	for {
		page, _, apiErr := cli.Sales.Summary(ctx, opts)
		if apiErr != nil {
			return 0, 0, false, translateReadError(apiErr)
		}
		if pagesRead == 0 && page.PageInfo.TotalResults > 0 {
			apiTotalResults = page.PageInfo.TotalResults
		}
		pagesRead++
		fetched += len(page.Items)
		for _, item := range page.Items {
			totalItems += item.TotalItems
			sums.add(item.TotalValue)
		}
		if page.PageInfo.NextPageToken == "" {
			if apiTotalResults > fetched {
				complete = false
			}
			break
		}
		if pagesRead >= maxSummaryPages {
			complete = false
			break
		}
		opts.PageToken = page.PageInfo.NextPageToken
	}
	return totalItems, pagesRead, complete, nil
}

// defaultTools returns the 13 read-only tools enabled in the lean default
// Hotmart profile, answering sales, commission, refund, subscription, product,
// coupon, and Hotmart Club student progress questions.
func defaultTools(reg *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		{
			Name:        "list_accounts",
			Description: "List the Hotmart accounts configured for the authenticated user, including alias, label, and environment (sandbox or production), without exposing credentials.",
			Group:       "accounts",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart accounts"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {}
			}`),
			Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
				return map[string]any{
					"accounts": reg.List(call.Identity.Subject),
				}, nil
			},
		},
		{
			Name:        "get_profile",
			Description: "Retrieve the authenticated Hotmart user profile (name, ucode, locale, timezone) for the selected account.",
			Group:       "accounts",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Hotmart profile"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					}
				}
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				me, _, err := acc.Client.User.Me(ctx)
				if err != nil {
					return nil, translateReadError(err)
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"profile": map[string]any{
						"id":       me.ID,
						"ucode":    me.UCode,
						"name":     sdkmcp.Untrusted("user_name", me.Name),
						"email":    maskEmail(me.Email),
						"locale":   me.Locale,
						"timezone": me.Timezone,
					},
				}, nil
			},
		},
		{
			Name:        "sales_summary",
			Description: "Calculate total sales count and exact monetary totals grouped by currency for a period (São Paulo timezone) and optional product, status, or payment type. Defaults to the last 30 days.",
			Group:       "sales",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Hotmart sales summary"),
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
					"payment_type": {
						"type": "string",
						"description": "Payment method (e.g. PIX, CREDIT_CARD, BILLET, PAYPAL).",
						"enum": [
							"BILLET",
							"CREDIT_CARD",
							"PIX",
							"PAYPAL",
							"GOOGLE_PAY",
							"APPLE_PAY"
						]
					},
					"offer_code": {
						"type": "string",
						"description": "Hotmart offer code."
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
				startMS, endMS, startLabel, endLabel, err := defaultDateRangeSP(call, cfg.now, 30)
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
				payType, err := call.String("payment_type")
				if err != nil {
					return nil, err
				}
				if err = validateOptionalEnum(payType, "payment_type", validPaymentTypes); err != nil {
					return nil, err
				}
				offerCode, err := call.String("offer_code")
				if err != nil {
					return nil, err
				}

				baseOpts := hotmart.SalesSummaryOptions{
					ListOptions: hotmart.ListOptions{MaxResults: 100},
					ProductID:   int64(productID),
					StartDate:   startMS,
					EndDate:     endMS,
					PaymentType: hotmart.PaymentType(payType),
					OfferCode:   offerCode,
				}
				if txStatus != "" {
					sums := newCurrencySum()
					totalItems, pagesRead, complete, sumErr := sumSalesSummaryStatus(ctx, acc.Client, baseOpts, hotmart.TransactionStatus(txStatus), sums)
					if sumErr != nil {
						return nil, sumErr
					}
					out := map[string]any{
						"environment":       acc.Environment,
						"account":           acc.Alias,
						"timezone":          "America/Sao_Paulo",
						"start_date":        startLabel,
						"end_date":          endLabel,
						"included_statuses": []string{txStatus},
						"total_items":       totalItems,
						"complete":          complete,
						"pages_read":        pagesRead,
					}
					if !complete {
						out["notice"] = fmt.Sprintf("Stopped after %d pages; narrow start_date/end_date or filter by product_id for complete totals.", maxSummaryPages)
					}
					return sums.finish(out, "totals")
				}

				// Without an explicit transaction_status filter, revenue sums only
				// APPROVED and COMPLETE sales; REFUNDED, PARTIALLY_REFUNDED, and
				// CHARGEBACK are returned separately so cancelled or refunded orders
				// never inflate revenue.
				revSums := newCurrencySum()
				refSums := newCurrencySum()
				partRefSums := newCurrencySum()
				cbSums := newCurrencySum()
				revItems := 0
				refItems := 0
				partRefItems := 0
				cbItems := 0
				pagesRead := 0
				complete := true

				for _, st := range []hotmart.TransactionStatus{hotmart.TransactionStatusApproved, hotmart.TransactionStatusComplete} {
					n, p, ok, sumErr := sumSalesSummaryStatus(ctx, acc.Client, baseOpts, st, revSums)
					if sumErr != nil {
						return nil, sumErr
					}
					revItems += n
					pagesRead += p
					if !ok {
						complete = false
					}
				}
				nRef, pRef, okRef, sumErr := sumSalesSummaryStatus(ctx, acc.Client, baseOpts, hotmart.TransactionStatusRefunded, refSums)
				if sumErr != nil {
					return nil, sumErr
				}
				refItems = nRef
				pagesRead += pRef
				if !okRef {
					complete = false
				}
				nPartRef, pPartRef, okPartRef, sumErr := sumSalesSummaryStatus(ctx, acc.Client, baseOpts, hotmart.TransactionStatusPartiallyRefunded, partRefSums)
				if sumErr != nil {
					return nil, sumErr
				}
				partRefItems = nPartRef
				pagesRead += pPartRef
				if !okPartRef {
					complete = false
				}
				nCB, pCB, okCB, sumErr := sumSalesSummaryStatus(ctx, acc.Client, baseOpts, hotmart.TransactionStatusChargeback, cbSums)
				if sumErr != nil {
					return nil, sumErr
				}
				cbItems = nCB
				pagesRead += pCB
				if !okCB {
					complete = false
				}
				if refSums.err != nil {
					return nil, refSums.err
				}
				if partRefSums.err != nil {
					return nil, partRefSums.err
				}
				if cbSums.err != nil {
					return nil, cbSums.err
				}

				out := map[string]any{
					"environment":       acc.Environment,
					"account":           acc.Alias,
					"timezone":          "America/Sao_Paulo",
					"start_date":        startLabel,
					"end_date":          endLabel,
					"included_statuses": []string{string(hotmart.TransactionStatusApproved), string(hotmart.TransactionStatusComplete)},
					"excluded_note":     "Revenue totals include only APPROVED and COMPLETE sales. REFUNDED, PARTIALLY_REFUNDED (summed from the total_value returned by Hotmart sales/summary), and CHARGEBACK are reported separately; cancelled, expired, and pending transactions are excluded.",
					"total_items":       revItems,
					"refunded": map[string]any{
						"items":  refItems,
						"totals": refSums.result(),
					},
					"partially_refunded": map[string]any{
						"items":  partRefItems,
						"totals": partRefSums.result(),
					},
					"chargeback": map[string]any{
						"items":  cbItems,
						"totals": cbSums.result(),
					},
					"complete":   complete,
					"pages_read": pagesRead,
				}
				if !complete {
					out["notice"] = fmt.Sprintf("Stopped after %d pages on one or more status queries; narrow start_date/end_date or filter by product_id for complete totals.", maxSummaryPages)
				}
				return revSums.finish(out, "totals")
			},
		},
		{
			Name:        "list_sales",
			Description: "List sales history filtered by period (São Paulo timezone), product, status (such as REFUNDED, APPROVED, COMPLETE), buyer email, payment type, or transaction code. Buyer emails are masked in listings.",
			Group:       "sales",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart sales"),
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
					"transaction": {
						"type": "string",
						"description": "Hotmart sale transaction code (e.g. HP1234567890)."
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
					"buyer_email": {
						"type": "string",
						"description": "Filter or recipient buyer email address."
					},
					"payment_type": {
						"type": "string",
						"description": "Payment method (e.g. PIX, CREDIT_CARD, BILLET, PAYPAL).",
						"enum": [
							"BILLET",
							"CREDIT_CARD",
							"PIX",
							"PAYPAL",
							"GOOGLE_PAY",
							"APPLE_PAY"
						]
					},
					"commission_as": {
						"type": "string",
						"description": "Filter by commission role.",
						"enum": [
							"PRODUCER",
							"COPRODUCER",
							"AFFILIATE"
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
				startMS, endMS, startLabel, endLabel, err := defaultDateRangeSP(call, cfg.now, 0)
				if err != nil {
					return nil, err
				}
				tx, err := call.String("transaction")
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
				buyerEmail, err := call.String("buyer_email")
				if err != nil {
					return nil, err
				}
				payType, err := call.String("payment_type")
				if err != nil {
					return nil, err
				}
				if err = validateOptionalEnum(payType, "payment_type", validPaymentTypes); err != nil {
					return nil, err
				}
				commAs, err := call.String("commission_as")
				if err != nil {
					return nil, err
				}
				if err = validateOptionalEnum(commAs, "commission_as", validCommissionRoles); err != nil {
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

				page, _, apiErr := acc.Client.Sales.History(ctx, hotmart.SalesHistoryOptions{
					ListOptions: hotmart.ListOptions{
						MaxResults: clampMaxResults(maxRes),
						PageToken:  pageTok,
					},
					ProductID:         int64(productID),
					StartDate:         startMS,
					EndDate:           endMS,
					Transaction:       tx,
					TransactionStatus: hotmart.TransactionStatus(txStatus),
					BuyerEmail:        buyerEmail,
					PaymentType:       hotmart.PaymentType(payType),
					CommissionAs:      hotmart.CommissionRole(commAs),
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, it := range page.Items {
					items = append(items, map[string]any{
						"transaction":     it.Purchase.Transaction,
						"status":          string(it.Purchase.Status),
						"order_date":      formatEpochSP(it.Purchase.OrderDate),
						"approved_date":   formatEpochSP(it.Purchase.ApprovedDate),
						"product_id":      it.Product.ID,
						"product_name":    sdkmcp.Untrusted("product_name", it.Product.Name),
						"buyer_name":      sdkmcp.Untrusted("buyer_name", it.Buyer.Name),
						"buyer_email":     maskEmail(it.Buyer.Email),
						"price":           it.Purchase.Price.Value.String(),
						"currency":        it.Purchase.Price.CurrencyCode,
						"payment_type":    string(it.Purchase.Payment.Type),
						"installments":    it.Purchase.Payment.InstallmentsNumber,
						"commission_as":   string(it.Purchase.CommissionAs),
						"is_subscription": it.Purchase.IsSubscription,
					})
				}
				var includedStatuses any = []string{string(hotmart.TransactionStatusApproved), string(hotmart.TransactionStatusComplete)}
				if txStatus != "" {
					includedStatuses = []string{txStatus}
				} else if tx != "" {
					includedStatuses = "matched_by_transaction"
				}
				return map[string]any{
					"environment":       acc.Environment,
					"account":           acc.Alias,
					"start_date":        startLabel,
					"end_date":          endLabel,
					"included_statuses": includedStatuses,
					"items":             items,
					"has_more":          page.PageInfo.NextPageToken != "",
					"next_cursor":       page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:        "get_sale_details",
			Description: "Inspect detailed information for one Hotmart sale transaction, combining purchase status, masked participant details, price/fee breakdown, and commissions.",
			Group:       "sales",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Hotmart sale details"),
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
					}
				},
				"required": [
					"transaction"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				tx, err := call.RequiredString("transaction")
				if err != nil {
					return nil, err
				}
				hist, _, err := acc.Client.Sales.History(ctx, hotmart.SalesHistoryOptions{
					ListOptions: hotmart.ListOptions{MaxResults: 1},
					Transaction: tx,
				})
				if err != nil {
					return nil, translateReadError(err)
				}
				if len(hist.Items) == 0 {
					return nil, sdkmcp.NewToolError(
						sdkmcp.CodeNotFound,
						fmt.Sprintf("Transaction %q was not found.", tx),
						"Verify the transaction code and selected account/environment.",
					)
				}
				sale := hist.Items[0]
				out := map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"transaction": sale.Purchase.Transaction,
					"status":      string(sale.Purchase.Status),
					"order_date":  formatEpochSP(sale.Purchase.OrderDate),
					"product": map[string]any{
						"id":   sale.Product.ID,
						"name": sdkmcp.Untrusted("product_name", sale.Product.Name),
					},
					"buyer": map[string]any{
						"name":  sdkmcp.Untrusted("buyer_name", sale.Buyer.Name),
						"email": maskEmail(sale.Buyer.Email),
					},
					"price":        sale.Purchase.Price.Value.String(),
					"currency":     sale.Purchase.Price.CurrencyCode,
					"payment_type": string(sale.Purchase.Payment.Type),
				}
				if usersPage, _, uErr := acc.Client.Sales.Users(ctx, hotmart.SalesUsersOptions{Transaction: tx}); uErr == nil && len(usersPage.Items) > 0 {
					var participants []map[string]any
					for _, p := range usersPage.Items[0].Users {
						var docs []string
						for _, d := range p.User.Documents {
							docs = append(docs, sdkmcp.MaskDocument(d.Value))
						}
						participants = append(participants, map[string]any{
							"role":      p.Role,
							"name":      sdkmcp.Untrusted("participant_name", p.User.Name),
							"email":     maskEmail(p.User.Email),
							"cellphone": maskPhone(p.User.Cellphone),
							"documents": docs,
						})
					}
					out["participants"] = participants
				}
				if pricePage, _, pErr := acc.Client.Sales.PriceDetails(ctx, hotmart.SalesPriceDetailsOptions{Transaction: tx}); pErr == nil && len(pricePage.Items) > 0 {
					pd := pricePage.Items[0]
					out["price_details"] = map[string]any{
						"base":     pd.Base.Value.String(),
						"total":    pd.Total.Value.String(),
						"fee":      pd.Fee.Value.String(),
						"currency": pd.Total.CurrencyCode,
					}
				}
				if commPage, _, cErr := acc.Client.Sales.Commissions(ctx, hotmart.SalesCommissionsOptions{Transaction: tx}); cErr == nil && len(commPage.Items) > 0 {
					var comms []map[string]any
					for _, c := range commPage.Items[0].Commissions {
						comms = append(comms, map[string]any{
							"source":   c.Source,
							"amount":   c.Commission.Value.String(),
							"currency": c.Commission.CurrencyCode,
							"user":     sdkmcp.Untrusted("commission_user", c.User.Name),
						})
					}
					out["commissions"] = comms
				}
				return out, nil
			},
		},
		{
			Name:        "list_commissions",
			Description: "List sales commissions with exact totals grouped by currency for a period (São Paulo timezone), product, transaction, or commission role (PRODUCER, COPRODUCER, AFFILIATE).",
			Group:       "sales",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart commissions"),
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
					"transaction": {
						"type": "string",
						"description": "Hotmart sale transaction code (e.g. HP1234567890)."
					},
					"commission_as": {
						"type": "string",
						"description": "Filter by commission role.",
						"enum": [
							"PRODUCER",
							"COPRODUCER",
							"AFFILIATE"
						]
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
				startMS, endMS, startLabel, endLabel, err := defaultDateRangeSP(call, cfg.now, 0)
				if err != nil {
					return nil, err
				}
				tx, err := call.String("transaction")
				if err != nil {
					return nil, err
				}
				commAs, err := call.String("commission_as")
				if err != nil {
					return nil, err
				}
				if err = validateOptionalEnum(commAs, "commission_as", validCommissionRoles); err != nil {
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

				page, _, apiErr := acc.Client.Sales.Commissions(ctx, hotmart.SalesCommissionsOptions{
					ListOptions: hotmart.ListOptions{
						MaxResults: clampMaxResults(maxRes),
						PageToken:  pageTok,
					},
					ProductID:         int64(productID),
					StartDate:         startMS,
					EndDate:           endMS,
					Transaction:       tx,
					CommissionAs:      hotmart.CommissionRole(commAs),
					TransactionStatus: hotmart.TransactionStatus(txStatus),
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				sums := newCurrencySum()
				items := make([]map[string]any, 0, len(page.Items))
				for _, it := range page.Items {
					entries := make([]map[string]any, 0, len(it.Commissions))
					for _, c := range it.Commissions {
						sums.add(c.Commission)
						entries = append(entries, map[string]any{
							"source":   c.Source,
							"amount":   c.Commission.Value.String(),
							"currency": c.Commission.CurrencyCode,
							"user":     sdkmcp.Untrusted("commission_user", c.User.Name),
						})
					}
					items = append(items, map[string]any{
						"transaction":  it.Transaction,
						"product_id":   it.Product.ID,
						"product_name": sdkmcp.Untrusted("product_name", it.Product.Name),
						"commissions":  entries,
					})
				}
				var includedStatuses any = []string{string(hotmart.TransactionStatusApproved), string(hotmart.TransactionStatusComplete)}
				if txStatus != "" {
					includedStatuses = []string{txStatus}
				} else if tx != "" {
					includedStatuses = "matched_by_transaction"
				}
				hasMore := page.PageInfo.NextPageToken != ""
				out := map[string]any{
					"environment":       acc.Environment,
					"account":           acc.Alias,
					"start_date":        startLabel,
					"end_date":          endLabel,
					"included_statuses": includedStatuses,
					"items":             items,
					"complete":          !hasMore,
					"has_more":          hasMore,
					"next_cursor":       page.PageInfo.NextPageToken,
				}
				if hasMore {
					out["notice"] = "page_totals sums only this page; follow next_cursor or narrow dates for complete totals."
				}
				return sums.finish(out, "page_totals")
			},
		},
		{
			Name:        "list_subscriptions",
			Description: "List subscriptions filtered by status (ACTIVE, DELAYED, OVERDUE, CANCELLED_BY_CUSTOMER, CANCELLED_BY_SELLER, CANCELLED_BY_ADMIN), product, plan, subscriber code, or subscriber email.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart subscriptions"),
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
						"description": "Filter by Hotmart subscription status.",
						"enum": [
							"ACTIVE",
							"INACTIVE",
							"DELAYED",
							"STARTED",
							"OVERDUE",
							"CANCELLED_BY_CUSTOMER",
							"CANCELLED_BY_SELLER",
							"CANCELLED_BY_ADMIN",
							"CANCELED_BY_CUSTOMER",
							"CANCELED_BY_VENDOR",
							"CANCELED_BY_ADMIN"
						]
					},
					"plan": {
						"type": "string",
						"description": "Filter by subscription plan name."
					},
					"subscriber_code": {
						"type": "string",
						"description": "Unique Hotmart subscriber_code."
					},
					"subscriber_email": {
						"type": "string",
						"description": "Filter by subscriber email address."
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
				status, err := call.String("status")
				if err != nil {
					return nil, err
				}
				if err = validateOptionalEnum(status, "status", validSubscriptionStatuses); err != nil {
					return nil, err
				}
				plan, err := call.String("plan")
				if err != nil {
					return nil, err
				}
				subCode, err := call.String("subscriber_code")
				if err != nil {
					return nil, err
				}
				subEmail, err := call.String("subscriber_email")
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

				page, _, apiErr := acc.Client.Subscriptions.List(ctx, hotmart.SubscriptionsListOptions{
					ListOptions: hotmart.ListOptions{
						MaxResults: clampMaxResults(maxRes),
						PageToken:  pageTok,
					},
					ProductID:        int64(productID),
					Status:           hotmart.SubscriptionStatus(status),
					Plan:             plan,
					SubscriberCode:   subCode,
					SubscriberEmail:  subEmail,
					AccessionDate:    startMS,
					EndAccessionDate: endMS,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, sub := range page.Items {
					items = append(items, map[string]any{
						"subscriber_code":  sub.SubscriberCode,
						"subscription_id":  sub.SubscriptionID,
						"status":           string(sub.Status),
						"product_id":       sub.Product.ID,
						"product_name":     sdkmcp.Untrusted("product_name", sub.Product.Name),
						"plan_name":        sdkmcp.Untrusted("plan_name", sub.Plan.Name),
						"price":            sub.Price.Value.String(),
						"currency":         sub.Price.CurrencyCode,
						"accession_date":   formatEpochSP(sub.AccessionDate),
						"date_next_charge": formatEpochSP(sub.DateNextCharge),
						"subscriber_name":  sdkmcp.Untrusted("subscriber_name", sub.Subscriber.Name),
						"subscriber_email": maskEmail(sub.Subscriber.Email),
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
			Name:        "subscription_summary",
			Description: "Summarize subscriptions with counts grouped by status (ACTIVE, DELAYED, OVERDUE, CANCELLED_*) across bounded pages, plus sample items and latest recurrence status.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Hotmart subscription summary"),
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
					"max_results": {
						"type": "integer",
						"description": "Maximum number of sample items included in the response (1 to 100, default 20).",
						"minimum": 1,
						"maximum": 100
					},
					"page_token": {
						"type": "string",
						"description": "Optional pagination cursor to start counting from."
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
				maxRes, err := call.Int("max_results")
				if err != nil {
					return nil, err
				}
				pageTok, err := call.String("page_token")
				if err != nil {
					return nil, err
				}
				sampleLimit := clampMaxResults(maxRes)
				opts := hotmart.SubscriptionsSummaryOptions{
					ListOptions: hotmart.ListOptions{
						MaxResults: 100,
						PageToken:  pageTok,
					},
					ProductID:      int64(productID),
					SubscriberCode: subCode,
				}
				countsByStatus := make(map[string]int)
				items := make([]map[string]any, 0, sampleLimit)
				totalSubs := 0
				unspecifiedCount := 0
				apiTotalResults := 0
				pagesRead := 0
				complete := true
				nextCursor := ""
				for {
					page, _, apiErr := acc.Client.Subscriptions.Summary(ctx, opts)
					if apiErr != nil {
						return nil, translateReadError(apiErr)
					}
					if pagesRead == 0 && page.PageInfo.TotalResults > 0 {
						apiTotalResults = page.PageInfo.TotalResults
					}
					pagesRead++
					for _, it := range page.Items {
						totalSubs++
						st := string(it.Status)
						if st == "" {
							st = "unspecified"
							unspecifiedCount++
						}
						countsByStatus[st]++
						if len(items) < sampleLimit {
							items = append(items, map[string]any{
								"subscriber_code":    it.SubscriberCode,
								"subscription_id":    it.SubscriptionID,
								"status":             st,
								"product_name":       sdkmcp.Untrusted("product_name", it.ProductName),
								"subscriber_name":    sdkmcp.Untrusted("subscriber_name", it.Subscriber.Name),
								"subscriber_email":   maskEmail(it.Subscriber.Email),
								"last_recurrency":    it.LastRecurrency.Number,
								"last_recurrency_st": it.LastRecurrency.Status,
							})
						}
					}
					if page.PageInfo.NextPageToken == "" {
						if apiTotalResults > totalSubs {
							complete = false
						}
						break
					}
					if pagesRead >= maxSummaryPages {
						complete = false
						nextCursor = page.PageInfo.NextPageToken
						break
					}
					opts.PageToken = page.PageInfo.NextPageToken
				}
				out := map[string]any{
					"environment":         acc.Environment,
					"account":             acc.Alias,
					"total_subscriptions": totalSubs,
					"counts_by_status":    countsByStatus,
					"complete":            complete,
					"pages_read":          pagesRead,
					"items":               items,
					"has_more":            !complete,
					"next_cursor":         nextCursor,
				}
				if apiTotalResults > 0 {
					out["api_total_results"] = apiTotalResults
				}
				if unspecifiedCount > 0 {
					out["unspecified_notice"] = fmt.Sprintf("%d subscription(s) returned without a status by Hotmart API were grouped under \"unspecified\".", unspecifiedCount)
				}
				if !complete {
					if nextCursor == "" && apiTotalResults > totalSubs {
						out["notice"] = fmt.Sprintf("Hotmart reported total_results=%d subscriptions, but only %d were returned without next_page_token; totals are incomplete.", apiTotalResults, totalSubs)
					} else {
						out["notice"] = fmt.Sprintf("Stopped after %d pages; pass next_cursor or filter by product_id to continue counting.", maxSummaryPages)
					}
				}
				return out, nil
			},
		},
		{
			Name:        "get_subscription_purchases",
			Description: "List all billing cycles and payment purchases for one subscriber_code.",
			Group:       "subscriptions",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get subscription purchases"),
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
					}
				},
				"required": [
					"subscriber_code"
				]
			}`),
			Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
				acc, err := reg.Resolve(call.Identity.Subject, call.Account)
				if err != nil {
					return nil, err
				}
				subCode, err := call.RequiredString("subscriber_code")
				if err != nil {
					return nil, err
				}
				purchases, _, apiErr := acc.Client.Subscriptions.Purchases(ctx, subCode)
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(purchases))
				for _, p := range purchases {
					items = append(items, map[string]any{
						"transaction":   p.Transaction,
						"status":        string(p.Status),
						"recurrency":    p.RecurrencyNumber,
						"approved_date": formatEpochSP(p.ApprovedDate),
						"price":         p.Price.Value.String(),
						"currency":      p.Price.CurrencyCode,
						"payment_type":  string(p.PaymentType),
					})
				}
				return map[string]any{
					"environment":     acc.Environment,
					"account":         acc.Alias,
					"subscriber_code": subCode,
					"items":           items,
				}, nil
			},
		},
		{
			Name:        "list_products",
			Description: "List Hotmart products owned by the account, optionally filtered by status or format.",
			Group:       "products",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart products"),
			InputSchema: json.RawMessage(`{
				"type": "object",
				"properties": {
					"account": {
						"type": "string",
						"description": "Account alias from hotmart_list_accounts (required when multiple accounts are registered)."
					},
					"status": {
						"type": "string",
						"description": "Filter by resource status (e.g. ACTIVE, DELAYED, OVERDUE, CANCELLED_BY_CUSTOMER, CANCELLED_BY_SELLER, CANCELLED_BY_ADMIN)."
					},
					"format": {
						"type": "string",
						"description": "Filter by Hotmart product format (e.g. ONLINE_COURSE, EBOOK, COMMUNITY, BUNDLE)."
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
				status, err := call.String("status")
				if err != nil {
					return nil, err
				}
				format, err := call.String("format")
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
				page, _, apiErr := acc.Client.Products.List(ctx, hotmart.ProductsListOptions{
					ListOptions: hotmart.ListOptions{
						MaxResults: clampMaxResults(maxRes),
						PageToken:  pageTok,
					},
					Status: hotmart.ProductStatus(status),
					Format: format,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, p := range page.Items {
					items = append(items, map[string]any{
						"id":              p.ID,
						"ucode":           p.UCode,
						"name":            sdkmcp.Untrusted("product_name", p.Name),
						"status":          string(p.Status),
						"format":          p.Format,
						"is_subscription": p.IsSubscription,
						"warranty_period": p.WarrantyPeriod,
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
			Name:        "list_coupons",
			Description: "List discount coupons configured for a specific product_id, optionally filtered by coupon code.",
			Group:       "coupons",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart coupons"),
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
					"product_id"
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
				code, err := call.String("code")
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
				page, _, apiErr := acc.Client.Coupons.List(ctx, int64(productID), hotmart.CouponsListOptions{
					ListOptions: hotmart.ListOptions{
						MaxResults: clampMaxResults(maxRes),
						PageToken:  pageTok,
					},
					Code: code,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, c := range page.Items {
					items = append(items, map[string]any{
						"id":         c.ID,
						"code":       c.CouponCode,
						"active":     c.Active,
						"status":     c.Status,
						"discount":   c.Discount.String(),
						"start_date": formatEpochSP(c.StartDate),
						"end_date":   formatEpochSP(c.EndDate),
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"product_id":  productID,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:        "list_club_users",
			Description: "List students enrolled in a Hotmart Club subdomain with masked emails, access counts, and overall completion percentage.",
			Group:       "club",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("List Hotmart Club students"),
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
					"email": {
						"type": "string",
						"description": "Filter by student or participant email address."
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
				email, err := call.String("email")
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
				page, _, apiErr := acc.Client.Club.Users(ctx, hotmart.ClubUsersOptions{
					ListOptions: hotmart.ListOptions{
						MaxResults: clampMaxResults(maxRes),
						PageToken:  pageTok,
					},
					Subdomain: subdomain,
					Email:     email,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				items := make([]map[string]any, 0, len(page.Items))
				for _, u := range page.Items {
					items = append(items, map[string]any{
						"user_id":              u.UserID,
						"name":                 sdkmcp.Untrusted("student_name", u.Name),
						"email":                maskEmail(u.Email),
						"role":                 u.Role,
						"status":               u.Status,
						"access_count":         u.AccessCount,
						"completed_lessons":    u.Progress.Completed,
						"total_lessons":        u.Progress.Total,
						"completed_percentage": u.Progress.CompletedPercentage,
						"last_access_date":     formatEpochSP(u.LastAccessDate),
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"subdomain":   subdomain,
					"items":       items,
					"has_more":    page.PageInfo.NextPageToken != "",
					"next_cursor": page.PageInfo.NextPageToken,
				}, nil
			},
		},
		{
			Name:        "get_student_progress",
			Description: "Inspect lesson-by-lesson completion progress for a student (user_id) in a Hotmart Club subdomain.",
			Group:       "club",
			Default:     true,
			Permission:  sdkmcp.PermissionRead,
			Annotations: sdkmcp.ReadOnlyAnnotations("Get Hotmart Club student progress"),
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
					"user_id": {
						"type": "string",
						"description": "Hotmart Club student user_id from hotmart_list_club_users."
					}
				},
				"required": [
					"subdomain",
					"user_id"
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
				userID, err := call.RequiredString("user_id")
				if err != nil {
					return nil, err
				}
				resp, _, apiErr := acc.Client.Club.UserLessons(ctx, userID, hotmart.ClubUserLessonsOptions{
					Subdomain: subdomain,
				})
				if apiErr != nil {
					return nil, translateReadError(apiErr)
				}
				completed := 0
				lessons := make([]map[string]any, 0, len(resp.Lessons))
				for _, l := range resp.Lessons {
					if l.IsCompleted {
						completed++
					}
					lessons = append(lessons, map[string]any{
						"page_id":        l.PageID,
						"page_name":      sdkmcp.Untrusted("lesson_name", l.PageName),
						"module_name":    sdkmcp.Untrusted("module_name", l.ModuleName),
						"is_completed":   l.IsCompleted,
						"completed_date": formatEpochSP(l.CompletedDate),
					})
				}
				return map[string]any{
					"environment": acc.Environment,
					"account":     acc.Alias,
					"subdomain":   subdomain,
					"user_id":     userID,
					"completed":   completed,
					"total":       len(resp.Lessons),
					"items":       lessons,
				}, nil
			},
		},
	}
}
