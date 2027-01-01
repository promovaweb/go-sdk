package mautic

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// roundTripFunc adapts a function to http.RoundTripper for unit tests.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(r).
func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// ioNopCloser wraps s in an io.ReadCloser.
func ioNopCloser(s string) io.ReadCloser {
	return io.NopCloser(strings.NewReader(s))
}

// TestParseAPIErrorFormats verifies parsing of all three Mautic error formats.
func TestParseAPIErrorFormats(t *testing.T) {
	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

	// Format 1: Mautic REST v1 plural errors[].
	e1 := parseAPIError(
		http.StatusForbidden,
		http.Header{"Retry-After": {"10"}, "Set-Cookie": {"sid=secret"}},
		[]byte(`{"errors":[{"code":403,"message":"API disabled","type":"api_disabled","details":{}}]}`),
		"req-1",
		now,
	)
	if !errors.Is(e1, ErrForbidden) || !e1.HasCode("api_disabled") || e1.Message != "API disabled" || e1.RetryAfter != 10*time.Second || e1.Header.Get("Set-Cookie") != "" {
		t.Fatalf("format 1 failed: %+v", e1)
	}

	// Format 2: OAuth 2.0 error + error_description.
	e2 := parseAPIError(
		http.StatusBadRequest,
		http.Header{},
		[]byte(`{"error":"invalid_grant","error_description":"The access token provided has expired."}`),
		"req-2",
		now,
	)
	if !errors.Is(e2, ErrBadRequest) || !e2.HasCode("invalid_grant") || e2.Message != "The access token provided has expired." {
		t.Fatalf("format 2 failed: %+v", e2)
	}

	// Format 3a: Mautic legacy singular error object.
	e3a := parseAPIError(
		http.StatusUnauthorized,
		http.Header{},
		[]byte(`{"error":{"code":401,"message":"Invalid credentials"}}`),
		"req-3a",
		now,
	)
	if !errors.Is(e3a, ErrUnauthorized) || e3a.Code != "401" || e3a.Message != "Invalid credentials" {
		t.Fatalf("format 3a failed: %+v", e3a)
	}

	// Format 3b: RFC 7807 problem+json.
	e3b := parseAPIError(
		http.StatusConflict,
		http.Header{},
		[]byte(`{"type":"https://mautic.org/errors/conflict","title":"Conflict","detail":"Already exists"}`),
		"req-3b",
		now,
	)
	if !errors.Is(e3b, ErrConflict) || e3b.Code != "https://mautic.org/errors/conflict" || e3b.Message != "Already exists" {
		t.Fatalf("format 3b failed: %+v", e3b)
	}

	// Title fallback when detail is absent.
	e3c := parseAPIError(http.StatusNotFound, http.Header{}, []byte(`{"title":"Not Found"}`), "", now)
	if e3c.Message != "Not Found" {
		t.Fatalf("title fallback failed: %+v", e3c)
	}

	// Field map and string array error items.
	eMap := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"errors":{"email":["invalid","required"],"name":"too short","other":123}}`), "", now)
	if len(eMap.Errors) != 3 {
		t.Fatalf("map errors = %+v", eMap.Errors)
	}
	eArr := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"errors":["plain error", 123, {}, {"code":10,"description":"desc","field":"f"}]}`), "", now)
	if len(eArr.Errors) != 2 {
		t.Fatalf("array errors = %+v", eArr.Errors)
	}
	if got := parseErrorItems(jsonRaw(`null`)); got != nil {
		t.Fatalf("expected nil for null errors")
	}
	if got := parseErrorItems(jsonRaw(`123`)); got != nil {
		t.Fatalf("expected nil for numeric errors")
	}
	if got := parseErrorItems(jsonRaw(`[]`)); got != nil {
		t.Fatalf("expected nil for empty array errors")
	}
	if got := parseErrorItems(jsonRaw(`{}`)); got != nil {
		t.Fatalf("expected nil for empty map errors")
	}
	if got := parseErrorItems(jsonRaw(`[{}]`)); got != nil {
		t.Fatalf("expected nil for empty object item")
	}
	if got := parseErrorItems(jsonRaw(`{"a":123}`)); got != nil {
		t.Fatalf("expected nil for non-string map value")
	}

	// Nested error edge cases.
	var tmp APIError
	parseNestedErrorField(jsonRaw(`null`), &tmp)
	parseNestedErrorField(jsonRaw(`123`), &tmp)
	parseNestedErrorField(jsonRaw(`{"description":"nested desc"}`), &tmp)
	if tmp.Message != "nested desc" {
		t.Fatalf("nested description = %q", tmp.Message)
	}
}

// jsonRaw converts s to a byte slice for JSON parser tests.
func jsonRaw(s string) []byte { return []byte(s) }

// TestAcceptedWriteResponseAllMethods verifies ErrAcceptedWriteResponse on write methods.
func TestAcceptedWriteResponseAllMethods(t *testing.T) {
	// POST, PUT, PATCH, DELETE with empty / malformed / oversized 2xx body
	// return *AcceptedWriteError matching ErrAcceptedWriteResponse and preserve *Response.
	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		for _, tc := range []struct {
			name string
			code int
			body string
		}{
			{"empty", http.StatusOK, ""},
			{"204", http.StatusNoContent, ""},
			{"truncated", http.StatusCreated, `{"contact":`},
			{"too large", http.StatusOK, strings.Repeat("a", 200)},
		} {
			hc := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return &http.Response{
					StatusCode: tc.code,
					Header:     http.Header{"X-Request-Id": {"w-req-1"}, "Mautic-Version": {"7.3.0"}},
					Body:       ioNopCloser(tc.body),
				}, nil
			})}
			c, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc), WithMaxResponseBytes(64), WithRetry(DefaultRetryPolicy()))
			var out map[string]any
			resp, err := c.do(context.Background(), requestOptions{
				method:       method,
				pathSegments: []string{"api", "contacts", "new"},
			}, &out)
			if !errors.Is(err, ErrAcceptedWriteResponse) {
				t.Fatalf("%s/%s: err = %v, want ErrAcceptedWriteResponse", method, tc.name, err)
			}
			var awe *AcceptedWriteError
			if !errors.As(err, &awe) || awe.StatusCode != tc.code || awe.RequestID != "w-req-1" || awe.Unwrap() == nil {
				t.Fatalf("%s/%s: AcceptedWriteError = %+v", method, tc.name, awe)
			}
			if !strings.Contains(awe.Error(), "write accepted") || !strings.Contains(awe.Error(), "w-req-1") {
				t.Fatalf("unexpected Error() = %q", awe.Error())
			}
			if resp == nil || resp.StatusCode != tc.code || resp.RequestID != "w-req-1" || resp.ServerVersion != "7.3.0" {
				t.Fatalf("%s/%s: resp = %+v", method, tc.name, resp)
			}
		}
	}

	// Normal GET with bad JSON returns a normal decode error (NOT ErrAcceptedWriteResponse).
	hcGet := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: ioNopCloser(`{bad`)}, nil
	})}
	cGet, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcGet), WithRetry(NoRetry()))
	var out map[string]any
	if _, err := cGet.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "users", "self"}}, &out); err == nil || errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("GET bad JSON err = %v, must not be ErrAcceptedWriteResponse", err)
	}
	// Normal GET with empty body returns error (not ErrAcceptedWriteResponse).
	hcEmpty := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusNoContent, Header: http.Header{}, Body: ioNopCloser("")}, nil
	})}
	cEmpty, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcEmpty), WithRetry(NoRetry()))
	if _, err := cEmpty.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "users", "self"}}, &out); err == nil || errors.Is(err, ErrAcceptedWriteResponse) {
		t.Fatalf("GET empty err = %v", err)
	}
	// Normal GET with out == nil succeeds.
	if _, err := cEmpty.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "users", "self"}}, nil); err != nil {
		t.Fatalf("GET nil out err = %v", err)
	}
}

// TestRequestRetryAndHelpers verifies retry logic, redirects, and URL/JSON helpers.
func TestRequestRetryAndHelpers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var attempts atomic.Int32
		hc := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			n := attempts.Add(1)
			if n == 1 {
				return &http.Response{
					StatusCode: http.StatusTooManyRequests,
					Header:     http.Header{"Retry-After": {"1"}},
					Body:       ioNopCloser(`{"errors":[{"code":429,"message":"slow down"}]}`),
				}, nil
			}
			if n == 2 {
				h := http.Header{}
				h.Set("RateLimit-Reset", "1")
				return &http.Response{
					StatusCode: http.StatusTooManyRequests,
					Header:     h,
					Body:       ioNopCloser(`{"errors":[{"code":429,"message":"slow down"}]}`),
				}, nil
			}
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{},
				Body:       ioNopCloser(`{"id":1}`),
			}, nil
		})}
		c, _ := NewClient(
			WithBaseURL("https://mautic.example"),
			WithHTTPClient(hc),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 10 * time.Millisecond, MaxDelay: 5 * time.Second}),
		)
		var out map[string]any
		if _, err := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "users", "self"}}, &out); err != nil {
			t.Fatalf("retry success err = %v", err)
		}
		if attempts.Load() != 3 {
			t.Fatalf("attempts = %d, want 3", attempts.Load())
		}

		// Retry-After exceeding MaxDelay stops immediately.
		hcLong := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": {"60"}},
				Body:       ioNopCloser(`{}`),
			}, nil
		})}
		cLong, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcLong), WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: time.Second}))
		if _, err := cLong.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("long retry-after err = %v", err)
		}

		// RateLimit-Reset exceeding MaxDelay stops immediately.
		hcRL := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			h := http.Header{}
			h.Set("RateLimit-Reset", "60")
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     h,
				Body:       ioNopCloser(`{}`),
			}, nil
		})}
		cRL, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcRL), WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: time.Second}))
		if _, err := cRL.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); !errors.Is(err, ErrRateLimited) {
			t.Fatalf("long ratelimit-reset err = %v", err)
		}

		// Non-retryable 400 stops immediately even with MaxAttempts=3.
		hc400 := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusBadRequest, Header: http.Header{}, Body: ioNopCloser(`{}`)}, nil
		})}
		c400, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc400))
		if _, err := c400.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); !errors.Is(err, ErrBadRequest) {
			t.Fatalf("400 err = %v", err)
		}

		// Wait exceeding caller deadline returns error immediately.
		hc503 := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return &http.Response{StatusCode: http.StatusServiceUnavailable, Header: http.Header{"Retry-After": {"2"}}, Body: ioNopCloser(`{}`)}, nil
		})}
		c503, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hc503), WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Second, MaxDelay: 5 * time.Second}))
		dctx, dcancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer dcancel()
		if _, err := c503.do(dctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); !errors.Is(err, ErrServer) {
			t.Fatalf("deadline short-circuit err = %v", err)
		}

		// Retryable transport error retries and stops on non-retryable error.
		var netCalls atomic.Int32
		hcNet := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			if netCalls.Add(1) == 1 {
				return nil, tempNetErr{}
			}
			return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: ioNopCloser(`{}`)}, nil
		})}
		cNet, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcNet), WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: time.Millisecond, MaxDelay: time.Second}))
		if _, err := cNet.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); err != nil {
			t.Fatalf("net retry err = %v", err)
		}

		hcNonRetry := &http.Client{Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, errors.New("fatal")
		})}
		cNR, _ := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(hcNonRetry))
		if _, err := cNR.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "x"}}, &out); err == nil {
			t.Fatal("expected fatal error")
		}
	})

	// Context nil, canceled, bad path segment, unmarshalable body, auth error, redirects.
	c, _ := NewClient(WithBaseURL("https://mautic.example"))
	if _, err := c.do(nil, requestOptions{method: http.MethodGet}, nil); err == nil { //nolint:staticcheck // testing nil ctx
		t.Fatal("expected nil ctx error")
	}
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.do(cctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); err == nil {
		t.Fatal("expected canceled ctx error")
	}
	if _, err := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{".."}}, nil); err == nil {
		t.Fatal("expected bad path segment error")
	}
	if _, err := c.do(context.Background(), requestOptions{method: http.MethodPost, pathSegments: []string{"api"}, body: make(chan int)}, nil); err == nil {
		t.Fatal("expected marshal error")
	}

	// Auth error wrapper.
	cAuth, _ := NewClient(WithBaseURL("https://mautic.example"), WithAuth(BearerAuth(Secret{})))
	_, err := cAuth.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil)
	var ae *authError
	if !errors.As(err, &ae) || ae.Unwrap() == nil || !strings.Contains(ae.Error(), "authenticate") {
		t.Fatalf("authError = %v", err)
	}

	// Same-origin redirect up to 5 succeeds on GET; 6th fails.
	var redirCount atomic.Int32
	srvRedir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/loop" {
			http.Redirect(w, r, "/api/loop", http.StatusFound)
			return
		}
		if redirCount.Add(1) == 1 {
			http.Redirect(w, r, "/api/ok", http.StatusFound)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{}`))
	}))
	defer srvRedir.Close()
	cRedir, _ := NewClient(WithBaseURL(srvRedir.URL), WithRetry(NoRetry()))
	if _, err := cRedir.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "start"}}, nil); err != nil {
		t.Fatalf("same-origin GET redirect failed: %v", err)
	}
	if _, err := cRedir.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api", "loop"}}, nil); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("redirect loop err = %v, want errRedirectBlocked", err)
	}

	// Helper edge cases: sameOrigin, effectivePort, buildRequestURL, decodeJSON, extractRequestID.
	uHTTPS, _ := url.Parse("https://example.com")
	uHTTPS443, _ := url.Parse("https://example.com:443")
	uHTTP, _ := url.Parse("http://example.com:80")
	uOther, _ := url.Parse("https://other.com")
	if !sameOrigin(uHTTPS, uHTTPS443) || sameOrigin(uHTTPS, uHTTP) || sameOrigin(uHTTPS, uOther) || sameOrigin(nil, uHTTPS) {
		t.Fatal("unexpected sameOrigin results")
	}
	if effectivePort("ftp", "") != "" || effectivePort("http", "") != "80" {
		t.Fatal("unexpected effectivePort results")
	}
	if _, err := buildRequestURL(uHTTPS, nil, nil); err != nil {
		t.Fatalf("empty segments buildRequestURL: %v", err)
	}
	if u, err := buildRequestURL(uHTTPS, []string{"a/b"}, url.Values{"k": {"v"}}); err != nil || u.RawPath == "" {
		t.Fatalf("escaped segment buildRequestURL = (%v, %v)", u, err)
	}
	if err := decodeJSON(strings.NewReader(`{"a":1}{"b":2}`), &map[string]any{}); err == nil {
		t.Fatal("expected trailing JSON error")
	}
	if err := decodeJSON(strings.NewReader(`{"a":1} trailing`), &map[string]any{}); err == nil {
		t.Fatal("expected invalid trailing token error")
	}
	if extractRequestID(nil) != "" || extractRequestID(http.Header{"Request-Id": {"r2"}}) != "r2" {
		t.Fatal("unexpected extractRequestID results")
	}
	if _, err := readLimitedBody(errReader{}, 10); err == nil {
		t.Fatal("expected readLimitedBody error")
	}
	if got := truncateErrorBody(bytes.Repeat([]byte("a"), maxErrorBodyBytes+10)); len(got) != maxErrorBodyBytes {
		t.Fatalf("truncateErrorBody len = %d", len(got))
	}
	if got := truncateErrorBody(nil); got != nil {
		t.Fatalf("truncateErrorBody(nil) = %v", got)
	}
}

// errReader is an io.Reader that always fails.
type errReader struct{}

// Read always returns an error.
func (errReader) Read(_ []byte) (int, error) { return 0, errors.New("read failed") }
