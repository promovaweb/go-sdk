package chatwoot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestInternalHelpersCoverage covers edge branches of URL, retry, and header
// helper functions to keep coverage deterministic across platforms.
func TestInternalHelpersCoverage(t *testing.T) {
	if effectivePort("https", "") != "443" || effectivePort("http", "") != "80" || effectivePort("ftp", "") != "" || effectivePort("https", "8443") != "8443" {
		t.Fatal("unexpected effectivePort result")
	}

	u1, _ := url.Parse("https://chat.example.com")
	u2, _ := url.Parse("http://chat.example.com")
	u3, _ := url.Parse("https://other.example.com")
	if sameOrigin(nil, u1) || sameOrigin(u1, nil) || sameOrigin(u1, u2) || sameOrigin(u1, u3) || !sameOrigin(u1, u1) {
		t.Fatal("unexpected sameOrigin result")
	}

	if cloneSafeHeaders(nil) != nil {
		t.Fatal("expected nil from cloneSafeHeaders(nil)")
	}
	if stripURLSensitive("://bad?secret=1#f") != "://bad" {
		t.Fatal("unexpected stripURLSensitive fallback")
	}

	pZero := RetryPolicy{MaxAttempts: 2, MinDelay: 0, MaxDelay: 0}
	if pZero.backoffDelay(1) != 0 {
		t.Fatal("expected 0 delay when MinDelay=0")
	}
	pCap := RetryPolicy{MaxAttempts: 5, MinDelay: time.Second, MaxDelay: 2 * time.Second}
	if d := pCap.backoffDelay(4); d < 0 || d > 2*time.Second {
		t.Fatalf("unexpected capped backoff: %v", d)
	}
	if err := waitRetry(context.Background(), 0); err != nil {
		t.Fatalf("waitRetry(0): %v", err)
	}

	now := time.Unix(1735689600, 0).UTC()
	if d, ok := parseRetryAfter(now.Add(-5*time.Second).Format(http.TimeFormat), now); !ok || d != 0 {
		t.Fatalf("past HTTP-date: got %v %v", d, ok)
	}
	if _, ok := parseRetryAfter("not-a-date", now); ok {
		t.Fatal("expected invalid Retry-After to fail")
	}

	if parsePageNumber(nil) != 0 || parsePageNumber([]byte(`"bad"`)) != 0 || parsePageNumber([]byte(`3`)) != 3 {
		t.Fatal("unexpected parsePageNumber result")
	}

	// Platform env invalid auth mode.
	t.Setenv(envBaseURL, "https://chat.example.com")
	t.Setenv(envPlatformToken, "plat-tok")
	t.Setenv(envAuthHeader, "invalid")
	if _, err := NewPlatformClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid CHATWOOT_AUTH_HEADER in NewPlatformClientFromEnv")
	}

	// APIError formatting, truncation, multi-error summary, and Is checks.
	multiErr := &APIError{
		StatusCode: http.StatusBadRequest,
		RequestID:  "req-long",
		Errors: []ErrorItem{
			{Code: "c1", Field: "f1", Description: "d1"},
			{Code: "c2", Field: "f2", Description: "d2"},
			{Code: "c3", Description: "d3"},
			{Field: "f4", Description: "d4"},
		},
	}
	if !strings.Contains(multiErr.Error(), "(+1 more)") {
		t.Fatalf("expected multi-error summary, got %q", multiErr.Error())
	}
	longErr := &APIError{StatusCode: http.StatusForbidden, Message: strings.Repeat("a", 600), RequestID: "r1"}
	if len(longErr.Error()) > maxErrorStringBytes {
		t.Fatalf("APIError.Error exceeded maxErrorStringBytes: %d", len(longErr.Error()))
	}
	if !errors.Is(&APIError{StatusCode: http.StatusBadRequest}, ErrBadRequest) ||
		!errors.Is(&APIError{StatusCode: http.StatusForbidden}, ErrForbidden) ||
		!errors.Is(&APIError{StatusCode: http.StatusConflict}, ErrConflict) {
		t.Fatal("APIError.Is mismatch for 400/403/409")
	}
	if truncateUTF8("abc", 0) != "" || truncateUTF8("abcdef", 2) != ".." {
		t.Fatal("unexpected truncateUTF8 edge cases")
	}
	plainErr := errors.New("plain")
	if !errors.Is(sanitizeURLError(plainErr), plainErr) {
		t.Fatal("sanitizeURLError should return non-url errors unchanged")
	}

	// Request/error parsing edge cases.
	drainAndClose(nil)
	if extractRequestID(nil) != "" {
		t.Fatal("expected empty request ID for nil header")
	}
	if _, err := readLimitedBody(errReader{}, 10); err == nil {
		t.Fatal("expected readLimitedBody error")
	}
	if _, err := decodeContactDetail(json.RawMessage(`{invalid`)); err == nil {
		t.Fatal("expected decodeContactDetail error")
	}
	if rl := parseRateLimit(nil); rl.Limit != 0 {
		t.Fatal("expected zero RateLimit for nil header")
	}
	if _, ok := parseNonNegativeInt("-5"); ok {
		t.Fatal("expected negative int rejected")
	}
	if _, ok := parseDeltaSeconds("-1"); ok {
		t.Fatal("expected negative delta rejected")
	}

	// Nested error object, string array errors, and field map errors.
	eObj := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"error":{"code":"E1","description":"nested desc"}}`), "", now)
	if eObj.Code != "E1" || eObj.Message != "nested desc" {
		t.Fatalf("unexpected nested error: %+v", eObj)
	}
	eArr := parseAPIError(http.StatusUnprocessableEntity, http.Header{}, []byte(`{"errors":["err one",{"field":"email","message":"bad","code":123}]}`), "", now)
	if len(eArr.Errors) != 2 {
		t.Fatalf("expected 2 array error items, got %+v", eArr.Errors)
	}
	eMap := parseAPIError(http.StatusUnprocessableEntity, http.Header{}, []byte(`{"errors":{"email":["taken"],"name":"blank"}}`), "", now)
	if len(eMap.Errors) != 2 {
		t.Fatalf("expected 2 map error items, got %+v", eMap.Errors)
	}

	// buildRequestURL with base path prefix and escaped slash segment.
	baseWithPrefix, _ := url.Parse("https://chat.example.com/sub")
	built, err := buildRequestURL(baseWithPrefix, []string{"api", "a/b"}, nil)
	if err != nil || !strings.Contains(built.RawPath, "a%2Fb") {
		t.Fatalf("buildRequestURL escaped slash: %v %v", built, err)
	}
	if _, err := buildRequestURL(baseWithPrefix, nil, nil); err != nil {
		t.Fatalf("buildRequestURL empty segments: %v", err)
	}

	// Transport retry edge cases (RateLimit-Reset, deadline exceeded, marshal error, nil ctx).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/rl-reset":
			w.Header().Set("RateLimit-Reset", "60")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"slow down"}`))
		case "/api/v1/retry-after":
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"busy"}`))
		case "/api/v2/accounts/1/reports/conversations":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"id":7,"name":"Ana","metric":{"open":2,"unattended":1}}]`))
		case "/api/v1/accounts/1/audit_logs":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"audit_logs":[{"id":1}],"current_page":0,"per_page":0,"total_entries":1}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`ok`))
		}
	}))
	defer srv.Close()

	c, _ := NewClient(
		WithBaseURL(srv.URL),
		WithBearerToken(NewSecret("tok")),
		WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
	)
	// Marshal error on body.
	if _, err := c.transport.do(context.Background(), requestOptions{method: http.MethodPost, pathSegments: []string{"api"}, body: make(chan int)}, nil); err == nil {
		t.Fatal("expected marshal error for channel body")
	}
	// RateLimit-Reset > MaxDelay stops immediately.
	if _, err := c.transport.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "rl-reset"}}, nil); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("want ErrRateLimited, got %v", err)
	}
	// Retry-After > MaxDelay stops immediately.
	if _, err := c.transport.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "retry-after"}}, nil); err == nil {
		t.Fatal("expected error for Retry-After > MaxDelay")
	}
	// Per-agent ConversationMetrics decodes into Agents slice.
	if cm, _, err := c.Reports.ConversationMetrics(context.Background(), 1, ReportQueryOptions{Type: "agent"}); err != nil || len(cm.Agents) != 1 || cm.Agents[0].Metric.Open != 2 {
		t.Fatalf("per-agent ConversationMetrics: cm=%+v err=%v", cm, err)
	}
	// AuditLogs with zero current_page/per_page falls back to defaults.
	if p, _, err := c.AuditLogs.List(context.Background(), 1, AuditLogListOptions{}); err != nil || p.Page != 1 {
		t.Fatalf("AuditLogs defaults: p=%+v err=%v", p, err)
	}
	// doMultipart and doDownload guard nil ctx, auth errors, and writer errors.
	if _, err := c.transport.doMultipart(nil, http.MethodPost, []string{"api"}, nil, nil, nil); err == nil { //nolint:staticcheck // testing nil context guard
		t.Fatal("expected error for nil ctx in doMultipart")
	}
	if _, err := c.transport.doDownload(nil, []string{"api"}, nil, "", &bytes.Buffer{}, 0); err == nil { //nolint:staticcheck // testing nil context guard
		t.Fatal("expected error for nil ctx in doDownload")
	}
	if _, err := c.transport.doDownload(context.Background(), []string{"api", "v1", "ok"}, nil, "", errWriter{}, 0); err == nil {
		t.Fatal("expected copy error from failing dst writer")
	}
	badAuth, _ := NewClient(WithBaseURL(srv.URL), WithAuth(AuthenticatorFunc(func(context.Context, *http.Request) error { return errors.New("no auth") })))
	if _, err := badAuth.transport.doMultipart(context.Background(), http.MethodPost, []string{"api"}, nil, nil, nil); err == nil {
		t.Fatal("expected auth error in doMultipart")
	}
	if _, err := badAuth.transport.doDownload(context.Background(), []string{"api"}, nil, "", &bytes.Buffer{}, 0); err == nil {
		t.Fatal("expected auth error in doDownload")
	}

	// Additional edge branches for error parsing, retry backoff, redirect, webhook, env, and types.
	bigArr := make([]string, 0, maxErrorItems+5)
	for range maxErrorItems + 5 {
		bigArr = append(bigArr, `"e"`)
	}
	if items := parseErrorItemsArray([]byte("[" + strings.Join(bigArr, ",") + "]")); len(items) != maxErrorItems {
		t.Fatalf("want %d capped array items, got %d", maxErrorItems, len(items))
	}
	if items := parseErrorItemsArray([]byte(`[123, {}, {"code":true}]`)); items != nil {
		t.Fatalf("want nil for non-informative array items, got %+v", items)
	}
	if items := parseErrorItemsArray([]byte(`[]`)); items != nil {
		t.Fatalf("want nil for empty array, got %+v", items)
	}
	if items := parseErrorItemsMap([]byte(`{}`)); items != nil {
		t.Fatalf("want nil for empty map, got %+v", items)
	}
	if items := parseErrorItemsMap([]byte(`{"a":123,"b":["` + strings.Join(make([]string, maxErrorItems+2), `","`) + `"]}`)); len(items) > maxErrorItems {
		t.Fatalf("map items exceeded cap: %d", len(items))
	}
	if parseJSONString([]byte(`"unterminated`)) != "" || parseJSONCode([]byte(`true`)) != "" || parseJSONCode(nil) != "" {
		t.Fatal("unexpected parseJSON helper output")
	}

	// Retry backoff and Retry-After edge cases.
	if (RetryPolicy{MinDelay: 0}).backoffDelay(1) != 0 {
		t.Fatal("expected 0 delay when MinDelay <= 0")
	}
	if d := (RetryPolicy{MinDelay: 10 * time.Millisecond, MaxDelay: 2 * time.Millisecond}).backoffDelay(3); d > 2*time.Millisecond {
		t.Fatalf("backoffDelay exceeded MaxDelay: %v", d)
	}
	if d := (RetryPolicy{MinDelay: time.Hour, MaxDelay: 0}).backoffDelay(100); d < 0 {
		t.Fatalf("negative overflow backoffDelay: %v", d)
	}
	if d, ok := parseRetryAfter("99999999999", time.Now()); !ok || d <= 0 {
		t.Fatalf("overflow parseRetryAfter: d=%v ok=%v", d, ok)
	}
	if !isRetryableError(context.Background(), &netOpErrStub{}) {
		t.Fatal("expected net.Error to be retryable")
	}

	// Redirect with empty via slice.
	if err := checkSameOriginRedirect(&http.Request{}, nil); err != nil {
		t.Fatalf("checkSameOriginRedirect empty via: %v", err)
	}

	// APIError formatting and Is edge cases.
	if (&APIError{StatusCode: 418}).Is(ErrNotFound) {
		t.Fatal("418 must not match ErrNotFound")
	}
	if (&APIError{StatusCode: 418}).Error() == "" {
		t.Fatal("expected non-empty error string for bare APIError")
	}
	if stripURLSensitive("not-a-url") != "not-a-url" {
		t.Fatal("unexpected stripURLSensitive")
	}

	// Webhook validation & parsing edge cases.
	whSec := NewSecret("secret")
	if err := VerifyWebhook([]byte(`{}`), http.Header{}, whSec); err == nil {
		t.Fatal("expected error for missing webhook headers")
	}
	hOnlyTS := http.Header{}
	hOnlyTS.Set("X-Chatwoot-Timestamp", "1700000000")
	if err := VerifyWebhook([]byte(`{}`), hOnlyTS, whSec); err == nil {
		t.Fatal("expected error for missing signature header")
	}
	if _, err := ParseWebhook([]byte(`{invalid`), http.Header{}, whSec); err == nil {
		t.Fatal("expected error for invalid webhook JSON")
	}
	if _, err := ReadAndParseWebhook(errReader{}, http.Header{}, whSec); err == nil {
		t.Fatal("expected error from failing webhook reader")
	}

	// Timestamp and Secret unmarshal error cases.
	var ts Timestamp
	if err := ts.UnmarshalJSON([]byte(`""`)); err != nil {
		t.Fatalf("empty string timestamp should succeed: %v", err)
	}
	if err := ts.UnmarshalJSON([]byte(`true`)); err == nil {
		t.Fatal("expected error for boolean timestamp")
	}
	var sec Secret
	if err := sec.UnmarshalJSON([]byte(`123`)); err == nil {
		t.Fatal("expected error for numeric secret")
	}

	// NewPlatformClientFromEnv missing env var.
	t.Setenv("CHATWOOT_BASE_URL", "")
	if _, err := NewPlatformClientFromEnv(); err == nil {
		t.Fatal("expected error when CHATWOOT_BASE_URL is empty")
	}

	// doMultipart/doDownload with custom headers, empty segment error, and out == nil.
	cHeaders, _ := NewClient(
		WithBaseURL(srv.URL),
		WithBearerToken(NewSecret("tok")),
		WithHeader("X-Custom", "1"),
	)
	if _, err := cHeaders.transport.doMultipart(context.Background(), http.MethodPost, []string{"api", "v1", "ok"}, nil, nil, nil); err != nil {
		t.Fatalf("doMultipart with out==nil failed: %v", err)
	}
	if _, err := cHeaders.transport.doMultipart(context.Background(), http.MethodPost, []string{""}, nil, nil, nil); err == nil {
		t.Fatal("expected error for empty segment in doMultipart")
	}
	if _, err := cHeaders.transport.doDownload(context.Background(), []string{""}, nil, "", &bytes.Buffer{}, 0); err == nil {
		t.Fatal("expected error for empty segment in doDownload")
	}
	var dlBuf bytes.Buffer
	if _, err := cHeaders.transport.doDownload(context.Background(), []string{"api", "v1", "ok"}, nil, "text/plain", &dlBuf, 0); err != nil {
		t.Fatalf("doDownload with custom headers failed: %v", err)
	}

	// Remaining edge behaviors: contacts decode, conversations sort/error, reports ChannelSummary,
	// env invalid timeout, options empty baseURL, ratelimit overflow, retry backoff cap,
	// webhook missing timestamp with signature, errors formatting/Is/stripURLSensitive, and types invalid strings.
	if ct, err := decodeContactDetail(nil); err != nil || ct.ID != 0 {
		t.Fatalf("decodeContactDetail(nil) = (%+v, %v), want zero value", ct, err)
	}
	badPayloadSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/contacts"):
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"payload":123}`))
		case strings.HasSuffix(r.URL.Path, "/conversations") && r.URL.Query().Get("sort_by") == "last_activity_at_desc":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"data":{"meta":{"all_count":0},"payload":[]}}`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
			_, _ = w.Write([]byte(`{"error":"boom"}`))
		}
	}))
	defer badPayloadSrv.Close()
	cBad, _ := NewClient(WithBaseURL(badPayloadSrv.URL), WithBearerToken(NewSecret("tok")), WithRetry(NoRetry()))
	if _, _, err := cBad.Contacts.Create(context.Background(), 1, ContactCreate{InboxID: 1}); err == nil {
		t.Fatal("expected decode error on Contacts.Create invalid payload")
	}
	if _, _, err := cBad.Contacts.Get(context.Background(), 1, 1); err == nil {
		t.Fatal("expected decode error on Contacts.Get invalid payload")
	}
	if _, _, err := cBad.Contacts.Update(context.Background(), 1, 1, ContactUpdate{}); err == nil {
		t.Fatal("expected decode error on Contacts.Update invalid payload")
	}
	if _, _, err := cBad.Conversations.List(context.Background(), 1, ConversationListOptions{SortBy: "last_activity_at_desc"}); err != nil {
		t.Fatalf("Conversations.List with SortBy failed: %v", err)
	}
	if _, _, err := cBad.Conversations.UpdateLastSeen(context.Background(), 1, 1); !errors.Is(err, ErrServer) {
		t.Fatalf("Conversations.UpdateLastSeen 500: want ErrServer, got %v", err)
	}
	if _, _, err := cBad.Reports.ChannelSummary(context.Background(), 0, ReportQueryOptions{}); err == nil {
		t.Fatal("expected error for ChannelSummary accountID=0")
	}
	if _, _, err := cBad.Reports.ChannelSummary(context.Background(), 1, ReportQueryOptions{}); !errors.Is(err, ErrServer) {
		t.Fatalf("ChannelSummary 500: want ErrServer, got %v", err)
	}

	// env.go: NewPlatformClientFromEnv propagates commonEnvOptions error.
	t.Setenv("CHATWOOT_BASE_URL", "https://chat.example.com")
	t.Setenv("CHATWOOT_TIMEOUT", "not-a-duration")
	if _, err := NewPlatformClientFromEnv(); err == nil {
		t.Fatal("expected error for invalid CHATWOOT_TIMEOUT in NewPlatformClientFromEnv")
	}

	// options.go: empty base URL guard.
	if _, err := parseAndValidateBaseURL("   ", false); err == nil {
		t.Fatal("expected error for empty base URL")
	}

	// ratelimit.go: overflow delta seconds clamps to max time.Duration.
	if d, ok := parseDeltaSeconds("99999999999"); !ok || d != time.Duration(1<<63-1) {
		t.Fatalf("parseDeltaSeconds overflow = (%v, %v)", d, ok)
	}

	// retry.go: attempt=1 with MinDelay > MaxDelay clamps to MaxDelay.
	if d := (RetryPolicy{MinDelay: 10 * time.Millisecond, MaxDelay: 2 * time.Millisecond}).backoffDelay(1); d > 2*time.Millisecond {
		t.Fatalf("backoffDelay(1) exceeded MaxDelay: %v", d)
	}

	// webhook.go: signature present but timestamp missing.
	hOnlySig := http.Header{}
	hOnlySig.Set("X-Chatwoot-Signature", "sha256=deadbeef")
	if err := VerifyWebhook([]byte(`{}`), hOnlySig, whSec); !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("want ErrInvalidSignature for missing timestamp, got %v", err)
	}

	// errors.go: long RequestID budget<=0, single ErrorItem detail, Field-only ErrorItem,
	// APIError.Is unknown target, and stripURLSensitive invalid URL without query.
	longReqID := strings.Repeat("r", maxErrorStringBytes+10)
	if msg := (&APIError{StatusCode: 500, RequestID: longReqID, Message: "boom"}).Error(); len(msg) > maxErrorStringBytes {
		t.Fatalf("APIError.Error exceeded maxErrorStringBytes: len=%d", len(msg))
	}
	if msg := (&APIError{StatusCode: 422, Errors: []ErrorItem{{Field: "email", Description: "invalid"}}}).Error(); !strings.Contains(msg, "email: invalid") {
		t.Fatalf("expected single ErrorItem in Error(), got %q", msg)
	}
	if got := formatErrorItem(ErrorItem{Field: "email"}); got != "email" {
		t.Fatalf("formatErrorItem field-only = %q, want %q", got, "email")
	}
	if (&APIError{StatusCode: 500}).Is(errors.New("unrelated")) {
		t.Fatal("APIError.Is must return false for unrelated error")
	}
	if got := stripURLSensitive("http://[::1]:namedport"); got != "http://[::1]:namedport" {
		t.Fatalf("stripURLSensitive invalid URL without query = %q", got)
	}

	// types.go: malformed JSON string for Timestamp and MessageType.
	if err := ts.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("expected error for malformed Timestamp string")
	}
	var mt MessageType
	if err := mt.UnmarshalJSON([]byte(`"unterminated`)); err == nil {
		t.Fatal("expected error for malformed MessageType string")
	}
}

// netOpErrStub implements net.Error for testing isRetryableError.
type netOpErrStub struct{}

// Error returns a synthetic network error message.
func (netOpErrStub) Error() string { return "network glitch" }

// Timeout reports whether the error is a timeout.
func (netOpErrStub) Timeout() bool { return true }

// Temporary reports whether the error is temporary.
func (netOpErrStub) Temporary() bool { return true }

// errReader always returns an I/O error on Read.
type errReader struct{}

// Read returns an error immediately.
func (errReader) Read([]byte) (int, error) { return 0, errors.New("read failed") }

// errWriter always returns an I/O error on Write.
type errWriter struct{}

// Write returns an error immediately.
func (errWriter) Write([]byte) (int, error) { return 0, errors.New("write failed") }
