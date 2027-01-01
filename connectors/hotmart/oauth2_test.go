package hotmart

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

// TestClientCredentialsValidation verifies configuration validation rules for
// [ClientCredentials].
func TestClientCredentialsValidation(t *testing.T) {
	cases := []struct {
		name string
		cfg  ClientCredentialsConfig
	}{
		{
			name: "invalid token url",
			cfg:  ClientCredentialsConfig{TokenURL: "http://remote.example/token", ClientID: "id", ClientSecret: NewSecret("sec")},
		},
		{
			name: "empty client id",
			cfg:  ClientCredentialsConfig{ClientSecret: NewSecret("sec")},
		},
		{
			name: "empty client secret",
			cfg:  ClientCredentialsConfig{ClientID: "id"},
		},
		{
			name: "negative timeout",
			cfg:  ClientCredentialsConfig{ClientID: "id", ClientSecret: NewSecret("sec"), Timeout: -time.Second},
		},
		{
			name: "negative expiry skew",
			cfg:  ClientCredentialsConfig{ClientID: "id", ClientSecret: NewSecret("sec"), ExpirySkew: -time.Second},
		},
		{
			name: "negative max response bytes",
			cfg:  ClientCredentialsConfig{ClientID: "id", ClientSecret: NewSecret("sec"), MaxResponseBytes: -1},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ClientCredentials(tc.cfg); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

// TestClientCredentialsHotmartWireFormatAndSecurity proves that Hotmart's
// OAuth 2.0 format (Basic header + query params + application/json) is sent,
// and that client_id/client_secret NEVER leak in errors or redirects.
func TestClientCredentialsHotmartWireFormatAndSecurity(t *testing.T) {
	secretVal := "super-secret-hotmart-999"
	clientID := "client-id-hotmart-888"
	expectedBasic := "Basic " + base64.StdEncoding.EncodeToString([]byte(clientID+":"+secretVal))

	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Content-Type = %q, want application/json", r.Header.Get("Content-Type"))
		}
		if r.Header.Get("Authorization") != expectedBasic {
			t.Errorf("Authorization = %q, want %q", r.Header.Get("Authorization"), expectedBasic)
		}
		q := r.URL.Query()
		if q.Get("grant_type") != "client_credentials" || q.Get("client_id") != clientID || q.Get("client_secret") != secretVal {
			t.Errorf("unexpected query: %v", q)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok-1","token_type":"bearer","expires_in":3600}`))
	}))
	defer srv.Close()

	now := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
	src, err := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     srv.URL + "/security/oauth/token",
		ClientID:     clientID,
		ClientSecret: NewSecret(secretVal),
		Now:          func() time.Time { return now },
	})
	if err != nil {
		t.Fatalf("ClientCredentials: %v", err)
	}

	tok1, err := src.Token(context.Background())
	if err != nil || tok1.AccessToken.Reveal() != "tok-1" {
		t.Fatalf("Token 1 = %+v, %v", tok1, err)
	}
	// Cached hit.
	tok2, err := src.Token(context.Background())
	if err != nil || tok2.AccessToken.Reveal() != "tok-1" {
		t.Fatalf("Token 2 = %+v, %v", tok2, err)
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}

	// Advance clock inside skew window -> refresh triggers.
	now = now.Add(3580 * time.Second)
	if _, refreshErr := src.Token(context.Background()); refreshErr != nil {
		t.Fatalf("Token refresh: %v", refreshErr)
	}
	if calls.Load() != 2 {
		t.Fatalf("calls = %d, want 2", calls.Load())
	}

	// Token with no expires_in stays valid indefinitely.
	noExpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"access_token":"no-exp"}`))
	}))
	defer noExpSrv.Close()
	noExpSrc, _ := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     noExpSrv.URL,
		ClientID:     clientID,
		ClientSecret: NewSecret(secretVal),
		Basic:        NewSecret("Y3VzdG9tLWJhc2lj"),
	})
	t1, err := noExpSrc.Token(context.Background())
	if err != nil || !t1.Expiry.IsZero() {
		t.Fatalf("no-exp token = %+v, %v", t1, err)
	}
	if _, cacheErr := noExpSrc.Token(context.Background()); cacheErr != nil {
		t.Fatalf("no-exp cached: %v", cacheErr)
	}

	// Redirect on token endpoint is blocked and secret NEVER appears in error.
	redirSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/other", http.StatusFound)
	}))
	defer redirSrv.Close()
	redirSrc, _ := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     redirSrv.URL + "/token",
		ClientID:     clientID,
		ClientSecret: NewSecret(secretVal),
	})
	_, err = redirSrc.Token(context.Background())
	if !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("redirect err = %v, want errRedirectBlocked", err)
	}
	if strings.Contains(err.Error(), secretVal) || strings.Contains(err.Error(), clientID) {
		t.Fatalf("secret leaked in redirect error: %v", err)
	}

	// Transport failure also strips secret from error.
	closedSrv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	closedURL := closedSrv.URL
	closedSrv.Close()
	closedSrc, _ := ClientCredentials(ClientCredentialsConfig{
		TokenURL:     closedURL + "/token",
		ClientID:     clientID,
		ClientSecret: NewSecret(secretVal),
	})
	_, err = closedSrc.Token(context.Background())
	if err == nil {
		t.Fatal("expected transport error")
	}
	if strings.Contains(err.Error(), secretVal) || strings.Contains(err.Error(), clientID) {
		t.Fatalf("secret leaked in transport error: %v", err)
	}
}

// TestClientCredentialsSingleFlightAndCancelIsolation proves using
// testing/synctest that only one refresh runs at a time and canceling one
// caller does not abort the refresh for concurrent waiters.
func TestClientCredentialsSingleFlightAndCancelIsolation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var calls atomic.Int32
		release := make(chan struct{})
		started := make(chan struct{})

		rt := roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			if calls.Add(1) == 1 {
				close(started)
			}
			<-release
			return &http.Response{
				StatusCode: http.StatusOK,
				Header:     http.Header{"Content-Type": []string{"application/json"}},
				Body:       newBytesReadCloser(`{"access_token":"shared-tok","expires_in":3600}`),
			}, nil
		})

		src, err := ClientCredentials(ClientCredentialsConfig{
			TokenURL:     "https://auth.example/token",
			ClientID:     "cid",
			ClientSecret: NewSecret("csec"),
			HTTPClient:   &http.Client{Transport: rt},
		})
		if err != nil {
			t.Fatalf("ClientCredentials: %v", err)
		}

		ctx1, cancel1 := context.WithCancel(context.Background())
		var err1, err2 error
		var tok2 Token
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_, err1 = src.Token(ctx1)
		}()
		go func() {
			defer wg.Done()
			<-started
			tok2, err2 = src.Token(context.Background())
		}()

		<-started
		synctest.Wait()
		cancel1()
		synctest.Wait()
		close(release)
		wg.Wait()

		if !errors.Is(err1, context.Canceled) {
			t.Fatalf("caller 1 err = %v, want context.Canceled", err1)
		}
		if err2 != nil || tok2.AccessToken.Reveal() != "shared-tok" {
			t.Fatalf("caller 2 = %+v, %v, want shared-tok", tok2, err2)
		}
		if calls.Load() != 1 {
			t.Fatalf("token calls = %d, want 1", calls.Load())
		}
	})
}

// TestClientCredentialsErrorResponses covers canceled context, non-2xx OAuth
// errors with Retry-After, oversized body, invalid JSON, and empty access_token.
func TestClientCredentialsErrorResponses(t *testing.T) {
	t.Run("pre-canceled context", func(t *testing.T) {
		src, _ := ClientCredentials(ClientCredentialsConfig{ClientID: "id", ClientSecret: NewSecret("sec")})
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := src.Token(ctx); !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	})

	t.Run("non-2xx with error_description and retry-after", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", "5")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized_client","error_description":"bad creds","error_uri":"https://docs.example"}`))
		}))
		defer srv.Close()
		src, _ := ClientCredentials(ClientCredentialsConfig{
			TokenURL: srv.URL, ClientID: "id", ClientSecret: NewSecret("sec"),
		})
		_, err := src.Token(context.Background())
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Code != "unauthorized_client" || apiErr.RetryAfter != 5*time.Second || apiErr.ErrorURI != "https://docs.example" {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("oversized token body", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(strings.Repeat("a", 256)))
		}))
		defer srv.Close()
		src, _ := ClientCredentials(ClientCredentialsConfig{
			TokenURL: srv.URL, ClientID: "id", ClientSecret: NewSecret("sec"), MaxResponseBytes: 32,
		})
		if _, err := src.Token(context.Background()); !errors.Is(err, ErrResponseTooLarge) {
			t.Fatalf("err = %v, want ErrResponseTooLarge", err)
		}
	})

	t.Run("invalid json", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`not-json`))
		}))
		defer srv.Close()
		src, _ := ClientCredentials(ClientCredentialsConfig{
			TokenURL: srv.URL, ClientID: "id", ClientSecret: NewSecret("sec"),
		})
		if _, err := src.Token(context.Background()); err == nil {
			t.Fatal("expected decode error")
		}
	})

	t.Run("missing access_token", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(`{"token_type":"bearer"}`))
		}))
		defer srv.Close()
		src, _ := ClientCredentials(ClientCredentialsConfig{
			TokenURL: srv.URL, ClientID: "id", ClientSecret: NewSecret("sec"),
		})
		if _, err := src.Token(context.Background()); err == nil {
			t.Fatal("expected missing access_token error")
		}
	})

	t.Run("invalid request build", func(t *testing.T) {
		src := &clientCredentialsSource{
			tokenURL:     &url.URL{Scheme: "http\x7f", Host: "example.com"},
			clientID:     "id",
			clientSecret: NewSecret("sec"),
			basic:        NewSecret("YmFzaWM="),
			now:          time.Now,
		}
		if _, err := src.fetchToken(context.Background()); err == nil {
			t.Fatal("expected build request error")
		}
	})
}

// bytesReadCloser wraps a string as an [io.ReadCloser].
type bytesReadCloser struct {
	// Reader provides the underlying string bytes.
	*strings.Reader
}

// Close is a no-op closer for [bytesReadCloser].
func (bytesReadCloser) Close() error { return nil }

// newBytesReadCloser returns an [io.ReadCloser] reading from s.
func newBytesReadCloser(s string) bytesReadCloser {
	return bytesReadCloser{Reader: strings.NewReader(s)}
}
