package hotmart

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// TestOAuthAndAPISecretRedaction proves that secrets containing URL-sensitive
// characters (+, /, =, space, accents), their QueryEscape/PathEscape forms,
// Basic credentials, and access tokens never leak in errors, bodies, headers,
// or logs — even when a server echoes the full request URL or Authorization
// header back in an error response.
func TestOAuthAndAPISecretRedaction(t *testing.T) {
	t.Parallel()

	const (
		clientID     = "cid+1/2=3 café"
		clientSecret = "seg+1/2=3 café"
	)
	basicVal := base64.StdEncoding.EncodeToString([]byte(clientID + ":" + clientSecret))
	forbidden := []string{
		clientSecret,
		url.QueryEscape(clientSecret),
		url.PathEscape(clientSecret),
		basicVal,
	}

	assertClean := func(t *testing.T, label, s string) {
		t.Helper()
		for _, bad := range forbidden {
			if strings.Contains(s, bad) {
				t.Errorf("secret variant %q leaked in %s: %.200s", bad, label, s)
			}
		}
	}

	redirectTarget := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("token request followed redirect with query: %s", r.URL.RawQuery)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(redirectTarget.Close)

	cases := map[string]http.HandlerFunc{
		"eco400": func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Echo", r.Header.Get("Authorization")+" "+r.URL.String())
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"error":"invalid %s","error_description":"url %s raw %s basic %s","error_uri":"%s"}`,
				url.QueryEscape(clientSecret), r.URL.String(), clientSecret, basicVal, r.URL.String())
		},
		"html": func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintf(w, "<html>%s</html>", r.URL.String())
		},
		"redirect": func(w http.ResponseWriter, r *http.Request) {
			http.Redirect(w, r, redirectTarget.URL+"?"+r.URL.RawQuery, http.StatusTemporaryRedirect)
		},
	}

	for name, handler := range cases {
		t.Run("oauth_"+name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(handler)
			t.Cleanup(srv.Close)

			src, err := ClientCredentials(ClientCredentialsConfig{
				TokenURL:     srv.URL + "/security/oauth/token",
				ClientID:     clientID,
				ClientSecret: NewSecret(clientSecret),
				Timeout:      2 * time.Second,
			})
			if err != nil {
				t.Fatalf("ClientCredentials: %v", err)
			}
			c, err := NewClient(WithBaseURL(srv.URL), WithAuth(TokenAuth(src)), WithRetry(NoRetry()))
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}

			_, _, err = c.User.Me(t.Context())
			if err == nil {
				t.Fatalf("%s: expected error", name)
			}
			assertClean(t, name+" fmt", fmt.Sprintf("%v %+v %#v", err, err, err))

			var logBuf bytes.Buffer
			slog.New(slog.NewJSONHandler(&logBuf, nil)).Error("req", "err", err)
			assertClean(t, name+" slog", logBuf.String())

			var apiErr *APIError
			if errors.As(err, &apiErr) {
				assertClean(t, name+" body", string(apiErr.Body))
				assertClean(t, name+" header", fmt.Sprintf("%v", apiErr.Header))
				assertClean(t, name+" uri", apiErr.ErrorURI)
			}
		})
	}

	// Regular API error echoing Bearer access token in message, errors[], body, and header.
	t.Run("api_error_echoes_bearer_token", func(t *testing.T) {
		t.Parallel()
		accessTok := "tok+a/b=c ação"
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Echo", r.Header.Get("Authorization"))
			w.WriteHeader(http.StatusBadRequest)
			_, _ = fmt.Fprintf(w, `{"error":"bad","error_description":"token %s %s","errors":[{"code":"e","description":"echo %s","field":"auth %s"}]}`,
				accessTok, url.QueryEscape(accessTok), accessTok, accessTok)
		}))
		t.Cleanup(srv.Close)

		c, err := NewClient(
			WithBaseURL(srv.URL),
			WithAuth(BearerAuth(NewSecret(accessTok))),
			WithRetry(NoRetry()),
		)
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}
		_, _, err = c.User.Me(t.Context())
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("err = %v, want *APIError", err)
		}
		combined := fmt.Sprintf("%v %+v %s %v", apiErr, apiErr, string(apiErr.Body), apiErr.Header)
		for _, bad := range []string{accessTok, url.QueryEscape(accessTok), url.PathEscape(accessTok)} {
			if strings.Contains(combined, bad) {
				t.Errorf("access token variant %q leaked in API error: %s", bad, combined)
			}
		}
	})

	// Helper edge cases for 100% coverage.
	redactAPIError(nil, "sec-123456")
	redactAPIError(&APIError{}, "")
	redactWriteResponseError(nil, "sec-123456")
	redactWriteResponseError(&WriteResponseError{}, "short")
	if got := redactHeader(nil, []string{"sec-123456"}); got != nil {
		t.Fatalf("redactHeader(nil) = %v", got)
	}
	if got := extractBearerToken("Basic abc"); got != "" {
		t.Fatalf("extractBearerToken(Basic) = %q", got)
	}
	if got := extractBearerToken("short"); got != "" {
		t.Fatalf("extractBearerToken(short) = %q", got)
	}
	if got := extractAuthSecrets("rawtoken"); len(got) != 1 || got[0] != "rawtoken" {
		t.Fatalf("extractAuthSecrets(rawtoken) = %v", got)
	}
	if got := extractAuthSecrets(""); len(got) != 0 {
		t.Fatalf("extractAuthSecrets(empty) = %v", got)
	}
	// Tie-breaker in expandSecretVariants when two variants have identical length.
	if vars := expandSecretVariants("bbbbbb", "aaaaaa"); len(vars) != 2 || vars[0] != "aaaaaa" || vars[1] != "bbbbbb" {
		t.Fatalf("expandSecretVariants tie-breaker = %v", vars)
	}

	// Short values (< 6 chars) must NOT be redacted so words like "invalid" stay intact.
	t.Run("short_client_id_does_not_corrupt_error_message", func(t *testing.T) {
		t.Parallel()
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"invalid_client","error_description":"invalid credentials"}`))
		}))
		t.Cleanup(srv.Close)

		src, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     srv.URL + "/security/oauth/token",
			ClientID:     "id",
			ClientSecret: NewSecret("long-secret-value-123"),
		})
		if err != nil {
			t.Fatalf("ClientCredentials: %v", err)
		}
		_, err = src.Token(t.Context())
		var apiErr *APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("err = %v, want *APIError", err)
		}
		if apiErr.Code != "invalid_client" || apiErr.Message != "invalid credentials" {
			t.Fatalf("short client_id corrupted error: code=%q msg=%q", apiErr.Code, apiErr.Message)
		}
	})
}

// TestBodySecretsRedactedInErrorsAndLogs proves that payment_token, partner
// client_secret, and physical webhook hottok (containing +, /, =, space, and
// accents) are sent cleanly on the wire, never appear when printing/logging/
// marshaling the request structs, and are redacted from both APIError and
// WriteResponseError responses and logs.
func TestBodySecretsRedactedInErrorsAndLogs(t *testing.T) {
	t.Parallel()

	const bodySecret = "body+1/2=3 café"
	forbidden := []string{
		bodySecret,
		url.QueryEscape(bodySecret),
		url.PathEscape(bodySecret),
	}
	assertClean := func(t *testing.T, label, s string) {
		t.Helper()
		for _, bad := range forbidden {
			if strings.Contains(s, bad) {
				t.Errorf("body secret variant %q leaked in %s: %.200s", bad, label, s)
			}
		}
	}

	// Verify request structs themselves never expose PaymentToken via fmt/json.
	reqVal := ChargeByValueRequest{PaymentToken: NewSecret(bodySecret), ProductID: 1, Price: Money{Value: "10.00", CurrencyCode: "BRL"}}
	reqOff := ChargeByOfferRequest{PaymentToken: NewSecret(bodySecret), OfferCode: "off1"}
	assertClean(t, "ChargeByValueRequest fmt", fmt.Sprintf("%v %+v %#v", reqVal, reqVal, reqVal))
	assertClean(t, "ChargeByOfferRequest fmt", fmt.Sprintf("%v %+v %#v", reqOff, reqOff, reqOff))

	type bodyCall struct {
		name string
		call func(c *Client) error
	}
	calls := []bodyCall{
		{
			name: "payment_token_value",
			call: func(c *Client) error {
				_, _, err := c.PaymentLinks.ChargeByValue(t.Context(), reqVal)
				return err
			},
		},
		{
			name: "payment_token_offer",
			call: func(c *Client) error {
				_, _, err := c.PaymentLinks.ChargeByOffer(t.Context(), reqOff)
				return err
			},
		},
		{
			name: "partner_client_secret",
			call: func(c *Client) error {
				_, _, err := c.PhysicalProducts.CreateCredential(t.Context(), PartnerCredentialRequest{
					ClientID:     "partner-1",
					ClientSecret: NewSecret(bodySecret),
				})
				return err
			},
		},
		{
			name: "physical_webhook_hottok",
			call: func(c *Client) error {
				_, _, err := c.PhysicalProducts.CreateWebhook(t.Context(), PhysicalWebhookRequest{
					URL:    "https://example.com/wh",
					Events: []string{"ORDER_FULFILLMENT"},
					Hottok: NewSecret(bodySecret),
				})
				return err
			},
		},
	}

	for _, bc := range calls {
		t.Run(bc.name+"_api_error", func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-Id", "req-"+bodySecret)
				w.WriteHeader(http.StatusBadRequest)
				_, _ = fmt.Fprintf(w, `{"error":"bad %s","error_description":"echo %s %s","errors":[{"code":"c","description":"%s","field":"%s"}]}`,
					bodySecret, bodySecret, url.QueryEscape(bodySecret), bodySecret, url.PathEscape(bodySecret))
			}))
			t.Cleanup(srv.Close)

			c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			err = bc.call(c)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("err = %v, want *APIError", err)
			}
			assertClean(t, bc.name+" apiErr", fmt.Sprintf("%v %+v %#v %s %v", apiErr, apiErr, apiErr, string(apiErr.Body), apiErr.Header))
			var logBuf bytes.Buffer
			slog.New(slog.NewJSONHandler(&logBuf, nil)).Error("fail", "err", err)
			assertClean(t, bc.name+" slog", logBuf.String())
		})

		t.Run(bc.name+"_write_unreadable", func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("X-Request-Id", "req-"+bodySecret)
				w.WriteHeader(http.StatusOK)
				// Malformed JSON containing the secret in the syntax error context or request ID.
				_, _ = fmt.Fprintf(w, `{"bad": %s`, bodySecret)
			}))
			t.Cleanup(srv.Close)

			c, err := NewClient(WithBaseURL(srv.URL), WithRetry(NoRetry()))
			if err != nil {
				t.Fatalf("NewClient: %v", err)
			}
			err = bc.call(c)
			if !errors.Is(err, ErrWriteResponseUnreadable) {
				t.Fatalf("err = %v, want ErrWriteResponseUnreadable", err)
			}
			assertClean(t, bc.name+" writeErr", fmt.Sprintf("%v %+v %#v", err, err, err))
			var logBuf bytes.Buffer
			slog.New(slog.NewJSONHandler(&logBuf, nil)).Error("fail", "err", err)
			assertClean(t, bc.name+" write slog", logBuf.String())
		})
	}

	// Direct check that redactWriteResponseError replaces an underlying error
	// whose message echoes a secret.
	wr := &WriteResponseError{
		StatusCode: http.StatusOK,
		RequestID:  "req-" + bodySecret,
		Err:        fmt.Errorf("server echoed %s and %s", bodySecret, url.QueryEscape(bodySecret)),
	}
	redactWriteResponseError(wr, bodySecret)
	assertClean(t, "redactWriteResponseError direct", fmt.Sprintf("%v %+v %#v", wr, wr, wr))
}

// TestRevokedTokenInvalidationOn401 proves that a 401 Unauthorized discards
// the revoked cached token from the internal OAuth 2.0 source:
//   - GET retries once immediately with a fresh token and succeeds;
//   - Write methods (PUT/POST) do NOT retry, but discard the revoked token so
//     the next call automatically refreshes;
//   - Invalidating an old token never clears a newer cached token.
func TestRevokedTokenInvalidationOn401(t *testing.T) {
	t.Parallel()

	t.Run("get_retries_once_with_fresh_token", func(t *testing.T) {
		t.Parallel()
		var tokenCalls atomic.Int32
		var apiCalls atomic.Int32

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/security/oauth/token" {
				n := tokenCalls.Add(1)
				_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d","token_type":"bearer","expires_in":3600}`, n)
				return
			}
			apiCalls.Add(1)
			if r.Header.Get("Authorization") == "Bearer tok-1" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"invalid_token","error_description":"revoked"}`))
				return
			}
			_, _ = w.Write([]byte(`{"id":1,"ucode":"usr-1","name":"Ada","email":"ada@example.com"}`))
		}))
		t.Cleanup(srv.Close)

		src, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     srv.URL + "/security/oauth/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
		})
		if err != nil {
			t.Fatalf("ClientCredentials: %v", err)
		}
		c, err := NewClient(WithBaseURL(srv.URL), WithAuth(TokenAuth(src)), WithRetry(NoRetry()))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}

		me, _, err := c.User.Me(t.Context())
		if err != nil || me.UCode != "usr-1" {
			t.Fatalf("User.Me = %+v, %v", me, err)
		}
		if tokenCalls.Load() != 2 || apiCalls.Load() != 2 {
			t.Fatalf("tokenCalls=%d apiCalls=%d, want 2 and 2", tokenCalls.Load(), apiCalls.Load())
		}
	})

	t.Run("write_does_not_retry_but_next_call_refreshes", func(t *testing.T) {
		t.Parallel()
		var tokenCalls atomic.Int32
		var refundCalls atomic.Int32

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/security/oauth/token" {
				n := tokenCalls.Add(1)
				_, _ = fmt.Fprintf(w, `{"access_token":"tok-%d","token_type":"bearer","expires_in":3600}`, n)
				return
			}
			if strings.HasSuffix(r.URL.Path, "/refund") {
				refundCalls.Add(1)
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"invalid_token","error_description":"revoked"}`))
				return
			}
			if r.Header.Get("Authorization") != "Bearer tok-2" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			_, _ = w.Write([]byte(`{"id":1,"ucode":"usr-2","name":"Ada","email":"ada@example.com"}`))
		}))
		t.Cleanup(srv.Close)

		src, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     srv.URL + "/security/oauth/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
		})
		if err != nil {
			t.Fatalf("ClientCredentials: %v", err)
		}
		c, err := NewClient(WithBaseURL(srv.URL), WithAuth(TokenAuth(src)), WithRetry(DefaultRetryPolicy()))
		if err != nil {
			t.Fatalf("NewClient: %v", err)
		}

		// Write receives 401 -> does NOT retry, returns ErrUnauthorized.
		_, _, err = c.Sales.Refund(t.Context(), "HP1")
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("Refund err = %v, want ErrUnauthorized", err)
		}
		if refundCalls.Load() != 1 {
			t.Fatalf("refundCalls = %d, want 1", refundCalls.Load())
		}

		// Next call automatically refreshes to tok-2 and succeeds.
		me, _, err := c.User.Me(t.Context())
		if err != nil || me.UCode != "usr-2" {
			t.Fatalf("User.Me after refund 401 = %+v, %v", me, err)
		}
		if tokenCalls.Load() != 2 {
			t.Fatalf("tokenCalls = %d, want 2", tokenCalls.Load())
		}
	})

	t.Run("invalidate_only_matching_token", func(t *testing.T) {
		t.Parallel()
		src, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     "https://auth.example/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
		})
		if err != nil {
			t.Fatalf("ClientCredentials: %v", err)
		}
		cc := src.(*clientCredentialsSource)
		cc.token = Token{AccessToken: NewSecret("fresh-tok")}

		// Empty token and mismatched token must NOT clear fresh-tok.
		cc.invalidateToken(Secret{})
		cc.invalidateToken(NewSecret("old-tok"))
		if cc.token.AccessToken.Reveal() != "fresh-tok" {
			t.Fatalf("fresh token was unexpectedly cleared")
		}

		// Non-invalidatable TokenSource is safely ignored by tokenAuth.
		ta := TokenAuth(staticTokenSource{tok: Token{AccessToken: NewSecret("ext")}}).(*tokenAuth)
		ta.invalidateToken(NewSecret("ext"))
	})
}
