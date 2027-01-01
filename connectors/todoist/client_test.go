package todoist

import (
	"net/http"
	"testing"
	"time"
)

// TestNewClientDefaultsAndImmutability verifies default client settings, nil
// option rejection, and that caller HTTP clients are never mutated.
func TestNewClientDefaultsAndImmutability(t *testing.T) {
	t.Parallel()

	c, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}
	if c.baseURL.String() != defaultBaseURL {
		t.Fatalf("baseURL = %q, want %q", c.baseURL.String(), defaultBaseURL)
	}
	if c.Tasks == nil || c.Projects == nil || c.Sync == nil || c.Billing == nil {
		t.Fatal("expected all services initialized")
	}

	if _, nilErr := NewClient(nil); nilErr == nil {
		t.Fatal("expected error for nil option")
	}

	callerHC := &http.Client{Timeout: 5 * time.Second}
	c2, err := NewClient(WithHTTPClient(callerHC), WithHeader("X-Custom", "1"))
	if err != nil {
		t.Fatalf("NewClient(WithHTTPClient) error = %v", err)
	}
	if callerHC.Timeout != 5*time.Second || callerHC.CheckRedirect != nil {
		t.Fatal("caller http.Client was mutated")
	}
	if c2.httpClient.Timeout != 0 {
		t.Fatalf("internal httpClient.Timeout = %v, want 0", c2.httpClient.Timeout)
	}
}
