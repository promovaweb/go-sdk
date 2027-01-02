package hotmartmcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	sdkmcp "github.com/promovaweb/go-sdk/runtime/mcp"
	"github.com/promovaweb/go-sdk/runtime/mcp/accounts"
	"github.com/promovaweb/go-sdk/runtime/mcp/auth"
	"github.com/promovaweb/go-sdk/connectors/hotmart"
)

// TestSecurityHelpersAndErrorTranslation verifies timezone fallback, PII
// masking, date range boundaries, exact decimal sums, error translation, and
// list/batch parsers.
func TestSecurityHelpersAndErrorTranslation(t *testing.T) {
	t.Parallel()

	// loadSaoPauloLocation fallback when tzdata is absent.
	loc := loadSaoPauloLocation(func(string) (*time.Location, error) {
		return nil, errors.New("no tzdata")
	})
	if _, offset := time.Now().In(loc).Zone(); offset != -3*60*60 {
		t.Fatalf("expected UTC-3 fallback, got offset %d", offset)
	}

	// maskEmail branches.
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"not-an-email", "***"},
		{"@example.com", "***"},
		{"a@", "***"},
		{"a@example.com", "*@example.com"},
		{"maria@example.com", "m***@example.com"},
	} {
		if got := maskEmail(tc.in); got != tc.want {
			t.Errorf("maskEmail(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// maskPhone branches.
	for _, tc := range []struct{ in, want string }{
		{"", ""},
		{"---", ""},
		{"1234", "****"},
		{"11988887777", "*******7777"},
	} {
		if got := maskPhone(tc.in); got != tc.want {
			t.Errorf("maskPhone(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}

	// sanitizeIdentifier preserves full subscriber codes without truncating while stripping embedded control chars.
	longCode := "SUB_" + strings.Repeat("A", 80)
	if got := sanitizeIdentifier(longCode + "\x01\n\r\t" + "END"); got != longCode+"END" {
		t.Fatalf("sanitizeIdentifier truncated or kept control chars: got %q", got)
	}

	// formatEpochSP zero value.
	if got := formatEpochSP(hotmart.EpochMillis{}); got != "" {
		t.Fatalf("zero EpochMillis should format empty, got %q", got)
	}

	// defaultDateRangeSP error branches and partial date completion.
	fixedNow := func() time.Time { return time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC) }
	if _, _, _, _, err := defaultDateRangeSP(sdkmcp.ToolCall{Arguments: map[string]any{"start_date": "bad"}}, fixedNow, 30); err == nil {
		t.Fatal("expected error for invalid start_date")
	}
	if _, _, _, _, err := defaultDateRangeSP(sdkmcp.ToolCall{Arguments: map[string]any{"end_date": "bad"}}, fixedNow, 30); err == nil {
		t.Fatal("expected error for invalid end_date")
	}
	if _, _, _, _, err := defaultDateRangeSP(sdkmcp.ToolCall{Arguments: map[string]any{"start_date": "2027-02-01", "end_date": "2027-01-01"}}, fixedNow, 30); err == nil {
		t.Fatal("expected error when start_date > end_date")
	}
	if _, _, sLab, eLab, err := defaultDateRangeSP(sdkmcp.ToolCall{Arguments: map[string]any{"start_date": "2027-01-10"}}, fixedNow, 30); err != nil || sLab != "2027-01-10" || eLab != "2027-01-15" {
		t.Fatalf("partial start_date completion failed: s=%q e=%q err=%v", sLab, eLab, err)
	}
	if _, _, sLab, eLab, err := defaultDateRangeSP(sdkmcp.ToolCall{Arguments: map[string]any{"end_date": "2027-01-15"}}, fixedNow, 10); err != nil || sLab != "2027-01-06" || eLab != "2027-01-15" {
		t.Fatalf("partial end_date completion failed: s=%q e=%q err=%v", sLab, eLab, err)
	}

	// currencySum branches: zero, 0-decimal JPY, 3-decimal KWD, empty currency error, invalid decimal error.
	cs := newCurrencySum()
	cs.add(hotmart.Money{})
	cs.add(hotmart.Money{CurrencyCode: "JPY", Value: hotmart.Decimal("1000")})
	cs.add(hotmart.Money{CurrencyCode: "KWD", Value: hotmart.Decimal("10.5")})
	cs.add(hotmart.Money{CurrencyCode: "BRL", Value: hotmart.Decimal("19.90")})
	if res, err := cs.finish(map[string]any{}, "totals"); err != nil {
		t.Fatalf("valid sum finish failed: %v", err)
	} else if got := res["totals"].([]map[string]any); len(got) != 3 || got[0]["total"] != "19.90" || got[1]["total"] != "1000" || got[2]["total"] != "10.500" {
		t.Fatalf("unexpected multi-scale currency sum: %+v", got)
	}
	csEmptyCur := newCurrencySum()
	csEmptyCur.add(hotmart.Money{Value: hotmart.Decimal("10.50")})
	if _, err := csEmptyCur.finish(map[string]any{}, "totals"); err == nil {
		t.Fatal("empty currency code must return error")
	}
	csBadDec := newCurrencySum()
	csBadDec.add(hotmart.Money{CurrencyCode: "BRL", Value: hotmart.Decimal("not-a-number")})
	if _, err := csBadDec.finish(map[string]any{}, "totals"); err == nil {
		t.Fatal("unreadable monetary value must return error from finish")
	}

	// validateOptionalEnum branches.
	if err := validateOptionalEnum("", "payment_type", validPaymentTypes); err != nil {
		t.Fatalf("empty enum should pass: %v", err)
	}
	if err := validateOptionalEnum("INVALID", "payment_type", validPaymentTypes); err == nil {
		t.Fatal("unknown enum value must fail")
	}

	// parsePositiveDecimal branches.
	if _, err := parsePositiveDecimal(sdkmcp.ToolCall{Arguments: map[string]any{}}, "value"); err == nil {
		t.Fatal("missing value must error")
	}
	if _, err := parsePositiveDecimal(sdkmcp.ToolCall{Arguments: map[string]any{"value": "abc"}}, "value"); err == nil {
		t.Fatal("non-decimal value must error")
	}
	if _, err := parsePositiveDecimal(sdkmcp.ToolCall{Arguments: map[string]any{"value": "0"}}, "value"); err == nil {
		t.Fatal("zero value must error")
	}
	if _, err := parsePositiveDecimal(sdkmcp.ToolCall{Arguments: map[string]any{"value": "-5.00"}}, "value"); err == nil {
		t.Fatal("negative value must error")
	}

	// extractHotmartErrorDetails all branches.
	d1 := extractHotmartErrorDetails(&hotmart.APIError{
		Code:    "E1",
		Message: "bad field",
		Errors: []hotmart.ErrorItem{
			{Code: "F1", Description: "missing"},
			{Description: "extra"},
		},
	})
	if len(d1) != 3 {
		t.Fatalf("expected 3 details, got %v", d1)
	}
	if d2 := extractHotmartErrorDetails(&hotmart.APIError{Message: "only msg"}); len(d2) != 1 || d2[0] != "only msg" {
		t.Fatalf("unexpected msg-only detail: %v", d2)
	}
	if d3 := extractHotmartErrorDetails(&hotmart.APIError{Code: "ONLY_CODE"}); len(d3) != 1 || d3[0] != "ONLY_CODE" {
		t.Fatalf("unexpected code-only detail: %v", d3)
	}

	// translateReadError and translateWriteError branches.
	if err := translateReadError(nil); err != nil {
		t.Fatalf("translateReadError(nil) = %v", err)
	}
	var te *sdkmcp.ToolError
	if err := translateReadError(&hotmart.APIError{StatusCode: 403, Message: "forbidden"}); !errors.As(err, &te) || te.Code != sdkmcp.CodeUpstreamForbidden {
		t.Fatalf("expected upstream_forbidden on read 403 APIError, got %v", err)
	}
	plainErr := errors.New("network down")
	if err := translateReadError(plainErr); !errors.Is(err, plainErr) {
		t.Fatalf("expected plain error passthrough, got %v", err)
	}
	if err := translateWriteError(nil, "check"); err != nil {
		t.Fatalf("translateWriteError(nil) = %v", err)
	}
	if err := translateWriteError(plainErr, "check"); !errors.As(err, &te) || te.Code != sdkmcp.CodeUncertainOutcome {
		t.Fatalf("expected uncertain_outcome on network write error, got %v", err)
	}

	// clampMaxResults branches.
	if clampMaxResults(0) != 20 || clampMaxResults(50) != 50 || clampMaxResults(500) != 100 {
		t.Fatal("clampMaxResults bounds failed")
	}

	// parseRecurrencies branches.
	if _, err := parseRecurrencies(sdkmcp.ToolCall{Arguments: map[string]any{}}); err == nil {
		t.Fatal("missing int list must error")
	}
	if got, err := parseRecurrencies(sdkmcp.ToolCall{Arguments: map[string]any{"recurrencies": []int{1, 2}}}); err != nil || len(got) != 2 {
		t.Fatalf("[]int should succeed: %v %v", got, err)
	}
	if _, err := parseRecurrencies(sdkmcp.ToolCall{Arguments: map[string]any{"recurrencies": []any{"bad"}}}); err == nil {
		t.Fatal("non-int element must error")
	}
	if _, err := parseRecurrencies(sdkmcp.ToolCall{Arguments: map[string]any{"recurrencies": []any{0}}}); err == nil {
		t.Fatal("non-positive element must error")
	}
	if _, err := parseRecurrencies(sdkmcp.ToolCall{Arguments: map[string]any{"recurrencies": "wrong"}}); err == nil {
		t.Fatal("non-slice must error")
	}
	if _, err := parseRecurrencies(sdkmcp.ToolCall{Arguments: map[string]any{"recurrencies": []int{}}}); err == nil {
		t.Fatal("empty slice must error")
	}

	// parseSubscriberBatch branches.
	if _, err := parseSubscriberBatch(sdkmcp.ToolCall{Arguments: map[string]any{"subscriber_codes": 123}}); err == nil {
		t.Fatal("wrong type must error")
	}
	if _, err := parseSubscriberBatch(sdkmcp.ToolCall{Arguments: map[string]any{"subscriber_codes": []string{}}}); err == nil {
		t.Fatal("empty batch must error")
	}
	tooMany := make([]string, maxBatchSubscriptions+1)
	for i := range tooMany {
		tooMany[i] = fmt.Sprintf("SUB%d", i)
	}
	if _, err := parseSubscriberBatch(sdkmcp.ToolCall{Arguments: map[string]any{"subscriber_codes": tooMany}}); err == nil {
		t.Fatal("batch above maxBatchSubscriptions must error")
	}
	if _, err := parseSubscriberBatch(sdkmcp.ToolCall{Arguments: map[string]any{"subscriber_codes": []string{"SUB1", "SUB1"}}}); err == nil {
		t.Fatal("duplicate element in batch must error")
	}
}

// TestBuildHotmartClientEdgeCases covers OAuth2 config errors and HTTPClient option.
func TestBuildHotmartClientEdgeCases(t *testing.T) {
	t.Parallel()

	reg := NewAccountRegistry(nil, WithProduction(), WithCustomHosts())
	if err := reg.Register("u1", Account{
		Alias:        "bad-oauth",
		Environment:  hotmart.Sandbox,
		ClientID:     "cid",
		ClientSecret: hotmart.NewSecret("sec"),
		TokenURL:     "://bad-url",
	}); err == nil {
		t.Fatal("invalid TokenURL should fail")
	}
	if err := reg.Register("u1", Account{
		Alias:        "bad-oauth-http-nonlocal",
		Environment:  hotmart.Sandbox,
		ClientID:     "cid",
		ClientSecret: hotmart.NewSecret("sec"),
		TokenURL:     "http://example.com/token",
	}); err == nil {
		t.Fatal("non-loopback http TokenURL should fail validateHotmartURL")
	}
	if err := reg.Register("u1", Account{
		Alias:        "ok-custom-https",
		Environment:  hotmart.Sandbox,
		ClientID:     "cid",
		ClientSecret: hotmart.NewSecret("sec"),
		TokenURL:     "https://proxy.example.com/token",
		BaseURL:      "https://proxy.example.com",
	}); err != nil {
		t.Fatalf("https custom host with WithCustomHosts should succeed: %v", err)
	}
	if err := reg.Register("u1", Account{
		Alias:        "bad-oauth-client-creds",
		Environment:  hotmart.Sandbox,
		ClientID:     "cid",
		ClientSecret: hotmart.NewSecret("sec"),
		TokenURL:     "https://proxy.example.com/token?a=1",
		Basic:        hotmart.NewSecret("not-used"),
	}); err != nil {
		_ = err
	}
	if err := reg.Register("u1", Account{
		Alias:       "custom-http",
		Environment: hotmart.Sandbox,
		AccessToken: hotmart.NewSecret("tok"),
		HTTPClient:  &http.Client{Timeout: time.Second},
	}); err != nil {
		t.Fatalf("valid HTTPClient account failed: %v", err)
	}
	// Direct buildHotmartClient error paths (invalid environment & invalid base URL scheme).
	if _, err := buildHotmartClient(accounts.Entry[accountConfig]{
		Alias:       "bad-env",
		Environment: "staging",
		Config:      accountConfig{AccessToken: hotmart.NewSecret("tok")},
	}); err == nil {
		t.Fatal("invalid environment should fail buildHotmartClient")
	}
	if _, err := buildHotmartClient(accounts.Entry[accountConfig]{
		Alias:       "bad-scheme",
		Environment: string(hotmart.Sandbox),
		Config: accountConfig{
			AccessToken:      hotmart.NewSecret("tok"),
			BaseURL:          "ftp://example.com",
			AllowCustomHosts: true,
		},
	}); err == nil {
		t.Fatal("non-http base URL scheme should fail validateHotmartURL")
	}
	if _, err := buildHotmartClient(accounts.Entry[accountConfig]{
		Alias:       "bad-client-url",
		Environment: string(hotmart.Sandbox),
		Config: accountConfig{
			AccessToken:      hotmart.NewSecret("tok"),
			BaseURL:          "http://127.0.0.1:1/path?query=1",
			AllowCustomHosts: true,
		},
	}); err != nil {
		// Ensures hotmart.NewClient error path is exercised if rejected.
		_ = err
	}
}

// TestAllToolsArgumentAndUpstreamErrors systematically exercises every tool's
// Resolve error, parameter validation errors, and upstream API error branches
// across both Handler and Preview, plus edge cases like pagination caps,
// missing targets, and disallowed states.
func TestAllToolsArgumentAndUpstreamErrors(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// 1. Failing upstream server (HTTP 500 for everything).
	failTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"error":"server_error","error_description":"upstream failed"}`))
	}))
	defer failTS.Close()

	// 2. Edge-case server: empty results, disallowed statuses, >10 pages, unreadable decimals.
	edgeMode := "empty"
	edgeTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "many_pages":
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":"BRL"}}],"page_info":{"next_page_token":"next"}}`))
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "fail_refunded":
			if r.URL.Query().Get("transaction_status") == "REFUNDED" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"err"}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "fail_partially_refunded":
			if r.URL.Query().Get("transaction_status") == "PARTIALLY_REFUNDED" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"err"}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "empty_cur_partially_refunded":
			if r.URL.Query().Get("transaction_status") == "PARTIALLY_REFUNDED" {
				_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":""}}],"page_info":{}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "fail_chargeback":
			if r.URL.Query().Get("transaction_status") == "CHARGEBACK" {
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"err"}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "empty_cur_refunded":
			if r.URL.Query().Get("transaction_status") == "REFUNDED" {
				_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":""}}],"page_info":{}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "empty_cur_chargeback":
			if r.URL.Query().Get("transaction_status") == "CHARGEBACK" {
				_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":""}}],"page_info":{}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":10.00,"currency_code":"BRL"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/summary" && edgeMode == "bad_money":
			_, _ = w.Write([]byte(`{"items":[{"total_items":1,"total_value":{"value":"NaN","currency_code":"BRL"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/subscriptions/summary" && edgeMode == "sub_many_pages":
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"S1","subscription_id":1,"status":"ACTIVE","product_name":"P","subscriber":{"name":"A","email":"a@b.com"}},{"subscriber_code":"S2","subscription_id":2,"status":"","product_name":"P","subscriber":{"name":"B","email":"b@b.com"}}],"page_info":{"next_page_token":"p2"}}`))
		case r.URL.Path == "/payments/api/v1/subscriptions" && edgeMode == "sub_paged_id":
			if r.URL.Query().Get("page_token") == "" {
				_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"S1","subscription_id":1,"status":"ACTIVE","plan":{"name":"M"},"subscriber":{"name":"A"}}],"page_info":{"next_page_token":"p2"}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"S9","subscription_id":999,"status":"CANCELLED_BY_SELLER","plan":{"name":"M"},"subscriber":{"name":"B"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/history" && edgeMode == "waiting_payment":
			_, _ = w.Write([]byte(`{"items":[{"product":{"id":101,"name":"P"},"buyer":{"name":"B"},"purchase":{"transaction":"HP_WAIT","status":"WAITING_PAYMENT","price":{"value":10.00,"currency_code":"BRL"}}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/history" && edgeMode == "approved_sale":
			_, _ = w.Write([]byte(`{"items":[{"product":{"id":101,"name":"P"},"buyer":{"name":"B"},"purchase":{"transaction":"HP_OK","status":"APPROVED","price":{"value":10.00,"currency_code":"BRL"}}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/subscriptions" && edgeMode == "cancelled_zero_price":
			subCode := r.URL.Query().Get("subscriber_code")
			if subCode == "SUB_WITH_PRICE" {
				_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"SUB_WITH_PRICE","subscription_id":500,"status":"CANCELLED_BY_SELLER","price":{"value":99.00,"currency_code":"BRL"},"plan":{"name":"M"},"subscriber":{"name":"A"}}],"page_info":{}}`))
				return
			}
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":` + `"` + subCode + `"` + `,"subscription_id":501,"status":"CANCELLED_BY_SELLER","plan":{"name":"M"},"subscriber":{"name":"B"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/subscriptions" && edgeMode == "cancelled_no_currency":
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"SUB1","subscription_id":500,"status":"CANCELLED_BY_SELLER","price":{"value":99.00,"currency_code":""},"plan":{"name":"M"},"subscriber":{"name":"B"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/commissions" && edgeMode == "has_more":
			_, _ = w.Write([]byte(`{"items":[{"transaction":"HP1","product":{"id":1,"name":"P"},"commissions":[{"source":"PRODUCER","commission":{"value":10.00,"currency_code":"BRL"},"user":{"name":"U"}}]}],"page_info":{"next_page_token":"p2"}}`))
		case r.URL.Path == "/payments/api/v1/sales/commissions" && edgeMode == "bad_money":
			_, _ = w.Write([]byte(`{"items":[{"transaction":"HP1","product":{"id":1,"name":"P"},"commissions":[{"source":"PRODUCER","commission":{"value":"NaN","currency_code":"BRL"},"user":{"name":"U"}}]}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/sales/history" && edgeMode == "refunded":
			_, _ = w.Write([]byte(`{"items":[{"product":{"id":101,"name":"P"},"buyer":{"name":"B"},"purchase":{"transaction":"HP1","status":"REFUNDED","price":{"value":10.00,"currency_code":"BRL"}}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/subscriptions" && edgeMode == "cancelled":
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"SUB1","status":"CANCELLED_BY_SELLER","plan":{"name":"M"},"subscriber":{"name":"B"}}],"page_info":{}}`))
		case r.URL.Path == "/payments/api/v1/subscriptions" && edgeMode == "active":
			_, _ = w.Write([]byte(`{"items":[{"subscriber_code":"SUB1","status":"ACTIVE","plan":{"name":"M"},"subscriber":{"name":"B"}}],"page_info":{}}`))
		default:
			_, _ = w.Write([]byte(`{"items":[],"page_info":{}}`))
		}
	}))
	defer edgeTS.Close()

	reg := NewAccountRegistry(WithCustomHosts())
	_ = reg.Register("u1", Account{Alias: "fail", Environment: hotmart.Sandbox, AccessToken: hotmart.NewSecret("t"), BaseURL: failTS.URL})
	_ = reg.Register("u1", Account{Alias: "edge", Environment: hotmart.Sandbox, AccessToken: hotmart.NewSecret("t"), BaseURL: edgeTS.URL})

	mod := Module(reg, WithMoney(), WithSubscriptionCancel(), WithClock(func() time.Time {
		return time.Date(2027, 1, 15, 12, 0, 0, 0, time.UTC)
	}))

	// Valid baseline arguments per tool so we can corrupt one property at a time
	// and also hit the upstream API error path cleanly.
	validArgs := map[string]map[string]any{
		"list_accounts":                  {},
		"get_profile":                    {},
		"sales_summary":                  {"start_date": "2027-01-01", "end_date": "2027-01-15", "transaction_status": "APPROVED"},
		"list_sales":                     {"start_date": "2027-01-01", "end_date": "2027-01-15"},
		"get_sale_details":               {"transaction": "HP100"},
		"list_commissions":               {"start_date": "2027-01-01", "end_date": "2027-01-15", "transaction_status": "APPROVED"},
		"list_subscriptions":             {"start_date": "2027-01-01", "end_date": "2027-01-15"},
		"subscription_summary":           {},
		"get_subscription_purchases":     {"subscriber_code": "SUB1"},
		"list_products":                  {},
		"list_coupons":                   {"product_id": 101},
		"list_club_users":                {"subdomain": "escola"},
		"get_student_progress":           {"subdomain": "escola", "user_id": "u1"},
		"list_sale_users":                {"start_date": "2027-01-01", "end_date": "2027-01-15"},
		"list_sale_price_details":        {"start_date": "2027-01-01", "end_date": "2027-01-15"},
		"list_subscription_transactions": {},
		"list_switch_plans":              {"product_id": 101, "subscriber_code": "SUB1"},
		"change_subscription_due_day":    {"subscriber_code": "SUB1", "due_day": 15},
		"switch_subscription_plan":       {"subscriber_code": "SUB1", "offer_key": "of1"},
		"list_product_offers":            {"ucode": "p1"},
		"list_product_plans":             {"ucode": "p1"},
		"update_product_email_config":    {"product_id": 101, "block_transactional_emails": true},
		"create_coupon":                  {"product_id": 101, "code": "P20", "discount": "0.20", "start_date": "2027-01-01", "end_date": "2027-01-31", "affiliate": "a1", "offer_ids": []any{"of1"}},
		"delete_coupon":                  {"coupon_id": 90},
		"list_payment_links":             {},
		"create_payment_link":            {"name": "M", "description": "D", "value": "197.00", "currency": "BRL", "payment_types": []any{"PIX"}, "max_installments": 6},
		"create_payment_link_offer":      {"payment_link_ucode": "pl1", "name": "O", "description": "D", "value": "99.00", "currency": "BRL"},
		"create_payment_link_plan":       {"payment_link_ucode": "pl1", "name": "P", "periodicity": "MONTHLY", "value": "99.00", "currency": "BRL", "trial_period": 7},
		"list_club_modules":              {"subdomain": "escola", "is_extra": false},
		"list_club_pages":                {"subdomain": "escola", "module_id": "m1", "product_id": 101},
		"get_event_info":                 {"event_id": 77},
		"list_event_participants":        {"event_id": 77},
		"refund_sale":                    {"transaction_code": "HP100"},
		"generate_billet":                {"transaction": "HP100", "due_date": "2027-02-10"},
		"negotiate_installments":         {"subscription_id": 500, "recurrencies": []any{2, 3}, "payment_type": "PIX", "discount_type": "PERCENTAGE", "discount_value": "10.00"},
		"reactivate_subscription":        {"subscriber_code": "SUB1", "charge": true},
		"reactivate_subscriptions_batch": {"subscriber_codes": []any{"SUB1"}, "charge": false},
		"cancel_subscription":            {"subscriber_code": "SUB1", "send_mail": true},
		"cancel_subscriptions_batch":     {"subscriber_codes": []any{"SUB1"}, "send_mail": false},
	}

	toolMap := make(map[string]sdkmcp.Tool, len(mod.Tools))
	for _, tool := range mod.Tools {
		toolMap[tool.Name] = tool
	}

	cloneArgs := func(src map[string]any) map[string]any {
		dst := make(map[string]any, len(src))
		for k, v := range src {
			dst[k] = v
		}
		return dst
	}

	for _, tool := range mod.Tools {
		base, ok := validArgs[tool.Name]
		if !ok {
			t.Fatalf("missing validArgs entry for %q", tool.Name)
		}

		// A. Unknown account -> Resolve error in Handler and Preview.
		if tool.Name != "list_accounts" {
			badAccCall := sdkmcp.ToolCall{
				Identity:  auth.Identity{Subject: "u1"},
				Account:   "missing",
				Arguments: cloneArgs(base),
			}
			if _, err := tool.Handler(ctx, badAccCall); err == nil {
				t.Errorf("%s Handler should fail on unknown account", tool.Name)
			}
			if tool.Preview != nil {
				if _, err := tool.Preview(ctx, badAccCall); err == nil {
					t.Errorf("%s Preview should fail on unknown account", tool.Name)
				}
			}
		}

		// B. Corrupt each InputSchema property one by one to hit every type-parse error branch.
		var schema struct {
			Properties map[string]struct {
				Type string   `json:"type"`
				Enum []string `json:"enum"`
			} `json:"properties"`
		}
		if err := json.Unmarshal(tool.InputSchema, &schema); err != nil {
			t.Fatalf("unmarshal schema %s: %v", tool.Name, err)
		}
		for prop, def := range schema.Properties {
			if prop == "account" {
				continue
			}
			corrupted := cloneArgs(base)
			switch def.Type {
			case "array":
				corrupted[prop] = 12345
			default:
				corrupted[prop] = []any{"wrong-type"}
			}
			call := sdkmcp.ToolCall{
				Identity:  auth.Identity{Subject: "u1"},
				Account:   "fail",
				Arguments: corrupted,
			}
			_, _ = tool.Handler(ctx, call)
			if tool.Preview != nil {
				_, _ = tool.Preview(ctx, call)
			}
			if len(def.Enum) > 0 {
				badEnum := cloneArgs(base)
				badEnum[prop] = "NOT_A_VALID_ENUM"
				eCall := sdkmcp.ToolCall{
					Identity:  auth.Identity{Subject: "u1"},
					Account:   "fail",
					Arguments: badEnum,
				}
				_, _ = tool.Handler(ctx, eCall)
				if tool.Preview != nil {
					_, _ = tool.Preview(ctx, eCall)
				}
			}
		}

		// C. Valid arguments against HTTP 500 server -> hits upstream API error in Handler & Preview.
		if tool.Name != "list_accounts" {
			failCall := sdkmcp.ToolCall{
				Identity:  auth.Identity{Subject: "u1"},
				Account:   "fail",
				Arguments: cloneArgs(base),
			}
			if _, err := tool.Handler(ctx, failCall); err == nil {
				t.Errorf("%s Handler should fail on HTTP 500", tool.Name)
			}
			if tool.Preview != nil {
				_, _ = tool.Preview(ctx, failCall)
			}
		}
	}

	// D. Targeted edge-case branches across specific tools.
	callEdge := func(name string, args map[string]any) (any, error) {
		return toolMap[name].Handler(ctx, sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "u1"},
			Account:   "edge",
			Arguments: args,
		})
	}
	previewEdge := func(name string, args map[string]any) (sdkmcp.Preview, error) {
		return toolMap[name].Preview(ctx, sdkmcp.ToolCall{
			Identity:  auth.Identity{Subject: "u1"},
			Account:   "edge",
			Arguments: args,
		})
	}

	// sales_summary >10 pages notice (with explicit status) & unreadable money.
	edgeMode = "many_pages"
	out, err := callEdge("sales_summary", map[string]any{"transaction_status": "APPROVED"})
	if err != nil {
		t.Fatalf("sales_summary many_pages: %v", err)
	}
	if m := out.(map[string]any); m["complete"] != false || m["notice"] == nil || len(m["included_statuses"].([]string)) != 1 || m["included_statuses"].([]string)[0] != "APPROVED" {
		t.Fatalf("expected incomplete notice, got %+v", m)
	}
	edgeMode = "bad_money"
	if _, badErr := callEdge("sales_summary", map[string]any{}); badErr == nil {
		t.Fatal("sales_summary must fail on unreadable money")
	}

	// list_commissions has_more notice (with explicit status) & unreadable money.
	edgeMode = "has_more"
	out, err = callEdge("list_commissions", map[string]any{"transaction_status": "APPROVED"})
	if err != nil {
		t.Fatalf("list_commissions has_more: %v", err)
	}
	if m := out.(map[string]any); m["complete"] != false || m["notice"] == nil || len(m["included_statuses"].([]string)) != 1 || m["included_statuses"].([]string)[0] != "APPROVED" {
		t.Fatalf("expected incomplete notice on list_commissions, got %+v", m)
	}
	edgeMode = "bad_money"
	if _, badErr := callEdge("list_commissions", map[string]any{}); badErr == nil {
		t.Fatal("list_commissions must fail on unreadable money")
	}

	// sales_summary without status filter: pagination cap, separate refunded/chargeback errors & empty currency.
	edgeMode = "many_pages"
	outDefault, errDefault := callEdge("sales_summary", map[string]any{})
	if errDefault != nil {
		t.Fatalf("sales_summary default many_pages: %v", errDefault)
	}
	if m := outDefault.(map[string]any); m["complete"] != false || m["notice"] == nil || m["refunded"] == nil || m["partially_refunded"] == nil || m["chargeback"] == nil {
		t.Fatalf("expected separated refunded/partially_refunded/chargeback and incomplete notice, got %+v", m)
	}
	for _, mode := range []string{"fail_refunded", "fail_partially_refunded", "fail_chargeback", "empty_cur_refunded", "empty_cur_partially_refunded", "empty_cur_chargeback"} {
		edgeMode = mode
		if _, modeErr := callEdge("sales_summary", map[string]any{}); modeErr == nil {
			t.Fatalf("sales_summary mode %s must fail", mode)
		}
	}

	// subscription_summary counting by status across >10 pages with unspecified status fallback.
	edgeMode = "sub_many_pages"
	outSub, errSub := callEdge("subscription_summary", map[string]any{})
	if errSub != nil {
		t.Fatalf("subscription_summary many_pages: %v", errSub)
	}
	if m := outSub.(map[string]any); m["complete"] != false || m["notice"] == nil || m["unspecified_notice"] == nil || m["counts_by_status"].(map[string]int)["ACTIVE"] != 10 || m["counts_by_status"].(map[string]int)["unspecified"] != 10 {
		t.Fatalf("unexpected subscription_summary counts: %+v", m)
	}

	// lookupSubscriptionByID via negotiate_installments: paged lookup hitting cancelled subscription + not found.
	edgeMode = "sub_paged_id"
	if _, negErr := previewEdge("negotiate_installments", map[string]any{
		"subscription_id": 999,
		"recurrencies":    []any{2},
		"payment_type":    "PIX",
	}); negErr == nil {
		t.Fatal("negotiate_installments on cancelled subscription must fail preview")
	}
	if _, negErr := previewEdge("negotiate_installments", map[string]any{
		"subscription_id": 77777,
		"recurrencies":    []any{2},
		"payment_type":    "PIX",
	}); negErr == nil {
		t.Fatal("negotiate_installments on missing subscription must fail preview")
	}

	// list_sales & list_commissions: transaction filter without status sets matched_by_transaction; explicit status sets [status].
	edgeMode = "empty"
	if res, lErr := callEdge("list_sales", map[string]any{"transaction": "HP1"}); lErr != nil || res.(map[string]any)["included_statuses"] != "matched_by_transaction" {
		t.Fatalf("list_sales by transaction should set matched_by_transaction, got %v %v", res, lErr)
	}
	if res, lErr := callEdge("list_sales", map[string]any{"transaction_status": "REFUNDED"}); lErr != nil || res.(map[string]any)["included_statuses"].([]string)[0] != "REFUNDED" {
		t.Fatalf("list_sales by transaction_status should echo status, got %v %v", res, lErr)
	}
	if res, lErr := callEdge("list_commissions", map[string]any{"transaction": "HP1"}); lErr != nil || res.(map[string]any)["included_statuses"] != "matched_by_transaction" {
		t.Fatalf("list_commissions by transaction should set matched_by_transaction, got %v %v", res, lErr)
	}

	// Strict status allowlists: refund_sale refuses WAITING_PAYMENT; generate_billet refuses APPROVED.
	edgeMode = "waiting_payment"
	if _, wErr := previewEdge("refund_sale", map[string]any{"transaction_code": "HP_WAIT"}); wErr == nil {
		t.Fatal("refund_sale must refuse WAITING_PAYMENT sale")
	}
	edgeMode = "approved_sale"
	if _, bErr := previewEdge("generate_billet", map[string]any{"transaction": "HP_OK"}); bErr == nil {
		t.Fatal("generate_billet must refuse APPROVED sale")
	}

	// reactivate_subscription and batch with charge=true when Hotmart does not report price.
	edgeMode = "cancelled_zero_price"
	if prev, rErr := previewEdge("reactivate_subscription", map[string]any{"subscriber_code": "SUB_NOPRICE", "charge": true}); rErr != nil || !strings.Contains(prev.Summary, "not provided by Hotmart API") {
		t.Fatalf("reactivate_subscription with zero price should warn in preview, got %+v %v", prev, rErr)
	}
	if prev, rErr := previewEdge("reactivate_subscriptions_batch", map[string]any{"subscriber_codes": []any{"SUB_NOPRICE"}, "charge": true}); rErr != nil || !strings.Contains(prev.Summary, "Total immediate charge: not provided by Hotmart API") {
		t.Fatalf("batch reactivate all zero prices should warn in preview, got %+v %v", prev, rErr)
	}
	if prev, rErr := previewEdge("reactivate_subscriptions_batch", map[string]any{"subscriber_codes": []any{"SUB_WITH_PRICE", "SUB_NOPRICE"}, "charge": true}); rErr != nil || !strings.Contains(prev.Summary, "1 subscriber(s) had no price reported") {
		t.Fatalf("batch reactivate mixed prices should report total + missing count, got %+v %v", prev, rErr)
	}

	// reactivate_subscriptions_batch with charge=true and missing currency on subscription price.
	edgeMode = "cancelled_no_currency"
	if _, reactErr := previewEdge("reactivate_subscriptions_batch", map[string]any{
		"subscriber_codes": []any{"SUB1"},
		"charge":           true,
	}); reactErr == nil {
		t.Fatal("reactivate_subscriptions_batch with charge=true and empty currency must fail preview")
	}

	// negotiate_installments with invalid discount_value decimal in Handler.
	if _, err := callEdge("negotiate_installments", map[string]any{
		"subscription_id": 500,
		"recurrencies":    []any{2},
		"payment_type":    "PIX",
		"discount_type":   "PERCENTAGE",
		"discount_value":  "not-a-decimal",
	}); err == nil {
		t.Fatal("negotiate_installments with invalid discount_value must fail")
	}

	// get_sale_details not found.
	edgeMode = "empty"
	if _, err := callEdge("get_sale_details", map[string]any{"transaction": "MISSING"}); err == nil {
		t.Fatal("get_sale_details missing should return not_found")
	}

	// list_club_pages v1 failing on 500 + v2 product_id <= 0.
	if _, err := toolMap["list_club_pages"].Handler(ctx, sdkmcp.ToolCall{
		Identity:  auth.Identity{Subject: "u1"},
		Account:   "fail",
		Arguments: map[string]any{"subdomain": "e", "module_id": "m", "api_version": "v1"},
	}); err == nil {
		t.Fatal("list_club_pages v1 should fail on HTTP 500")
	}
	if _, err := callEdge("list_club_pages", map[string]any{"subdomain": "e", "module_id": "m", "product_id": 0}); err == nil {
		t.Fatal("list_club_pages v2 with product_id=0 should fail")
	}

	// change_subscription_due_day out-of-range in Preview and Handler.
	if _, err := previewEdge("change_subscription_due_day", map[string]any{"subscriber_code": "SUB1", "due_day": 0}); err == nil {
		t.Fatal("due_day=0 preview must fail")
	}
	if _, err := callEdge("change_subscription_due_day", map[string]any{"subscriber_code": "SUB1", "due_day": 32}); err == nil {
		t.Fatal("due_day=32 handler must fail")
	}

	// Preview target-not-found and disallowed-state refusals.
	edgeMode = "empty"
	if _, err := previewEdge("update_product_email_config", map[string]any{"product_id": 999, "block_transactional_emails": true}); err == nil {
		t.Fatal("missing product preview must fail")
	}
	if _, err := previewEdge("refund_sale", map[string]any{"transaction_code": "MISSING"}); err == nil {
		t.Fatal("missing sale preview must fail")
	}
	if _, err := previewEdge("cancel_subscription", map[string]any{"subscriber_code": "MISSING", "send_mail": true}); err == nil {
		t.Fatal("missing subscription preview must fail")
	}

	edgeMode = "refunded"
	if _, err := previewEdge("refund_sale", map[string]any{"transaction_code": "HP1"}); err == nil || !strings.Contains(err.Error(), "REFUNDED") {
		t.Fatalf("refunding already-refunded sale must be refused in preview, got %v", err)
	}
	edgeMode = "cancelled"
	if _, err := previewEdge("cancel_subscription", map[string]any{"subscriber_code": "SUB1", "send_mail": true}); err == nil {
		t.Fatal("cancelling already-cancelled subscription must be refused in preview")
	}
	if _, err := previewEdge("cancel_subscriptions_batch", map[string]any{"subscriber_codes": []any{"SUB1"}, "send_mail": true}); err == nil {
		t.Fatal("batch cancelling already-cancelled subscription must be refused in preview")
	}
	edgeMode = "active"
	if _, err := previewEdge("reactivate_subscription", map[string]any{"subscriber_code": "SUB1", "charge": true}); err == nil {
		t.Fatal("reactivating already-active subscription must be refused in preview")
	}
	if _, err := previewEdge("reactivate_subscriptions_batch", map[string]any{"subscriber_codes": []any{"SUB1"}, "charge": true}); err == nil {
		t.Fatal("batch reactivating already-active subscription must be refused in preview")
	}
}
