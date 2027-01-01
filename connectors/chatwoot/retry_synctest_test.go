package chatwoot

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// roundTripFunc adapts a function into an http.RoundTripper for deterministic
// in-memory transport tests without network sockets.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip invokes f(req).
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// syntheticResponse creates an in-memory HTTP response with optional headers.
func syntheticResponse(status int, body string, hdrs map[string]string) *http.Response {
	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	for k, v := range hdrs {
		h.Set(k, v)
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// TestTransportRetryTimingWithSynctest deterministically verifies Retry-After,
// RateLimit-Reset, transient network backoff, deadline short-circuiting, and
// cancellation during retry wait using testing/synctest virtual time.
func TestTransportRetryTimingWithSynctest(t *testing.T) {
	t.Parallel()

	t.Run("retry-after honored then succeeds", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			var sawCustomHeader, sawPerReqHeader bool
			httpClient := &http.Client{
				Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
					if req.Header.Get("X-Client") == "yes" {
						sawCustomHeader = true
					}
					if req.Header.Get("X-Per-Req") == "1" {
						sawPerReqHeader = true
					}
					if attempts.Add(1) == 1 {
						return syntheticResponse(http.StatusServiceUnavailable, `{"error":"busy"}`, map[string]string{"Retry-After": "1"}), nil
					}
					return syntheticResponse(http.StatusOK, `{"id":1}`, nil), nil
				}),
			}
			c, err := NewClient(
				WithBaseURL("https://chat.example.com"),
				WithBearerToken(NewSecret("tok")),
				WithHTTPClient(httpClient),
				WithHeader("X-Client", "yes"),
				WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 10 * time.Millisecond, MaxDelay: 2 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			start := time.Now()
			var out map[string]int
			_, err = c.transport.do(context.Background(), requestOptions{
				method:       http.MethodGet,
				pathSegments: []string{"api", "v1", "test"},
				headers:      http.Header{"X-Per-Req": []string{"1"}},
			}, &out)
			if err != nil {
				t.Fatalf("expected retry success, got %v", err)
			}
			if attempts.Load() != 2 || out["id"] != 1 || !sawCustomHeader || !sawPerReqHeader {
				t.Fatalf("unexpected retry state: attempts=%d out=%v custom=%v perReq=%v", attempts.Load(), out, sawCustomHeader, sawPerReqHeader)
			}
			if elapsed := time.Since(start); elapsed < time.Second {
				t.Fatalf("expected Retry-After delay >= 1s, got %v", elapsed)
			}
		})
	})

	t.Run("429 RateLimit-Reset honored then succeeds", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			httpClient := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					if attempts.Add(1) == 1 {
						return syntheticResponse(http.StatusTooManyRequests, `{"error":"slow"}`, map[string]string{"RateLimit-Reset": "1"}), nil
					}
					return syntheticResponse(http.StatusOK, `{"ok":true}`, nil), nil
				}),
			}
			c, err := NewClient(
				WithBaseURL("https://chat.example.com"),
				WithBearerToken(NewSecret("tok")),
				WithHTTPClient(httpClient),
				WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 10 * time.Millisecond, MaxDelay: 2 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			start := time.Now()
			var out map[string]bool
			if _, err := c.transport.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, &out); err != nil {
				t.Fatalf("expected retry success, got %v", err)
			}
			if attempts.Load() != 2 || !out["ok"] || time.Since(start) < time.Second {
				t.Fatalf("unexpected 429 retry state: attempts=%d elapsed=%v", attempts.Load(), time.Since(start))
			}
		})
	})

	t.Run("transient network error retries with backoff", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			httpClient := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					if attempts.Add(1) == 1 {
						return nil, netOpErrStub{}
					}
					return syntheticResponse(http.StatusOK, `{"ok":true}`, nil), nil
				}),
			}
			c, err := NewClient(
				WithBaseURL("https://chat.example.com"),
				WithBearerToken(NewSecret("tok")),
				WithHTTPClient(httpClient),
				WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 50 * time.Millisecond, MaxDelay: 50 * time.Millisecond}),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			var out map[string]bool
			if _, err := c.transport.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, &out); err != nil {
				t.Fatalf("expected retry success after network glitch, got %v", err)
			}
			if attempts.Load() != 2 || !out["ok"] {
				t.Fatalf("want 2 attempts, got %d", attempts.Load())
			}
		})
	})

	t.Run("deadline shorter than wait returns apiErr immediately", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			httpClient := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					return syntheticResponse(http.StatusServiceUnavailable, `{"error":"down"}`, map[string]string{"Retry-After": "2"}), nil
				}),
			}
			c, err := NewClient(
				WithBaseURL("https://chat.example.com"),
				WithBearerToken(NewSecret("tok")),
				WithHTTPClient(httpClient),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 50 * time.Millisecond, MaxDelay: 5 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()
			start := time.Now()
			_, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil)
			if !errors.Is(err, ErrServer) {
				t.Fatalf("want ErrServer, got %v", err)
			}
			if elapsed := time.Since(start); elapsed >= 500*time.Millisecond {
				t.Fatalf("should have returned immediately without waiting, elapsed=%v", elapsed)
			}
		})
	})

	t.Run("deadline shorter than wait returns callErr immediately", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			httpClient := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					return nil, netOpErrStub{}
				}),
			}
			c, err := NewClient(
				WithBaseURL("https://chat.example.com"),
				WithBearerToken(NewSecret("tok")),
				WithHTTPClient(httpClient),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 2 * time.Second, MaxDelay: 2 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			// Keep trying with a tight deadline until backoff jitter exceeds remaining deadline.
			for range 20 {
				ctx, cancel := context.WithTimeout(context.Background(), 1*time.Millisecond)
				_, err = c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil)
				cancel()
				if err != nil && strings.Contains(err.Error(), "network glitch") {
					return
				}
			}
			t.Fatal("expected deadline short-circuit returning callErr")
		})
	})

	t.Run("context canceled during waitRetry returns retry canceled", func(t *testing.T) {
		t.Parallel()
		synctest.Test(t, func(t *testing.T) {
			httpClient := &http.Client{
				Transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
					return syntheticResponse(http.StatusServiceUnavailable, `{"error":"busy"}`, map[string]string{"Retry-After": "2"}), nil
				}),
			}
			c, err := NewClient(
				WithBaseURL("https://chat.example.com"),
				WithBearerToken(NewSecret("tok")),
				WithHTTPClient(httpClient),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 50 * time.Millisecond, MaxDelay: 5 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			done := make(chan error, 1)
			go func() {
				_, callErr := c.transport.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil)
				done <- callErr
			}()
			synctest.Wait()
			cancel()
			err = <-done
			if !errors.Is(err, context.Canceled) || !strings.Contains(err.Error(), "retry canceled") {
				t.Fatalf("want retry canceled wrapping context.Canceled, got %v", err)
			}
		})
	})
}

// TestRequestInternalGuards verifies request building, JSON decoding, error
// parsing limits, and defaultTransport fallback behavior.
func TestRequestInternalGuards(t *testing.T) {
	// Non-parallel because we temporarily replace http.DefaultTransport.
	orig := http.DefaultTransport
	http.DefaultTransport = roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, nil })
	tr := defaultTransport()
	http.DefaultTransport = orig
	if tr == nil {
		t.Fatal("defaultTransport returned nil fallback")
	}

	// buildRequestURL with empty base path and no segments produces "/".
	baseNoPath, _ := url.Parse("https://chat.example.com")
	u, err := buildRequestURL(baseNoPath, nil, nil)
	if err != nil || u.Path != "/" || u.RawPath != "" {
		t.Fatalf("buildRequestURL empty: u=%v err=%v", u, err)
	}

	// decodeJSON rejects malformed trailing tokens.
	var dst map[string]int
	if err := decodeJSON(strings.NewReader(`{"id":1} invalid`), &dst); err == nil || !strings.Contains(err.Error(), "trailing data") {
		t.Fatalf("expected trailing data error, got %v", err)
	}

	// parseNestedErrorField ignores non-object and malformed object values.
	ae := &APIError{}
	parseNestedErrorField([]byte(`123`), ae)
	parseNestedErrorField([]byte(`{bad`), ae)
	if ae.Message != "" || ae.Code != "" {
		t.Fatalf("expected unchanged APIError, got %+v", ae)
	}

	// parseErrorItemsMap caps both across keys and inside a single key's array.
	var mapParts []string
	for i := range maxErrorItems + 5 {
		mapParts = append(mapParts, `"f`+strconv.Itoa(i)+`":"err"`)
	}
	if items := parseErrorItemsMap([]byte("{" + strings.Join(mapParts, ",") + "}")); len(items) != maxErrorItems {
		t.Fatalf("want %d map items across keys, got %d", maxErrorItems, len(items))
	}
	arrVals := make([]string, maxErrorItems+5)
	for i := range arrVals {
		arrVals[i] = `"msg"`
	}
	if items := parseErrorItemsMap([]byte(`{"email":[` + strings.Join(arrVals, ",") + `]}`)); len(items) != maxErrorItems {
		t.Fatalf("want %d map items inside array, got %d", maxErrorItems, len(items))
	}

	// transport.do handles MaxAttempts < 1, already-canceled ctx, and invalid HTTP method.
	c, _ := NewClient(
		WithBaseURL("https://chat.example.com"),
		WithBearerToken(NewSecret("tok")),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return syntheticResponse(http.StatusOK, `{}`, nil), nil
		})}),
	)
	c.transport.retry.MaxAttempts = 0
	if _, err := c.transport.do(context.Background(), requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); err != nil {
		t.Fatalf("MaxAttempts=0 should default to 1 and succeed: %v", err)
	}
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.transport.do(cctx, requestOptions{method: http.MethodGet, pathSegments: []string{"api"}}, nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled on pre-canceled ctx, got %v", err)
	}
	if _, err := c.transport.do(context.Background(), requestOptions{method: "BAD\nMETHOD", pathSegments: []string{"api"}}, nil); err == nil || !strings.Contains(err.Error(), "build request") {
		t.Fatalf("expected build request error, got %v", err)
	}

	// doMultipart and doDownload build-request error and transport/decode errors.
	if _, err := c.transport.doMultipart(context.Background(), "BAD\nMETHOD", []string{"api"}, nil, nil, nil); err == nil || !strings.Contains(err.Error(), "build multipart request") {
		t.Fatalf("expected build multipart request error, got %v", err)
	}
	badJSONClient, _ := NewClient(
		WithBaseURL("https://chat.example.com"),
		WithBearerToken(NewSecret("tok")),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return syntheticResponse(http.StatusOK, `{bad-json`, nil), nil
		})}),
	)
	var out map[string]any
	if _, err := badJSONClient.transport.doMultipart(context.Background(), http.MethodPost, []string{"api"}, nil, nil, &out); !errors.Is(err, ErrWriteResponseUnreadable) {
		t.Fatalf("expected ErrWriteResponseUnreadable on bad multipart JSON response, got %v", err)
	}
	errClient, _ := NewClient(
		WithBaseURL("https://chat.example.com"),
		WithBearerToken(NewSecret("tok")),
		WithHTTPClient(&http.Client{Transport: roundTripFunc(func(*http.Request) (*http.Response, error) {
			return nil, errors.New("dial tcp refused")
		})}),
	)
	if _, err := errClient.transport.doDownload(context.Background(), []string{"api"}, nil, "", &bytes.Buffer{}, 0); err == nil || !strings.Contains(err.Error(), "dial tcp refused") {
		t.Fatalf("expected transport error from doDownload, got %v", err)
	}
	badURLTransport := *c.transport
	badURLTransport.baseURL = &url.URL{Scheme: "http", Host: "bad\x7fhost"}
	if _, err := badURLTransport.doDownload(context.Background(), []string{"api"}, nil, "", &bytes.Buffer{}, 0); err == nil || !strings.Contains(err.Error(), "build download request") {
		t.Fatalf("expected build download request error, got %v", err)
	}
}
