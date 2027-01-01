package todoist

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestRequestRetriesRedirectsAndC2WriteUnreadable exercises:
// - GET retries on 429 (honoring error_extra.retry_after and RateLimit-Reset)
// - POST/PUT/DELETE never retry and never follow redirects
// - C2: write 2xx with empty/invalid/oversized body returns ErrWriteResponseUnreadable + *Response
// - Debug logging never leaks credentials
func TestRequestRetriesRedirectsAndC2WriteUnreadable(t *testing.T) {
	t.Parallel()

	var getAttempts, postAttempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/retry_extra":
			if getAttempts.Add(1) == 1 {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"error":"slow down","error_code":429,"error_tag":"RATE_LIMITED","http_code":429,"error_extra":{"retry_after":0}}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"ok"}`))
		case "/api/v1/retry_rl":
			w.Header().Set("RateLimit-Reset", "10")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit"}`))
		case "/api/v1/retry_ra_big":
			w.Header().Set("Retry-After", "60")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate limit"}`))
		case "/api/v1/retry_503":
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"down"}`))
		case "/api/v1/write_fail":
			postAttempts.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"error":"down"}`))
		case "/api/v1/write_redir":
			http.Redirect(w, r, "/api/v1/tasks", http.StatusTemporaryRedirect)
		case "/api/v1/get_redir":
			http.Redirect(w, r, "/api/v1/get_target", http.StatusFound)
		case "/api/v1/get_target":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"after_redir"}`))
		case "/api/v1/write_empty":
			w.Header().Set("X-Request-Id", "req-empty")
			w.WriteHeader(http.StatusOK)
		case "/api/v1/write_badjson":
			w.Header().Set("X-Request-Id", "req-badjson")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{not-json`))
		case "/api/v1/write_trailing":
			w.Header().Set("X-Request-Id", "req-trail")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"id":"1"} {"extra":2}`))
		case "/api/v1/write_big":
			w.Header().Set("X-Request-Id", "req-big")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(bytes.Repeat([]byte("a"), 2048))
		case "/api/v1/get_empty":
			w.WriteHeader(http.StatusOK)
		case "/api/v1/get_badjson":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{bad`))
		case "/api/v1/get_big":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(bytes.Repeat([]byte("a"), 2048))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithToken(NewSecret("tok_secret_log_123456")),
		WithHeader("X-Extra", "val"),
		WithLogger(logger),
		WithMaxResponseBytes(128),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 0, MaxDelay: time.Second}),
	)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	// GET retries on 429 and succeeds on attempt 2.
	var res map[string]string
	if _, err := c.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "retry_extra"}}, &res); err != nil || res["id"] != "ok" {
		t.Fatalf("retry_extra = (%v, %v)", res, err)
	}
	// Debug log must NOT contain bearer token.
	if strings.Contains(logBuf.String(), "tok_secret_log_123456") {
		t.Fatalf("token leaked into debug log: %s", logBuf.String())
	}

	// Retry-After > MaxDelay and RateLimit-Reset > MaxDelay stop immediately.
	if _, err := c.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "retry_ra_big"}}, &res); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("retry_ra_big = %v", err)
	}
	if _, err := c.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "retry_rl"}}, &res); !errors.Is(err, ErrRateLimited) {
		t.Fatalf("retry_rl = %v", err)
	}

	// POST never retries on 503.
	if _, err := c.do(ctx, requestOptions{method: http.MethodPost, pathSegments: []string{"api", "v1", "write_fail"}, body: map[string]string{"a": "b"}}, &res); !errors.Is(err, ErrServer) || postAttempts.Load() != 1 {
		t.Fatalf("POST retry = (%v, attempts=%d)", err, postAttempts.Load())
	}

	// POST never follows redirects; GET follows same-origin redirects.
	if _, err := c.do(ctx, requestOptions{method: http.MethodPost, pathSegments: []string{"api", "v1", "write_redir"}}, &res); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("POST redirect = %v, want errRedirectBlocked", err)
	}
	if _, err := c.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "get_redir"}}, &res); err != nil || res["id"] != "after_redir" {
		t.Fatalf("GET redirect = (%v, %v)", res, err)
	}

	// C2: Write 2xx unreadable body returns ErrWriteResponseUnreadable + *Response.
	for _, tc := range []struct {
		path  string
		reqID string
	}{
		{"write_empty", "req-empty"},
		{"write_badjson", "req-badjson"},
		{"write_trailing", "req-trail"},
		{"write_big", "req-big"},
	} {
		resp, err := c.do(ctx, requestOptions{method: http.MethodPost, pathSegments: []string{"api", "v1", tc.path}}, &res)
		if !errors.Is(err, ErrWriteResponseUnreadable) {
			t.Errorf("%s: err = %v, want ErrWriteResponseUnreadable", tc.path, err)
		}
		if resp == nil || resp.StatusCode != http.StatusOK || resp.RequestID != tc.reqID {
			t.Errorf("%s: resp = %+v, want status 200 reqID %q", tc.path, resp, tc.reqID)
		}
	}

	// GET unreadable body returns normal error (NOT ErrWriteResponseUnreadable).
	for _, p := range []string{"get_empty", "get_badjson", "get_big"} {
		_, err := c.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", p}}, &res)
		if err == nil || errors.Is(err, ErrWriteResponseUnreadable) {
			t.Errorf("%s: unexpected err = %v", p, err)
		}
	}

	// Nil context, canceled context, unmarshalable body, invalid path segment.
	if _, err := c.do(nil, requestOptions{method: http.MethodGet}, nil); err == nil { //nolint:staticcheck // test nil ctx
		t.Fatal("expected nil ctx error")
	}
	canceledCtx, cancel := context.WithCancel(ctx)
	cancel()
	if _, err := c.do(canceledCtx, requestOptions{method: http.MethodGet}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled ctx = %v", err)
	}
	if _, err := c.do(ctx, requestOptions{method: http.MethodPost, body: make(chan int)}, nil); err == nil {
		t.Fatal("expected marshal error")
	}
	if _, err := c.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{".."}}, nil); err == nil {
		t.Fatal("expected invalid segment error")
	}

	// Deadline shorter than Retry-After stops immediately.
	shortCtx, shortCancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer shortCancel()
	cSlow, _ := NewClient(WithBaseURL(srv.URL), WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 2 * time.Second, MaxDelay: 5 * time.Second}))
	if _, err := cSlow.do(shortCtx, requestOptions{method: http.MethodGet, pathSegments: []string{"api", "v1", "retry_503"}}, &res); !errors.Is(err, ErrServer) {
		t.Fatalf("short deadline retry = %v", err)
	}
}

// TestRequestInternalHelpers covers redirect rules, URL building, and JSON
// decoding edge cases directly.
func TestRequestInternalHelpers(t *testing.T) {
	t.Parallel()

	// checkSameOriginRedirect rules.
	uA, _ := url.Parse("https://api.todoist.com/api/v1/tasks")
	uB, _ := url.Parse("https://evil.example/api/v1/tasks")
	uHTTP, _ := url.Parse("http://api.todoist.com/api/v1/tasks")
	reqA, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, uA.String(), nil)
	reqB, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, uB.String(), nil)
	reqPost, _ := http.NewRequestWithContext(t.Context(), http.MethodPost, uA.String(), nil)

	if err := checkSameOriginRedirect(reqA, nil); err != nil {
		t.Fatalf("empty via error = %v", err)
	}
	if err := checkSameOriginRedirect(reqA, make([]*http.Request, maxRedirects+1)); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("too many redirects = %v", err)
	}
	if err := checkSameOriginRedirect(reqB, []*http.Request{reqA}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("cross-origin redirect = %v", err)
	}
	if err := checkSameOriginRedirect(reqA, []*http.Request{reqPost}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("POST->GET downgrade = %v", err)
	}

	if sameOrigin(nil, uA) || sameOrigin(uA, uHTTP) || !sameOrigin(uA, uA) {
		t.Fatal("sameOrigin failed")
	}
	if effectivePort("https", "") != "443" || effectivePort("http", "") != "80" || effectivePort("ftp", "") != "" || effectivePort("https", "8443") != "8443" {
		t.Fatal("effectivePort failed")
	}
	if !methodHasBody(http.MethodPut) || methodHasBody(http.MethodGet) {
		t.Fatal("methodHasBody failed")
	}
	if !isWriteOperation(requestOptions{method: http.MethodGet, sideEffecting: true}) {
		t.Fatal("sideEffecting GET must be treated as write")
	}

	// buildRequestURL edge cases (empty segments, encoded slash, base path).
	baseWithPath, _ := url.Parse("https://api.todoist.com/prefix")
	u1, err := buildRequestURL(baseWithPath, []string{"a/b"}, url.Values{"k": []string{"v"}})
	if err != nil || u1.RawPath == "" || u1.RawQuery != "k=v" {
		t.Fatalf("buildRequestURL(encoded) = (%v, %v)", u1, err)
	}
	baseRoot, _ := url.Parse("https://api.todoist.com")
	u2, err := buildRequestURL(baseRoot, nil, nil)
	if err != nil || u2.Path != "/" {
		t.Fatalf("buildRequestURL(empty) = (%v, %v)", u2, err)
	}

	// decodeJSON trailing syntax error.
	var dst map[string]any
	if err := decodeJSON(strings.NewReader(`{"a":1} ???`), &dst); err == nil {
		t.Fatal("expected trailing garbage error")
	}

	// readLimitedBody read error.
	if _, err := readLimitedBody(errReader{err: io.ErrUnexpectedEOF}, 10); err == nil {
		t.Fatal("expected read error")
	}

	// authError formatting and Unwrap.
	inner := errors.New("todoist: bad creds")
	ae := &authError{err: inner}
	if !errors.Is(ae, inner) || !strings.Contains(ae.Error(), "bad creds") {
		t.Fatalf("authError = %q", ae.Error())
	}
}
