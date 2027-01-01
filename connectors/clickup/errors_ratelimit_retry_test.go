package clickup

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestSecretRedactionEverywhere verifies Secret formatting, logging, JSON
// marshaling, and UnmarshalJSON (including null and invalid inputs).
func TestSecretRedactionEverywhere(t *testing.T) {
	t.Parallel()

	raw := "pk_super_secret_987654"
	sec := NewSecret(raw)
	if sec.IsZero() || sec.Reveal() != raw {
		t.Fatalf("Reveal mismatch")
	}
	var zero Secret
	if !zero.IsZero() || zero.Reveal() != "" {
		t.Fatal("zero Secret check failed")
	}

	checks := []string{
		sec.String(),
		sec.GoString(),
		fmt.Sprintf("%s", sec),
		fmt.Sprintf("%v", sec),
		fmt.Sprintf("%+v", sec),
		fmt.Sprintf("%#v", sec),
		fmt.Sprintf("%q", sec),
		fmt.Sprintf("%x", sec),
		sec.LogValue().String(),
	}
	for _, out := range checks {
		if strings.Contains(out, raw) || !strings.Contains(out, redactedValue) {
			t.Fatalf("Secret leaked or not redacted: %q", out)
		}
	}

	txt, err := sec.MarshalText()
	if err != nil || string(txt) != redactedValue {
		t.Fatalf("MarshalText: %q %v", txt, err)
	}
	jb, err := sec.MarshalJSON()
	if err != nil || string(jb) != `"[REDACTED]"` {
		t.Fatalf("MarshalJSON: %s %v", jb, err)
	}

	// UnmarshalJSON: null, string, empty string, invalid token.
	var decoded Secret
	if err := json.Unmarshal([]byte(`"pk_decoded_123"`), &decoded); err != nil || decoded.Reveal() != "pk_decoded_123" {
		t.Fatalf("UnmarshalJSON string: %v", err)
	}
	if err := json.Unmarshal([]byte(`null`), &decoded); err != nil || decoded.Reveal() != "pk_decoded_123" {
		t.Fatalf("UnmarshalJSON null should be no-op: %v", err)
	}
	if err := json.Unmarshal([]byte(`""`), &decoded); err != nil || !decoded.IsZero() {
		t.Fatalf("UnmarshalJSON empty string should zero: %v", err)
	}
	if err := json.Unmarshal([]byte(`12345`), &decoded); err == nil || strings.Contains(err.Error(), "12345") {
		t.Fatalf("UnmarshalJSON number should fail without leaking input: %v", err)
	}
}

// TestAPIErrorEchoRedaction verifies that when the server echoes the
// credential (raw, URL-encoded, Base64 Basic, or a request-body Secret) in an
// error response, every text field and Body replace it with [REDACTED]. Short
// credentials (< 6 characters) are intentionally left unredacted.
func TestAPIErrorEchoRedaction(t *testing.T) {
	t.Parallel()

	t.Run("echoed_personal_token_and_url_encoded", func(t *testing.T) {
		t.Parallel()
		tok := "pk_echo+token/123456"
		encoded := url.QueryEscape(tok)
		var logBuf bytes.Buffer
		logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("X-Request-Id", "req-"+tok)
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = fmt.Fprintf(w, `{"err":"invalid token %s and %s","ECODE":"OAUTH_%s"}`, tok, encoded, tok)
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithPersonalToken(NewSecret(tok)),
			WithRetry(NoRetry()),
			WithLogger(logger),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, _, err = c.Workspaces.List(context.Background())
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *APIError, got %v", err)
		}
		for label, val := range map[string]string{
			"Error()":   apiErr.Error(),
			"Message":   apiErr.Message,
			"Code":      apiErr.Code,
			"RequestID": apiErr.RequestID,
			"Body":      string(apiErr.Body),
			"Log":       logBuf.String(),
		} {
			if strings.Contains(val, tok) || strings.Contains(val, encoded) {
				t.Errorf("%s leaked echoed token: %q", label, val)
			}
		}
		if !strings.Contains(apiErr.Message, redactedValue) {
			t.Errorf("expected Message to contain %s, got %q", redactedValue, apiErr.Message)
		}
	})

	t.Run("echoed_basic_base64_and_body_secret", func(t *testing.T) {
		t.Parallel()
		basicPass := "basic_pass_secret_99"
		basicB64 := base64.StdEncoding.EncodeToString([]byte("user:" + basicPass))
		bodySecret := "oauth_client_secret_xyz"

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"status":400,"message":"echo %s and %s and %s","trace_id":"tr_%s","errors":[{"code":"%s","description":"%s","field":"%s"}]}`,
				basicB64, basicPass, bodySecret, bodySecret, bodySecret, basicPass, bodySecret)
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithAuth(AuthenticatorFunc(func(_ context.Context, r *http.Request) error {
				r.SetBasicAuth("user", basicPass)
				return nil
			})),
			WithRetry(NoRetry()),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, _, err = c.Auth.ExchangeOAuthCode(context.Background(), AuthExchangeOAuthCodeRequest{
			ClientID:     "cid",
			ClientSecret: NewSecret(bodySecret),
			Code:         "c1",
		})
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *APIError, got %v", err)
		}
		for _, leaked := range []string{bodySecret} {
			if strings.Contains(apiErr.Message, leaked) ||
				strings.Contains(apiErr.TraceID, leaked) ||
				strings.Contains(string(apiErr.Body), leaked) ||
				(len(apiErr.Errors) > 0 && strings.Contains(apiErr.Errors[0].Code, leaked)) {
				t.Errorf("leaked body secret %q in %+v", leaked, apiErr)
			}
		}

		// Also verify Basic auth header collection directly.
		req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, srv.URL, nil)
		req.SetBasicAuth("user", basicPass)
		secs := collectRequestSecrets(nil, req, map[string]any{
			"nested": []any{struct{ S Secret }{S: NewSecret(bodySecret)}},
		})
		parsed := parseAPIError(400, http.Header{}, []byte(`{"message":"`+basicB64+` `+basicPass+` `+bodySecret+`"}`), "", time.Now(), secs)
		if strings.Contains(parsed.Message, basicB64) || strings.Contains(parsed.Message, basicPass) || strings.Contains(parsed.Message, bodySecret) {
			t.Fatalf("Basic/body secret not redacted: %q", parsed.Message)
		}
	})

	t.Run("short_secret_not_redacted", func(t *testing.T) {
		t.Parallel()
		short := "abc" // < 6 chars
		parsed := parseAPIError(400, http.Header{}, []byte(`{"err":"abc error message"}`), "", time.Now(), []string{short})
		if parsed.Message != "abc error message" {
			t.Fatalf("short secret should not corrupt message, got %q", parsed.Message)
		}
	})
}

// TestAPIErrorFormatsSentinelsAndFormatting covers v2, v3, OIDC, multi-error,
// truncation, sanitization, HasCode, Is, and sanitizeURLError.
func TestAPIErrorFormatsSentinelsAndFormatting(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

	// v2 format.
	eV2 := parseAPIError(401, http.Header{"Retry-After": []string{"5"}}, []byte(`{"err":"Token invalid","ECODE":"OAUTH_019"}`), "req1", now, nil)
	if !errors.Is(eV2, ErrUnauthorized) || !eV2.HasCode("OAUTH_019") || eV2.RetryAfter != 5*time.Second {
		t.Fatalf("v2 parse failed: %+v", eV2)
	}

	// v3 format.
	eV3 := parseAPIError(404, http.Header{}, []byte(`{"status":404,"message":"Doc not found","trace_id":"tr_999"}`), "", now, nil)
	if !errors.Is(eV3, ErrNotFound) || eV3.TraceID != "tr_999" || eV3.RequestID != "tr_999" {
		t.Fatalf("v3 parse failed: %+v", eV3)
	}

	// OIDC format.
	eOIDC := parseAPIError(403, http.Header{}, []byte(`{"error":"insufficient_scope","error_description":"Missing scope"}`), "", now, nil)
	if !errors.Is(eOIDC, ErrForbidden) || eOIDC.Code != "insufficient_scope" || eOIDC.Message != "Missing scope" {
		t.Fatalf("OIDC parse failed: %+v", eOIDC)
	}

	// Nested error object and multi-error arrays/maps.
	eNested := parseAPIError(400, http.Header{}, []byte(`{"error":{"code":42,"description":"bad field"}}`), "", now, nil)
	if !errors.Is(eNested, ErrBadRequest) || eNested.Code != "42" || eNested.Message != "bad field" {
		t.Fatalf("nested error parse failed: %+v", eNested)
	}
	eArr := parseAPIError(409, http.Header{}, []byte(`{"errors":["plain",{"code":"E1","message":"m1","field":"f1"},{"code":"E2","description":"d2"},{"field":"f3","description":"d3"},{"code":"E4","description":"d4"},123,{}]}`), "", now, nil)
	if !errors.Is(eArr, ErrConflict) || !eArr.HasCode("E2") || !strings.Contains(eArr.Error(), "+2 more") {
		t.Fatalf("array errors parse failed: %+v err=%s", eArr, eArr.Error())
	}
	eMap := parseAPIError(500, http.Header{}, []byte(`{"errors":{"b":["m2","m3"],"a":"m1","c":123}}`), "", now, nil)
	if !errors.Is(eMap, ErrServer) || len(eMap.Errors) != 3 {
		t.Fatalf("map errors parse failed: %+v", eMap)
	}
	e429 := parseAPIError(429, http.Header{}, []byte(`{"errors":[{"description":"slow down"}]}`), "", now, nil)
	if !errors.Is(e429, ErrRateLimited) || errors.Is(e429, ErrNotFound) {
		t.Fatalf("429 sentinel failed: %+v", e429)
	}
	var nilErr *APIError
	if nilErr.HasCode("X") || e429.HasCode("") || e429.HasCode("NOPE") {
		t.Fatal("HasCode negative check failed")
	}

	// Single error item with no top-level Code/Message.
	eSingle := &APIError{StatusCode: 400, Errors: []ErrorItem{{Field: "name", Description: "required"}}}
	if !strings.Contains(eSingle.Error(), "name: required") {
		t.Fatalf("single error formatting: %q", eSingle.Error())
	}

	// Long message truncation & control char sanitization & UTF-8 boundary.
	longMsg := strings.Repeat("é", 400) + "\r\n\t\x7f"
	eLong := &APIError{StatusCode: 500, Message: longMsg, TraceID: "tr_1"}
	if len(eLong.Error()) > maxErrorStringBytes {
		t.Fatalf("Error() exceeded maxErrorStringBytes: %d", len(eLong.Error()))
	}
	if truncateUTF8("hello", 0) != "" || truncateUTF8("hello", 2) != ".." || truncateUTF8("hi", 10) != "hi" {
		t.Fatal("truncateUTF8 edge cases failed")
	}
	if sanitizeErrorText("  a\r\n\tb  ") != "a b" || sanitizeErrorText("   ") != "" {
		t.Fatal("sanitizeErrorText edge cases failed")
	}

	// Header cloning removes Set-Cookie; nil header returns nil.
	if cloneSafeHeaders(nil) != nil {
		t.Fatal("cloneSafeHeaders(nil) should return nil")
	}
	h := http.Header{"Set-Cookie": []string{"s=1"}, "X-Ok": []string{"1"}}
	if cloned := cloneSafeHeaders(h); cloned.Get("Set-Cookie") != "" || cloned.Get("X-Ok") != "1" {
		t.Fatalf("cloneSafeHeaders failed: %+v", cloned)
	}

	// sanitizeURLError strips userinfo, query, and fragment.
	plainErr := errors.New("plain")
	if !errors.Is(sanitizeURLError(plainErr), plainErr) {
		t.Fatal("non-url.Error should pass through")
	}
	ue := &url.Error{Op: "Get", URL: "https://u:p@api.clickup.com/v2/user?secret=1#frag", Err: io.EOF}
	se := sanitizeURLError(ue)
	if !errors.Is(se, io.EOF) || strings.Contains(se.Error(), "secret=1") || strings.Contains(se.Error(), "u:p") {
		t.Fatalf("sanitizeURLError failed: %v", se)
	}
	if got := stripURLSensitive("://bad?secret=1"); strings.Contains(got, "secret=1") {
		t.Fatalf("stripURLSensitive fallback failed: %q", got)
	}
	if got := stripURLSensitive("://bad"); got != "://bad" {
		t.Fatalf("stripURLSensitive no-query fallback failed: %q", got)
	}

	// Edge JSON helpers.
	if parseJSONString(nil) != "" || parseJSONString(json.RawMessage(`"\\`)) != "" {
		t.Fatal("parseJSONString edge failed")
	}
	if parseJSONCode(nil) != "" || parseJSONCode(json.RawMessage(`true`)) != "" || parseJSONCode(json.RawMessage(`1e999999`)) != "1e999999" {
		t.Fatal("parseJSONCode edge failed")
	}
	if parseErrorItems(json.RawMessage(`null`)) != nil || parseErrorItems(json.RawMessage(`123`)) != nil ||
		parseErrorItemsArray([]byte(`[123]`)) != nil || parseErrorItemsMap([]byte(`{"a":123}`)) != nil {
		t.Fatal("parseErrorItems edge failed")
	}
	parseNestedErrorField(json.RawMessage(`null`), eSingle)
	parseNestedErrorField(json.RawMessage(`123`), eSingle)
	if truncateErrorBody(make([]byte, maxErrorBodyBytes+10)); len(truncateErrorBody(make([]byte, maxErrorBodyBytes+10))) != maxErrorBodyBytes {
		t.Fatal("truncateErrorBody cap failed")
	}
}

// TestRateLimitUnixSeconds verifies X-RateLimit-Reset is parsed as a Unix
// timestamp in seconds (not an interval).
func TestRateLimitUnixSeconds(t *testing.T) {
	t.Parallel()

	now := time.Unix(1700000000, 0).UTC()
	if rl := parseRateLimit(nil, now); rl.Present {
		t.Fatal("nil header should not be Present")
	}
	h := make(http.Header)
	h.Set("X-RateLimit-Limit", "100")
	h.Set("X-RateLimit-Remaining", "42")
	h.Set("X-RateLimit-Reset", "1700000030")
	rl := parseRateLimit(h, now)
	if !rl.Present || rl.Limit != 100 || rl.Remaining != 42 || rl.Reset != 30*time.Second || !rl.ResetAt.Equal(time.Unix(1700000030, 0).UTC()) {
		t.Fatalf("unexpected RateLimit: %+v", rl)
	}
	// Past reset timestamp yields Reset=0.
	hPast := make(http.Header)
	hPast.Set("X-RateLimit-Reset", "1699999900")
	if rlPast := parseRateLimit(hPast, now); !rlPast.Present || rlPast.Reset != 0 {
		t.Fatalf("past reset failed: %+v", rlPast)
	}
	// Invalid values ignored.
	hBad := make(http.Header)
	hBad.Set("X-RateLimit-Limit", "-1")
	hBad.Set("X-RateLimit-Remaining", "abc")
	hBad.Set("X-RateLimit-Reset", "-5")
	if rlBad := parseRateLimit(hBad, now); rlBad.Present {
		t.Fatalf("invalid headers should be ignored: %+v", rlBad)
	}
}

// TestRetryPolicyAndOnlyGETHEAD verifies that ONLY GET and HEAD are retried
// automatically, and never POST, PUT, PATCH, or DELETE.
func TestRetryPolicyAndOnlyGETHEAD(t *testing.T) {
	t.Parallel()

	if !isRetryableMethod(http.MethodGet) || !isRetryableMethod(http.MethodHead) {
		t.Fatal("GET and HEAD must be retryable")
	}
	for _, m := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions} {
		if isRetryableMethod(m) {
			t.Fatalf("%s must NOT be retryable", m)
		}
	}

	// RetryPolicy validation.
	for _, bad := range []RetryPolicy{
		{MaxAttempts: 0},
		{MaxAttempts: 2, MinDelay: -1},
		{MaxAttempts: 2, MaxDelay: -1},
		{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second},
	} {
		if err := bad.validate(); err == nil {
			t.Fatalf("expected validate error for %+v", bad)
		}
	}
	if err := DefaultRetryPolicy().validate(); err != nil {
		t.Fatalf("DefaultRetryPolicy invalid: %v", err)
	}
	if err := NoRetry().validate(); err != nil {
		t.Fatalf("NoRetry invalid: %v", err)
	}

	// Backoff delay edge cases.
	if (RetryPolicy{MinDelay: 0}).backoffDelay(1) != 0 {
		t.Fatal("zero MinDelay should return 0")
	}
	p := RetryPolicy{MaxAttempts: 5, MinDelay: time.Millisecond, MaxDelay: 2 * time.Millisecond}
	if d := p.backoffDelay(10); d < 0 || d > 2*time.Millisecond {
		t.Fatalf("backoffDelay out of range: %v", d)
	}
	pOverflow := RetryPolicy{MaxAttempts: 5, MinDelay: time.Duration(1 << 61), MaxDelay: 0}
	_ = pOverflow.backoffDelay(5)

	// isRetryableStatus.
	for _, code := range []int{408, 429, 502, 503, 504} {
		if !isRetryableStatus(code) {
			t.Fatalf("%d should be retryable", code)
		}
	}
	if isRetryableStatus(400) || isRetryableStatus(500) {
		t.Fatal("400 and 500 should not be retryable")
	}

	// isRetryableError.
	ctx := context.Background()
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if isRetryableError(ctx, nil) || isRetryableError(canceledCtx, io.ErrUnexpectedEOF) {
		t.Fatal("nil or canceled context should not retry")
	}
	for _, nonRetry := range []error{
		context.Canceled,
		errRedirectBlocked,
		ErrWriteResponseUnreadable,
		&authError{err: errors.New("bad auth")},
		x509.UnknownAuthorityError{},
		x509.HostnameError{},
		x509.CertificateInvalidError{},
		x509.SystemRootsError{},
		tls.RecordHeaderError{},
		tls.AlertError(0),
		errors.New("plain error"),
	} {
		if isRetryableError(ctx, nonRetry) {
			t.Fatalf("expected %T not to be retryable", nonRetry)
		}
	}
	if !isRetryableError(ctx, io.ErrUnexpectedEOF) || !isRetryableError(ctx, context.DeadlineExceeded) || !isRetryableError(ctx, &net.DNSError{IsTimeout: true}) {
		t.Fatal("transient errors should be retryable")
	}

	// parseRetryAfter.
	now := time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, ok := parseRetryAfter("", now); ok {
		t.Fatal("empty Retry-After should be false")
	}
	if _, ok := parseRetryAfter("-5", now); ok {
		t.Fatal("negative Retry-After should be false")
	}
	if d, ok := parseRetryAfter("999999999999999", now); !ok || d != time.Duration(1<<63-1) {
		t.Fatalf("overflow Retry-After failed: %v %v", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(10*time.Second).Format(http.TimeFormat), now); !ok || d != 10*time.Second {
		t.Fatalf("HTTP-date Retry-After failed: %v %v", d, ok)
	}
	if d, ok := parseRetryAfter(now.Add(-10*time.Second).Format(http.TimeFormat), now); !ok || d != 0 {
		t.Fatalf("past HTTP-date Retry-After failed: %v %v", d, ok)
	}
	if _, ok := parseRetryAfter("not-a-date", now); ok {
		t.Fatal("invalid Retry-After should be false")
	}

	// waitRetry.
	if err := waitRetry(ctx, 0); err != nil {
		t.Fatalf("waitRetry(0): %v", err)
	}
	if err := waitRetry(ctx, time.Microsecond); err != nil {
		t.Fatalf("waitRetry(1us): %v", err)
	}
	if err := waitRetry(canceledCtx, time.Hour); !errors.Is(err, context.Canceled) {
		t.Fatalf("waitRetry canceled: %v", err)
	}

	// Verify end-to-end: GET retries on 503, POST/PUT/DELETE do NOT retry on 503.
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if r.Method == http.MethodGet && attempts == 1 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if r.Method != http.MethodGet {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)

	c, _ := NewClient(
		WithBaseURL(srv.URL),
		WithPersonalToken(NewSecret("pk_retry_123456")),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Microsecond, MaxDelay: time.Millisecond}),
	)
	if _, _, err := c.Workspaces.List(ctx); err != nil || attempts != 2 {
		t.Fatalf("GET retry failed: attempts=%d err=%v", attempts, err)
	}
	attempts = 0
	if _, _, err := c.Spaces.Create(ctx, "ws1", SpaceWriteRequest{}); err == nil || attempts != 1 {
		t.Fatalf("POST must not retry: attempts=%d err=%v", attempts, err)
	}
	attempts = 0
	if _, err := c.Spaces.Delete(ctx, "sp1"); err == nil || attempts != 1 {
		t.Fatalf("DELETE must not retry: attempts=%d err=%v", attempts, err)
	}
}
