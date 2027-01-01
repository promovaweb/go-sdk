package mautic

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHardeningNoCredentialLeakAndNoWriteRedirect verifies secret redaction in logs and redirect blocking.
func TestHardeningNoCredentialLeakAndNoWriteRedirect(t *testing.T) {
	const secretVal = "super-secret-mautic-token-xyz"

	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	// Cross-origin redirect must be blocked on GET so credentials never leak.
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Error("cross-origin target must never be called")
		w.WriteHeader(http.StatusOK)
	}))
	defer other.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/users/self":
			http.Redirect(w, r, other.URL+"/steal", http.StatusFound)
		case "/api/contacts/new":
			http.Redirect(w, r, "/api/contacts/1", http.StatusFound)
		default:
			w.WriteHeader(http.StatusOK)
		}
	}))
	defer srv.Close()

	c, err := NewClient(
		WithBaseURL(srv.URL),
		WithAuth(BearerAuth(NewSecret(secretVal))),
		WithLogger(logger),
		WithRetry(NoRetry()),
	)
	if err != nil {
		t.Fatal(err)
	}

	// Cross-origin redirect blocked on GET.
	if _, _, err := c.Users.Self(context.Background()); err == nil || !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("cross-origin GET err = %v, want errRedirectBlocked", err)
	}

	// Same-origin redirect blocked on POST write.
	if _, _, err := c.Contacts.Create(context.Background(), ContactInput{Email: new("a@b.c")}); err == nil || !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("POST redirect err = %v, want errRedirectBlocked", err)
	}

	if strings.Contains(logBuf.String(), secretVal) {
		t.Fatalf("secret leaked in debug logs: %s", logBuf.String())
	}
}
