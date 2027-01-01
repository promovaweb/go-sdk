package supabase

import (
	"log/slog"
	"testing"
	"time"
)

// TestCommonOptionsValidation covers validation branches of all shared options.
func TestCommonOptionsValidation(t *testing.T) {
	t.Parallel()

	badURLs := []string{
		"",
		"   ",
		"://bad",
		"ftp://api.supabase.com",
		"https://",
		"http://api.supabase.com",
		"https://user:pass@api.supabase.com",
		"https://api.supabase.com?x=1",
		"https://api.supabase.com#frag",
	}
	for _, u := range badURLs {
		if _, err := NewManagementClient(WithBaseURL(u)); err == nil {
			t.Errorf("WithBaseURL(%q) succeeded, want error", u)
		}
	}

	if _, err := NewManagementClient(WithHTTPClient(nil)); err == nil {
		t.Error("WithHTTPClient(nil) succeeded, want error")
	}
	if _, err := NewManagementClient(WithTimeout(0)); err == nil {
		t.Error("WithTimeout(0) succeeded, want error")
	}
	if _, err := NewManagementClient(WithUserAgent("")); err == nil {
		t.Error("WithUserAgent empty succeeded, want error")
	}
	if _, err := NewManagementClient(WithUserAgent("bad\r\nua")); err == nil {
		t.Error("WithUserAgent with CRLF succeeded, want error")
	}
	if _, err := NewManagementClient(WithUserAgent("custom/1.0\tbeta")); err != nil {
		t.Errorf("WithUserAgent with tab failed: %v", err)
	}
	if _, err := NewManagementClient(WithHeader("", "v")); err == nil {
		t.Error("WithHeader empty name succeeded, want error")
	}
	if _, err := NewManagementClient(WithHeader("Bad Name", "v")); err == nil {
		t.Error("WithHeader space in name succeeded, want error")
	}
	if _, err := NewManagementClient(WithHeader("X-Test", "bad\nval")); err == nil {
		t.Error("WithHeader newline in value succeeded, want error")
	}
	for _, restricted := range []string{"Authorization", "apikey", "Host", "Content-Length"} {
		if _, err := NewManagementClient(WithHeader(restricted, "x")); err == nil {
			t.Errorf("WithHeader(%q) succeeded, want error", restricted)
		}
	}
	if _, err := NewManagementClient(WithHeader("X-Custom-1", "ok\tval")); err != nil {
		t.Errorf("WithHeader valid failed: %v", err)
	}
	if _, err := NewManagementClient(WithRetry(RetryPolicy{MaxAttempts: 0})); err == nil {
		t.Error("WithRetry invalid succeeded, want error")
	}
	if _, err := NewManagementClient(WithLogger(nil)); err == nil {
		t.Error("WithLogger(nil) succeeded, want error")
	}
	if _, err := NewManagementClient(WithLogger(slog.Default())); err != nil {
		t.Errorf("WithLogger valid failed: %v", err)
	}
	if _, err := NewManagementClient(WithMaxResponseBytes(0)); err == nil {
		t.Error("WithMaxResponseBytes(0) succeeded, want error")
	}
	if _, err := NewManagementClient(WithMaxResponseBytes(1024), WithTimeout(5*time.Second)); err != nil {
		t.Errorf("WithMaxResponseBytes/WithTimeout valid failed: %v", err)
	}

	// Verify loopback IPv6 and localhost.
	if _, err := NewManagementClient(WithBaseURL("http://localhost:54321")); err != nil {
		t.Errorf("localhost http failed: %v", err)
	}
	if _, err := NewManagementClient(WithBaseURL("http://[::1]:54321")); err != nil {
		t.Errorf("ipv6 loopback http failed: %v", err)
	}
	// Verify CommonOption works as ProjectOption too.
	if _, err := NewQueuesClient(
		WithBaseURL("http://127.0.0.1:54321"),
		WithAPIKey(NewSecret("sb_secret_123456")),
		WithHeader("X-App", "worker"),
	); err != nil {
		t.Errorf("CommonOption on NewQueuesClient failed: %v", err)
	}
}
