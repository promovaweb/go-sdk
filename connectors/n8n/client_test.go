package n8n

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

// TestNewClientBaseURLAndServices verifies mandatory BaseURL, subpath
// preservation, /api/v1 normalization, webhook URL configuration, insecure
// HTTP opt-in, and non-mutation of caller http.Client.
func TestNewClientBaseURLAndServices(t *testing.T) {
	if _, err := NewClient(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("NewClient() error = %v, want ErrMissingBaseURL", err)
	}
	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil option")
	}

	callerHC := &http.Client{Timeout: 5 * time.Second}
	c, err := NewClient(
		WithBaseURL("https://ops.example.com/n8n/api/v1/"),
		WithWebhookBaseURL("https://hooks.example.com/edge/"),
		WithWebhookPath("wh"),
		WithWebhookTestPath("wh-test"),
		WithWebhookWaitingPath("wh-wait"),
		WithAPIKey(NewSecret("n8n_secret_12345")),
		WithHTTPClient(callerHC),
		WithHeader("X-Trace", "abc"),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if callerHC.Timeout != 5*time.Second || callerHC.CheckRedirect != nil {
		t.Fatal("NewClient mutated caller http.Client")
	}
	if c.instanceBaseURL.String() != "https://ops.example.com/n8n" {
		t.Fatalf("instanceBaseURL = %q", c.instanceBaseURL.String())
	}
	if c.baseURL.String() != "https://ops.example.com/n8n/api/v1" {
		t.Fatalf("baseURL = %q", c.baseURL.String())
	}
	if c.webhookBaseURL.String() != "https://hooks.example.com/edge" {
		t.Fatalf("webhookBaseURL = %q", c.webhookBaseURL.String())
	}
	if c.webhookPath != "wh" || c.webhookTestPath != "wh-test" || c.webhookWaitingPath != "wh-wait" {
		t.Fatalf("webhook paths = %q %q %q", c.webhookPath, c.webhookTestPath, c.webhookWaitingPath)
	}

	// Verify all 22 services are initialized.
	if c.Workflows == nil || c.Executions == nil || c.Credentials == nil ||
		c.DataTables == nil || c.Users == nil || c.Projects == nil ||
		c.Tags == nil || c.Variables == nil || c.Audit == nil ||
		c.SourceControl == nil || c.CommunityPackages == nil || c.Packages == nil ||
		c.Insights == nil || c.Agents == nil || c.Skills == nil ||
		c.AIPreferences == nil || c.ExecutionLimits == nil || c.Promotions == nil ||
		c.Policies == nil || c.Settings == nil || c.Roles == nil || c.Webhooks == nil {
		t.Fatal("expected all 22 services to be initialized")
	}
}

// TestNewClientInsecureHTTP verifies http:// is allowed on loopback and on
// internal hosts only when WithAllowInsecureHTTP is explicitly provided.
func TestNewClientInsecureHTTP(t *testing.T) {
	if _, err := NewClient(WithBaseURL("http://n8n.internal:5678")); err == nil {
		t.Fatal("expected error for non-loopback http without WithAllowInsecureHTTP")
	}
	if _, err := NewClient(WithBaseURL("http://n8n.internal:5678"), WithAllowInsecureHTTP()); err != nil {
		t.Fatalf("WithAllowInsecureHTTP() error = %v", err)
	}
	if _, err := NewClient(WithBaseURL("http://127.0.0.1:5678")); err != nil {
		t.Fatalf("loopback http error = %v", err)
	}
	if _, err := NewClient(WithBaseURL("http://localhost:5678")); err != nil {
		t.Fatalf("localhost http error = %v", err)
	}
	if _, err := NewClient(WithBaseURL("https://n8n.example.com"), WithWebhookBaseURL("http://hooks.internal")); err == nil {
		t.Fatal("expected error for non-loopback http webhook base URL without WithAllowInsecureHTTP")
	}
	if _, err := NewClient(WithBaseURL("https://n8n.example.com"), WithWebhookBaseURL("http://hooks.internal"), WithAllowInsecureHTTP()); err != nil {
		t.Fatalf("WithWebhookBaseURL + WithAllowInsecureHTTP error = %v", err)
	}
}
