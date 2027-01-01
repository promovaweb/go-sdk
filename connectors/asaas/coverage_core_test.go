package asaas

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestMoneyBehavioralCoverage exercises edge cases in [Money] and [MoneyText]
// parsing, arithmetic, comparison, allocation, and JSON/text codecs.
func TestMoneyBehavioralCoverage(t *testing.T) {
	t.Parallel()

	if _, err := NewMoney(100, Currency("XXX")); !errors.Is(err, ErrUnknownCurrency) {
		t.Fatalf("NewMoney(unknown) = %v, want ErrUnknownCurrency", err)
	}
	zeroBRL, initErr := NewMoney(0, BRL)
	if initErr != nil || !zeroBRL.IsZero() {
		t.Fatalf("zeroBRL = (%v, %v), want zero", zeroBRL, initErr)
	}
	negJPY, initErr := NewMoney(-50, JPY)
	if initErr != nil || negJPY.String() != "-50" {
		t.Fatalf("negJPY.String() = %q, err = %v", negJPY.String(), initErr)
	}

	invalidAmounts := []string{"", "1e", "1e2e3", "1.2.3", ".", "12a", "1e999", "1e1001"}
	for _, raw := range invalidAmounts {
		if _, parseErr := ParseMoney(raw, BRL); parseErr == nil {
			t.Errorf("ParseMoney(%q) = nil, want error", raw)
		}
	}

	brl10, _ := NewMoney(1000, BRL)
	usd10, _ := NewMoney(1000, USD)
	if _, subErr := brl10.Sub(usd10); !errors.Is(subErr, ErrCurrencyMismatch) {
		t.Errorf("Sub(currency mismatch) = %v, want ErrCurrencyMismatch", subErr)
	}
	minBRL, _ := NewMoney(math.MinInt64, BRL)
	if _, subErr := minBRL.Sub(brl10); !errors.Is(subErr, ErrOverflow) {
		t.Errorf("Sub(overflow) = %v, want ErrOverflow", subErr)
	}
	badMoney := Money{currency: Currency("XXX")}
	if _, err := badMoney.Neg(); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("Neg(invalid currency) = %v, want ErrUnknownCurrency", err)
	}
	if _, err := brl10.Compare(usd10); !errors.Is(err, ErrCurrencyMismatch) {
		t.Errorf("Compare(currency mismatch) = %v, want ErrCurrencyMismatch", err)
	}
	brl20, _ := NewMoney(2000, BRL)
	if cmp, err := brl10.Compare(brl20); err != nil || cmp != -1 {
		t.Errorf("Compare(10, 20) = (%d, %v), want (-1, nil)", cmp, err)
	}
	if cmp, err := brl10.Compare(brl10); err != nil || cmp != 0 {
		t.Errorf("Compare(10, 10) = (%d, %v), want (0, nil)", cmp, err)
	}
	if err := badMoney.checkCompatible(brl10); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("checkCompatible(invalid) = %v, want ErrUnknownCurrency", err)
	}
	if _, err := badMoney.Split(2); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("Split(invalid currency) = %v, want ErrUnknownCurrency", err)
	}
	neg10, _ := NewMoney(-100, BRL)
	parts, splitErr := neg10.Split(3)
	if splitErr != nil || len(parts) != 3 || parts[0].Minor() != -34 || parts[1].Minor() != -33 || parts[2].Minor() != -33 {
		t.Errorf("Split(-100, 3) = (%v, %v), want [-34, -33, -33]", parts, splitErr)
	}
	if _, err := badMoney.MarshalJSON(); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("MarshalJSON(invalid currency) = %v, want ErrUnknownCurrency", err)
	}
	if _, err := badMoney.MarshalText(); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("MarshalText(invalid currency) = %v, want ErrUnknownCurrency", err)
	}

	var m Money
	if err := m.unmarshalJSON([]byte(`12.34`), Currency("XXX")); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("unmarshalJSON(unknown currency) = %v, want ErrUnknownCurrency", err)
	}
	if err := m.unmarshalJSON([]byte(`true`), BRL); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("unmarshalJSON(bool) = %v, want ErrInvalidAmount", err)
	}
	if err := m.unmarshalJSON([]byte(`{"amount":12.34,"currency":"BRL"}`), BRL); err != nil || m.Minor() != 1234 {
		t.Errorf("unmarshalJSON(object) = (%v, %v), want 1234", m, err)
	}
	if err := m.unmarshalJSON([]byte(`{"currency":"BRL"}`), BRL); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("unmarshalJSON(object missing amount) = %v, want ErrInvalidAmount", err)
	}
	if err := m.unmarshalJSON([]byte(`{bad`), BRL); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("unmarshalJSON(malformed object) = %v, want ErrInvalidAmount", err)
	}
	if err := m.unmarshalJSON([]byte(`{"amount":true,"currency":"BRL"}`), BRL); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("unmarshalJSON(object invalid amount) = %v, want ErrInvalidAmount", err)
	}
	if err := m.unmarshalJSON([]byte(`{"amount":"1.00","currency":"XXX"}`), BRL); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("unmarshalJSON(object unknown currency) = %v, want ErrUnknownCurrency", err)
	}
	if err := m.unmarshalJSON([]byte(`"bad\`), BRL); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("unmarshalJSON(broken string) = %v, want ErrInvalidAmount", err)
	}
	if err := m.unmarshalJSON([]byte(`1.000000001e2`), BRL); err != nil || m.Minor() != 10000 {
		t.Errorf("unmarshalJSON(scientific float noise) = (%v, %v), want 10000", m, err)
	}
	if err := m.unmarshalJSON([]byte(`0.000000000`), BRL); err != nil || m.Minor() != 0 {
		t.Errorf("unmarshalJSON(zero float) = (%v, %v), want 0", m, err)
	}
	if _, ok := roundDecimalNoise("1e9999", 2); ok {
		t.Errorf("roundDecimalNoise(huge exponent) = true, want false")
	}
	if _, ok := roundDecimalNoise("12a.34", 2); ok {
		t.Errorf("roundDecimalNoise(non-digits) = true, want false")
	}
	if _, ok := roundDecimalNoise("0.0000000", 2); !ok {
		t.Errorf("roundDecimalNoise(zero) = false, want true")
	}
	if _, ok := roundDecimalNoise("99999999999999999999999.00000001", 2); ok {
		t.Errorf("roundDecimalNoise(int64 overflow) = true, want false")
	}
	var mEmpty Money
	if err := mEmpty.unmarshalText([]byte("10.00"), Currency("XXX")); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("unmarshalText(unknown currency) = %v, want ErrUnknownCurrency", err)
	}
	if err := m.unmarshalText([]byte("not-a-number"), BRL); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("unmarshalText(invalid) = %v, want ErrInvalidAmount", err)
	}

	mt := MoneyText(brl10)
	if mt.String() != "10.00" {
		t.Errorf("MoneyText.String() = %q, want 10.00", mt.String())
	}
	if _, err := MoneyText(badMoney).MarshalJSON(); !errors.Is(err, ErrUnknownCurrency) {
		t.Errorf("MoneyText(invalid).MarshalJSON() = %v, want ErrUnknownCurrency", err)
	}
	if err := mt.UnmarshalJSON([]byte(`true`)); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("MoneyText.UnmarshalJSON(bool) = %v, want ErrInvalidAmount", err)
	}
	txt, mtErr := mt.MarshalText()
	if mtErr != nil || string(txt) != "10.00" {
		t.Errorf("MoneyText.MarshalText() = (%q, %v), want (10.00, nil)", txt, mtErr)
	}
	var mt2 MoneyText
	if err := mt2.UnmarshalText([]byte("25.50")); err != nil || Money(mt2).Minor() != 2550 {
		t.Errorf("MoneyText.UnmarshalText(25.50) = (%v, %v), want 2550", mt2, err)
	}
	if err := mt2.UnmarshalText([]byte("bad")); !errors.Is(err, ErrInvalidAmount) {
		t.Errorf("MoneyText.UnmarshalText(bad) = %v, want ErrInvalidAmount", err)
	}
}

// TestDateDecimalSecretBehavioralCoverage covers remaining branches in [Date],
// [Decimal], and [Secret].
func TestDateDecimalSecretBehavioralCoverage(t *testing.T) {
	t.Parallel()

	if _, err := ParseDate("202a-01-01"); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("ParseDate(non-digit) = %v, want ErrInvalidDate", err)
	}
	if !Today(nil).IsValid() {
		t.Errorf("Today(nil) should be valid")
	}
	d, _ := NewDate(2027, time.January, 1)
	if d.Year() != 2027 || d.Month() != time.January || d.Day() != 1 {
		t.Errorf("Date accessors mismatch: %d-%d-%d", d.Year(), d.Month(), d.Day())
	}
	if d.Weekday() != time.Friday {
		t.Errorf("2027-01-01 Weekday = %v, want Friday", d.Weekday())
	}
	var zeroDate Date
	if zeroDate.Weekday() != time.Sunday {
		t.Errorf("zeroDate.Weekday() = %v, want Sunday", zeroDate.Weekday())
	}
	d2026, _ := NewDate(2026, time.December, 31)
	if d2026.Compare(d) != -1 || d.Compare(d2026) != 1 {
		t.Errorf("Compare across years failed")
	}
	if zeroDate.AddDays(5).IsValid() {
		t.Errorf("zeroDate.AddDays should be invalid")
	}
	maxDate, _ := NewDate(9999, time.December, 31)
	if maxDate.AddDays(1).IsValid() {
		t.Errorf("maxDate.AddDays(1) should overflow to invalid")
	}
	if zeroDate.AddMonths(1).IsValid() {
		t.Errorf("zeroDate.AddMonths should be invalid")
	}
	if prev := d.AddMonths(-1); prev.String() != "2026-12-01" {
		t.Errorf("2027-01-01.AddMonths(-1) = %q, want 2026-12-01", prev.String())
	}
	if maxDate.AddMonths(1).IsValid() {
		t.Errorf("maxDate.AddMonths(1) should overflow to invalid")
	}
	if q := floorDiv(-1, 12); q != -1 {
		t.Errorf("floorDiv(-1, 12) = %d, want -1", q)
	}
	var decDate Date
	if err := json.Unmarshal([]byte(`123`), &decDate); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("Date.UnmarshalJSON(123) = %v, want ErrInvalidDate", err)
	}
	if err := json.Unmarshal([]byte(`"2027-02-30"`), &decDate); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("Date.UnmarshalJSON(invalid calendar) = %v, want ErrInvalidDate", err)
	}
	mt, err := d.MarshalText()
	if err != nil || string(mt) != "2027-01-01" {
		t.Errorf("Date.MarshalText() = (%q, %v)", mt, err)
	}
	if err := decDate.UnmarshalText(nil); err != nil || decDate.IsValid() {
		t.Errorf("Date.UnmarshalText(nil) = (%v, %v)", decDate, err)
	}
	if err := decDate.UnmarshalText([]byte("2027-03-15")); err != nil || decDate.String() != "2027-03-15" {
		t.Errorf("Date.UnmarshalText(valid) = (%v, %v)", decDate, err)
	}
	if err := decDate.UnmarshalText([]byte("bad")); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("Date.UnmarshalText(bad) = %v, want ErrInvalidDate", err)
	}

	// Decimal edge cases.
	badDec := Decimal{text: "not-a-decimal"}
	if _, err := badDec.MarshalJSON(); !errors.Is(err, ErrInvalidDecimal) {
		t.Errorf("Decimal(bad).MarshalJSON() = %v, want ErrInvalidDecimal", err)
	}
	var dec Decimal
	if err := json.Unmarshal([]byte(`true`), &dec); !errors.Is(err, ErrInvalidDecimal) {
		t.Errorf("Decimal.UnmarshalJSON(bool) = %v, want ErrInvalidDecimal", err)
	}
	if err := dec.UnmarshalText([]byte("not-a-decimal")); !errors.Is(err, ErrInvalidDecimal) {
		t.Errorf("Decimal.UnmarshalText(bad) = %v, want ErrInvalidDecimal", err)
	}

	// Secret empty JSON string yields zero Secret.
	sec := NewSecret("initial")
	if err := json.Unmarshal([]byte(`""`), &sec); err != nil || !sec.IsZero() {
		t.Errorf("Secret.UnmarshalJSON(empty) = (%v, %v), want zero", sec.IsZero(), err)
	}
}

// TestOptionsEnvPaginationConcurrencyRetryCoverage covers remaining validation,
// retry, concurrency transport, and pagination branches.
func TestOptionsEnvPaginationConcurrencyRetryCoverage(t *testing.T) {
	if _, err := NewClient(WithApplicationName("bad\r\nname")); err == nil {
		t.Errorf("WithApplicationName(CRLF) = nil, want error")
	}
	if _, err := NewClient(WithMaxConcurrentGETs(0)); err == nil {
		t.Errorf("WithMaxConcurrentGETs(0) = nil, want error")
	}
	if !isValidHeaderValue("a\tb") {
		t.Errorf("isValidHeaderValue(tab) = false, want true")
	}

	// NewClientFromEnv with ASAAS_USER_AGENT and option validation error.
	t.Setenv(envAPIKey, "$aact_prod_example")
	t.Setenv(envUserAgent, "custom-agent/1.0")
	c, err := NewClientFromEnv()
	if err != nil || c.userAgent != "custom-agent/1.0" {
		t.Fatalf("NewClientFromEnv(ASAAS_USER_AGENT) = (%v, %v)", c, err)
	}
	t.Setenv(envAPIKey, "$aact_hmlg_example")
	if _, err := NewClientFromEnv(WithEnvironment(Production)); !errors.Is(err, ErrEnvironmentMismatch) {
		t.Errorf("NewClientFromEnv(prefix mismatch) = %v, want ErrEnvironmentMismatch", err)
	}

	// Pagination validation and iterator errors.
	if err := (ListOptions{MaxPages: -1}).validate(); err == nil {
		t.Errorf("ListOptions{MaxPages:-1}.validate() = nil, want error")
	}
	var gotErr error
	//nolint:staticcheck // intentionally testing nil context guard
	for _, err := range paginate[int](nil, ListOptions{}, func(context.Context, ListOptions) (Page[int], error) {
		return Page[int]{}, nil
	}) {
		gotErr = err
	}
	if gotErr == nil {
		t.Errorf("paginate(nil ctx) yielded nil error")
	}
	gotErr = nil
	for _, err := range paginate[int](t.Context(), ListOptions{Limit: 999}, func(context.Context, ListOptions) (Page[int], error) {
		return Page[int]{}, nil
	}) {
		gotErr = err
	}
	if gotErr == nil {
		t.Errorf("paginate(invalid opts) yielded nil error")
	}
	wantFetchErr := errors.New("boom")
	gotErr = nil
	for _, err := range paginate[int](t.Context(), ListOptions{}, func(context.Context, ListOptions) (Page[int], error) {
		return Page[int]{}, wantFetchErr
	}) {
		gotErr = err
	}
	if !errors.Is(gotErr, wantFetchErr) {
		t.Errorf("paginate(fetch error) = %v, want %v", gotErr, wantFetchErr)
	}

	// Concurrency transport edge cases.
	sem := make(chan struct{}, 1)
	ct := &concurrencyTransport{
		base: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("transport fail")
		}),
		sem: sem,
	}
	canceledCtx, cancel := context.WithCancel(t.Context())
	cancel()
	reqCanceled, _ := http.NewRequestWithContext(canceledCtx, http.MethodGet, "https://example.com", io.NopCloser(strings.NewReader("x")))
	if r, rtErr := ct.RoundTrip(reqCanceled); !errors.Is(rtErr, context.Canceled) {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		t.Errorf("concurrencyTransport(pre-canceled) = %v, want context.Canceled", rtErr)
	}
	sem <- struct{}{}
	ctxWait, cancelWait := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancelWait()
	reqWait, _ := http.NewRequestWithContext(ctxWait, http.MethodGet, "https://example.com", io.NopCloser(strings.NewReader("x")))
	if r, rtErr := ct.RoundTrip(reqWait); !errors.Is(rtErr, context.DeadlineExceeded) {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		t.Errorf("concurrencyTransport(wait canceled) = %v, want DeadlineExceeded", rtErr)
	}
	<-sem
	reqErr, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://example.com", nil)
	if r, rtErr := ct.RoundTrip(reqErr); rtErr == nil {
		if r != nil && r.Body != nil {
			_ = r.Body.Close()
		}
		t.Errorf("concurrencyTransport(base err) = nil, want error")
	}
	ctNilBody := &concurrencyTransport{
		base: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusNoContent}, nil
		}),
		sem: sem,
	}
	if resp, rtErr := ctNilBody.RoundTrip(reqErr); rtErr != nil || resp.StatusCode != http.StatusNoContent {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
		t.Errorf("concurrencyTransport(nil body) = (%v, %v)", resp, rtErr)
	} else if resp != nil && resp.Body != nil {
		_ = resp.Body.Close()
	}

	// Retry policy edge cases.
	if isRetryableError(t.Context(), nil) {
		t.Errorf("isRetryableError(nil) = true, want false")
	}
	if !isRetryableError(t.Context(), &net.OpError{Op: "dial", Err: errors.New("refused")}) {
		t.Errorf("isRetryableError(net.OpError) = false, want true")
	}
	p := RetryPolicy{MinDelay: time.Hour, MaxDelay: 2 * time.Hour}
	if d := p.backoffDelay(60); d < 0 || d > 2*time.Hour {
		t.Errorf("backoffDelay(60) = %v, want in [0, 2h]", d)
	}
	if d := (RetryPolicy{MinDelay: 2 * time.Second, MaxDelay: time.Second}).backoffDelay(1); d < 0 || d > time.Second {
		t.Errorf("backoffDelay(min>max) = %v, want in [0, 1s]", d)
	}
	if d := (RetryPolicy{MinDelay: time.Hour, MaxDelay: 0}).backoffDelay(60); d != 0 {
		t.Errorf("backoffDelay(overflow without max) = %v, want 0", d)
	}
	if d := (RetryPolicy{MinDelay: 0}).backoffDelay(1); d != 0 {
		t.Errorf("backoffDelay(MinDelay=0) = %v, want 0", d)
	}
	if d, ok := parseRetryAfter("99999999999999", time.Now()); !ok || d != time.Duration(math.MaxInt64) {
		t.Errorf("parseRetryAfter(huge) = (%v, %v), want (MaxInt64, true)", d, ok)
	}
}
