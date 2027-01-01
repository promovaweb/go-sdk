package hotmart

import (
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"
)

// TestOptionsValidation proves that every Option rejects nil, empty, or invalid
// inputs and accepts valid values.
func TestOptionsValidation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		// name identifies the subtest case.
		name string
		// opt is the Option under test.
		opt Option
		// wantErr indicates whether NewClient must return an error.
		wantErr bool
	}{
		{name: "valid_https_base_url", opt: WithBaseURL("https://api.hotmart.example/v1"), wantErr: false},
		{name: "valid_localhost_http", opt: WithBaseURL("http://localhost:8080/v1"), wantErr: false},
		{name: "valid_ipv4_loopback_http", opt: WithBaseURL("http://127.0.0.1:9000"), wantErr: false},
		{name: "valid_ipv6_loopback_http", opt: WithBaseURL("http://[::1]:9000/api"), wantErr: false},
		{name: "empty_base_url", opt: WithBaseURL(""), wantErr: true},
		{name: "non_loopback_http", opt: WithBaseURL("http://api.hotmart.example/v1"), wantErr: true},
		{name: "unsupported_scheme", opt: WithBaseURL("ftp://api.hotmart.example/v1"), wantErr: true},
		{name: "missing_host", opt: WithBaseURL("https:///v1"), wantErr: true},
		{name: "userinfo_rejected", opt: WithBaseURL("https://user:pass@api.hotmart.example/v1"), wantErr: true},
		{name: "query_rejected", opt: WithBaseURL("https://api.hotmart.example/v1?foo=bar"), wantErr: true},
		{name: "empty_query_rejected", opt: WithBaseURL("https://api.hotmart.example/v1?"), wantErr: true},
		{name: "fragment_rejected", opt: WithBaseURL("https://api.hotmart.example/v1#frag"), wantErr: true},
		{name: "nil_http_client", opt: WithHTTPClient(nil), wantErr: true},
		{name: "valid_http_client", opt: WithHTTPClient(&http.Client{}), wantErr: false},
		{name: "nil_auth", opt: WithAuth(nil), wantErr: true},
		{name: "zero_timeout", opt: WithTimeout(0), wantErr: true},
		{name: "negative_timeout", opt: WithTimeout(-time.Second), wantErr: true},
		{name: "valid_timeout", opt: WithTimeout(5 * time.Second), wantErr: false},
		{name: "empty_user_agent", opt: WithUserAgent("   "), wantErr: true},
		{name: "crlf_user_agent", opt: WithUserAgent("hotmart\r\nX-Inject: 1"), wantErr: true},
		{name: "valid_user_agent", opt: WithUserAgent("my-app/1.0"), wantErr: false},
		{name: "invalid_header_name", opt: WithHeader("Bad Name", "val"), wantErr: true},
		{name: "empty_header_name", opt: WithHeader("", "val"), wantErr: true},
		{name: "invalid_header_value", opt: WithHeader("X-Test", "bad\nval"), wantErr: true},
		{name: "forbidden_authorization_header", opt: WithHeader("Authorization", "Bearer x"), wantErr: true},
		{name: "forbidden_host_header", opt: WithHeader("Host", "evil.example"), wantErr: true},
		{name: "forbidden_content_length_header", opt: WithHeader("Content-Length", "10"), wantErr: true},
		{name: "valid_custom_header", opt: WithHeader("X-Tenant", "t1"), wantErr: false},
		{name: "valid_custom_header_with_tab", opt: WithHeader("X-Tenant", "t1\tprod"), wantErr: false},
		{name: "invalid_retry_zero_attempts", opt: WithRetry(RetryPolicy{MaxAttempts: 0}), wantErr: true},
		{name: "invalid_retry_negative_min", opt: WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: -1}), wantErr: true},
		{name: "invalid_retry_negative_max", opt: WithRetry(RetryPolicy{MaxAttempts: 2, MaxDelay: -1}), wantErr: true},
		{name: "invalid_retry_min_gt_max", opt: WithRetry(RetryPolicy{MaxAttempts: 2, MinDelay: 2 * time.Second, MaxDelay: time.Second}), wantErr: true},
		{name: "valid_no_retry", opt: WithRetry(NoRetry()), wantErr: false},
		{name: "nil_logger", opt: WithLogger(nil), wantErr: true},
		{name: "valid_logger", opt: WithLogger(discardLogger()), wantErr: false},
		{name: "zero_max_response_bytes", opt: WithMaxResponseBytes(0), wantErr: true},
		{name: "negative_max_response_bytes", opt: WithMaxResponseBytes(-10), wantErr: true},
		{name: "valid_max_response_bytes", opt: WithMaxResponseBytes(1024), wantErr: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			_, err := NewClient(tc.opt)
			if (err != nil) != tc.wantErr {
				t.Fatalf("NewClient() error = %v, wantErr = %v", err, tc.wantErr)
			}
			if err != nil && !strings.HasPrefix(err.Error(), "hotmart: ") {
				t.Fatalf("error %q missing 'hotmart: ' prefix", err.Error())
			}
		})
	}
}

// discardLogger is a test helper returning an *slog.Logger that discards all
// records.
func discardLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

// FuzzParseAndValidateBaseURL proves that parseAndValidateBaseURL never panics
// and always enforces HTTPS-or-loopback and absence of userinfo, query, and
// fragment.
func FuzzParseAndValidateBaseURL(f *testing.F) {
	seeds := []string{
		"",
		"https://api.hotmart.example/v1",
		"http://localhost:8080/v1",
		"http://127.0.0.1/v1",
		"http://[::1]:8080",
		"http://api.hotmart.example/v1",
		"https://user:pass@api.hotmart.example/v1",
		"https://api.hotmart.example/v1?a=1",
		"https://api.hotmart.example/v1#frag",
		"ftp://api.hotmart.example",
		"://bad-url",
	}
	for _, s := range seeds {
		f.Add(s)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		u, err := parseAndValidateBaseURL(raw)
		if err != nil {
			return
		}
		if u.Scheme != "https" && (u.Scheme != "http" || !isLoopbackHost(u.Hostname())) {
			t.Fatalf("accepted disallowed scheme/host: %q -> %v", raw, u)
		}
		if u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			t.Fatalf("accepted sensitive URL parts: %q -> %v", raw, u)
		}
	})
}
