package orkesio

import (
	"bytes"
	"context"
	"encoding/json"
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

// testItem is a minimal fixture type used by pagination tests.
type testItem struct {
	// ID is the fixture item identifier.
	ID string `json:"id"`
}

// roundTripFunc adapts a function to [http.RoundTripper] for tests.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(req).
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// TestDoSuccessAndLogging verifies successful requests, custom headers, and debug logging.
func TestDoSuccessAndLogging(t *testing.T) {
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Extra") != "ok" {
			t.Errorf("missing X-Extra header")
		}
		w.Header().Set("X-Request-Id", "req_123")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"info":"Server health check completed","status":{"server_status":"running"}}`))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithHeader("X-Extra", "ok"),
		WithLogger(logger),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	st, resp, err := c.Server.Status(context.Background())
	if err != nil {
		t.Fatalf("Server.Status: %v", err)
	}
	if st.Status == nil || st.Status.ServerStatus != "running" || resp.RequestID != "req_123" {
		t.Fatalf("got st=%+v resp=%+v", st, resp)
	}
	if !strings.Contains(logBuf.String(), "req_123") {
		t.Fatalf("expected request_id in log: %s", logBuf.String())
	}
}

// TestDoRetriesSafeMethodsAndRespectsRetryAfter verifies retries on safe GET requests.
func TestDoRetriesSafeMethodsAndRespectsRetryAfter(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if hits.Add(1) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"error":"rate_limited","message":"slow down"}`))
			return
		}
		_, _ = w.Write([]byte(`{"info":"Server health check completed","status":{"server_status":"running"}}`))
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 50 * time.Millisecond}),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	st, _, err := c.Server.Status(context.Background())
	if err != nil || st.Status == nil || st.Status.ServerStatus != "running" || hits.Load() != 2 {
		t.Fatalf("got st=%+v err=%v hits=%d", st, err, hits.Load())
	}
}

// TestDoErrorsAndEdgeCases verifies error parsing, size limits, and redirect rules.
func TestDoErrorsAndEdgeCases(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/empty":
			w.WriteHeader(http.StatusNoContent)
		case "/trailing":
			_, _ = w.Write([]byte(`{"status":"ok"} extra`))
		case "/large":
			_, _ = w.Write([]byte(strings.Repeat("a", 2048)))
		case "/err-field":
			w.Header().Set("Request-Id", "rid_456")
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_request","field":"inboxid","message":"missing inboxid"}`))
		case "/err-501":
			w.WriteHeader(http.StatusNotImplemented)
			_, _ = w.Write([]byte(`{"error":"unsupported_for_channel","message":"not supported"}`))
		case "/redir-ok":
			http.Redirect(w, r, "/status", http.StatusFound)
		case "/redir-cross":
			http.Redirect(w, r, "https://other.example.com/status", http.StatusFound)
		case "/redir-loop":
			http.Redirect(w, r, "/redir-loop", http.StatusFound)
		default:
			_, _ = w.Write([]byte(`{"info":"Server health check completed","status":{"server_status":"running"}}`))
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithMaxResponseBytes(1024),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Nil context
	if _, doErr := c.do(nil, requestOptions{method: http.MethodGet, pathSegments: []string{"status"}, auth: authNone}, nil); doErr == nil { //nolint:staticcheck // testing nil ctx
		t.Fatal("nil ctx succeeded")
	}

	// Canceled context
	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	if _, doErr := c.do(canceled, requestOptions{method: http.MethodGet, pathSegments: []string{"status"}, auth: authNone}, nil); !errors.Is(doErr, context.Canceled) {
		t.Fatalf("canceled = %v", doErr)
	}

	// Invalid path segment
	if _, doErr := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{".."}, auth: authNone}, nil); doErr == nil {
		t.Fatal(".. segment succeeded")
	}

	// Unmarshalable body
	if _, doErr := c.do(context.Background(), requestOptions{method: http.MethodPost, pathSegments: []string{"status"}, body: make(chan int), auth: authNone}, nil); doErr == nil {
		t.Fatal("unmarshalable body succeeded")
	}

	// Empty 204 body when output expected
	var out ServerStatus
	if _, doErr := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"empty"}, auth: authNone}, &out); doErr == nil {
		t.Fatal("empty 204 into out succeeded")
	}

	// Trailing data after JSON
	if _, doErr := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"trailing"}, auth: authNone}, &out); doErr == nil {
		t.Fatal("trailing JSON succeeded")
	}

	// Response too large
	if _, doErr := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"large"}, auth: authNone}, &out); !errors.Is(doErr, ErrResponseTooLarge) {
		t.Fatalf("large = %v, want ErrResponseTooLarge", doErr)
	}

	// Error with field & Request-Id
	_, err = c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"err-field"}, auth: authNone}, &out)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Field != "inboxid" || apiErr.Code != "invalid_request" || apiErr.RequestID != "rid_456" {
		t.Fatalf("err-field = %v", err)
	}
	if !strings.Contains(apiErr.Error(), "[inboxid]") {
		t.Fatalf("Error() missing field: %q", apiErr.Error())
	}

	// 501 ErrNotImplemented
	_, err = c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"err-501"}, auth: authNone}, &out)
	if !errors.Is(err, ErrNotImplemented) {
		t.Fatalf("err-501 = %v, want ErrNotImplemented", err)
	}

	// Same-origin GET redirect allowed
	if _, err := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"redir-ok"}, auth: authNone}, &out); err != nil {
		t.Fatalf("same-origin GET redirect failed: %v", err)
	}

	// Cross-origin redirect blocked
	if _, err := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"redir-cross"}, auth: authNone}, &out); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("cross-origin redirect = %v, want errRedirectBlocked", err)
	}

	// Redirect loop stopped
	if _, err := c.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"redir-loop"}, auth: authNone}, &out); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("redirect loop = %v, want errRedirectBlocked", err)
	}
}

// TestRequestHelpersCoverage verifies internal URL, header, and JSON helper edge cases.
func TestRequestHelpersCoverage(t *testing.T) {
	if sameOrigin(nil, nil) {
		t.Fatal("sameOrigin(nil, nil) = true")
	}
	u1, _ := url.Parse("https://example.orkesio.dev:443/a")
	u2, _ := url.Parse("https://example.orkesio.dev/b")
	if !sameOrigin(u1, u2) {
		t.Fatal("expected sameOrigin for explicit and default 443")
	}
	if effectivePort("ftp", "") != "" || effectivePort("http", "") != "80" {
		t.Fatal("unexpected effectivePort")
	}
	if extractRequestID(nil) != "" {
		t.Fatal("extractRequestID(nil) != empty")
	}
	if truncateErrorBody(nil) != nil {
		t.Fatal("truncateErrorBody(nil) != nil")
	}
	if len(truncateErrorBody(make([]byte, maxErrorBodyBytes+10))) != maxErrorBodyBytes {
		t.Fatal("truncateErrorBody did not cap")
	}
	if parseJSONCode(json.RawMessage(`42`)) != "42" {
		t.Fatal("parseJSONCode numeric failed")
	}
	if parseJSONCode(json.RawMessage(`true`)) != "" {
		t.Fatal("parseJSONCode bool should be empty")
	}
	if !errors.Is((&authError{err: ErrMissingToken}).Unwrap(), ErrMissingToken) {
		t.Fatal("authError.Unwrap failed")
	}
	if !strings.Contains((&authError{err: ErrMissingToken}).Error(), "inbox token is required") {
		t.Fatal("authError.Error unexpected")
	}
	drainAndClose(nil)
	drainAndClose(io.NopCloser(strings.NewReader("abc")))
}
