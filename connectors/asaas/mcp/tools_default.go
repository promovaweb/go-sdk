package asaasmcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/promovaweb/go-sdk/connectors/asaas"
	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
)

// defaultTools returns the lean read-only default profile (13 tools) designed
// for day-to-day business financial questions: balance, monthly revenue,
// overdue charges, due-this-week charges, payment status, customer details and
// billing history, active subscriptions, statement transactions, installments,
// and transfer listing.
func defaultTools(accounts *AccountRegistry, cfg *moduleConfig) []sdkmcp.Tool {
	return []sdkmcp.Tool{
		toolListAccounts(accounts),
		toolGetBalance(accounts),
		toolPaymentStatistics(accounts, cfg),
		toolFinancialSummary(accounts, cfg),
		toolListPayments(accounts, cfg),
		toolGetPayment(accounts),
		toolListCustomers(accounts),
		toolGetCustomer(accounts),
		toolListSubscriptions(accounts),
		toolGetSubscription(accounts),
		toolListTransactions(accounts, cfg),
		toolListInstallments(accounts),
		toolListTransfers(accounts),
	}
}

// resolveDateRange computes a [start, end] calendar date range in
// America/Sao_Paulo from a named preset ("today", "this_week", "this_month",
// "last_month") or explicit start/end YYYY-MM-DD overrides.
func resolveDateRange(now func() time.Time, preset, startRaw, endRaw string) (asaas.Date, asaas.Date, string, error) {
	today := todaySaoPaulo(now)
	var start, end asaas.Date
	label := strings.ToLower(strings.TrimSpace(preset))

	switch label {
	case "", "this_month":
		label = "this_month"
		start, _ = asaas.NewDate(today.Year(), today.Month(), 1)
		end = endOfMonth(today.Year(), today.Month())
	case "today":
		start = today
		end = today
	case "this_week":
		// Monday..Sunday containing today in São Paulo.
		t := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, saoPauloLoc)
		offset := (int(t.Weekday()) + 6) % 7
		mon := t.AddDate(0, 0, -offset)
		sun := mon.AddDate(0, 0, 6)
		start = asaas.DateFromTime(mon)
		end = asaas.DateFromTime(sun)
	case "last_month":
		firstThis := time.Date(today.Year(), today.Month(), 1, 0, 0, 0, 0, saoPauloLoc)
		prev := firstThis.AddDate(0, -1, 0)
		start, _ = asaas.NewDate(prev.Year(), prev.Month(), 1)
		end = endOfMonth(prev.Year(), prev.Month())
	default:
		return asaas.Date{}, asaas.Date{}, "", &sdkmcp.ToolError{
			Code:    sdkmcp.CodeInvalidArguments,
			Message: fmt.Sprintf("Unknown period preset %q (valid: today, this_week, this_month, last_month).", preset),
			Hint:    "Use one of today, this_week, this_month, last_month, or pass explicit start_date and end_date.",
		}
	}

	if startRaw != "" {
		d, err := asaas.ParseDate(startRaw)
		if err != nil {
			return asaas.Date{}, asaas.Date{}, "", &sdkmcp.ToolError{
				Code:    sdkmcp.CodeInvalidArguments,
				Message: fmt.Sprintf("Invalid start_date %q (expected YYYY-MM-DD).", startRaw),
				Hint:    "Provide a valid YYYY-MM-DD calendar date.",
			}
		}
		start = d
		label = "custom"
	}
	if endRaw != "" {
		d, err := asaas.ParseDate(endRaw)
		if err != nil {
			return asaas.Date{}, asaas.Date{}, "", &sdkmcp.ToolError{
				Code:    sdkmcp.CodeInvalidArguments,
				Message: fmt.Sprintf("Invalid end_date %q (expected YYYY-MM-DD).", endRaw),
				Hint:    "Provide a valid YYYY-MM-DD calendar date.",
			}
		}
		end = d
		label = "custom"
	}
	return start, end, label, nil
}

// endOfMonth returns the last calendar day of (year, month).
func endOfMonth(year int, month time.Month) asaas.Date {
	firstNext := time.Date(year, month+1, 1, 0, 0, 0, 0, saoPauloLoc)
	return asaas.DateFromTime(firstNext.AddDate(0, 0, -1))
}

// pageSumMeta returns total_scope and an optional total_warning whenever a
// paginated sum did not inspect all pages.
func pageSumMeta(offset int, hasMore bool) (string, string) {
	if hasMore || offset > 0 {
		return "page", "Totals reflect only the items on this page; additional pages exist and were not summed."
	}
	return "all", ""
}

// projectPayment formats an asaas.Payment into a secret-free map with
// untrusted external text clearly marked and walletId omitted.
func projectPayment(p asaas.Payment) map[string]any {
	out := map[string]any{
		"id":           p.ID,
		"customer":     p.Customer,
		"status":       string(p.Status),
		"billing_type": string(p.BillingType),
		"value":        p.Value.String(),
		"currency":     string(asaas.BRL),
		"due_date":     p.DueDate.String(),
		"deleted":      p.Deleted,
	}
	if p.NetValue != nil && p.NetValue.Currency() != "" {
		out["net_value"] = p.NetValue.String()
	}
	if p.PaymentDate.IsValid() {
		out["payment_date"] = p.PaymentDate.String()
	}
	if p.ClientPaymentDate.IsValid() {
		out["client_payment_date"] = p.ClientPaymentDate.String()
	}
	if p.CreditDate.IsValid() {
		out["credit_date"] = p.CreditDate.String()
	}
	if p.Subscription != "" {
		out["subscription"] = p.Subscription
	}
	if p.Installment != "" {
		out["installment"] = p.Installment
	}
	if p.InstallmentNumber != nil {
		out["installment_number"] = *p.InstallmentNumber
	}
	if p.InvoiceURL != "" {
		out["invoice_url"] = p.InvoiceURL
	}
	if p.BankSlipURL != "" {
		out["bank_slip_url"] = p.BankSlipURL
	}
	if p.Description != "" {
		out["description"] = untrusted("payment.description", p.Description)
	}
	if p.ExternalReference != "" {
		out["external_reference"] = untrusted("payment.external_reference", p.ExternalReference)
	}
	return out
}

// projectLeanPayment formats an asaas.LeanPayment into a secret-free map.
func projectLeanPayment(p asaas.LeanPayment) map[string]any {
	out := map[string]any{
		"id":           p.ID,
		"customer":     p.CustomerID,
		"status":       string(p.Status),
		"billing_type": string(p.BillingType),
		"value":        p.Value.String(),
		"currency":     string(asaas.BRL),
		"due_date":     p.DueDate.String(),
		"deleted":      p.Deleted,
		"lean":         true,
	}
	if p.NetValue != nil && p.NetValue.Currency() != "" {
		out["net_value"] = p.NetValue.String()
	}
	if p.PaymentDate.IsValid() {
		out["payment_date"] = p.PaymentDate.String()
	}
	if p.Description != "" {
		out["description"] = untrusted("payment.description", p.Description)
	}
	if p.ExternalReference != "" {
		out["external_reference"] = untrusted("payment.external_reference", p.ExternalReference)
	}
	return out
}

// projectCustomer formats an asaas.Customer with CPF/CNPJ masked for listings
// or full when includeFullDocument is true (single-customer inspection).
func projectCustomer(c asaas.Customer, includeFullDocument bool) map[string]any {
	doc := maskCPFCNPJ(c.CPFCNPJ)
	if includeFullDocument {
		doc = c.CPFCNPJ
	}
	out := map[string]any{
		"id":                    c.ID,
		"name":                  untrusted("customer.name", c.Name),
		"cpf_cnpj":              doc,
		"cpf_cnpj_masked":       !includeFullDocument && doc != "",
		"person_type":           string(c.PersonType),
		"email":                 c.Email,
		"phone":                 c.Phone,
		"mobile_phone":          c.MobilePhone,
		"notification_disabled": c.NotificationDisabled,
		"deleted":               c.Deleted,
	}
	if c.DateCreated.IsValid() {
		out["date_created"] = c.DateCreated.String()
	}
	if c.Observations != "" {
		out["observations"] = untrusted("customer.observations", c.Observations)
	}
	if c.ExternalReference != "" {
		out["external_reference"] = untrusted("customer.external_reference", c.ExternalReference)
	}
	if includeFullDocument {
		if c.Address != "" {
			out["address"] = untrusted("customer.address", c.Address)
		}
		if c.AddressNumber != "" {
			out["address_number"] = c.AddressNumber
		}
		if c.Province != "" {
			out["province"] = c.Province
		}
		if c.PostalCode != "" {
			out["postal_code"] = c.PostalCode
		}
		if c.CityName != "" {
			out["city_name"] = c.CityName
		}
		if c.State != "" {
			out["state"] = c.State
		}
	}
	return out
}

// projectSubscription formats an asaas.Subscription into a secret-free map.
func projectSubscription(s asaas.Subscription) map[string]any {
	out := map[string]any{
		"id":            s.ID,
		"customer":      s.Customer,
		"status":        string(s.Status),
		"billing_type":  string(s.BillingType),
		"cycle":         string(s.Cycle),
		"value":         s.Value.String(),
		"currency":      string(asaas.BRL),
		"next_due_date": s.NextDueDate.String(),
		"deleted":       s.Deleted,
	}
	if s.EndDate.IsValid() {
		out["end_date"] = s.EndDate.String()
	}
	if s.MaxPayments != nil {
		out["max_payments"] = *s.MaxPayments
	}
	if s.Description != "" {
		out["description"] = untrusted("subscription.description", s.Description)
	}
	if s.ExternalReference != "" {
		out["external_reference"] = untrusted("subscription.external_reference", s.ExternalReference)
	}
	return out
}

// projectTransfer formats an asaas.Transfer without ever exposing walletId.
func projectTransfer(t asaas.Transfer) map[string]any {
	out := map[string]any{
		"id":             t.ID,
		"type":           t.Type,
		"operation_type": string(t.OperationType),
		"status":         string(t.Status),
		"value":          t.Value.String(),
		"currency":       string(asaas.BRL),
		"authorized":     t.Authorized,
	}
	if t.NetValue != nil && t.NetValue.Currency() != "" {
		out["net_value"] = t.NetValue.String()
	}
	if t.TransferFee != nil && t.TransferFee.Currency() != "" {
		out["transfer_fee"] = t.TransferFee.String()
	}
	if t.DateCreated.IsValid() {
		out["date_created"] = t.DateCreated.String()
	}
	if t.EffectiveDate.IsValid() {
		out["effective_date"] = t.EffectiveDate.String()
	}
	if t.ScheduleDate.IsValid() {
		out["schedule_date"] = t.ScheduleDate.String()
	}
	if t.Description != "" {
		out["description"] = untrusted("transfer.description", t.Description)
	}
	if t.ExternalReference != "" {
		out["external_reference"] = untrusted("transfer.external_reference", t.ExternalReference)
	}
	if t.FailReason != "" {
		out["fail_reason"] = t.FailReason
	}
	return out
}

// toolListAccounts returns the default asaas_list_accounts tool.
func toolListAccounts(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_accounts",
		Description: "List the Asaas accounts configured for the current user, showing alias, label, and environment (sandbox or production). Never exposes API keys or wallet IDs.",
		Group:       "accounts",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List Asaas accounts"),
		Handler: func(_ context.Context, call sdkmcp.ToolCall) (any, error) {
			list := accounts.List(call.Identity.Subject)
			return map[string]any{
				"accounts": list,
				"count":    len(list),
			}, nil
		},
	}
}

// toolGetBalance returns the default asaas_get_balance tool.
func toolGetBalance(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_balance",
		Description: "Get the current available balance (BRL) of an Asaas account.",
		Group:       "finance",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{"type":"object","properties":{"account":{"type":"string","description":"Account alias (optional if only one account is configured)."}}}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get account balance"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			bal, _, err := acc.client.Finance.Balance(ctx)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":          acc.Alias,
				"environment":      string(acc.Environment),
				"balance":          bal.Balance.String(),
				"balance_in_words": moneyInWordsPTBR(bal.Balance),
				"currency":         string(asaas.BRL),
			}, nil
		},
	}
}

// maxSummaryPages caps how many pages of 100 payments financial_summary walks
// per payment status so summaries stay bounded and predictable.
const maxSummaryPages = 10

// summaryBucket holds exact Money totals summed across payment pages for one status.
type summaryBucket struct {
	// Quantity is the number of payments summed.
	Quantity int `json:"quantity"`
	// Value is the gross BRL sum formatted via Money.String().
	Value string `json:"value"`
	// NetValue is the net BRL sum formatted via Money.String().
	NetValue string `json:"net_value"`
	// PagesRead is how many pages were fetched.
	PagesRead int `json:"pages_read"`
	// MaxPages is the page cap enforced by the summary tool.
	MaxPages int `json:"max_pages"`
	// Complete reports whether all matching pages were read.
	Complete bool `json:"complete"`
	// Warning explains when the bucket stopped at MaxPages before reading all records.
	Warning string `json:"warning,omitempty"`
}

// sumPaymentsByPaymentDate walks up to maxSummaryPages of 100 payments matching
// status and paymentDate in [start, end], summing Value and NetValue with exact Money.
func sumPaymentsByPaymentDate(ctx context.Context, acc Account, status asaas.PaymentStatus, start, end asaas.Date) (summaryBucket, asaas.Money, error) {
	gross, _ := asaas.NewMoney(0, asaas.BRL)
	net, _ := asaas.NewMoney(0, asaas.BRL)
	count := 0
	totalCount := 0
	pagesRead := 0
	complete := true
	offset := 0
	const pageLimit = 100

	for pagesRead < maxSummaryPages {
		page, _, err := acc.client.Payments.List(ctx, asaas.PaymentListOptions{
			ListOptions:     asaas.ListOptions{Offset: offset, Limit: pageLimit},
			Status:          status,
			PaymentDateFrom: start,
			PaymentDateTo:   end,
		})
		if err != nil {
			return summaryBucket{}, asaas.Money{}, translateAsaasError(err)
		}
		pagesRead++
		if page.TotalCount > totalCount {
			totalCount = page.TotalCount
		}
		for _, p := range page.Data {
			count++
			gross = sumMoney(gross, p.Value)
			if p.NetValue != nil {
				net = sumMoney(net, *p.NetValue)
			}
		}
		if !page.HasMore || len(page.Data) == 0 {
			if totalCount > count {
				complete = false
			}
			break
		}
		offset += len(page.Data)
		if pagesRead == maxSummaryPages {
			complete = false
		}
	}

	b := summaryBucket{
		Quantity:  count,
		Value:     gross.String(),
		NetValue:  net.String(),
		PagesRead: pagesRead,
		MaxPages:  maxSummaryPages,
		Complete:  complete,
	}
	if !complete {
		if totalCount > count {
			b.Warning = fmt.Sprintf("Read %d of %d reported %s payments in this period; totals may be partial.", count, totalCount, status)
		} else {
			b.Warning = fmt.Sprintf("Stopped after %d pages (%d items max); more %s payments exist in this period.", maxSummaryPages, maxSummaryPages*pageLimit, status)
		}
	}
	return b, gross, nil
}

// toolPaymentStatistics returns the default asaas_payment_statistics tool.
func toolPaymentStatistics(accounts *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "payment_statistics",
		Description: "Get aggregated charge count, gross value, and net value (exact BRL Money) from Asaas statistics. Date filters (period, due_date_from, due_date_to) filter by DUE DATE (dueDate), not payment date; when omitted, statistics cover all due dates.",
		Group:       "finance",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"customer":{"type":"string"},
				"status":{"type":"string","description":"Payment status such as RECEIVED, PENDING, OVERDUE, CONFIRMED."},
				"billing_type":{"type":"string","description":"PIX, BOLETO, CREDIT_CARD, UNDEFINED."},
				"period":{"type":"string","enum":["today","this_week","this_month","last_month"],"description":"Optional due-date window in America/Sao_Paulo (omitted = all due dates)."},
				"due_date_from":{"type":"string","description":"Due date >= YYYY-MM-DD"},
				"due_date_to":{"type":"string","description":"Due date <= YYYY-MM-DD"},
				"external_reference":{"type":"string"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get payment statistics"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			opts := asaas.PaymentStatisticsOptions{
				Customer:          argString(call.Arguments, "customer"),
				BillingType:       asaas.BillingType(strings.ToUpper(argString(call.Arguments, "billing_type"))),
				Status:            asaas.PaymentStatus(strings.ToUpper(argString(call.Arguments, "status"))),
				ExternalReference: argString(call.Arguments, "external_reference"),
			}
			period := argString(call.Arguments, "period")
			dueFrom := argString(call.Arguments, "due_date_from")
			dueTo := argString(call.Arguments, "due_date_to")
			dateFilter := "all_due_dates"
			if period != "" || dueFrom != "" || dueTo != "" {
				start, end, label, rErr := resolveDateRange(cfg.now, period, dueFrom, dueTo)
				if rErr != nil {
					return nil, rErr
				}
				opts.DueDateFrom = start
				opts.DueDateTo = end
				dateFilter = label
			}
			stats, _, err := acc.client.Finance.PaymentStatistics(ctx, opts)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			return map[string]any{
				"account":          acc.Alias,
				"environment":      string(acc.Environment),
				"timezone":         "America/Sao_Paulo",
				"date_filter_type": "due_date",
				"date_filter":      dateFilter,
				"quantity":         stats.Quantity,
				"value":            stats.Value.String(),
				"net_value":        stats.NetValue.String(),
				"currency":         string(asaas.BRL),
			}, nil
		},
	}
}

// toolFinancialSummary returns the default asaas_financial_summary tool.
func toolFinancialSummary(accounts *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "financial_summary",
		Description: "Business-owner financial snapshot in America/Sao_Paulo: current balance, payments actually paid in the period by paymentDate separated into received (RECEIVED, settled in Asaas), received_in_cash (RECEIVED_IN_CASH, marked paid outside Asaas), and confirmed_not_credited (CONFIRMED, card paid but not yet credited), plus pending_in_period (by dueDate), overdue_in_period (by dueDate), and overdue_total (all currently overdue charges regardless of due date). Sums use exact BRL Money up to 10 pages per status and report complete=false when truncated.",
		Group:       "finance",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"period":{"type":"string","enum":["today","this_week","this_month","last_month"],"default":"this_month"},
				"start_date":{"type":"string","description":"Custom start date YYYY-MM-DD (America/Sao_Paulo)."},
				"end_date":{"type":"string","description":"Custom end date YYYY-MM-DD (America/Sao_Paulo)."}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get financial summary"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			start, end, label, err := resolveDateRange(cfg.now, argString(call.Arguments, "period"), argString(call.Arguments, "start_date"), argString(call.Arguments, "end_date"))
			if err != nil {
				return nil, err
			}
			bal, _, err := acc.client.Finance.Balance(ctx)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			received, recGross, err := sumPaymentsByPaymentDate(ctx, acc, asaas.PaymentStatusReceived, start, end)
			if err != nil {
				return nil, err
			}
			receivedCash, cashGross, err := sumPaymentsByPaymentDate(ctx, acc, asaas.PaymentStatusReceivedInCash, start, end)
			if err != nil {
				return nil, err
			}
			confirmed, _, err := sumPaymentsByPaymentDate(ctx, acc, asaas.PaymentStatusConfirmed, start, end)
			if err != nil {
				return nil, err
			}
			pending, _, err := acc.client.Finance.PaymentStatistics(ctx, asaas.PaymentStatisticsOptions{
				Status:      asaas.PaymentStatusPending,
				DueDateFrom: start,
				DueDateTo:   end,
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			overduePeriod, _, err := acc.client.Finance.PaymentStatistics(ctx, asaas.PaymentStatisticsOptions{
				Status:      asaas.PaymentStatusOverdue,
				DueDateFrom: start,
				DueDateTo:   end,
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			overdueTotal, _, err := acc.client.Finance.PaymentStatistics(ctx, asaas.PaymentStatisticsOptions{
				Status: asaas.PaymentStatusOverdue,
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			allComplete := received.Complete && receivedCash.Complete && confirmed.Complete
			res := map[string]any{
				"account":                acc.Alias,
				"environment":            string(acc.Environment),
				"timezone":               "America/Sao_Paulo",
				"period":                 label,
				"start_date":             start.String(),
				"end_date":               end.String(),
				"currency":               string(asaas.BRL),
				"balance":                bal.Balance.String(),
				"received":               received,
				"received_in_cash":       receivedCash,
				"received_with_cash":     sumMoney(recGross, cashGross).String(),
				"confirmed_not_credited": confirmed,
				"pending_in_period":      map[string]any{"quantity": pending.Quantity, "value": pending.Value.String(), "net_value": pending.NetValue.String()},
				"overdue_in_period":      map[string]any{"quantity": overduePeriod.Quantity, "value": overduePeriod.Value.String(), "net_value": overduePeriod.NetValue.String()},
				"overdue_total":          map[string]any{"quantity": overdueTotal.Quantity, "value": overdueTotal.Value.String(), "net_value": overdueTotal.NetValue.String()},
				"max_pages_per_status":   maxSummaryPages,
				"complete":               allComplete,
			}
			if !allComplete {
				res["warning"] = "One or more payment-date buckets reached the 10-page cap; totals may be partial."
			}
			return res, nil
		},
	}
}

// toolListPayments returns the default asaas_list_payments tool.
func toolListPayments(accounts *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_payments",
		Description: "List payments with optional filters or business presets (overdue, due_today, due_this_week, received_this_month) computed in America/Sao_Paulo. Totals are summed with exact BRL Money and flagged when additional pages exist.",
		Group:       "payments",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"preset":{"type":"string","enum":["overdue","due_today","due_this_week","received_this_month"]},
				"customer":{"type":"string"},
				"status":{"type":"string"},
				"billing_type":{"type":"string"},
				"subscription":{"type":"string"},
				"installment":{"type":"string"},
				"external_reference":{"type":"string"},
				"due_date_from":{"type":"string","description":"YYYY-MM-DD"},
				"due_date_to":{"type":"string","description":"YYYY-MM-DD"},
				"payment_date_from":{"type":"string","description":"YYYY-MM-DD"},
				"payment_date_to":{"type":"string","description":"YYYY-MM-DD"},
				"lean":{"type":"boolean","description":"Use /lean/payments reduced endpoint when true."},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List payments"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			opts := asaas.PaymentListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				Customer:          argString(call.Arguments, "customer"),
				Status:            asaas.PaymentStatus(strings.ToUpper(argString(call.Arguments, "status"))),
				BillingType:       asaas.BillingType(strings.ToUpper(argString(call.Arguments, "billing_type"))),
				Subscription:      argString(call.Arguments, "subscription"),
				Installment:       argString(call.Arguments, "installment"),
				ExternalReference: argString(call.Arguments, "external_reference"),
			}

			preset := strings.ToLower(argString(call.Arguments, "preset"))
			switch preset {
			case "":
			case "overdue":
				opts.Status = asaas.PaymentStatusOverdue
			case "due_today":
				d := todaySaoPaulo(cfg.now)
				opts.DueDateFrom = d
				opts.DueDateTo = d
			case "due_this_week":
				start, end, _, _ := resolveDateRange(cfg.now, "this_week", "", "")
				opts.DueDateFrom = start
				opts.DueDateTo = end
			case "received_this_month":
				start, end, _, _ := resolveDateRange(cfg.now, "this_month", "", "")
				opts.Status = asaas.PaymentStatusReceived
				opts.PaymentDateFrom = start
				opts.PaymentDateTo = end
			default:
				return nil, &sdkmcp.ToolError{
					Code:    sdkmcp.CodeInvalidArguments,
					Message: fmt.Sprintf("Unknown preset %q.", argString(call.Arguments, "preset")),
					Hint:    "Use overdue, due_today, due_this_week, or received_this_month.",
				}
			}

			if d, ok, dErr := parseDateArg(call.Arguments, "due_date_from", false); dErr != nil {
				return nil, dErr
			} else if ok {
				opts.DueDateFrom = d
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "due_date_to", false); dErr != nil {
				return nil, dErr
			} else if ok {
				opts.DueDateTo = d
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "payment_date_from", false); dErr != nil {
				return nil, dErr
			} else if ok {
				opts.PaymentDateFrom = d
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "payment_date_to", false); dErr != nil {
				return nil, dErr
			} else if ok {
				opts.PaymentDateTo = d
			}

			if argBool(call.Arguments, "lean") {
				page, _, lErr := acc.client.Payments.Lean.List(ctx, opts)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				items := make([]map[string]any, 0, len(page.Data))
				vals := make([]asaas.Money, 0, len(page.Data))
				for _, p := range page.Data {
					items = append(items, projectLeanPayment(p))
					vals = append(vals, p.Value)
				}
				scope, warn := pageSumMeta(page.Offset, page.HasMore)
				res := map[string]any{
					"account":     acc.Alias,
					"environment": string(acc.Environment),
					"timezone":    "America/Sao_Paulo",
					"items":       items,
					"total_count": page.TotalCount,
					"has_more":    page.HasMore,
					"offset":      page.Offset,
					"limit":       page.Limit,
					"page_total":  sumMoney(vals...).String(),
					"currency":    string(asaas.BRL),
					"total_scope": scope,
				}
				if warn != "" {
					res["total_warning"] = warn
				}
				return res, nil
			}

			page, _, err := acc.client.Payments.List(ctx, opts)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			items := make([]map[string]any, 0, len(page.Data))
			grossVals := make([]asaas.Money, 0, len(page.Data))
			netVals := make([]asaas.Money, 0, len(page.Data))
			for _, p := range page.Data {
				items = append(items, projectPayment(p))
				grossVals = append(grossVals, p.Value)
				if p.NetValue != nil {
					netVals = append(netVals, *p.NetValue)
				}
			}
			scope, warn := pageSumMeta(page.Offset, page.HasMore)
			res := map[string]any{
				"account":        acc.Alias,
				"environment":    string(acc.Environment),
				"timezone":       "America/Sao_Paulo",
				"items":          items,
				"total_count":    page.TotalCount,
				"has_more":       page.HasMore,
				"offset":         page.Offset,
				"limit":          page.Limit,
				"page_total":     sumMoney(grossVals...).String(),
				"page_net_total": sumMoney(netVals...).String(),
				"currency":       string(asaas.BRL),
				"total_scope":    scope,
			}
			if warn != "" {
				res["total_warning"] = warn
			}
			if preset == "received_this_month" {
				res["excluded_statuses"] = []string{string(asaas.PaymentStatusReceivedInCash), string(asaas.PaymentStatusConfirmed)}
				res["preset_notice"] = "Preset received_this_month lists status=RECEIVED only (excludes RECEIVED_IN_CASH and CONFIRMED). Call with status=RECEIVED_IN_CASH or use asaas_financial_summary for the combined breakdown."
			}
			return res, nil
		},
	}
}

// toolGetPayment returns the default asaas_get_payment tool.
func toolGetPayment(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_payment",
		Description: "Inspect a single payment by ID, optionally including live status, billing info, viewing info, Pix QR code payload, or boleto digitable line.",
		Group:       "payments",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["payment_id"],
			"properties":{
				"account":{"type":"string"},
				"payment_id":{"type":"string"},
				"lean":{"type":"boolean"},
				"include_status":{"type":"boolean"},
				"include_billing_info":{"type":"boolean"},
				"include_viewing_info":{"type":"boolean"},
				"include_pix_qr":{"type":"boolean"},
				"include_boleto_line":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get payment details"),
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
				lp, _, lErr := acc.client.Payments.Lean.Get(ctx, id)
				if lErr != nil {
					return nil, translateAsaasError(lErr)
				}
				return map[string]any{
					"account":     acc.Alias,
					"environment": string(acc.Environment),
					"payment":     projectLeanPayment(lp),
				}, nil
			}
			p, _, err := acc.client.Payments.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			res := map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"payment":     projectPayment(p),
			}
			if argBool(call.Arguments, "include_status") {
				st, _, sErr := acc.client.Payments.Status(ctx, id)
				if sErr != nil {
					return nil, translateAsaasError(sErr)
				}
				res["live_status"] = string(st.Status)
			}
			if argBool(call.Arguments, "include_billing_info") {
				bi, _, bErr := acc.client.Payments.BillingInfo(ctx, id)
				if bErr != nil {
					return nil, translateAsaasError(bErr)
				}
				res["billing_info"] = bi
			}
			if argBool(call.Arguments, "include_viewing_info") {
				vi, _, vErr := acc.client.Payments.ViewingInfo(ctx, id)
				if vErr != nil {
					return nil, translateAsaasError(vErr)
				}
				res["viewing_info"] = vi
			}
			if argBool(call.Arguments, "include_pix_qr") {
				qr, _, qErr := acc.client.Payments.PixQRCode(ctx, id)
				if qErr != nil {
					return nil, translateAsaasError(qErr)
				}
				res["pix_qr"] = map[string]any{
					"payload":         qr.Payload,
					"expiration_date": qr.ExpirationDate,
				}
			}
			if argBool(call.Arguments, "include_boleto_line") {
				bf, _, fErr := acc.client.Payments.IdentificationField(ctx, id)
				if fErr != nil {
					return nil, translateAsaasError(fErr)
				}
				res["boleto_line"] = map[string]any{
					"identification_field": bf.IdentificationField,
					"nosso_numero":         bf.NossoNumero,
					"bar_code":             bf.BarCode,
				}
			}
			return res, nil
		},
	}
}

// toolListCustomers returns the default asaas_list_customers tool.
func toolListCustomers(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_customers",
		Description: "Search and list Asaas customers. CPF and CNPJ values are masked in listings; call asaas_get_customer to inspect one customer's full document number.",
		Group:       "customers",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"name":{"type":"string"},
				"email":{"type":"string"},
				"cpf_cnpj":{"type":"string"},
				"group_name":{"type":"string"},
				"external_reference":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List customers"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			page, _, err := acc.client.Customers.List(ctx, asaas.CustomerListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				Name:              argString(call.Arguments, "name"),
				Email:             argString(call.Arguments, "email"),
				CPFCNPJ:           argString(call.Arguments, "cpf_cnpj"),
				GroupName:         argString(call.Arguments, "group_name"),
				ExternalReference: argString(call.Arguments, "external_reference"),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			items := make([]map[string]any, 0, len(page.Data))
			for _, c := range page.Data {
				items = append(items, projectCustomer(c, false))
			}
			return map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"items":       items,
				"total_count": page.TotalCount,
				"has_more":    page.HasMore,
				"offset":      page.Offset,
				"limit":       page.Limit,
			}, nil
		},
	}
}

// toolGetCustomer returns the default asaas_get_customer tool.
func toolGetCustomer(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_customer",
		Description: "Get full details for a single customer (including unmasked CPF/CNPJ), optionally including their recent payments and notification rules.",
		Group:       "customers",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["customer_id"],
			"properties":{
				"account":{"type":"string"},
				"customer_id":{"type":"string"},
				"include_payments":{"type":"boolean"},
				"include_notifications":{"type":"boolean"},
				"payments_limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get customer details"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "customer_id")
			if reqErr := requireNonEmpty("customer_id", id); reqErr != nil {
				return nil, reqErr
			}
			cust, _, err := acc.client.Customers.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			res := map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"customer":    projectCustomer(cust, true),
			}
			if argBool(call.Arguments, "include_payments") {
				page, _, pErr := acc.client.Payments.List(ctx, asaas.PaymentListOptions{
					ListOptions: asaas.ListOptions{Limit: clampLimit(argInt(call.Arguments, "payments_limit", 20))},
					Customer:    id,
				})
				if pErr != nil {
					return nil, translateAsaasError(pErr)
				}
				items := make([]map[string]any, 0, len(page.Data))
				vals := make([]asaas.Money, 0, len(page.Data))
				for _, p := range page.Data {
					items = append(items, projectPayment(p))
					vals = append(vals, p.Value)
				}
				scope, warn := pageSumMeta(page.Offset, page.HasMore)
				pMap := map[string]any{
					"items":       items,
					"total_count": page.TotalCount,
					"has_more":    page.HasMore,
					"page_total":  sumMoney(vals...).String(),
					"currency":    string(asaas.BRL),
					"total_scope": scope,
				}
				if warn != "" {
					pMap["total_warning"] = warn
				}
				res["payments"] = pMap
			}
			if argBool(call.Arguments, "include_notifications") {
				notifs, _, nErr := acc.client.Customers.ListNotifications(ctx, id, asaas.ListOptions{Limit: 50})
				if nErr != nil {
					return nil, translateAsaasError(nErr)
				}
				res["notifications"] = notifs.Data
			}
			return res, nil
		},
	}
}

// toolListSubscriptions returns the default asaas_list_subscriptions tool.
func toolListSubscriptions(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_subscriptions",
		Description: "List recurring subscriptions with optional filters (status, customer, billing_type). Sums recurring values with exact BRL Money and flags when additional pages exist.",
		Group:       "subscriptions",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"customer":{"type":"string"},
				"status":{"type":"string","description":"ACTIVE, INACTIVE, or EXPIRED."},
				"billing_type":{"type":"string"},
				"external_reference":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List subscriptions"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			page, _, err := acc.client.Subscriptions.List(ctx, asaas.SubscriptionListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				Customer:          argString(call.Arguments, "customer"),
				Status:            asaas.SubscriptionStatus(strings.ToUpper(argString(call.Arguments, "status"))),
				BillingType:       asaas.BillingType(strings.ToUpper(argString(call.Arguments, "billing_type"))),
				ExternalReference: argString(call.Arguments, "external_reference"),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			items := make([]map[string]any, 0, len(page.Data))
			vals := make([]asaas.Money, 0, len(page.Data))
			for _, s := range page.Data {
				items = append(items, projectSubscription(s))
				vals = append(vals, s.Value)
			}
			scope, warn := pageSumMeta(page.Offset, page.HasMore)
			res := map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"items":       items,
				"total_count": page.TotalCount,
				"has_more":    page.HasMore,
				"offset":      page.Offset,
				"limit":       page.Limit,
				"page_total":  sumMoney(vals...).String(),
				"currency":    string(asaas.BRL),
				"total_scope": scope,
			}
			if warn != "" {
				res["total_warning"] = warn
			}
			return res, nil
		},
	}
}

// toolGetSubscription returns the default asaas_get_subscription tool.
func toolGetSubscription(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "get_subscription",
		Description: "Get details for a single subscription, optionally including its generated payments or scheduled fiscal invoices.",
		Group:       "subscriptions",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"required":["subscription_id"],
			"properties":{
				"account":{"type":"string"},
				"subscription_id":{"type":"string"},
				"include_payments":{"type":"boolean"},
				"include_invoices":{"type":"boolean"}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("Get subscription details"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			id := argString(call.Arguments, "subscription_id")
			if reqErr := requireNonEmpty("subscription_id", id); reqErr != nil {
				return nil, reqErr
			}
			sub, _, err := acc.client.Subscriptions.Get(ctx, id)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			res := map[string]any{
				"account":      acc.Alias,
				"environment":  string(acc.Environment),
				"subscription": projectSubscription(sub),
			}
			if argBool(call.Arguments, "include_payments") {
				page, _, pErr := acc.client.Subscriptions.ListPayments(ctx, id, asaas.SubscriptionListPaymentsOptions{
					ListOptions: asaas.ListOptions{Limit: 20},
				})
				if pErr != nil {
					return nil, translateAsaasError(pErr)
				}
				items := make([]map[string]any, 0, len(page.Data))
				for _, p := range page.Data {
					items = append(items, projectPayment(p))
				}
				res["payments"] = items
			}
			if argBool(call.Arguments, "include_invoices") {
				page, _, iErr := acc.client.Subscriptions.ListInvoices(ctx, id, asaas.SubscriptionListInvoicesOptions{
					ListOptions: asaas.ListOptions{Limit: 20},
				})
				if iErr != nil {
					return nil, translateAsaasError(iErr)
				}
				res["invoices"] = page.Data
			}
			return res, nil
		},
	}
}

// toolListTransactions returns the default asaas_list_transactions tool.
func toolListTransactions(accounts *AccountRegistry, cfg *moduleConfig) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_transactions",
		Description: "List Asaas financial statement transactions for a date range (defaults to this_month in America/Sao_Paulo), summing credits, debits, and net movement with exact BRL Money.",
		Group:       "finance",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"period":{"type":"string","enum":["today","this_week","this_month","last_month"]},
				"start_date":{"type":"string","description":"YYYY-MM-DD"},
				"finish_date":{"type":"string","description":"YYYY-MM-DD"},
				"order":{"type":"string","enum":["asc","desc"]},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List financial transactions"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			start, end, _, err := resolveDateRange(cfg.now, argString(call.Arguments, "period"), argString(call.Arguments, "start_date"), argString(call.Arguments, "finish_date"))
			if err != nil {
				return nil, err
			}
			page, _, err := acc.client.Finance.ListTransactions(ctx, asaas.FinancialTransactionListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				StartDate:  start,
				FinishDate: end,
				Order:      argString(call.Arguments, "order"),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			items := make([]map[string]any, 0, len(page.Data))
			var credits, debits, net []asaas.Money
			for _, tx := range page.Data {
				entry := map[string]any{
					"id":       tx.ID,
					"type":     tx.Type,
					"date":     tx.Date.String(),
					"value":    tx.Value.String(),
					"balance":  tx.Balance.String(),
					"currency": string(asaas.BRL),
				}
				if tx.Description != "" {
					entry["description"] = untrusted("transaction.description", tx.Description)
				}
				if tx.PaymentID != "" {
					entry["payment_id"] = tx.PaymentID
				}
				if tx.TransferID != "" {
					entry["transfer_id"] = tx.TransferID
				}
				items = append(items, entry)
				net = append(net, tx.Value)
				if tx.Value.Minor() >= 0 {
					credits = append(credits, tx.Value)
				} else {
					debits = append(debits, tx.Value)
				}
			}
			scope, warn := pageSumMeta(page.Offset, page.HasMore)
			res := map[string]any{
				"account":      acc.Alias,
				"environment":  string(acc.Environment),
				"timezone":     "America/Sao_Paulo",
				"start_date":   start.String(),
				"finish_date":  end.String(),
				"items":        items,
				"total_count":  page.TotalCount,
				"has_more":     page.HasMore,
				"page_credits": sumMoney(credits...).String(),
				"page_debits":  sumMoney(debits...).String(),
				"page_net":     sumMoney(net...).String(),
				"currency":     string(asaas.BRL),
				"total_scope":  scope,
			}
			if warn != "" {
				res["total_warning"] = warn
			}
			return res, nil
		},
	}
}

// toolListInstallments returns the default asaas_list_installments tool.
func toolListInstallments(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_installments",
		Description: "List installment plans or inspect one installment plan by installment_id (optionally including its individual parcel payments). Sums totals with exact BRL Money.",
		Group:       "installments",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"installment_id":{"type":"string"},
				"include_payments":{"type":"boolean"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect installments"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if id := argString(call.Arguments, "installment_id"); id != "" {
				inst, _, gErr := acc.client.Installments.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				res := map[string]any{
					"account":     acc.Alias,
					"environment": string(acc.Environment),
					"installment": map[string]any{
						"id":                inst.ID,
						"customer":          inst.Customer,
						"billing_type":      string(inst.BillingType),
						"installment_count": inst.InstallmentCount,
						"value":             inst.Value.String(),
						"currency":          string(asaas.BRL),
						"description":       untrusted("installment.description", inst.Description),
					},
				}
				if argBool(call.Arguments, "include_payments") {
					page, _, pErr := acc.client.Installments.ListPayments(ctx, id, asaas.InstallmentListPaymentsOptions{
						ListOptions: asaas.ListOptions{Limit: 50},
					})
					if pErr != nil {
						return nil, translateAsaasError(pErr)
					}
					items := make([]map[string]any, 0, len(page.Data))
					for _, p := range page.Data {
						items = append(items, projectPayment(p))
					}
					res["payments"] = items
				}
				return res, nil
			}
			page, _, err := acc.client.Installments.List(ctx, asaas.ListOptions{
				Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
				Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
			})
			if err != nil {
				return nil, translateAsaasError(err)
			}
			items := make([]map[string]any, 0, len(page.Data))
			vals := make([]asaas.Money, 0, len(page.Data))
			for _, inst := range page.Data {
				items = append(items, map[string]any{
					"id":                inst.ID,
					"customer":          inst.Customer,
					"billing_type":      string(inst.BillingType),
					"installment_count": inst.InstallmentCount,
					"value":             inst.Value.String(),
					"currency":          string(asaas.BRL),
					"description":       untrusted("installment.description", inst.Description),
				})
				vals = append(vals, inst.Value)
			}
			scope, warn := pageSumMeta(page.Offset, page.HasMore)
			res := map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"items":       items,
				"total_count": page.TotalCount,
				"has_more":    page.HasMore,
				"page_total":  sumMoney(vals...).String(),
				"currency":    string(asaas.BRL),
				"total_scope": scope,
			}
			if warn != "" {
				res["total_warning"] = warn
			}
			return res, nil
		},
	}
}

// toolListTransfers returns the default asaas_list_transfers tool.
func toolListTransfers(accounts *AccountRegistry) sdkmcp.Tool {
	return sdkmcp.Tool{
		Name:        "list_transfers",
		Description: "List transfers or inspect one transfer by transfer_id. Sums transfer amounts with exact BRL Money and never exposes walletId.",
		Group:       "finance",
		Default:     true,
		Permission:  sdkmcp.PermissionRead,
		InputSchema: json.RawMessage(`{
			"type":"object",
			"properties":{
				"account":{"type":"string"},
				"transfer_id":{"type":"string"},
				"date_created_from":{"type":"string","description":"YYYY-MM-DD"},
				"date_created_to":{"type":"string","description":"YYYY-MM-DD"},
				"type":{"type":"string"},
				"offset":{"type":"integer","minimum":0},
				"limit":{"type":"integer","minimum":1,"maximum":100}
			}
		}`),
		Annotations: sdkmcp.ReadOnlyAnnotations("List or inspect transfers"),
		Handler: func(ctx context.Context, call sdkmcp.ToolCall) (any, error) {
			acc, err := accounts.Resolve(call.Identity.Subject, call.Account)
			if err != nil {
				return nil, err
			}
			if id := argString(call.Arguments, "transfer_id"); id != "" {
				tr, _, gErr := acc.client.Transfers.Get(ctx, id)
				if gErr != nil {
					return nil, translateAsaasError(gErr)
				}
				return map[string]any{
					"account":     acc.Alias,
					"environment": string(acc.Environment),
					"transfer":    projectTransfer(tr),
				}, nil
			}
			opts := asaas.TransferListOptions{
				ListOptions: asaas.ListOptions{
					Offset: clampOffset(argInt(call.Arguments, "offset", 0)),
					Limit:  clampLimit(argInt(call.Arguments, "limit", 20)),
				},
				Type: argString(call.Arguments, "type"),
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "date_created_from", false); dErr != nil {
				return nil, dErr
			} else if ok {
				opts.DateCreatedFrom = d
			}
			if d, ok, dErr := parseDateArg(call.Arguments, "date_created_to", false); dErr != nil {
				return nil, dErr
			} else if ok {
				opts.DateCreatedTo = d
			}
			page, _, err := acc.client.Transfers.List(ctx, opts)
			if err != nil {
				return nil, translateAsaasError(err)
			}
			items := make([]map[string]any, 0, len(page.Data))
			vals := make([]asaas.Money, 0, len(page.Data))
			for _, tr := range page.Data {
				items = append(items, projectTransfer(tr))
				vals = append(vals, tr.Value)
			}
			scope, warn := pageSumMeta(page.Offset, page.HasMore)
			res := map[string]any{
				"account":     acc.Alias,
				"environment": string(acc.Environment),
				"items":       items,
				"total_count": page.TotalCount,
				"has_more":    page.HasMore,
				"page_total":  sumMoney(vals...).String(),
				"currency":    string(asaas.BRL),
				"total_scope": scope,
			}
			if warn != "" {
				res["total_warning"] = warn
			}
			return res, nil
		},
	}
}
