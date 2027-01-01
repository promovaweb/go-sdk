package supabase

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestClientCredentialsAuthModesAndValidation proves that ClientCredentials
// validates its config and supports both HTTP Basic auth and form body
// credentials.
func TestClientCredentialsAuthModesAndValidation(t *testing.T) {
	t.Parallel()

	if _, err := ClientCredentials(ClientCredentialsConfig{}); err == nil {
		t.Fatal("ClientCredentials(empty) error = nil, want error")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL: "https://auth.supabase.example/token",
	}); err == nil {
		t.Fatal("ClientCredentials(empty client id) error = nil, want error")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL: "https://auth.supabase.example/token",
		ClientID: "cid",
	}); err == nil {
		t.Fatal("ClientCredentials(empty client secret) error = nil, want error")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     "https://auth.supabase.example/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec"),
		Timeout:      -time.Second,
	}); err == nil {
		t.Fatal("ClientCredentials(negative timeout) error = nil, want error")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     "https://auth.supabase.example/token",
		ClientID:     "cid",
		ClientSecret: NewSecret("csec"),
		ExpirySkew:   -time.Second,
	}); err == nil {
		t.Fatal("ClientCredentials(negative expiry skew) error = nil, want error")
	}
	if _, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:         "https://auth.supabase.example/token",
		ClientID:         "cid",
		ClientSecret:     NewSecret("csec"),
		MaxResponseBytes: -1,
	}); err == nil {
		t.Fatal("ClientCredentials(negative max response bytes) error = nil, want error")
	}

	for _, authInBody := range []bool{false, true} {
		name := "basic_auth"
		if authInBody {
			name = "body_params"
		}
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if err := r.ParseForm(); err != nil {
					t.Errorf("ParseForm() error = %v", err)
				}
				if got := r.FormValue("grant_type"); got != "client_credentials" {
					t.Errorf("grant_type = %q, want client_credentials", got)
				}
				if got := r.FormValue("scope"); got != "read write" {
					t.Errorf("scope = %q, want read write", got)
				}
				if authInBody {
					if r.FormValue("client_id") != "cid" || r.FormValue("client_secret") != "csec" {
						t.Errorf("missing body credentials: %v", r.Form)
					}
					if _, _, ok := r.BasicAuth(); ok {
						t.Error("unexpected BasicAuth header when AuthInBody=true")
					}
				} else {
					u, p, ok := r.BasicAuth()
					if !ok || u != "cid" || p != "csec" {
						t.Errorf("BasicAuth = (%q, %q, %v), want (cid, csec, true)", u, p, ok)
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{"access_token":"tok_abc","expires_in":3600}`))
			}))
			t.Cleanup(srv.Close)

			ts, err := ClientCredentials(ClientCredentialsConfig{
				TokenURL:     srv.URL,
				ClientID:     "cid",
				ClientSecret: NewSecret("csec"),
				Scopes:       []string{"read", "write"},
				AuthInBody:   authInBody,
			})
			if err != nil {
				t.Fatalf("ClientCredentials() error = %v", err)
			}
			tok, err := ts.Token(t.Context())
			if err != nil {
				t.Fatalf("Token() error = %v", err)
			}
			if tok.AccessToken.Reveal() != "tok_abc" {
				t.Fatalf("AccessToken = %q, want tok_abc", tok.AccessToken.Reveal())
			}
		})
	}
}

// TestClientCredentialsCachingAndExpiry proves with synctest that a token is
// cached until near its expiry and refreshed automatically once inside the skew
// window.
func TestClientCredentialsCachingAndExpiry(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			n := calls.Add(1)
			body := fmt.Sprintf(`{"access_token":"tok_%d","expires_in":120}`, n)
			return jsonHTTPResponse(http.StatusOK, body, nil), nil
		})

		ts, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     "https://auth.supabase.example/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
			HTTPClient:   &http.Client{Transport: transport},
			ExpirySkew:   30 * time.Second,
		})
		if err != nil {
			t.Fatalf("ClientCredentials() error = %v", err)
		}

		tok1, err := ts.Token(t.Context())
		if err != nil {
			t.Fatalf("first Token() error = %v", err)
		}
		if tok1.AccessToken.Reveal() != "tok_1" {
			t.Fatalf("first token = %q, want tok_1", tok1.AccessToken.Reveal())
		}

		// Still valid after 60s (60s left > 30s skew).
		time.Sleep(60 * time.Second)
		tok2, err := ts.Token(t.Context())
		if err != nil {
			t.Fatalf("cached Token() error = %v", err)
		}
		if tok2.AccessToken.Reveal() != "tok_1" || calls.Load() != 1 {
			t.Fatalf("expected cached tok_1 with 1 call, got %q with %d calls", tok2.AccessToken.Reveal(), calls.Load())
		}

		// Advance into skew window (95s total -> 25s left < 30s skew).
		time.Sleep(35 * time.Second)
		tok3, err := ts.Token(t.Context())
		if err != nil {
			t.Fatalf("refreshed Token() error = %v", err)
		}
		if tok3.AccessToken.Reveal() != "tok_2" || calls.Load() != 2 {
			t.Fatalf("expected refreshed tok_2 with 2 calls, got %q with %d calls", tok3.AccessToken.Reveal(), calls.Load())
		}
	})
}

// TestClientCredentialsConcurrentRefreshAndCallerCancel proves that concurrent
// callers share a single OAuth 2.0 refresh request and that canceling one
// caller's context does not abort the refresh for the remaining callers.
func TestClientCredentialsConcurrentRefreshAndCallerCancel(t *testing.T) {
	t.Parallel()

	var calls atomic.Int32
	started := make(chan struct{})
	release := make(chan struct{})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			close(started)
		}
		<-release
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"shared_tok","expires_in":3600}`))
	}))
	t.Cleanup(srv.Close)

	ts, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL,
		ClientID:     "cid",
		ClientSecret: NewSecret("csec"),
	})
	if err != nil {
		t.Fatalf("ClientCredentials() error = %v", err)
	}

	cancelCtx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var wg sync.WaitGroup
	errCanceled := make(chan error, 1)
	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := ts.Token(cancelCtx)
		errCanceled <- err
	}()

	// Wait until the single refresh request is in flight.
	<-started

	const otherCallers = 4
	results := make(chan Token, otherCallers)
	errs := make(chan error, otherCallers)
	for range otherCallers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			tok, err := ts.Token(t.Context())
			if err != nil {
				errs <- err
				return
			}
			results <- tok
		}()
	}

	// Cancel the first caller; it must return immediately without aborting the
	// server call for the other callers.
	cancel()
	if err := <-errCanceled; !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled caller error = %v, want context.Canceled", err)
	}

	close(release)
	wg.Wait()
	close(results)
	close(errs)

	for err := range errs {
		t.Fatalf("other caller unexpectedly failed: %v", err)
	}
	count := 0
	for tok := range results {
		count++
		if tok.AccessToken.Reveal() != "shared_tok" {
			t.Fatalf("other caller got %q, want shared_tok", tok.AccessToken.Reveal())
		}
	}
	if count != otherCallers {
		t.Fatalf("got %d successful callers, want %d", count, otherCallers)
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("token endpoint called %d times, want 1", got)
	}
}

// TestClientCredentialsErrorsAndSizeLimit proves that oversized token responses
// return ErrResponseTooLarge and non-2xx responses return *APIError.
func TestClientCredentialsErrorsAndSizeLimit(t *testing.T) {
	t.Parallel()

	t.Run("response_too_large", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"access_token":"` + strings.Repeat("x", 2048) + `"}`))
		}))
		t.Cleanup(srv.Close)

		ts, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:         srv.URL,
			ClientID:         "cid",
			ClientSecret:     NewSecret("csec"),
			MaxResponseBytes: 128,
		})
		if err != nil {
			t.Fatalf("ClientCredentials() error = %v", err)
		}
		_, err = ts.Token(t.Context())
		if !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("Token() error = %v, want ErrResponseTooLarge", err)
		}
	})

	t.Run("oauth_http_error", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"bad secret"}`))
		}))
		t.Cleanup(srv.Close)

		ts, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     srv.URL,
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
		})
		if err != nil {
			t.Fatalf("ClientCredentials() error = %v", err)
		}
		_, err = ts.Token(t.Context())
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("Token() error = %v, want ErrUnauthorized", err)
		}
	})
}

// TestClientCredentialsEscapesBasicAuth proves that client credentials are form
// encoded before Basic authentication, as RFC 6749 section 2.3.1 requires, and
// that formatting the token source never leaks the client secret.
func TestClientCredentialsEscapesBasicAuth(t *testing.T) {
	t.Parallel()

	const rawSecret = "p+q"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if user, pass, _ := r.BasicAuth(); user != "a%3Ab" || pass != "p%2Bq" {
			t.Errorf("BasicAuth() = %q, %q, want form-encoded values", user, pass)
		}
		_, _ = io.WriteString(w, `{"access_token":"tok"}`)
	}))
	t.Cleanup(srv.Close)

	source, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL: srv.URL, ClientID: "a:b", ClientSecret: NewSecret(rawSecret),
	})
	if err != nil {
		t.Fatalf("ClientCredentials() error = %v", err)
	}
	for _, format := range []string{"%v", "%+v", "%#v", "%s"} {
		if got := fmt.Sprintf(format, source); strings.Contains(got, rawSecret) {
			t.Errorf("Sprintf(%q, %T) leaked the secret: %s", format, source, got)
		}
	}
	if _, err := source.Token(t.Context()); err != nil {
		t.Errorf("Token() error = %v", err)
	}
}

// TestClientCredentialsEdgeCases proves canceled contexts, zero-expiry token
// caching, transport errors, Retry-After parsing on OAuth errors, malformed
// JSON responses, missing access tokens, and request build errors.
func TestClientCredentialsEdgeCases(t *testing.T) {
	t.Parallel()

	t.Run("canceled_context", func(t *testing.T) {
		t.Parallel()
		ts, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     "https://auth.supabase.example/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
		})
		if err != nil {
			t.Fatalf("ClientCredentials() error = %v", err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		if _, err := ts.Token(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("Token(canceled) error = %v, want context.Canceled", err)
		}
	})

	t.Run("zero_expiry_cached", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			calls.Add(1)
			return jsonHTTPResponse(http.StatusOK, `{"access_token":"no_expiry_tok"}`, nil), nil
		})
		ts, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     "https://auth.supabase.example/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
			HTTPClient:   &http.Client{Transport: transport},
		})
		if err != nil {
			t.Fatalf("ClientCredentials() error = %v", err)
		}
		if _, err = ts.Token(t.Context()); err != nil {
			t.Fatalf("first Token() error = %v", err)
		}
		tok, err := ts.Token(t.Context())
		if err != nil {
			t.Fatalf("second Token() error = %v", err)
		}
		if tok.AccessToken.Reveal() != "no_expiry_tok" || calls.Load() != 1 {
			t.Fatalf("got (%q, calls=%d), want (no_expiry_tok, calls=1)", tok.AccessToken.Reveal(), calls.Load())
		}
	})

	t.Run("transport_error", func(t *testing.T) {
		t.Parallel()
		transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return nil, errors.New("dial failed")
		})
		ts, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     "https://auth.supabase.example/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
			HTTPClient:   &http.Client{Transport: transport},
		})
		if err != nil {
			t.Fatalf("ClientCredentials() error = %v", err)
		}
		if _, err := ts.Token(t.Context()); err == nil || !strings.Contains(err.Error(), "dial failed") {
			t.Fatalf("Token() error = %v, want dial failed", err)
		}
	})

	t.Run("retry_after_on_error", func(t *testing.T) {
		t.Parallel()
		transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			return jsonHTTPResponse(http.StatusTooManyRequests, `{"error":"slow_down"}`, http.Header{
				"Retry-After": []string{"5"},
			}), nil
		})
		ts, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     "https://auth.supabase.example/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
			HTTPClient:   &http.Client{Transport: transport},
		})
		if err != nil {
			t.Fatalf("ClientCredentials() error = %v", err)
		}
		_, err = ts.Token(t.Context())
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.RetryAfter != 5*time.Second {
			t.Fatalf("Token() error = %v, want *APIError with RetryAfter=5s", err)
		}
	})

	t.Run("malformed_json_and_missing_access_token", func(t *testing.T) {
		t.Parallel()
		for _, body := range []string{`{invalid`, `{}`} {
			transport := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
				return jsonHTTPResponse(http.StatusOK, body, nil), nil
			})
			ts, err := ClientCredentials(ClientCredentialsConfig{
				TokenURL:     "https://auth.supabase.example/token",
				ClientID:     "cid",
				ClientSecret: NewSecret("csec"),
				HTTPClient:   &http.Client{Transport: transport},
			})
			if err != nil {
				t.Fatalf("ClientCredentials() error = %v", err)
			}
			if _, err := ts.Token(t.Context()); err == nil {
				t.Fatalf("Token() with body %q error = nil, want error", body)
			}
		}
	})

	t.Run("build_request_error", func(t *testing.T) {
		t.Parallel()
		src := &clientCredentialsSource{
			tokenURL: "://bad-url",
			now:      time.Now,
		}
		if _, err := src.fetchToken(t.Context()); err == nil || !strings.Contains(err.Error(), "build token request") {
			t.Fatalf("fetchToken() error = %v, want build token request error", err)
		}
	})
}
