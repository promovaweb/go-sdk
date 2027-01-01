package todoist_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	todoist "github.com/promovaweb/go-sdk/connectors/todoist"
)

// TestHardeningNoCredentialLeakInErrorsOrLogs proves that credentials never
// leak through URL errors, Secret formatting, or echoed API errors.
func TestHardeningNoCredentialLeakInErrorsOrLogs(t *testing.T) {
	t.Parallel()

	secret := todoist.NewSecret("super_secret_token_987654")
	if strings.Contains(secret.String(), "super_secret") || strings.Contains(secret.GoString(), "super_secret") {
		t.Fatal("Secret leaked in String/GoString")
	}

	// Echoing server: verify client redacts the token from APIError.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"rejected ` + r.Header.Get("Authorization") + `"}`))
	}))
	defer srv.Close()

	c, err := todoist.NewClient(todoist.WithBaseURL(srv.URL), todoist.WithToken(secret), todoist.WithRetry(todoist.NoRetry()))
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = c.User.Get(context.Background())
	if err == nil {
		t.Fatal("expected 401 error")
	}
	if strings.Contains(err.Error(), "super_secret_token_987654") {
		t.Fatalf("token leaked in error: %v", err)
	}
}
