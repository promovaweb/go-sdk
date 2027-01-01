package asaas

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
	"testing/synctest"
	"time"
)

// roundTripFunc adapts a function to [http.RoundTripper] for deterministic
// in-memory HTTP tests.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip implements [http.RoundTripper].
func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

// jsonHTTPResponse builds an in-memory [*http.Response] with JSON body and
// optional headers.
func jsonHTTPResponse(status int, body string, header http.Header) *http.Response {
	h := make(http.Header)
	h.Set("Content-Type", "application/json")
	for k, vals := range header {
		h[k] = append([]string(nil), vals...)
	}
	return &http.Response{
		StatusCode: status,
		Header:     h,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

// testItem is a generic JSON resource used by core transport and pagination
// tests so they do not depend on the example resource.
type testItem struct {
	// ID identifies the test item.
	ID string `json:"id"`
	// Name is the display name of the test item.
	Name string `json:"name"`
}

// testGetItem fetches a [testItem] by id through [Client.do].
func testGetItem(ctx context.Context, c *Client, id string) (testItem, *Response, error) {
	var out testItem
	resp, err := c.do(ctx, requestOptions{
		method:       http.MethodGet,
		pathSegments: []string{"items", id},
	}, &out)
	if err != nil {
		return testItem{}, resp, err
	}
	return out, resp, nil
}

// testPostItem sends a POST request with body and an optional custom trace
// header through [Client.do].
func testPostItem(ctx context.Context, c *Client, traceID string, body any) (testItem, error) {
	var headers http.Header
	if traceID != "" {
		headers = http.Header{"X-Request-Trace": []string{traceID}}
	}
	var out testItem
	_, err := c.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"items"},
		headers:      headers,
		body:         body,
	}, &out)
	if err != nil {
		return testItem{}, err
	}
	return out, nil
}

// testDeleteItem sends a DELETE request expecting an empty body through
// [Client.do].
func testDeleteItem(ctx context.Context, c *Client, id string) (*Response, error) {
	return c.do(ctx, requestOptions{
		method:       http.MethodDelete,
		pathSegments: []string{"items", id},
	}, nil)
}

// TestNewClientDoesNotMutateHTTPClient proves HTTP rule 1: NewClient copies the
// caller's *http.Client without mutating its Timeout or CheckRedirect, and
// never uses http.DefaultClient.
func TestNewClientDoesNotMutateHTTPClient(t *testing.T) {
	t.Parallel()

	origCheckRedirect := func(*http.Request, []*http.Request) error { return nil }
	callerHC := &http.Client{
		Timeout:       7 * time.Second,
		CheckRedirect: origCheckRedirect,
	}

	c, err := NewClient(WithHTTPClient(callerHC))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if callerHC.Timeout != 7*time.Second {
		t.Fatalf("caller Timeout mutated to %v", callerHC.Timeout)
	}
	if c.httpClient == callerHC {
		t.Fatal("Client reused caller *http.Client pointer instead of copying")
	}
	if c.httpClient == http.DefaultClient {
		t.Fatal("Client must never use http.DefaultClient")
	}

	cDefault, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() default error = %v", err)
	}
	if cDefault.httpClient == http.DefaultClient || cDefault.httpClient.Transport == http.DefaultTransport {
		t.Fatal("default Client must clone DefaultTransport instead of sharing it")
	}
}

// TestPerAttemptTimeoutCoversBodyRead proves HTTP rule 2: per-attempt timeout
// covers reading a stalled response body, and caller context bounds total time
// including retry waits.
func TestPerAttemptTimeoutCoversBodyRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		transport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
			pr, pw := io.Pipe()
			go func() {
				<-req.Context().Done()
				_ = pw.CloseWithError(req.Context().Err())
			}()
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     make(http.Header),
				Body:       pr,
			}, nil
		})

		c, err := NewClient(
			WithHTTPClient(&http.Client{Transport: transport}),
			WithTimeout(50*time.Millisecond),
			WithRetry(NoRetry()),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, _, err = testGetItem(t.Context(), c, "item_1")
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("testGetItem() error = %v, want context.DeadlineExceeded", err)
		}
	})
}

// TestBaseURLPathPrefixAndSegmentEscaping proves HTTP rule 3: BaseURL preserves
// its path prefix (/v1), escapes path segments including '/', and rejects empty
// IDs, '.', and '..' before sending any HTTP request.
func TestBaseURLPathPrefixAndSegmentEscaping(t *testing.T) {
	t.Parallel()

	var hits atomic.Int32
	var gotRequestURI string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		gotRequestURI = r.RequestURI
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"a/b","name":"Alice","email":"a@asaas.example"}`))
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(WithBaseURL(srv.URL+"/v1"), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	for _, badID := range []string{"", ".", ".."} {
		if _, _, getErr := testGetItem(t.Context(), c, badID); getErr == nil {
			t.Fatalf("testGetItem(%q) error = nil, want validation error", badID)
		}
	}
	if hits.Load() != 0 {
		t.Fatalf("invalid IDs sent %d HTTP requests, want 0", hits.Load())
	}

	item, _, err := testGetItem(t.Context(), c, "a/b")
	if err != nil {
		t.Fatalf("testGetItem(\"a/b\") error = %v", err)
	}
	if item.ID != "a/b" {
		t.Fatalf("item.ID = %q, want a/b", item.ID)
	}
	if gotRequestURI != "/v1/items/a%2Fb" {
		t.Fatalf("RequestURI = %q, want /v1/items/a%%2Fb", gotRequestURI)
	}
}

// TestRedirectPolicyAndCredentialProtection proves HTTP rule 4: redirects are
// followed only on the same origin up to 5 hops, cross-origin redirects never
// receive credentials, and body-bearing methods are not silently downgraded to
// GET.
func TestRedirectPolicyAndCredentialProtection(t *testing.T) {
	t.Parallel()

	const secretToken = "sk_live_redirect_secret"

	t.Run("cross_origin_blocks_credential_leak", func(t *testing.T) {
		t.Parallel()
		var otherHits atomic.Int32
		otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			otherHits.Add(1)
			t.Errorf("cross-origin server received request with Authorization=%q", r.Header.Get("Authorization"))
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(otherSrv.Close)

		originSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, otherSrv.URL+"/steal", http.StatusFound)
		}))
		t.Cleanup(originSrv.Close)

		c, err := NewClient(
			WithBaseURL(originSrv.URL),
			WithAuth(APIKeyAuth(NewSecret(secretToken))),
			WithRetry(DefaultRetryPolicy()),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, _, err = testGetItem(t.Context(), c, "item_1")
		if !errors.Is(err, errRedirectBlocked) {
			t.Fatalf("testGetItem() error = %v, want errRedirectBlocked", err)
		}
		if otherHits.Load() != 0 {
			t.Fatalf("other origin received %d requests, want 0", otherHits.Load())
		}
	})

	t.Run("same_origin_allows_up_to_5_and_blocks_6th", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/items/ok":
				http.Redirect(w, r, "/hop1", http.StatusFound)
			case "/hop1":
				http.Redirect(w, r, "/hop2", http.StatusFound)
			case "/hop2":
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"ok","name":"Hop"}`))
			default:
				http.Redirect(w, r, r.URL.Path+"x", http.StatusFound)
			}
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		item, _, err := testGetItem(t.Context(), c, "ok")
		if err != nil || item.ID != "ok" {
			t.Fatalf("same-origin redirect failed: item=%+v err=%v", item, err)
		}
		if _, _, err := testGetItem(t.Context(), c, "loop"); !errors.Is(err, errRedirectBlocked) {
			t.Fatalf("excessive redirect error = %v, want errRedirectBlocked", err)
		}
	})

	// exactly_five_redirects_succeed proves the documented limit of 5 redirects is allowed.
	t.Run("exactly_five_redirects_succeed", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/items/five":
				http.Redirect(w, r, "/h1", http.StatusFound)
			case "/h1":
				http.Redirect(w, r, "/h2", http.StatusFound)
			case "/h2":
				http.Redirect(w, r, "/h3", http.StatusFound)
			case "/h3":
				http.Redirect(w, r, "/h4", http.StatusFound)
			case "/h4":
				http.Redirect(w, r, "/final", http.StatusFound)
			case "/final":
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"id":"five","name":"Hop"}`))
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		}))
		t.Cleanup(srv.Close)
		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		item, _, err := testGetItem(t.Context(), c, "five")
		if err != nil || item.ID != "five" {
			t.Fatalf("testGetItem after 5 redirects = %+v, %v; want success", item, err)
		}
	})

	t.Run("post_not_silently_downgraded_to_get", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodPost {
				http.Redirect(w, r, "/items", http.StatusFound)
				return
			}
			t.Errorf("unexpected method %s after POST redirect", r.Method)
			w.WriteHeader(http.StatusOK)
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, err = testPostItem(t.Context(), c, "idem-redirect", map[string]string{"name": "Alice"})
		if !errors.Is(err, errRedirectBlocked) {
			t.Fatalf("testPostItem() redirect error = %v, want errRedirectBlocked", err)
		}
	})
}

// TestRetryReauthAndWriteSafety proves HTTP retry rules: mutating POST
// requests never retry even with custom headers, GET retries re-run
// Authenticator and back off on 429 concurrency responses, and local auth
// errors do not retry.
func TestRetryReauthAndWriteSafety(t *testing.T) {
	t.Parallel()

	t.Run("post_preserves_custom_header_and_never_retries", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		var authCalls atomic.Int32
		var seenKeys []string
		var seenBodies []string

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := attempts.Add(1)
			rawBody, _ := io.ReadAll(r.Body)
			seenBodies = append(seenBodies, string(rawBody))
			seenKeys = append(seenKeys, r.Header.Get("X-Request-Trace"))
			if n < 3 {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"code":"unavailable","message":"try again"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Alice","email":"a@asaas.example"}`))
		}))
		t.Cleanup(srv.Close)

		auth := AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
			authCalls.Add(1)
			req.Header.Set("Authorization", "Bearer tok")
			return nil
		})

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithAuth(auth),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		item, err := testPostItem(t.Context(), c, "idem-retry-1", map[string]string{
			"name": "Alice",
		})
		if !errors.Is(err, ErrServer) {
			t.Fatalf("testPostItem() error = %v, want ErrServer (POST must never retry in Asaas)", err)
		}
		if item.ID != "" {
			t.Fatalf("item.ID = %q, want empty on error", item.ID)
		}
		if attempts.Load() != 1 || authCalls.Load() != 1 {
			t.Fatalf("attempts=%d authCalls=%d, want 1 and 1", attempts.Load(), authCalls.Load())
		}
		if len(seenKeys) != 1 || seenKeys[0] != "idem-retry-1" {
			t.Fatalf("unexpected seenKeys: %v", seenKeys)
		}
		if len(seenBodies) != 1 || !strings.Contains(seenBodies[0], `"Alice"`) {
			t.Fatalf("attempt 1 body lost: %v", seenBodies)
		}
	})

	t.Run("get_reauths_on_retry_and_429_concurrency_without_headers_backs_off", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		var authCalls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			if attempts.Add(1) < 3 {
				// Asaas concurrency 429 carries no RateLimit-* or Retry-After headers.
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"errors":[{"code":"concurrency_limit","description":"Limite de requisições concorrentes atingido: 50"}]}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"item_1","name":"Alice"}`))
		}))
		t.Cleanup(srv.Close)

		auth := AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
			authCalls.Add(1)
			req.Header.Set(AccessTokenHeader, "tok")
			return nil
		})
		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithAuth(auth),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		item, _, err := testGetItem(t.Context(), c, "item_1")
		if err != nil || item.ID != "item_1" {
			t.Fatalf("testGetItem() = (%+v, %v), want item_1", item, err)
		}
		if attempts.Load() != 3 || authCalls.Load() != 3 {
			t.Fatalf("attempts=%d authCalls=%d, want 3 and 3", attempts.Load(), authCalls.Load())
		}
	})

	t.Run("get_with_body_rejected_and_403_retry_after_parsed_without_retry", func(t *testing.T) {
		t.Parallel()
		var hits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			hits.Add(1)
			w.Header().Set("Retry-After", "45")
			w.WriteHeader(http.StatusForbidden)
			_, _ = w.Write([]byte(`{"errors":[{"code":"temporary_block","description":"Acesso temporariamente bloqueado"}]}`))
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		// GET with a non-nil body must fail locally without hitting the server.
		if _, doErr := c.do(t.Context(), requestOptions{
			method:       http.MethodGet,
			pathSegments: []string{"customers"},
			body:         map[string]string{"bad": "body"},
		}, nil); doErr == nil {
			t.Fatal("expected error for GET with body")
		}
		if hits.Load() != 0 {
			t.Fatalf("GET with body reached server (%d hits)", hits.Load())
		}

		// 403 with Retry-After must not retry and must populate APIError.RetryAfter.
		_, _, err = testGetItem(t.Context(), c, "blocked")
		var apiErr *APIError
		if !errors.Is(err, ErrForbidden) || !errors.As(err, &apiErr) {
			t.Fatalf("got err %v, want *APIError matching ErrForbidden", err)
		}
		if apiErr.RetryAfter != 45*time.Second {
			t.Fatalf("apiErr.RetryAfter = %v, want 45s", apiErr.RetryAfter)
		}
		if hits.Load() != 1 {
			t.Fatalf("403 hits = %d, want 1 (must not retry)", hits.Load())
		}
	})

	t.Run("post_without_idempotency_key_does_not_retry", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			attempts.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, err = c.do(t.Context(), requestOptions{
			method:       http.MethodPost,
			pathSegments: []string{"items"},
			body:         map[string]string{"name": "Bob"},
		}, nil)
		if !errors.Is(err, ErrServer) {
			t.Fatalf("do(POST) error = %v, want ErrServer", err)
		}
		if attempts.Load() != 1 {
			t.Fatalf("POST attempted %d times, want 1", attempts.Load())
		}
	})

	t.Run("local_auth_error_does_not_retry", func(t *testing.T) {
		t.Parallel()
		var authCalls atomic.Int32
		c, err := NewClient(
			WithAuth(AuthenticatorFunc(func(_ context.Context, _ *http.Request) error {
				authCalls.Add(1)
				return errors.New("local auth failed")
			})),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: time.Millisecond, MaxDelay: 5 * time.Millisecond}),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}

		_, _, err = testGetItem(t.Context(), c, "item_1")
		if err == nil || !strings.HasPrefix(err.Error(), "asaas: ") {
			t.Fatalf("testGetItem() error = %v, want local auth error with asaas prefix", err)
		}
		if authCalls.Load() != 1 {
			t.Fatalf("auth called %d times, want 1", authCalls.Load())
		}
	})
}

// TestRetryAfterAndContextCancelDuringWait proves HTTP rule 5 timing behavior
// using synctest: Retry-After is respected, Retry-After exceeding MaxDelay or
// ctx deadline fails immediately, and canceling ctx during a retry wait stops
// promptly.
func TestRetryAfterAndContextCancelDuringWait(t *testing.T) {
	t.Run("respects_retry_after_seconds", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				if attempts.Add(1) == 1 {
					return jsonHTTPResponse(http.StatusTooManyRequests, `{"code":"rate_limited"}`, http.Header{
						"Retry-After": []string{"2"},
					}), nil
				}
				return jsonHTTPResponse(http.StatusOK, `{"id":"cus_1","name":"A","email":"a@asaas.example"}`, nil), nil
			})

			c, err := NewClient(
				WithHTTPClient(&http.Client{Transport: transport}),
				WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 100 * time.Millisecond, MaxDelay: 5 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}

			start := time.Now()
			item, _, err := testGetItem(t.Context(), c, "item_1")
			if err != nil || item.ID != "cus_1" {
				t.Fatalf("testGetItem() = (%+v, %v), want cus_1", item, err)
			}
			if elapsed := time.Since(start); elapsed < 2*time.Second {
				t.Fatalf("elapsed = %v, want >= 2s for Retry-After", elapsed)
			}
		})
	})

	t.Run("retry_after_exceeds_max_delay_returns_immediately", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				attempts.Add(1)
				return jsonHTTPResponse(http.StatusTooManyRequests, `{"code":"rate_limited"}`, http.Header{
					"Retry-After": []string{"60"},
				}), nil
			})

			c, err := NewClient(
				WithHTTPClient(&http.Client{Transport: transport}),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 100 * time.Millisecond, MaxDelay: 5 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}

			start := time.Now()
			_, _, err = testGetItem(t.Context(), c, "item_1")
			if !errors.Is(err, ErrRateLimited) {
				t.Fatalf("testGetItem() error = %v, want ErrRateLimited", err)
			}
			if attempts.Load() != 1 || time.Since(start) >= time.Second {
				t.Fatalf("attempts=%d elapsed=%v, want immediate return", attempts.Load(), time.Since(start))
			}
		})
	})

	t.Run("ctx_canceled_during_retry_wait", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return jsonHTTPResponse(http.StatusTooManyRequests, `{"code":"rate_limited"}`, http.Header{
					"Retry-After": []string{"4"},
				}), nil
			})

			c, err := NewClient(
				WithHTTPClient(&http.Client{Transport: transport}),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 100 * time.Millisecond, MaxDelay: 10 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}

			ctx, cancel := context.WithCancel(t.Context())
			done := make(chan error, 1)
			go func() {
				_, _, getErr := testGetItem(ctx, c, "item_1")
				done <- getErr
			}()

			time.Sleep(500 * time.Millisecond)
			cancel()

			err = <-done
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("Get() error = %v, want context.Canceled", err)
			}
		})
	})
}

// TestResponseSizeLimit proves HTTP rule 6: responses larger than
// WithMaxResponseBytes return ErrResponseTooLarge.
func TestResponseSizeLimit(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"` + strings.Repeat("a", 512) + `"}`))
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithMaxResponseBytes(64),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	_, _, err = testGetItem(t.Context(), c, "item_1")
	if !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("testGetItem() error = %v, want ErrResponseTooLarge", err)
	}
}

// TestResponseBodyJSONSemantics proves HTTP rule 7: 204/empty succeeds when no
// output is expected, fails clearly when output is expected, unknown JSON
// fields are accepted, and trailing garbage after JSON returns an error.
func TestResponseBodyJSONSemantics(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/items/empty":
			w.WriteHeader(http.StatusNoContent)
		case "/items/unknown":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"unknown","name":"Bob","extra_field":123}`))
		case "/items/trailing":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"trailing","name":"Bob"} garbage`))
		default:
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	t.Cleanup(srv.Close)

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	if resp, delErr := testDeleteItem(t.Context(), c, "empty"); delErr != nil || resp.StatusCode != http.StatusNoContent {
		t.Fatalf("testDeleteItem() = (%+v, %v), want 204 nil error", resp, delErr)
	}
	if _, _, emptyErr := testGetItem(t.Context(), c, "empty"); emptyErr == nil {
		t.Fatal("testGetItem() on 204 error = nil, want empty body error")
	}
	item, _, err := testGetItem(t.Context(), c, "unknown")
	if err != nil || item.Name != "Bob" {
		t.Fatalf("testGetItem() with unknown fields = (%+v, %v), want Bob", item, err)
	}
	if _, _, trailErr := testGetItem(t.Context(), c, "trailing"); trailErr == nil {
		t.Fatal("testGetItem() with trailing garbage error = nil, want decode error")
	}
}

// TestHeadersAndDebugLogging proves HTTP rules 8, 9, and 10: default headers
// are set accurately (Content-Type only with body), slog Debug logs contain
// method/path/status/attempt/request_id without headers/body/query/credentials,
// and URL errors strip query strings.
func TestHeadersAndDebugLogging(t *testing.T) {
	t.Parallel()

	const querySecret = "sk_query_secret_999"
	var gotGetContentType string
	var gotAccept string
	var gotUA string
	var gotCustom string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotGetContentType = r.Header.Get("Content-Type")
		gotAccept = r.Header.Get("Accept")
		gotUA = r.Header.Get("User-Agent")
		gotCustom = r.Header.Get("X-Tenant")
		w.Header().Set("X-Request-Id", "req_log_1")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"cus_1","name":"SecretBodyName","email":"a@asaas.example"}`))
	}))
	t.Cleanup(srv.Close)

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	queryAuth := AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
		q := req.URL.Query()
		q.Set("api_key", querySecret)
		req.URL.RawQuery = q.Encode()
		return nil
	})
	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(queryAuth),
		WithHeader("X-Tenant", "tenant_42"),
		WithLogger(logger),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	_, resp, err := testGetItem(t.Context(), c, "item_1")
	if err != nil {
		t.Fatalf("testGetItem() error = %v", err)
	}
	if resp.RequestID != "req_log_1" {
		t.Fatalf("resp.RequestID = %q, want req_log_1", resp.RequestID)
	}
	if gotGetContentType != "" {
		t.Fatalf("GET Content-Type = %q, want empty", gotGetContentType)
	}
	if gotAccept != "application/json" {
		t.Fatalf("Accept = %q, want application/json", gotAccept)
	}
	if gotUA != "asaas-go/"+Version {
		t.Fatalf("User-Agent = %q, want asaas-go/%s", gotUA, Version)
	}
	if gotCustom != "tenant_42" {
		t.Fatalf("X-Tenant = %q, want tenant_42", gotCustom)
	}

	logged := logBuf.String()
	for _, mustHave := range []string{`"method":"GET"`, `"path":"/items/item_1"`, `"status":200`, `"attempt":1`, `"request_id":"req_log_1"`} {
		if !strings.Contains(logged, mustHave) {
			t.Fatalf("slog output missing %s: %s", mustHave, logged)
		}
	}
	for _, forbidden := range []string{querySecret, "api_key", "tenant_42", "SecretBodyName"} {
		if strings.Contains(logged, forbidden) {
			t.Fatalf("slog output leaked %q: %s", forbidden, logged)
		}
	}

	// Prove *url.Error strips query credentials on network failure.
	srv.Close()
	_, _, err = testGetItem(t.Context(), c, "item_1")
	if err == nil {
		t.Fatal("expected network error after server close")
	}
	if strings.Contains(err.Error(), querySecret) || strings.Contains(err.Error(), "api_key") {
		t.Fatalf("network error leaked query credential: %q", err.Error())
	}
}

// TestResponseDecodeError verifies that a 2xx response whose body cannot be
// decoded returns *ResponseDecodeError with status, request ID, and bounded
// raw body, while excluding the body from Error().
func TestResponseDecodeError(t *testing.T) {
	t.Parallel()

	rawBody := `{"id":"pay_1","value":"not_a_number","creditCardNumber":"4111111111111111"}`
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Request-Id", "req_dec_42")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(rawBody))
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	var out struct {
		// ID is the resource ID.
		ID string `json:"id"`
		// Value is an integer field that fails decoding.
		Value int `json:"value"`
	}
	resp, err := c.do(t.Context(), requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"payments"},
		body:         map[string]string{"customer": "cus_1"},
	}, &out)
	if err == nil {
		t.Fatal("expected *ResponseDecodeError, got nil")
	}
	if resp == nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("resp = %+v, want status 200", resp)
	}

	var decErr *ResponseDecodeError
	if !errors.As(err, &decErr) {
		t.Fatalf("expected *ResponseDecodeError, got %T: %v", err, err)
	}
	if decErr.StatusCode != http.StatusOK {
		t.Fatalf("StatusCode = %d, want 200", decErr.StatusCode)
	}
	if decErr.RequestID != "req_dec_42" {
		t.Fatalf("RequestID = %q, want req_dec_42", decErr.RequestID)
	}
	if string(decErr.Body) != rawBody {
		t.Fatalf("Body = %q, want %q", string(decErr.Body), rawBody)
	}
	if decErr.Unwrap() == nil {
		t.Fatal("expected non-nil Unwrap()")
	}
	msg := decErr.Error()
	if strings.Contains(msg, "4111111111111111") || strings.Contains(msg, "pay_1") {
		t.Fatalf("Error() leaked response body: %q", msg)
	}
	if !strings.Contains(msg, "req_dec_42") || !strings.Contains(msg, "200") {
		t.Fatalf("Error() missing status or request ID: %q", msg)
	}
}

// TestMutatingMethodsNeverFollowRedirects proves that POST, PUT, PATCH, and
// DELETE never follow any redirect (including 307 and 308) and the redirect
// target receives zero calls.
func TestMutatingMethodsNeverFollowRedirects(t *testing.T) {
	t.Parallel()

	var targetCalls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/target" {
			targetCalls.Add(1)
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
			return
		}
		code := http.StatusTemporaryRedirect
		if r.URL.Query().Get("code") == "308" {
			code = http.StatusPermanentRedirect
		}
		w.Header().Set("Location", "/target")
		w.WriteHeader(code)
	}))
	defer srv.Close()

	c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	for _, method := range []string{http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		for _, code := range []string{"307", "308"} {
			q := url.Values{"code": []string{code}}
			_, err := c.do(t.Context(), requestOptions{
				method:       method,
				pathSegments: []string{"redirect"},
				query:        q,
				body:         map[string]string{"x": "1"},
			}, nil)
			if err == nil {
				t.Fatalf("%s with %s redirect unexpectedly succeeded", method, code)
			}
		}
	}
	if got := targetCalls.Load(); got != 0 {
		t.Fatalf("redirect target received %d calls, want 0", got)
	}
}
