package eduzz

import (
	"context"
	"net/http"
	"testing"
	"time"
)

// TestNewClientDefaults verifies that NewClient configures the Eduzz production
// base URL, all nine domain services, and safe defaults without mutating
// caller-provided HTTP clients.
func TestNewClientDefaults(t *testing.T) {
	t.Parallel()

	c, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if got := c.baseURL.String(); got != defaultBaseURL {
		t.Fatalf("baseURL = %q, want %q", got, defaultBaseURL)
	}
	if c.Accounts == nil || c.MyEduzz == nil || c.Webhooks == nil ||
		c.Sun == nil || c.Nutror == nil || c.Alpaclass == nil ||
		c.Blinket == nil || c.HeyCamp == nil || c.SafeVideo == nil {
		t.Fatal("expected all nine domain services to be initialized")
	}
	if c.timeout != defaultTimeout {
		t.Fatalf("timeout = %v, want %v", c.timeout, defaultTimeout)
	}
	if c.userAgent != defaultUserAgentPrefix+Version {
		t.Fatalf("userAgent = %q, want %q", c.userAgent, defaultUserAgentPrefix+Version)
	}
}

// TestNewClientErrors verifies that NewClient rejects nil and failing options.
func TestNewClientErrors(t *testing.T) {
	t.Parallel()

	if _, err := NewClient(nil); err == nil {
		t.Fatal("NewClient(nil) succeeded, want error")
	}
	if _, err := NewClient(WithBaseURL("http://api.eduzz.com")); err == nil {
		t.Fatal("NewClient(insecure http) succeeded, want error")
	}
	if _, err := NewClient(WithTimeout(0)); err == nil {
		t.Fatal("NewClient(zero timeout) succeeded, want error")
	}
}

// TestNewClientCopiesHTTPClient verifies that NewClient clones a
// caller-supplied *http.Client before customizing Timeout and CheckRedirect.
func TestNewClientCopiesHTTPClient(t *testing.T) {
	t.Parallel()

	orig := &http.Client{
		Timeout: 99 * time.Second,
	}
	c, err := NewClient(WithHTTPClient(orig), WithHeader("X-App", "test"))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if orig.Timeout != 99*time.Second {
		t.Fatalf("caller http.Client.Timeout mutated to %v", orig.Timeout)
	}
	if orig.CheckRedirect != nil {
		t.Fatal("caller http.Client.CheckRedirect was mutated")
	}
	if c.headers.Get("X-App") != "test" {
		t.Fatalf("headers X-App = %q, want test", c.headers.Get("X-App"))
	}
}

// TestNewClientFromConfigBaseURL verifies that WithBaseURL accepts loopback
// HTTP addresses for local testing.
func TestNewClientFromConfigBaseURL(t *testing.T) {
	t.Parallel()

	c, err := NewClient(WithBaseURL("http://127.0.0.1:8080"))
	if err != nil {
		t.Fatalf("NewClient(loopback) error = %v", err)
	}
	if _, _, err := c.Accounts.Me(context.Background()); err == nil {
		t.Fatal("expected error calling closed loopback port")
	}
}
