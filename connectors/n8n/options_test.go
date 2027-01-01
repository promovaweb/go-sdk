package n8n

import (
	"io"
	"log/slog"
	"testing"
	"time"
)

// TestOptionsValidation verifies validation errors and valid configuration for
// every [Option] constructor.
func TestOptionsValidation(t *testing.T) {
	invalid := []struct {
		name string
		opts []Option
	}{
		{"empty base url", []Option{WithBaseURL("   ")}},
		{"malformed base url", []Option{WithBaseURL("https://[::1")}},
		{"ftp scheme", []Option{WithBaseURL("ftp://n8n.example.com")}},
		{"missing host", []Option{WithBaseURL("https:///n8n")}},
		{"userinfo", []Option{WithBaseURL("https://user:pass@n8n.example.com")}},
		{"query", []Option{WithBaseURL("https://n8n.example.com?a=1")}},
		{"fragment", []Option{WithBaseURL("https://n8n.example.com#frag")}},
		{"empty webhook url", []Option{WithBaseURL("https://n8n.example.com"), WithWebhookBaseURL("")}},
		{"empty webhook path", []Option{WithBaseURL("https://n8n.example.com"), WithWebhookPath("/")}},
		{"bad webhook path chars", []Option{WithBaseURL("https://n8n.example.com"), WithWebhookPath("wh?x=1")}},
		{"bad webhook path dotdot", []Option{WithBaseURL("https://n8n.example.com"), WithWebhookPath("wh/../x")}},
		{"empty webhook test path", []Option{WithBaseURL("https://n8n.example.com"), WithWebhookTestPath("")}},
		{"empty webhook waiting path", []Option{WithBaseURL("https://n8n.example.com"), WithWebhookWaitingPath("")}},
		{"empty api key", []Option{WithBaseURL("https://n8n.example.com"), WithAPIKey(Secret{})}},
		{"empty bearer token", []Option{WithBaseURL("https://n8n.example.com"), WithBearerToken(Secret{})}},
		{"nil http client", []Option{WithBaseURL("https://n8n.example.com"), WithHTTPClient(nil)}},
		{"nil auth", []Option{WithBaseURL("https://n8n.example.com"), WithAuth(nil)}},
		{"non-positive timeout", []Option{WithBaseURL("https://n8n.example.com"), WithTimeout(0)}},
		{"empty user agent", []Option{WithBaseURL("https://n8n.example.com"), WithUserAgent(" ")}},
		{"crlf user agent", []Option{WithBaseURL("https://n8n.example.com"), WithUserAgent("ua\r\nX-Inject: 1")}},
		{"invalid header name", []Option{WithBaseURL("https://n8n.example.com"), WithHeader("Bad Name", "v")}},
		{"empty header name", []Option{WithBaseURL("https://n8n.example.com"), WithHeader("", "v")}},
		{"invalid header value", []Option{WithBaseURL("https://n8n.example.com"), WithHeader("X-Test", "a\nb")}},
		{"blocked authorization", []Option{WithBaseURL("https://n8n.example.com"), WithHeader("Authorization", "Bearer x")}},
		{"blocked api key header", []Option{WithBaseURL("https://n8n.example.com"), WithHeader("X-N8N-API-KEY", "x")}},
		{"blocked host", []Option{WithBaseURL("https://n8n.example.com"), WithHeader("Host", "evil")}},
		{"blocked content-length", []Option{WithBaseURL("https://n8n.example.com"), WithHeader("Content-Length", "10")}},
		{"invalid retry", []Option{WithBaseURL("https://n8n.example.com"), WithRetry(RetryPolicy{MaxAttempts: 0})}},
		{"nil logger", []Option{WithBaseURL("https://n8n.example.com"), WithLogger(nil)}},
		{"non-positive max response bytes", []Option{WithBaseURL("https://n8n.example.com"), WithMaxResponseBytes(0)}},
	}

	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewClient(tc.opts...); err == nil {
				t.Fatalf("expected error for %s", tc.name)
			}
		})
	}

	// Valid options including tab in header value, bearer token, logger, max bytes, user agent.
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c, err := NewClient(
		WithBaseURL("https://n8n.example.com"),
		WithBearerToken(NewSecret("jwt_123456")),
		WithAuth(APIKeyAuth(NewSecret("n8n_123456"))),
		WithTimeout(10*time.Second),
		WithUserAgent("custom-agent/1.0"),
		WithHeader("X-Custom", "a\tb"),
		WithRetry(NoRetry()),
		WithLogger(logger),
		WithMaxResponseBytes(1024),
	)
	if err != nil {
		t.Fatalf("valid NewClient() error = %v", err)
	}
	if c.userAgent != "custom-agent/1.0" || c.maxResponseBytes != 1024 {
		t.Fatalf("unexpected client fields: ua=%q max=%d", c.userAgent, c.maxResponseBytes)
	}

	if _, err := parseAndValidateBaseURL("   ", false); err == nil {
		t.Fatal("expected error for empty URL in parseAndValidateBaseURL")
	}
}
