package hubspot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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

// testPostItem sends a POST request with body and an optional Idempotency-Key
// header through [Client.do].
func testPostItem(ctx context.Context, c *Client, idempotencyKey string, body any) (testItem, error) {
	var headers http.Header
	if idempotencyKey != "" {
		headers = http.Header{"Idempotency-Key": []string{idempotencyKey}}
	}
	var out testItem
	_, err := c.do(ctx, requestOptions{
		method:       http.MethodPost,
		pathSegments: []string{"items"},
		headers:      headers,
		body:         body,
		readOnlyPost: idempotencyKey != "",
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
		_, _ = w.Write([]byte(`{"id":"a/b","name":"Alice","email":"a@hubspot.example"}`))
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
			WithAuth(BearerAuth(NewSecret(secretToken))),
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

	t.Run("write_methods_never_follow_redirects", func(t *testing.T) {
		t.Parallel()
		methods := []string{
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
		}
		codes := []int{
			http.StatusMovedPermanently,
			http.StatusFound,
			http.StatusSeeOther,
			http.StatusTemporaryRedirect,
			http.StatusPermanentRedirect,
		}
		for _, method := range methods {
			for _, code := range codes {
				for _, withIdem := range []bool{false, true} {
					name := fmt.Sprintf("%s_%d_idem_%t", method, code, withIdem)
					t.Run(name, func(t *testing.T) {
						t.Parallel()
						var hits atomic.Int32
						srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
							hits.Add(1)
							// Redirect to the exact same path on the same origin.
							http.Redirect(w, r, r.URL.Path, code)
						}))
						t.Cleanup(srv.Close)

						c, err := NewClient(WithBaseURL(srv.URL), WithRetry(DefaultRetryPolicy()))
						if err != nil {
							t.Fatalf("NewClient() error = %v", err)
						}

						var hdr http.Header
						if withIdem {
							hdr = http.Header{"Idempotency-Key": []string{"idem-redirect"}}
						}
						var body any
						if method != http.MethodDelete {
							body = map[string]string{"name": "Alice"}
						}

						_, err = c.do(t.Context(), requestOptions{
							method:       method,
							pathSegments: []string{"items", "1"},
							headers:      hdr,
							body:         body,
						}, nil)
						if !errors.Is(err, errRedirectBlocked) {
							t.Fatalf("%s %d (idem=%t) error = %v, want errRedirectBlocked", method, code, withIdem, err)
						}
						if got := hits.Load(); got != 1 {
							t.Fatalf("%s %d (idem=%t) server hits = %d, want 1", method, code, withIdem, got)
						}
					})
				}
			}
		}
	})

	t.Run("read_only_methods_follow_same_origin_redirects", func(t *testing.T) {
		t.Parallel()
		methods := []string{
			http.MethodGet,
			http.MethodHead,
			http.MethodOptions,
		}
		codes := []int{
			http.StatusMovedPermanently,
			http.StatusFound,
			http.StatusTemporaryRedirect,
			http.StatusPermanentRedirect,
		}
		for _, method := range methods {
			for _, code := range codes {
				name := fmt.Sprintf("%s_%d", method, code)
				t.Run(name, func(t *testing.T) {
					t.Parallel()
					var hits atomic.Int32
					srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						hits.Add(1)
						if r.URL.Path == "/items/start" {
							http.Redirect(w, r, "/items/final", code)
							return
						}
						w.WriteHeader(http.StatusOK)
					}))
					t.Cleanup(srv.Close)

					c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
					if err != nil {
						t.Fatalf("NewClient() error = %v", err)
					}

					resp, err := c.do(t.Context(), requestOptions{
						method:       method,
						pathSegments: []string{"items", "start"},
					}, nil)
					if err != nil {
						t.Fatalf("%s %d error = %v, want nil", method, code, err)
					}
					if resp.StatusCode != http.StatusOK {
						t.Fatalf("%s %d status = %d, want 200", method, code, resp.StatusCode)
					}
					if got := hits.Load(); got != 2 {
						t.Fatalf("%s %d hits = %d, want 2", method, code, got)
					}
				})
			}
		}
	})

	t.Run("check_redirect_blocks_non_readonly_without_context_flag", func(t *testing.T) {
		t.Parallel()
		prevReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.hubspot.example/oauth/token", nil)
		if err != nil {
			t.Fatalf("NewRequestWithContext() error = %v", err)
		}
		nextReq, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://api.hubspot.example/oauth/token2", nil)
		if err != nil {
			t.Fatalf("NewRequestWithContext() error = %v", err)
		}
		if err := checkSameOriginRedirect(nextReq, []*http.Request{prevReq}); !errors.Is(err, errRedirectBlocked) {
			t.Fatalf("checkSameOriginRedirect(POST) = %v, want errRedirectBlocked", err)
		}
	})
}

// TestRetryBodyReauthAndIdempotency proves HTTP rule 5: retries re-send the
// request body, re-run Authenticator, preserve Idempotency-Key, do not retry
// POST without Idempotency-Key, and do not retry local auth errors.
func TestRetryBodyReauthAndIdempotency(t *testing.T) {
	t.Parallel()

	t.Run("retry_resends_body_reauths_and_keeps_idempotency_key", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		var authCalls atomic.Int32
		var seenKeys []string
		var seenBodies []string

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := attempts.Add(1)
			rawBody, _ := io.ReadAll(r.Body)
			seenBodies = append(seenBodies, string(rawBody))
			seenKeys = append(seenKeys, r.Header.Get("Idempotency-Key"))
			if n < 3 {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"code":"unavailable","message":"try again"}`))
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"cus_1","name":"Alice","email":"a@hubspot.example"}`))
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
		if err != nil {
			t.Fatalf("testPostItem() error = %v", err)
		}
		if item.ID != "cus_1" {
			t.Fatalf("item.ID = %q, want cus_1", item.ID)
		}
		if attempts.Load() != 3 || authCalls.Load() != 3 {
			t.Fatalf("attempts=%d authCalls=%d, want 3 and 3", attempts.Load(), authCalls.Load())
		}
		if seenKeys[0] == "" || seenKeys[0] != seenKeys[1] || seenKeys[1] != seenKeys[2] {
			t.Fatalf("idempotency keys differed across retries: %v", seenKeys)
		}
		for i, b := range seenBodies {
			if !strings.Contains(b, `"Alice"`) {
				t.Fatalf("attempt %d body lost: %q", i+1, b)
			}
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
			t.Fatalf("POST without Idempotency-Key attempted %d times, want 1", attempts.Load())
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
		if err == nil || !strings.HasPrefix(err.Error(), "hubspot: ") {
			t.Fatalf("testGetItem() error = %v, want local auth error with hubspot prefix", err)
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
				return jsonHTTPResponse(http.StatusOK, `{"id":"cus_1","name":"A","email":"a@hubspot.example"}`, nil), nil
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
		_, _ = w.Write([]byte(`{"id":"cus_1","name":"SecretBodyName","email":"a@hubspot.example"}`))
	}))
	t.Cleanup(srv.Close)

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(APIKeyQuery("api_key", NewSecret(querySecret))),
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
	if gotUA != "hubspot-sdk-go/"+Version {
		t.Fatalf("User-Agent = %q, want hubspot-sdk-go/%s", gotUA, Version)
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

// TestRequestEdgeCasesAndHelpers proves edge cases in request construction,
// retry deadline cutoff, 307 body replay via GetBody, redirect origin helpers,
// JSON decoding errors, and tolerant API error payload parsing.
func TestRequestEdgeCasesAndHelpers(t *testing.T) {
	t.Parallel()

	t.Run("nil_context_and_canceled_context", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient(WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		var nilCtx context.Context
		if _, err := c.do(nilCtx, requestOptions{method: http.MethodGet, pathSegments: []string{"items"}}, nil); err == nil || !strings.Contains(err.Error(), "context must not be nil") {
			t.Fatalf("do(nil ctx) error = %v, want nil context error", err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := c.do(ctx, requestOptions{method: http.MethodGet, pathSegments: []string{"items"}}, nil); !errors.Is(err, context.Canceled) {
			t.Fatalf("do(canceled ctx) error = %v, want context.Canceled", err)
		}
	})

	t.Run("marshal_body_and_invalid_method_errors", func(t *testing.T) {
		t.Parallel()
		c, err := NewClient(WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		if _, err := c.do(t.Context(), requestOptions{
			method:       http.MethodPost,
			pathSegments: []string{"items"},
			body:         make(chan int),
		}, nil); err == nil || !strings.Contains(err.Error(), "encode request body") {
			t.Fatalf("do(chan body) error = %v, want encode error", err)
		}
		if _, err := c.do(t.Context(), requestOptions{
			method:       "BAD\nMETHOD",
			pathSegments: []string{"items"},
		}, nil); err == nil || !strings.Contains(err.Error(), "build request") {
			t.Fatalf("do(invalid method) error = %v, want build request error", err)
		}
	})

	t.Run("transport_error_wait_exceeds_deadline", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			var attempts atomic.Int32
			transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				attempts.Add(1)
				return nil, io.ErrUnexpectedEOF
			})
			c, err := NewClient(
				WithHTTPClient(&http.Client{Transport: transport}),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 10 * time.Second, MaxDelay: 10 * time.Second}),
			)
			if err != nil {
				t.Fatalf("NewClient() error = %v", err)
			}
			// Use a zero-jitter deadline that is guaranteed to be exceeded whenever wait > 0;
			// retry loop with MinDelay=10s will almost always exceed 1ns, and we assert either
			// immediate return or ErrUnexpectedEOF.
			ctx, cancel := context.WithTimeout(t.Context(), time.Nanosecond)
			defer cancel()
			_, _, err = testGetItem(ctx, c, "item_1")
			if !errors.Is(err, io.ErrUnexpectedEOF) && !errors.Is(err, context.DeadlineExceeded) {
				t.Fatalf("testGetItem() error = %v, want ErrUnexpectedEOF or DeadlineExceeded", err)
			}
		})
	})

	t.Run("json_request_populates_reusable_getbody", func(t *testing.T) {
		t.Parallel()
		var gotBody string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"item_gb","name":"Alice"}`))
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithRetry(NoRetry()),
			WithAuth(AuthenticatorFunc(func(_ context.Context, req *http.Request) error {
				if req.GetBody == nil {
					t.Error("req.GetBody = nil, want non-nil")
					return nil
				}
				rc, err := req.GetBody()
				if err != nil {
					return err
				}
				b, _ := io.ReadAll(rc)
				_ = rc.Close()
				gotBody = string(b)
				return nil
			})),
		)
		if err != nil {
			t.Fatalf("NewClient() error = %v", err)
		}
		item, err := testPostItem(t.Context(), c, "idem-gb", map[string]string{"name": "Alice"})
		if err != nil || item.ID != "item_gb" {
			t.Fatalf("testPostItem() = (%+v, %v), want item_gb", item, err)
		}
		if !strings.Contains(gotBody, `"Alice"`) {
			t.Fatalf("GetBody() = %q, want Alice", gotBody)
		}
	})

	t.Run("origin_port_redirect_and_url_helpers", func(t *testing.T) {
		t.Parallel()
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.hubspot.example/v1", nil)
		if err != nil {
			t.Fatalf("NewRequestWithContext() error = %v", err)
		}
		if err = checkSameOriginRedirect(req, nil); err != nil {
			t.Fatalf("checkSameOriginRedirect(nil via) = %v, want nil", err)
		}

		httpsDefault, _ := url.Parse("https://api.hubspot.example/a")
		https443, _ := url.Parse("https://api.hubspot.example:443/b")
		httpDefault, _ := url.Parse("http://api.hubspot.example/a")
		http80, _ := url.Parse("http://api.hubspot.example:80/b")
		otherHost, _ := url.Parse("https://other.hubspot.example/a")

		if sameOrigin(nil, httpsDefault) || sameOrigin(httpsDefault, nil) {
			t.Fatal("sameOrigin(nil, ...) = true, want false")
		}
		if sameOrigin(httpsDefault, httpDefault) {
			t.Fatal("sameOrigin(https, http) = true, want false")
		}
		if sameOrigin(httpsDefault, otherHost) {
			t.Fatal("sameOrigin(different hosts) = true, want false")
		}
		if !sameOrigin(httpsDefault, https443) {
			t.Fatal("sameOrigin(https default, :443) = false, want true")
		}
		if !sameOrigin(httpDefault, http80) {
			t.Fatal("sameOrigin(http default, :80) = false, want true")
		}
		if got := effectivePort("ftp", ""); got != "" {
			t.Fatalf("effectivePort(ftp, empty) = %q, want empty", got)
		}

		rootBase, _ := url.Parse("https://api.hubspot.example")
		built, err := buildRequestURL(rootBase, nil, nil)
		if err != nil || built.Path != "/" {
			t.Fatalf("buildRequestURL(empty path/segments) = (%v, %v), want path /", built, err)
		}
		if got := extractRequestID(nil); got != "" {
			t.Fatalf("extractRequestID(nil) = %q, want empty", got)
		}
	})

	t.Run("decode_json_errors", func(t *testing.T) {
		t.Parallel()
		var out map[string]any
		if err := decodeJSON(strings.NewReader(`{bad`), &out); err == nil {
			t.Fatal("decodeJSON(malformed) error = nil, want error")
		}
		if err := decodeJSON(strings.NewReader(`{"a":1} {"b":2}`), &out); err == nil || !strings.Contains(err.Error(), "unexpected trailing data") {
			t.Fatalf("decodeJSON(two values) error = %v, want trailing data error", err)
		}
	})

	t.Run("parse_api_error_tolerant_edge_cases", func(t *testing.T) {
		t.Parallel()

		// Non-string/non-object "error" field is ignored.
		numErr := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"error":123,"code":true}`), "", time.Now())
		if numErr.Code != "" || numErr.Message != "" {
			t.Fatalf("numErr = %+v, want empty code/message", numErr)
		}

		// Nested "error" object with "description" fallback.
		nestedDesc := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"error":{"code":"bad","description":"nested desc"}}`), "", time.Now())
		if nestedDesc.Code != "bad" || nestedDesc.Message != "nested desc" {
			t.Fatalf("nestedDesc = %+v, want bad/nested desc", nestedDesc)
		}

		// Empty array, non-object elements, empty objects, empty map, non-array map values.
		for _, raw := range []string{
			`{"errors":[]}`,
			`{"errors":[{}]}`,
			`{"errors":{}}`,
			`{"errors":{"email":123}}`,
		} {
			parsed := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(raw), "", time.Now())
			if len(parsed.Errors) != 0 {
				t.Fatalf("parseAPIError(%s).Errors = %+v, want empty", raw, parsed.Errors)
			}
		}

		mixed := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(`{"errors":[123,{},{"code":"ok"}]}`), "", time.Now())
		if len(mixed.Errors) != 1 || mixed.Errors[0].Code != "ok" {
			t.Fatalf("mixed.Errors = %+v, want single code=ok", mixed.Errors)
		}

		// Map with > maxErrorItems keys hits outer cap.
		var mapKeys strings.Builder
		mapKeys.WriteString(`{"errors":{`)
		for i := range maxErrorItems + 5 {
			if i > 0 {
				mapKeys.WriteByte(',')
			}
			fmt.Fprintf(&mapKeys, `"f%03d":"err"`, i)
		}
		mapKeys.WriteString(`}}`)
		cappedKeys := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(mapKeys.String()), "", time.Now())
		if len(cappedKeys.Errors) != maxErrorItems {
			t.Fatalf("len(cappedKeys.Errors) = %d, want %d", len(cappedKeys.Errors), maxErrorItems)
		}

		// Map with one field containing > maxErrorItems strings hits inner cap.
		var mapVals strings.Builder
		mapVals.WriteString(`{"errors":{"email":[`)
		for i := range maxErrorItems + 5 {
			if i > 0 {
				mapVals.WriteByte(',')
			}
			fmt.Fprintf(&mapVals, `"e%d"`, i)
		}
		mapVals.WriteString(`]}}`)
		cappedVals := parseAPIError(http.StatusBadRequest, http.Header{}, []byte(mapVals.String()), "", time.Now())
		if len(cappedVals.Errors) != maxErrorItems {
			t.Fatalf("len(cappedVals.Errors) = %d, want %d", len(cappedVals.Errors), maxErrorItems)
		}

		if got := parseJSONString(json.RawMessage(`"unterminated`)); got != "" {
			t.Fatalf("parseJSONString(unterminated) = %q, want empty", got)
		}
	})
}

// TestDefaultTransportFallback proves that defaultTransport returns a fresh
// *http.Transport when http.DefaultTransport is not an *http.Transport.
func TestDefaultTransportFallback(t *testing.T) {
	orig := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = orig })

	http.DefaultTransport = roundTripFunc(func(_ *http.Request) (*http.Response, error) {
		return nil, errors.New("unused")
	})

	rt := defaultTransport()
	if _, ok := rt.(*http.Transport); !ok {
		t.Fatalf("defaultTransport() returned %T, want *http.Transport", rt)
	}
}

// TestWriteResponseUnreadableAndSideEffectingGET proves that a 2xx write
// response with an unreadable, empty, or malformed body returns
// ErrWriteResponseUnreadable without retrying, and that a side-effecting GET
// is neither retried nor redirected.
func TestWriteResponseUnreadableAndSideEffectingGET(t *testing.T) {
	t.Parallel()

	// 1. Write 2xx with read error (oversized body), empty body, and corrupt JSON
	// all wrap ErrWriteResponseUnreadable and are never retried even for PUT.
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{name: "oversized", status: http.StatusOK, body: strings.Repeat("a", 64)},
		{name: "empty", status: http.StatusNoContent, body: ""},
		{name: "corrupt_json", status: http.StatusCreated, body: "{broken"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			var attempts atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				attempts.Add(1)
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			c, err := NewClient(
				WithBaseURL(srv.URL),
				WithMaxResponseBytes(32),
				WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 0, MaxDelay: 0}),
			)
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			var out Object
			_, err = c.do(t.Context(), requestOptions{
				method:       http.MethodPut,
				pathSegments: []string{"crm", "v3", "objects", "contacts", "1"},
				body:         UpdateObjectParams{Properties: NewProperties(map[string]string{"firstname": "Alice"})},
			}, &out)
			if !errors.Is(err, ErrWriteResponseUnreadable) {
				t.Fatalf("PUT %s error = %v, want ErrWriteResponseUnreadable", tc.name, err)
			}
			if attempts.Load() != 1 {
				t.Fatalf("attempts = %d, want 1 (must not retry accepted write)", attempts.Load())
			}
		})
	}

	// 2. Side-effecting GET is never retried on 503 and never follows redirects.
	t.Run("side_effecting_get_no_retry_no_redirect", func(t *testing.T) {
		t.Parallel()
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			if r.URL.Path == "/redirect" {
				http.Redirect(w, r, "/target", http.StatusFound)
				return
			}
			w.WriteHeader(http.StatusServiceUnavailable)
		}))
		defer srv.Close()

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithRetry(RetryPolicy{MaxAttempts: 3, MinDelay: 0, MaxDelay: 0}),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		if _, err := c.do(t.Context(), requestOptions{
			method:        http.MethodGet,
			pathSegments:  []string{"trigger"},
			sideEffecting: true,
		}, nil); !errors.Is(err, ErrServer) {
			t.Fatalf("side-effecting GET 503 error = %v, want ErrServer", err)
		}
		if attempts.Load() != 1 {
			t.Fatalf("side-effecting GET 503 attempts = %d, want 1", attempts.Load())
		}

		attempts.Store(0)
		if _, err := c.do(t.Context(), requestOptions{
			method:        http.MethodGet,
			pathSegments:  []string{"redirect"},
			sideEffecting: true,
		}, nil); !errors.Is(err, errRedirectBlocked) {
			t.Fatalf("side-effecting GET redirect error = %v, want errRedirectBlocked", err)
		}
		if attempts.Load() != 1 {
			t.Fatalf("side-effecting GET redirect attempts = %d, want 1", attempts.Load())
		}
		if !isWriteOperation(requestOptions{method: http.MethodGet, sideEffecting: true}) {
			t.Fatal("isWriteOperation(sideEffecting GET) = false, want true")
		}
	})
}
