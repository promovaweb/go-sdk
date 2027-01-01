package chatwoot

import (
	"log/slog"
	"net/http"
	"testing"
	"time"
)

// TestOptionsValidation verifies client option validation including self-hosted HTTP rules.
func TestOptionsValidation(t *testing.T) {
	// Plain HTTP rejected for non-loopback unless WithAllowInsecureHTTP is set.
	if _, err := NewPublicClient(WithBaseURL("http://chat.example.com")); err == nil {
		t.Fatal("expected error for non-loopback http without WithAllowInsecureHTTP")
	}
	if _, err := NewPublicClient(WithBaseURL("http://chat.example.com"), WithAllowInsecureHTTP()); err != nil {
		t.Fatalf("expected http with WithAllowInsecureHTTP to succeed, got %v", err)
	}
	// Order of WithAllowInsecureHTTP and WithBaseURL does not matter.
	if _, err := NewPublicClient(WithAllowInsecureHTTP(), WithBaseURL("http://10.0.0.5:3000/")); err != nil {
		t.Fatalf("expected http with WithAllowInsecureHTTP first to succeed, got %v", err)
	}
	// Loopback HTTP allowed without extra option.
	for _, u := range []string{"http://localhost:3000", "http://127.0.0.1:3000", "http://[::1]:3000"} {
		if _, err := NewPublicClient(WithBaseURL(u)); err != nil {
			t.Fatalf("loopback %s: %v", u, err)
		}
	}

	// Malformed base URLs.
	for _, bad := range []string{
		"",
		"://bad",
		"ftp://chat.example.com",
		"https:///no-host",
		"https://user:pass@chat.example.com",
		"https://chat.example.com?x=1",
		"https://chat.example.com#frag",
	} {
		if _, err := NewPublicClient(WithBaseURL(bad)); err == nil {
			t.Fatalf("expected error for base URL %q", bad)
		}
	}

	// WithHeader blocks sensitive headers and invalid names/values.
	for _, h := range []string{"Authorization", "api_access_token", "Host", "Content-Length", "bad name", ""} {
		if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithHeader(h, "val")); err == nil {
			t.Fatalf("expected error for header %q", h)
		}
	}
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithHeader("X-Test", "bad\r\nval")); err == nil {
		t.Fatal("expected error for CRLF header value")
	}

	// Other option validation checks.
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithHTTPClient(nil)); err == nil {
		t.Fatal("expected error for nil http client")
	}
	if _, err := NewClient(WithBaseURL("https://chat.example.com"), WithAuth(nil)); err == nil {
		t.Fatal("expected error for nil auth")
	}
	if _, err := NewClient(WithBaseURL("https://chat.example.com"), WithBearerToken(Secret{})); err == nil {
		t.Fatal("expected error for empty bearer token")
	}
	if _, err := NewClient(WithBaseURL("https://chat.example.com"), WithAPIKey(Secret{})); err == nil {
		t.Fatal("expected error for empty api key")
	}
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithTimeout(0)); err == nil {
		t.Fatal("expected error for zero timeout")
	}
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithUserAgent("")); err == nil {
		t.Fatal("expected error for empty user agent")
	}
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithLogger(nil)); err == nil {
		t.Fatal("expected error for nil logger")
	}
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithMaxResponseBytes(0)); err == nil {
		t.Fatal("expected error for zero max response bytes")
	}
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithRetry(RetryPolicy{MaxAttempts: 0})); err == nil {
		t.Fatal("expected error for invalid retry policy")
	}

	// Valid options combined.
	if _, err := NewPublicClient(
		WithBaseURL("https://chat.example.com"),
		WithHTTPClient(&http.Client{}),
		WithTimeout(5*time.Second),
		WithUserAgent("custom/1.0"),
		WithHeader("X-App", "test\tok"),
		WithRetry(NoRetry()),
		WithLogger(slog.Default()),
		WithMaxResponseBytes(1024),
	); err != nil {
		t.Fatalf("valid options failed: %v", err)
	}
}
