package mautic

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

// TestClientBaseURLValidation verifies mandatory base URL normalization and HTTP opt-in.
func TestClientBaseURLValidation(t *testing.T) {
	// Missing base URL is rejected.
	if _, err := NewClient(); !errors.Is(err, ErrMissingBaseURL) {
		t.Fatalf("NewClient() err = %v, want ErrMissingBaseURL", err)
	}

	// Nil option is rejected.
	if _, err := NewClient(nil); err == nil {
		t.Fatal("expected error for nil option")
	}

	// Option error propagates.
	if _, err := NewClient(WithBaseURL("https://mautic.example"), WithTimeout(0)); err == nil {
		t.Fatal("expected error for zero timeout")
	}

	// Subpath and trailing /api normalization.
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"https://mautic.example", "https://mautic.example"},
		{"https://mautic.example/", "https://mautic.example"},
		{"https://mautic.example/api", "https://mautic.example"},
		{"https://mautic.example/api/", "https://mautic.example"},
		{"https://example.com/crm/mautic/", "https://example.com/crm/mautic"},
		{"https://example.com/crm/mautic/api/", "https://example.com/crm/mautic"},
		{"http://127.0.0.1:8080/sub/api", "http://127.0.0.1:8080/sub"},
		{"http://localhost:8080", "http://localhost:8080"},
	} {
		c, err := NewClient(WithBaseURL(tc.raw))
		if err != nil {
			t.Fatalf("NewClient(%q): %v", tc.raw, err)
		}
		if got := c.baseURL.String(); got != tc.want {
			t.Fatalf("NewClient(%q) baseURL = %q, want %q", tc.raw, got, tc.want)
		}
	}

	// Plain HTTP on non-loopback fails without opt-in, succeeds with opt-in regardless of option order.
	if _, err := NewClient(WithBaseURL("http://mautic.internal")); err == nil {
		t.Fatal("expected error for non-loopback http without WithAllowInsecureHTTP")
	}
	c, err := NewClient(WithBaseURL("http://mautic.internal/sub/api"), WithAllowInsecureHTTP())
	if err != nil {
		t.Fatalf("WithAllowInsecureHTTP: %v", err)
	}
	if c.baseURL.String() != "http://mautic.internal/sub" {
		t.Fatalf("baseURL = %q", c.baseURL.String())
	}

	// Caller http.Client is cloned and never mutated.
	orig := &http.Client{Timeout: 5 * time.Second}
	c, err = NewClient(
		WithBaseURL("https://mautic.example"),
		WithHTTPClient(orig),
		WithHeader("X-Custom", "1"),
	)
	if err != nil {
		t.Fatalf("NewClient with custom http client: %v", err)
	}
	if orig.Timeout != 5*time.Second || orig.CheckRedirect != nil {
		t.Fatal("caller http.Client was mutated")
	}
	if c.Contacts == nil || c.Tweets == nil || c.Dashboard == nil {
		t.Fatal("expected services to be initialized")
	}
}
