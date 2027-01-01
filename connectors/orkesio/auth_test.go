package orkesio

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

// TestApplyAuthModes verifies header selection and isolation for every auth mode.
func TestApplyAuthModes(t *testing.T) {
	c, err := NewClient(
		WithBaseURL("https://example.orkesio.dev"),
		WithToken(NewSecret("tok-123")),
		WithInboxID("inb-123"),
		WithAdminToken(NewSecret("adm-123")),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	ctx := context.Background()
	// authInbox sends token + inboxid, never admintoken or Authorization.
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://example.orkesio.dev/messages", nil)
	req.Header.Set("Authorization", "Bearer leak")
	req.Header.Set("admintoken", "leak")
	if err := c.applyAuth(authInbox, req); err != nil {
		t.Fatalf("applyAuth(authInbox): %v", err)
	}
	if req.Header.Get("token") != "tok-123" || req.Header.Get("inboxid") != "inb-123" {
		t.Fatalf("got token=%q inboxid=%q", req.Header.Get("token"), req.Header.Get("inboxid"))
	}
	if req.Header.Get("admintoken") != "" || req.Header.Get("Authorization") != "" {
		t.Fatalf("leaked headers: admintoken=%q auth=%q", req.Header.Get("admintoken"), req.Header.Get("Authorization"))
	}

	// authTokenOnly sends only token.
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, "https://example.orkesio.dev/access/me", nil)
	if err := c.applyAuth(authTokenOnly, req); err != nil {
		t.Fatalf("applyAuth(authTokenOnly): %v", err)
	}
	if req.Header.Get("token") != "tok-123" || req.Header.Get("inboxid") != "" || req.Header.Get("admintoken") != "" {
		t.Fatalf("unexpected headers in authTokenOnly: %v", req.Header)
	}

	// authAdmin sends only admintoken, never token or inboxid.
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, "https://example.orkesio.dev/inbox/all", nil)
	if err := c.applyAuth(authAdmin, req); err != nil {
		t.Fatalf("applyAuth(authAdmin): %v", err)
	}
	if req.Header.Get("admintoken") != "adm-123" || req.Header.Get("token") != "" || req.Header.Get("inboxid") != "" {
		t.Fatalf("unexpected headers in authAdmin: %v", req.Header)
	}

	// authNone sends no auth headers.
	req, _ = http.NewRequestWithContext(ctx, http.MethodGet, "https://example.orkesio.dev/status", nil)
	req.Header.Set("token", "leak")
	if err := c.applyAuth(authNone, req); err != nil {
		t.Fatalf("applyAuth(authNone): %v", err)
	}
	if req.Header.Get("token") != "" || req.Header.Get("inboxid") != "" || req.Header.Get("admintoken") != "" {
		t.Fatalf("unexpected headers in authNone: %v", req.Header)
	}
}

// TestApplyAuthMissingErrors verifies local errors when required credentials are absent.
func TestApplyAuthMissingErrors(t *testing.T) {
	c, err := NewClient(WithBaseURL("https://example.orkesio.dev"))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	req, _ := http.NewRequestWithContext(context.Background(), http.MethodGet, "https://example.orkesio.dev/messages", nil)

	if authErr := c.applyAuth(authInbox, req); !errors.Is(authErr, ErrMissingToken) {
		t.Fatalf("authInbox without token = %v, want ErrMissingToken", authErr)
	}
	if authErr := c.applyAuth(authTokenOnly, req); !errors.Is(authErr, ErrMissingToken) {
		t.Fatalf("authTokenOnly without token = %v, want ErrMissingToken", authErr)
	}
	if authErr := c.applyAuth(authAdmin, req); !errors.Is(authErr, ErrMissingAdminToken) {
		t.Fatalf("authAdmin without admintoken = %v, want ErrMissingAdminToken", authErr)
	}

	cTok, err := NewClient(WithBaseURL("https://example.orkesio.dev"), WithToken(NewSecret("tok")))
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if err := cTok.applyAuth(authInbox, req); !errors.Is(err, ErrMissingInboxID) {
		t.Fatalf("authInbox without inboxid = %v, want ErrMissingInboxID", err)
	}
}
