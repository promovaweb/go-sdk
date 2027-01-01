package todoist

import (
	"log/slog"
	"net/http"
	"testing"
	"time"
)

// TestOptionsValidation exercises every Option constructor for valid and
// invalid inputs.
func TestOptionsValidation(t *testing.T) {
	t.Parallel()

	src, _ := RefreshTokenSource(RefreshTokenConfig{
		ClientID:     "cid",
		ClientSecret: NewSecret("csec_123456"),
		InitialToken: Token{AccessToken: NewSecret("acc_123456")},
	})

	validOpts := []Option{
		WithBaseURL("https://api.todoist.com"),
		WithBaseURL("http://127.0.0.1:8080"),
		WithBaseURL("http://localhost:8080"),
		WithBaseURL("http://[::1]:8080"),
		WithHTTPClient(&http.Client{}),
		WithToken(NewSecret("tok_123456")),
		WithOAuth2(src),
		WithAuth(BearerAuth(NewSecret("tok_123456"))),
		WithTimeout(10 * time.Second),
		WithIdleTimeout(20 * time.Second),
		WithUserAgent("my-app/1.0\tcustom"),
		WithHeader("X-Test", "value\tok"),
		WithRetry(NoRetry()),
		WithLogger(slog.Default()),
		WithMaxResponseBytes(1024),
	}
	if _, err := NewClient(validOpts...); err != nil {
		t.Fatalf("NewClient(validOpts) error = %v", err)
	}

	badOpts := []Option{
		WithBaseURL(""),
		WithBaseURL("://bad"),
		WithBaseURL("ftp://api.todoist.com"),
		WithBaseURL("https:///path"),
		WithBaseURL("http://api.todoist.com"),
		WithBaseURL("https://user:pass@api.todoist.com"),
		WithBaseURL("https://api.todoist.com?a=1"),
		WithBaseURL("https://api.todoist.com#frag"),
		WithHTTPClient(nil),
		WithToken(Secret{}),
		WithOAuth2(nil),
		WithAuth(nil),
		WithTimeout(0),
		WithIdleTimeout(0),
		WithUserAgent(""),
		WithUserAgent("bad\r\nua"),
		WithHeader("", "v"),
		WithHeader("bad name", "v"),
		WithHeader("X-Test", "bad\nval"),
		WithHeader("Authorization", "Bearer x"),
		WithHeader("Host", "evil.com"),
		WithHeader("Content-Length", "10"),
		WithRetry(RetryPolicy{MaxAttempts: 0}),
		WithLogger(nil),
		WithMaxResponseBytes(0),
	}
	for i, opt := range badOpts {
		if _, err := NewClient(opt); err == nil {
			t.Errorf("badOpt %d: expected error", i)
		}
	}
}
