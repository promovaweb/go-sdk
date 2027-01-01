package chatwoot

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHardeningNoRedirectOnWriteAndResponseLimit verifies write redirect blocking and response size caps.
func TestHardeningNoRedirectOnWriteAndResponseLimit(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v1/accounts/1/contacts":
			http.Redirect(w, r, "/api/v1/accounts/1/contacts/redirected", http.StatusTemporaryRedirect)
		case "/api/v1/profile":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":1,"name":"` + strings.Repeat("a", 512) + `"}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	client, err := NewClient(
		WithBaseURL(srv.URL),
		WithBearerToken(NewSecret("tok")),
		WithMaxResponseBytes(128),
	)
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}

	// Write must never follow redirect (even same-origin 307).
	if _, _, err := client.Contacts.Create(context.Background(), 1, ContactCreate{InboxID: 1}); !errors.Is(err, errRedirectBlocked) {
		t.Fatalf("want errRedirectBlocked on POST redirect, got %v", err)
	}

	// Oversized response rejected with ErrResponseTooLarge.
	if _, _, err := client.Profile.Get(context.Background()); !errors.Is(err, ErrResponseTooLarge) {
		t.Fatalf("want ErrResponseTooLarge, got %v", err)
	}
}
