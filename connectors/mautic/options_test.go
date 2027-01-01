package mautic

import (
	"io"
	"log/slog"
	"testing"
	"time"
)

// TestOptionsValidation verifies client Option validation rules.
func TestOptionsValidation(t *testing.T) {
	badURLs := []string{
		"",
		"   ",
		"://bad",
		"ftp://mautic.example",
		"https:///no-host",
		"http://mautic.example",
		"https://user:pass@mautic.example",
		"https://mautic.example?a=1",
		"https://mautic.example#frag",
	}
	for _, raw := range badURLs {
		if _, err := parseAndValidateBaseURL(raw, false); err == nil {
			t.Errorf("parseAndValidateBaseURL(%q) = nil, want error", raw)
		}
	}

	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithHTTPClient(nil)); err == nil {
		t.Fatal("expected error for nil http client")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithAuth(nil)); err == nil {
		t.Fatal("expected error for nil auth")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithTimeout(-time.Second)); err == nil {
		t.Fatal("expected error for negative timeout")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithUserAgent("")); err == nil {
		t.Fatal("expected error for empty user agent")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithUserAgent("bad\r\nua")); err == nil {
		t.Fatal("expected error for CRLF user agent")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithHeader("", "v")); err == nil {
		t.Fatal("expected error for empty header name")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithHeader("Bad Name", "v")); err == nil {
		t.Fatal("expected error for invalid header name")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithHeader("X-Test", "bad\nval")); err == nil {
		t.Fatal("expected error for invalid header value")
	}
	for _, forbidden := range []string{"Authorization", "Host", "Content-Length"} {
		if _, err := NewClient(WithBaseURL("https://mautic.example"), WithHeader(forbidden, "v")); err == nil {
			t.Errorf("expected error for forbidden header %q", forbidden)
		}
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithRetry(RetryPolicy{MaxAttempts: 0})); err == nil {
		t.Fatal("expected error for invalid retry policy")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithLogger(nil)); err == nil {
		t.Fatal("expected error for nil logger")
	}
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithMaxResponseBytes(0)); err == nil {
		t.Fatal("expected error for zero max response bytes")
	}

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c, err := NewClient(
		WithBaseURL("https://mautic.example"),
		WithUserAgent("custom-agent/1.0"),
		WithHeader("X-App", "test\tval"),
		WithRetry(NoRetry()),
		WithLogger(logger),
		WithMaxResponseBytes(4096),
	)
	if err != nil {
		t.Fatalf("valid options: %v", err)
	}
	if c.userAgent != "custom-agent/1.0" || c.maxResponseBytes != 4096 {
		t.Fatalf("unexpected client state: %+v", c)
	}
	if !isLoopbackHost("::1") || !isLoopbackHost("localhost") || isLoopbackHost("example.com") {
		t.Fatal("unexpected isLoopbackHost result")
	}
	if !isValidHeaderName("X-Custom_1!#$%&'*+.^`|~") {
		t.Fatal("expected valid RFC 7230 token")
	}
}
