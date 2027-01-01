package orkesio

import (
	"errors"
	"net/http"
	"testing"
)

// TestNewClientRequiresBaseURL verifies that NewClient requires WithBaseURL.
func TestNewClientRequiresBaseURL(t *testing.T) {
	if _, err := NewClient(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("NewClient() = %v, want ErrMissingBaseURL", err)
	}
	if _, err := NewClient(nil); err == nil {
		t.Fatal("NewClient(nil) succeeded, want error")
	}
}

// TestNewClientDoesNotMutateHTTPClient verifies caller http.Client isolation.
func TestNewClientDoesNotMutateHTTPClient(t *testing.T) {
	orig := &http.Client{Timeout: 42}
	c, err := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithHTTPClient(orig),
		WithHeader("X-Custom", "1"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if orig.Timeout != 42 || orig.CheckRedirect != nil {
		t.Fatalf("caller http.Client was mutated")
	}
	if c.Messages == nil || c.Webhooks == nil || c.Events == nil || c.Business == nil {
		t.Fatalf("services not initialized")
	}
}

// TestClientForInbox verifies shallow cloning for another inbox in the same group.
func TestClientForInbox(t *testing.T) {
	c, err := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithToken(NewSecret("tok-1")),
		WithInboxID("inb-1"),
		WithHeader("X-App", "test"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	c2, err := c.ForInbox("inb-2")
	if err != nil {
		t.Fatalf("ForInbox: %v", err)
	}
	if c.inboxID != "inb-1" || c2.inboxID != "inb-2" {
		t.Fatalf("inboxIDs = (%q, %q), want (inb-1, inb-2)", c.inboxID, c2.inboxID)
	}
	if _, err := c.ForInbox(" "); err == nil {
		t.Fatal("ForInbox(blank) succeeded, want error")
	}
	if _, err := c.ForInbox("bad\r\nid"); err == nil {
		t.Fatal("ForInbox(CRLF) succeeded, want error")
	}
}
