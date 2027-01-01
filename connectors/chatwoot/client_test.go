package chatwoot

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

// TestClientConstructors verifies base URL and credential isolation rules across all three clients.
func TestClientConstructors(t *testing.T) {
	// Base URL is mandatory for all three clients.
	if _, err := NewClient(WithBearerToken(NewSecret("tok"))); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("NewClient without baseURL: want ErrMissingBaseURL, got %v", err)
	}
	if _, err := NewPlatformClient(WithBearerToken(NewSecret("tok"))); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("NewPlatformClient without baseURL: want ErrMissingBaseURL, got %v", err)
	}
	if _, err := NewPublicClient(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("NewPublicClient without baseURL: want ErrMissingBaseURL, got %v", err)
	}

	// Credentials are required for Application and Platform clients, forbidden for PublicClient.
	if _, err := NewClient(WithBaseURL("https://chat.example.com")); !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("NewClient without auth: want ErrMissingCredentials, got %v", err)
	}
	if _, err := NewPlatformClient(WithBaseURL("https://chat.example.com")); !errors.Is(err, ErrMissingCredentials) {
		t.Fatalf("NewPlatformClient without auth: want ErrMissingCredentials, got %v", err)
	}
	if _, err := NewPublicClient(WithBaseURL("https://chat.example.com"), WithBearerToken(NewSecret("tok"))); !errors.Is(err, ErrAuthNotAllowed) {
		t.Fatalf("NewPublicClient with auth: want ErrAuthNotAllowed, got %v", err)
	}

	// Nil option rejected.
	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil option")
	}

	// Caller http.Client is never mutated.
	orig := &http.Client{Timeout: 99 * time.Second}
	c, err := NewClient(
		WithBaseURL(CloudBaseURL),
		WithBearerToken(NewSecret("tok")),
		WithHTTPClient(orig),
		WithHeader("X-Custom", "1"),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if orig.Timeout != 99*time.Second || orig.CheckRedirect != nil {
		t.Fatal("caller http.Client was mutated")
	}
	if c.Contacts == nil || c.Conversations == nil || c.Messages == nil {
		t.Fatal("services not initialized")
	}

	pc, err := NewPlatformClient(WithBaseURL("https://chat.example.com"), WithAPIKey(NewSecret("plat")))
	if err != nil || pc.Accounts == nil || pc.Users == nil {
		t.Fatalf("NewPlatformClient: %v", err)
	}
	pub, err := NewPublicClient(WithBaseURL("https://chat.example.com"))
	if err != nil || pub.Inboxes == nil || pub.Messages == nil {
		t.Fatalf("NewPublicClient: %v", err)
	}
}
