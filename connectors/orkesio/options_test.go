package orkesio

import (
	"log/slog"
	"testing"
	"time"
)

// TestOptionsValidation verifies validation of all Client options.
func TestOptionsValidation(t *testing.T) {
	badOpts := []struct {
		name string
		opt  Option
	}{
		{"empty baseURL", WithBaseURL("")},
		{"malformed baseURL", WithBaseURL("://bad")},
		{"ftp scheme", WithBaseURL("ftp://example.orkesio.dev")},
		{"missing host", WithBaseURL("https:///path")},
		{"insecure http", WithBaseURL("http://example.orkesio.dev")},
		{"userinfo", WithBaseURL("https://user:pass@example.orkesio.dev")},
		{"query", WithBaseURL("https://example.orkesio.dev?a=1")},
		{"fragment", WithBaseURL("https://example.orkesio.dev#frag")},
		{"empty token", WithToken(Secret{})},
		{"empty inboxID", WithInboxID(" ")},
		{"CRLF inboxID", WithInboxID("inb\r\n")},
		{"empty adminToken", WithAdminToken(Secret{})},
		{"nil httpClient", WithHTTPClient(nil)},
		{"zero timeout", WithTimeout(0)},
		{"empty userAgent", WithUserAgent(" ")},
		{"CRLF userAgent", WithUserAgent("ua\n")},
		{"empty header name", WithHeader("", "v")},
		{"bad header name", WithHeader("Bad Name", "v")},
		{"bad header value", WithHeader("X-Test", "bad\r\n")},
		{"forbidden Authorization", WithHeader("Authorization", "Bearer x")},
		{"forbidden token", WithHeader("token", "x")},
		{"forbidden inboxid", WithHeader("inboxid", "x")},
		{"forbidden admintoken", WithHeader("admintoken", "x")},
		{"forbidden Host", WithHeader("Host", "x")},
		{"forbidden Content-Length", WithHeader("Content-Length", "1")},
		{"bad retry", WithRetry(RetryPolicy{MaxAttempts: 0})},
		{"nil logger", WithLogger(nil)},
		{"zero maxResponseBytes", WithMaxResponseBytes(0)},
	}

	for _, tc := range badOpts {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewClient(WithBaseURL("https://example.orkesio.dev"), tc.opt); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}

	// Valid options including loopback HTTP and tab in header value.
	logger := slog.New(slog.DiscardHandler)
	c, err := NewClient(
		WithBaseURL("http://127.0.0.1:8080"),
		WithToken(NewSecret("tok")),
		WithInboxID("inb_1"),
		WithAdminToken(NewSecret("adm")),
		WithTimeout(5*time.Second),
		WithUserAgent("custom-agent/1.0"),
		WithHeader("X-App", "a\tb"),
		WithRetry(NoRetry()),
		WithLogger(logger),
		WithMaxResponseBytes(1024),
	)
	if err != nil {
		t.Fatalf("valid options failed: %v", err)
	}
	if c.userAgent != "custom-agent/1.0" || c.maxResponseBytes != 1024 {
		t.Fatalf("options not applied")
	}

	// localhost and ::1 loopback allowed.
	for _, raw := range []string{"http://localhost:8080", "http://[::1]:8080"} {
		if _, err := NewClient(WithBaseURL(raw)); err != nil {
			t.Fatalf("loopback %s failed: %v", raw, err)
		}
	}
}
