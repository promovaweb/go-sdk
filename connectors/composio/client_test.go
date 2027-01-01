package composio

import (
	"net/http"
	"testing"
	"time"
)

// TestNewClientDefaults verifies default settings and that all 14 services are
// initialized.
func TestNewClientDefaults(t *testing.T) {
	t.Parallel()

	c, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if c.baseURL.String() != defaultBaseURL {
		t.Fatalf("baseURL = %q, want %q", c.baseURL.String(), defaultBaseURL)
	}
	if c.timeout != defaultTimeout {
		t.Fatalf("timeout = %v, want %v", c.timeout, defaultTimeout)
	}
	if c.idleTimeout != defaultIdleTimeout {
		t.Fatalf("idleTimeout = %v, want %v", c.idleTimeout, defaultIdleTimeout)
	}
	if c.Tools == nil || c.ConnectedAccounts == nil || c.AuthConfigs == nil ||
		c.Toolkits == nil || c.Files == nil || c.Logs == nil ||
		c.Triggers == nil || c.WebhookSubscriptions == nil || c.WebhookEndpoints == nil ||
		c.ToolRouter == nil || c.MCP == nil || c.Projects == nil ||
		c.Org == nil || c.Auth == nil {
		t.Fatal("expected all 14 services to be initialized")
	}
}

// TestNewClientDoesNotMutateCallerHTTPClient proves that [WithHTTPClient]
// copies the caller's [*http.Client] rather than mutating it.
func TestNewClientDoesNotMutateCallerHTTPClient(t *testing.T) {
	t.Parallel()

	caller := &http.Client{Timeout: 42 * time.Second}
	c, err := NewClient(WithHTTPClient(caller))
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if caller.Timeout != 42*time.Second {
		t.Fatalf("caller.Timeout was mutated to %v", caller.Timeout)
	}
	if caller.CheckRedirect != nil {
		t.Fatal("caller.CheckRedirect was mutated")
	}
	if c.httpClient.Timeout != 0 {
		t.Fatalf("internal httpClient.Timeout = %v, want 0", c.httpClient.Timeout)
	}
}
