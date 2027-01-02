package api_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/promovaweb/go-sdk/runtime/api"
)

func TestNewClientValidation(t *testing.T) {
	if _, err := api.NewClient(""); err == nil {
		t.Fatal("expected error for empty baseURL")
	}
	if _, err := api.NewClient("ftp://example.com"); err == nil {
		t.Fatal("expected error for non-http scheme")
	}
	if _, err := api.NewClient("https://"); err == nil {
		t.Fatal("expected error for missing host")
	}
	if _, err := api.NewClient("https://api.example.com", api.WithMaxRetries(-1)); err == nil {
		t.Fatal("expected error for negative max retries")
	}
	if _, err := api.NewClient("https://api.example.com", api.WithRetryBaseDelay(-time.Second)); err == nil {
		t.Fatal("expected error for negative retry base delay")
	}
	if _, err := api.NewClient("https://api.example.com", api.WithTimeout(-time.Second)); err == nil {
		t.Fatal("expected error for negative timeout")
	}
	if _, err := api.NewClient("https://api.example.com", api.WithMaxResponseBytes(0)); err == nil {
		t.Fatal("expected error for zero max response bytes")
	}
}

func TestHTTPMethodsAndHeaders(t *testing.T) {
	type payload struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer secret-token-123" {
			t.Errorf("Authorization = %q, want Bearer secret-token-123", got)
		}
		if got := r.Header.Get("User-Agent"); got != "custom-agent/2.0" {
			t.Errorf("User-Agent = %q, want custom-agent/2.0", got)
		}
		if got := r.Header.Get("X-Tenant-ID"); got != "acme" {
			t.Errorf("X-Tenant-ID = %q, want acme", got)
		}

		switch r.Method {
		case http.MethodGet:
			if r.URL.Path != "/v1/items/1" || r.URL.Query().Get("expand") != "true" {
				t.Errorf("unexpected GET URL: %s", r.URL.String())
			}
			_ = json.NewEncoder(w).Encode(payload{ID: "1", Name: "alpha"})
		case http.MethodPost, http.MethodPut, http.MethodPatch:
			var in payload
			if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
				t.Errorf("decode %s body: %v", r.Method, err)
			}
			in.Name = r.Method + ":" + in.Name
			_ = json.NewEncoder(w).Encode(in)
		case http.MethodDelete:
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer srv.Close()

	callerHC := &http.Client{Timeout: 5 * time.Second}
	client, err := api.NewClient(
		srv.URL+"/v1",
		api.WithHTTPClient(callerHC),
		api.WithUserAgent("custom-agent/2.0"),
		api.WithBearerToken(api.Secret("secret-token-123")),
		api.WithHeader("X-Tenant-ID", "acme"),
		api.WithTimeout(10*time.Second),
	)
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}
	if callerHC.Timeout != 5*time.Second {
		t.Fatalf("caller http.Client was mutated: timeout = %v", callerHC.Timeout)
	}

	ctx := t.Context()

	var got payload
	if err := client.Get(ctx, "/items/1?expand=true", &got); err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if got.ID != "1" || got.Name != "alpha" {
		t.Fatalf("Get() = %+v", got)
	}

	for _, tc := range []struct {
		method string
		fn     func(context.Context, string, any, any) error
	}{
		{http.MethodPost, client.Post},
		{http.MethodPut, client.Put},
		{http.MethodPatch, client.Patch},
	} {
		var out payload
		if err := tc.fn(ctx, "/items", payload{ID: "2", Name: "beta"}, &out); err != nil {
			t.Fatalf("%s() error: %v", tc.method, err)
		}
		if out.Name != tc.method+":beta" {
			t.Fatalf("%s() = %+v", tc.method, out)
		}
	}

	if err := client.Delete(ctx, "/items/2", nil); err != nil {
		t.Fatalf("Delete() error: %v", err)
	}

	// Absolute URLs in path must be rejected to prevent token leakage.
	if err := client.Get(ctx, "https://evil.example/leak", nil); err == nil {
		t.Fatal("expected error for absolute request path")
	}
}

func TestGetRetriesOn503And429(t *testing.T) {
	t.Run("GET retries 503 and succeeds", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n := attempts.Add(1)
			if n < 3 {
				w.WriteHeader(http.StatusServiceUnavailable)
				_, _ = w.Write([]byte(`{"code":"unavailable","message":"try again"}`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer srv.Close()

		client, err := api.NewClient(
			srv.URL,
			api.WithMaxRetries(3),
			api.WithRetryBaseDelay(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		var out struct {
			OK bool `json:"ok"`
		}
		if err := client.Get(t.Context(), "/health", &out); err != nil {
			t.Fatalf("Get() error: %v", err)
		}
		if !out.OK {
			t.Fatal("expected ok=true")
		}
		if got := attempts.Load(); got != 3 {
			t.Fatalf("attempts = %d, want 3", got)
		}
	})

	t.Run("GET retries 429 and returns ErrRateLimited when exhausted", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			w.Header().Set("Retry-After", "0")
			w.Header().Set("X-Request-Id", "req-rate-1")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"code":"rate_limit","message":"slow down"}`))
		}))
		defer srv.Close()

		client, err := api.NewClient(
			srv.URL,
			api.WithMaxRetries(2),
			api.WithRetryBaseDelay(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		err = client.Get(t.Context(), "/limited", nil)
		if !errors.Is(err, api.ErrRateLimited) {
			t.Fatalf("expected ErrRateLimited, got %v", err)
		}
		if got := attempts.Load(); got != 3 {
			t.Fatalf("attempts = %d, want 3 (1 initial + 2 retries)", got)
		}
	})

	t.Run("GET respects Retry-After header and honors context cancellation", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			w.Header().Set("Retry-After", "10")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = w.Write([]byte(`{"message":"rate limited"}`))
		}))
		defer srv.Close()

		client, err := api.NewClient(
			srv.URL,
			api.WithMaxRetries(2),
			api.WithRetryBaseDelay(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
		defer cancel()

		err = client.Get(ctx, "/limited", nil)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected context.DeadlineExceeded while waiting Retry-After, got %v", err)
		}
		if got := attempts.Load(); got != 1 {
			t.Fatalf("attempts = %d, want 1", got)
		}
	})
}

func TestWritesNeverRetryAndNeverFollowRedirects(t *testing.T) {
	t.Run("POST on 503 does not retry", func(t *testing.T) {
		var attempts atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			attempts.Add(1)
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = w.Write([]byte(`{"code":"unavailable","message":"busy"}`))
		}))
		defer srv.Close()

		client, err := api.NewClient(
			srv.URL,
			api.WithMaxRetries(3),
			api.WithRetryBaseDelay(time.Millisecond),
		)
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		err = client.Post(t.Context(), "/orders", map[string]string{"sku": "A1"}, nil)
		if !errors.Is(err, api.ErrServer) {
			t.Fatalf("expected ErrServer, got %v", err)
		}
		if got := attempts.Load(); got != 1 {
			t.Fatalf("POST attempts = %d, want 1 (writes must never retry)", got)
		}
	})

	t.Run("POST does not follow redirects while GET does", func(t *testing.T) {
		var targetHits atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.URL.Path {
			case "/redirect":
				http.Redirect(w, r, "/target", http.StatusFound)
			case "/target":
				targetHits.Add(1)
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(`{"ok":true}`))
			}
		}))
		defer srv.Close()

		client, err := api.NewClient(srv.URL)
		if err != nil {
			t.Fatalf("NewClient() error: %v", err)
		}

		err = client.Post(t.Context(), "/redirect", map[string]string{"k": "v"}, nil)
		var apiErr *api.APIError
		if !errors.As(err, &apiErr) {
			t.Fatalf("expected *APIError for unfollowed POST redirect, got %v", err)
		}
		if apiErr.StatusCode != http.StatusFound {
			t.Fatalf("StatusCode = %d, want 302", apiErr.StatusCode)
		}
		if targetHits.Load() != 0 {
			t.Fatalf("redirect target was hit %d times on POST, want 0", targetHits.Load())
		}

		var out struct {
			OK bool `json:"ok"`
		}
		if err := client.Get(t.Context(), "/redirect", &out); err != nil {
			t.Fatalf("GET redirect error: %v", err)
		}
		if !out.OK || targetHits.Load() != 1 {
			t.Fatalf("expected GET to follow redirect, out=%+v hits=%d", out, targetHits.Load())
		}
	})
}

func TestAPIErrorParsingAndSecretRedaction(t *testing.T) {
	const token = "tok_live_never_leak_this_12345"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", "req-abc-99")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":{"code":"invalid_token","message":"rejected token ` + token + `"}}`))
	}))
	defer srv.Close()

	client, err := api.NewClient(
		srv.URL,
		api.WithBearerToken(api.Secret(token)),
	)
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	err = client.Get(t.Context(), "/me", nil)
	if !errors.Is(err, api.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}

	var apiErr *api.APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *APIError, got %T", err)
	}
	if apiErr.Code != "invalid_token" {
		t.Fatalf("Code = %q, want invalid_token", apiErr.Code)
	}
	if apiErr.RequestID != "req-abc-99" {
		t.Fatalf("RequestID = %q, want req-abc-99", apiErr.RequestID)
	}
	if strings.Contains(apiErr.Error(), token) || strings.Contains(apiErr.Message, token) || strings.Contains(apiErr.Body, token) {
		t.Fatalf("secret leaked in APIError: msg=%q body=%q err=%q", apiErr.Message, apiErr.Body, apiErr.Error())
	}
	if !strings.Contains(apiErr.Message, "[REDACTED]") {
		t.Fatalf("expected [REDACTED] in APIError.Message, got %q", apiErr.Message)
	}
}

func TestTimeoutAndContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(500 * time.Millisecond):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()

	client, err := api.NewClient(
		srv.URL,
		api.WithTimeout(40*time.Millisecond),
		api.WithMaxRetries(0),
	)
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	if err := client.Get(t.Context(), "/slow", nil); err == nil {
		t.Fatal("expected timeout error")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := client.Get(ctx, "/slow", nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestPageGenericDecoding(t *testing.T) {
	type user struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(api.Page[user]{
			Items:      []user{{ID: "u1", Name: "Ana"}, {ID: "u2", Name: "Bruno"}},
			NextCursor: "cur_2",
			Total:      10,
			HasMore:    true,
		})
	}))
	defer srv.Close()

	client, err := api.NewClient(srv.URL)
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	var page api.Page[user]
	if err := client.Get(t.Context(), "/users", &page); err != nil {
		t.Fatalf("Get() error: %v", err)
	}
	if len(page.Items) != 2 || page.NextCursor != "cur_2" || page.Total != 10 || !page.HasMore {
		t.Fatalf("unexpected page: %+v", page)
	}
}

func TestMaxResponseBytesLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":"` + strings.Repeat("a", 256) + `"}`))
	}))
	defer srv.Close()

	client, err := api.NewClient(srv.URL, api.WithMaxResponseBytes(64))
	if err != nil {
		t.Fatalf("NewClient() error: %v", err)
	}

	var out map[string]string
	err = client.Get(t.Context(), "/large", &out)
	if err == nil || !strings.Contains(err.Error(), "exceeds limit") {
		t.Fatalf("expected response size limit error, got %v", err)
	}
}
