package composio

import (
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"
)

// TestOptionsValidation exercises every [Option] constructor with valid and
// invalid inputs.
func TestOptionsValidation(t *testing.T) {
	t.Parallel()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c, err := NewClient(
		WithAPIKey(NewSecret("ak_123456")),
		WithOrgAPIKey(NewSecret("ok_123456")),
		WithUserAPIKey(NewSecret("uk_123456")),
		WithBaseURL("http://127.0.0.1:8080"),
		WithHTTPClient(&http.Client{}),
		WithAuth(APIKeyHeader("X-Custom", NewSecret("x_123456"))),
		WithTimeout(10*time.Second),
		WithIdleTimeout(20*time.Second),
		WithUserAgent("my-app/1.0"),
		WithHeader("X-Trace-ID", "trace_1"),
		WithRetry(NoRetry()),
		WithLogger(logger),
		WithMaxResponseBytes(4096),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if c.userAgent != "my-app/1.0" || c.idleTimeout != 20*time.Second || c.maxResponseBytes != 4096 {
		t.Fatal("client options were not applied")
	}

	invalidOpts := []struct {
		name string
		opt  Option
	}{
		{"nil_option", nil},
		{"empty_api_key", WithAPIKey(Secret{})},
		{"empty_org_key", WithOrgAPIKey(Secret{})},
		{"empty_user_key", WithUserAPIKey(Secret{})},
		{"empty_base_url", WithBaseURL("")},
		{"malformed_base_url", WithBaseURL("https://[::1")},
		{"bad_scheme", WithBaseURL("ftp://backend.composio.dev")},
		{"missing_host", WithBaseURL("https:///api")},
		{"insecure_http", WithBaseURL("http://backend.composio.dev")},
		{"userinfo", WithBaseURL("https://user:pass@backend.composio.dev")},
		{"query", WithBaseURL("https://backend.composio.dev?k=v")},
		{"fragment", WithBaseURL("https://backend.composio.dev#frag")},
		{"nil_http_client", WithHTTPClient(nil)},
		{"nil_auth", WithAuth(nil)},
		{"zero_timeout", WithTimeout(0)},
		{"zero_idle_timeout", WithIdleTimeout(0)},
		{"empty_ua", WithUserAgent("   ")},
		{"ctl_ua", WithUserAgent("bad\rua")},
		{"bad_header_name", WithHeader("bad name", "v")},
		{"empty_header_name", WithHeader("", "v")},
		{"bad_header_val", WithHeader("X-Test", "bad\nval")},
		{"forbidden_auth_hdr", WithHeader("Authorization", "Bearer x")},
		{"forbidden_host_hdr", WithHeader("Host", "evil.com")},
		{"forbidden_cl_hdr", WithHeader("Content-Length", "10")},
		{"forbidden_api_key_hdr", WithHeader("x-api-key", "ak_123456")},
		{"forbidden_org_key_hdr", WithHeader("x-org-api-key", "ok_123456")},
		{"forbidden_user_key_hdr", WithHeader("x-user-api-key", "uk_123456")},
		{"bad_retry", WithRetry(RetryPolicy{MaxAttempts: 0})},
		{"nil_logger", WithLogger(nil)},
		{"zero_max_bytes", WithMaxResponseBytes(0)},
	}

	for _, tc := range invalidOpts {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewClient(tc.opt); err == nil {
				t.Fatalf("NewClient(%s) = nil, want error", tc.name)
			}
		})
	}

	// Tab character in header value is allowed by RFC 7230.
	if _, err := NewClient(WithHeader("X-Tab", "a\tb")); err != nil {
		t.Fatalf("WithHeader with tab error = %v", err)
	}
	// Loopback localhost HTTP is allowed.
	if _, err := NewClient(WithBaseURL("http://localhost:9000")); err != nil {
		t.Fatalf("WithBaseURL(localhost) error = %v", err)
	}
}
