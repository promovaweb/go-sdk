package todoist

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestAPIErrorParsingAndSentinels verifies Todoist API v1 JSON errors,
// error_extra.retry_after, OAuth RFC 6749 errors, multi-error payloads,
// HasCode, Error formatting, and sentinel matching via errors.Is.
func TestAPIErrorParsingAndSentinels(t *testing.T) {
	t.Parallel()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	// Todoist v1 error with error_extra.retry_after and event_id.
	hdr := http.Header{"Set-Cookie": []string{"sid=1"}, "X-Request-Id": []string{"req-1"}}
	body := []byte(`{"error":"Task not found","error_code":478,"error_tag":"NOT_FOUND","http_code":404,"error_extra":{"event_id":"ev123","retry_after":4}}`)
	e := buildAPIError(http.StatusNotFound, hdr, body, "req-1", now, nil)
	if !errors.Is(e, ErrNotFound) || !e.HasCode("478") || !e.HasCode("NOT_FOUND") || e.HasCode("") {
		t.Fatalf("Todoist APIError = %+v", e)
	}
	if e.EventID != "ev123" || e.RetryAfter != 4*time.Second {
		t.Fatalf("extra fields: event=%q retry=%v", e.EventID, e.RetryAfter)
	}
	if e.Header.Get("Set-Cookie") != "" {
		t.Fatal("Set-Cookie must be stripped from APIError.Header")
	}
	if !strings.Contains(e.Error(), "NOT_FOUND") || !strings.Contains(e.Error(), "req-1") {
		t.Fatalf("Error() = %q", e.Error())
	}

	// Nil receiver HasCode returns false.
	var nilErr *APIError
	if nilErr.HasCode("478") {
		t.Fatal("nil APIError.HasCode must be false")
	}

	// All sentinel status codes.
	sentinels := []struct {
		status int
		target error
	}{
		{http.StatusBadRequest, ErrBadRequest},
		{http.StatusUnauthorized, ErrUnauthorized},
		{http.StatusForbidden, ErrForbidden},
		{http.StatusNotFound, ErrNotFound},
		{http.StatusConflict, ErrConflict},
		{http.StatusUnprocessableEntity, ErrUnprocessableEntity},
		{http.StatusTooManyRequests, ErrRateLimited},
		{http.StatusInternalServerError, ErrServer},
	}
	for _, tc := range sentinels {
		ae := &APIError{StatusCode: tc.status}
		if !errors.Is(ae, tc.target) {
			t.Errorf("status %d did not match %v", tc.status, tc.target)
		}
		if errors.Is(ae, errors.New("other")) {
			t.Errorf("status %d matched unrelated error", tc.status)
		}
	}

	// OAuth RFC 6749 error format + Retry-After header.
	oauthHdr := http.Header{"Retry-After": []string{"7"}}
	oe := buildAPIError(http.StatusBadRequest, oauthHdr, []byte(`{"error":"invalid_grant","error_description":"code expired"}`), "", now, nil)
	if oe.Code != "invalid_grant" || oe.Message != "code expired" || oe.RetryAfter != 7*time.Second {
		t.Fatalf("OAuth APIError = %+v", oe)
	}

	// Multi-error array (objects + strings + cap + summary truncation).
	multiBody := []byte(`{"errors":[{"code":"c1","field":"name","description":"bad"},{"code":"c2","message":"m2"},"plain",{"field":"f3","description":"d3"},123,{}]}`)
	me := buildAPIError(http.StatusUnprocessableEntity, nil, multiBody, "", now, nil)
	if len(me.Errors) != 4 || !me.HasCode("c2") || !strings.Contains(me.Error(), "(+1 more)") {
		t.Fatalf("multi APIError = %+v, str=%q", me, me.Error())
	}

	// Multi-error map (string and string array).
	mapBody := []byte(`{"errors":{"a":"err_a","b":["err_b1","err_b2"],"c":123}}`)
	mpe := buildAPIError(http.StatusUnprocessableEntity, nil, mapBody, "", now, nil)
	if len(mpe.Errors) != 3 {
		t.Fatalf("map APIError = %+v", mpe)
	}

	// Single error item fallback when top-level code/message are empty.
	single := &APIError{StatusCode: 400, Errors: []ErrorItem{{Field: "email", Description: "invalid"}}}
	if !strings.Contains(single.Error(), "email: invalid") {
		t.Fatalf("single item Error() = %q", single.Error())
	}

	// Long error message truncation + UTF-8 rune boundary + control char sanitization.
	longMsg := strings.Repeat("é", 400) + "\r\n\tline2"
	le := &APIError{StatusCode: 500, Message: longMsg, RequestID: "r\n1"}
	if len(le.Error()) > maxErrorStringBytes || strings.ContainsAny(le.Error(), "\r\n") {
		t.Fatalf("Error() not bounded/sanitized: len=%d str=%q", len(le.Error()), le.Error())
	}
	if truncateUTF8("abcdef", 0) != "" || truncateUTF8("abcdef", 2) != ".." {
		t.Fatal("truncateUTF8 edge cases failed")
	}

	// parseJSONRetryAfter edge cases.
	if d, ok := parseJSONRetryAfter([]byte(`"5"`)); !ok || d != 5*time.Second {
		t.Fatalf("string retry_after = (%v, %v)", d, ok)
	}
	if d, ok := parseJSONRetryAfter([]byte(`999999999999999`)); !ok || d != time.Duration(1<<63-1) {
		t.Fatalf("overflow retry_after = (%v, %v)", d, ok)
	}
	if _, ok := parseJSONRetryAfter([]byte(`-1`)); ok {
		t.Fatal("negative retry_after")
	}
	if _, ok := parseJSONRetryAfter([]byte(`null`)); ok {
		t.Fatal("null retry_after")
	}
	if _, ok := parseJSONRetryAfter([]byte(`{}`)); ok {
		t.Fatal("object retry_after")
	}

	// parseErrorItems edge cases.
	if parseErrorItems([]byte(`null`)) != nil || parseErrorItems([]byte(`123`)) != nil || parseErrorItems([]byte(`[]`)) != nil || parseErrorItems([]byte(`{}`)) != nil || parseErrorItems([]byte(`[{}]`)) != nil || parseErrorItems([]byte(`{"a":1}`)) != nil {
		t.Fatal("expected nil for empty/invalid error items")
	}
	// parseJSONCode & parseJSONString edge cases.
	if parseJSONCode([]byte(`"abc"`)) != "abc" || parseJSONCode([]byte(`-1`)) != "-1" || parseJSONCode([]byte(`true`)) != "" || parseJSONCode(nil) != "" {
		t.Fatal("parseJSONCode edge cases failed")
	}
	if parseJSONString([]byte(`"bad`)) != "" {
		t.Fatal("parseJSONString malformed")
	}
	// truncateErrorBody over maxErrorBodyBytes.
	big := make([]byte, maxErrorBodyBytes+10)
	if len(truncateErrorBody(big)) != maxErrorBodyBytes {
		t.Fatal("truncateErrorBody did not cap")
	}
	// extractRequestID fallback.
	if extractRequestID(nil) != "" || extractRequestID(http.Header{"Request-Id": []string{"r2"}}) != "r2" {
		t.Fatal("extractRequestID failed")
	}
	// sanitizeURLError and stripURLSensitive.
	if sanitizeURLError(errors.New("plain")).Error() != "plain" {
		t.Fatal("sanitizeURLError altered non-url error")
	}
	ue := &url.Error{Op: "Get", URL: "https://user:pass@api.todoist.com/v1?secret=1#frag", Err: errors.New("dial")}
	san := sanitizeURLError(ue)
	if strings.Contains(san.Error(), "pass") || strings.Contains(san.Error(), "secret") || strings.Contains(san.Error(), "frag") {
		t.Fatalf("sanitizeURLError leaked sensitive URL parts: %v", san)
	}
	if stripURLSensitive("://bad?secret=1") != "://bad" || stripURLSensitive("://bad") != "://bad" {
		t.Fatal("stripURLSensitive fallback failed")
	}
}

// TestS6CredentialEchoRedaction proves S6 Part A: echoed Bearer tokens,
// URL-escaped secrets, Basic auth blobs/passwords, and body Secrets >= 6 chars
// are replaced with "[REDACTED]" across Message, Code, ErrorTag, EventID,
// Errors, RequestID, and Body; short secrets (<6 chars) are left untouched.
func TestS6CredentialEchoRedaction(t *testing.T) {
	t.Parallel()

	bearer := "tok_super_secret+value/123"
	basicPass := "basic_pass_secret_99"
	bodySec := "body_secret_token_88"
	shortSec := "abc" // < 6 chars: must NOT be replaced

	basicBlob := base64.StdEncoding.EncodeToString([]byte("cid:" + basicPass))
	reqBearer, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.todoist.com/api/v1/tasks", nil)
	reqBearer.Header.Set("Authorization", "Bearer "+bearer)
	secrets := collectRequestSecrets(reqBearer, []Secret{NewSecret(bodySec), NewSecret(shortSec)})

	reqBasic, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.todoist.com/oauth/access_token", nil)
	reqBasic.Header.Set("Authorization", "Basic "+basicBlob)
	secrets = append(secrets, collectRequestSecrets(reqBasic, nil)...)

	escapedBearer := url.QueryEscape(bearer)
	echoBody := []byte(`{
		"error": "invalid ` + bearer + ` and ` + escapedBearer + ` and ` + bodySec + ` and ` + basicPass + ` and ` + basicBlob + ` keep ` + shortSec + `",
		"error_code": "` + bearer + `",
		"error_tag": "TAG_` + bodySec + `",
		"error_extra": {"event_id": "ev_` + basicPass + `"},
		"errors": [{"code": "` + bodySec + `", "field": "` + bearer + `", "description": "echo ` + basicPass + `"}]
	}`)

	apiErr := buildAPIError(http.StatusUnauthorized, nil, echoBody, "req_"+bearer, time.Now(), secrets)

	for _, leaked := range []string{bearer, escapedBearer, basicPass, basicBlob, bodySec} {
		if strings.Contains(apiErr.Message, leaked) ||
			strings.Contains(apiErr.Code, leaked) ||
			strings.Contains(apiErr.ErrorTag, leaked) ||
			strings.Contains(apiErr.EventID, leaked) ||
			strings.Contains(apiErr.RequestID, leaked) ||
			strings.Contains(string(apiErr.Body), leaked) ||
			strings.Contains(apiErr.Error(), leaked) {
			t.Fatalf("secret %q leaked in APIError: %+v / body=%s", leaked, apiErr, string(apiErr.Body))
		}
		for _, item := range apiErr.Errors {
			if strings.Contains(item.Code, leaked) || strings.Contains(item.Field, leaked) || strings.Contains(item.Description, leaked) {
				t.Fatalf("secret %q leaked in ErrorItem: %+v", leaked, item)
			}
		}
	}
	if !strings.Contains(apiErr.Message, "keep "+shortSec) {
		t.Fatalf("short secret (<6 chars) should not be redacted: %q", apiErr.Message)
	}
}
